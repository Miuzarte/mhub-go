package mhub

import "testing"

// TestStandardButtonVK 标准鼠标按钮 1..5 的虚拟键码
func TestStandardButtonVK(t *testing.T) {
	want := []uint16{0, uint16(VK_LBUTTON), uint16(VK_RBUTTON), uint16(VK_MBUTTON), uint16(VK_XBUTTON1), uint16(VK_XBUTTON2)}
	for i, w := range want {
		if standardButtonVK[i] != w {
			t.Errorf("button %d vk = %#x want %#x", i, standardButtonVK[i], w)
		}
	}
}

// TestHotkeyMods Modifier 掩码转 Windows RegisterHotKey 修饰键位 (含 MOD_NOREPEAT)
func TestHotkeyMods(t *testing.T) {
	cases := []struct {
		mods Modifier
		want uint32
	}{
		{MOD_ALT, uint32(MOD_ALT) | modNoRepeat},
		{MOD_ALT | MOD_CONTROL, uint32(MOD_ALT|MOD_CONTROL) | modNoRepeat},
		{MOD_SHIFT | MOD_WIN, uint32(MOD_SHIFT|MOD_WIN) | modNoRepeat},
		{MOD_ALT | MOD_CONTROL | MOD_SHIFT | MOD_WIN, uint32(MOD_ALT|MOD_CONTROL|MOD_SHIFT|MOD_WIN) | modNoRepeat},
		{0, modNoRepeat},
	}
	for _, c := range cases {
		if got := hotkeyMods(c.mods); got != c.want {
			t.Errorf("hotkeyMods(%#x) = %#x, want %#x", uint32(c.mods), got, c.want)
		}
	}
}

// TestVKKeyCodes 抽查常用 VK 键码常量取值 (与 Windows 定义一致)
func TestVKKeyCodes(t *testing.T) {
	checks := []struct {
		name string
		vk   KeyCode
		want int
	}{
		{"VK_UP", VK_UP, 0x26},
		{"VK_DOWN", VK_DOWN, 0x28},
		{"VK_LEFT", VK_LEFT, 0x25},
		{"VK_RIGHT", VK_RIGHT, 0x27},
		{"VK_SHIFT", VK_SHIFT, 0x10},
		{"VK_CONTROL", VK_CONTROL, 0x11},
		{"VK_MENU", VK_MENU, 0x12},
		{"VK_RETURN", VK_RETURN, 0x0D},
		{"VK_F1", VK_F1, 0x70},
		{"VK_LSHIFT", VK_LSHIFT, 0xA0},
		{"VK_RSHIFT", VK_RSHIFT, 0xA1},
		{"VK_CAPITAL", VK_CAPITAL, 0x14},
		{"VK_NUMLOCK", VK_NUMLOCK, 0x90},
	}
	for _, c := range checks {
		if int(c.vk) != c.want {
			t.Errorf("%s = %#x, want %#x", c.name, int(c.vk), c.want)
		}
	}
}

// TestKeyCodeString KeyCode.String 输出 VK 常量名, 未知键码输出十六进制
func TestKeyCodeString(t *testing.T) {
	cases := []struct {
		key  KeyCode
		want string
	}{
		{VK_UP, "VK_UP"},
		{VK_LSHIFT, "VK_LSHIFT"},
		{VK_F1, "VK_F1"},
		{KeyCode(0x0B), "VK(0x0B)"}, // 未收录
		{KeyCode(0xFF), "VK(0xFF)"}, // 未收录
	}
	for _, c := range cases {
		if got := c.key.String(); got != c.want {
			t.Errorf("KeyCode(%#x).String() = %q, want %q", uint8(c.key), got, c.want)
		}
	}
}

// TestModifierString Modifier.String 输出修饰键名, 组合键用 "+" 连接
func TestModifierString(t *testing.T) {
	cases := []struct {
		mods Modifier
		want string
	}{
		{MOD_NONE, "none"},
		{MOD_ALT, "alt"},
		{MOD_CONTROL, "control"},
		{MOD_ALT | MOD_CONTROL, "alt+control"},
		{MOD_ALT | MOD_SHIFT | MOD_WIN, "alt+shift+win"},
		{Modifier(0x10), "modifier(0x10)"}, // 未知位
	}
	for _, c := range cases {
		if got := c.mods.String(); got != c.want {
			t.Errorf("Modifier(%#x).String() = %q, want %q", uint32(c.mods), got, c.want)
		}
	}
}
