//go:build ignore

// R6S 示例脚本: 全自动/半自动压枪 + 半自动连点
//
// 状态来源: streamer 通过 TCP 远程注入以下全局变量 (事件循环 eval 覆盖):
//
//	WeaponType  string  // "none" / "semi" / "full", 当前武器类型
//	FAspeed      float64 // 全自动压枪速度 (当前 alt 档)
//	FAfrac       int     // 全自动小数位
//	SAspeed      float64 // 半自动压枪速度 (当前 alt 档)
//	SAfrac       int     // 半自动小数位
//
// 热键 (脚本内 RegisterHotkey 注册, 脚本停用自动注销):
//
//	Alt+Up/Alt+Down     调 SpeedOffset
//	Alt+Right/Alt+Left  调 HoriJitterBase
package main

import (
	"context"
	"math/rand/v2"
	"sync/atomic"
	"time"

	. "github.com/Miuzarte/mhub-go"
)

// 鼠标按钮 (G Hub 编号)
const (
	BTN_PRIMARY     = 1 // 左键 (G1)
	BTN_SECONDARY   = 2 // 右键 (G2)
	BTN_WHEEL_PRESS = 3 // 中键 (G3)
	BTN_BACKWARD    = 4 // 后退 (G4)
	BTN_FORWARD     = 5 // 前进 (G5)

	BTN_THUMB       = 6 // 拇指 (G6)
	BTN_WHEEL_LEFT  = 7 // 滚轮左 (G11)
	BTN_WHEEL_RIGHT = 8 // 滚轮右 (G12)
	BTN_MIDDLE      = 9 // 滚轮下方 Profile Cycler (G9)

	BTN_SNIPER_FORWARD  = 10 // 前狙击键 (G8)
	BTN_SNIPER_BACKWARD = 11 // 后狙击键 (G7)
)

// 压枪参数 (由 streamer 远程注入, 默认零值)
// 变量名与 streamer pushWeaponState 推送的 key 一致
var (
	WeaponType string
	FaSpeed    int
	FaFrac     int
	SaSpeed    int
	SaFrac     int
)

// 调参状态 (热键可调)
var (
	SpeedOffset    = -4
	HoriJitterBase = 2
	horiSign       = 1
)

// semiAutoActive 标记半自动连点中, 防止连点注入的左键事件误启动 FullAuto
var semiAutoActive atomic.Bool

var (
	// inQuickLeft 狙击键按住状态 (复用 QuickLeft 宏)
	inQuickLeft  = false
	inQuickRight = false
)

type Script struct {
	ScriptMeta
}

func NewScript() *Script {
	s := &Script{}
	s.ProcessNames = []string{
		"RainbowSix.exe",
		// for testing
		"WindowsTerminal.exe",
	}
	s.WindowTitles = []string{"RainbowSix"}
	return s
}

func (s *Script) Init() error {
	// 启用左键/右键事件派发, 否则 OnEvent 收不到左键按下事件, FullAuto 无法触发
	EnablePrimaryMouseButtonEvents(true)

	// 注册热键调参 (Modifier + VK 键码)
	hotkeyHelper := func(mods Modifier, key KeyCode, fn func()) {
		if err := RegisterHotkey(mods, key, fn); err != nil {
			ZeroLog().Error().
				Err(err).
				Stringer("mods", mods).
				Stringer("key", key).
				Msg("failed to regsiter hotkey")
		}
	}
	hotkeyHelper(MOD_ALT, VK_UP, func() { SpeedOffset++ })
	hotkeyHelper(MOD_ALT, VK_DOWN, func() { SpeedOffset-- })
	hotkeyHelper(MOD_ALT, VK_RIGHT, func() { HoriJitterBase++ })
	hotkeyHelper(MOD_ALT, VK_LEFT, func() { HoriJitterBase-- })

	// 注册压枪宏 (脚本文件内注册, 与注入变量同解释器)
	macroHelper := func(name string, fn func(ctx context.Context)) {
		if err := RegisterMacro(name, fn); err != nil {
			ZeroLog().Error().
				Err(err).
				Str("macro", name).
				Msg("failed to register macro")
		}
	}
	macroHelper("FullAuto", FullAutoMacro)
	macroHelper("SemiAuto", SemiAutoMacro)

	OutputLogMessage("R6S script initialized")
	return nil
}

func (s *Script) OnEvent(event Event, arg int, family Family) {
	ZeroLog().Debug().
		Str("event", string(event)).
		Int("arg", arg).
		Send()

	if family != FAMILY_MOUSE {
		return
	}

	if inQuickLeft && arg == BTN_PRIMARY {
		return // 狙击键 QuickLeft 期间忽略左键事件
	}
	if inQuickRight && arg == BTN_SECONDARY {
		return
	}

	isPress := event == EVENT_MOUSE_BUTTON_PRESSED
	isRelease := event == EVENT_MOUSE_BUTTON_RELEASED

	switch arg {

	case BTN_PRIMARY:
		if isPress {
			if semiAutoActive.Load() {
				// 半自动连点注入的左键, 忽略
				return
			}
			StartMacro("FullAuto")
		} else if isRelease {
			StopMacro("FullAuto")
		}

	case BTN_WHEEL_PRESS:
		if isPress {
			StartMacro("SemiAuto")
		} else if isRelease {
			StopMacro("SemiAuto")
		}

	case BTN_SNIPER_FORWARD:
		if isPress {
			inQuickLeft = true
			StartMacro("QuickLeft")
		} else if isRelease {
			inQuickLeft = false
			StopMacro("QuickLeft")
		}

	case BTN_SNIPER_BACKWARD:
		if isPress {
			inQuickRight = true
			StartMacro("QuickRight")
		} else if isRelease {
			inQuickRight = false
			StopMacro("QuickRight")
		}

	case BTN_THUMB:
		if isPress {
			StartMacro("QuickSpace")
		} else if isRelease {
			StopMacro("QuickSpace")
		}

	}
}

func (s *Script) Close() {
	StopMacro("FullAuto")
	StopMacro("SemiAuto")
}

// jitterMag 复刻 streamer recoil: 25% -1, 25% +1, 其余不变
func jitterMag() int {
	b := HoriJitterBase
	if b <= 0 {
		return 0
	}
	switch rand.IntN(4) {
	case 0:
		return b - 1
	case 1:
		return b + 1
	default:
		return b
	}
}

// jitterDX 计算水平抖动位移 (全自动/半自动共用, 与 streamer applyRecoil 一致)
func jitterDX() int {
	dx := jitterMag() * horiSign
	horiSign = -horiSign
	return dx
}

// FullAutoMacro 全自动压枪: 左键按住期间, 右键按住时持续下移
func FullAutoMacro(ctx context.Context) {
	fracCount := 0
	for {
		if !SleepCtx(ctx, time.Second/125) {
			return
		}
		if !IsMouseButtonPressed(BTN_SECONDARY) {
			continue
		}
		if WeaponType != "full" {
			continue
		}

		fracCount++
		if fracCount > 9 {
			fracCount = 0
		}
		dy := max(0, FaSpeed+SpeedOffset)
		if fracCount < FaFrac {
			dy++
		}
		MoveMouseRelative(jitterDX(), dy)
	}
}

// SemiAutoMacro 半自动: 中键按住期间, 右键按住时连点左键 + 压枪
func SemiAutoMacro(ctx context.Context) {
	semiAutoActive.Store(true)
	defer semiAutoActive.Store(false)

	// 连点可能停在"按下"状态 (按下后 15ms 窗口内被 Stop), 退出时确保左键松开
	leftDown := false
	defer func() {
		if leftDown {
			_ = ReleaseMouseButton(BTN_PRIMARY)
		}
	}()

	fracCount := 0
	for {
		if !SleepCtx(ctx, time.Second/125) {
			return
		}
		if !IsMouseButtonPressed(BTN_SECONDARY) {
			continue
		}
		if WeaponType != "semi" {
			continue
		}

		fracCount++
		if fracCount > 9 {
			fracCount = 0
		}
		dy := max(0, SaSpeed+SpeedOffset)
		if fracCount < SaFrac {
			dy++
		}
		MoveMouseRelative(jitterDX(), dy)

		// 连点左键: 按下 15ms + 抬起 5ms (复刻 streamer Clicker)
		if err := PressMouseButton(BTN_PRIMARY); err != nil {
			return
		}
		leftDown = true
		if !SleepCtx(ctx, 15*time.Millisecond) {
			return
		}
		if err := ReleaseMouseButton(BTN_PRIMARY); err != nil {
			return
		}
		leftDown = false
		if !SleepCtx(ctx, 5*time.Millisecond) {
			return
		}
	}
}

func max[T int | int64 | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func min[T int | int64 | float64](a, b T) T {
	if a < b {
		return a
	}
	return b
}
