package logger

import (
	"context"
	"errors"
	"fmt"
	"hubchain/pkg/customerrors"
	"hubchain/pkg/errkit"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"go.elastic.co/apm/module/apmzap"
	"go.elastic.co/ecszap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ============================================================
// ⚙️ Config Struct
// ============================================================

type Config struct {
	Level         string
	Tag           string
	IsLocal       bool
	EnableAPM     bool
	EnableCaller  bool
	StacktraceMin zapcore.Level
	UseECS        bool
	File          struct {
		Enable   bool
		Filename string
		Perm     os.FileMode
	}
	Logstash struct {
		Enable      bool
		Host        string
		Port        string
		QueueSize   int
		DialTimeout time.Duration
		DropOnFull  bool
	}
}

// ============================================================
// 🧩 Global State
// ============================================================

var (
	logger     *zap.Logger
	sugar      *zap.SugaredLogger
	level      zap.AtomicLevel
	mu         sync.RWMutex
	lastRotate time.Time
	baseCfg    Config
)

// ============================================================
// 🚀 Initialization
// ============================================================

func InitLogger(cfg Config) error {
	baseCfg = cfg

	if err := level.UnmarshalText([]byte(strings.ToLower(cfg.Level))); err != nil {
		_ = level.UnmarshalText([]byte("info"))
	}

	if cfg.File.Enable {
		if err := os.MkdirAll(filepath.Dir(cfg.File.Filename), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "❌ cannot create log dir: %v\n", err)
		}
	}

	logger = newLogger(cfg)
	sugar = newSugaredLogger()
	lastRotate = time.Now()

	go rotationWatcher()

	return nil
}

// ============================================================
// 🔁 Rotation Watcher
// ============================================================

func rotationWatcher() {
	ticker := time.NewTicker(2 * time.Minute)
	for range ticker.C {
		today := time.Now().Format("2006-01-02")
		if !strings.Contains(baseCfg.File.Filename, today) {
			newFile := replaceDate(baseCfg.File.Filename)
			newCfg := baseCfg
			newCfg.File.Filename = newFile
			mu.Lock()
			logger = newLogger(newCfg)
			mu.Unlock()
			lastRotate = time.Now()
		}
	}
}

func replaceDate(path string) string {
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	date := time.Now().Format("2006-01-02")
	name := strings.TrimSuffix(base, filepath.Ext(base))
	return filepath.Join(dir, fmt.Sprintf("%s-%s.json", name, date))
}

// ============================================================
// 🧠 Build Logger
// ============================================================

func newLogger(cfg Config) *zap.Logger {
	// ساخت سه core مجزا (error/info/debug) با ecszap
	errCore := createCore("error", cfg)
	infoCore := createCore("info", cfg)
	debugCore := createCore("debug", cfg)

	core := zapcore.NewTee(errCore, infoCore, debugCore)
	z := zap.New(core, zap.AddStacktrace(cfg.StacktraceMin))
	if cfg.EnableCaller {
		z = z.WithOptions(zap.AddCaller())
	}
	if cfg.Tag != "" {
		z = z.With(zap.String("service", cfg.Tag))
	}
	z = z.WithOptions(zap.WrapCore((&apmzap.Core{}).WrapCore))
	return z
}

func newSugaredLogger() *zap.SugaredLogger {
	devCfg := zap.NewDevelopmentConfig()
	devCfg.DisableStacktrace = true
	devCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	devCfg.Level = level
	z, _ := devCfg.Build(zap.WrapCore((&apmzap.Core{}).WrapCore))
	return z.Sugar()
}

// ============================================================
// 🧩 createCore (error/info/debug)
// ============================================================

func createCore(coreType string, cfg Config) zapcore.Core {
	jsonCfg := ecszap.NewDefaultEncoderConfig()
	jsonCfg.EnableStackTrace = true
	jsonCfg.EnableCaller = false

	switch coreType {
	case "error":
		errFile := rotatePath(cfg.File.Filename, "error")
		file, _ := os.OpenFile(errFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		return ecszap.NewCore(jsonCfg, zapcore.AddSync(file), zap.ErrorLevel)

	case "info":
		infoFile := rotatePath(cfg.File.Filename, "info")
		file, _ := os.OpenFile(infoFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		infoFunc := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
			return l == zapcore.InfoLevel && level.Level() <= zapcore.InfoLevel
		})
		return ecszap.NewCore(jsonCfg, zapcore.AddSync(file), infoFunc)

	case "debug":
		debugFile := rotatePath(cfg.File.Filename, "debug")
		file, _ := os.OpenFile(debugFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		debugFunc := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
			return l == zapcore.DebugLevel && level.Level() <= zapcore.DebugLevel
		})
		return ecszap.NewCore(jsonCfg, zapcore.AddSync(file), debugFunc)
	default:
		return zapcore.NewNopCore()
	}
}

func rotatePath(base string, prefix string) string {
	dir := filepath.Dir(base)
	date := time.Now().Format("2006-01-02")
	return filepath.Join(dir, fmt.Sprintf("%s-%s.log", prefix, date))
}

// ============================================================
// 🧩 Logging API
// ============================================================

func Info(ctx context.Context, args ...any) { logWith(ctx, zap.InfoLevel, fmt.Sprint(args...)) }
func Infof(ctx context.Context, t string, a ...any) {
	logWith(ctx, zap.InfoLevel, fmt.Sprintf(t, a...))
}
func Debug(ctx context.Context, args ...any) { logWith(ctx, zap.DebugLevel, fmt.Sprint(args...)) }
func Warn(ctx context.Context, args ...any)  { logWith(ctx, zap.WarnLevel, fmt.Sprint(args...)) }
func Error(ctx context.Context, err error, kv ...any) {
	if err == nil {
		return
	}

	var ce *customerrors.CustomError
	if errors.As(err, &ce) {
		err = ce.Cause()
	}

	// ایجاد فیلدهای ECS و APM
	fields := kvToFields(kv...)
	fields = append(fields, apmzap.TraceContext(ctx)...)
	fields = append(fields, zap.Error(err))

	mu.RLock()
	logger.With(fields...).Error(err.Error())
	mu.RUnlock()

	// چاپ زیبا و قابل کلیک در حالت لوکال
	if baseCfg.IsLocal {
		pc, file, line, _ := runtime.Caller(1)
		fn := runtime.FuncForPC(pc).Name()

		fmt.Printf("\033[31m[ERROR] %v | %s\n%s:%d\033[0m\n\n", err, fn, file, line)

		// اگر استک‌تریس موجود است، کامل نمایش داده شود (کلیک‌پذیر باقی می‌ماند)
		type stackTracer interface{ StackTrace() fmt.Formatter }
		if st, ok := err.(stackTracer); ok {
			fmt.Println("Stacktrace:")
			fmt.Printf("%+v\n", st)
		} else {
			// اگر err از نوع errkit باشد
			fmt.Printf("%+v\n", err)
		}
	}
}

// ============================================================
// 🧠 Internal Helpers
// ============================================================

func logWith(ctx context.Context, lvl zapcore.Level, msg string) {
	pc, file, line, _ := runtime.Caller(2)
	function := runtime.FuncForPC(pc).Name()
	shortFile := shorten(file)

	fields := append(apmzap.TraceContext(ctx),
		zap.String("file", shortFile),
		zap.Int("line", line),
		zap.String("function", function),
	)

	mu.RLock()
	defer mu.RUnlock()

	entry := logger.With(fields...)
	switch lvl {
	case zap.DebugLevel:
		entry.Debug(msg)
	case zap.InfoLevel:
		entry.Info(msg)
	case zap.WarnLevel:
		entry.Warn(msg)
	default:
		entry.Error(msg)
	}

	// نمایش واضح در محیط dev
	if baseCfg.IsLocal && sugar != nil {
		color := map[zapcore.Level]string{
			zap.InfoLevel:  "\033[32m",
			zap.WarnLevel:  "\033[33m",
			zap.ErrorLevel: "\033[31m",
			zap.DebugLevel: "\033[36m",
		}[lvl]
		reset := "\033[0m"

		// خط جدا برای clickable link
		fmt.Printf("%s[%s] %s | %s\n%s:%d%s\n",
			color, strings.ToUpper(lvl.String()), msg, function,
			file, line, reset)
	}
}

func shorten(p string) string {
	dir := filepath.Dir(p)
	base := filepath.Base(p)
	s := strings.Split(dir, string(filepath.Separator))
	if len(s) > 0 {
		return filepath.Join(s[len(s)-1], base)
	}
	return base
}

func kvToFields(kv ...any) []zap.Field {
	out := make([]zap.Field, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			continue
		}
		out = append(out, zap.Any(k, kv[i+1]))
	}
	return out
}

// ============================================================
// 🧱 Stacktrace Utilities
// ============================================================

func EnsureStackTrace(err error, extraSkipStack ...int) error {
	if err == nil {
		return nil
	}
	var ce *customerrors.CustomError
	if errors.As(err, &ce) {
		return err
	}
	if errkit.HasStack(err) {
		return err
	}
	skip := 1
	if len(extraSkipStack) > 0 {
		skip += extraSkipStack[0]
	}
	return errkit.WithStack(err, skip)
}
