package sqlkit

import (
	"database/sql"
	"time"
)

//
// ────────────────────────────────────────────────
// 🔢 Section 1 — Null Type Builders
// ────────────────────────────────────────────────
//

// NullInt64 safely wraps int64 into sql.NullInt64.
func NullInt64(i int64) sql.NullInt64 {
	return sql.NullInt64{Int64: i, Valid: i != 0}
}

// NullFloat64 safely wraps float64 into sql.NullFloat64.
func NullFloat64(f float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: f, Valid: f != 0}
}

// NullString safely wraps string into sql.NullString.
func NullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: len(s) > 0}
}

// NullBool safely wraps bool into sql.NullBool.
func NullBool(b bool) sql.NullBool {
	return sql.NullBool{Bool: b, Valid: true}
}

// NullTime safely wraps time.Time into sql.NullTime.
func NullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: !t.IsZero()}
}

//
// ────────────────────────────────────────────────
// 🧩 Section 2 — Pointer Builders
// ────────────────────────────────────────────────
//

// NullStringPointer returns *sql.NullString or nil.
func NullStringPointer(s string) *sql.NullString {
	if s == "" {
		return nil
	}
	val := sql.NullString{String: s, Valid: true}
	return &val
}

// NullInt64Pointer returns *sql.NullInt64 or nil.
func NullInt64Pointer(i int64) *sql.NullInt64 {
	if i == 0 {
		return nil
	}
	val := sql.NullInt64{Int64: i, Valid: true}
	return &val
}

// NullFloat64Pointer returns *sql.NullFloat64 or nil.
func NullFloat64Pointer(f float64) *sql.NullFloat64 {
	if f == 0 {
		return nil
	}
	val := sql.NullFloat64{Float64: f, Valid: true}
	return &val
}

// NullTimePointer returns *sql.NullTime or nil.
func NullTimePointer(t time.Time) *sql.NullTime {
	if t.IsZero() {
		return nil
	}
	val := sql.NullTime{Time: t, Valid: true}
	return &val
}

//
// ────────────────────────────────────────────────
// 🔁 Section 3 — Converters (Null → Go Types)
// ────────────────────────────────────────────────
//

// ToInt64 converts sql.NullInt64 to int64.
func ToInt64(n sql.NullInt64) int64 {
	if n.Valid {
		return n.Int64
	}
	return 0
}

// ToFloat64 converts sql.NullFloat64 to float64.
func ToFloat64(n sql.NullFloat64) float64 {
	if n.Valid {
		return n.Float64
	}
	return 0
}

// ToString converts sql.NullString to string.
func ToString(n sql.NullString) string {
	if n.Valid {
		return n.String
	}
	return ""
}

// ToBool converts sql.NullBool to bool.
func ToBool(n sql.NullBool) bool {
	if n.Valid {
		return n.Bool
	}
	return false
}

// ToTime converts sql.NullTime to time.Time.
func ToTime(n sql.NullTime) time.Time {
	if n.Valid {
		return n.Time
	}
	return time.Time{}
}

//
// ────────────────────────────────────────────────
// 🧱 Section 4 — Helpers
// ────────────────────────────────────────────────
//

// IsNull checks if a sql.Null* value is invalid (NULL).
func IsNull(value any) bool {
	switch v := value.(type) {
	case sql.NullString:
		return !v.Valid
	case sql.NullInt64:
		return !v.Valid
	case sql.NullFloat64:
		return !v.Valid
	case sql.NullBool:
		return !v.Valid
	case sql.NullTime:
		return !v.Valid
	default:
		return value == nil
	}
}

// FromPointer safely converts a *string or *int64 to sql.Null* automatically.
func FromPointer[T any](ptr *T) any {
	if ptr == nil {
		return nil
	}

	switch v := any(*ptr).(type) {
	case string:
		return sql.NullString{String: v, Valid: len(v) > 0}
	case int64:
		return sql.NullInt64{Int64: v, Valid: v != 0}
	case float64:
		return sql.NullFloat64{Float64: v, Valid: v != 0}
	case bool:
		return sql.NullBool{Bool: v, Valid: true}
	case time.Time:
		return sql.NullTime{Time: v, Valid: !v.IsZero()}
	default:
		return nil
	}
}
