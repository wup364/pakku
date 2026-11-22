// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build windows

package windows

import (
	"testing"
	"unsafe"

	"github.com/wup364/pakku/pkg/fileutil"
)

// TestWindowsStructLayout Win32结构体大小/对齐断言(手写绑定最易出错的地方)
func TestWindowsStructLayout(t *testing.T) {
	// MEMORYSTATUSEX: 2个DWORD + 7个ULONGLONG
	if want := uintptr(64); unsafe.Sizeof(memoryStatusEx{}) != want {
		t.Errorf("sizeof(memoryStatusEx) = %d, want %d", unsafe.Sizeof(memoryStatusEx{}), want)
	}
	if want := unsafe.Sizeof(uint64(0)); unsafe.Alignof(memoryStatusEx{}.totalPhys) != want {
		t.Errorf("alignof(totalPhys) = %d, want %d", unsafe.Alignof(memoryStatusEx{}.totalPhys), want)
	}
	if want := uintptr(8); unsafe.Offsetof(memoryStatusEx{}.totalPhys) != want {
		t.Errorf("offsetof(totalPhys) = %d, want %d", unsafe.Offsetof(memoryStatusEx{}.totalPhys), want)
	}

	// PROCESS_MEMORY_COUNTERS: 2个DWORD + 8个SIZE_T (x64为72, x86为40)
	if want, got := uintptr(8+8*unsafe.Sizeof(uintptr(0))), unsafe.Sizeof(processMemoryCounters{}); got != want {
		t.Errorf("sizeof(processMemoryCounters) = %d, want %d", got, want)
	}
}

// TestReadProcessWorkingSetLive 真实读取本进程工作集
func TestReadProcessWorkingSetLive(t *testing.T) {
	rss, err := readProcessWorkingSet()
	if nil != err {
		t.Fatalf("readProcessWorkingSet failed: %v", err)
	}
	if 0 == rss {
		t.Error("working set = 0, want > 0")
	}
	t.Logf("process working set: %d bytes (%s)", rss, fileutil.FormatFileSizeU(rss))
}

// TestWindowsSwapFields windows 必须报告交换分区(页面文件)字段
func TestWindowsSwapFields(t *testing.T) {
	stats, err := Read()
	if nil != err {
		t.Fatalf("Read failed: %v", err)
	}
	if !stats.SwapReported {
		t.Fatal("SwapReported = false, want true on windows")
	}
	if stats.SwapAvail > stats.SwapTotal {
		t.Errorf("SwapAvail(%d) > SwapTotal(%d)", stats.SwapAvail, stats.SwapTotal)
	}
	t.Logf("page file: total=%d avail=%d", stats.SwapTotal, stats.SwapAvail)
}
