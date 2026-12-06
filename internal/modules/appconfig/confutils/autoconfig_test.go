// SPDX-License-Identifier: MIT
// Copyright (C) 2019 WuPeng <wup364@outlook.com>.

package confutils

import (
	"testing"

	"github.com/wup364/pakku/pkg/utypes"
)

// fakeConfig 内存配置器
type fakeConfig struct {
	vals map[string]any
}

func (fc *fakeConfig) Init(string) error { return nil }

func (fc *fakeConfig) GetConfig(key string) utypes.Object { return utypes.NewObject(fc.vals[key]) }

func (fc *fakeConfig) SetConfig(key string, value any) error {
	fc.vals[key] = value
	return nil
}

// fakeAdminConf 一个典型的配置类
type fakeAdminConf struct {
	Enable     bool   `@value:"enabled:false"`
	AllowUsers string `@value:"allow-users:"`
}

func newFakeUtil() *AutoValueOfBeanUtil {
	return NewAutoValueOfBeanUtil(&fakeConfig{vals: map[string]any{
		"pakku.admin.enabled":     true,
		"pakku.admin.allow-users": "alice,bob",
		"mid.leaf.name":           "hello",
	}})
}

// ---- 用例结构体 ----

// rootTagged 标签打在根结构体上(原有能力)
type rootTagged struct {
	Admin fakeAdminConf `@autoConfig:"pakku.admin"`
}

// innerManager 标签打在内部结构体上(新增能力), Injected 模拟已注入好的依赖
type innerManager struct {
	Admin    fakeAdminConf `@autoConfig:"pakku.admin"`
	Injected string
}

// outerModule 内嵌内部结构体
type outerModule struct {
	innerManager
	Plain string
}

// deepInner / deepMiddle 多层内嵌
type deepInner struct {
	Admin fakeAdminConf `@autoConfig:"pakku.admin"`
}

type deepMiddle struct {
	deepInner
}

type deepRoot struct {
	deepMiddle
}

// inlineHolder 内联(未命名)结构体字段里带标签
type inlineHolder struct {
	Inner struct {
		Admin fakeAdminConf `@autoConfig:"pakku.admin"`
	}
}

// leafConf/midConf/prefixRoot 原有语义: 嵌套自动配置类的 key 前缀拼接
type leafConf struct {
	Name string `@value:"name:"`
}

type midConf struct {
	Leaf leafConf `@autoConfig:"leaf"`
}

type prefixRoot struct {
	Mid midConf `@autoConfig:"mid"`
}

// ---- 用例 ----

func TestScanAndAutoConfig_RootTag(t *testing.T) {
	obj := &rootTagged{}
	if err := newFakeUtil().ScanAndAutoConfig(obj); nil != err {
		t.Fatal(err)
	}
	if !obj.Admin.Enable || obj.Admin.AllowUsers != "alice,bob" {
		t.Fatalf("root tag broken: %+v", obj.Admin)
	}
}

func TestScanAndAutoConfig_InsideEmbeddedStruct(t *testing.T) {
	obj := &outerModule{innerManager: innerManager{Injected: "already-wired"}}
	if err := newFakeUtil().ScanAndAutoConfig(obj); nil != err {
		t.Fatal(err)
	}
	if !obj.Admin.Enable || obj.Admin.AllowUsers != "alice,bob" {
		t.Fatalf("tag inside embedded struct not configured: %+v", obj.Admin)
	}
	// 穿透必须是原地的: 已注入的同层依赖不能被擦掉
	if obj.Injected != "already-wired" {
		t.Fatalf("embedded struct was replaced, injected field lost: %q", obj.Injected)
	}
}

func TestScanAndAutoConfig_InsideMultiLevelEmbedding(t *testing.T) {
	obj := &deepRoot{}
	if err := newFakeUtil().ScanAndAutoConfig(obj); nil != err {
		t.Fatal(err)
	}
	if !obj.Admin.Enable || obj.Admin.AllowUsers != "alice,bob" {
		t.Fatalf("tag inside multi-level embedding not configured: %+v", obj.Admin)
	}
}

func TestScanAndAutoConfig_InsideInlineStructField(t *testing.T) {
	obj := &inlineHolder{}
	if err := newFakeUtil().ScanAndAutoConfig(obj); nil != err {
		t.Fatal(err)
	}
	if !obj.Inner.Admin.Enable || obj.Inner.Admin.AllowUsers != "alice,bob" {
		t.Fatalf("tag inside inline struct not configured: %+v", obj.Inner.Admin)
	}
}

func TestScanAndAutoConfig_PrefixedNestedConfig(t *testing.T) {
	obj := &prefixRoot{}
	if err := newFakeUtil().ScanAndAutoConfig(obj); nil != err {
		t.Fatal(err)
	}
	if obj.Mid.Leaf.Name != "hello" {
		t.Fatalf("nested config prefix concatenation broken: %+v", obj.Mid.Leaf)
	}
}

func TestScanAndAutoConfig_RejectNonPointer(t *testing.T) {
	if err := newFakeUtil().ScanAndAutoConfig(rootTagged{}); nil == err {
		t.Fatal("non-pointer input should be rejected")
	}
}
