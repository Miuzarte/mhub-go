// [TODO] 与 GoCVStreamer 中的 VK 常量合并
package mhub

import "strings"

// Windows 虚拟键码 (脚本 API 使用的子集)
const (
	vkLBUTTON    = 0x01
	vkRBUTTON    = 0x02
	vkMBUTTON    = 0x04
	vkXBUTTON1   = 0x05
	vkXBUTTON2   = 0x06
	vkBACK       = 0x08
	vkTAB        = 0x09
	vkRETURN     = 0x0D
	vkSHIFT      = 0x10
	vkCONTROL    = 0x11
	vkMENU       = 0x12
	vkPAUSE      = 0x13
	vkCAPITAL    = 0x14
	vkESCAPE     = 0x1B
	vkSPACE      = 0x20
	vkPRIOR      = 0x21
	vkNEXT       = 0x22
	vkEND        = 0x23
	vkHOME       = 0x24
	vkLEFT       = 0x25
	vkUP         = 0x26
	vkRIGHT      = 0x27
	vkDOWN       = 0x28
	vkSNAPSHOT   = 0x2C
	vkINSERT     = 0x2D
	vkDELETE     = 0x2E
	vkLWIN       = 0x5B
	vkRWIN       = 0x5C
	vkAPPS       = 0x5D
	vkNUMPAD0    = 0x60
	vkNUMPAD9    = 0x69
	vkMULTIPLY   = 0x6A
	vkADD        = 0x6B
	vkSUBTRACT   = 0x6D
	vkDECIMAL    = 0x6E
	vkDIVIDE     = 0x6F
	vkF1         = 0x70
	vkF24        = 0x87
	vkNUMLOCK    = 0x90
	vkSCROLL     = 0x91
	vkLSHIFT     = 0xA0
	vkRSHIFT     = 0xA1
	vkLCONTROL   = 0xA2
	vkRCONTROL   = 0xA3
	vkLMENU      = 0xA4
	vkRMENU      = 0xA5
	vkOEM_1      = 0xBA // ;:
	vkOEM_PLUS   = 0xBB // =+
	vkOEM_COMMA  = 0xBC
	vkOEM_MINUS  = 0xBD
	vkOEM_PERIOD = 0xBE
	vkOEM_2      = 0xBF // /?
	vkOEM_3      = 0xC0 // `~
	vkOEM_4      = 0xDB // [{
	vkOEM_5      = 0xDC // \|
	vkOEM_6      = 0xDD // ]}
	vkOEM_7      = 0xDE // '"
	vkOEM_102    = 0xE2 // 非 US \|
)

// keyCode 是 G Hub 附录 A 中的一个键: 键名 + 原始 scancode (高位含扩展位) + VK
type keyCode struct {
	name string
	scan uint16
	vk   uint16
}

// scancode 按 G Hub 附录 A: 0x100 及以上为扩展键 (KEYEVENTF_EXTENDEDKEY)
var keyCodes = map[string]keyCode{
	"escape":       {"escape", 0x01, vkESCAPE},
	"f1":           {"f1", 0x3b, vkF1},
	"f2":           {"f2", 0x3c, vkF1 + 1},
	"f3":           {"f3", 0x3d, vkF1 + 2},
	"f4":           {"f4", 0x3e, vkF1 + 3},
	"f5":           {"f5", 0x3f, vkF1 + 4},
	"f6":           {"f6", 0x40, vkF1 + 5},
	"f7":           {"f7", 0x41, vkF1 + 6},
	"f8":           {"f8", 0x42, vkF1 + 7},
	"f9":           {"f9", 0x43, vkF1 + 8},
	"f10":          {"f10", 0x44, vkF1 + 9},
	"f11":          {"f11", 0x57, vkF1 + 10},
	"f12":          {"f12", 0x58, vkF1 + 11},
	"f13":          {"f13", 0x64, vkF1 + 12},
	"f14":          {"f14", 0x65, vkF1 + 13},
	"f15":          {"f15", 0x66, vkF1 + 14},
	"f16":          {"f16", 0x67, vkF1 + 15},
	"f17":          {"f17", 0x68, vkF1 + 16},
	"f18":          {"f18", 0x69, vkF1 + 17},
	"f19":          {"f19", 0x6a, vkF1 + 18},
	"f20":          {"f20", 0x6b, vkF1 + 19},
	"f21":          {"f21", 0x6c, vkF1 + 20},
	"f22":          {"f22", 0x6d, vkF1 + 21},
	"f23":          {"f23", 0x6e, vkF1 + 22},
	"f24":          {"f24", 0x76, vkF1 + 23},
	"printscreen":  {"printscreen", 0x137, vkSNAPSHOT},
	"scrolllock":   {"scrolllock", 0x46, vkSCROLL},
	"pause":        {"pause", 0x146, vkPAUSE},
	"tilde":        {"tilde", 0x29, vkOEM_3},
	"1":            {"1", 0x02, '1'},
	"2":            {"2", 0x03, '2'},
	"3":            {"3", 0x04, '3'},
	"4":            {"4", 0x05, '4'},
	"5":            {"5", 0x06, '5'},
	"6":            {"6", 0x07, '6'},
	"7":            {"7", 0x08, '7'},
	"8":            {"8", 0x09, '8'},
	"9":            {"9", 0x0a, '9'},
	"0":            {"0", 0x0b, '0'},
	"minus":        {"minus", 0x0c, vkOEM_MINUS},
	"equal":        {"equal", 0x0d, vkOEM_PLUS},
	"backspace":    {"backspace", 0x0e, vkBACK},
	"tab":          {"tab", 0x0f, vkTAB},
	"q":            {"q", 0x10, 'Q'},
	"w":            {"w", 0x11, 'W'},
	"e":            {"e", 0x12, 'E'},
	"r":            {"r", 0x13, 'R'},
	"t":            {"t", 0x14, 'T'},
	"y":            {"y", 0x15, 'Y'},
	"u":            {"u", 0x16, 'U'},
	"i":            {"i", 0x17, 'I'},
	"o":            {"o", 0x18, 'O'},
	"p":            {"p", 0x19, 'P'},
	"lbracket":     {"lbracket", 0x1a, vkOEM_4},
	"rbracket":     {"rbracket", 0x1b, vkOEM_6},
	"backslash":    {"backslash", 0x2b, vkOEM_5},
	"capslock":     {"capslock", 0x3a, vkCAPITAL},
	"a":            {"a", 0x1e, 'A'},
	"s":            {"s", 0x1f, 'S'},
	"d":            {"d", 0x20, 'D'},
	"f":            {"f", 0x21, 'F'},
	"g":            {"g", 0x22, 'G'},
	"h":            {"h", 0x23, 'H'},
	"j":            {"j", 0x24, 'J'},
	"k":            {"k", 0x25, 'K'},
	"l":            {"l", 0x26, 'L'},
	"semicolon":    {"semicolon", 0x27, vkOEM_1},
	"quote":        {"quote", 0x28, vkOEM_7},
	"enter":        {"enter", 0x1c, vkRETURN},
	"lshift":       {"lshift", 0x2a, vkLSHIFT},
	"non_us_slash": {"non_us_slash", 0x56, vkOEM_102},
	"z":            {"z", 0x2c, 'Z'},
	"x":            {"x", 0x2d, 'X'},
	"c":            {"c", 0x2e, 'C'},
	"v":            {"v", 0x2f, 'V'},
	"b":            {"b", 0x30, 'B'},
	"n":            {"n", 0x31, 'N'},
	"m":            {"m", 0x32, 'M'},
	"comma":        {"comma", 0x33, vkOEM_COMMA},
	"period":       {"period", 0x34, vkOEM_PERIOD},
	"slash":        {"slash", 0x35, vkOEM_2},
	"rshift":       {"rshift", 0x36, vkRSHIFT},
	"lctrl":        {"lctrl", 0x1d, vkLCONTROL},
	"lgui":         {"lgui", 0x15b, vkLWIN},
	"lalt":         {"lalt", 0x38, vkLMENU},
	"spacebar":     {"spacebar", 0x39, vkSPACE},
	"ralt":         {"ralt", 0x138, vkRMENU},
	"rgui":         {"rgui", 0x15c, vkRWIN},
	"appkey":       {"appkey", 0x15d, vkAPPS},
	"rctrl":        {"rctrl", 0x11d, vkRCONTROL},
	"insert":       {"insert", 0x152, vkINSERT},
	"home":         {"home", 0x147, vkHOME},
	"pageup":       {"pageup", 0x149, vkPRIOR},
	"delete":       {"delete", 0x153, vkDELETE},
	"end":          {"end", 0x14f, vkEND},
	"pagedown":     {"pagedown", 0x151, vkNEXT},
	"up":           {"up", 0x148, vkUP},
	"left":         {"left", 0x14b, vkLEFT},
	"down":         {"down", 0x150, vkDOWN},
	"right":        {"right", 0x14d, vkRIGHT},
	"numlock":      {"numlock", 0x45, vkNUMLOCK},
	"numslash":     {"numslash", 0x135, vkDIVIDE},
	"numminus":     {"numminus", 0x4a, vkSUBTRACT},
	"num7":         {"num7", 0x47, vkNUMPAD0 + 7},
	"num8":         {"num8", 0x48, vkNUMPAD0 + 8},
	"num9":         {"num9", 0x49, vkNUMPAD0 + 9},
	"numplus":      {"numplus", 0x4e, vkADD},
	"num4":         {"num4", 0x4b, vkNUMPAD0 + 4},
	"num5":         {"num5", 0x4c, vkNUMPAD0 + 5},
	"num6":         {"num6", 0x4d, vkNUMPAD0 + 6},
	"num1":         {"num1", 0x4f, vkNUMPAD0 + 1},
	"num2":         {"num2", 0x50, vkNUMPAD0 + 2},
	"num3":         {"num3", 0x51, vkNUMPAD0 + 3},
	"numenter":     {"numenter", 0x11c, vkRETURN},
	"num0":         {"num0", 0x52, vkNUMPAD0},
	"numperiod":    {"numperiod", 0x53, vkDECIMAL},
	"nummultiply":  {"nummultiply", 0x37, vkMULTIPLY},
}

// keyAliases 是附录 A 之外的常见别名
var keyAliases = map[string]string{
	"esc":           "escape",
	"space":         "spacebar",
	"return":        "enter",
	"lwin":          "lgui",
	"rwin":          "rgui",
	"win":           "lgui",
	"menu":          "appkey",
	"apps":          "appkey",
	"leftshift":     "lshift",
	"rightshift":    "rshift",
	"leftctrl":      "lctrl",
	"rightctrl":     "rctrl",
	"leftalt":       "lalt",
	"rightalt":      "ralt",
	"numpad0":       "num0",
	"numpad1":       "num1",
	"numpad2":       "num2",
	"numpad3":       "num3",
	"numpad4":       "num4",
	"numpad5":       "num5",
	"numpad6":       "num6",
	"numpad7":       "num7",
	"numpad8":       "num8",
	"numpad9":       "num9",
	"numpadadd":     "numplus",
	"numpadsub":     "numminus",
	"numpadminus":   "numminus",
	"numpaddiv":     "numslash",
	"numpadslash":   "numslash",
	"numpadmult":    "nummultiply",
	"numpadmul":     "nummultiply",
	"numpaddecimal": "numperiod",
	"numpadenter":   "numenter",
	"nummultiply":   "nummultiply",
	"pgup":          "pageup",
	"pgdn":          "pagedown",
	"prtsc":         "printscreen",
	"printscr":      "printscreen",
}

// resolveKey 把键名解析为键码; 大小写不敏感, 并支持常见别名
func resolveKey(name string) (keyCode, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if kc, ok := keyCodes[n]; ok {
		return kc, true
	}
	if alias, ok := keyAliases[n]; ok {
		if kc, ok2 := keyCodes[alias]; ok2 {
			return kc, true
		}
	}
	return keyCode{}, false
}

// standardButtonVK 是标准鼠标按钮 1..5 对应的虚拟键码
var standardButtonVK = [6]uint16{0, vkLBUTTON, vkRBUTTON, vkMBUTTON, vkXBUTTON1, vkXBUTTON2}

// modifierVK 是 IsModifierPressed 支持的修饰键名到 VK 的映射
var modifierVK = map[string][]uint16{
	"lshift":  {vkLSHIFT},
	"rshift":  {vkRSHIFT},
	"lctrl":   {vkLCONTROL},
	"rctrl":   {vkRCONTROL},
	"lalt":    {vkLMENU},
	"ralt":    {vkRMENU},
	"shift":   {vkLSHIFT, vkRSHIFT},
	"ctrl":    {vkLCONTROL, vkRCONTROL},
	"control": {vkLCONTROL, vkRCONTROL},
	"alt":     {vkLMENU, vkRMENU},
}

// lockVK 是 IsKeyLockOn 支持的锁定键名到 VK 的映射
var lockVK = map[string]uint16{
	"numlock":    vkNUMLOCK,
	"capslock":   vkCAPITAL,
	"scrolllock": vkSCROLL,
}
