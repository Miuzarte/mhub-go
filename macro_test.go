package mhub

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func newMacroTestRuntime(t *testing.T) *Runtime {
	t.Helper()
	r := newTestRuntime(t, Options{})
	return r
}

func TestRegisterMacroErrors(t *testing.T) {
	r := newMacroTestRuntime(t)
	if err := r.RegisterMacro("", func(context.Context) {}); err == nil {
		t.Fatal("empty name should error")
	}
	if err := r.RegisterMacro("m", nil); err == nil {
		t.Fatal("nil body should error")
	}
	if err := r.RegisterMacro("m", func(context.Context) {}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := r.RegisterMacro("m", func(context.Context) {}); !errors.Is(err, ErrMacroExists) {
		t.Fatalf("duplicate should be ErrMacroExists, got %v", err)
	}
}

func TestMacroStartStopToggle(t *testing.T) {
	r := newMacroTestRuntime(t)
	if err := r.StartMacro("missing"); !errors.Is(err, ErrMacroNotFound) {
		t.Fatalf("StartMacro missing: %v", err)
	}

	var runs atomic.Int32
	r.RegisterMacro("counter", func(ctx context.Context) {
		runs.Add(1)
		<-ctx.Done()
	})

	if err := r.StartMacro("counter"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 2*time.Second, "macro running", func() bool { return r.IsMacroRunning("counter") })
	if err := r.StartMacro("counter"); err != nil {
		t.Fatalf("second start should be idempotent: %v", err)
	}
	waitFor(t, 2*time.Second, "macro body once", func() bool { return runs.Load() == 1 })
	if err := r.StopMacro("missing"); err != nil {
		t.Fatalf("StopMacro missing should be nil, got %v", err)
	}
	if err := r.StopMacro("counter"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 2*time.Second, "macro stops", func() bool { return !r.IsMacroRunning("counter") })

	if err := r.StartMacro("counter"); err != nil {
		t.Fatal(err)
	}
	if err := r.ToggleMacro("counter"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 2*time.Second, "toggle stops macro", func() bool { return !r.IsMacroRunning("counter") })
	if err := r.ToggleMacro("counter"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 2*time.Second, "toggle starts macro", func() bool { return r.IsMacroRunning("counter") })
}

func TestMacroContextCancel(t *testing.T) {
	r := newMacroTestRuntime(t)
	var cancelled atomic.Bool
	r.RegisterMacro("ctx", func(ctx context.Context) {
		<-ctx.Done()
		cancelled.Store(true)
	})
	if err := r.StartMacro("ctx"); err != nil {
		t.Fatal(err)
	}
	if err := r.StopMacro("ctx"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 2*time.Second, "ctx cancelled", func() bool { return cancelled.Load() })
}

func TestMacroStartAfterStopRunsNewBody(t *testing.T) {
	r := newMacroTestRuntime(t)
	var runs atomic.Int32
	r.RegisterMacro("once", func(ctx context.Context) {
		runs.Add(1)
		<-ctx.Done()
	})
	if err := r.StartMacro("once"); err != nil {
		t.Fatal(err)
	}
	r.StopMacro("once")
	waitFor(t, 2*time.Second, "first run exits", func() bool { return !r.IsMacroRunning("once") })
	if err := r.StartMacro("once"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, time.Second, "second run", func() bool { return runs.Load() == 2 })
	r.StopMacro("once")
}
