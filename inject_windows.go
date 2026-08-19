package mhub

import (
	"syscall"
	"unsafe"
)

const (
	inputTypeMouse    = 0
	inputTypeKeyboard = 1

	mouseEventMove        = 0x0001
	mouseEventLeftDown    = 0x0002
	mouseEventLeftUp      = 0x0004
	mouseEventRightDown   = 0x0008
	mouseEventRightUp     = 0x0010
	mouseEventMiddleDown  = 0x0020
	mouseEventMiddleUp    = 0x0040
	mouseEventXDown       = 0x0080
	mouseEventXUp         = 0x0100
	mouseEventWheel       = 0x0800
	mouseEventAbsolute    = 0x8000
	mouseEventVirtualDesk = 0x4000

	keyEventExtended = 0x0001
	keyEventKeyUp    = 0x0002
	keyEventScanCode = 0x0008

	sizeofINPUT = 40
)

type mouseInput struct {
	dx          int32
	dy          int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	_           uint32
	dwExtraInfo uintptr
}

// inputMouse 与 Windows INPUT(MOUSEINPUT) 布局一致, 共 40 字节
type inputMouse struct {
	typ uint32
	_   uint32
	mi  mouseInput
}

type keyboardInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// inputKeyboard 与 Windows INPUT(KEYBDINPUT) 布局一致, union 后补到 40 字节
type inputKeyboard struct {
	typ uint32
	_   uint32
	ki  keyboardInput
	_   [8]byte
}

var (
	user32        = syscall.MustLoadDLL("user32.dll")
	procSendInput = user32.MustFindProc("SendInput")
)

func sendMouseInput(in *inputMouse) error {
	r, _, e := procSendInput.Call(1, uintptr(unsafe.Pointer(in)), sizeofINPUT)
	if r == 0 {
		return e
	}
	return nil
}

func sendKeyboardInput(in *inputKeyboard) error {
	r, _, e := procSendInput.Call(1, uintptr(unsafe.Pointer(in)), sizeofINPUT)
	if r == 0 {
		return e
	}
	return nil
}

// winInjector 是基于 SendInput 的注入实现
type winInjector struct{}

func (winInjector) MoveRelative(dx, dy int32) error {
	return sendMouseInput(&inputMouse{
		typ: inputTypeMouse,
		mi: mouseInput{
			dx:      dx,
			dy:      dy,
			dwFlags: mouseEventMove,
		},
	})
}

func (winInjector) MoveRelativeExtra(dx, dy int32, extra uintptr) error {
	return sendMouseInput(&inputMouse{
		typ: inputTypeMouse,
		mi: mouseInput{
			dx:          dx,
			dy:          dy,
			dwFlags:     mouseEventMove,
			dwExtraInfo: extra,
		},
	})
}

func (winInjector) MoveTo(normX, normY int32, virtual bool) error {
	flags := uint32(mouseEventMove | mouseEventAbsolute)
	if virtual {
		flags |= mouseEventVirtualDesk
	}
	return sendMouseInput(&inputMouse{
		typ: inputTypeMouse,
		mi: mouseInput{
			dx:      normX,
			dy:      normY,
			dwFlags: flags,
		},
	})
}

var mouseDownFlags = [6]uint32{
	0,
	mouseEventLeftDown,
	mouseEventRightDown,
	mouseEventMiddleDown,
	mouseEventXDown,
	mouseEventXDown,
}

var mouseUpFlags = [6]uint32{
	0,
	mouseEventLeftUp,
	mouseEventRightUp,
	mouseEventMiddleUp,
	mouseEventXUp,
	mouseEventXUp,
}

func (winInjector) MouseButton(button int, down bool) error {
	if button < 1 || button > 5 {
		return nil
	}
	flags := mouseUpFlags[button]
	data := uint32(0)
	if button == 4 || button == 5 {
		data = uint32(button - 3) // XBUTTON1=1, XBUTTON2=2
	}
	if down {
		flags = mouseDownFlags[button]
	}
	return sendMouseInput(&inputMouse{
		typ: inputTypeMouse,
		mi: mouseInput{
			mouseData: data,
			dwFlags:   flags,
		},
	})
}

// wheelClicks 按 G Hub 语义滚动滚轮: 正数向上、负数向下, 一格 = 120
func (winInjector) WheelClicks(clicks int32) error {
	return sendMouseInput(&inputMouse{
		typ: inputTypeMouse,
		mi: mouseInput{
			mouseData: uint32(clicks * 120),
			dwFlags:   mouseEventWheel,
		},
	})
}

func scanInput(scan uint16, up bool) *inputKeyboard {
	flags := uint32(keyEventScanCode)
	if scan&0x100 != 0 {
		flags |= keyEventExtended
	}
	if up {
		flags |= keyEventKeyUp
	}
	return &inputKeyboard{
		typ: inputTypeKeyboard,
		ki: keyboardInput{
			wScan:   scan & 0xFF,
			dwFlags: flags,
		},
	}
}

func (winInjector) KeyScan(scan uint16, up bool) error {
	return sendKeyboardInput(scanInput(scan, up))
}

func (winInjector) KeyVK(vk uint16, up bool) error {
	flags := uint32(0)
	if up {
		flags |= keyEventKeyUp
	}
	return sendKeyboardInput(&inputKeyboard{
		typ: inputTypeKeyboard,
		ki: keyboardInput{
			wVk:     vk,
			dwFlags: flags,
		},
	})
}
