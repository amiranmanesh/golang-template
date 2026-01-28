package validationkit

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

// Common validation errors
var (
	ErrInvalidArgument = errors.New("invalid argument")
	ErrEmptyValue      = errors.New("empty value")
	ErrNegativeValue   = errors.New("negative value")
)

//
// ────────────────────────────────────────────────
// ✅ Base Validation Utilities
// ────────────────────────────────────────────────
//

// ValidateNonEmpty checks if all provided values are non-empty or non-zero.
// Supports numbers, strings, slices, maps, arrays.
// Returns InvalidArgument if any is empty or zero.
func ValidateNonEmpty(values ...any) error {
	for _, v := range values {
		switch val := v.(type) {
		case int, int8, int16, int32, int64:
			if toInt64(val) == 0 {
				return ErrEmptyValue
			}
		case uint, uint8, uint16, uint32, uint64:
			if toUint64(val) == 0 {
				return ErrEmptyValue
			}
		case float32, float64:
			if toFloat64(val) == 0 {
				return ErrEmptyValue
			}
		case string:
			if strings.TrimSpace(val) == "" {
				return ErrEmptyValue
			}
		default:
			if isEmptyCollection(val) {
				return ErrEmptyValue
			}
		}
	}
	return nil
}

// ValidateNonNegative checks that all values are strictly positive ( > 0 ).
func ValidateNonNegative(values ...int64) error {
	for _, v := range values {
		if v <= 0 {
			return ErrNegativeValue
		}
	}
	return nil
}

//
// ────────────────────────────────────────────────
// 📧 Email & Mobile Validation
// ────────────────────────────────────────────────
//

// ValidateEmail checks if an email address is syntactically valid.
func ValidateEmail(email string) bool {
	email = strings.TrimSpace(email)
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

// ValidateMobile checks if a string is a valid mobile number (Iran format).
// Examples: 09123456789, +989123456789
func ValidateMobile(mobile string) bool {
	mobile = strings.TrimSpace(mobile)
	re := regexp.MustCompile(`^(?:\+98|0)?9\d{9}$`)
	return re.MatchString(mobile)
}

//
// ────────────────────────────────────────────────
// 🆔 National Code / UUID / Date
// ────────────────────────────────────────────────
//

// ValidateNationalCode checks Iranian national code validity.
func ValidateNationalCode(code string) bool {
	code = strings.TrimSpace(code)
	if len(code) != 10 {
		return false
	}
	if allCharsEqual(code) {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		digit := int(code[i] - '0')
		sum += digit * (10 - i)
	}
	rem := sum % 11
	checkDigit := int(code[9] - '0')
	if rem < 2 {
		return checkDigit == rem
	}
	return checkDigit == 11-rem
}

// ValidateUUID checks if string is a valid UUID.
func ValidateUUID(id string) bool {
	_, err := uuid.Parse(strings.TrimSpace(id))
	return err == nil
}

// ValidatePastDate checks if given time is before now.
func ValidatePastDate(t time.Time) bool {
	return !t.IsZero() && t.Before(time.Now())
}

// ValidateFutureDate checks if given time is after now.
func ValidateFutureDate(t time.Time) bool {
	return !t.IsZero() && t.After(time.Now())
}

//
// ────────────────────────────────────────────────
// 🔡 Character / Text Rules
// ────────────────────────────────────────────────
//

// ValidateAlpha checks that string only contains letters.
func ValidateAlpha(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return len(strings.TrimSpace(s)) > 0
}

// ValidateAlphanumeric checks that string contains only letters or numbers.
func ValidateAlphanumeric(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return len(strings.TrimSpace(s)) > 0
}

// ValidateMinMaxLength ensures string length is between min and max (inclusive).
func ValidateMinMaxLength(s string, min, max int) bool {
	length := len(strings.TrimSpace(s))
	return length >= min && length <= max
}

func Contains[T comparable](elems []T, elem T) bool {
	for _, e := range elems {
		if elem == e {
			return true
		}
	}
	return false
}

func AllEqual[T comparable](target T, values ...T) bool {
	for _, value := range values {
		if value != target {
			return false
		}
	}
	return true
}

//
// ────────────────────────────────────────────────
// 🧩 Internal Helpers
// ────────────────────────────────────────────────
//

func toInt64(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int8:
		return int64(n)
	case int16:
		return int64(n)
	case int32:
		return int64(n)
	case int64:
		return n
	default:
		return 0
	}
}

func toUint64(v any) uint64 {
	switch n := v.(type) {
	case uint:
		return uint64(n)
	case uint8:
		return uint64(n)
	case uint16:
		return uint64(n)
	case uint32:
		return uint64(n)
	case uint64:
		return n
	default:
		return 0
	}
}

func toFloat64(v any) float64 {
	switch n := v.(type) {
	case float32:
		return float64(n)
	case float64:
		return n
	default:
		return 0
	}
}

func isEmptyCollection(v any) bool {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return rv.Len() == 0
	default:
		return false
	}
}

func allCharsEqual(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}
