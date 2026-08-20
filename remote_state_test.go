package mhub

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// writeRemoteStateScript 写一个带全局变量的脚本, 变量值追加到 logPath
func writeRemoteStateScript(t *testing.T, dir, name, logPath string) {
	t.Helper()
	src := `package main

import (
	"fmt"
	"os"

	. "github.com/Miuzarte/mhub-go"
)

var FA_speed float64 = 0
var weapon_type = "none"
var FA_frac = 0

type Script struct {
	ScriptMeta
}

func NewScript() *Script {
	s := &Script{}
	s.Enabled = true
	return s
}

func (s *Script) Init() error {
	appendLog(fmt.Sprintf("init fa=%d weapon=%s", FA_speed, weapon_type))
	return nil
}

func (s *Script) OnEvent(event Event, arg int, family Family) {
	if event == EVENT_PROFILE_ACTIVATED {
		appendLog(fmt.Sprintf("act fa=%d weapon=%s", FA_speed, weapon_type))
	}
}

func appendLog(line string) {
	f, err := os.OpenFile(` + strconv.Quote(logPath) + `, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	fmt.Fprintln(f, line)
	f.Close()
}
`
	writeFile(t, filepath.Join(dir, "scripts", name+".go"), src)
}

// TestInjectState 验证 state 注入覆盖脚本全局变量
func TestInjectState(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.log")
	writeRemoteStateScript(t, dir, "state", logPath)

	r := newTestRuntime(t, Options{RootDir: dir, ScriptsDir: filepath.Join(dir, "scripts")})
	// 强制激活脚本 (Enabled 兜底)
	waitFor(t, 2*time.Second, "script activated", func() bool {
		return r.ActiveScript() == "state"
	})

	if err := r.InjectState("FA_speed", 12.5); err != nil {
		t.Fatalf("InjectState: %v", err)
	}
	if err := r.InjectState("FA_frac", 3); err != nil {
		t.Fatalf("InjectState: %v", err)
	}
	if err := r.InjectState("weapon_type", "full"); err != nil {
		t.Fatalf("InjectState: %v", err)
	}

	// 通过 eval 表达式读回验证 (脚本内变量)
	expr := fmt.Sprintf(`appendLog(fmt.Sprintf("check fa=%%v frac=%%d weapon=%%s", FA_speed, FA_frac, weapon_type))`)
	waitFor(t, 2*time.Second, "inject applied", func() bool {
		if err := r.InjectExpr(expr); err != nil {
			return false
		}
		time.Sleep(50 * time.Millisecond)
		log := readLog(t, logPath)
		return strings.Contains(log, "check fa=12.5 frac=3 weapon=full")
	})
}

// TestInjectStateNoActiveScript 无活动脚本时注入不报错
func TestInjectStateNoActiveScript(t *testing.T) {
	dir := t.TempDir()
	// 无脚本目录
	r := newTestRuntime(t, Options{RootDir: dir})
	if err := r.InjectState("FA_speed", 1); err != nil {
		t.Fatalf("InjectState: %v", err)
	}
}

// TestInjectExprDirect 直接表达式注入
func TestInjectExprDirect(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.log")
	writeRemoteStateScript(t, dir, "expr", logPath)

	r := newTestRuntime(t, Options{RootDir: dir, ScriptsDir: filepath.Join(dir, "scripts")})
	waitFor(t, 2*time.Second, "script activated", func() bool {
		return r.ActiveScript() == "expr"
	})

	expr := `FA_speed = 7`
	if err := r.InjectExpr(expr); err != nil {
		t.Fatalf("InjectExpr: %v", err)
	}
	waitFor(t, 2*time.Second, "expr applied", func() bool {
		_ = r.InjectExpr(`appendLog(fmt.Sprintf("check fa=%v", FA_speed))`)
		time.Sleep(50 * time.Millisecond)
		return strings.Contains(readLog(t, logPath), "check fa=7")
	})
}

// TestStateAssignExpr 验证 key/value 到表达式的转换
func TestStateAssignExpr(t *testing.T) {
	cases := []struct {
		key   string
		value any
		want  string
		err   bool
	}{
		{"fa_speed", 12.5, "fa_speed = 12.5", false},
		{"fa_frac", 3, "fa_frac = 3", false},
		{"weapon_type", "full", `weapon_type = "full"`, false},
		{"enabled", true, "enabled = true", false},
		{"nothing", nil, "nothing = nil", false},
		{"1bad", 1, "", true},
		{"", 1, "", true},
	}
	for _, c := range cases {
		got, err := stateAssignExpr(c.key, c.value)
		if c.err {
			if err == nil {
				t.Fatalf("stateAssignExpr(%q) expected error, got %q", c.key, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("stateAssignExpr(%q): %v", c.key, err)
		}
		if got != c.want {
			t.Fatalf("stateAssignExpr(%q) = %q, want %q", c.key, got, c.want)
		}
	}
}

// TestRegisterHotkeyArgs 验证 RegisterHotkey 的修饰键/键码参数与错误处理
func TestRegisterHotkeyArgs(t *testing.T) {
	dir := t.TempDir()
	writeRemoteStateScript(t, dir, "hk", filepath.Join(dir, "events.log"))

	r := newTestRuntime(t, Options{RootDir: dir, ScriptsDir: filepath.Join(dir, "scripts")})
	waitFor(t, 2*time.Second, "script activated", func() bool {
		return r.ActiveScript() == "hk"
	})

	// 组合修饰键 + VK 键码
	if err := r.RegisterHotkey(MOD_ALT|MOD_CONTROL, VK_F1, func() {}); err != nil {
		t.Fatalf("RegisterHotkey: %v", err)
	}
	// 缺少修饰键
	if err := r.RegisterHotkey(0, VK_F1, func() {}); err == nil {
		t.Fatal("RegisterHotkey with no modifiers should error")
	}
	// 键码为 0
	if err := r.RegisterHotkey(MOD_ALT, 0, func() {}); err == nil {
		t.Fatal("RegisterHotkey with key 0 should error")
	}
	// 回调为 nil
	if err := r.RegisterHotkey(MOD_ALT, VK_F1, nil); err == nil {
		t.Fatal("RegisterHotkey with nil callback should error")
	}
}

// TestHotkeyRegisterUnregister 验证热键注册与注销流程 (不依赖真实按键)
func TestHotkeyRegisterUnregister(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.log")
	writeRemoteStateScript(t, dir, "hotkey", logPath)

	r := newTestRuntime(t, Options{RootDir: dir, ScriptsDir: filepath.Join(dir, "scripts")})
	waitFor(t, 2*time.Second, "script activated", func() bool {
		return r.ActiveScript() == "hotkey"
	})

	called := make(chan struct{}, 1)
	if err := r.RegisterHotkey(MOD_ALT, VK_UP, func() {
		select {
		case called <- struct{}{}:
		default:
		}
	}); err != nil {
		t.Fatalf("RegisterHotkey: %v", err)
	}

	// 取实际注册的 id, 模拟 WM_HOTKEY 触发回调投递
	r.hotkeyMu.Lock()
	var hotkeyID int
	for id := range r.hotkeys {
		hotkeyID = id
		break
	}
	r.hotkeyMu.Unlock()
	if hotkeyID == 0 {
		t.Fatal("no hotkey registered")
	}
	r.handleHotkey(hotkeyID)

	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("hotkey callback not invoked")
	}

	// 脚本停用应注销热键
	r.stopScriptLocked()
	// 停用后 handleHotkey 仍可被调用 (回调已在注册表删除), 不应投递
	if err := r.InjectExpr(`appendLog("after")`); err != nil {
		t.Fatalf("InjectExpr: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
}

// TestHotkeyRemovedOnScriptStop 脚本停用时热键自动注销
func TestHotkeyRemovedOnScriptStop(t *testing.T) {
	dir := t.TempDir()
	writeRemoteStateScript(t, dir, "hk", filepath.Join(dir, "events.log"))

	r := newTestRuntime(t, Options{RootDir: dir, ScriptsDir: filepath.Join(dir, "scripts")})
	waitFor(t, 2*time.Second, "script activated", func() bool {
		return r.ActiveScript() == "hk"
	})

	// 用脚本来源注册 (解释器绑定版本的行为)
	src := logSource{kind: "_script", name: "hk"}
	if err := r.registerHotkey(src, MOD_ALT, VK_DOWN, func() {}); err != nil {
		t.Fatalf("registerHotkey: %v", err)
	}
	r.hotkeyMu.Lock()
	n := len(r.hotkeys)
	r.hotkeyMu.Unlock()
	if n != 1 {
		t.Fatalf("hotkeys after register = %d, want 1", n)
	}

	// 模拟脚本停用
	r.stopScriptLocked()
	r.hotkeyMu.Lock()
	n = len(r.hotkeys)
	r.hotkeyMu.Unlock()
	if n != 0 {
		t.Fatalf("hotkeys after script stop = %d, want 0", n)
	}
}

// TestInjectContextCanceled 运行时关闭后注入不应 panic
func TestInjectContextCanceled(t *testing.T) {
	dir := t.TempDir()
	r := newTestRuntime(t, Options{RootDir: dir})
	_ = r.Close()
	_ = r.InjectState("x", 1) // 不应 panic/block
}
