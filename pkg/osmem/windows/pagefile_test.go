// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

package windows

import (
	"testing"
)

// TestPageFileToSwap Win32页面文件提交量换算为纯交换区语义
func TestPageFileToSwap(t *testing.T) {
	gb := uint64(1) << 30
	for _, tc := range []struct {
		name                 string
		totalPF, availPF     uint64
		phys, availPhys      uint64
		wantTotal, wantAvail uint64
	}{
		{"有页面文件", 24 * gb, 12 * gb, 16 * gb, 10 * gb, 8 * gb, 2 * gb},
		{"禁用页面文件", 16 * gb, 10 * gb, 16 * gb, 10 * gb, 0, 0},
		{"页面文件已用满", 24 * gb, 10 * gb, 16 * gb, 10 * gb, 8 * gb, 0},
		{"提交量小于物理内存(异常)", 8 * gb, 4 * gb, 16 * gb, 2 * gb, 0, 0},
		{"可用余量大于页面文件(异常)", 24 * gb, 30 * gb, 16 * gb, 1 * gb, 8 * gb, 8 * gb},
	} {
		t.Run(tc.name, func(t *testing.T) {
			total, avail := pageFileToSwap(tc.totalPF, tc.availPF, tc.phys, tc.availPhys)
			if total != tc.wantTotal || avail != tc.wantAvail {
				t.Errorf("pageFileToSwap() = (%d, %d), want (%d, %d)", total, avail, tc.wantTotal, tc.wantAvail)
			}
			if avail > total {
				t.Errorf("swapAvail(%d) > swapTotal(%d)", avail, total)
			}
		})
	}
}
