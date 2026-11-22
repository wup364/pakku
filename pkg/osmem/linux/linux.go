// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build linux

// linux 平台的物理内存采集实现
package linux

import (
	"fmt"
	"os"
	"syscall"

	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

const (
	procMeminfoPath = "/proc/meminfo"
	procStatmPath   = "/proc/self/statm"
)

// Read 采集物理内存状态: /proc/meminfo + 本进程RSS
func Read() (raw.Stats, error) {
	content, err := os.ReadFile(procMeminfoPath)
	if nil != err {
		return raw.Stats{}, fmt.Errorf("read %s failed: %w", procMeminfoPath, err)
	}

	stats, err := parseMeminfo(string(content))
	if nil != err {
		return raw.Stats{}, err
	}

	// 本进程RSS采集失败不影响主流程, 记录为非致命错误
	statm, err := os.ReadFile(procStatmPath)
	if nil != err {
		stats.AddPartialErr(fmt.Errorf("read %s failed: %w", procStatmPath, err))
		return stats, nil
	}

	rss, err := parseStatmResident(string(statm), uint64(syscall.Getpagesize()))
	if nil != err {
		stats.AddPartialErr(fmt.Errorf("parse %s failed: %w", procStatmPath, err))
		return stats, nil
	}
	stats.ProcessRSS = rss
	return stats, nil
}
