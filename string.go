package strkit

import (
	"strings"
	"unicode/utf8"
)

// Sub 从指定位置开始提取指定长度的子字符串
func Sub(s string, start, length int) string {
	if s == "" || start < 0 || length <= 0 {
		return ""
	}

	var end = start + length
	if end < start {
		return ""
	}
	return pick(s, start, end)
}

// Between 提取两个位置之间的子字符串(闭合区间)
func Between(s string, start, end int) string {
	if s == "" || start < 0 || end < start {
		return ""
	}
	return pick(s, start, end+1)
}

// Count 返回字符数量
func Count(s string) int {
	return utf8.RuneCountInString(s)
}

// Limit 按字符数量截断字符串
func Limit(s string, length int) string {
	if s == "" || length <= 0 {
		return ""
	}
	if length >= len(s) {
		return s
	}

	var count int
	for index := range s {
		if count == length {
			return s[:index]
		}
		count++
	}
	return s
}

// Left 返回字符串左侧指定数量的字符
func Left(s string, length int) string {
	return Limit(s, length)
}

// Right 返回字符串右侧指定数量的字符
func Right(s string, length int) string {
	if s == "" || length <= 0 {
		return ""
	}

	var start = len(s)
	for count := 0; count < length; count++ {
		if start <= 0 {
			return s
		}
		_, size := utf8.DecodeLastRuneInString(s[:start])
		start -= size
	}
	return s[start:]
}

// At 返回字符串中指定位置的字符
func At(s string, index int) string {
	if s == "" || index < 0 {
		return ""
	}

	var start = -1
	var count int
	for offset := range s {
		if count == index {
			start = offset
		}
		if count == index+1 {
			return s[start:offset]
		}
		count++
	}
	if start >= 0 {
		return s[start:]
	}
	return ""
}

// Index 返回子字符串在字符串中第一次出现的位置
// 如果字符串为空或子字符串不存在，返回 -1
func Index(s string, substr string) int {
	if substr == "" {
		return -1
	}
	if s == "" {
		return -1
	}

	var index = strings.Index(s, substr)
	if index < 0 {
		return index
	}
	return utf8.RuneCountInString(s[:index])
}

// LastIndex 返回子字符串在字符串中最后一次出现的位置
// 如果字符串为空或子字符串不存在，返回 -1
func LastIndex(s string, substr string) int {
	if substr == "" {
		return -1
	}
	if s == "" {
		return -1
	}

	var index = strings.LastIndex(s, substr)
	if index < 0 {
		return index
	}
	return utf8.RuneCountInString(s[:index])
}

func pick(s string, start, end int) string {
	var startByte = -1
	var count int
	for offset := range s {
		if count == start {
			startByte = offset
		}
		if count == end {
			if startByte < 0 {
				return ""
			}
			return s[startByte:offset]
		}
		count++
	}
	if startByte >= 0 {
		return s[startByte:]
	}
	return ""
}
