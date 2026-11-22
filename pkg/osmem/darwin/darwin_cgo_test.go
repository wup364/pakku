// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build darwin && cgo

package darwin

import (
	"testing"
)

// TestReadPlatformAvailLive mach host_statistics64 采集可用内存
func TestReadPlatformAvailLive(t *testing.T) {
	pageSize := readPageSize()
	avail, err := readPlatformAvail(pageSize)
	if nil != err {
		t.Fatalf("readPlatformAvail failed: %v", err)
	}
	if 0 == avail {
		t.Error("avail = 0, want > 0")
	}

	total, err := sysctlUint64("hw.memsize")
	if nil != err {
		t.Fatalf("sysctlUint64(hw.memsize) failed: %v", err)
	}
	if avail > total {
		t.Errorf("avail(%d) > total(%d)", avail, total)
	}
	t.Logf("pageSize=%d avail=%d total=%d", pageSize, avail, total)
}
