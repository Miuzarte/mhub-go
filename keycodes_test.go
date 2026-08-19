package mhub

import "testing"

func TestResolveKey(t *testing.T) {
	cases := []struct {
		name string
		scan uint16
		ok   bool
	}{
		{"a", 0x1e, true},
		{"A", 0x1e, true},
		{"lctrl", 0x1d, true},
		{"space", 0x39, true},
		{"spacebar", 0x39, true},
		{"esc", 0x01, true},
		{"numpad1", 0x4f, true},
		{"ralt", 0x138, true},
		{"non_us_slash", 0x56, true},
		{"not_a_key", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		kc, ok := resolveKey(c.name)
		if ok != c.ok {
			t.Errorf("resolveKey(%q) ok=%v want %v", c.name, ok, c.ok)
			continue
		}
		if ok && kc.scan != c.scan {
			t.Errorf("resolveKey(%q) scan=%#x want %#x", c.name, kc.scan, c.scan)
		}
	}
}

func TestKeyArg(t *testing.T) {
	if _, ok := keyArg("lshift"); !ok {
		t.Fatal("string key should resolve")
	}
	if kc, ok := keyArg(30); !ok || kc.scan != 30 {
		t.Fatalf("int scancode: %+v %v", kc, ok)
	}
	if kc, ok := keyArg(int64(0x11c)); !ok || kc.scan != 0x11c {
		t.Fatalf("int64 scancode: %+v %v", kc, ok)
	}
	if _, ok := keyArg(0xFFFF); ok {
		t.Fatal("out of range scancode must fail")
	}
	if _, ok := keyArg(3.14); ok {
		t.Fatal("float must fail")
	}
}

func TestModifierAndLockNames(t *testing.T) {
	for _, name := range []string{"lshift", "rshift", "lctrl", "rctrl", "lalt", "ralt", "shift", "ctrl", "alt"} {
		if _, ok := modifierVK[name]; !ok {
			t.Errorf("modifier %q missing", name)
		}
	}
	for _, name := range []string{"numlock", "capslock", "scrolllock"} {
		if _, ok := lockVK[name]; !ok {
			t.Errorf("lock %q missing", name)
		}
	}
}

func TestStandardButtonVK(t *testing.T) {
	want := []uint16{0, vkLBUTTON, vkRBUTTON, vkMBUTTON, vkXBUTTON1, vkXBUTTON2}
	for i, w := range want {
		if standardButtonVK[i] != w {
			t.Errorf("button %d vk = %#x want %#x", i, standardButtonVK[i], w)
		}
	}
}
