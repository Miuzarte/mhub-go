package mhub

// Injector 抽象鼠标/键盘注入
//
// [winInjector]
type Injector interface {
	MoveRelative(dx, dy int32) error
	// MoveRelativeExtra 相对移动并携带 dwExtraInfo 标记,
	// 供远程注入 (RemoteServer) 标记自己的移动, 避免被识别方误判为用户输入
	MoveRelativeExtra(dx, dy int32, extra uintptr) error
	MoveTo(normX, normY int32, virtual bool) error
	MouseButton(button int, down bool) error
	WheelClicks(clicks int32) error
	KeyScan(scan uint16, up bool) error
	KeyVK(vk uint16, up bool) error
}

// KeyStateProvider 抽象键盘/鼠标按键状态查询
//
// [winKeyState]
type KeyStateProvider interface {
	Down(vk uint16) bool
	LockOn(vk uint16) bool
}

// FocusProvider 抽象前台窗口信息查询
//
// [winFocus]
type FocusProvider interface {
	Foreground() (processName, windowTitle string, err error)
}

// CursorProvider 抽象鼠标位置与屏幕度量
//
// [winCursor]
type CursorProvider interface {
	Position() (x, y int, err error)
	ScreenSize() (w, h int)
}
