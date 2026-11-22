// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build linux || windows || darwin

package osmem

// OsMemSupported 当前平台是否支持采集操作系统物理内存
// 编译期常量, 调用方可据此在不支持的平台零成本跳过采集
const OsMemSupported = true
