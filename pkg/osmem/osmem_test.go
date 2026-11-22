// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

package osmem

import (
	"errors"
	"strings"
	"testing"

	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

// TestToOsMemStats 派生字段计算(只有字节数与百分比)
func TestToOsMemStats(t *testing.T) {
	stats := toOsMemStats(raw.Stats{
		TotalPhys:    1000 << 20,
		AvailPhys:    250 << 20,
		ProcessRSS:   100 << 20,
		SwapTotal:    500 << 20,
		SwapAvail:    400 << 20,
		SwapReported: true,
	})

	if stats.Total != 1000<<20 || stats.Used != 750<<20 || stats.Avail != 250<<20 {
		t.Errorf("byte fields mismatch: %+v", stats)
	}
	if stats.UsedPercent != 75 {
		t.Errorf("UsedPercent = %v, want 75", stats.UsedPercent)
	}
	if stats.Rss != 100<<20 {
		t.Errorf("Rss = %d, want %d", stats.Rss, 100<<20)
	}
	if !stats.Swap.Supported {
		t.Error("Swap.Supported = false, want true")
	}
	if stats.Swap.Total != 500<<20 || stats.Swap.Used != 100<<20 || stats.Swap.Avail != 400<<20 {
		t.Errorf("swap byte fields mismatch: %+v", stats.Swap)
	}
	if stats.Swap.UsedPercent != 20 {
		t.Errorf("Swap.UsedPercent = %v, want 20", stats.Swap.UsedPercent)
	}
	if stats.Platform != osMemPlatform {
		t.Errorf("Platform = %q, want %q", stats.Platform, osMemPlatform)
	}
	if stats.ReadAt.IsZero() {
		t.Error("ReadAt should be set")
	}
	if stats.Clamped {
		t.Error("Clamped = true, want false for consistent input")
	}

	// 平台未提供交换分区信息时 Swap.Supported=false 且相关字段为零值
	noSwap := toOsMemStats(raw.Stats{TotalPhys: 1000 << 20, AvailPhys: 500 << 20})
	if noSwap.Swap.Supported || 0 != noSwap.Swap.Total || 0 != noSwap.Swap.UsedPercent {
		t.Errorf("swap fields should be zero when platform provides none: %+v", noSwap.Swap)
	}
	if 0 != noSwap.Rss {
		t.Errorf("Rss = %d, want 0 when RSS unavailable", noSwap.Rss)
	}

	// 有 swap 但容量为0: 报告为已支持且总量为0, 与"平台未报告"区分
	zeroSwap := toOsMemStats(raw.Stats{TotalPhys: 1 << 30, AvailPhys: 1 << 30, SwapReported: true})
	if !zeroSwap.Swap.Supported || 0 != zeroSwap.Swap.UsedPercent {
		t.Errorf("zero swap mismatch: %+v", zeroSwap.Swap)
	}
}

// TestToOsMemStatsClamp 平台数据异常(可用>总量)时修正并置 Clamped
func TestToOsMemStatsClamp(t *testing.T) {
	stats := toOsMemStats(raw.Stats{
		TotalPhys:    1000 << 20,
		AvailPhys:    2000 << 20,
		SwapTotal:    100 << 20,
		SwapAvail:    300 << 20,
		SwapReported: true,
	})

	if !stats.Clamped {
		t.Error("Clamped = false, want true")
	}
	if stats.Used != 0 || stats.UsedPercent != 0 {
		t.Errorf("Used/UsedPercent = %d/%v, want 0/0", stats.Used, stats.UsedPercent)
	}
	if stats.Avail != 1000<<20 {
		t.Errorf("Avail = %d, want %d", stats.Avail, 1000<<20)
	}
	if stats.Swap.Used != 0 || stats.Swap.UsedPercent != 0 || stats.Swap.Avail != 100<<20 {
		t.Errorf("swap clamped mismatch: %+v", stats.Swap)
	}
}

// TestToOsMemStatsAvailUnknown 可用内存未采集到时(darwin未启用cgo)派生字段留空, 交换分区不受影响
func TestToOsMemStatsAvailUnknown(t *testing.T) {
	stats := toOsMemStats(raw.Stats{
		TotalPhys:    1000 << 20,
		ProcessRSS:   10 << 20,
		SwapTotal:    500 << 20,
		SwapAvail:    400 << 20,
		SwapReported: true,
		AvailUnknown: true,
	})

	if stats.Total != 1000<<20 || stats.Rss != 10<<20 {
		t.Errorf("byte fields mismatch: %+v", stats)
	}
	if 0 != stats.Avail || 0 != stats.Used || 0 != stats.UsedPercent {
		t.Errorf("unknown avail should leave derived fields empty: avail=%d used=%d percent=%v",
			stats.Avail, stats.Used, stats.UsedPercent)
	}
	if stats.Clamped {
		t.Error("Clamped = true, want false")
	}
	if !stats.Swap.Supported || stats.Swap.Used != 100<<20 {
		t.Errorf("swap should stay available: %+v", stats.Swap)
	}
}

// TestOsMemStatsString 可选的 String 输出包含关键字段
func TestOsMemStatsString(t *testing.T) {
	if "" != (*OsMemStats)(nil).String() {
		t.Error("nil String() should be empty")
	}

	stats := toOsMemStats(raw.Stats{
		TotalPhys:    1000 << 20,
		AvailPhys:    250 << 20,
		ProcessRSS:   100 << 20,
		SwapTotal:    500 << 20,
		SwapAvail:    400 << 20,
		SwapReported: true,
	})

	line := stats.String()
	for _, want := range []string{"phys[", "total=", "used_percent=75.00%", "rss=", "swap[total="} {
		if !strings.Contains(line, want) {
			t.Errorf("String() = %q, missing %q", line, want)
		}
	}

	// 未提供 swap 时输出 swap[none], 数据异常时标记 clamped
	noSwap := toOsMemStats(raw.Stats{TotalPhys: 1 << 30, AvailPhys: 2 << 30})
	if out := noSwap.String(); !strings.Contains(out, "swap[none]") || !strings.Contains(out, "[clamped]") {
		t.Errorf("String() = %q, want swap[none] and [clamped]", out)
	}
}

// TestPercentOfEdgeCases 百分比边界(调用方已夹逼, 故不再截断到100)
func TestPercentOfEdgeCases(t *testing.T) {
	if got := percentOf(1, 0); 0 != got {
		t.Errorf("percentOf(1,0) = %v, want 0", got)
	}
	if got := percentOf(1, 3); 33.33 != got {
		t.Errorf("percentOf(1,3) = %v, want 33.33", got)
	}
	if got := percentOf(100, 100); 100 != got {
		t.Errorf("percentOf(100,100) = %v, want 100", got)
	}
}

// TestReadOsMemStatsLive 真实采集(不支持的平台跳过)
func TestReadOsMemStatsLive(t *testing.T) {
	if !OsMemSupported {
		t.Skipf("platform %s unsupported", osMemPlatform)
	}

	stats, err := ReadOsMemStats()
	if nil != err && nil == stats {
		if errors.Is(err, ErrOsMemUnsupported) {
			t.Skipf("platform unsupported: %v", err)
		}
		t.Fatalf("ReadOsMemStats failed: %v", err)
	} else if nil != err {
		// stats非nil时err只可能是非致命错误, 主数据仍应可用
		t.Logf("ReadOsMemStats partial error: %v", err)
	}

	if 0 == stats.Total {
		t.Errorf("Total = 0, want > 0")
	}
	if stats.Avail > stats.Total {
		t.Errorf("Avail(%d) > Total(%d)", stats.Avail, stats.Total)
	}
	if stats.UsedPercent < 0 || stats.UsedPercent > 100 {
		t.Errorf("UsedPercent = %v, want in [0,100]", stats.UsedPercent)
	}
	if stats.Platform != osMemPlatform {
		t.Errorf("Platform = %q, want %q", stats.Platform, osMemPlatform)
	}
	if stats.Used+stats.Avail != stats.Total && !(nil != err && 0 == stats.Used && 0 == stats.Avail) {
		// 可用内存未知时(darwin未启用cgo)派生字段为0, 由err告知, 此时不满足该恒等式
		t.Errorf("Used(%d)+Avail(%d) != Total(%d)", stats.Used, stats.Avail, stats.Total)
	}
	t.Logf("os memory: %s", stats.String())
}

// FuzzToOsMemStats 任意原始输入下派生字段必须自洽(不panic/不下溢/百分比在范围内)
func FuzzToOsMemStats(f *testing.F) {
	f.Add(uint64(1000), uint64(250), uint64(0), uint64(0), uint64(0), true, false)
	f.Add(uint64(0), uint64(0), uint64(0), uint64(0), uint64(0), false, false)
	f.Add(uint64(1), ^uint64(0), ^uint64(0), uint64(1), uint64(100), true, false)
	f.Add(uint64(1000), uint64(0), uint64(0), uint64(0), uint64(0), false, true)

	f.Fuzz(func(t *testing.T, total, avail, swapTotal, swapAvail, rss uint64, swapReported, availUnknown bool) {
		stats := toOsMemStats(raw.Stats{
			TotalPhys:    total,
			AvailPhys:    avail,
			SwapTotal:    swapTotal,
			SwapAvail:    swapAvail,
			ProcessRSS:   rss,
			SwapReported: swapReported,
			AvailUnknown: availUnknown,
		})

		if stats.Avail > stats.Total {
			t.Fatalf("Avail(%d) > Total(%d)", stats.Avail, stats.Total)
		}
		if stats.UsedPercent < 0 || stats.UsedPercent > 100 {
			t.Fatalf("UsedPercent = %v, want in [0,100]", stats.UsedPercent)
		}
		if stats.Swap.UsedPercent < 0 || stats.Swap.UsedPercent > 100 {
			t.Fatalf("Swap.UsedPercent = %v, want in [0,100]", stats.Swap.UsedPercent)
		}
		if !availUnknown && stats.Used+stats.Avail != stats.Total {
			t.Fatalf("Used(%d)+Avail(%d) != Total(%d)", stats.Used, stats.Avail, stats.Total)
		}
		if stats.Swap.Supported && stats.Swap.Used+stats.Swap.Avail != stats.Swap.Total {
			t.Fatalf("swap used(%d)+avail(%d) != total(%d)", stats.Swap.Used, stats.Swap.Avail, stats.Swap.Total)
		}
	})
}
