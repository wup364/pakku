// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build !linux && !windows && !darwin

package osmem

import (
	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

// OsMemSupported 当前平台是否支持采集操作系统物理内存
const OsMemSupported = false

// osMemPlatform 平台标识, 输出到 OsMemStats.Platform
const osMemPlatform = "unsupported"

// readPlatformOsMem linux/windows/darwin 之外的平台未实现, 调用方据错误降级展示
func readPlatformOsMem() (raw.Stats, error) {
	return raw.Stats{}, ErrOsMemUnsupported
}
