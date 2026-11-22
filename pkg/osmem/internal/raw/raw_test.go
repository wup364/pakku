// SPDX-License-Identifier: MIT
// Copyright (C) 2026 WuPeng <wup364@outlook.com>.

package raw

import (
	"errors"
	"strings"
	"testing"
)

// TestSubAdd 无符号相减/相加边界(结果为负返回0, 溢出返回最大值)
func TestSubAdd(t *testing.T) {
	if got := Sub(3, 5); 0 != got {
		t.Errorf("Sub(3,5) = %d, want 0", got)
	}
	if got := Sub(5, 3); 2 != got {
		t.Errorf("Sub(5,3) = %d, want 2", got)
	}
	if got := Add(1, 2); 3 != got {
		t.Errorf("Add(1,2) = %d, want 3", got)
	}
	if got := Add(^uint64(0)-1, 2); got != ^uint64(0) {
		t.Errorf("Add overflow = %d, want %d", got, ^uint64(0))
	}
}

// TestAddPartialErr 非致命错误聚合(errors.Join): nil不记录, 且支持 errors.Is/错误链
func TestAddPartialErr(t *testing.T) {
	var stats Stats
	if nil != stats.Partial {
		t.Error("empty Partial should be nil error")
	}

	stats.AddPartialErr(nil)
	if nil != stats.Partial {
		t.Error("nil error should not be recorded")
	}

	unrelated := errors.New("unrelated")
	stats.AddPartialErr(errors.New("statm unreadable"))
	stats.AddPartialErr(errors.New("swap unreadable"))
	if !errors.Is(stats.Partial, unrelated) && nil == stats.Partial {
		t.Error("Partial should not be nil after recorded errors")
	}
	msg := stats.Partial.Error()
	if !strings.Contains(msg, "statm unreadable") || !strings.Contains(msg, "swap unreadable") {
		t.Errorf("Partial.Error() = %q, want both errors joined", msg)
	}
	if errors.Is(stats.Partial, unrelated) {
		t.Error("errors.Is should not match unrelated error")
	}
}
