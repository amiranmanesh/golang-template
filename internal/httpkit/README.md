# httpkit - TODO: Refactor Required

⚠️ **This package currently has internal dependencies and needs refactoring.**

## Current Issues

This package depends on:
- `hubchain/pkg/logger`
- `hubchain/pkg/customerrors`
- `hubchain/pkg/errkit`

## Recommended Actions

### Option 1: Move to `internal/` (Recommended)
Since this package is tightly coupled with project-specific concerns (logging, custom errors, APM), it's better suited for `internal/httpkit/`.

### Option 2: Refactor to be Independent

If you want to keep it in `pkg/`, refactor as follows:

1. **Define Logger Interface**:
```go
type Logger interface {
    Debug(ctx context.Context, msg string, args ...interface{})
    Info(ctx context.Context, msg string, args ...interface{})
    Error(ctx context.Context, err error)
}
```

2. **Define Error Handler Interface**:
```go
type ErrorHandler interface {
    HandleError(err error) error
}
```

3. **Remove customerrors dependency**:
```go
// Instead of customerrors.XYZ
var (
    ErrTimeout = errors.New("request timeout")
    ErrInvalidResponse = errors.New("invalid response")
)
```

4. **Make metrics optional**:
```go
type MetricsCollector interface {
    RecordRequest(url string, status int, duration time.Duration)
}
```

## Usage After Refactoring

```go
client := httpkit.NewClient(httpkit.Options{
    Logger: myLogger,
    ErrorHandler: myErrorHandler,
    Metrics: myMetricsCollector,
})
```

---

**Decision needed**: Choose Option 1 or Option 2 and implement accordingly.
