package mhub

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// 脚本 API 是 mhub 包里的真实包级函数 (IDE 可补全/检查),
// 底层委托给全局 Runtime (Viper 式单例) New 会把新 Runtime 注册为全局;
// 全局 Runtime 被 Close() 后会自动用相同 Options 重建, Reset() 可手动重建
var (
	globalMu sync.RWMutex
	globalRT *Runtime
)

// ErrNoDefaultRuntime 表示脚本 API 被调用时还没有全局 Runtime
var ErrNoDefaultRuntime = errors.New("mhub: no global runtime (call New first)")

// SetDefaultRuntime 把指定 Runtime 设为全局脚本 API 使用的 Runtime
func SetDefaultRuntime(r *Runtime) {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalRT = r
}

func apiRuntime() *Runtime {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return globalRT
}

// setGlobal 注册全局 Runtime
func setGlobal(r *Runtime) {
	globalMu.Lock()
	globalRT = r
	globalMu.Unlock()
}

// Reset 关闭当前全局 Runtime 并用相同 Options 重建
// (等价于对全局 Runtime 调用 Reset(), 新实例会接替成为全局)
// 未创建过全局 Runtime 时返回 ErrNoDefaultRuntime
func Reset() error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	_, err := r.Reset()
	return err
}

// ---- 生命周期/管理 ----

// Close 关闭全局 Runtime (无全局 Runtime 时返回 ErrNoDefaultRuntime)
// 全局 Runtime 被关闭后会自动用相同 Options 重建 (除非创建时设置了
// DisableAutoRecreate)
func Close() error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.Close()
}

// Done 返回全局 Runtime 的结束信号
func Done() <-chan struct{} {
	if r := apiRuntime(); r != nil {
		return r.Done()
	}
	return nil
}

// ActiveScript 返回当前活动脚本名
func ActiveScript() string {
	if r := apiRuntime(); r != nil {
		return r.ActiveScript()
	}
	return ""
}

// Reload 重载全局 Runtime 的脚本/宏/配置
func Reload() error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.Reload()
}

// ---- Tickrate ----

// GetTickrate 返回全局 Runtime 的轮询频率
func GetTickrate() int {
	if r := apiRuntime(); r != nil {
		return r.GetTickrate()
	}
	return 0
}

// SetTickrate 设置全局 Runtime 的轮询频率
func SetTickrate(hz int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.SetTickrate(hz)
}

// ---- 鼠标 ----

// EnablePrimaryMouseButtonEvents 启用/禁用左键事件
func EnablePrimaryMouseButtonEvents(enable bool) {
	if r := apiRuntime(); r != nil {
		r.EnablePrimaryMouseButtonEvents(enable)
	}
}

// IsMouseButtonPressed 查询鼠标按钮当前是否按下
func IsMouseButtonPressed(button int) bool {
	if r := apiRuntime(); r != nil {
		return r.IsMouseButtonPressed(button)
	}
	return false
}

// PressMouseButton 按下鼠标按钮
func PressMouseButton(button int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.PressMouseButton(button)
}

// ReleaseMouseButton 松开鼠标按钮
func ReleaseMouseButton(button int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.ReleaseMouseButton(button)
}

// PressAndReleaseMouseButton 点击一次鼠标按钮
func PressAndReleaseMouseButton(button int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.PressAndReleaseMouseButton(button)
}

// MoveMouseRelative 相对移动鼠标
func MoveMouseRelative(x, y int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.MoveMouseRelative(x, y)
}

// MoveMouseTo 移动鼠标到屏幕绝对坐标
func MoveMouseTo(x, y int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.MoveMouseTo(x, y)
}

// MoveMouseToVirtual 移动鼠标到虚拟屏幕坐标
func MoveMouseToVirtual(x, y int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.MoveMouseToVirtual(x, y)
}

// MoveMouseWheel 滚动滚轮
func MoveMouseWheel(clicks int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.MoveMouseWheel(clicks)
}

// GetMousePosition 返回鼠标当前位置 (无全局 Runtime 时返回 0,0 与错误)
func GetMousePosition() (x, y int, err error) {
	r := apiRuntime()
	if r == nil {
		return 0, 0, ErrNoDefaultRuntime
	}
	return r.GetMousePosition()
}

// ---- 键盘 ----

// PressKey 按下按键 (键名或 scancode)
func PressKey(keys ...any) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.PressKey(keys...)
}

// ReleaseKey 松开按键 (键名或 scancode)
func ReleaseKey(keys ...any) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.ReleaseKey(keys...)
}

// PressAndReleaseKey 点击按键 (键名或 scancode)
func PressAndReleaseKey(keys ...any) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.PressAndReleaseKey(keys...)
}

// PressKeyCode 按下虚拟键码
func PressKeyCode(vk int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.PressKeyCode(vk)
}

// ReleaseKeyCode 松开虚拟键码
func ReleaseKeyCode(vk int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.ReleaseKeyCode(vk)
}

// IsModifierPressed 查询修饰键是否按下
func IsModifierPressed(name string) bool {
	if r := apiRuntime(); r != nil {
		return r.IsModifierPressed(name)
	}
	return false
}

// IsKeyLockOn 查询锁定键状态
func IsKeyLockOn(name string) bool {
	if r := apiRuntime(); r != nil {
		return r.IsKeyLockOn(name)
	}
	return false
}

// ---- 宏 ----

// RegisterMacro 注册宏
func RegisterMacro(name string, fn func(ctx context.Context)) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.RegisterMacro(name, fn)
}

// RegisterHotkey 注册系统热键 (如 "alt+up"), 按下时调用 fn
func RegisterHotkey(combo string, fn func()) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.RegisterHotkey(combo, fn)
}

// StartMacro 启动宏
func StartMacro(name string) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.StartMacro(name)
}

// StopMacro 停止宏
func StopMacro(name string) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.StopMacro(name)
}

// ToggleMacro 切换宏运行状态
func ToggleMacro(name string) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.ToggleMacro(name)
}

// IsMacroRunning 查询宏是否在运行
func IsMacroRunning(name string) bool {
	if r := apiRuntime(); r != nil {
		return r.IsMacroRunning(name)
	}
	return false
}

// ---- 工具 ----

// Sleep 休眠指定时长
func Sleep(d time.Duration) {
	if r := apiRuntime(); r != nil {
		r.Sleep(d)
	}
}

// SleepCtx 休眠指定时长, ctx 取消时提前返回 false
func SleepCtx(ctx context.Context, d time.Duration) bool {
	if r := apiRuntime(); r != nil {
		return r.SleepCtx(ctx, d)
	}
	return false
}

// GetRunningTime 返回运行时已运行毫秒数
func GetRunningTime() int64 {
	if r := apiRuntime(); r != nil {
		return r.GetRunningTime()
	}
	return 0
}

// GetDate 返回当前时间字符串
func GetDate(format ...string) string {
	if r := apiRuntime(); r != nil {
		return r.GetDate(format...)
	}
	return ""
}

// OutputLogMessage 输出日志
func OutputLogMessage(format string, args ...any) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.OutputLogMessage(format, args...)
}

// OutputDebugMessage 输出调试日志
func OutputDebugMessage(format string, args ...any) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.OutputDebugMessage(format, args...)
}

// ClearLog 清空日志
func ClearLog() {
	if r := apiRuntime(); r != nil {
		r.ClearLog()
	}
}

// ZeroLog 返回全局 Runtime 的 zerolog.Logger (未创建全局 Runtime 时返回 nil)
func ZeroLog() *zerolog.Logger {
	if r := apiRuntime(); r != nil {
		return r.ZeroLog()
	}
	return nil
}

// GetMKeyState 返回 M 键状态
func GetMKeyState(family ...string) int {
	if r := apiRuntime(); r != nil {
		return r.GetMKeyState(family...)
	}
	return 0
}

// SetMKeyState 设置 M 键状态
func SetMKeyState(mkey int, family ...string) {
	if r := apiRuntime(); r != nil {
		r.SetMKeyState(mkey, family...)
	}
}

// ---- GHUB 兼容 no-op ----

// OutputLCDMessage 输出 LCD 消息 (v1 未实现, no-op)
func OutputLCDMessage(text string, timeout ...int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.OutputLCDMessage(text, timeout...)
}

// ClearLCD 清空 LCD (v1 未实现, no-op)
func ClearLCD() error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.ClearLCD()
}

// SetBacklightColor 设置背光颜色 (v1 未实现, no-op)
func SetBacklightColor(red, green, blue int, family ...string) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.SetBacklightColor(red, green, blue, family...)
}

// SetBacklightBlinking 设置背光闪烁 (v1 未实现, no-op)
func SetBacklightBlinking(red, green, blue int, family ...string) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.SetBacklightBlinking(red, green, blue, family...)
}

// SetBacklightTimeout 设置背光超时 (v1 未实现, no-op)
func SetBacklightTimeout(timeout int, family ...string) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.SetBacklightTimeout(timeout, family...)
}

// SetMouseDPITable 设置 DPI 表 (v1 未实现, no-op)
func SetMouseDPITable(values []int, index ...int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.SetMouseDPITable(values, index...)
}

// SetMouseDPITableIndex 设置 DPI 表索引 (v1 未实现, no-op)
func SetMouseDPITableIndex(index int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.SetMouseDPITableIndex(index)
}

// SetSteeringWheelProperty 设置方向盘属性 (v1 未实现, no-op)
func SetSteeringWheelProperty(device, property string, value any) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.SetSteeringWheelProperty(device, property, value)
}

// SetMouseSpeed 设置鼠标速度 (v1 未实现, no-op)
func SetMouseSpeed(speed int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.SetMouseSpeed(speed)
}

// GetMouseSpeed 返回鼠标速度 (v1 未实现, 返回 0)
func GetMouseSpeed() int {
	if r := apiRuntime(); r != nil {
		return r.GetMouseSpeed()
	}
	return 0
}

// IncrementMouseSpeed 增加鼠标速度 (v1 未实现, no-op)
func IncrementMouseSpeed(delta ...int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.IncrementMouseSpeed(delta...)
}

// DecrementMouseSpeed 减少鼠标速度 (v1 未实现, no-op)
func DecrementMouseSpeed(delta ...int) error {
	r := apiRuntime()
	if r == nil {
		return ErrNoDefaultRuntime
	}
	return r.DecrementMouseSpeed(delta...)
}
