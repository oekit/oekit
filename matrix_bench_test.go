package oekit

import "testing"

// BOM 公开访问器的基准：钉住「每次调用都要返回副本」契约下的分配形态。
//
// Matrix 平铺一次分配 Breaking（2 allocs）、BreakingModules 预构建后只克隆
// （1 alloc）；Versions/BreakingOf 受零 import 约束保持手工拷贝。

func BenchmarkMatrix(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Matrix()
	}
}

func BenchmarkVersions(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Versions()
	}
}

func BenchmarkBreakingOf(b *testing.B) {
	m := Matrix()
	path := ""
	most := 0
	for _, mod := range m {
		if len(mod.Breaking) > most {
			most = len(mod.Breaking)
			path = mod.Path
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = BreakingOf(path)
	}
}

func BenchmarkBreakingModules(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = BreakingModules()
	}
}

func BenchmarkVersionOf(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = VersionOf("github.com/oekit/pkg")
	}
}
