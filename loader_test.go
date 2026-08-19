package mhub

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newLoaderTestRuntime(t *testing.T) *Runtime {
	t.Helper()
	return newTestRuntime(t, Options{})
}

func TestLoadScriptMissingNewScript(t *testing.T) {
	r := newLoaderTestRuntime(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.go")
	os.WriteFile(path, []byte(`package main`), 0o644)
	loader := newYaegiLoader(r.logf)
	if _, err := loader.LoadScript(path, r); err == nil || !strings.Contains(err.Error(), "NewScript") {
		t.Fatalf("expected NewScript error, got %v", err)
	}
}

func TestLoadScriptMissingInit(t *testing.T) {
	r := newLoaderTestRuntime(t)
	path := filepath.Join(t.TempDir(), "bad.go")
	os.WriteFile(path, []byte(`package main
import . "github.com/Miuzarte/mhub-go"
type Script struct{}
func NewScript() *Script { return &Script{} }
func (s *Script) OnEvent(event Event, arg int, family Family) {}
`), 0o644)
	loader := newYaegiLoader(r.logf)
	if _, err := loader.LoadScript(path, r); err == nil || !strings.Contains(err.Error(), "Init") {
		t.Fatalf("expected Init error, got %v", err)
	}
}

func TestLoadScriptBadOnEventSignature(t *testing.T) {
	r := newLoaderTestRuntime(t)
	path := filepath.Join(t.TempDir(), "bad.go")
	os.WriteFile(path, []byte(`package main
type Script struct{}
func NewScript() *Script { return &Script{} }
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event string, arg int) {}
`), 0o644)
	loader := newYaegiLoader(r.logf)
	if _, err := loader.LoadScript(path, r); err == nil || !strings.Contains(err.Error(), "OnEvent") {
		t.Fatalf("expected OnEvent error, got %v", err)
	}
}

func TestLoadScriptImportWhitelist(t *testing.T) {
	r := newLoaderTestRuntime(t)
	path := filepath.Join(t.TempDir(), "bad.go")
	os.WriteFile(path, []byte(`package main
import (
	mhub "github.com/Miuzarte/mhub-go"
	_ "github.com/evil/package"
)
type Script struct{}
func NewScript() *Script { return &Script{} }
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event mhub.Event, arg int, family mhub.Family) {}
`), 0o644)
	loader := newYaegiLoader(r.logf)
	if _, err := loader.LoadScript(path, r); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("expected whitelist error, got %v", err)
	}
}

func TestLoadMacroMissingInit(t *testing.T) {
	r := newLoaderTestRuntime(t)
	path := filepath.Join(t.TempDir(), "bad.go")
	os.WriteFile(path, []byte(`package main`), 0o644)
	loader := newYaegiLoader(r.logf)
	if err := loader.LoadMacro(path, r); err == nil || !strings.Contains(err.Error(), "Init") {
		t.Fatalf("expected Init error, got %v", err)
	}
}

func TestCompiledLoaderNotImplemented(t *testing.T) {
	l := NewCompiledLoader()
	if _, err := l.LoadScript("x.go", nil); err != ErrCompiledNotImplemented {
		t.Fatalf("expected ErrCompiledNotImplemented, got %v", err)
	}
}

func TestLoaderStdlibImports(t *testing.T) {
	r := newLoaderTestRuntime(t)
	path := filepath.Join(t.TempDir(), "ok.go")
	src := `package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	. "github.com/Miuzarte/mhub-go"
)

type Script struct{}
func NewScript() *Script { return &Script{} }
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event Event, arg int, family Family) {
	_ = context.Background()
	_ = fmt.Sprint("x")
	_ = sync.Once{}
	_ = time.Second
}
`
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	if _, err := loader.LoadScript(path, r); err != nil {
		t.Fatalf("stdlib imports should load: %v", err)
	}
}

func TestLoadScriptEmbeddedMeta(t *testing.T) {
	r := newLoaderTestRuntime(t)
	path := filepath.Join(t.TempDir(), "meta.go")
	src := `package main

import mhub "github.com/Miuzarte/mhub-go"

type Script struct {
	mhub.ScriptMeta
	n int
}
func NewScript() *Script {
	s := &Script{n: 7}
	s.Enabled = true
	s.ProcessNames = []string{"Game.exe"}
	return s
}
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event mhub.Event, arg int, family mhub.Family) {}
`
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	si, err := loader.LoadScript(path, r)
	if err != nil {
		t.Fatalf("LoadScript: %v", err)
	}
	if !si.meta.Enabled || !equalStrings(si.meta.ProcessNames, []string{"Game.exe"}) || len(si.meta.WindowTitles) != 0 {
		t.Fatalf("meta from embedded struct = %+v", si.meta)
	}
}

func TestLoadScriptNoMetaDefaults(t *testing.T) {
	r := newLoaderTestRuntime(t)
	path := filepath.Join(t.TempDir(), "nometa.go")
	src := `package main

import . "github.com/Miuzarte/mhub-go"

type Script struct{}
func NewScript() *Script { return &Script{} }
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event Event, arg int, family Family) {}
`
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	si, err := loader.LoadScript(path, r)
	if err != nil {
		t.Fatalf("LoadScript: %v", err)
	}
	if si.meta.Enabled || len(si.meta.ProcessNames) != 0 || len(si.meta.WindowTitles) != 0 {
		t.Fatalf("expected zero meta, got %+v", si.meta)
	}
}

func TestLoadScriptMetaFieldNameIrrelevant(t *testing.T) {
	r := newLoaderTestRuntime(t)
	path := filepath.Join(t.TempDir(), "customname.go")
	src := `package main

import mhub "github.com/Miuzarte/mhub-go"

type Script struct {
	Meta mhub.ScriptMeta
}
func NewScript() *Script {
	s := &Script{}
	s.Meta.ProcessNames = []string{"Game.exe"}
	return s
}
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event mhub.Event, arg int, family mhub.Family) {}
`
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	si, err := loader.LoadScript(path, r)
	if err != nil {
		t.Fatalf("LoadScript: %v", err)
	}
	if !equalStrings(si.meta.ProcessNames, []string{"Game.exe"}) {
		t.Fatalf("meta = %+v", si.meta)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
