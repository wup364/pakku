// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

// darwin sysctl 返回的二进制结构解析
// 与系统调用解耦的纯函数, 因此在任意平台都可编译与单元测试
package darwin

import (
	"encoding/binary"
	"fmt"
)

// xswUsageSize sysctl vm.swapusage 返回的 xsw_usage 结构大小
// 结构定义(sys/sysctl.h): total/avail/used 各8字节, 之后为 pagesize(uint32) 与 encrypted(int32)
const xswUsageSize = 32

// xswUsageMinSize 解析所需的最小字节数: 仅需 total/avail/used 三个字段
const xswUsageMinSize = 24

// parseSwapUsage 解析 xsw_usage 原始字节, 返回交换分区总量与可用量(字节)
//
// syscall.Sysctl 会裁掉返回值末尾的0字节(encrypted 通常为0), 因此只要求覆盖前24字节;
// 交换分区的已用量由 osmem 统一按 total-avail 计算
func parseSwapUsage(value []byte) (total, avail uint64, err error) {
	if len(value) < xswUsageMinSize {
		return 0, 0, fmt.Errorf("unexpected xsw_usage length %d, want >= %d", len(value), xswUsageMinSize)
	}
	if len(value) > xswUsageSize {
		return 0, 0, fmt.Errorf("unexpected xsw_usage length %d, want <= %d", len(value), xswUsageSize)
	}

	total = binary.LittleEndian.Uint64(value[0:8])
	avail = binary.LittleEndian.Uint64(value[8:16])
	return total, avail, nil
}
