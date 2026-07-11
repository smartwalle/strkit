package strkit_test

import (
	"testing"

	"github.com/smartwalle/strkit"
)

func TestString_Sub(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		start    int
		length   int
		expected string
	}{
		{"正常情况", "Hello世界", 0, 5, "Hello"},
		{"包含中文", "Hello世界", 5, 2, "世界"},
		{"边界情况", "Hello世界", 0, 10, "Hello世界"},
		{"空字符串", "", 0, 5, ""},
		{"负起始位置", "Hello", -1, 3, ""},
		{"负长度", "Hello", 0, -1, ""},
		{"零长度", "Hello", 0, 0, ""},
		{"起始位置超出范围", "Hello", 10, 3, ""},
		{"长度超出范围", "Hello", 0, 10, "Hello"},
		{"起始位置等于字符串长度", "Hello", 5, 3, ""},
		{"emoji测试", "Hello👋世界", 5, 2, "👋世"},
		{"混合字符", "Hello👋世界", 0, 7, "Hello👋世"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.Sub(tt.s, tt.start, tt.length)
			if result != tt.expected {
				t.Errorf("Sub(%q, %d, %d) = %q, 期望 %q", tt.s, tt.start, tt.length, result, tt.expected)
			}
		})
	}
}

func TestString_Between(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		start    int
		end      int
		expected string
	}{
		{"正常情况", "Hello世界", 0, 4, "Hello"},
		{"包含中文", "Hello世界", 5, 6, "世界"},
		{"边界情况", "Hello世界", 0, 6, "Hello世界"},
		{"空字符串", "", 0, 5, ""},
		{"负起始位置", "Hello", -1, 3, ""},
		{"结束位置小于起始位置", "Hello", 3, 2, ""},
		{"起始位置等于结束位置", "Hello", 2, 2, "l"},
		{"起始位置超出范围", "Hello", 10, 12, ""},
		{"结束位置超出范围", "Hello", 0, 4, "Hello"},
		{"emoji测试", "Hello👋世界", 5, 6, "👋世"},
		{"混合字符", "Hello👋世界", 0, 7, "Hello👋世界"},
		{"单字符提取", "Hello", 1, 1, "e"},
		{"边界字符", "Hello", 0, 0, "H"},
		{"边界字符末尾", "Hello", 4, 4, "o"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.Between(tt.s, tt.start, tt.end)
			if result != tt.expected {
				t.Errorf("Between(%q, %d, %d) = %q, 期望 %q", tt.s, tt.start, tt.end, result, tt.expected)
			}
		})
	}
}

func TestString_Count(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		expected int
	}{
		{"英文字符", "Hello", 5},
		{"中文字符", "世界", 2},
		{"混合字符", "Hello世界", 7},
		{"空字符串", "", 0},
		{"emoji", "👋🌍", 2},
		{"混合emoji", "Hello👋世界", 8},
		{"特殊字符", "Hello, 世界!", 10},
		{"数字", "12345", 5},
		{"空格", "   ", 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.Count(tt.s)
			if result != tt.expected {
				t.Errorf("Count(%q) = %d, 期望 %d", tt.s, result, tt.expected)
			}
		})
	}
}

func TestString_StringLimit(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		length   int
		expected string
	}{
		{"英文截断", "Hello", 3, "Hel"},
		{"中文截断", "你好世界", 2, "你好"},
		{"混合字符截断", "Hello世界", 6, "Hello世"},
		{"emoji截断", "👋🌍🌎", 2, "👋🌍"},
		{"混合emoji截断", "Hello👋世界", 6, "Hello👋"},
		{"长度等于字符串长度", "Hello", 5, "Hello"},
		{"长度超过字符串长度", "Hello", 10, "Hello"},
		{"空字符串", "", 5, ""},
		{"零长度", "Hello", 0, ""},
		{"负长度", "Hello", -1, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.Limit(tt.s, tt.length)
			if result != tt.expected {
				t.Errorf("StringLimit(%q, %d) = %q, 期望 %q", tt.s, tt.length, result, tt.expected)
			}
		})
	}
}

func TestString_Left(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		length   int
		expected string
	}{
		{"英文", "Hello", 2, "He"},
		{"中文", "你好世界", 2, "你好"},
		{"混合字符", "Hello世界", 6, "Hello世"},
		{"emoji", "👋🌍🌎", 2, "👋🌍"},
		{"长度超过字符串长度", "Hello", 10, "Hello"},
		{"空字符串", "", 2, ""},
		{"零长度", "Hello", 0, ""},
		{"负长度", "Hello", -1, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.Left(tt.s, tt.length)
			if result != tt.expected {
				t.Errorf("Left(%q, %d) = %q, 期望 %q", tt.s, tt.length, result, tt.expected)
			}
		})
	}
}

func TestString_Right(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		length   int
		expected string
	}{
		{"英文", "Hello", 2, "lo"},
		{"中文", "你好世界", 2, "世界"},
		{"混合字符", "Hello世界", 2, "世界"},
		{"emoji", "👋🌍🌎", 2, "🌍🌎"},
		{"长度超过字符串长度", "Hello", 10, "Hello"},
		{"空字符串", "", 2, ""},
		{"零长度", "Hello", 0, ""},
		{"负长度", "Hello", -1, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.Right(tt.s, tt.length)
			if result != tt.expected {
				t.Errorf("Right(%q, %d) = %q, 期望 %q", tt.s, tt.length, result, tt.expected)
			}
		})
	}
}

func TestString_At(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		index    int
		expected string
	}{
		{"英文", "Hello", 1, "e"},
		{"中文", "你好世界", 1, "好"},
		{"混合字符", "Hello世界", 5, "世"},
		{"emoji", "Hello👋世界", 5, "👋"},
		{"空字符串", "", 0, ""},
		{"负位置", "Hello", -1, ""},
		{"位置超出范围", "Hello", 10, ""},
		{"位置等于字符串长度", "Hello", 5, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.At(tt.s, tt.index)
			if result != tt.expected {
				t.Errorf("At(%q, %d) = %q, 期望 %q", tt.s, tt.index, result, tt.expected)
			}
		})
	}
}

func TestString_Index(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		substr   string
		expected int
	}{
		{"基本查找", "Hello世界", "Hello", 0},
		{"查找中文", "Hello世界", "世界", 5},
		{"查找混合字符", "Hello世界", "o世", 4},
		{"查找单个字符", "Hello世界", "e", 1},
		{"查找emoji", "Hello👋世界", "👋", 5},
		{"查找混合emoji", "Hello👋世界", "👋世", 5},
		{"查找不存在的字符串", "Hello世界", "xyz", -1},
		{"空字符串查找", "", "Hello", -1},
		{"在空字符串中查找空字符串", "", "", -1},
		{"在非空字符串中查找空字符串", "Hello", "", -1},
		{"查找长度大于主字符串", "Hello", "HelloWorld", -1},
		{"查找重复字符", "HelloHello", "Hello", 0},
		{"查找重复字符第二次出现", "HelloHello", "lo", 3},
		{"查找特殊字符", "Hello, 世界!", "世界", 7},
		{"查找数字", "Hello123世界", "123", 5},
		{"查找空格", "Hello 世界", " ", 5},
		{"查找多个空格", "Hello  世界", "  ", 5},
		{"查找中文字符串", "你好世界", "好世", 1},
		{"查找emoji字符串", "👋🌍🌎", "🌍", 1},
		{"查找混合emoji和文字", "Hello👋🌍世界", "👋🌍", 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.Index(tt.s, tt.substr)
			if result != tt.expected {
				t.Errorf("Index(%q, %q) = %d, 期望 %d", tt.s, tt.substr, result, tt.expected)
			}
		})
	}
}

func TestString_LastIndex(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		substr   string
		expected int
	}{
		{"基本查找", "HelloHello", "Hello", 5},
		{"查找中文", "你好世界你好", "你好", 4},
		{"查找混合字符", "Hello世界Hello世界", "世界", 12},
		{"查找emoji", "👋🌍🌎🌍", "🌍", 3},
		{"查找混合emoji和文字", "Hello👋世界👋", "👋", 8},
		{"查找不存在的字符串", "Hello世界", "xyz", -1},
		{"空字符串查找", "", "Hello", -1},
		{"在空字符串中查找空字符串", "", "", -1},
		{"在非空字符串中查找空字符串", "Hello", "", -1},
		{"查找长度大于主字符串", "Hello", "HelloWorld", -1},
		{"查找空格", "Hello 世界 Hello", " ", 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strkit.LastIndex(tt.s, tt.substr)
			if result != tt.expected {
				t.Errorf("LastIndex(%q, %q) = %d, 期望 %d", tt.s, tt.substr, result, tt.expected)
			}
		})
	}
}
