package mhub

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHotReloadOnScriptChange(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "hot.log")
	scriptPath := filepath.Join(dir, "scripts", "demo.go")
	writeFile(t, scriptPath, scriptWithMarker(logPath, "v1"))
	writeConfig(t, dir, `{"scripts":[{"file":"demo","enabled":true}]}`)

	r := newTestRuntime(t, Options{RootDir: dir, Debounce: 50 * time.Millisecond, DisableWatch: false})
	waitFor(t, 3*time.Second, "v1 loaded", func() bool {
		return strings.Contains(readLog(t, logPath), "v1")
	})

	writeFile(t, scriptPath, scriptWithMarker(logPath, "v2"))
	waitFor(t, 5*time.Second, "v2 loaded after file change", func() bool {
		return strings.Contains(readLog(t, logPath), "v2")
	})
	_ = r
}

func TestHotReloadOnMacroAdd(t *testing.T) {
	dir := t.TempDir()
	r := newTestRuntime(t, Options{RootDir: dir, Debounce: 50 * time.Millisecond, DisableWatch: false})

	macroPath := filepath.Join(dir, "macros", "m1.go")
	macroSrc := `package main

import (
	"context"

	. "github.com/Miuzarte/mhub-go"
)

func Init() {
	RegisterMacro("added", func(ctx context.Context) { <-ctx.Done() })
}
`
	writeFile(t, macroPath, macroSrc)

	waitFor(t, 5*time.Second, "macro registered after file add", func() bool {
		return r.StartMacro("added") == nil
	})
	must(t, r.StopMacro("added"))
}

func TestHotReloadOnConfigChange(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "cfg.log")
	writeLoggingScript(t, dir, "demo", logPath)
	writeConfig(t, dir, `{"tickrate":250}`)
	r := newTestRuntime(t, Options{RootDir: dir, Debounce: 50 * time.Millisecond, DisableWatch: false})
	waitFor(t, 3*time.Second, "demo active", func() bool { return r.ActiveScript() == "demo" })

	writeConfig(t, dir, `{"tickrate":500}`)
	waitFor(t, 5*time.Second, "tickrate applied after config change", func() bool {
		return r.GetTickrate() == 500
	})
}
