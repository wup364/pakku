// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

// 各平台采集结果的公共载体与数值辅助函数
// 放在 internal 下: 仅供 pkg/osmem 与各平台子包(linux/windows/darwin)共享,
// 避免子包为了使用公共类型而反向 import 根包造成循环依赖
package raw

import (
	"errors"
	"math"
)

// Stats 平台采集到的原始字节数, 由各平台子包填充后交给 osmem 换算为只读快照
type Stats struct {
	TotalPhys    uint64 // 物理内存总量
	AvailPhys    uint64 // 可用物理内存
	SwapTotal    uint64 // 交换分区/页面文件总量
	SwapAvail    uint64 // 交换分区/页面文件可用量
	SwapReported bool   // 平台是否报告了交换分区信息(区分"没有swap"与"未采集到")
	ProcessRSS   uint64 // 本进程物理内存, 未采集到时为0
	AvailUnknown bool   // 是否未采集到可用内存(如 darwin 未启用cgo)
	Partial      error  // 非致命错误(errors.Join聚合): 主数据仍可用, 仅部分字段缺失
}

// AddPartialErr 记录采集过程中的非致命错误(不影响主数据可用性)
func (s *Stats) AddPartialErr(err error) {
	if nil != err {
		s.Partial = errors.Join(s.Partial, err)
	}
}

// Sub 无符号相减, 结果为负时返回0
func Sub(a, b uint64) uint64 {
	if b > a {
		return 0
	}
	return a - b
}

// Add 无符号相加, 溢出时返回uint64最大值
func Add(a, b uint64) uint64 {
	sum := a + b
	if sum < a {
		return math.MaxUint64
	}
	return sum
}
