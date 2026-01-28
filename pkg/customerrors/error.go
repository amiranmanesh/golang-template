package customerrors

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
)

// CustomError ساختار پایه برای همه‌ی خطاهای دامنه
type CustomError struct {
	err               error
	code              string
	details           []ErrorDetails
	messageDictionary map[string]string
	httpStatus        int
}

// ErrorDetails شامل جزئیات فیلدی (برای فرم یا API)
type ErrorDetails struct {
	field   string
	message string
	code    string
}

func NewErrorDetails(field, message, code string) ErrorDetails {
	return ErrorDetails{
		field:   field,
		message: message,
		code:    code,
	}
}

//
// ---------- Core Constructors ----------
//

// New creates a new CustomError with stack trace
func (ce *CustomError) New() error {
	if ce.code == "" {
		panic("CustomError.New(): code cannot be empty")
	}
	ce.err = newErrorWithStack(ce.code)
	return ce
}

// Wrap wraps an existing error and keeps code/message/http status
func (ce *CustomError) Wrap(err error) error {
	if err == nil {
		return nil
	}
	ce.err = wrapErrorWithStack(err, ce.code)
	return ce
}

// Newf same as New() but with formatted message
func (ce *CustomError) Newf(format string, args ...any) error {
	ce.err = newErrorWithStack(fmt.Sprintf("%s: %s", ce.code, fmt.Sprintf(format, args...)))
	return ce
}

//
// ---------- Accessors ----------
//

func (ce CustomError) Error() string {
	if ce.err != nil {
		return ce.err.Error()
	}
	return ce.code
}

func (ce CustomError) Code() string {
	return ce.code
}

func (ce CustomError) Details() []ErrorDetails {
	return ce.details
}

func (ce CustomError) HTTPStatus() int {
	if ce.httpStatus == 0 {
		return http.StatusInternalServerError
	}
	return ce.httpStatus
}

func (ce CustomError) Message(lang string) string {
	if msg, ok := ce.messageDictionary[lang]; ok {
		return msg
	}
	if msg, ok := ce.messageDictionary["en"]; ok {
		return msg
	}
	return ce.code
}

func (ce CustomError) Cause() error {
	return ce.err
}

func (ce CustomError) Is(target error) bool {
	var other *CustomError
	if errors.As(target, &other) {
		return ce.code == other.code
	}
	return false
}

//
// ---------- Details helpers ----------
//

func WithDetails(err error, details ...ErrorDetails) error {
	if err == nil {
		return nil
	}
	var ce *CustomError
	if errors.As(err, &ce) {
		ce.details = append(ce.details, details...)
		return ce
	}
	return err
}

func ExtractDetails(err error) []ErrorDetails {
	var ce *CustomError
	if errors.As(err, &ce) {
		return ce.details
	}
	return nil
}

// Accessors for ErrorDetails
func (ed ErrorDetails) Field() string   { return ed.field }
func (ed ErrorDetails) Message() string { return ed.message }
func (ed ErrorDetails) Code() string    { return ed.code }

/*

func handleGetUser(w http.ResponseWriter, r *http.Request) {
	user, err := userService.GetUser(...)
	if err != nil {
		httpErr := customerrors.UserNotFound.New()
		http.Error(w, httpErr.(customerrors.CustomError).Message("fa-ir"), httpErr.(customerrors.CustomError).HTTPStatus())
		return
	}
	// success...
}


*/

func (ce *CustomError) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			_, _ = io.WriteString(s, ce.Error())
			if ce.err != nil {
				_, _ = io.WriteString(s, "\n")
				_, _ = io.WriteString(s, stackString(ce.err))
			}
			return
		}
		fallthrough
	case 's':
		_, _ = io.WriteString(s, ce.Error())
	case 'q':
		_, _ = fmt.Fprintf(s, "%q", ce.Error())
	}
}

// ============================================================
// Internal Stack Trace Helpers
// ============================================================

type stackTracer interface {
	StackTrace() []uintptr
}

type withStack struct {
	err error
	pc  []uintptr
}

func (w *withStack) Error() string         { return w.err.Error() }
func (w *withStack) Unwrap() error         { return w.err }
func (w *withStack) StackTrace() []uintptr { return w.pc }

func newErrorWithStack(msg string) error {
	err := errors.New(msg)
	pc := make([]uintptr, 32)
	n := runtime.Callers(3, pc)
	return &withStack{err: err, pc: pc[:n]}
}

func wrapErrorWithStack(err error, msg string) error {
	if err == nil {
		return nil
	}

	// Check if error already has stack trace
	var st stackTracer
	if errors.As(err, &st) {
		return fmt.Errorf("%s: %w", msg, err)
	}

	pc := make([]uintptr, 32)
	n := runtime.Callers(3, pc)
	wrapped := fmt.Errorf("%s: %w", msg, err)
	return &withStack{err: wrapped, pc: pc[:n]}
}

func stackString(err error) string {
	var st stackTracer
	if !errors.As(err, &st) {
		return ""
	}

	pcs := st.StackTrace()
	if len(pcs) == 0 {
		return ""
	}

	var buf strings.Builder
	frames := runtime.CallersFrames(pcs)
	for {
		frame, more := frames.Next()
		if !strings.Contains(frame.File, "runtime/") {
			buf.WriteString(fmt.Sprintf("\n  %s:%d %s", frame.File, frame.Line, frame.Function))
		}
		if !more {
			break
		}
	}
	return buf.String()
}
