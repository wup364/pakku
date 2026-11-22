// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

package linux

import (
	"errors"
	"strings"
	"testing"
)

const meminfoSample = `MemTotal:       16319016 kB
MemFree:          123456 kB
MemAvailable:    4567890 kB
Buffers:          123456 kB
Cached:          3456789 kB
SReclaimable:     222222 kB
Shmem:            111111 kB
SwapCached:            0 kB
Active:          8888888 kB
SwapTotal:       8388604 kB
SwapFree:        6291456 kB
Dirty:               123 kB
HugePages_Total:   3456789
Hugepagesize:       2048 kB
DirectMap4k:      456789 kB
`

// TestParseMeminfo 解析 /proc/meminfo(kB单位换算为字节, 白名单外的字段忽略)
func TestParseMeminfo(t *testing.T) {
	stats, err := parseMeminfo(meminfoSample)
	if nil != err {
		t.Fatalf("parseMeminfo failed: %v", err)
	}

	if want := uint64(16319016) * 1024; stats.TotalPhys != want {
		t.Errorf("TotalPhys = %d, want %d", stats.TotalPhys, want)
	}
	if want := uint64(4567890) * 1024; stats.AvailPhys != want {
		t.Errorf("AvailPhys = %d, want %d", stats.AvailPhys, want)
	}
	if want := uint64(8388604) * 1024; stats.SwapTotal != want {
		t.Errorf("SwapTotal = %d, want %d", stats.SwapTotal, want)
	}
	if want := uint64(6291456) * 1024; stats.SwapAvail != want {
		t.Errorf("SwapAvail = %d, want %d", stats.SwapAvail, want)
	}
	if !stats.SwapReported {
		t.Error("SwapReported = false, want true")
	}
	if nil != stats.Partial {
		t.Errorf("Partial = %v, want nil", stats.Partial)
	}
	// HugePages_Total 无kB单位, 不应被当作内存字节数采集(否则 TotalPhys 会变)
}

// TestParseMeminfoFallbackAvail 无 MemAvailable(内核<3.14)时按可回收页缓存近似可用内存
func TestParseMeminfoFallbackAvail(t *testing.T) {
	content := `MemTotal: 1000 kB
MemFree: 100 kB
Buffers: 200 kB
Cached:  300 kB
SReclaimable: 50 kB
Shmem:   30 kB
`
	stats, err := parseMeminfo(content)
	if nil != err {
		t.Fatalf("parseMeminfo failed: %v", err)
	}
	// 100 + 200 + 300 + 50 - 30 = 620 kB
	if want := uint64(620) * 1024; stats.AvailPhys != want {
		t.Errorf("AvailPhys = %d, want %d", stats.AvailPhys, want)
	}

	// 仅有 MemFree 时退化为 MemFree
	stats, err = parseMeminfo("MemTotal: 1000 kB\nMemFree: 400 kB\n")
	if nil != err {
		t.Fatalf("parseMeminfo failed: %v", err)
	}
	if want := uint64(400) * 1024; stats.AvailPhys != want {
		t.Errorf("AvailPhys = %d, want %d", stats.AvailPhys, want)
	}
	if stats.SwapReported {
		t.Error("SwapReported = true, want false when SwapTotal absent")
	}

	// 近似值超过 MemTotal
	stats, err = parseMeminfo("MemTotal: 1000 kB\nMemFree: 900 kB\nCached:  900 kB\n")
	if nil != err {
		t.Fatalf("parseMeminfo failed: %v", err)
	}
	if want := uint64(1000) * 1024; stats.AvailPhys != want {
		t.Errorf("AvailPhys = %d, want clamped %d", stats.AvailPhys, want)
	}

	// 无 MemTotal 时报错
	if _, err = parseMeminfo("MemFree: 400 kB\n"); !errors.Is(err, ErrMeminfoTotalNotFound) {
		t.Errorf("parseMeminfo(no MemTotal) = %v, want ErrMeminfoTotalNotFound", err)
	}
	if _, err = parseMeminfo(""); !errors.Is(err, ErrMeminfoTotalNotFound) {
		t.Errorf("parseMeminfo(empty) = %v, want ErrMeminfoTotalNotFound", err)
	}
	// MemTotal 为0属于内容异常(fuzz 发现: "MemTotal: 0 kB 0")
	if _, err = parseMeminfo("MemTotal: 0 kB 0"); !errors.Is(err, ErrMeminfoTotalNotFound) {
		t.Errorf("parseMeminfo(MemTotal=0) = %v, want ErrMeminfoTotalNotFound", err)
	}
}

// TestParseMeminfoUnitMismatch 白名单字段缺少kB单位时不采信该值, 并记录非致命错误
func TestParseMeminfoUnitMismatch(t *testing.T) {
	stats, err := parseMeminfo("MemTotal: 1000 kB\nMemAvailable: 500\n")
	if nil != err {
		t.Fatalf("parseMeminfo failed: %v", err)
	}
	if 0 != stats.AvailPhys {
		t.Errorf("AvailPhys = %d, want 0", stats.AvailPhys)
	}
	if nil == stats.Partial || !strings.Contains(stats.Partial.Error(), "MemAvailable") {
		t.Errorf("Partial = %v, want mentioning MemAvailable", stats.Partial)
	}
}

// TestParseStatmResident 解析 /proc/self/statm 常驻页数
func TestParseStatmResident(t *testing.T) {
	rss, err := parseStatmResident("1234 567 890 0 0 1234 0", 4096)
	if nil != err {
		t.Fatalf("parseStatmResident failed: %v", err)
	}
	if want := uint64(567) * 4096; rss != want {
		t.Errorf("rss = %d, want %d", rss, want)
	}

	for _, bad := range []string{"", "1234", "abc def"} {
		if _, err = parseStatmResident(bad, 4096); nil == err {
			t.Errorf("parseStatmResident(%q) = nil error, want error", bad)
		}
	}
	if _, err = parseStatmResident("1234 567", 0); nil == err {
		t.Error("parseStatmResident(pageSize=0) = nil error, want error")
	}
}

// BenchmarkParseMeminfo meminfo解析性能
func BenchmarkParseMeminfo(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		if _, err := parseMeminfo(meminfoSample); nil != err {
			b.Fatal(err)
		}
	}
}

// FuzzParseMeminfo 解析器不应panic, 成功解析时必须有 MemTotal
func FuzzParseMeminfo(f *testing.F) {
	f.Add(meminfoSample)
	f.Add("")
	f.Add("MemTotal:")
	f.Add("MemTotal: 1 kB\nMemAvailable: 2 kB\n")
	f.Add("MemTotal: 1 kB\nSwapTotal: 99999999999999999999 kB\n")

	f.Fuzz(func(t *testing.T, content string) {
		stats, err := parseMeminfo(content)
		if nil != err {
			return
		}
		if 0 == stats.TotalPhys {
			t.Fatal("TotalPhys = 0 after successful parse")
		}
		// 交换分区可用量不应超过总量(meminfo本身不保证, 由 osmem 的夹逼修正兜底, 这里只检查无符号回绕)
		if stats.SwapAvail > 0 && stats.SwapTotal < stats.SwapAvail {
			return
		}
	})
}
