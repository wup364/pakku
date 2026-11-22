package pathmatcher

import (
	"fmt"
	"testing"
)

func TestMatchURL(t *testing.T) {
	// 测试用例
	testCases := []struct {
		pattern string
		url     string
		expect  bool
	}{
		{"/a/b*", "/a/bc", true},
		{"/a/b*", "/a/bc/d", false},
		{"/a/b**", "/a/bc", true},
		{"/a/b**", "/a/bc/d", true},
		{"/a/b*/e", "/a/bc/e", true},
		{"/a/b*/e", "/a/bc/d/e", false},
		{"/a/b**/e", "/a/bc/e", true},
		{"/a/b**/e", "/a/bc/d/e", true},
		{"/a/b/c", "/a/b/c", true},
		{"/a/b/c", "/a/b/d", false},
		{"/a/b/*", "/a/b/c", true},
		{"/a/b/*", "/a/b/c/d", false},
	}

	fmt.Println("URL匹配测试结果:")
	fmt.Println("================")

	for _, tc := range testCases {
		result := MatchPathPattern(tc.pattern, tc.url)
		status := "✓"
		if result != tc.expect {
			status = "✗"
		}
		fmt.Printf("%s Pattern: %-15s URL: %-15s Expected: %-5t Got: %-5t\n",
			status, tc.pattern, tc.url, tc.expect, result)
	}
}
