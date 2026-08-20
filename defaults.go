package mhub

import "time"

// 运行时默认值与取值范围 (newRuntime / tickrate / hotkey 共用)
const (
	// defaultTickrate 是标准鼠标按钮轮询频率默认值 (Hz)
	defaultTickrate = 250
	// defaultPollInterval 是未指定 Tickrate 时的轮询间隔 (250Hz)
	defaultPollInterval = 4 * time.Millisecond
	// defaultFocusInterval 是前台窗口检测间隔默认值
	defaultFocusInterval = 200 * time.Millisecond
	// defaultDebounce 是文件变更热重载防抖窗口默认值
	defaultDebounce = 300 * time.Millisecond
	// defaultMacroStopTimeout 是重载时等待宏 goroutine 退出的超时默认值
	defaultMacroStopTimeout = time.Second
	// minTickrate 是轮询频率下限; 上限不设 (调高会缩短边沿检测窗口, 代价是 CPU)
	minTickrate = 1
	// hotkeyPumpTimeout 是热键注册/注销等待消息泵响应的超时
	hotkeyPumpTimeout = 3 * time.Second
)
