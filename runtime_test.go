package mhub

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestInjectorAPI(t *testing.T) {
	inj := &fakeInjector{}
	r := newTestRuntime(t, Options{Injector: inj})

	must(t, r.PressMouseButton(1))
	must(t, r.ReleaseMouseButton(2))
	must(t, r.PressAndReleaseMouseButton(4))
	must(t, r.MoveMouseRelative(10, -5))
	must(t, r.MoveMouseTo(65535, 0))
	must(t, r.MoveMouseToVirtual(0, 32767))
	must(t, r.MoveMouseWheel(-2))
	must(t, r.PressKey("a", 30))
	must(t, r.ReleaseKey("lctrl"))
	must(t, r.PressAndReleaseKey("space"))
	must(t, r.PressKeyCode(vkRETURN))
	must(t, r.ReleaseKeyCode(vkRETURN))

	got := strings.Join(inj.Calls(), "\n")
	for _, want := range []string{
		"mouseBtn 1 down=true",
		"mouseBtn 2 down=false",
		"mouseBtn 4 down=true",
		"mouseBtn 4 down=false",
		"moveRel 10 -5",
		"moveTo 65535 0 v=false",
		"moveTo 0 32767 v=true",
		"wheel -2",
		"keyScan 30 up=false",
		"keyScan 30 up=false", // "a" 的 scancode 也是 0x1e=30
		"keyScan 29 up=true",  // lctrl 0x1d=29
		"keyScan 57 up=false",
		"keyScan 57 up=true",
		"keyVK 13 up=false",
		"keyVK 13 up=true",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("injector call missing %q\ncalls:\n%s", want, got)
		}
	}
}

func TestKeyStateAPI(t *testing.T) {
	ks := newFakeKeyState()
	r := newTestRuntime(t, Options{KeyState: ks})

	ks.set(vkLSHIFT, true)
	if !r.IsModifierPressed("lshift") || !r.IsModifierPressed("shift") {
		t.Fatal("lshift should be pressed")
	}
	if r.IsModifierPressed("ralt") {
		t.Fatal("ralt should not be pressed")
	}
	if r.IsModifierPressed("nonsense") {
		t.Fatal("unknown modifier should be false")
	}

	// 锁键状态由轮询边沿跟踪: 按下一次切换为 on
	ks.set(vkCAPITAL, true)
	waitFor(t, 3*time.Second, "capslock toggled on", func() bool { return r.IsKeyLockOn("capslock") })
	ks.set(vkCAPITAL, false)
	time.Sleep(20 * time.Millisecond)
	if !r.IsKeyLockOn("capslock") {
		t.Fatal("capslock should stay on after release")
	}
	if r.IsKeyLockOn("numlock") {
		t.Fatal("numlock should be off")
	}
	// 再按一次切回 off
	ks.set(vkCAPITAL, true)
	waitFor(t, 3*time.Second, "capslock toggled off", func() bool { return !r.IsKeyLockOn("capslock") })

	ks.set(vkLBUTTON, true)
	if !r.IsMouseButtonPressed(1) {
		t.Fatal("button 1 should be pressed")
	}
	ks.set(vkXBUTTON2, true)
	if !r.IsMouseButtonPressed(5) {
		t.Fatal("button 5 should be pressed")
	}
}

func TestTickrateAPI(t *testing.T) {
	r := newTestRuntime(t, Options{Tickrate: 100})
	if r.GetTickrate() != 100 {
		t.Fatalf("tickrate = %d, want 100", r.GetTickrate())
	}
	if err := r.SetTickrate(500); err != nil {
		t.Fatal(err)
	}
	if r.GetTickrate() != 500 {
		t.Fatalf("tickrate = %d, want 500", r.GetTickrate())
	}
	if err := r.SetTickrate(0); err == nil {
		t.Fatal("tickrate 0 should error")
	}
	if err := r.SetTickrate(2001); err == nil {
		t.Fatal("tickrate 2001 should error")
	}
}

func TestTickrateFromConfig(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{"scripts":[],"tickrate":125}`)
	r := newTestRuntime(t, Options{RootDir: dir})
	if r.GetTickrate() != 125 {
		t.Fatalf("tickrate from config = %d, want 125", r.GetTickrate())
	}
}

func TestGetMousePosition(t *testing.T) {
	r := newTestRuntime(t, Options{Cursor: fakeCursor{}})
	x, y, err := r.GetMousePosition()
	if err != nil {
		t.Fatal(err)
	}
	if x != 65535 || y != 65535 {
		t.Fatalf("normalized position = %d,%d want 65535,65535", x, y)
	}
}

func TestMouseButtonEventDispatch(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.log")
	writeLoggingScript(t, dir, "demo", logPath)
	ks := newFakeKeyState()
	newTestRuntime(t, Options{RootDir: dir, KeyState: ks})

	waitFor(t, 3*time.Second, "PROFILE_ACTIVATED", func() bool {
		return strings.Contains(readLog(t, logPath), "PROFILE_ACTIVATED")
	})
	waitFor(t, 3*time.Second, "INIT", func() bool {
		return strings.Contains(readLog(t, logPath), "INIT")
	})

	ks.set(vkLBUTTON, true)
	waitFor(t, 3*time.Second, "left press event", func() bool {
		return strings.Contains(readLog(t, logPath), "MOUSE_BUTTON_PRESSED 1 mouse")
	})
	ks.set(vkLBUTTON, false)
	waitFor(t, 3*time.Second, "left release event", func() bool {
		return strings.Contains(readLog(t, logPath), "MOUSE_BUTTON_RELEASED 1 mouse")
	})
}

func TestPrimaryEventsGating(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.log")
	// 脚本不调用 EnablePrimaryMouseButtonEvents
	writeFile(t, filepath.Join(dir, "scripts", "demo.go"), `package main

import (
	"fmt"
	"os"
	mhub "github.com/Miuzarte/mhub-go"
)

type Script struct {
	mhub.ScriptMeta
}

func NewScript() *Script {
	s := &Script{}
	s.Enabled = true
	return s
}
func (s *Script) Init() error { return nil }
func (s *Script) OnEvent(event mhub.Event, arg int, family mhub.Family) {
	f, _ := os.OpenFile(`+strconv.Quote(logPath)+`, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	fmt.Fprintln(f, event, arg)
	f.Close()
}
`)
	ks := newFakeKeyState()
	r := newTestRuntime(t, Options{RootDir: dir, KeyState: ks})
	waitFor(t, 3*time.Second, "activated", func() bool {
		return strings.Contains(readLog(t, logPath), "PROFILE_ACTIVATED")
	})

	ks.set(vkRBUTTON, true)
	ks.set(vkRBUTTON, false)
	time.Sleep(50 * time.Millisecond)
	if strings.Contains(readLog(t, logPath), "MOUSE_BUTTON") {
		t.Fatal("button events must be gated before EnablePrimaryMouseButtonEvents")
	}

	r.EnablePrimaryMouseButtonEvents(true)
	ks.set(vkRBUTTON, true)
	waitFor(t, 3*time.Second, "right press after enable", func() bool {
		return strings.Contains(readLog(t, logPath), "MOUSE_BUTTON_PRESSED 2")
	})
}

func TestFocusSwitching(t *testing.T) {
	dir := t.TempDir()
	gameLog := filepath.Join(dir, "game.log")
	deskLog := filepath.Join(dir, "desktop.log")
	writeLoggingScriptMeta(t, dir, "game", gameLog, `s.ProcessNames = []string{"Game.exe"}`)
	writeLoggingScript(t, dir, "desktop", deskLog)
	focus := &fakeFocus{}
	r := newTestRuntime(t, Options{RootDir: dir, Focus: focus})

	waitFor(t, 3*time.Second, "desktop active", func() bool { return r.ActiveScript() == "desktop" })

	focus.set("Game.exe", "Tom Clancy's Rainbow Six Siege")
	waitFor(t, 3*time.Second, "game active", func() bool { return r.ActiveScript() == "game" })

	focus.set("Notepad.exe", "Untitled - Notepad")
	waitFor(t, 3*time.Second, "back to desktop", func() bool { return r.ActiveScript() == "desktop" })

	waitFor(t, 3*time.Second, "game got activation+deactivation", func() bool {
		log := readLog(t, gameLog)
		return containsAll(log, "PROFILE_ACTIVATED 0 ", "PROFILE_DEACTIVATED 0 ")
	})
}

func TestReloadPreservesMKeyAndReactivates(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "reload.log")
	scriptPath := filepath.Join(dir, "scripts", "demo.go")
	v1 := scriptWithMarker(logPath, "v1")
	writeFile(t, scriptPath, v1)
	r := newTestRuntime(t, Options{RootDir: dir})
	waitFor(t, 3*time.Second, "v1 activated", func() bool {
		return strings.Contains(readLog(t, logPath), "v1")
	})
	r.SetMKeyState(2)

	writeFile(t, scriptPath, scriptWithMarker(logPath, "v2"))
	must(t, r.Reload())

	waitFor(t, 3*time.Second, "v2 activated after reload", func() bool {
		return strings.Contains(readLog(t, logPath), "v2")
	})
	if r.GetMKeyState() != 2 {
		t.Fatalf("M key state not preserved: %d", r.GetMKeyState())
	}
	log := readLog(t, logPath)
	if !containsAll(log, "PROFILE_DEACTIVATED 0", "PROFILE_ACTIVATED 0") {
		t.Fatalf("expected deactivate+activate around reload, log:\n%s", log)
	}
}

func TestReloadCancelsOldMacroGoroutine(t *testing.T) {
	dir := t.TempDir()
	cancelLog := filepath.Join(dir, "cancel.log")
	macroPath := filepath.Join(dir, "macros", "m1.go")
	macroSrc := func(marker string) string {
		return `package main

import (
	"context"
	"fmt"
	"os"
	"time"

	. "github.com/Miuzarte/mhub-go"
)

func Init() {
	RegisterMacro("slow", func(ctx context.Context) {
		<-ctx.Done()
		f, _ := os.OpenFile(` + strconv.Quote(cancelLog) + `, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		fmt.Fprintln(f, "` + marker + `")
		f.Close()
		_ = time.Second
	})
}
`
	}
	writeFile(t, macroPath, macroSrc("old-exited"))
	r := newTestRuntime(t, Options{RootDir: dir})
	must(t, r.StartMacro("slow"))
	waitFor(t, 2*time.Second, "macro running", func() bool { return r.IsMacroRunning("slow") })

	writeFile(t, macroPath, macroSrc("new-loaded"))
	must(t, r.Reload())

	waitFor(t, 3*time.Second, "old macro goroutine exits", func() bool {
		return strings.Contains(readLog(t, cancelLog), "old-exited")
	})
	if r.IsMacroRunning("slow") {
		t.Fatal("macro should not be running after reload")
	}

	must(t, r.StartMacro("slow"))
	must(t, r.StopMacro("slow"))
	waitFor(t, 3*time.Second, "new macro goroutine exits", func() bool {
		return strings.Contains(readLog(t, cancelLog), "new-loaded")
	})
}

func scriptWithMarker(logPath, marker string) string {
	return `package main

import (
	"fmt"
	"os"
	mhub "github.com/Miuzarte/mhub-go"
)

type Script struct {
	mhub.ScriptMeta
}

func NewScript() *Script {
	s := &Script{}
	s.Enabled = true
	return s
}
func (s *Script) Init() error {
	f, _ := os.OpenFile(` + strconv.Quote(logPath) + `, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	fmt.Fprintln(f, "` + marker + `")
	f.Close()
	return nil
}
func (s *Script) OnEvent(event mhub.Event, arg int, family mhub.Family) {
	f, _ := os.OpenFile(` + strconv.Quote(logPath) + `, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	fmt.Fprintln(f, event, arg)
	f.Close()
}
`
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
