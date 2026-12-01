package oekit

// BOM 快照公开 API 的回归测试（oekit/oekit#249）。
//
// 为什么要有这套测试：matrix.go 是**生成产物**，gen_matrix_go.py 后续重排/
// 重构快照结构时，公开 API 的契约没有自动化护栏就会静默腐烂——
// v0.2.0 曾因导出可变 map/slice 导致消费方并发读写 race 与不可恢复崩溃。
//
// 七条契约（oekit/oekit#334 对齐编号）：
//   一 TestMatrixVersionsConsistency          三套索引互相一致；
//   二 TestMatrixCopyIsolation(+Concurrent)   Matrix 副本隔离（全元素/并发）；
//   三 TestVersionsCopyIsolation              Versions/BreakingOf 副本隔离；
//   四 TestBreakingModulesOrderAndUnknown     BreakingModules 序与未知语义；
//   五 TestMatrixBreakingContentConsistency   BreakingOf 与 Matrix.Breaking 内容一致；
//   六 TestBreakingOfKnownModuleIsEmptyNotNil 已知无记录=非 nil 空、未收录=nil；
//   七 TestBreakingModulesCopyIsolation       BreakingModules 副本隔离；
//   附 TestMatrixMetadataFields               元数据字段形状（#339/#345）。
//
// 纪律：只依赖公开 API（Matrix/Versions/VersionOf/BreakingOf/HasBreaking/
// BreakingModules），**不硬编码**模块数量或具体版本——快照随发版持续演进，
// 测试必须跟着生成产物走而不是钉死某一版。

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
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
//
// 覆盖面（oekit/oekit#340/#335/#346）：**全模块 × 全元素**——旧写法只改
// fresh[0] 与 Breaking[0]，copyBreaking 若对「非首元素/尾部元素」共享底层数
// 数组则漏检；追加路径（append 到已有切片）同样覆盖。
func TestMatrixCopyIsolation(t *testing.T) {
	fresh := Matrix()
	if len(fresh) == 0 {
		t.Fatal("Matrix() 返回空——生成器或快照损坏")
	}
	// 全模块标量字段：逐模块写带下标的哨兵
	for i := range fresh {
		fresh[i].Version = "v9.9.9"
		fresh[i].Path = "github.com/example/tampered"
		// 嵌套 Breaking：已有元素逐个改写（两字段都写），再 append 一条——
		// 「改写穿透」与「append 穿透」两条路径都堵
		for j := range fresh[i].Breaking {
			fresh[i].Breaking[j].Version = "v9.9.9"
			fresh[i].Breaking[j].Line = "injected"
		}
		fresh[i].Breaking = append(fresh[i].Breaking,
			Breaking{Version: "v9.9.9", Line: "injected"})
	}
	again := Matrix()
	for _, m := range again {
		if m.Path == "github.com/example/tampered" {
			t.Fatalf("对副本的改写穿透到了快照（Path：%s）", m.Path)
		}
		if m.Version == "v9.9.9" {
			t.Fatalf("对副本的改写穿透到了快照（Version：%s）", m.Path)
		}
		for j, b := range m.Breaking {
			if b.Version == "v9.9.9" || b.Line == "injected" {
				t.Fatalf("对嵌套 Breaking 的改写/追加穿透到了快照（%s[%d]）", m.Path, j)
			}
		}
	}
}

// TestMatrixCopyIsolationConcurrent 契约二并发变体（oekit/oekit#336/#328）：
// 多个 goroutine 同时调 Matrix() / Versions() / BreakingOf() 并改写**各自的**
// 副本——v0.2.0 事故形态（多个消费方并发使用返回值）只有真的并发读写才会被
// -race 抓到；收口后主 goroutine 重读快照比对基准，哨兵未穿透 + race 双通道。
// CI 的 go test -race 档即本用例的主战场。
func TestMatrixCopyIsolationConcurrent(t *testing.T) {
	base := Matrix()
	if len(base) == 0 {
		t.Fatal("Matrix() 返回空——生成器或快照损坏")
	}
	const workers = 8
	done := make(chan struct{})
	for w := 0; w < workers; w++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for round := 0; round < 50; round++ {
				mut := Matrix()
				for i := range mut {
					mut[i].Version = "v9.9.9"
					for j := range mut[i].Breaking {
						mut[i].Breaking[j].Line = "injected"
					}
					// BreakingOf 并发改写各自的副本（#328——三个公开读 API
					// 都要进并发战场，漏一个就留一条共享底层的回归通道）
					bl := BreakingOf(mut[i].Path)
					for j := range bl {
						bl[j].Line = "injected"
					}
				}
				vs := Versions()
				for k := range vs {
					vs[k] = "v9.9.9"
				}
			}
		}()
	}
	for w := 0; w < workers; w++ {
		<-done
	}
	// 并发改写结束后，快照基准必须与初始完全一致（内容与 nil 性）
	for _, m := range Matrix() {
		var orig *Module
		for i := range base {
			if base[i].Path == m.Path {
				orig = &base[i]
				break
			}
		}
		if orig == nil {
			t.Fatalf("快照基准缺 %s", m.Path)
		}
		if m.Version != orig.Version || len(m.Breaking) != len(orig.Breaking) {
			t.Fatalf("并发改写穿透到了快照（%s）", m.Path)
		}
		for j, b := range m.Breaking {
			if b.Version != orig.Breaking[j].Version || b.Line != orig.Breaking[j].Line {
				t.Fatalf("并发改写穿透到了快照（%s[%d]）", m.Path, j)
			}
		}
		// BreakingOf 收口后重读：并发改写的副本不得穿透（#328）
		bl := BreakingOf(m.Path)
		if len(bl) != len(orig.Breaking) {
			t.Fatalf("并发改写穿透到了快照（BreakingOf(%s) 长度 %d ≠ 基准 %d）", m.Path, len(bl), len(orig.Breaking))
		}
		for j, b := range bl {
			if b.Version != orig.Breaking[j].Version || b.Line != orig.Breaking[j].Line {
				t.Fatalf("并发改写穿透到了快照（BreakingOf(%s)[%d]）", m.Path, j)
			}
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
	// BreakingOf 副本隔离：**全元素**改写（#340——旧写法只改 [0]，尾部元素
	// 共享底层数组的故障形态漏检）
	for _, m := range Matrix() {
		list := BreakingOf(m.Path)
		if len(list) == 0 {
			continue
		}
		for j := range list {
			list[j].Version = "v9.9.9"
			list[j].Line = "injected"
		}
		again2 := BreakingOf(m.Path)
		for j, b := range again2 {
			if b.Version == "v9.9.9" || b.Line == "injected" {
				t.Fatalf("BreakingOf(%q) 返回的切片与快照共享底层数组（[%d]）——副本隔离失效", m.Path, j)
			}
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

// TestMatrixBreakingContentConsistency 契约五（oekit/oekit#326 补号）：
// BreakingOf 与 Matrix().Breaking 的 breaking 内容一致。
func TestMatrixBreakingContentConsistency(t *testing.T) {
	// slices.Equal 统一 nil/空切片，只比较 breaking 内容而不混入表示差异。
	for _, m := range Matrix() {
		if got, want := BreakingOf(m.Path), m.Breaking; !slices.Equal(got, want) {
			t.Errorf("BreakingOf(%q) 与 Matrix().Breaking 不一致：got %d 条，want %d 条", m.Path, len(got), len(want))
		}
	}
}

// TestBreakingOfKnownModuleIsEmptyNotNil 契约六：BreakingOf 必须能区分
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
		// 独立断言（oekit/oekit#321）：契约要求**已知模块**非 nil——若只比
		// BreakingOf 与 Matrix().Breaking 的 nil 性一致性，生成器把两者同时
		// 退化为 nil 时断言仍绿，「未收录=nil」的判别契约就静默失效。
		if got == nil {
			t.Errorf("已知模块 %q 的 BreakingOf 返回 nil；契约要求非 nil 空切片", m.Path)
		}
		if (got == nil) != (m.Breaking == nil) {
			t.Errorf("BreakingOf(%q) 的 nil 语义与 Matrix().Breaking 不一致：got=%v want=%v",
				m.Path, got == nil, m.Breaking == nil)
		}
	}
	if BreakingOf("github.com/oekit/not-a-real-module") != nil {
		t.Error("未收录模块的 BreakingOf 应返回 nil")
	}
}

// TestBreakingModulesCopyIsolation 契约七（oekit/oekit#326 补号）：
// BreakingModules() 副本隔离（**全元素**改写，#340——旧写法只改 [0]）。
func TestBreakingModulesCopyIsolation(t *testing.T) {
	first := BreakingModules()
	if len(first) == 0 {
		t.Fatal("BreakingModules() 返回空——快照损坏")
	}
	want := append([]string{}, first...)
	for i := range first {
		first[i] = "github.com/example/tampered"
	}
	again := BreakingModules()
	if len(again) != len(want) {
		t.Fatal("对 BreakingModules 副本的改写穿透到了快照（长度变化）")
	}
	for i := range want {
		if again[i] != want[i] {
			t.Fatalf("BreakingModules() 返回的切片与快照共享底层数组（[%d]）——副本隔离失效", i)
		}
	}
}

// TestMatrixMetadataFields 附（非编号契约，oekit/oekit#339/#345；#326 厘定）：
// 模块元数据字段（Repo/Go/Breaking.Version/Breaking.Line）必须非空且形状合法
// ——生成器回归（字段漏填/错位）在此处红，而不是静默流进 BOM 快照。
func TestMatrixMetadataFields(t *testing.T) {
	goRe := regexp.MustCompile(`^[0-9]+\.[0-9]+(\.[0-9]+)?$`)
	verRe := regexp.MustCompile(`^(?:[A-Za-z0-9_.\-/]+/)?v[0-9]+\.[0-9]+\.[0-9]+`) // 嵌套 tag 形态（可多层路径 sub/sub/vX.Y.Z）合法 // 嵌套 tag 形态 sub/vX.Y.Z 合法
	for _, m := range Matrix() {
		if m.Repo == "" {
			t.Errorf("%s: Repo 为空", m.Path)
		}
		// Repo 必须是 Path 的宿主仓短名：Path 以 github.com/oekit/<Repo> 开头
		wantPrefix := "github.com/oekit/" + m.Repo
		if !strings.HasPrefix(m.Path, wantPrefix) {
			t.Errorf("%s: Repo=%q 与 Path 前缀 %q 不一致", m.Path, m.Repo, wantPrefix)
		}
		if !goRe.MatchString(m.Go) {
			t.Errorf("%s: Go=%q 形状非法（want 1.26 / 1.26.0 形态）", m.Path, m.Go)
		}
		if !verRe.MatchString(m.Version) {
			t.Errorf("%s: Version=%q 形状非法", m.Path, m.Version)
		}
		for j, b := range m.Breaking {
			if !verRe.MatchString(b.Version) {
				t.Errorf("%s.Breaking[%d].Version=%q 形状非法", m.Path, j, b.Version)
			}
			if b.Line == "" {
				t.Errorf("%s.Breaking[%d].Line 为空", m.Path, j)
			}
		}
	}
}
