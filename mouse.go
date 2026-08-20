package mhub

import (
	"fmt"
	"time"
)

// standardButtonVK 是标准鼠标按钮 1..5 对应的虚拟键码
var standardButtonVK = [6]uint16{0, uint16(VK_LBUTTON), uint16(VK_RBUTTON), uint16(VK_MBUTTON), uint16(VK_XBUTTON1), uint16(VK_XBUTTON2)}

// EnablePrimaryMouseButtonEvents 控制是否向 OnEvent 派发鼠标按钮 1/2
// 的按下/抬起事件 (默认关闭, 与 G Hub 一致)
func (r *Runtime) EnablePrimaryMouseButtonEvents(enable bool) {
	r.primaryEvents.Store(enable)
}

// IsMouseButtonPressed 查询鼠标按钮当前状态: 1..5 为标准键
// (左/右/中/后退/前进), >5 由设备扩展提供 (如 logitech 扩展的 0x8110 映射)
func (r *Runtime) IsMouseButtonPressed(button int) bool {
	if button >= 1 && button <= 5 {
		return r.keys.Down(standardButtonVK[button])
	}
	return r.isDeviceButtonDown(button)
}

// PressMouseButton 按下鼠标按钮 (1..5)
func (r *Runtime) PressMouseButton(button int) error {
	return r.injector.MouseButton(button, true)
}

// ReleaseMouseButton 松开鼠标按钮 (1..5)
func (r *Runtime) ReleaseMouseButton(button int) error {
	return r.injector.MouseButton(button, false)
}

// PressAndReleaseMouseButton 按下并松开鼠标按钮 (1..5)
func (r *Runtime) PressAndReleaseMouseButton(button int) error {
	if err := r.injector.MouseButton(button, true); err != nil {
		return err
	}
	return r.injector.MouseButton(button, false)
}

// MoveMouseRelative 相对移动鼠标
func (r *Runtime) MoveMouseRelative(x, y int) error {
	return r.injector.MoveRelative(int32(x), int32(y))
}

// MoveMouseTo 把鼠标移到主屏归一化坐标 (0..65535)
func (r *Runtime) MoveMouseTo(x, y int) error {
	return r.injector.MoveTo(int32(x), int32(y), false)
}

// MoveMouseToVirtual 把鼠标移到虚拟桌面归一化坐标 (0..65535, 含多显示器)
func (r *Runtime) MoveMouseToVirtual(x, y int) error {
	return r.injector.MoveTo(int32(x), int32(y), true)
}

// MoveMouseWheel 滚动滚轮: 正数向上、负数向下, 单位为 "格" (1 格 = 120)
func (r *Runtime) MoveMouseWheel(clicks int) error {
	return r.injector.WheelClicks(int32(clicks))
}

// GetMousePosition 返回鼠标在主屏的归一化坐标 (0..65535)
func (r *Runtime) GetMousePosition() (x, y int, err error) {
	px, py, err := r.cursor.Position()
	if err != nil {
		return 0, 0, err
	}
	w, h := r.cursor.ScreenSize()
	if w <= 0 || h <= 0 {
		return 0, 0, fmt.Errorf("mhub: invalid screen size %dx%d", w, h)
	}
	return clampNorm(px, w), clampNorm(py, h), nil
}

func clampNorm(v, size int) int {
	n := v * 65535 / size
	if n < 0 {
		return 0
	}
	if n > 65535 {
		return 65535
	}
	return n
}

// pollLoop 以当前 tickrate (默认 250Hz) 轮询标准鼠标按钮 1..5 的边沿
func (r *Runtime) pollLoop() {
	for {
		timer := time.NewTimer(r.currentPollInterval())
		select {
		case <-r.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			r.pollButtons()
		}
	}
}

func (r *Runtime) pollButtons() {
	r.pollMu.Lock()
	defer r.pollMu.Unlock()
	for b := 1; b <= 5; b++ {
		down := r.keys.Down(standardButtonVK[b])
		if down == r.buttonPrev[b] {
			continue
		}
		r.buttonPrev[b] = down
		if b <= 2 && !r.primaryEvents.Load() {
			continue
		}
		if down {
			r.dispatchEvent(EVENT_MOUSE_BUTTON_PRESSED, b, FAMILY_MOUSE)
		} else {
			r.dispatchEvent(EVENT_MOUSE_BUTTON_RELEASED, b, FAMILY_MOUSE)
		}
	}
	r.trackLockKeys()
}

// lockKeyOrder 与 lockBits 的位序一致
var lockKeyOrder = [3]uint16{uint16(VK_CAPITAL), uint16(VK_NUMLOCK), uint16(VK_SCROLL)}

// initLockBits 用 GetKeyState 的当前值初始化软件锁键状态,
// 之后由 trackLockKeys 在轮询循环里跟踪物理按键边沿
func (r *Runtime) initLockBits() {
	var bits uint32
	r.pollMu.Lock()
	defer r.pollMu.Unlock()
	for i, vk := range lockKeyOrder {
		if r.keys.LockOn(vk) {
			bits |= 1 << i
		}
		r.lockPrev[i] = r.keys.Down(vk)
	}
	r.lockBits.Store(bits)
}

// trackLockKeys 在轮询循环里检测锁定键按下边沿并切换软件状态
// 调用方需持有 r.pollMu
func (r *Runtime) trackLockKeys() {
	bits := r.lockBits.Load()
	for i, vk := range lockKeyOrder {
		down := r.keys.Down(vk)
		if down && !r.lockPrev[i] {
			bits ^= 1 << i
		}
		r.lockPrev[i] = down
	}
	r.lockBits.Store(bits)
}

func (r *Runtime) lockOn(vk uint16) bool {
	for i, k := range lockKeyOrder {
		if k == vk {
			return r.lockBits.Load()&(1<<i) != 0
		}
	}
	return false
}
