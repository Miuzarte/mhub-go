package mhub

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestYaegiDotImportScript 验证脚本可以使用 import . "github.com/Miuzarte/mhub-go"
// 直接引用 ScriptMeta/Runtime/事件常量, 而不需要 mhub. 前缀
func TestYaegiDotImportScript(t *testing.T) {
	const src = `package main

import (
	. "github.com/Miuzarte/mhub-go"
)

type MyScript struct {
	ScriptMeta
	gotEvent string
}

func NewScript() *MyScript {
	s := &MyScript{}
	s.Enabled = true
	s.ProcessNames = []string{"target.exe"}
	return s
}

func (s *MyScript) Init() error {
	return nil
}

func (s *MyScript) OnEvent(event Event, arg int, family Family) {
	s.gotEvent = string(event) + ":" + string(family)
}
`

	r := newTestRuntime(t, Options{DisableDeviceExtensions: true, DisableWatch: true})
	path := filepath.Join(t.TempDir(), "dotimport.go")
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	si, err := loader.LoadScript(path, r)
	if err != nil {
		t.Fatalf("LoadScript with dot import failed: %v", err)
	}
	defer loader.Close()

	if !si.meta.Enabled {
		t.Fatalf("ScriptMeta read back after dot import: Enabled = false")
	}
	if len(si.meta.ProcessNames) != 1 || si.meta.ProcessNames[0] != "target.exe" {
		t.Fatalf("ScriptMeta read back after dot import: ProcessNames = %v", si.meta.ProcessNames)
	}

	if err := callScriptInit(si.i); err != nil {
		t.Fatalf("Init via dot import: %v", err)
	}
	if err := callScriptOnEvent(si.i, EVENT_MOUSE_BUTTON_PRESSED, 1, FAMILY_MOUSE); err != nil {
		t.Fatalf("OnEvent via dot import: %v", err)
	}
	res, err := si.i.Eval("__mhub_script.gotEvent")
	if err != nil {
		t.Fatalf("read script state: %v", err)
	}
	want := string(EVENT_MOUSE_BUTTON_PRESSED) + ":" + string(FAMILY_MOUSE)
	if got := res.String(); got != want {
		t.Fatalf("OnEvent result = %q, want %q", got, want)
	}
}

// TestYaegiDotImportMacro 验证宏可以使用点导入并调用 RegisterMacro
func TestYaegiDotImportMacro(t *testing.T) {
	const src = `package main

import (
	"context"
	"time"
	. "github.com/Miuzarte/mhub-go"
)

func Init() error {
	RegisterMacro("dot", func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Millisecond):
			}
		}
	})
	return nil
}
`

	r := newTestRuntime(t, Options{DisableDeviceExtensions: true, DisableWatch: true})
	path := filepath.Join(t.TempDir(), "dotmacro.go")
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	if err := loader.LoadMacro(path, r); err != nil {
		t.Fatalf("LoadMacro with dot import failed: %v", err)
	}
	defer loader.Close()

	if err := r.StartMacro("dot"); err != nil {
		t.Fatalf("StartMacro: %v", err)
	}
	if !r.IsMacroRunning("dot") {
		t.Fatalf("macro should be running")
	}
	if err := r.StopMacro("dot"); err != nil {
		t.Fatalf("StopMacro: %v", err)
	}
	waitFor(t, 2*time.Second, "dot macro stops", func() bool { return !r.IsMacroRunning("dot") })
}

// TestYaegiDotImportWhitelistStillApplies 保证点导入不会绕过导入白名单
func TestYaegiDotImportWhitelistStillApplies(t *testing.T) {
	const src = `package main

import . "github.com/traefik/yaegi/interp"

func NewScript() *MyScript { return nil }
`
	r := newTestRuntime(t, Options{DisableDeviceExtensions: true, DisableWatch: true})
	path := filepath.Join(t.TempDir(), "badimport.go")
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	_, err := loader.LoadScript(path, r)
	if err == nil {
		t.Fatalf("dot import of disallowed package should fail")
	}
	if !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestYaegiZerologImport 验证脚本可以导入 github.com/rs/zerolog,
// 并配合 ZeroLog() 链式写日志
func TestYaegiZerologImport(t *testing.T) {
	const src = `package main

import (
	"github.com/rs/zerolog"
	. "github.com/Miuzarte/mhub-go"
)

type Script struct {
	ScriptMeta
}

func NewScript() *Script { return &Script{} }

func (s *Script) Init() error {
	log := ZeroLog()
	log.Info().Str("k", "v").Msg("hello from script")
	_ = zerolog.DebugLevel
	return nil
}

func (s *Script) OnEvent(event Event, arg int, family Family) {}
`
	r := newTestRuntime(t, Options{})
	path := filepath.Join(t.TempDir(), "zerolog.go")
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	si, err := loader.LoadScript(path, r)
	if err != nil {
		t.Fatalf("LoadScript with zerolog import: %v", err)
	}
	defer loader.Close()
	if err := callScriptInit(si.i); err != nil {
		t.Fatalf("Init: %v", err)
	}
}

// TestYaegiZerologSubpackageRejected 验证白名单只放行 zerolog 主包
func TestYaegiZerologSubpackageRejected(t *testing.T) {
	const src = `package main

import . "github.com/Miuzarte/mhub-go"
import _ "github.com/rs/zerolog/log"

type Script struct{}
func NewScript() *Script { return &Script{} }
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event Event, arg int, family Family) {}
`
	r := newTestRuntime(t, Options{})
	path := filepath.Join(t.TempDir(), "badzerolog.go")
	os.WriteFile(path, []byte(src), 0o644)
	loader := newYaegiLoader(r.logf)
	if _, err := loader.LoadScript(path, r); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("expected whitelist error for zerolog subpackage, got %v", err)
	}
}

// TestExamplesUseDotImport 直接加载仓库内 examples 下的脚本与宏,
// 确认点导入写法在真实示例上可运行 (含脚本驱动宏启动/停止)
func TestExamplesUseDotImport(t *testing.T) {
	r := newTestRuntime(t, Options{
		DisableDeviceExtensions: true,
		DisableWatch:            true,
		Injector:                &fakeInjector{},
	})
	loader := newYaegiLoader(r.logf)
	defer loader.Close()

	si, err := loader.LoadScript(filepath.Join("examples", "scripts", "r6s.go"), r)
	if err != nil {
		t.Fatalf("LoadScript examples/scripts/r6s.go: %v", err)
	}
	if err := callScriptInit(si.i); err != nil {
		t.Fatalf("Init: %v", err)
	}

	if err := loader.LoadMacro(filepath.Join("examples", "macros", "quickclicker.go"), r); err != nil {
		t.Fatalf("LoadMacro examples/macros/quickclicker.go: %v", err)
	}

	// 狙击键一 (G8, 逻辑键号=10) 按下启动 QuickLeft, 松开停止
	if err := callScriptOnEvent(si.i, EVENT_MOUSE_BUTTON_PRESSED, 10, FAMILY_MOUSE); err != nil {
		t.Fatalf("OnEvent press: %v", err)
	}
	waitFor(t, 2*time.Second, "QuickLeft starts", func() bool { return r.IsMacroRunning("QuickLeft") })
	time.Sleep(30 * time.Millisecond)
	if err := callScriptOnEvent(si.i, EVENT_MOUSE_BUTTON_RELEASED, 10, FAMILY_MOUSE); err != nil {
		t.Fatalf("OnEvent release: %v", err)
	}
	waitFor(t, 2*time.Second, "QuickLeft stops", func() bool { return !r.IsMacroRunning("QuickLeft") })
}

// TestExampleQuickLeftPanicTerminates 验证示例宏的 panic+recover 终端路径:
// 注入出错时宏自行结束, 并仍会尝试松开左键
func TestExampleQuickLeftPanicTerminates(t *testing.T) {
	inj := &failInjector{}
	r := newTestRuntime(t, Options{Injector: inj})
	loader := newYaegiLoader(r.logf)
	defer loader.Close()

	if err := loader.LoadMacro(filepath.Join("examples", "macros", "quickclicker.go"), r); err != nil {
		t.Fatalf("LoadMacro examples/macros/quickclicker.go: %v", err)
	}
	if err := r.StartMacro("QuickLeft"); err != nil {
		t.Fatalf("StartMacro: %v", err)
	}
	waitFor(t, 2*time.Second, "macro terminates after inject panic", func() bool {
		return !r.IsMacroRunning("QuickLeft")
	})

	calls := inj.Calls()
	joined := strings.Join(calls, ";")
	if !strings.Contains(joined, "mouseBtn 1 down=true") {
		t.Fatalf("expected press attempt, calls=%v", calls)
	}
	if !strings.Contains(joined, "mouseBtn 1 down=false") {
		t.Fatalf("expected release fallback, calls=%v", calls)
	}
}
