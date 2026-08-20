package mhub

import (
	"path/filepath"
	"testing"
	"time"
)

// activateForTest 把脚本注册进 runtime 并激活 (模拟 reloadLocked 路径)
func (r *Runtime) activateForTest(si *ScriptInstance) error {
	r.mu.Lock()
	r.scripts[si.name] = si
	r.scriptOrder = append(r.scriptOrder, si.name)
	r.mu.Unlock()

	r.dispatchMu.Lock()
	r.active = si
	r.activeName = si.name
	r.dispatchMu.Unlock()
	if err := si.callInit(); err != nil {
		return err
	}
	si.callOnEvent(r, EVENT_PROFILE_ACTIVATED, 0, "")
	return nil
}

// newR6STestRuntime 创建固定前台为 RainbowSix.exe 的测试 runtime
// (r6s 脚本绑定该进程名, 避免 focusLoop 因不匹配停用脚本)
func newR6STestRuntime(t *testing.T, inj Injector) (*Runtime, *fakeInjector) {
	t.Helper()
	fi, ok := inj.(*fakeInjector)
	if !ok {
		fi = &fakeInjector{}
		inj = fi
	}
	ff := &fakeFocus{}
	ff.set("RainbowSix.exe", "Rainbow Six")
	r := newTestRuntime(t, Options{
		DisableDeviceExtensions: true,
		DisableWatch:            true,
		Injector:                inj,
		Focus:                   ff,
	})
	return r, fi
}

// loadR6S 加载 r6s 脚本与 quickclicker 宏并激活
func loadR6S(t *testing.T, r *Runtime) *ScriptInstance {
	t.Helper()
	loader := newYaegiLoader(r.logf)
	t.Cleanup(func() { _ = loader.Close() })
	si, err := loader.LoadScript(filepath.Join("examples", "scripts", "r6s.go"), r)
	if err != nil {
		t.Fatalf("LoadScript: %v", err)
	}
	if err := loader.LoadMacro(filepath.Join("examples", "macros", "quickclicker.go"), r); err != nil {
		t.Fatalf("LoadMacro: %v", err)
	}
	if err := r.activateForTest(si); err != nil {
		t.Fatalf("activate: %v", err)
	}
	return si
}

// TestR6SFullAutoIntegration 全自动压枪链路:
// 注入状态 → 左键按下启动宏 → 验证宏运行
func TestR6SFullAutoIntegration(t *testing.T) {
	r, _ := newR6STestRuntime(t, nil)
	si := loadR6S(t, r)

	if err := r.InjectState("weapon_type", "full"); err != nil {
		t.Fatalf("InjectState weapon_type: %v", err)
	}
	if err := r.InjectState("FAspeed", 1.2); err != nil {
		t.Fatalf("InjectState FAspeed: %v", err)
	}
	if err := r.InjectState("FAfrac", 3); err != nil {
		t.Fatalf("InjectState FAfrac: %v", err)
	}
	time.Sleep(50 * time.Millisecond)

	si.callOnEvent(r, EVENT_MOUSE_BUTTON_PRESSED, 1, FAMILY_MOUSE)
	waitFor(t, 2*time.Second, "FullAuto macro starts", func() bool {
		return r.IsMacroRunning("FullAuto")
	})

	si.callOnEvent(r, EVENT_MOUSE_BUTTON_RELEASED, 1, FAMILY_MOUSE)
	waitFor(t, 2*time.Second, "FullAuto macro stops", func() bool {
		return !r.IsMacroRunning("FullAuto")
	})
}

// TestR6SStateInjectionUndefinedVar 验证注入的 key 在脚本里存在
// (复现 "undefined: weapon_type": 变量名必须与注入 key 一致)
func TestR6SStateInjectionUndefinedVar(t *testing.T) {
	r, _ := newR6STestRuntime(t, nil)
	si := loadR6S(t, r)
	_ = si

	keys := []struct {
		key   string
		value any
	}{
		{"weapon_type", "full"},
		{"FAspeed", 1.2},
		{"FAfrac", 3},
		{"SAspeed", 0.8},
		{"SAfrac", 2},
	}
	for _, k := range keys {
		if err := r.InjectState(k.key, k.value); err != nil {
			t.Fatalf("InjectState(%q): %v", k.key, err)
		}
	}
	time.Sleep(50 * time.Millisecond)
}

// TestR6SHotkeyRegisterInInit 脚本 Init 里 RegisterHotkey 应成功
// (复现 "hotkey pump not started": pump 必须先于脚本加载)
func TestR6SHotkeyRegisterInInit(t *testing.T) {
	r, _ := newR6STestRuntime(t, nil)
	si := loadR6S(t, r)
	_ = si

	r.hotkeyMu.Lock()
	n := len(r.hotkeys)
	r.hotkeyMu.Unlock()
	if n != 4 {
		t.Fatalf("hotkeys after Init = %d, want 4 (Alt+Up/Down/Left/Right)", n)
	}
}

// TestR6SSemiAutoIntegration 半自动连点: 注入半自动状态, 中键按下启动宏
func TestR6SSemiAutoIntegration(t *testing.T) {
	r, _ := newR6STestRuntime(t, nil)
	si := loadR6S(t, r)

	if err := r.InjectState("weapon_type", "semi"); err != nil {
		t.Fatalf("InjectState: %v", err)
	}
	if err := r.InjectState("SAspeed", 0.8); err != nil {
		t.Fatalf("InjectState: %v", err)
	}
	time.Sleep(50 * time.Millisecond)

	si.callOnEvent(r, EVENT_MOUSE_BUTTON_PRESSED, 3, FAMILY_MOUSE)
	waitFor(t, 2*time.Second, "SemiAuto macro starts", func() bool {
		return r.IsMacroRunning("SemiAuto")
	})
	si.callOnEvent(r, EVENT_MOUSE_BUTTON_RELEASED, 3, FAMILY_MOUSE)
	waitFor(t, 2*time.Second, "SemiAuto macro stops", func() bool {
		return !r.IsMacroRunning("SemiAuto")
	})
}

// TestR6SSemiAutoReleaseLeftOnStop 连点中途被停止时, 左键必须被松开
// (复现 bug: 按下 15ms 窗口内 Stop 导致左键卡在按下状态)
func TestR6SSemiAutoReleaseLeftOnStop(t *testing.T) {
	// 可控按键状态: 右键按下, 让宏进入连点分支
	ks := newFakeKeyState()
	ks.set(VK_RBUTTON, true)

	r, inj := newR6STestRuntime(t, nil)
	// 覆盖 KeyState: newR6STestRuntime 未设 KeyState, 直接替换
	r.keys = ks
	si := loadR6S(t, r)

	if err := r.InjectState("weapon_type", "semi"); err != nil {
		t.Fatalf("InjectState: %v", err)
	}
	if err := r.InjectState("SAspeed", 0.8); err != nil {
		t.Fatalf("InjectState: %v", err)
	}
	time.Sleep(50 * time.Millisecond)

	// 中键按下启动半自动
	si.callOnEvent(r, EVENT_MOUSE_BUTTON_PRESSED, 3, FAMILY_MOUSE)
	waitFor(t, 2*time.Second, "SemiAuto macro starts", func() bool {
		return r.IsMacroRunning("SemiAuto")
	})

	// 等待宏至少完成一次左键按下 (进入连点)
	waitFor(t, 2*time.Second, "left button pressed at least once", func() bool {
		for _, c := range inj.Calls() {
			if c == "mouseBtn 1 down=true" {
				return true
			}
		}
		return false
	})

	// 中键松开, 在连点"按下"窗口内停止宏
	si.callOnEvent(r, EVENT_MOUSE_BUTTON_RELEASED, 3, FAMILY_MOUSE)
	waitFor(t, 2*time.Second, "SemiAuto macro stops", func() bool {
		return !r.IsMacroRunning("SemiAuto")
	})
	// 给 defer 松开留时间
	time.Sleep(100 * time.Millisecond)

	// 验证: button 1 的按下/松开成对 (最后状态为松开)
	calls := inj.Calls()
	downCount, upCount := 0, 0
	for _, c := range calls {
		if c == "mouseBtn 1 down=true" {
			downCount++
		}
		if c == "mouseBtn 1 down=false" {
			upCount++
		}
	}
	if downCount == 0 {
		t.Fatal("left button was never pressed (test setup issue)")
	}
	if downCount != upCount {
		t.Fatalf("left button unbalanced: down=%d up=%d (left stuck pressed)", downCount, upCount)
	}
}
