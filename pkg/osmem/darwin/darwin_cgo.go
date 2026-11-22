// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

//go:build darwin && cgo

package darwin

/*
#include <mach/mach.h>           // mach_task_self / mach_host_self / mach_port_deallocate
#include <mach/mach_host.h>     // host_statistics64
#include <mach/host_info.h>     // HOST_VM_INFO64 / HOST_VM_INFO64_COUNT
#include <mach/vm_statistics.h> // vm_statistics64_data_t

// osmemVMStatistics64 读取系统级VM统计, 返回内核返回值(KERN_SUCCESS为0)
//
// 用 C 包装的原因: cgo 无法展开 mach_task_self()、HOST_VM_INFO64_COUNT 等宏与 sizeof 表达式
static int osmemVMStatistics64(unsigned long long *freePages, unsigned long long *inactivePages,
		unsigned long long *speculativePages) {
	vm_statistics64_data_t stats;
	mach_msg_type_number_t count = HOST_VM_INFO64_COUNT;
	mach_port_t host = mach_host_self();

	kern_return_t kr = host_statistics64(host, HOST_VM_INFO64, (host_info64_t)&stats, &count);
	mach_port_deallocate(mach_task_self(), host); // mach_host_self 每次调用都会增加引用计数
	if (kr != KERN_SUCCESS) {
		return (int)kr;
	}
	if (count < HOST_VM_INFO64_COUNT) {
		return (int)KERN_INVALID_ARGUMENT;
	}

	*freePages = (unsigned long long)stats.free_count;
	*inactivePages = (unsigned long long)stats.inactive_count;
	*speculativePages = (unsigned long long)stats.speculative_count;
	return 0;
}
*/
import "C"

import "fmt"

// readPlatformAvail 系统可用内存: (空闲 + 非活跃 + 可回收speculative) 页数 * 页大小
//
// macOS 没有对应的 sysctl, 只能通过 mach 的 host_statistics64 采集(与 vm_stat / memory_pressure 同源);
// 已申请(wired)与被压缩(compressed)的内存不计入可用量
func readPlatformAvail(pageSize uint64) (uint64, error) {
	var freePages, inactivePages, speculativePages C.ulonglong
	if rc := C.osmemVMStatistics64(&freePages, &inactivePages, &speculativePages); 0 != rc {
		return 0, fmt.Errorf("host_statistics64 failed: kern_return=%d", int32(rc))
	}

	pages := uint64(freePages) + uint64(inactivePages) + uint64(speculativePages)
	return pages * pageSize, nil
}
