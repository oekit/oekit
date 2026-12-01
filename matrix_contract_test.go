package oekit

// BOM 快照公开 API 的回归测试（oekit/oekit#249）。
//
// 为什么要有这套测试：matrix.go 是**生成产物**，gen_matrix_go.py 后续重排/
// 重构快照结构时，公开 API 的三条契约没有自动化护栏就会静默腐烂——
// v0.2.0 曾因导出可变 map/slice 导致消费方并发读写 race 与不可恢复崩溃。
//
// 纪律：只依赖公开 API（Matrix/Versions/VersionOf/BreakingOf/HasBreaking/
// BreakingModules），**不硬编码**模块数量或具体版本——快照随发版持续演进，
// 测试必须跟着生成产物走而不是钉死某一版。

import (
	"reflect"
	"slices"
	"sync"
	"testing"
)

// TestMatrixVersionsConsistency 契约一：三套索引互相一致。
//   - Matrix()[i] 的 (Path, Version) 必须能在 Versions() 里查到同值；
//   - Versions() 不得包含 Matrix() 之外的路径；
//   - VersionOf 与 Versions() 同源；
//   - HasBreaking 与 BreakingOf 长度一致。
func TestMatrixVersionsConsistency(t *testing.T) {
	mods := Matrix()
	if len(mods) == 0 {
		t.Fatal("Matrix() 返回空——生成器或快照损坏")
	}
	versions := Versions()
	matrixPaths := make(map[string]struct{}, len(mods))
	for _, m := range mods {
		if m.Path == "" || m.Version == "" {
			t.Fatalf("模块声明缺 Path/Version：%+v", m)
		}
		if _, exists := matrixPaths[m.Path]; exists {
			t.Errorf("Matrix() 含重复模块路径 %q", m.Path)
		}
		matrixPaths[m.Path] = struct{}{}
		if v := VersionOf(m.Path); v != m.Version {
			t.Errorf("VersionOf(%q) = %q，与 Matrix().Version %q 不一致", m.Path, v, m.Version)
		}
		if v := versions[m.Path]; v != m.Version {
			t.Errorf("Versions()[%q] = %q，与 Matrix().Version %q 不一致", m.Path, v, m.Version)
		}
		if has, list := HasBreaking(m.Path), BreakingOf(m.Path); has != (len(list) > 0) {
			t.Errorf("HasBreaking(%q)=%v 与 BreakingOf 长度 %d 不一致", m.Path, has, len(list))
		}
	}
	if len(versions) != len(matrixPaths) {
		t.Errorf("Versions() 路径数 %d 与 Matrix() 路径数 %d 不一致", len(versions), len(matrixPaths))
	}
	for path, version := range versions {
		if _, exists := matrixPaths[path]; !exists {
			t.Errorf("Versions() 含 %q 但 Matrix() 未收录——两套索引漂移", path)
			continue
		}
		if v := VersionOf(path); v != version {
			t.Errorf("VersionOf(%q) = %q，与 Versions() %q 不一致", path, v, version)
		}
	}
}

// TestMatrixCopyIsolation 契约二：Matrix() 的副本隔离（含嵌套 Breaking）。
// 消费方改写返回值**不得**穿透到快照——v0.2.0 的 race 事故即源于此。
func TestMatrixCopyIsolation(t *testing.T) {
	fresh := Matrix()
	if len(fresh) == 0 {
		t.Fatal("Matrix() 返回空——生成器或快照损坏")
	}
	// 改写首个模块的标量字段
	fresh[0].Version = "v9.9.9"
	fresh[0].Path = "github.com/example/tampered"
	// 改写嵌套 Breaking（有则改值，无则追加——两种穿透路径都堵）
	if len(fresh[0].Breaking) > 0 {
		fresh[0].Breaking[0].Version = "v9.9.9"
		fresh[0].Breaking[0].Line = "injected"
	} else {
		fresh[0].Breaking = append(fresh[0].Breaking,
			Breaking{Version: "v9.9.9", Line: "injected"})
	}
	again := Matrix()
	for _, m := range again {
		if m.Path == "github.com/example/tampered" {
			t.Fatal("对副本的改写穿透到了快照（Path）")
		}
		if m.Version == "v9.9.9" {
			t.Fatalf("对副本的改写穿透到了快照（Version：%s）", m.Path)
		}
		for _, b := range m.Breaking {
			if b.Version == "v9.9.9" || b.Line == "injected" {
				t.Fatalf("对嵌套 Breaking 的改写穿透到了快照（%s）", m.Path)
			}
		}
	}
}

// TestCopyIsolationUnderConcurrentMutation 回归 v0.2.0 的并发形态：
// 多 goroutine 同时读快照、改写各自副本，任何共享底层数组都会在 -race 下暴露。
func TestCopyIsolationUnderConcurrentMutation(t *testing.T) {
	const (
		workers    = 8
		iterations = 32
	)
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				mods := Matrix()
				if len(mods) == 0 {
					t.Error("Matrix() 返回空——生成器或快照损坏")
					return
				}
				mods[0].Version = "v9.9.9"
				if len(mods[0].Breaking) > 0 {
					mods[0].Breaking[0].Line = "injected"
				}
				vs := Versions()
				if len(vs) == 0 {
					t.Error("Versions() 返回空")
					return
				}
				for k := range vs {
					vs[k] = "v9.9.9"
					delete(vs, k)
				}
			}
		}()
	}
	wg.Wait()

	for _, m := range Matrix() {
		if m.Version == "v9.9.9" {
			t.Fatalf("并发改写穿透到了快照（Version：%s）", m.Path)
		}
		for _, b := range m.Breaking {
			if b.Line == "injected" {
				t.Fatalf("并发改写穿透到了快照（Breaking：%s）", m.Path)
			}
		}
	}
	for k, v := range Versions() {
		if v == "v9.9.9" {
			t.Fatalf("并发改写穿透到了 Versions 快照（%s）", k)
		}
	}
}

// TestVersionsCopyIsolation 契约三：Versions() 副本隔离 + BreakingOf 副本隔离。
func TestVersionsCopyIsolation(t *testing.T) {
	vs := Versions()
	if len(vs) == 0 {
		t.Fatal("Versions() 返回空")
	}
	for k := range vs {
		vs[k] = "v9.9.9"
		delete(vs, k)
	}
	again := Versions()
	if len(again) == 0 {
		t.Fatal("对 Versions 副本的 delete 穿透到了快照")
	}
	for k, v := range again {
		if v == "v9.9.9" {
			t.Fatalf("对 Versions 副本的改写穿透到了快照（%s）", k)
		}
	}
	// BreakingOf 副本隔离：有 Breaking 的模块，改写返回切片不得穿透
	for _, m := range Matrix() {
		list := BreakingOf(m.Path)
		if len(list) == 0 {
			continue
		}
		list[0].Version = "v9.9.9"
		if again2 := BreakingOf(m.Path); again2[0].Version == "v9.9.9" {
			t.Fatalf("BreakingOf(%q) 返回的切片与快照共享底层数组——副本隔离失效", m.Path)
		}
	}
}

// TestBreakingModulesOrderAndUnknown 契约四：BreakingModules 按矩阵序返回、
// 未收录模块的查询语义（VersionOf 空串 / BreakingOf nil / HasBreaking false）。
func TestBreakingModulesOrderAndUnknown(t *testing.T) {
	mods := Matrix()
	withBreaking := []string{}
	for _, m := range mods {
		if HasBreaking(m.Path) {
			withBreaking = append(withBreaking, m.Path)
		}
	}
	got := BreakingModules()
	if !reflect.DeepEqual(got, withBreaking) {
		t.Fatalf("BreakingModules 顺序/集合与矩阵序过滤不一致：\ngot  %v\nwant %v", got, withBreaking)
	}
	// BreakingModules 里的每个路径都必须真的有 Breaking（反向一致）
	for _, p := range got {
		if !HasBreaking(p) {
			t.Errorf("BreakingModules 含 %q 但 HasBreaking=false", p)
		}
	}
	// 未知模块查询语义
	const unknown = "github.com/oekit/does-not-exist"
	if v := VersionOf(unknown); v != "" {
		t.Errorf("VersionOf(未知) = %q，want 空串", v)
	}
	if b := BreakingOf(unknown); b != nil {
		t.Errorf("BreakingOf(未知) = %v，want nil", b)
	}
	if HasBreaking(unknown) {
		t.Error("HasBreaking(未知) = true，want false")
	}
	if len(got) > 0 {
		for _, p := range got {
			if p == unknown {
				t.Error("未知模块出现在 BreakingModules 中")
			}
		}
	}
}

// 防御 reflect 未使用时的编译错误（copy-isolation 用 reflect.DeepEqual 的场
// 景在顺序测试里；此处显式引用以防 import 被误删后测试仍编译通过的错误安全感）。
var _ = reflect.DeepEqual

func TestMatrixBreakingContentConsistency(t *testing.T) {
	// slices.Equal 统一 nil/空切片，只比较 breaking 内容而不混入表示差异。
	for _, m := range Matrix() {
		if got, want := BreakingOf(m.Path), m.Breaking; !slices.Equal(got, want) {
			t.Errorf("BreakingOf(%q) 与 Matrix().Breaking 不一致：got %d 条，want %d 条", m.Path, len(got), len(want))
		}
	}
}

// TestBreakingOfKnownModuleIsEmptyNotNil 契约四：BreakingOf 必须能区分
// 「已知但没有 breaking 记录」（返回**非 nil 的空切片**）与「未收录模块」（返回 nil）。
//
// 背景（oekit/oekit#287）：旧实现只读稀疏的 breakingSnapshot ⇒ 两者都返回 nil
// ⇒ 同一事实出现两个公开表示（Matrix()[i].Breaking 序列化为 []、BreakingOf
// 序列化为 null）⇒ 消费方按文档用 nil 识别「未收录」时会误判已知模块。
//
// 判据要点：nil 与空切片在 slices.Equal 下**不可区分** ⇒ 这里必须显式比 nil 性。
func TestBreakingOfKnownModuleIsEmptyNotNil(t *testing.T) {
	for _, m := range Matrix() {
		got := BreakingOf(m.Path)
		if (got == nil) != (m.Breaking == nil) {
			t.Errorf("BreakingOf(%q) 的 nil 语义与 Matrix().Breaking 不一致：got=%v want=%v",
				m.Path, got == nil, m.Breaking == nil)
		}
	}
	if BreakingOf("github.com/oekit/not-a-real-module") != nil {
		t.Error("未收录模块的 BreakingOf 应返回 nil")
	}
}

func TestBreakingModulesCopyIsolation(t *testing.T) {
	first := BreakingModules()
	if len(first) == 0 {
		t.Fatal("BreakingModules() 返回空——快照损坏")
	}
	want := first[0]
	first[0] = "github.com/example/tampered"
	again := BreakingModules()
	if len(again) == 0 {
		t.Fatal("对 BreakingModules 副本的改写穿透到了快照")
	}
	if again[0] != want {
		t.Fatalf("BreakingModules() 返回的切片与快照共享底层数组——副本隔离失效")
	}
}
