package mhub

import (
	"context"
	"testing"
	"time"
)

func TestSleepCtxDuration(t *testing.T) {
	r := newTestRuntime(t, Options{})

	start := time.Now()
	if !r.SleepCtx(context.Background(), 20*time.Millisecond) {
		t.Fatal("SleepCtx should return true on timer")
	}
	if elapsed := time.Since(start); elapsed < 15*time.Millisecond {
		t.Fatalf("SleepCtx returned too early: %v", elapsed)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if r.SleepCtx(ctx, time.Second) {
		t.Fatal("SleepCtx should return false on cancelled ctx")
	}
	//lint:ignore SA1012 故意验证 nil ctx 按 Background 处理
	if !r.SleepCtx(nil, time.Millisecond) {
		t.Fatal("nil ctx should behave like Background and timer should fire")
	}
}
