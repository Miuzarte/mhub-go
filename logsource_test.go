package mhub

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// lockedBuffer 是线程安全的日志输出捕获器
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// newLogTestRuntime 创建带可捕获日志输出的隔离运行时
func newLogTestRuntime(t *testing.T, dir string, out io.Writer) *Runtime {
	t.Helper()
	r, err := New(Options{
		RootDir:                 dir,
		LogOutput:               out,
		Debug:                   true,
		DisableWatch:            true,
		DisableDeviceExtensions: true,
		DisableAutoRecreate:     true,
		PollInterval:            2 * time.Millisecond,
		FocusInterval:           20 * time.Millisecond,
		MacroStopTimeout:        2 * time.Second,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r
}

// TestScriptLogHasSourceField 验证解释器内脚本调用的日志带 _script 字段,
// 而宿主直接调用不带
func TestScriptLogHasSourceField(t *testing.T) {
	dir := t.TempDir()
	out := &lockedBuffer{}
	r := newLogTestRuntime(t, dir, out)

	const src = `package main

import (
	. "github.com/Miuzarte/mhub-go"
)

type Script struct {
	ScriptMeta
}

func NewScript() *Script {
	s := &Script{}
	s.Enabled = true
	return s
}

func (s *Script) Init() error {
	OutputLogMessage("hello %s", "script")
	OutputDebugMessage("debug %d", 1)
	ZeroLog().Info().Str("k", "v").Msg("zero log")
	return nil
}

func (s *Script) OnEvent(event Event, arg int, family Family) {}
`
	path := filepath.Join(dir, "scripts", "demo.go")
	writeFile(t, path, src)
	loader := newYaegiLoader(r.logf)
	defer loader.Close()
	si, err := loader.LoadScript(path, r)
	if err != nil {
		t.Fatalf("LoadScript: %v", err)
	}
	if err := si.callInit(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	_ = r.OutputLogMessage("host log")

	got := ansiRe.ReplaceAllString(out.String(), "")
	for _, want := range []string{"hello script", "debug 1", "zero log", "host log"} {
		if !strings.Contains(got, want) {
			t.Errorf("log output missing %q\n%s", want, got)
		}
	}
	if n := strings.Count(got, "_script="); n != 3 {
		t.Errorf("_script field count = %d, want 3 (host log should not carry it)\n%s", n, got)
	}
}

// TestMacroLogHasSourceField 验证宏文件内调用的日志带 _macro 字段
func TestMacroLogHasSourceField(t *testing.T) {
	dir := t.TempDir()
	out := &lockedBuffer{}
	r := newLogTestRuntime(t, dir, out)

	const src = `package main

import (
	"context"

	. "github.com/Miuzarte/mhub-go"
)

func Init() error {
	OutputLogMessage("from %s", "macro")
	RegisterMacro("mm", func(ctx context.Context) {})
	return nil
}
`
	path := filepath.Join(dir, "macros", "mm.go")
	writeFile(t, path, src)
	loader := newYaegiLoader(r.logf)
	defer loader.Close()
	if err := loader.LoadMacro(path, r); err != nil {
		t.Fatalf("LoadMacro: %v", err)
	}

	got := ansiRe.ReplaceAllString(out.String(), "")
	for _, want := range []string{"from macro", "_macro=mm"} {
		if !strings.Contains(got, want) {
			t.Errorf("log output missing %q\n%s", want, got)
		}
	}
	if strings.Contains(got, "_script=") {
		t.Errorf("macro log should not carry _script field\n%s", got)
	}
}

// TestMacroLogUsesRegisteredName 验证宏体日志按注册宏名标记,
// 同一个宏文件注册的多个宏可以区分
func TestMacroLogUsesRegisteredName(t *testing.T) {
	dir := t.TempDir()

	const src = `package main

import (
	"context"

	. "github.com/Miuzarte/mhub-go"
)

func Init() error {
	RegisterMacro("one", func(ctx context.Context) { OutputLogMessage("one body") })
	RegisterMacro("two", func(ctx context.Context) { OutputLogMessage("two body") })
	return nil
}
`
	path := filepath.Join(dir, "macros", "mm.go")
	writeFile(t, path, src)
	out := &lockedBuffer{}
	r := newLogTestRuntime(t, dir, out)
	// New 已无条件加载 macros/ 下的宏文件
	if err := r.StartMacro("one"); err != nil {
		t.Fatalf("StartMacro one: %v", err)
	}
	if err := r.StartMacro("two"); err != nil {
		t.Fatalf("StartMacro two: %v", err)
	}
	waitFor(t, 2*time.Second, "both macro logs", func() bool {
		return strings.Contains(out.String(), "one body") && strings.Contains(out.String(), "two body")
	})

	got := ansiRe.ReplaceAllString(out.String(), "")
	for _, want := range []string{"_macro=one", "_macro=two"} {
		if !strings.Contains(got, want) {
			t.Errorf("log output missing %q\n%s", want, got)
		}
	}
	if strings.Contains(got, "_macro=mm") {
		t.Errorf("macro body log should use registered name, not file name\n%s", got)
	}
}

// TestScriptRegisteredMacroCleanup 验证脚本注册的宏在脚本停用时被回收:
// 日志按脚本名标记, 停用后宏注册被删除且运行中的实例被停止
func TestScriptRegisteredMacroCleanup(t *testing.T) {
	dir := t.TempDir()

	const src = `package main

import (
	"context"

	. "github.com/Miuzarte/mhub-go"
)

type Script struct {
	ScriptMeta
}

func NewScript() *Script {
	s := &Script{}
	s.Enabled = true
	return s
}

func (s *Script) Init() error {
	RegisterMacro("sm", func(ctx context.Context) {
		OutputLogMessage("script macro running")
		<-ctx.Done()
	})
	return nil
}

func (s *Script) OnEvent(event Event, arg int, family Family) {}
`
	path := filepath.Join(dir, "scripts", "demo.go")
	writeFile(t, path, src)
	out := &lockedBuffer{}
	r := newLogTestRuntime(t, dir, out)
	// New 加载并激活脚本, Init 里注册宏 sm
	if err := r.StartMacro("sm"); err != nil {
		t.Fatalf("StartMacro sm: %v", err)
	}
	waitFor(t, 2*time.Second, "script macro log", func() bool {
		return strings.Contains(out.String(), "script macro running")
	})
	got := ansiRe.ReplaceAllString(out.String(), "")
	if !strings.Contains(got, "_script=demo") {
		t.Errorf("script-registered macro log should carry _script field\n%s", got)
	}

	// 停用脚本 -> 回收脚本注册的宏
	r.mu.Lock()
	r.stopScriptLocked()
	r.mu.Unlock()

	if err := r.StartMacro("sm"); !errors.Is(err, ErrMacroNotFound) {
		t.Fatalf("StartMacro sm after cleanup = %v, want ErrMacroNotFound", err)
	}
	waitFor(t, 2*time.Second, "script macro stopped", func() bool {
		return !r.IsMacroRunning("sm")
	})
}
