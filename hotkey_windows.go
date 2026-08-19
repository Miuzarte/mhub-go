package mhub

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Windows 热键常量
const (
	modAlt       = 0x0001
	modControl   = 0x0002
	modShift     = 0x0004
	modWin       = 0x0008
	modNoRepeat  = 0x4000
	wmHotkey     = 0x0312
	hwndMessage  = ^uintptr(2)
	csHRedraw    = 0x0002
	csVRedraw    = 0x0001
	wsOverlapped = 0x00000000
	cwUseDefault = 0x80000000
	pmRemove     = 0x0001
)

var (
	user32Hotkey    = syscall.MustLoadDLL("user32.dll")
	procRegisterHK  = user32Hotkey.MustFindProc("RegisterHotKey")
	procUnregisterH = user32Hotkey.MustFindProc("UnregisterHotKey")
	procRegClass    = user32Hotkey.MustFindProc("RegisterClassExW")
	procCreateWin   = user32Hotkey.MustFindProc("CreateWindowExW")
	procDefWndProc  = user32Hotkey.MustFindProc("DefWindowProcW")
	procPeekMessage = user32Hotkey.MustFindProc("PeekMessageW")
	procSleepHotkey = kernel32.MustFindProc("Sleep")
)

// wndClassExW 与 Windows WNDCLASSEXW 布局一致
type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     syscall.Handle
	hIcon         syscall.Handle
	hCursor       syscall.Handle
	hbrBackground syscall.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       syscall.Handle
}

// msg 与 Windows MSG 布局一致 (x64)
type msg struct {
	hwnd    syscall.Handle
	message uint32
	_       uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
}

// hotkeyMsg 是消息泵线程的注册/注销请求
type hotkeyMsg struct {
	reg  bool
	id   int
	mods uint32
	vk   uint16
	done chan error
}

// startHotkeyPump 启动热键消息泵 goroutine (窗口创建 + 消息循环同一线程)
func (r *Runtime) startHotkeyPump() {
	r.hotkeyCh = make(chan func(), 64)
	r.hotkeyRegCh = make(chan hotkeyMsg, 16)
	r.hotkeyReady = make(chan struct{})
	// 类名唯一: 同一进程多个 Runtime (测试场景) 的窗口类不冲突
	r.hotkeySeq = int(time.Now().UnixNano() & 0x7fffffff)
	r.hotkeyClassName = fmt.Sprintf("mhubHotkeyWindow%d", r.hotkeySeq)
	go r.hotkeyPump()
}

// hotkeyPump 在独立线程创建 message-only 窗口并循环处理 WM_HOTKEY 消息
// 窗口创建与消息循环必须在同一线程 (Windows 消息投递到创建线程队列)
func (r *Runtime) hotkeyPump() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// 窗口就绪信号: 无论成功失败都关闭, 让 registerHotkey 不再等待
	readyOnce := sync.OnceFunc(func() { close(r.hotkeyReady) })
	defer readyOnce()

	hinst, _, _ := kernel32.MustFindProc("GetModuleHandleW").Call(0)
	if hinst == 0 {
		r.log.Warn().Msg("hotkey: GetModuleHandleW failed, hotkeys disabled")
		return
	}

	wndProcCB := syscall.NewCallback(hotkeyWndProc)
	className, _ := syscall.UTF16PtrFromString(r.hotkeyClassName)
	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		style:         csHRedraw | csVRedraw,
		lpfnWndProc:   wndProcCB,
		hInstance:     syscall.Handle(hinst),
		lpszClassName: className,
	}
	ret, _, _ := procRegClass.Call(uintptr(unsafe.Pointer(&wc)))
	if ret == 0 {
		r.log.Warn().Msg("hotkey: RegisterClassExW failed, hotkeys disabled")
		return
	}

	hwnd, _, _ := procCreateWin.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		0,
		wsOverlapped,
		cwUseDefault, cwUseDefault, cwUseDefault, cwUseDefault,
		hwndMessage,
		0,
		hinst,
		0,
	)
	if hwnd == 0 {
		r.log.Warn().Msg("hotkey: CreateWindowExW failed, hotkeys disabled")
		return
	}
	r.hotkeyHWND = hwnd
	// 窗口已就绪, 通知等待的 registerHotkey
	readyOnce()
	r.log.Info().Msg("hotkey: message pump started")

	var m msg
	for {
		// 处理挂起的注册/注销请求
		for {
			select {
			case req := <-r.hotkeyRegCh:
				if req.reg {
					req.done <- r.registerHotKeyWin(req.id, req.mods, req.vk)
				} else {
					procUnregisterH.Call(hwnd, uintptr(req.id))
					req.done <- nil
				}
			default:
				goto poll
			}
		}
	poll:
		// PeekMessage 非阻塞取消息
		for {
			ret, _, _ := procPeekMessage.Call(
				uintptr(unsafe.Pointer(&m)), hwnd, 0, 0, pmRemove)
			if ret == 0 {
				break
			}
			if m.message == wmHotkey {
				r.handleHotkey(int(m.wParam))
				continue
			}
			// 其他消息交默认处理
			procDefWndProc.Call(uintptr(m.hwnd), uintptr(m.message), m.wParam, m.lParam)
		}
		select {
		case <-r.ctx.Done():
			return
		default:
		}
		syscall.SyscallN(procSleepHotkey.Addr(), 1)
	}
}

func hotkeyWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procDefWndProc.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

// registerHotKeyWin 调用 Windows RegisterHotKey
func (r *Runtime) registerHotKeyWin(id int, mods uint32, vk uint16) error {
	ret, _, _ := procRegisterHK.Call(r.hotkeyHWND, uintptr(id), uintptr(mods), uintptr(vk))
	if ret == 0 {
		return syscall.GetLastError()
	}
	return nil
}

// handleHotkey 由消息泵调用, 查找热键并把回调投递到事件循环
func (r *Runtime) handleHotkey(id int) {
	r.hotkeyMu.Lock()
	entry, ok := r.hotkeys[id]
	r.hotkeyMu.Unlock()
	if !ok {
		return
	}
	select {
	case r.hotkeyCh <- entry.fn:
	default:
		r.log.Debug().Int("id", id).Msg("hotkey callback queue full, dropping")
	}
}

// parseHotkeyCombo 解析 "alt+up" 形式的组合键
// 返回修饰键位与虚拟键码
func parseHotkeyCombo(combo string) (uint32, uint16, error) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(combo)), "+")
	if len(parts) < 2 {
		return 0, 0, syscall.EINVAL
	}
	var mods uint32
	var vk uint16
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if i == len(parts)-1 {
			kc, ok := resolveKey(p)
			if !ok {
				return 0, 0, syscall.EINVAL
			}
			vk = kc.vk
			continue
		}
		switch p {
		case "alt", "lalt", "ralt":
			mods |= modAlt
		case "ctrl", "control", "lctrl", "rctrl":
			mods |= modControl
		case "shift", "lshift", "rshift":
			mods |= modShift
		case "win", "lwin", "rwin", "lgui", "rgui":
			mods |= modWin
		default:
			return 0, 0, syscall.EINVAL
		}
	}
	if vk == 0 {
		return 0, 0, syscall.EINVAL
	}
	return mods | modNoRepeat, vk, nil
}
