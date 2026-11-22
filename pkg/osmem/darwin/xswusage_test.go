// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

package darwin

import (
	"encoding/binary"
	"testing"
)

// newXswUsage 构造 xsw_usage 原始字节: total/avail/used 各8字节 + pagesize(uint32)
func newXswUsage(total, avail, used uint64, pageSize uint32) []byte {
	value := make([]byte, xswUsageSize)
	binary.LittleEndian.PutUint64(value[0:8], total)
	binary.LittleEndian.PutUint64(value[8:16], avail)
	binary.LittleEndian.PutUint64(value[16:24], used)
	binary.LittleEndian.PutUint32(value[24:28], pageSize)
	return value
}

// TestParseSwapUsage 解析 vm.swapusage(xsw_usage), 含末尾0字节被 sysctl 裁掉的情况
func TestParseSwapUsage(t *testing.T) {
	value := newXswUsage(2<<30, 512<<20, 1536<<20, 16384)

	total, avail, err := parseSwapUsage(value)
	if nil != err {
		t.Fatalf("parseSwapUsage failed: %v", err)
	}
	if total != uint64(2)<<30 || avail != uint64(512)<<20 {
		t.Errorf("total/avail = %d/%d, want %d/%d", total, avail, uint64(2)<<30, uint64(512)<<20)
	}

	// syscall.Sysctl 可能裁掉末尾的0字节
	if total, avail, err = parseSwapUsage(value[:xswUsageSize-1]); nil != err {
		t.Fatalf("parseSwapUsage(trimmed) failed: %v", err)
	} else if total != uint64(2)<<30 || avail != uint64(512)<<20 {
		t.Errorf("trimmed total/avail = %d/%d, want %d/%d", total, avail, uint64(2)<<30, uint64(512)<<20)
	}

	// 禁用 swap 时 total/avail 均为0, 仍属正常结果
	if total, avail, err = parseSwapUsage(make([]byte, xswUsageMinSize)); nil != err {
		t.Fatalf("parseSwapUsage(zero) failed: %v", err)
	} else if 0 != total || 0 != avail {
		t.Errorf("zero total/avail = %d/%d, want 0/0", total, avail)
	}

	// 长度异常
	for _, bad := range [][]byte{nil, {}, make([]byte, xswUsageMinSize-1), make([]byte, xswUsageSize+1)} {
		if _, _, err = parseSwapUsage(bad); nil == err {
			t.Errorf("parseSwapUsage(len=%d) = nil error, want error", len(bad))
		}
	}
}
