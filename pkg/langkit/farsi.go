package langkit

import (
	"github.com/mavihq/persian"
)

func ToEnglishDigits(arabic string) string {
	return persian.ToEnglishDigits(arabic)
}
func FixArabic(arabic string) string {
	return persian.FixArabic(arabic)
}
