// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build darwin

package darwin

import (
	"strings"
	"testing"
)

// TestSysctlUint64Live hw.memsize / hw.pagesize 物理量自洽
func TestSysctlUint64Live(t *testing.T) {
	total, err := sysctlUint64("hw.memsize")
	if nil != err {
		t.Fatalf("sysctlUint64(hw.memsize) failed: %v", err)
	}
	if 0 == total {
		t.Error("hw.memsize = 0, want > 0")
	}

	pageSize := readPageSize()
	if pageSize < 1<<12 || 0 != pageSize&(pageSize-1) {
		t.Errorf("pageSize = %d, want power of two >= 4096", pageSize)
	}
	t.Logf("hw.memsize=%d hw.pagesize=%d", total, pageSize)

	// 不存在的key必须返回错误, 而不是0值
	if _, err = sysctlUint64("hw.osmem_not_exist"); nil == err {
		t.Error("sysctlUint64(unknown key) = nil error, want error")
	}
}

// TestReadSwapUsageLive vm.swapusage 可解析(禁止swap时total/avail均为0)
func TestReadSwapUsageLive(t *testing.T) {
	total, avail, err := readSwapUsage()
	if nil != err {
		t.Fatalf("readSwapUsage failed: %v", err)
	}
	if avail > total {
		t.Errorf("swap avail(%d) > total(%d)", avail, total)
	}
	t.Logf("swap total=%d avail=%d", total, avail)
}

// TestReadLive darwin 真实采集: 总量/交换分区/进程RSS必须可用
func TestReadLive(t *testing.T) {
	stats, err := Read()
	if nil != err {
		t.Fatalf("Read failed: %v", err)
	}

	if 0 == stats.TotalPhys {
		t.Error("TotalPhys = 0, want > 0")
	}
	if stats.AvailPhys > stats.TotalPhys {
		t.Errorf("AvailPhys(%d) > TotalPhys(%d)", stats.AvailPhys, stats.TotalPhys)
	}
	if 0 == stats.ProcessRSS {
		t.Error("ProcessRSS = 0, want > 0 (getrusage)")
	}
	if !stats.SwapReported {
		t.Error("SwapReported = false, want true")
	}

	// 可用内存只在启用cgo时才有; 未启用时必须置 AvailUnknown 并由 partial error 说明
	if _, availErr := readPlatformAvail(readPageSize()); nil == availErr {
		if 0 == stats.AvailPhys {
			t.Error("cgo enabled but AvailPhys = 0, want > 0")
		}
		if nil != stats.Partial {
			t.Errorf("cgo enabled but partial error: %v", stats.Partial)
		}
	} else {
		if !stats.AvailUnknown || 0 != stats.AvailPhys {
			t.Errorf("cgo disabled: AvailUnknown=%v AvailPhys=%d, want true/0", stats.AvailUnknown, stats.AvailPhys)
		}
		if nil == stats.Partial || !strings.Contains(stats.Partial.Error(), "available memory") {
			t.Errorf("cgo disabled: partial = %v, want mentioning available memory", stats.Partial)
		}
	}
	t.Logf("os memory: total=%d avail=%d rss=%d swap=%d/%d",
		stats.TotalPhys, stats.AvailPhys, stats.ProcessRSS, stats.SwapTotal, stats.SwapAvail)
}
