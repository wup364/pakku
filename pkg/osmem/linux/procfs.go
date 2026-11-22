// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

// linux /proc 下内存相关文件的解析逻辑
// 与文件读取解耦的纯函数, 因此在任意平台都可编译与单元测试
package linux

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

// ErrMeminfoTotalNotFound meminfo内容中未找到有效的 MemTotal(缺失或为0)
var ErrMeminfoTotalNotFound = errors.New("MemTotal not found in meminfo")

// ErrStatmContentUnexpected statm内容格式异常
var ErrStatmContentUnexpected = errors.New("unexpected statm content")

// meminfoKbKeys 需要按 kB 换算为字节的字段白名单
// 白名单之外的字段单位不定(如 HugePages_Total 为个数), 一律忽略, 避免单位歧义
var meminfoKbKeys = map[string]bool{
	"MemTotal":     true,
	"MemFree":      true,
	"MemAvailable": true,
	"Buffers":      true,
	"Cached":       true,
	"SReclaimable": true,
	"Shmem":        true,
	"SwapTotal":    true,
	"SwapFree":     true,
}

// parseMeminfo 解析 /proc/meminfo 内容(白名单字段单位为kB)
// MemAvailable 为内核3.14+提供, 更早内核按 可回收页缓存 近似可用内存
func parseMeminfo(content string) (raw.Stats, error) {
	var (
		stats                    raw.Stats
		memFree, buffers, cached uint64
		sReclaimable, shmem      uint64
		foundTotal, foundAvail   bool
		foundSwap                bool
	)

	for _, line := range strings.Split(content, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		if !meminfoKbKeys[key] {
			continue
		}

		fields := strings.Fields(value)
		if len(fields) == 0 {
			continue
		}
		val, err := strconv.ParseUint(fields[0], 10, 64)
		if nil != err {
			continue
		}
		if len(fields) < 2 || !strings.EqualFold(fields[1], "kb") {
			// 白名单字段固定以kB输出, 单位异常时不采信该值并记录非致命错误便于排障
			stats.AddPartialErr(fmt.Errorf("unexpected unit for %s: %q", key, strings.TrimSpace(value)))
			continue
		}
		val *= 1024

		switch key {
		case "MemTotal":
			stats.TotalPhys, foundTotal = val, true
		case "MemFree":
			memFree = val
		case "MemAvailable":
			stats.AvailPhys, foundAvail = val, true
		case "Buffers":
			buffers = val
		case "Cached":
			cached = val
		case "SReclaimable":
			sReclaimable = val
		case "Shmem":
			shmem = val
		case "SwapTotal":
			stats.SwapTotal, foundSwap = val, true
		case "SwapFree":
			stats.SwapAvail = val
		}
	}

	// MemTotal 缺失或为0(内核不会报告0)都视为内容异常, 避免上层拿到总量为0的快照
	if !foundTotal || 0 == stats.TotalPhys {
		return raw.Stats{}, ErrMeminfoTotalNotFound
	}
	if !foundAvail {
		// 内核<3.14 无 MemAvailable: 参考 free(1) 的可用内存近似算法
		// 可用 ≈ MemFree + Buffers + Cached + SReclaimable - Shmem(tmpfs, 不可回收)
		avail := raw.Add(raw.Add(raw.Add(memFree, buffers), cached), sReclaimable)
		stats.AvailPhys = min(raw.Sub(avail, shmem), stats.TotalPhys)
	}
	stats.SwapReported = foundSwap
	return stats, nil
}

// parseStatmResident 解析 /proc/self/statm 内容换算本进程常驻内存字节数
// 内容格式: size resident shared text lib data dt, 数值单位为页
func parseStatmResident(content string, pageSize uint64) (uint64, error) {
	fields := strings.Fields(content)
	if len(fields) < 2 || 0 == pageSize {
		return 0, ErrStatmContentUnexpected
	}

	resident, err := strconv.ParseUint(fields[1], 10, 64)
	if nil != err {
		return 0, ErrStatmContentUnexpected
	}
	return resident * pageSize, nil
}
