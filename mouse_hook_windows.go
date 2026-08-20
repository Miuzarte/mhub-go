package mhub

import (
	"runtime"
	"syscall"
	"unsafe"
)

// WH_MOUSE_LL 低级鼠标钩子: 事件驱动替代标准按钮 1..5 的轮询
// 钩子回调在安装线程 (本文件启动的消息泵) 里被系统调用, 只做解析 + 异步投递,
// 不阻塞输入 (有 LowLevelHooksTimeout, 回调太慢会被系统静默移除)

const (
	whMouseLL = 14

	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonDown = 0x0204
	wmRButtonUp   = 0x0205
	wmMButtonDown = 0x0207
	wmMButtonUp   = 0x0208
	wmXButtonDown = 0x020B
	wmXButtonUp   = 0x020C

	llMhfInjected = 0x00000001
)

var (
	user32MouseHook       = syscall.MustLoadDLL("user32.dll")
	procSetWindowsHookExW = user32MouseHook.MustFindProc("SetWindowsHookExW")
	procUnhookWindowsHook = user32MouseHook.MustFindProc("UnhookWindowsHookEx")
	procCallNextHookEx    = user32MouseHook.MustFindProc("CallNextHookEx")
	procSleepMouseHook    = kernel32.MustFindProc("Sleep")
)

// msllHookStruct 与 Windows MSLLHOOKSTRUCT 布局一致 (x64)
type msllHookStruct struct {
	pt          point
	mouseData   uint32
	flags       uint32
	time        uint32
	_           uint32
	dwExtraInfo uintptr
}

// hookStruct 把 Windows 回调传来的 lParam 指针值还原为 MSLLHOOKSTRUCT 指针
// (lParam 由系统保证指向有效的结构体; 用 &lParam 重解释绕开 vet unsafeptr 对
// uintptr→unsafe.Pointer 直转的误报, 语义不变)
func hookStruct(lParam uintptr) *msllHookStruct {
	return *(**msllHookStruct)(unsafe.Pointer(&lParam))
}

// parseMouseLLMessage 把低级鼠标钩子消息解析为逻辑按钮事件 (1..5)
// 注入的输入 (LLMHF_INJECTED, 如 mhub 自己 SendInput 的点击) 直接过滤,
// 不会回灌 OnEvent; 非按钮消息 (移动/滚轮等) 返回 ok=false
func parseMouseLLMessage(wParam, lParam uintptr) (button int, down bool, ok bool) {
	h := hookStruct(lParam)
	if h.flags&llMhfInjected != 0 {
		return 0, false, false
	}
	switch wParam {
	case wmLButtonDown, wmLButtonUp:
		return 1, wParam == wmLButtonDown, true
	case wmRButtonDown, wmRButtonUp:
		return 2, wParam == wmRButtonDown, true
	case wmMButtonDown, wmMButtonUp:
		return 3, wParam == wmMButtonDown, true
	case wmXButtonDown, wmXButtonUp:
		down := wParam == wmXButtonDown
		if h.mouseData>>16 == 1 {
			return 4, down, true // XBUTTON1
		}
		return 5, down, true // XBUTTON2
	}
	return 0, false, false
}

// dispatchMouseButton 派发标准鼠标按钮事件 (1..5)
// 按钮 1/2 需 EnablePrimaryMouseButtonEvents(true) 才派发, 3..5 始终派发 (与 G Hub 一致);
// 由钩子回调调用, 线程安全 (dispatchEvent 是非阻塞异步投递)
func (r *Runtime) dispatchMouseButton(button int, down bool) {
	if button < 1 || button > 5 {
		return
	}
	if button <= 2 && !r.primaryEvents.Load() {
		return
	}
	if down {
		r.dispatchEvent(EVENT_MOUSE_BUTTON_PRESSED, button, FAMILY_MOUSE)
	} else {
		r.dispatchEvent(EVENT_MOUSE_BUTTON_RELEASED, button, FAMILY_MOUSE)
	}
}

// startMouseHook 启动 WH_MOUSE_LL 钩子 (Options.DisableMouseHook 可关闭, 测试用)
func (r *Runtime) startMouseHook() {
	if r.opts.DisableMouseHook {
		return
	}
	go r.mouseHookPump()
}

// mouseHookPump 在独立线程安装钩子并循环泵消息
// 低级钩子的回调通过安装线程的消息队列触发, 必须有消息循环
func (r *Runtime) mouseHookPump() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cb := syscall.NewCallback(r.mouseHookCallback)
	hhk, _, _ := procSetWindowsHookExW.Call(whMouseLL, cb, 0, 0)
	if hhk == 0 {
		r.log.Warn().Msg("mouse hook: SetWindowsHookExW failed, standard button events disabled")
		return
	}
	defer procUnhookWindowsHook.Call(hhk)
	r.log.Info().Msg("mouse hook: WH_MOUSE_LL installed")

	var m msg
	for {
		// 取完本线程所有挂起消息, 低级钩子回调在取消息时由系统触发
		for {
			ret, _, _ := procPeekMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
			if ret == 0 {
				break
			}
		}
		select {
		case <-r.ctx.Done():
			return
		default:
		}
		syscall.SyscallN(procSleepMouseHook.Addr(), 1)
	}
}

// mouseHookCallback 是 WH_MOUSE_LL 钩子回调 (消息泵线程调用), 必须尽快返回
func (r *Runtime) mouseHookCallback(nCode int, wParam, lParam uintptr) uintptr {
	if nCode >= 0 {
		if button, down, ok := parseMouseLLMessage(wParam, lParam); ok {
			r.dispatchMouseButton(button, down)
		}
	}
	ret, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return ret
}
