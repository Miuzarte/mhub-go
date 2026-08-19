package mhub

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestYaegiLoaderScratch(t *testing.T) {
	dir := t.TempDir()
	r, err := New(Options{
		RootDir:                 dir,
		DisableWatch:            true,
		DisableDeviceExtensions: true,
		DisableAutoRecreate:     true,
		LogOutput:               io.Discard,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer r.Close()

	scriptsDir := filepath.Join(dir, "scripts")
	macrosDir := filepath.Join(dir, "macros")
	if err := os.MkdirAll(scriptsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(macrosDir, 0o755); err != nil {
		t.Fatal(err)
	}

	scriptPath := filepath.Join(scriptsDir, "demo.go")
	scriptSrc := `package main

import mhub "github.com/Miuzarte/mhub-go"

type Script struct { n int }

func NewScript() *Script { return &Script{} }

func (s *Script) Init() error { s.n = 1; return nil }
func (s *Script) OnEvent(event mhub.Event, arg int, family mhub.Family) {
	s.n += arg
	_ = mhub.EVENT_MOUSE_BUTTON_PRESSED
}
func (s *Script) Close() { s.n = 0 }
`
	_ = os.WriteFile(scriptPath, []byte(scriptSrc), 0o644)

	macroPath := filepath.Join(macrosDir, "demo_macro.go")
	macroSrc := `package main

import (
	"context"
	"time"

	. "github.com/Miuzarte/mhub-go"
)

func Init() {
	RegisterMacro("demo", func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Millisecond):
				MoveMouseRelative(1, 0)
			}
		}
	})
}
`
	_ = os.WriteFile(macroPath, []byte(macroSrc), 0o644)

	loader := newYaegiLoader(r.logf)
	si, err := loader.LoadScript(scriptPath, r)
	if err != nil {
		t.Fatalf("LoadScript: %v", err)
	}
	if err := si.callInit(); err != nil {
		t.Fatalf("callInit: %v", err)
	}
	si.callOnEvent(r, EVENT_MOUSE_BUTTON_PRESSED, 7, FAMILY_MOUSE)
	si.callClose(r)
	t.Log("script calls ok")

	if err := loader.LoadMacro(macroPath, r); err != nil {
		t.Fatalf("LoadMacro: %v", err)
	}
	if err := r.StartMacro("demo"); err != nil {
		t.Fatalf("StartMacro: %v", err)
	}
	time.Sleep(20 * time.Millisecond)
	if !r.IsMacroRunning("demo") {
		t.Fatal("macro not running")
	}
	if err := r.StopMacro("demo"); err != nil {
		t.Fatalf("StopMacro: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for r.IsMacroRunning("demo") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if r.IsMacroRunning("demo") {
		t.Fatal("macro still running after stop")
	}
}
