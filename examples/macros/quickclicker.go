//go:build ignore

// QuickClicker 三个连点宏 (QuickLeft / QuickRight / QuickSpace):
// 每个周期 20ms (按下 15ms, 松开 5ms), 由 clickerBuilder 统一实现
// 按下/松开与异常兜底 (panic 或取消时确保按键已松开)。
//
// 注意: 宏循环里不要查询被点击键的状态, 注入的点击会进入同一个输入流,
// GetAsyncKeyState 会被自己注入的按键抬起带偏, 导致只点一下或状态错乱;
// 激活/停止由脚本里的其他按键负责 (见 r6s 示例, 如 g502x 的狙击键 / gpw 的中键)。
package main

import (
	"context"
	"time"

	. "github.com/Miuzarte/mhub-go"
)

const (
	DEFAULT_HOLD_DURATION = 15 * time.Millisecond
	DEFAULT_GAP_DURATION  = 5 * time.Millisecond
)

func Init() {
	RegisterMacro("QuickLeft", clickerBuilder(
		"QuickLeft",
		func() error { return PressMouseButton(1) },
		func() error { return ReleaseMouseButton(1) },
		DEFAULT_HOLD_DURATION,
		DEFAULT_GAP_DURATION,
	))
	RegisterMacro("QuickRight", clickerBuilder(
		"QuickRight",
		func() error { return PressMouseButton(2) },
		func() error { return ReleaseMouseButton(2) },
		DEFAULT_HOLD_DURATION,
		DEFAULT_GAP_DURATION,
	))
	RegisterMacro("QuickSpace", clickerBuilder(
		"QuickSpace",
		func() error { return PressKey(VK_SPACE) },
		func() error { return ReleaseKey(VK_SPACE) },
		DEFAULT_HOLD_DURATION,
		DEFAULT_GAP_DURATION,
	))
}

func clickerBuilder(
	name string,
	press, release func() error,
	hold, gap time.Duration,
) func(ctx context.Context) {
	isPressed := false
	return func(ctx context.Context) {
		defer func() {
			if r := recover(); r != nil {
				OutputLogMessage("%s: %v\n", name, r)
			}
			if isPressed {
				_ = release()
				isPressed = false
			}
		}()

		for {
			isPressed = true
			panicIf(press())
			if !SleepCtx(ctx, hold) {
				return
			}
			panicIf(release())
			isPressed = false
			if !SleepCtx(ctx, gap) {
				return
			}
		}
	}
}

func panicIf(err error) {
	if err != nil {
		panic(err)
	}
}
