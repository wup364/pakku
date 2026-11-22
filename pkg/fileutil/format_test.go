// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

package fileutil

import (
	"math"
	"strings"
	"testing"
)

// TestFormatFileSizeU 无符号字节数单位换算
func TestFormatFileSizeU(t *testing.T) {
	kib := uint64(1024)
	for _, tc := range []struct {
		value uint64
		want  string
	}{
		{0, "0.00B"},
		{999, "999.00B"},
		{1023, "1023.00B"},
		{kib, "1.00KB"},
		{kib + kib/2, "1.50KB"},
		{kib * kib, "1.00MB"},
		{kib * kib * kib, "1.00GB"},
		{kib * kib * kib * kib, "1.00TB"},
		{kib * kib * kib * kib * kib, "1.00PB"},
		{kib * kib * kib * kib * kib * kib, "1.00EB"},
		{math.MaxUint64, "16.00EB"},
	} {
		if got := FormatFileSizeU(tc.value); got != tc.want {
			t.Errorf("FormatFileSizeU(%d) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

// TestFormatFileSize 有符号入口: 非负与 FormatFileSizeU 一致, 负数带符号
func TestFormatFileSize(t *testing.T) {
	if got := FormatFileSize(1536); got != "1.50KB" {
		t.Errorf("FormatFileSize(1536) = %q, want 1.50KB", got)
	}
	if got := FormatFileSize(-1536); got != "-1.50KB" {
		t.Errorf("FormatFileSize(-1536) = %q, want -1.50KB", got)
	}
	// MinInt64 取负不溢出
	if got := FormatFileSize(math.MinInt64); !strings.HasPrefix(got, "-") || !strings.HasSuffix(got, "EB") {
		t.Errorf("FormatFileSize(MinInt64) = %q, want negative EB", got)
	}
}
