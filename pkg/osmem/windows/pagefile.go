// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

// windows 平台的页面文件提交量换算(纯计算, 任意平台可编译与单元测试)
package windows

import (
	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

// pageFileToSwap 把 Win32 的页面文件提交量换算为"纯交换区"语义, 与 Linux 的 SwapTotal/SwapFree 对齐
//
// Windows 的 ullTotalPageFile/ullAvailPageFile 是 "物理内存 + 页面文件" 的提交上限/余量,
// 因此需要减去物理内存部分; 禁用页面文件时两者约等于物理内存, 结果为0(即无swap)
func pageFileToSwap(totalPageFile, availPageFile, totalPhys, availPhys uint64) (swapTotal, swapAvail uint64) {
	swapTotal = raw.Sub(totalPageFile, totalPhys)
	if swapTotal > 0 {
		swapAvail = min(raw.Sub(availPageFile, availPhys), swapTotal)
	}
	return swapTotal, swapAvail
}
