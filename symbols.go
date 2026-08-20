package mhub

import "reflect"

// Symbols 是提供给 Yaegi 解释器的 mhub 符号表:
// 函数、类型与常量都是包内的真实声明, 脚本/宏通过
// import . "github.com/Miuzarte/mhub-go" 直接使用
var Symbols = buildSymbols()

// buildSymbols 组装符号表 (vkSymbols 单独维护, 避免 symbols.go 过长)
func buildSymbols() map[string]map[string]reflect.Value {
	m := map[string]map[string]reflect.Value{
		"github.com/Miuzarte/mhub-go/mhub": {
			"Runtime":    reflect.ValueOf((*Runtime)(nil)),
			"ScriptMeta": reflect.ValueOf((*ScriptMeta)(nil)),
			"Event":      reflect.ValueOf((*Event)(nil)),
			"Family":     reflect.ValueOf((*Family)(nil)),
			"KeyCode":    reflect.ValueOf((*KeyCode)(nil)),
			"Modifier":   reflect.ValueOf((*Modifier)(nil)),

			"EVENT_PROFILE_ACTIVATED":     reflect.ValueOf(EVENT_PROFILE_ACTIVATED),
			"EVENT_PROFILE_DEACTIVATED":   reflect.ValueOf(EVENT_PROFILE_DEACTIVATED),
			"EVENT_MOUSE_BUTTON_PRESSED":  reflect.ValueOf(EVENT_MOUSE_BUTTON_PRESSED),
			"EVENT_MOUSE_BUTTON_RELEASED": reflect.ValueOf(EVENT_MOUSE_BUTTON_RELEASED),
			"FAMILY_KEYBOARD":             reflect.ValueOf(FAMILY_KEYBOARD),
			"FAMILY_LHC":                  reflect.ValueOf(FAMILY_LHC),
			"FAMILY_MOUSE":                reflect.ValueOf(FAMILY_MOUSE),

			// 热键修饰键
			"MOD_NONE":    reflect.ValueOf(MOD_NONE),
			"MOD_ALT":     reflect.ValueOf(MOD_ALT),
			"MOD_CONTROL": reflect.ValueOf(MOD_CONTROL),
			"MOD_SHIFT":   reflect.ValueOf(MOD_SHIFT),
			"MOD_WIN":     reflect.ValueOf(MOD_WIN),

			// 生命周期
			"Close":        reflect.ValueOf(Close),
			"Done":         reflect.ValueOf(Done),
			"ActiveScript": reflect.ValueOf(ActiveScript),
			"Reload":       reflect.ValueOf(Reload),
			"Reset":        reflect.ValueOf(Reset),

			// Tickrate
			"GetTickrate": reflect.ValueOf(GetTickrate),
			"SetTickrate": reflect.ValueOf(SetTickrate),

			// 鼠标
			"EnablePrimaryMouseButtonEvents": reflect.ValueOf(EnablePrimaryMouseButtonEvents),
			"IsMouseButtonPressed":           reflect.ValueOf(IsMouseButtonPressed),
			"PressMouseButton":               reflect.ValueOf(PressMouseButton),
			"ReleaseMouseButton":             reflect.ValueOf(ReleaseMouseButton),
			"PressAndReleaseMouseButton":     reflect.ValueOf(PressAndReleaseMouseButton),
			"MoveMouseRelative":              reflect.ValueOf(MoveMouseRelative),
			"MoveMouseTo":                    reflect.ValueOf(MoveMouseTo),
			"MoveMouseToVirtual":             reflect.ValueOf(MoveMouseToVirtual),
			"MoveMouseWheel":                 reflect.ValueOf(MoveMouseWheel),
			"GetMousePosition":               reflect.ValueOf(GetMousePosition),

			// 键盘 (VK 键码, 见 vkSymbols 的 VK_* 常量)
			"PressKey":           reflect.ValueOf(PressKey),
			"ReleaseKey":         reflect.ValueOf(ReleaseKey),
			"PressAndReleaseKey": reflect.ValueOf(PressAndReleaseKey),
			"IsModifierPressed":  reflect.ValueOf(IsModifierPressed),
			"IsKeyLockOn":        reflect.ValueOf(IsKeyLockOn),

			// 宏
			"RegisterMacro":  reflect.ValueOf(RegisterMacro),
			"StartMacro":     reflect.ValueOf(StartMacro),
			"StopMacro":      reflect.ValueOf(StopMacro),
			"ToggleMacro":    reflect.ValueOf(ToggleMacro),
			"IsMacroRunning": reflect.ValueOf(IsMacroRunning),

			// 热键
			"RegisterHotkey": reflect.ValueOf(RegisterHotkey),

			// 工具
			"Sleep":              reflect.ValueOf(Sleep),
			"SleepCtx":           reflect.ValueOf(SleepCtx),
			"GetRunningTime":     reflect.ValueOf(GetRunningTime),
			"GetDate":            reflect.ValueOf(GetDate),
			"OutputLogMessage":   reflect.ValueOf(OutputLogMessage),
			"OutputDebugMessage": reflect.ValueOf(OutputDebugMessage),
			"ClearLog":           reflect.ValueOf(ClearLog),
			"ZeroLog":            reflect.ValueOf(ZeroLog),
			"GetMKeyState":       reflect.ValueOf(GetMKeyState),
			"SetMKeyState":       reflect.ValueOf(SetMKeyState),

			// GHUB 兼容 no-op
			"OutputLCDMessage":         reflect.ValueOf(OutputLCDMessage),
			"ClearLCD":                 reflect.ValueOf(ClearLCD),
			"SetBacklightColor":        reflect.ValueOf(SetBacklightColor),
			"SetBacklightBlinking":     reflect.ValueOf(SetBacklightBlinking),
			"SetBacklightTimeout":      reflect.ValueOf(SetBacklightTimeout),
			"SetMouseDPITable":         reflect.ValueOf(SetMouseDPITable),
			"SetMouseDPITableIndex":    reflect.ValueOf(SetMouseDPITableIndex),
			"SetSteeringWheelProperty": reflect.ValueOf(SetSteeringWheelProperty),
			"SetMouseSpeed":            reflect.ValueOf(SetMouseSpeed),
			"GetMouseSpeed":            reflect.ValueOf(GetMouseSpeed),
			"IncrementMouseSpeed":      reflect.ValueOf(IncrementMouseSpeed),
			"DecrementMouseSpeed":      reflect.ValueOf(DecrementMouseSpeed),
		},
	}
	pkg := m["github.com/Miuzarte/mhub-go/mhub"]
	for k, v := range vkSymbols {
		pkg[k] = v
	}
	return m
}
