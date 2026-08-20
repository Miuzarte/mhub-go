package mhub

// PressKey 模拟按下按键 (Windows 虚拟键码), 支持一次多个键
func (r *Runtime) PressKey(keys ...KeyCode) error {
	for _, k := range keys {
		if err := r.injector.KeyVK(uint16(k), false); err != nil {
			return err
		}
	}
	return nil
}

// ReleaseKey 模拟松开按键, 参数同 PressKey
func (r *Runtime) ReleaseKey(keys ...KeyCode) error {
	for _, k := range keys {
		if err := r.injector.KeyVK(uint16(k), true); err != nil {
			return err
		}
	}
	return nil
}

// PressAndReleaseKey 对每个按键执行按下+松开, 参数同 PressKey
func (r *Runtime) PressAndReleaseKey(keys ...KeyCode) error {
	for _, k := range keys {
		if err := r.injector.KeyVK(uint16(k), false); err != nil {
			return err
		}
		if err := r.injector.KeyVK(uint16(k), true); err != nil {
			return err
		}
	}
	return nil
}

// IsModifierPressed 查询修饰键是否按下, 参数为虚拟键码
//
// 可传具体键码 VK_LSHIFT/VK_RSHIFT/VK_LCONTROL/VK_RCONTROL/VK_LMENU/VK_RMENU;
// 传通用 VK_SHIFT/VK_CONTROL/VK_MENU 时检查任一侧 (与 GetAsyncKeyState 语义一致)
func (r *Runtime) IsModifierPressed(vk KeyCode) bool {
	switch vk {
	case VK_SHIFT:
		return r.keys.Down(uint16(VK_LSHIFT)) || r.keys.Down(uint16(VK_RSHIFT))
	case VK_CONTROL:
		return r.keys.Down(uint16(VK_LCONTROL)) || r.keys.Down(uint16(VK_RCONTROL))
	case VK_MENU:
		return r.keys.Down(uint16(VK_LMENU)) || r.keys.Down(uint16(VK_RMENU))
	}
	return r.keys.Down(uint16(vk))
}

// IsKeyLockOn 查询锁定键状态, 参数为虚拟键码 (VK_NUMLOCK/VK_CAPITAL/VK_SCROLL)
func (r *Runtime) IsKeyLockOn(vk KeyCode) bool {
	return r.lockOn(uint16(vk))
}
