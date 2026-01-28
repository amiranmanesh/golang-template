// Package errkit provides idiomatic Go error wrapping with a single-once stack trace.
// - Uses Go 1.13+ error wrapping (%w, errors.Is/As).
// - Captures stack PCs via runtime.Callers only once.
// - Implements %+v formatting to print error + stack (works nicely with zap/sugar).
package errkit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"
)

// StackTracer is the capability interface for errors that carry a stack trace.
type StackTracer interface {
	StackTrace() []uintptr
}

// withStack wraps an error and carries the stack PCs captured at creation.
type withStack struct {
	err error
	pc  []uintptr
}

func (w *withStack) Error() string         { return w.err.Error() }
func (w *withStack) Unwrap() error         { return w.err }
func (w *withStack) StackTrace() []uintptr { return append([]uintptr(nil), w.pc...) }

// Format Implement fmt.Formatter so `%+v` prints message + formatted stack trace,
// while %s and %q behave like a normal error.
func (w *withStack) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			// Message
			io.WriteString(s, w.err.Error())
			io.WriteString(s, "\n")
			// Stack
			io.WriteString(s, formatFrames(w.pc))
			return
		}
		fallthrough
	case 's':
		io.WriteString(s, w.err.Error())
	case 'q':
		fmt.Fprintf(s, "%q", w.err.Error())
	}
}

// New creates a new error with a captured stack.
func New(msg string) error {
	return &withStack{err: errors.New(msg), pc: callers(4)}
}

// Newf creates a new error with a captured stack.
func Newf(format string, args ...any) error {
	return &withStack{err: fmt.Errorf(format, args...), pc: callers(4)}
}

// Errorf creates a new formatted error with a captured stack.
func Errorf(format string, args ...any) error {
	return &withStack{err: fmt.Errorf(format, args...), pc: callers(4)}
}

// WithStack annotates an existing error with a stack trace if it doesn't have one yet.
// extraSkip lets you adjust how many frames to skip (e.g., when wrapping helper functions).
func WithStack(err error, extraSkip ...int) error {
	if err == nil {
		return nil
	}
	if HasStack(err) {
		return err
	}
	skip := 0 // skip WithStack + callers
	if len(extraSkip) > 0 {
		skip += extraSkip[0]
	}
	return &withStack{err: err, pc: callers(skip)}
}

// EnsureStack is equivalent to your EnsureStackTrace: attach stack once, if missing.
func EnsureStack(err error, extraSkip ...int) error {
	return WithStack(err, extraSkip...)
}

// Wrap adds context (using %w) and ensures there's a stack trace attached exactly once.
func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	// Build message separately; append the original error with %w.
	ctx := fmt.Sprintf("%s", msg)
	return WithStack(fmt.Errorf("%s: %w", ctx, err), 0)
}

// Wrapf is the formatted version of Wrap.
func Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	ctx := fmt.Sprintf(format, args...)
	return WithStack(fmt.Errorf("%s: %w", ctx, err), 0)
}

// HasStack reports whether err (or any wrapped cause) already carries a stack.
func HasStack(err error) bool {
	var st StackTracer
	return errors.As(err, &st)
}

// StackString returns the pretty-printed stack for err if present, else "".
func StackString(err error) string {
	var st StackTracer
	if errors.As(err, &st) {
		return formatFrames(st.StackTrace())
	}
	return ""
}

// Cause returns the deepest wrapped error (leaf).
func Cause(err error) error {
	if err == nil {
		return nil
	}
	for {
		u := errors.Unwrap(err)
		if u == nil {
			return err
		}
		err = u
	}
}

// callers captures PCs; skip includes Callers+this helper; typical skip is 2.
func callers(skip int) []uintptr {
	const maxDepth = 64
	pc := make([]uintptr, maxDepth)
	// runtime.Callers skip: 0=Callers, 1=callers, 2=first external frame...
	n := runtime.Callers(skip, pc)
	return pc[:n]
}

func formatFrames(pc []uintptr) string {
	var b bytes.Buffer
	frames := runtime.CallersFrames(pc)
	for {
		frame, more := frames.Next()
		// Trim long paths for readability, keep tail components
		file := trimPath(frame.File)
		fmt.Fprintf(&b, "  at %s (%s:%d)\n", frame.Function, file, frame.Line)
		if !more {
			break
		}
	}
	return b.String()
}

// Shorten long absolute paths: keep last two folders + file if possible.
func trimPath(path string) string {
	if path == "" {
		return ""
	}
	parts := strings.Split(filepath.ToSlash(path), "/")
	if len(parts) > 3 {
		return strings.Join(parts[len(parts)-3:], "/")
	}
	return path
}
