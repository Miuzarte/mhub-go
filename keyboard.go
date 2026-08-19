package mhub

import (
	"fmt"
	"reflect"
	"strings"
)

// PressKey 模拟按下按键, 接受 G Hub 键名或数字 scancode (附录 A 原始值),
// 支持一次多个键
func (r *Runtime) PressKey(keys ...any) error {
	for _, k := range keys {
		kc, ok := keyArg(k)
		if !ok {
			return fmt.Errorf("mhub: invalid key %v", k)
		}
		if err := r.injector.KeyScan(kc.scan, false); err != nil {
			return err
		}
	}
	return nil
}

// ReleaseKey 模拟松开按键, 参数同 PressKey
func (r *Runtime) ReleaseKey(keys ...any) error {
	for _, k := range keys {
		kc, ok := keyArg(k)
		if !ok {
			return fmt.Errorf("mhub: invalid key %v", k)
		}
		if err := r.injector.KeyScan(kc.scan, true); err != nil {
			return err
		}
	}
	return nil
}

// PressAndReleaseKey 对每个按键执行按下+松开, 参数同 PressKey
func (r *Runtime) PressAndReleaseKey(keys ...any) error {
	for _, k := range keys {
		kc, ok := keyArg(k)
		if !ok {
			return fmt.Errorf("mhub: invalid key %v", k)
		}
		if err := r.injector.KeyScan(kc.scan, false); err != nil {
			return err
		}
		if err := r.injector.KeyScan(kc.scan, true); err != nil {
			return err
		}
	}
	return nil
}

// PressKeyCode 按 Windows 虚拟键码 (VK) 模拟按下, 补充键名表外的按键
func (r *Runtime) PressKeyCode(vk int) error {
	return r.injector.KeyVK(uint16(vk), false)
}

// ReleaseKeyCode 按 Windows 虚拟键码模拟松开
func (r *Runtime) ReleaseKeyCode(vk int) error {
	return r.injector.KeyVK(uint16(vk), true)
}

// IsModifierPressed 查询修饰键状态, 支持 lshift/rshift/lctrl/rctrl/lalt/ralt
// 及通用 shift/ctrl/alt
func (r *Runtime) IsModifierPressed(name string) bool {
	vks, ok := modifierVK[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return false
	}
	for _, vk := range vks {
		if r.keys.Down(vk) {
			return true
		}
	}
	return false
}

// IsKeyLockOn 查询锁定键状态, 支持 numlock/capslock/scrolllock
func (r *Runtime) IsKeyLockOn(name string) bool {
	vk, ok := lockVK[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return false
	}
	return r.lockOn(vk)
}

// keyArg 把脚本传入的键参数解析为键码: 字符串走键名表, 数字走 scancode
func keyArg(v any) (keyCode, bool) {
	switch k := v.(type) {
	case string:
		return resolveKey(k)
	case int:
		if k < 0 || k > 0x1FF {
			return keyCode{}, false
		}
		return keyCode{scan: uint16(k)}, true
	case int64:
		if k < 0 || k > 0x1FF {
			return keyCode{}, false
		}
		return keyCode{scan: uint16(k)}, true
	case uint64:
		if k > 0x1FF {
			return keyCode{}, false
		}
		return keyCode{scan: uint16(k)}, true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		n := rv.Int()
		if n < 0 || n > 0x1FF {
			return keyCode{}, false
		}
		return keyCode{scan: uint16(n)}, true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		n := rv.Uint()
		if n > 0x1FF {
			return keyCode{}, false
		}
		return keyCode{scan: uint16(n)}, true
	}
	return keyCode{}, false
}
