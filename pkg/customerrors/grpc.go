package customerrors

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	gstatus "google.golang.org/grpc/status"
)

// CodeFromHTTP maps HTTP status to gRPC codes (best-effort).
func CodeFromHTTP(httpStatus int) codes.Code {
	switch httpStatus {
	case 400:
		return codes.InvalidArgument
	case 401:
		return codes.Unauthenticated
	case 403:
		return codes.PermissionDenied
	case 404:
		return codes.NotFound
	case 409:
		return codes.Aborted
	case 429:
		return codes.ResourceExhausted
	case 499: // client closed connection (nginx)
		return codes.Canceled
	case 500:
		return codes.Internal
	case 501:
		return codes.Unimplemented
	case 503:
		return codes.Unavailable
	case 504:
		return codes.DeadlineExceeded
	default:
		return codes.Unknown
	}
}

// StatusFromError builds a *status.Status with rich details (localized message,
// field violations, debug info) from an error. `lang` e.g. "fa-ir" or "en".
func StatusFromError(err error) *gstatus.Status {
	if err == nil {
		return gstatus.New(codes.OK, "OK")
	}
	lang := "fa-ir"
	// If it's already a gRPC status, return as-is (but we can still augment later if wanted).
	if st, ok := gstatus.FromError(err); ok {
		return st
	}

	// Default fallback
	code := codes.Internal
	msg := "Internal server error"

	// Try to read custom error metadata
	var ce *CustomError
	if errors.As(err, &ce) {
		msg = ce.Message(lang)
		code = CodeFromHTTP(ce.HTTPStatus())

		// Build base status
		st := gstatus.New(code, fmt.Sprintf("%s: %s", ce.Code(), msg))

		// ----- Attach LocalizedMessage -----
		lm := &errdetails.LocalizedMessage{
			Locale:  lang,
			Message: msg,
		}
		st, _ = st.WithDetails(lm)

		// ----- Attach BadRequest (field violations) if any -----
		if dets := ce.Details(); len(dets) > 0 {
			br := &errdetails.BadRequest{}
			for _, d := range dets {
				br.FieldViolations = append(br.FieldViolations, &errdetails.BadRequest_FieldViolation{
					Field:       d.Field(),
					Description: nonEmpty(d.Message(), d.Code()),
				})
			}
			st, _ = st.WithDetails(br)
		}

		// ----- Attach DebugInfo if stack exists -----
		if stack := stackString(err); stack != "" {
			di := &errdetails.DebugInfo{
				StackEntries: splitLines(stack),
				Detail:       "stacktrace captured",
			}
			st, _ = st.WithDetails(di)
		}
		return st
	}

	// Non-Custom error: still try to attach stack if available
	st := gstatus.New(code, msg)
	if stack := stackString(err); stack != "" {
		di := &errdetails.DebugInfo{
			StackEntries: splitLines(stack),
			Detail:       "stacktrace captured",
		}
		st, _ = st.WithDetails(di)
	}
	return st
}

// Error converts error -> gRPC error (status.Error) with details.
func Error(err error) error {
	return StatusFromError(err).Err()
}

// -------------- Interceptors --------------

// UnaryServerInterceptor returns an interceptor that:
// - recovers from panic (returns Internal)
// - converts returned errors to rich gRPC status with details
// - calls optional log hook for observability
func UnaryServerInterceptor(logHook func(ctx context.Context, st *gstatus.Status)) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		// Panic recovery
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[grpc] panic recovered in %s: %v", info.FullMethod, r)
				st := gstatus.New(codes.Internal, "Internal server error (panic)")
				di := &errdetails.DebugInfo{
					StackEntries: splitLines(string(debug.Stack())),
					Detail:       "panic stacktrace",
				}
				st, _ = st.WithDetails(di)
				if logHook != nil {
					logHook(ctx, st)
				}
				err = st.Err()
			}
		}()

		resp, err = handler(ctx, req)
		if err == nil {
			return resp, nil
		}

		st := StatusFromError(err)
		if logHook != nil {
			logHook(ctx, st)
		}
		return nil, st.Err()
	}
}

// StreamServerInterceptor same behavior for streaming RPCs.
func StreamServerInterceptor(logHook func(ctx context.Context, st *gstatus.Status)) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		// Panic recovery
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[grpc] panic recovered in stream %s: %v", info.FullMethod, r)
				st := gstatus.New(codes.Internal, "Internal server error (panic)")
				di := &errdetails.DebugInfo{
					StackEntries: splitLines(string(debug.Stack())),
					Detail:       "panic stacktrace",
				}
				st, _ = st.WithDetails(di)
				if logHook != nil {
					logHook(ss.Context(), st)
				}
				err = st.Err()
			}
		}()

		err = handler(srv, ss)
		if err == nil {
			return nil
		}
		st := StatusFromError(err)
		if logHook != nil {
			logHook(ss.Context(), st)
		}
		return st.Err()
	}
}

// -------------- Helpers --------------

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	parts := strings.Split(s, "\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

/*

EXAMPLE USAGE:

func buildGRPCServer() *grpc.Server {
	lang := "fa-ir" // یا بر اساس context/metadata تعیین کن
	logHook := func(ctx context.Context, st *gstatus.Status) {
		// اینجا می‌تونی با zap لاگ کنی؛ نمونه ساده:
		log.Printf("[grpc] %s (%v)", st.Message(), st.Code())
	}

	return grpc.NewServer(
		grpc.ChainUnaryInterceptor(grpcerr.UnaryServerInterceptor(lang, logHook)),
		grpc.ChainStreamInterceptor(grpcerr.StreamServerInterceptor(lang, logHook)),
	)
}

*/
