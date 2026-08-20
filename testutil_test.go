package mhub

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeInjector 记录注入调用
type fakeInjector struct {
	mu    sync.Mutex
	calls []string
}

func (f *fakeInjector) record(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, s)
}

func (f *fakeInjector) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeInjector) MoveRelative(dx, dy int32) error {
	f.record("moveRel " + strconv.Itoa(int(dx)) + " " + strconv.Itoa(int(dy)))
	return nil
}

func (f *fakeInjector) MoveRelativeExtra(dx, dy int32, extra uintptr) error {
	f.record("moveRelExtra " + strconv.Itoa(int(dx)) + " " + strconv.Itoa(int(dy)) + " extra=" + strconv.FormatUint(uint64(extra), 16))
	return nil
}

func (f *fakeInjector) MoveTo(normX, normY int32, virtual bool) error {
	f.record("moveTo " + strconv.Itoa(int(normX)) + " " + strconv.Itoa(int(normY)) + " v=" + strconv.FormatBool(virtual))
	return nil
}

func (f *fakeInjector) MouseButton(button int, down bool) error {
	f.record("mouseBtn " + strconv.Itoa(button) + " down=" + strconv.FormatBool(down))
	return nil
}

func (f *fakeInjector) WheelClicks(clicks int32) error {
	f.record("wheel " + strconv.Itoa(int(clicks)))
	return nil
}

func (f *fakeInjector) KeyScan(scan uint16, up bool) error {
	f.record("keyScan " + strconv.Itoa(int(scan)) + " up=" + strconv.FormatBool(up))
	return nil
}

func (f *fakeInjector) KeyVK(vk uint16, up bool) error {
	f.record("keyVK " + strconv.Itoa(int(vk)) + " up=" + strconv.FormatBool(up))
	return nil
}

// failInjector 记录调用并让鼠标按键注入返回错误,
// 用于验证宏的 panic+recover 终端路径
type failInjector struct {
	fakeInjector
}

func (f *failInjector) MouseButton(button int, down bool) error {
	f.record("mouseBtn " + strconv.Itoa(button) + " down=" + strconv.FormatBool(down))
	return errors.New("inject fail")
}

// fakeKeyState 可控的按键状态
type fakeKeyState struct {
	mu     sync.Mutex
	states map[uint16]bool
	locks  map[uint16]bool
}

func newFakeKeyState() *fakeKeyState {
	return &fakeKeyState{states: map[uint16]bool{}, locks: map[uint16]bool{}}
}

func (f *fakeKeyState) set(vk KeyCode, down bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.states[uint16(vk)] = down
}

func (f *fakeKeyState) Down(vk uint16) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.states[vk]
}

func (f *fakeKeyState) LockOn(vk uint16) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.locks[vk]
}

// fakeFocus 可控的前台窗口
type fakeFocus struct {
	mu      sync.Mutex
	process string
	title   string
}

func (f *fakeFocus) set(process, title string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.process = process
	f.title = title
}

func (f *fakeFocus) Foreground() (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.process, f.title, nil
}

// fakeCursor 固定屏幕信息
type fakeCursor struct{}

func (fakeCursor) Position() (int, int, error) { return 1920, 1080, nil }
func (fakeCursor) ScreenSize() (int, int)      { return 1920, 1080 }

// fakeDeviceExtension 可控的设备扩展
type fakeDeviceExtension struct {
	events  chan DeviceEvent
	mu      sync.Mutex
	down    map[int]bool
	started bool
	closed  bool
}

func newFakeDeviceExtension() *fakeDeviceExtension {
	return &fakeDeviceExtension{
		events: make(chan DeviceEvent, 64),
		down:   map[int]bool{},
	}
}

func (f *fakeDeviceExtension) Start(context.Context) error {
	f.mu.Lock()
	f.started = true
	f.mu.Unlock()
	return nil
}
func (f *fakeDeviceExtension) Events() <-chan DeviceEvent { return f.events }
func (f *fakeDeviceExtension) ButtonDown(button int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.down[button]
}
func (f *fakeDeviceExtension) Close() error {
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
	return nil
}
func (f *fakeDeviceExtension) isStarted() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.started
}
func (f *fakeDeviceExtension) isClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}
func (f *fakeDeviceExtension) setDown(button int, down bool) {
	f.mu.Lock()
	f.down[button] = down
	f.mu.Unlock()
}
func (f *fakeDeviceExtension) send(button int, pressed bool) {
	f.events <- DeviceEvent{Family: FAMILY_MOUSE, Button: button, Pressed: pressed}
}

// registerFakeExtension 注册一个假扩展并保证测试结束后注销
func registerFakeExtension(t *testing.T, name string, factory ExtensionFactory) {
	t.Helper()
	if err := RegisterExtension(name, factory); err != nil {
		t.Fatalf("RegisterExtension(%q): %v", name, err)
	}
	t.Cleanup(func() { UnregisterExtension(name) })
}

// newTestRuntime 创建隔离的测试运行时 (关闭设备扩展/热重载, 短轮询间隔)
func newTestRuntime(t *testing.T, opts Options) *Runtime {
	t.Helper()
	if opts.RootDir == "" {
		opts.RootDir = t.TempDir()
	}
	// 默认保持单元测试隔离: 未指定设备扩展白名单时关闭设备扩展;
	// 未设置防抖窗口时关闭文件热重载
	if len(opts.DeviceExtensions) == 0 {
		opts.DisableDeviceExtensions = true
	}
	if opts.Debounce == 0 {
		opts.DisableWatch = true
	}
	// 测试关闭全局 Runtime 自动重建, 避免 Close 后残留后台运行时
	opts.DisableAutoRecreate = true
	// 测试不安装真实 WH_MOUSE_LL 钩子 (全局钩子会拦截开发机鼠标); 按钮事件用 dispatchMouseButton 驱动
	opts.DisableMouseHook = true
	opts.LogOutput = io.Discard
	if opts.PollInterval == 0 {
		opts.PollInterval = 2 * time.Millisecond
	}
	if opts.FocusInterval == 0 {
		opts.FocusInterval = 20 * time.Millisecond
	}
	if opts.MacroStopTimeout == 0 {
		opts.MacroStopTimeout = 2 * time.Second
	}
	r, err := New(opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r
}

// writeFile 写文件并保证目录存在
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeConfig 写配置
func writeConfig(t *testing.T, dir, content string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "config.json"), content)
}

// writeLoggingScript 写一个 "enabled 兜底" 的日志脚本 (事件追加到 logPath)
func writeLoggingScript(t *testing.T, dir, name, logPath string) {
	t.Helper()
	writeLoggingScriptMeta(t, dir, name, logPath, "s.Enabled = true")
}

// writeLoggingScriptMeta 写一个嵌入 ScriptMeta 的日志脚本;
// metaLines 是 NewScript 里对 s 的赋值语句 (可为空)
func writeLoggingScriptMeta(t *testing.T, dir, name, logPath, metaLines string) {
	t.Helper()
	src := `package main

import (
	"fmt"
	"os"

	. "github.com/Miuzarte/mhub-go"
)

type Script struct {
	ScriptMeta
}

func NewScript() *Script {
	s := &Script{}
` + metaLines + `
	return s
}

func (s *Script) Init() error {
	EnablePrimaryMouseButtonEvents(true)
	appendLog("INIT")
	return nil
}

func (s *Script) OnEvent(event Event, arg int, family Family) {
	appendLog(fmt.Sprintf("%s %d %s", event, arg, family))
}

func (s *Script) Close() { appendLog("CLOSE") }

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

// readLog 读取事件日志文件
func readLog(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

// waitFor 轮询直到条件成立或超时
func waitFor(t *testing.T, timeout time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}
