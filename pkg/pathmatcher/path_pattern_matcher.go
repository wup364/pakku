// SPDX-License-Identifier: MIT
// Copyright (C) 2025 WuPeng <wup364@outlook.com>.

package pathmatcher

import (
	"regexp"
	"strings"
)

// MatchPathPattern 匹配路径模式的工具函数
//
// 支持以下模式：
// - * : 匹配单层路径段(不包含斜杠), 例如 /a/b* 匹配 /a/bc 但不匹配 /a/bc/d
// - ** : 匹配任意层级路径段(包含斜杠), 例如 /a/b** 匹配 /a/bc 和 /a/bc/d
// - 精确匹配：无通配符时进行完全匹配
//
// 示例:
//
//	MatchPathPattern("/a/b*", "/a/bc")        // 返回 true
//	MatchPathPattern("/a/b*", "/a/bc/d")      // 返回 false
//	MatchPathPattern("/a/b**", "/a/bc/d")     // 返回 true
//	MatchPathPattern("/a/b*/e", "/a/bc/e")    // 返回 true
//	MatchPathPattern("/a/b**/e", "/a/bc/d/e") // 返回 true
func MatchPathPattern(pattern, path string) bool {
	// 确保路径以/开头
	if !strings.HasPrefix(pattern, "/") {
		pattern = "/" + pattern
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// 将模式转换为正则表达式
	regexPattern := patternToRegex(pattern)

	// 编译正则表达式
	re, err := regexp.Compile(regexPattern)
	if err != nil {
		return false
	}

	// 匹配URL
	return re.MatchString(strings.Trim(path, "/"))
}

// patternToRegex 将模式转换为正则表达式
func patternToRegex(pattern string) string {
	// 分割模式为路径段
	parts := strings.Split(strings.Trim(pattern, "/"), "/")

	// 构建正则表达式
	regexParts := make([]string, len(parts))
	for i, part := range parts {
		switch part {
		case "**":
			regexParts[i] = ".*"
		case "*":
			regexParts[i] = "[^/]*"
		default:
			// 转义特殊字符
			if strings.Contains(parts[i], "**") {
				regexParts[i] = strings.ReplaceAll(parts[i], "**", ".*")
			} else if strings.Contains(parts[i], "*") {
				regexParts[i] = strings.ReplaceAll(parts[i], "*", "[^/]*")
			} else {
				regexParts[i] = parts[i]
			}
		}
	}

	// 组合正则表达式
	regexPattern := strings.Join(regexParts, "/")

	// 添加开始和结束标记
	return "^" + regexPattern + "$"
}
