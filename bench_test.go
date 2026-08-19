package mhub

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkOnEventCall(b *testing.B) {
	dir := b.TempDir()
	scriptPath := filepath.Join(dir, "s.go")
	src := `package main

import . "github.com/Miuzarte/mhub-go"

type Script struct{}
func NewScript() *Script { return &Script{} }
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event Event, arg int, family Family) {}
`
	if err := os.WriteFile(scriptPath, []byte(src), 0o644); err != nil {
		b.Fatal(err)
	}
	r, err := New(Options{
		RootDir:                 dir,
		DisableWatch:            true,
		DisableDeviceExtensions: true,
		DisableAutoRecreate:     true,
		LogOutput:               io.Discard,
	})
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()

	loader := newYaegiLoader(r.logf)
	si, err := loader.LoadScript(scriptPath, r)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := callScriptOnEvent(si.i, "MOUSE_BUTTON_PRESSED", 1, "mouse"); err != nil {
			b.Fatal(err)
		}
	}
}
