// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build windows

// windows 平台的物理内存采集实现
package windows

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/wup364/pakku/pkg/osmem/internal/raw"
)

var (
	modkernel32                 = syscall.NewLazyDLL("kernel32.dll")
	modpsapi                    = syscall.NewLazyDLL("psapi.dll")
	procGlobalMemoryStatusEx    = modkernel32.NewProc("GlobalMemoryStatusEx")
	procK32GetProcessMemoryInfo = modkernel32.NewProc("K32GetProcessMemoryInfo")
	procGetProcessMemoryInfo    = modpsapi.NewProc("GetProcessMemoryInfo")
)

// memoryStatusEx 对应 Win32 MEMORYSTATUSEX
type memoryStatusEx struct {
	length               uint32
	memoryLoad           uint32
	totalPhys            uint64
	availPhys            uint64
	totalPageFile        uint64
	availPageFile        uint64
	totalVirtual         uint64
	availVirtual         uint64
	availExtendedVirtual uint64
}

// processMemoryCounters 对应 Win32 PROCESS_MEMORY_COUNTERS
type processMemoryCounters struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

// Read 采集物理内存状态: GlobalMemoryStatusEx + 本进程工作集
func Read() (raw.Stats, error) {
	status := memoryStatusEx{length: uint32(unsafe.Sizeof(memoryStatusEx{}))}
	ret, _, errno := syscall.SyscallN(procGlobalMemoryStatusEx.Addr(), uintptr(unsafe.Pointer(&status)))
	if 0 == ret {
		if 0 == errno {
			errno = syscall.EINVAL
		}
		return raw.Stats{}, fmt.Errorf("GlobalMemoryStatusEx failed: %w", errno)
	}

	stats := raw.Stats{
		TotalPhys:    status.totalPhys,
		AvailPhys:    status.availPhys,
		SwapReported: true, // GlobalMemoryStatusEx 始终报告页面文件信息
	}
	stats.SwapTotal, stats.SwapAvail = pageFileToSwap(status.totalPageFile, status.availPageFile, status.totalPhys, status.availPhys)

	// 本进程工作集采集失败不影响主流程, 记录为非致命错误
	rss, err := readProcessWorkingSet()
	if nil != err {
		stats.AddPartialErr(err)
	} else {
		stats.ProcessRSS = rss
	}
	return stats, nil
}

// readProcessWorkingSet 本进程工作集字节数
// 注意: Windows的工作集与Linux的RSS语义接近但不完全相同, 不含被系统trim掉的部分
func readProcessWorkingSet() (uint64, error) {
	proc := procK32GetProcessMemoryInfo
	if err := proc.Find(); nil != err {
		// 老系统 kernelbase 未导出 K32 时回退 psapi
		proc = procGetProcessMemoryInfo
		if err = proc.Find(); nil != err {
			return 0, fmt.Errorf("process memory info api not available: %w", err)
		}
	}

	counters := processMemoryCounters{cb: uint32(unsafe.Sizeof(processMemoryCounters{}))}
	// 第一个参数为 GetCurrentProcess() 返回的伪句柄 (HANDLE)-1
	ret, _, errno := syscall.SyscallN(proc.Addr(), ^uintptr(0), uintptr(unsafe.Pointer(&counters)), uintptr(counters.cb))
	if 0 == ret {
		if 0 == errno {
			errno = syscall.EINVAL
		}
		return 0, fmt.Errorf("%s failed: %w", proc.Name, errno)
	}
	return uint64(counters.workingSetSize), nil
}
