package numberkit

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"time"
)

//
// ────────────────────────────────
// 🔢 Conversions
// ────────────────────────────────
//

// ExtractNumeric converts any numeric type or numeric string into int64.
func ExtractNumeric(value interface{}) int64 {
	switch v := value.(type) {
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case float32:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(v, 10, 64)
		return n
	default:
		return 0
	}
}

// NumberToString converts any numeric type to string.
func NumberToString[T int | int32 | int64 | float32 | float64](value T) string {
	return strconv.FormatFloat(float64(value), 'f', -1, 64)
}

// FloatRound rounds a float64 to n decimal places.
func FloatRound(val float64, precision int) float64 {
	pow := math.Pow(10, float64(precision))
	return math.Round(val*pow) / pow
}

// FloatEquals compares two float64 with tolerance.
func FloatEquals(a, b, epsilon float64) bool {
	return math.Abs(a-b) < epsilon
}

//
// ────────────────────────────────
// 🧮 Safe Math Operations
// ────────────────────────────────
//

// SafeDivide returns a/b safely; returns 0 if b == 0.
func SafeDivide(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// PercentOf returns percentage (part of total * 100).
func PercentOf(part, total float64) float64 {
	if total == 0 {
		return 0
	}
	return (part / total) * 100
}

//
// ────────────────────────────────
// 🎲 Random Number Utilities
// ────────────────────────────────
//

// GenerateRandomNumber returns a numeric string with given digit count.
func GenerateRandomNumber(digits int) string {
	if digits <= 0 {
		digits = 1
	}
	min := int(math.Pow10(digits - 1))
	max := int(math.Pow10(digits)) - 1
	rand.New(rand.NewSource(time.Now().UnixNano()))
	return strconv.Itoa(rand.Intn(max-min+1) + min)
}

// RandInt returns random integer with N digits.
func RandInt(digits int) int64 {
	if digits <= 0 {
		return 0
	}
	min := int64(math.Pow10(digits - 1))
	max := int64(math.Pow10(digits)) - 1
	return rand.Int63n(max-min+1) + min
}

// RandRange returns a random int64 between min and max (inclusive).
func RandRange(min, max int64) int64 {
	if max <= min {
		return min
	}
	return rand.Int63n(max-min+1) + min
}

// RandFloatRange returns a random float64 between min and max.
func RandFloatRange(min, max float64) float64 {
	if max <= min {
		return min
	}
	return min + rand.Float64()*(max-min)
}

//
// ────────────────────────────────
// 🧾 Formatting / Representation
// ────────────────────────────────
//

// FormatWithCommas formats an integer with thousand separators (e.g. 12,345,678).
func FormatWithCommas(num int64) string {
	s := strconv.FormatInt(num, 10)
	n := len(s)
	if n <= 3 {
		return s
	}
	mod := n % 3
	var parts []string
	if mod > 0 {
		parts = append(parts, s[:mod])
	}
	for i := mod; i < n; i += 3 {
		parts = append(parts, s[i:i+3])
	}
	return fmt.Sprintf("%s", joinWithComma(parts))
}

// joinWithComma joins string slice with commas.
func joinWithComma(parts []string) string {
	result := parts[0]
	for _, p := range parts[1:] {
		result += "," + p
	}
	return result
}
