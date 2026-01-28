package stringkit

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"math/big"
	"strconv"
	"strings"

	"gorm.io/datatypes"
)

//
// ────────────────────────────────
// 🔤 String Conversion Helpers
// ────────────────────────────────
//

// StringToInt safely converts string to int64.
func StringToInt(input string) int64 {
	res, err := strconv.ParseInt(strings.TrimSpace(input), 10, 64)
	if err != nil {
		return 0
	}
	return res
}

// StringToFloat safely converts string to float64.
func StringToFloat(value string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return f
}

// StringToBool safely converts string to bool.
func StringToBool(input string) bool {
	v, _ := strconv.ParseBool(strings.TrimSpace(input))
	return v
}

// StringToPointer converts a string into *string (nil if empty).
func StringToPointer(str string) *string {
	if strings.TrimSpace(str) == "" {
		return nil
	}
	return &str
}

// StringPointerToString converts *string → string safely.
func StringPointerToString(str *string) string {
	if str == nil {
		return ""
	}
	return *str
}

// NullableStringToProto converts sql.NullString safely to proto.
func NullableStringToProto(s *sql.NullString) string {
	if s != nil && s.Valid {
		return s.String
	}
	return ""
}

//
// ────────────────────────────────
// 🧹 String Cleaning & Trimming
// ────────────────────────────────
//

// StringTrim removes spaces, tabs, quotes, and line breaks.
func StringTrim(input string) string {
	replacer := strings.NewReplacer("\n", "", "\r", "", "\t", "", "\\n", "", "\\r", "", "\\t", "", "\"", "", " ", "")
	return strings.TrimSpace(replacer.Replace(input))
}

//
// ────────────────────────────────
// 📦 JSON & Map Helpers
// ────────────────────────────────
//

// ExtractString extracts a string from map safely.
func ExtractString(data map[string]interface{}, key string) (string, bool) {
	v, ok := data[key]
	if !ok || v == nil {
		return "", false
	}
	str, ok := v.(string)
	return str, ok
}

//
// ────────────────────────────────
// 🔀 Random Strings
// ────────────────────────────────
//

// GenerateRandomString returns uppercase A-Z0-9 random string.
func GenerateRandomString(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		result[i] = charset[n.Int64()]
	}
	return string(result)
}

// GenerateSimpleRandomString returns readable random string (no O/0/l/1 confusion).
func GenerateSimpleRandomString(length int) string {
	const charset = "abcdefghjkmnpqrstuvwxyz23456789"
	result := make([]byte, length)
	for i := range result {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		result[i] = charset[n.Int64()]
	}
	return string(result)
}

func ExtractMobileNumber(input string) string {
	input = ToEnglishDigits(input)
	return SeparateRightCharacter(input, 10)
}

func SeparateRightCharacter(input string, digit int) string {
	if len(input)-digit < 0 {
		return input
	}
	return input[len(input)-digit:]
}

func StructToMap(v any) map[string]any {
	b, _ := json.Marshal(v)

	var m map[string]any
	_ = json.Unmarshal(b, &m)

	return m
}

func JsonToStruct(data datatypes.JSON) string {
	resp, _ := json.Marshal(data)
	return string(resp)
}
