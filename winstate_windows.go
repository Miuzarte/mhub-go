package mhub

import (
	"errors"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	kernel32                       = syscall.MustLoadDLL("kernel32.dll")
	procOpenProcess                = kernel32.MustFindProc("OpenProcess")
	procCloseHandle                = kernel32.MustFindProc("CloseHandle")
	procQueryFullProcessImageNameW = kernel32.MustFindProc("QueryFullProcessImageNameW")

	user32State                  = syscall.MustLoadDLL("user32.dll")
	procGetAsyncKeyState         = user32State.MustFindProc("GetAsyncKeyState")
	procGetKeyState              = user32State.MustFindProc("GetKeyState")
	procGetCursorPos             = user32State.MustFindProc("GetCursorPos")
	procGetSystemMetrics         = user32State.MustFindProc("GetSystemMetrics")
	procGetForegroundWindow      = user32State.MustFindProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32State.MustFindProc("GetWindowThreadProcessId")
	procGetWindowTextW           = user32State.MustFindProc("GetWindowTextW")
)

const (
	smCXScreen                     = 0
	smCYScreen                     = 1
	processQueryLimitedInformation = 0x1000
)

// winKeyState 通过 GetAsyncKeyState / GetKeyState 查询状态
type winKeyState struct{}

func (winKeyState) Down(vk uint16) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func (winKeyState) LockOn(vk uint16) bool {
	r, _, _ := procGetKeyState.Call(uintptr(vk))
	return r&1 != 0
}

type point struct {
	x int32
	y int32
}

// winCursor 查询鼠标位置与屏幕度量
type winCursor struct{}

func (winCursor) Position() (x, y int, err error) {
	var p point
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	if r == 0 {
		return 0, 0, errors.New("GetCursorPos failed")
	}
	return int(p.x), int(p.y), nil
}

func metric(index int) int {
	r, _, _ := procGetSystemMetrics.Call(uintptr(index))
	return int(r)
}

func (winCursor) ScreenSize() (w, h int) {
	return metric(smCXScreen), metric(smCYScreen)
}

// winFocus 查询前台窗口的进程名与标题
type winFocus struct{}

func (winFocus) Foreground() (processName, windowTitle string, err error) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return "", "", errors.New("no foreground window")
	}

	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))

	titleBuf := make([]uint16, 512)
	n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&titleBuf[0])), uintptr(len(titleBuf)))
	windowTitle = syscall.UTF16ToString(titleBuf[:n])

	if pid == 0 {
		return "", windowTitle, nil
	}
	h, _, _ := procOpenProcess.Call(processQueryLimitedInformation, 0, uintptr(pid))
	if h == 0 {
		return "", windowTitle, nil
	}
	defer procCloseHandle.Call(h)

	pathBuf := make([]uint16, 1024)
	size := uint32(len(pathBuf))
	r, _, _ := procQueryFullProcessImageNameW.Call(h, 0, uintptr(unsafe.Pointer(&pathBuf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 && size > 0 {
		processName = filepath.Base(syscall.UTF16ToString(pathBuf[:size]))
	}
	return processName, windowTitle, nil
}
