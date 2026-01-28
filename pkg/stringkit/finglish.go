package stringkit

import (
	"strings"

	"github.com/mavihq/persian"
)

func ToEnglishDigits(arabic string) string {
	return persian.ToEnglishDigits(arabic)
}
func FixArabic(arabic string) string {
	return persian.FixArabic(arabic)
}

func Finglish(farsi string) (finglish string) {

	f := NewF2F()
	finglish = f.SimpleF2F(farsi)

	return
}

type f2F struct {
	Words  map[rune][]string
	Vowels []rune
}

func NewF2F() *f2F {
	f := &f2F{
		Words: map[rune][]string{
			'ا': {"a", "a"},
			'آ': {"a", "a"},
			'ئ': {"a"},
			'ء': {"a"},
			'ب': {"b"},
			'پ': {"p"},
			'ت': {"t"},
			'ث': {"s"},
			'ج': {"j"},
			'چ': {"ch"},
			'ح': {"h"},
			'خ': {"kh"},
			'د': {"d"},
			'ذ': {"z"},
			'ر': {"r"},
			'ز': {"z"},
			'ژ': {"zh"},
			'س': {"s"},
			'ش': {"sh"},
			'ص': {"s"},
			'ض': {"z"},
			'ط': {"t"},
			'ظ': {"z"},
			'ع': {"", "a"},
			'غ': {"gh"},
			'ف': {"f"},
			'ق': {"gh"},
			'ک': {"k"},
			'گ': {"g"},
			'ل': {"l"},
			'م': {"m"},
			'ن': {"n"},
			'و': {"v", "o"},
			'ه': {"h"},
			'ی': {"y", "i"},
			'ي': {"y", "i"},
		},
	}

	//f.Vowels = []rune{'ﺕَ', 'ﺕِ', 'ﺕُ'}
	//f.Words['ﺕَ'] = []string{"a", "a"}
	//f.Words['ﺕِ'] = []string{"e", "e"}
	//f.Words['ﺕُ'] = []string{"o", "o"}
	//f.Words['ﻁْ'] = []string{"."}

	return f
}

func (f *f2F) SimpleF2F(word string) string {
	result := ""
	state := 0
	wordsRunes := []rune(word)

	for i := 0; i < len(wordsRunes); i++ {
		ch := wordsRunes[i]
		if ch == ' ' {
			result += " "
		}

		_, ok := f.Words[ch]
		if !ok {
			continue
		}

		if f.Words[ch][0] == "." {
			state = 0
			continue
		}

		if state == 0 {
			result += f.Words[ch][0]
			state = 1
		} else if state == 1 {
			if len(f.Words[ch]) > 1 {
				result += f.Words[ch][1]
			} else {
				result += "a"
				i--
			}
			state = 2
		} else if state == 2 {
			result += f.Words[ch][0]
			state = 3
		} else if state == 3 {
			if len(f.Words[ch]) > 1 {
				result += f.Words[ch][1]
				state = 2
			} else {
				result += f.Words[ch][0]
				state = 4
			}
		} else if state == 4 {
			if len(f.Words[ch]) > 1 {
				result += f.Words[ch][1]
				state = 2
			} else {
				result += f.Words[ch][0]
				state = 5
			}
		} else if state >= 5 {
			if len(f.Words[ch]) > 1 {
				result += f.Words[ch][1]
				state = 2
			} else {
				result += f.Words[ch][0]
				state++
			}
		}
	}

	result = strings.ReplaceAll(result, "aa", "a")
	result = strings.ReplaceAll(result, "ao", "o")
	result = strings.ReplaceAll(result, "ae", "e")

	return result
}
