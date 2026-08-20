package mhub

import (
	"testing"
	"unsafe"
)

// TestParseMouseLLMessage 验证 WH_MOUSE_LL 消息解析: 物理输入映射到逻辑按钮,
// 注入输入被过滤, 非按钮消息不派发
func TestParseMouseLLMessage(t *testing.T) {
	mk := func(flags, mouseData uint32) *msllHookStruct {
		return &msllHookStruct{flags: flags, mouseData: mouseData}
	}
	cases := []struct {
		name   string
		wParam uintptr
		h      *msllHookStruct
		button int
		down   bool
		ok     bool
	}{
		{"left down", wmLButtonDown, mk(0, 0), 1, true, true},
		{"left up", wmLButtonUp, mk(0, 0), 1, false, true},
		{"right down", wmRButtonDown, mk(0, 0), 2, true, true},
		{"right up", wmRButtonUp, mk(0, 0), 2, false, true},
		{"middle down", wmMButtonDown, mk(0, 0), 3, true, true},
		{"middle up", wmMButtonUp, mk(0, 0), 3, false, true},
		{"xbutton1 down", wmXButtonDown, mk(0, 1<<16), 4, true, true},
		{"xbutton1 up", wmXButtonUp, mk(0, 1<<16), 4, false, true},
		{"xbutton2 down", wmXButtonDown, mk(0, 2<<16), 5, true, true},
		{"xbutton2 up", wmXButtonUp, mk(0, 2<<16), 5, false, true},
		{"injected left down filtered", wmLButtonDown, mk(llMhfInjected, 0), 0, false, false},
		{"injected xbutton filtered", wmXButtonDown, mk(llMhfInjected, 1<<16), 0, false, false},
		{"mouse move ignored", 0x0200, mk(0, 0), 0, false, false},
		{"wheel ignored", 0x020A, mk(0, 0), 0, false, false},
	}
	for _, c := range cases {
		button, down, ok := parseMouseLLMessage(c.wParam, uintptr(unsafe.Pointer(c.h)))
		if button != c.button || down != c.down || ok != c.ok {
			t.Errorf("%s: parse = (%d, %v, %v), want (%d, %v, %v)",
				c.name, button, down, ok, c.button, c.down, c.ok)
		}
	}
}

// TestDispatchMouseButtonGating 验证 dispatchMouseButton 的越界与按钮 1/2 门控
func TestDispatchMouseButtonGating(t *testing.T) {
	r := newTestRuntime(t, Options{})
	_ = r // 门控逻辑在 TestPrimaryEventsGating 覆盖, 这里只验证越界输入不 panic
	r.dispatchMouseButton(0, true)
	r.dispatchMouseButton(6, true)
	r.dispatchMouseButton(-1, false)
}
