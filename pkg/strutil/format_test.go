// SPDX-License-Identifier: MIT
// Copyright (C) 2019 WuPeng <wup364@outlook.com>.

// 字符串处理工具

package strutil

import "testing"

func TestFormatDuration(t *testing.T) {
	for _, tc := range []struct {
		sec  int64
		want string
	}{
		{-5, "0s"},  // 时钟回拨
		{0, "0s"},   // 刚启动
		{59, "59s"}, // 不足一分钟不显示0m
		{65, "1m05s"},
		{3 * 60, "3m00s"},
		{3600, "1h00m"},
		{3*3600 + 7*60, "3h07m"},
		{25 * 3600, "1d1h"},
	} {
		if got := FormatDuration(tc.sec); got != tc.want {
			t.Errorf("FormatDuration(%d) = %q, want %q", tc.sec, got, tc.want)
		}
	}
}
