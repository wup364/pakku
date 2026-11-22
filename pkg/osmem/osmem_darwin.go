// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build darwin

package osmem

import (
	"github.com/wup364/pakku/pkg/osmem/darwin"
	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

// osMemPlatform 平台标识, 输出到 OsMemStats.Platform
const osMemPlatform = "darwin"

// readPlatformOsMem 采集物理内存状态, 实现见 pkg/osmem/darwin
func readPlatformOsMem() (raw.Stats, error) {
	return darwin.Read()
}
