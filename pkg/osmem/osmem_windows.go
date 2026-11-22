// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build windows

package osmem

import (
	"github.com/wup364/pakku/pkg/osmem/internal/raw"
	"github.com/wup364/pakku/pkg/osmem/windows"
)

// osMemPlatform 平台标识, 输出到 OsMemStats.Platform
const osMemPlatform = "windows"

// readPlatformOsMem 采集物理内存状态, 实现见 pkg/osmem/windows
func readPlatformOsMem() (raw.Stats, error) {
	return windows.Read()
}
