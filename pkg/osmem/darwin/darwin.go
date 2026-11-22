// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build darwin

// darwin(macOS) 平台的物理内存采集实现
package darwin

import (
	"encoding/binary"
	"fmt"
	"syscall"

	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

// fallbackPageSize 取不到系统页大小时使用的兜底值
const fallbackPageSize = 4096

// Read 采集物理内存状态: sysctl(hw.memsize/hw.pagesize/vm.swapusage) + 本进程RSS
//
// macOS 没有可用于查询可用内存的 sysctl, 只能走 mach 的 host_statistics64;
// 该函数由 readPlatformAvail 按构建方式实现: 启用cgo时返回 空闲+非活跃+可回收 页数之和,
// 未启用cgo时返回错误, 此时 Total/Swap/Rss 仍可用(见 darwin_nocgo.go)
func Read() (raw.Stats, error) {
	total, err := sysctlUint64("hw.memsize")
	if nil != err {
		return raw.Stats{}, fmt.Errorf("read hw.memsize failed: %w", err)
	}
	if 0 == total {
		return raw.Stats{}, fmt.Errorf("read hw.memsize failed: hw.memsize is 0")
	}

	stats := raw.Stats{TotalPhys: total}

	// 交换分区: macOS 使用动态增长的 swap 文件, 该sysctl恒存在
	if swapTotal, swapAvail, err := readSwapUsage(); nil != err {
		stats.AddPartialErr(err)
	} else {
		stats.SwapReported, stats.SwapTotal, stats.SwapAvail = true, swapTotal, swapAvail
	}

	// 可用内存: 缺失时置 AvailUnknown, 由非致命错误告知调用方
	if avail, err := readPlatformAvail(readPageSize()); nil != err {
		stats.AvailUnknown = true
		stats.AddPartialErr(err)
	} else {
		stats.AvailPhys = avail
	}

	// 本进程RSS: darwin的 ru_maxrss 单位为字节(与Linux的KB不同), 语义为进程生命周期内的峰值
	if rss, err := readProcessRSS(); nil != err {
		stats.AddPartialErr(err)
	} else {
		stats.ProcessRSS = rss
	}
	return stats, nil
}

// sysctlUint64 读取整数型 sysctl(4或8字节)并按小端解码(arm64/amd64 darwin 均为小端)
//
// syscall.Sysctl 会裁掉返回值末尾的0字节(整型高位常为0), 因此先复制到定长缓冲再解码
func sysctlUint64(name string) (uint64, error) {
	value, err := syscall.Sysctl(name)
	if nil != err {
		return 0, err
	}
	if len(value) < 1 || len(value) > 8 {
		return 0, fmt.Errorf("sysctl %s: unexpected value length %d", name, len(value))
	}

	var buf [8]byte
	copy(buf[:], value)
	return binary.LittleEndian.Uint64(buf[:]), nil
}

// readPageSize 系统页大小(Apple Silicon 为16384), 取不到时兜底4096
func readPageSize() uint64 {
	if size, err := sysctlUint64("hw.pagesize"); nil == err && size > 0 {
		return size
	}
	return fallbackPageSize
}

// readSwapUsage 读取并解析 sysctl vm.swapusage
func readSwapUsage() (total, avail uint64, err error) {
	value, err := syscall.Sysctl("vm.swapusage")
	if nil != err {
		return 0, 0, fmt.Errorf("read vm.swapusage failed: %w", err)
	}
	if total, avail, err = parseSwapUsage([]byte(value)); nil != err {
		return 0, 0, fmt.Errorf("parse vm.swapusage failed: %w", err)
	}
	return total, avail, nil
}

// readProcessRSS 本进程常驻内存(darwin的 ru_maxrss 单位为字节, 语义为峰值)
func readProcessRSS() (uint64, error) {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); nil != err {
		return 0, fmt.Errorf("getrusage failed: %w", err)
	}
	if usage.Maxrss <= 0 {
		return 0, nil
	}
	return uint64(usage.Maxrss), nil
}
