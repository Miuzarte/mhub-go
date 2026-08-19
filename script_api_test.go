package mhub

import (
	"context"
	"io"
	"testing"
	"time"
)

// TestScriptAPIRoutesToGlobal 验证包级脚本 API 委托给全局 Runtime,
// Close 清空全局后返回 ErrNoDefaultRuntime (本测试关闭自动重建)
func TestScriptAPIRoutesToGlobal(t *testing.T) {
	r, err := New(Options{
		RootDir:                 t.TempDir(),
		DisableWatch:            true,
		DisableDeviceExtensions: true,
		DisableAutoRecreate:     true,
		LogOutput:               io.Discard,
		Injector:                &fakeInjector{},
		KeyState:                newFakeKeyState(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := SetTickrate(500); err != nil {
		t.Fatalf("SetTickrate: %v", err)
	}
	if GetTickrate() != 500 {
		t.Fatalf("GetTickrate = %d, want 500", GetTickrate())
	}

	SetMKeyState(7)
	if GetMKeyState() != 7 {
		t.Fatalf("GetMKeyState = %d, want 7", GetMKeyState())
	}

	if err := RegisterMacro("api", func(ctx context.Context) { <-ctx.Done() }); err != nil {
		t.Fatalf("RegisterMacro: %v", err)
	}
	if err := StartMacro("api"); err != nil {
		t.Fatalf("StartMacro: %v", err)
	}
	waitFor(t, 2*time.Second, "api macro running", func() bool { return IsMacroRunning("api") })
	if err := StopMacro("api"); err != nil {
		t.Fatalf("StopMacro: %v", err)
	}
	waitFor(t, 2*time.Second, "api macro stopped", func() bool { return !IsMacroRunning("api") })

	if err := OutputLogMessage("script api %d", 1); err != nil {
		t.Fatalf("OutputLogMessage: %v", err)
	}
	if ZeroLog() == nil || ZeroLog() != r.ZeroLog() {
		t.Fatal("ZeroLog should return the global runtime logger")
	}
	if GetRunningTime() <= 0 {
		t.Fatalf("GetRunningTime = %d, want > 0", GetRunningTime())
	}
	Sleep(0)

	if err := r.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := SetTickrate(250); err != ErrNoDefaultRuntime {
		t.Fatalf("SetTickrate after Close = %v, want ErrNoDefaultRuntime", err)
	}
}

// TestCloseAutoRecreatesGlobal 验证全局 Runtime 被 Close 后自动用相同 Options 重建
func TestCloseAutoRecreatesGlobal(t *testing.T) {
	r, err := New(Options{
		RootDir:                 t.TempDir(),
		DisableWatch:            true,
		DisableDeviceExtensions: true,
		Tickrate:                500,
		LogOutput:               io.Discard,
		Injector:                &fakeInjector{},
		KeyState:                newFakeKeyState(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	SetMKeyState(3)

	if err := r.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	nr := apiRuntime()
	if nr == nil {
		t.Fatal("global runtime should be recreated after Close")
	}
	if nr == r {
		t.Fatal("recreated runtime should be a new instance")
	}
	if GetTickrate() != 500 {
		t.Fatalf("recreated GetTickrate = %d, want 500", GetTickrate())
	}
	if GetMKeyState() != 0 {
		t.Fatalf("recreated GetMKeyState = %d, want 0", GetMKeyState())
	}

	// 收尾: 清空全局后再关掉重建的实例, 避免再次自动重建
	SetDefaultRuntime(nil)
	nr.Close()
}

// TestResetRecreatesGlobal 验证 Reset() 用相同 Options 重建全局 Runtime
func TestResetRecreatesGlobal(t *testing.T) {
	r, err := New(Options{
		RootDir:                 t.TempDir(),
		DisableWatch:            true,
		DisableDeviceExtensions: true,
		DisableAutoRecreate:     true,
		Tickrate:                750,
		LogOutput:               io.Discard,
		Injector:                &fakeInjector{},
		KeyState:                newFakeKeyState(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	SetMKeyState(9)

	if err := Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}

	nr := apiRuntime()
	if nr == nil || nr == r {
		t.Fatalf("Reset should replace global runtime (old=%p new=%p)", r, nr)
	}
	if GetTickrate() != 750 {
		t.Fatalf("after Reset GetTickrate = %d, want 750", GetTickrate())
	}
	if GetMKeyState() != 0 {
		t.Fatalf("after Reset GetMKeyState = %d, want 0", GetMKeyState())
	}
	select {
	case <-r.Done():
	default:
		t.Fatal("old runtime should be closed after Reset")
	}

	SetDefaultRuntime(nil)
	nr.Close()
}

// TestRuntimeResetNonGlobal 验证任意 Runtime 实例都可以 Reset:
// 非全局实例重建后全局保持不变; 全局实例重建后新实例接替全局
func TestRuntimeResetNonGlobal(t *testing.T) {
	a := newTestRuntime(t, Options{}) // 全局 = a
	b := newTestRuntime(t, Options{}) // 全局 = b
	b.SetMKeyState(5)

	// 重置非全局实例 a: 全局应保持 b
	na, err := a.Reset()
	if err != nil {
		t.Fatalf("a.Reset: %v", err)
	}
	if na == a {
		t.Fatal("a.Reset should return a new instance")
	}
	if apiRuntime() != b {
		t.Fatal("global runtime should remain b after resetting non-global a")
	}
	if na.GetMKeyState() != 0 {
		t.Fatalf("new instance should be fresh, GetMKeyState = %d", na.GetMKeyState())
	}
	select {
	case <-a.Done():
	default:
		t.Fatal("old a should be closed after Reset")
	}

	// 重置全局实例 b: 新实例应接替成为全局
	nb, err := b.Reset()
	if err != nil {
		t.Fatalf("b.Reset: %v", err)
	}
	if nb == b {
		t.Fatal("b.Reset should return a new instance")
	}
	if apiRuntime() != nb {
		t.Fatal("new instance of global b should become global")
	}
	select {
	case <-b.Done():
	default:
		t.Fatal("old b should be closed after Reset")
	}

	SetDefaultRuntime(nil)
	nb.Close()
	na.Close()
}

// TestSetDefaultRuntimeSwitch 验证 SetDefaultRuntime 手动切换全局 Runtime
func TestSetDefaultRuntimeSwitch(t *testing.T) {
	a, err := New(Options{
		RootDir:                 t.TempDir(),
		DisableWatch:            true,
		DisableDeviceExtensions: true,
		DisableAutoRecreate:     true,
		LogOutput:               io.Discard,
	})
	if err != nil {
		t.Fatalf("New a: %v", err)
	}
	defer a.Close()

	b, err := New(Options{
		RootDir:                 t.TempDir(),
		DisableWatch:            true,
		DisableDeviceExtensions: true,
		DisableAutoRecreate:     true,
		LogOutput:               io.Discard,
	})
	if err != nil {
		t.Fatalf("New b: %v", err)
	}
	defer b.Close()

	SetDefaultRuntime(a)
	a.SetMKeyState(1)
	if GetMKeyState() != 1 {
		t.Fatalf("default should be a, GetMKeyState = %d", GetMKeyState())
	}
	SetDefaultRuntime(b)
	b.SetMKeyState(2)
	if GetMKeyState() != 2 {
		t.Fatalf("default should be b, GetMKeyState = %d", GetMKeyState())
	}
}
