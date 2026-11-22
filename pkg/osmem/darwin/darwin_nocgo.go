// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build darwin && !cgo

package darwin

import "errors"

// ErrAvailRequiresCgo darwin 未启用cgo时无法采集可用内存
// 可用内存只能通过 mach 的 host_statistics64 获取, 纯Go无法调用
var ErrAvailRequiresCgo = errors.New("darwin available memory requires cgo: rebuild with CGO_ENABLED=1")

// readPlatformAvail 未启用cgo时的降级实现: 返回错误
// 调用方(Read)会置 AvailUnknown 并把该错误并入非致命错误, Total/Swap/Rss 不受影响
func readPlatformAvail(pageSize uint64) (uint64, error) {
	return 0, ErrAvailRequiresCgo
}
