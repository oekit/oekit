package oekit_test

import (
	"slices"
	"testing"

	"github.com/oekit/oekit"
)

func TestMatrixMatchesVersionIndex(t *testing.T) {
	modules := oekit.Matrix()
	versions := oekit.Versions()
	if len(modules) == 0 {
		t.Fatal("matrix is empty")
	}
	if len(versions) != len(modules) {
		t.Fatalf("Versions() has %d entries, Matrix() has %d", len(versions), len(modules))
	}

	seen := make(map[string]bool, len(modules))
	for i, module := range modules {
		if module.Path == "" {
			t.Fatalf("Matrix()[%d] has an empty path", i)
		}
		if seen[module.Path] {
			t.Fatalf("Matrix() contains duplicate path %q", module.Path)
		}
		seen[module.Path] = true
		if module.Repo == "" {
			t.Errorf("Matrix()[%d] (%s) has an empty repo", i, module.Path)
		}
		if module.Go == "" {
			t.Errorf("Matrix()[%d] (%s) has an empty Go version", i, module.Path)
		}
		if got := versions[module.Path]; got != module.Version {
			t.Errorf("Versions()[%q] = %q, Matrix()[%d].Version = %q", module.Path, got, i, module.Version)
		}
		if got := oekit.VersionOf(module.Path); got != module.Version {
			t.Errorf("VersionOf(%q) = %q, want %q", module.Path, got, module.Version)
		}
		breaking := oekit.BreakingOf(module.Path)
		if !slices.Equal(breaking, module.Breaking) {
			t.Errorf("BreakingOf(%q) does not match Matrix()[%d].Breaking", module.Path, i)
		}
		if got, want := oekit.HasBreaking(module.Path), len(module.Breaking) > 0; got != want {
			t.Errorf("HasBreaking(%q) = %v, want %v", module.Path, got, want)
		}
	}
}

func TestMatrixReturnsIndependentCopy(t *testing.T) {
	modules := oekit.Matrix()
	if len(modules) == 0 {
		t.Fatal("matrix is empty")
	}
	wantPath, wantVersion := modules[0].Path, modules[0].Version
	breakingIndex := -1
	var wantBreaking []oekit.Breaking
	for i := range modules {
		if len(modules[i].Breaking) > 0 {
			breakingIndex = i
			wantBreaking = append([]oekit.Breaking(nil), modules[i].Breaking...)
			break
		}
	}

	modules[0].Path = "example.com/mutated"
	modules[0].Version = "v0.0.0-mutated"
	if breakingIndex >= 0 {
		modules[breakingIndex].Breaking[0].Line = "mutated"
	}

	got := oekit.Matrix()
	if got[0].Path != wantPath || got[0].Version != wantVersion {
		t.Fatalf("Matrix() mutation leaked: got path/version %q/%q, want %q/%q", got[0].Path, got[0].Version, wantPath, wantVersion)
	}
	if breakingIndex >= 0 && !slices.Equal(got[breakingIndex].Breaking, wantBreaking) {
		t.Fatal("Matrix() mutation leaked into nested Breaking entries")
	}
}

func TestVersionsReturnsIndependentCopy(t *testing.T) {
	modules := oekit.Matrix()
	if len(modules) == 0 {
		t.Fatal("matrix is empty")
	}
	path := modules[0].Path
	versions := oekit.Versions()
	wantVersion := versions[path]
	wantLen := len(versions)

	versions[path] = "v0.0.0-mutated"
	delete(versions, path)
	versions["example.com/mutated"] = "v1.0.0"

	got := oekit.Versions()
	if len(got) != wantLen {
		t.Fatalf("Versions() mutation changed length: got %d, want %d", len(got), wantLen)
	}
	if got[path] != wantVersion {
		t.Fatalf("Versions()[%q] = %q after mutation, want %q", path, got[path], wantVersion)
	}
	if _, ok := got["example.com/mutated"]; ok {
		t.Fatal("Versions() mutation added an entry to package state")
	}
}

func TestBreakingOfReturnsIndependentCopy(t *testing.T) {
	var path string
	var want []oekit.Breaking
	for _, module := range oekit.Matrix() {
		if len(module.Breaking) > 0 {
			path = module.Path
			want = append([]oekit.Breaking(nil), module.Breaking...)
			break
		}
	}
	if path == "" {
		t.Skip("matrix has no breaking entries")
	}

	breaking := oekit.BreakingOf(path)
	breaking[0].Version = "mutated"
	breaking[0].Line = "mutated"
	if got := oekit.BreakingOf(path); !slices.Equal(got, want) {
		t.Fatal("BreakingOf() mutation leaked into package state")
	}
}

func TestBreakingModulesReturnsIndependentCopy(t *testing.T) {
	modules := oekit.BreakingModules()
	if len(modules) == 0 {
		t.Skip("matrix has no breaking entries")
	}
	wantFirst := modules[0]
	modules[0] = "example.com/mutated"
	if got := oekit.BreakingModules()[0]; got != wantFirst {
		t.Fatalf("BreakingModules()[0] = %q after mutation, want %q", got, wantFirst)
	}
}

func TestBreakingModulesFollowsMatrixOrder(t *testing.T) {
	want := make([]string, 0)
	for _, module := range oekit.Matrix() {
		if oekit.HasBreaking(module.Path) {
			want = append(want, module.Path)
		}
	}
	if got := oekit.BreakingModules(); !slices.Equal(got, want) {
		t.Fatalf("BreakingModules() = %v, want %v", got, want)
	}
}

func TestUnknownModuleLookups(t *testing.T) {
	const path = "example.com/oekit/not-registered"
	if got := oekit.VersionOf(path); got != "" {
		t.Errorf("VersionOf(%q) = %q, want empty", path, got)
	}
	if got := oekit.BreakingOf(path); got != nil {
		t.Errorf("BreakingOf(%q) = %v, want nil", path, got)
	}
	if oekit.HasBreaking(path) {
		t.Errorf("HasBreaking(%q) = true, want false", path)
	}
}
