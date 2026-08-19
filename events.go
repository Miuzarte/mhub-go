package mhub

// Event 是 OnEvent 的事件类型, 取值见 EVENT_* 常量
type Event string

// 与 G Hub Lua OnEvent 兼容的事件名
const (
	EVENT_PROFILE_ACTIVATED     Event = "PROFILE_ACTIVATED"
	EVENT_PROFILE_DEACTIVATED   Event = "PROFILE_DEACTIVATED"
	EVENT_MOUSE_BUTTON_PRESSED  Event = "MOUSE_BUTTON_PRESSED"
	EVENT_MOUSE_BUTTON_RELEASED Event = "MOUSE_BUTTON_RELEASED"
)

// Family 是 OnEvent 的事件族, 取值见 FAMILY_* 常量; 非硬件事件为空字符串
type Family string

// 事件族 (family), 与 G Hub 文档一致; 非硬件事件为空字符串
const (
	FAMILY_KEYBOARD Family = "kb"
	FAMILY_LHC      Family = "lhc" // Left-Hand Controller
	FAMILY_MOUSE    Family = "mouse"
)

type eventMsg struct {
	event   Event
	arg     int
	family  Family
	session int64
}
