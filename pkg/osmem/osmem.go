// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

// 操作系统物理内存状态采集
//
// 本包只保留公共类型与跨平台换算逻辑, 各平台实现位于同名子包:
// linux(procfs) / windows(GlobalMemoryStatusEx) / darwin(sysctl+mach)
//
// darwin 的可用内存依赖 mach 的 host_statistics64, 需要启用cgo(CGO_ENABLED=1),
// 否则仅 Total/Swap/Rss 可用(ReadOsMemStats 返回非致命错误)
package osmem

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/wup364/pakku/pkg/fileutil"
	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

// ErrOsMemUnsupported 当前平台不支持采集物理内存
var ErrOsMemUnsupported = errors.New("os memory statistics is not supported on this platform")

// OsSwapStats 交换分区(Linux/macOS) / 页面文件(Windows) 状态, 数值字段单位为字节
// Supported=false 表示平台未报告交换分区信息, 此时各数值字段为零值
type OsSwapStats struct {
	Supported   bool    `json:"supported"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Avail       uint64  `json:"avail"`
	UsedPercent float64 `json:"used_percent"` // 0-100
}

// OsMemStats 操作系统物理内存状态, 数值字段单位为字节
// 本结构体约定为只读快照, 采集后请勿原地修改
type OsMemStats struct {
	Platform string    `json:"platform"` // linux / windows / darwin
	ReadAt   time.Time `json:"read_at"`  // 采集时刻

	Total       uint64  `json:"total"`        // 物理内存总量
	Used        uint64  `json:"used"`         // 已用内存(Total-Avail)
	Avail       uint64  `json:"avail"`        // 可用内存(含可回收缓存)
	UsedPercent float64 `json:"used_percent"` // 0-100
	Rss         uint64  `json:"rss"`          // 本进程物理内存, 平台未采集到时为0

	Swap OsSwapStats `json:"swap"`

	// Clamped 平台原始数据异常(可用量>总量)时置true, 相关数值已修正
	Clamped bool `json:"clamped,omitempty"`
}

// String 可选的单行日志输出, 不参与数据采集
func (s *OsMemStats) String() string {
	if nil == s {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "phys[total=%s used=%s avail=%s used_percent=%.2f%%",
		fileutil.FormatFileSizeU(s.Total), fileutil.FormatFileSizeU(s.Used),
		fileutil.FormatFileSizeU(s.Avail), s.UsedPercent)
	if s.Rss > 0 {
		fmt.Fprintf(&b, " rss=%s", fileutil.FormatFileSizeU(s.Rss))
	}
	fmt.Fprintf(&b, "] %s", s.Swap.String())
	if s.Clamped {
		b.WriteString(" [clamped]")
	}
	return b.String()
}

// String 可选的单行日志输出, 平台未提供交换分区信息时输出 swap[none]
func (s OsSwapStats) String() string {
	if !s.Supported {
		return "swap[none]"
	}
	return fmt.Sprintf("swap[total=%s used=%s avail=%s used_percent=%.2f%%]",
		fileutil.FormatFileSizeU(s.Total), fileutil.FormatFileSizeU(s.Used),
		fileutil.FormatFileSizeU(s.Avail), s.UsedPercent)
}

// ReadOsMemStats 采集操作系统物理内存状态, 不支持的平台返回错误
//
// stats非nil且err非nil时, stats仍然可以安全使用(err为errors.Join的非致命错误, 仅表示部分字段缺失);
// darwin 未启用cgo时 Avail/Used/UsedPercent 为0(未知), 其余字段正常
// 平台不支持时 stats为nil且err为 ErrOsMemUnsupported
func ReadOsMemStats() (*OsMemStats, error) {
	stats, err := readPlatformOsMem()
	if nil != err {
		return nil, err
	}
	return toOsMemStats(stats), stats.Partial
}

// toOsMemStats 把平台采集到的原始字节数换算为只读快照
func toOsMemStats(stats raw.Stats) *OsMemStats {
	// 平台数据异常(可用>总量)时修正, 保证派生字段自洽且不出现无符号下溢
	total, avail := stats.TotalPhys, min(stats.AvailPhys, stats.TotalPhys)
	swapTotal, swapAvail := stats.SwapTotal, min(stats.SwapAvail, stats.SwapTotal)

	// 可用内存未知时派生字段留空(而不是按0计算出"已用=总量"), 由 ReadOsMemStats 的错误告知调用方
	used, usedPercent := total-avail, percentOf(total-avail, total)
	if stats.AvailUnknown {
		used, usedPercent = 0, 0
	}

	return &OsMemStats{
		Platform:    osMemPlatform,
		ReadAt:      time.Now(),
		Total:       total,
		Used:        used,
		Avail:       avail,
		UsedPercent: usedPercent,
		Rss:         stats.ProcessRSS,
		Clamped:     stats.AvailPhys > stats.TotalPhys || stats.SwapAvail > stats.SwapTotal,
		Swap: OsSwapStats{
			Supported:   stats.SwapReported,
			Total:       swapTotal,
			Used:        swapTotal - swapAvail,
			Avail:       swapAvail,
			UsedPercent: percentOf(swapTotal-swapAvail, swapTotal),
		},
	}
}

// percentOf 百分比(保留两位小数), 调用方需保证 part<=total; 分母为0时返回0
func percentOf(part, total uint64) float64 {
	if 0 == total {
		return 0
	}
	return math.Round(float64(part)/float64(total)*10000) / 100
}
