package mhub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Miuzarte/mhub-go/logger"
	"github.com/rs/zerolog"
)

// Options 是 New 的配置参数
type Options struct {
	// RootDir 是配置/脚本/宏的根目录 (默认 ".")
	RootDir string
	// ScriptsDir 脚本目录 (默认 <RootDir>/scripts)
	ScriptsDir string
	// MacrosDir 宏目录 (默认 <RootDir>/macros)
	MacrosDir string
	// ConfigFile 配置文件 (默认 <RootDir>/config.json)
	ConfigFile string

	// DisableWatch 关闭 fsnotify 热重载 (默认启用)
	DisableWatch bool
	// Debug 输出调试日志 (zerolog Debug 级别)
	Debug bool
	// LogOutput 日志输出目标 (默认 os.Stdout, 交给 logger 包)
	LogOutput io.Writer

	// DisableDeviceExtensions 关闭所有设备扩展 (默认启用)
	DisableDeviceExtensions bool
	// DeviceExtensions 是设备扩展启用白名单, 为空时启用所有已注册扩展
	DeviceExtensions []string
	// DeviceExtensionSettings 按扩展名传入原始 JSON 配置
	DeviceExtensionSettings map[string]json.RawMessage
	// DisableAutoRecreate 关闭 "全局 Runtime 被 Close 后自动重建" 的行为
	// 默认全局 Runtime 被 Close() 时会用相同 Options 重新创建一个,
	// 保证脚本 API (Sleep/RegisterMacro 等) 始终有可用的 Runtime
	DisableAutoRecreate bool
	// PollInterval 锁键状态跟踪轮询间隔 (默认 defaultPollInterval, 约 250Hz)
	PollInterval time.Duration
	// Tickrate 锁键状态跟踪轮询频率 (Hz, 默认 defaultTickrate)
	// 设置了 Tickrate 时优先于 PollInterval; 无上限, 越高 CPU 占用越大
	// 标准鼠标按钮已事件驱动 (WH_MOUSE_LL), 不受 tickrate 影响
	Tickrate int
	// FocusInterval 前台窗口检测间隔 (默认 defaultFocusInterval)
	FocusInterval time.Duration
	// Debounce 文件变更防抖窗口 (默认 defaultDebounce)
	Debounce time.Duration
	// MacroStopTimeout 重载时等待宏 goroutine 退出的超时 (默认 defaultMacroStopTimeout)
	MacroStopTimeout time.Duration
	// DisableMouseHook 关闭 WH_MOUSE_LL 低级鼠标钩子 (测试用; 关闭后标准按钮 1..5 无事件)
	DisableMouseHook bool

	// NewLoader 创建加载器 (默认 Yaegi 解释器)
	NewLoader LoaderFactory
	// 以下为测试注入点, 生产环境留空
	Injector Injector
	KeyState KeyStateProvider
	Focus    FocusProvider
	Cursor   CursorProvider
}

// LoaderFactory 创建新的 Loader (热重载时重新创建)
type LoaderFactory func(logf func(format string, args ...any)) Loader

// Runtime 是 mhub 运行时, 所有公开方法 goroutine-safe
type Runtime struct {
	opts      Options
	startedAt time.Time

	injector  Injector
	keys      KeyStateProvider
	focus     FocusProvider
	cursor    CursorProvider
	loader    Loader
	newLoader LoaderFactory

	ctx       context.Context
	cancel    context.CancelFunc
	closeOnce sync.Once
	done      chan struct{}

	mu          sync.Mutex
	resetMu     sync.Mutex
	cfgPath     string
	scriptsDir  string
	macrosDir   string
	scripts     map[string]*ScriptInstance
	scriptOrder []string
	macroFiles  []string

	dispatchMu sync.Mutex
	active     *ScriptInstance
	activeName string
	session    atomic.Int64
	events     chan eventMsg
	injectCh   chan string

	macrosMu sync.Mutex
	macros   map[string]macroEntry
	running  map[string]*macroRun

	macroSrcMu sync.Mutex
	macroSrc   map[uint64]logSource

	mKey          atomic.Int32
	primaryEvents atomic.Bool

	tickrate atomic.Int64
	pollMu   sync.Mutex
	lockBits atomic.Uint32
	lockPrev [3]bool

	log zerolog.Logger

	devicesMu sync.Mutex
	devices   map[string]DeviceExtension

	watcherMu sync.Mutex
	watcher   *fsnotifyWatcher

	hotkeyMu        sync.Mutex
	hotkeys         map[int]hotkeyEntry
	hotkeySeq       int
	hotkeyCh        chan func()
	hotkeyRegCh     chan hotkeyMsg
	hotkeyHWND      uintptr
	hotkeyClassName string
	hotkeyReady     chan struct{}
}

// New 创建并启动运行时, 并把它注册为全局脚本 API 的 Runtime
//
// [TODO] 默认 true 可能没必要
func New(opts Options) (*Runtime, error) {
	return newRuntime(opts, true)
}

// newRuntime 创建并启动运行时: 加载配置/宏/脚本, 启动事件轮询与热重载
// registerGlobal 为 true 时会在加载脚本/宏前注册为全局 (Init 里会调用包级
// API); 非全局实例由 Runtime.Reset 以 false 创建
func newRuntime(opts Options, registerGlobal bool) (*Runtime, error) {
	if opts.RootDir == "" {
		opts.RootDir = "."
	}
	if opts.ScriptsDir == "" {
		opts.ScriptsDir = filepath.Join(opts.RootDir, "scripts")
	}
	if opts.MacrosDir == "" {
		opts.MacrosDir = filepath.Join(opts.RootDir, "macros")
	}
	if opts.ConfigFile == "" {
		opts.ConfigFile = filepath.Join(opts.RootDir, "config.json")
	}
	if opts.PollInterval == 0 {
		opts.PollInterval = defaultPollInterval
	}
	tickrateHz := defaultTickrate
	if opts.Tickrate > 0 {
		tickrateHz = opts.Tickrate
		opts.PollInterval = time.Second / time.Duration(tickrateHz)
	} else {
		tickrateHz = int(time.Second / opts.PollInterval)
	}
	if tickrateHz < minTickrate {
		tickrateHz = minTickrate
	}
	if opts.FocusInterval == 0 {
		opts.FocusInterval = defaultFocusInterval
	}
	if opts.Debounce == 0 {
		opts.Debounce = defaultDebounce
	}
	if opts.MacroStopTimeout == 0 {
		opts.MacroStopTimeout = defaultMacroStopTimeout
	}
	if opts.LogOutput == nil {
		opts.LogOutput = os.Stdout
	}

	r := &Runtime{
		opts:       opts,
		startedAt:  time.Now(),
		cfgPath:    opts.ConfigFile,
		scriptsDir: opts.ScriptsDir,
		macrosDir:  opts.MacrosDir,
		events:     make(chan eventMsg, 256),
		injectCh:   make(chan string, 64),
		scripts:    map[string]*ScriptInstance{},
		macros:     map[string]macroEntry{},
		running:    map[string]*macroRun{},
		macroSrc:   map[uint64]logSource{},
		devices:    map[string]DeviceExtension{},
		hotkeys:    map[int]hotkeyEntry{},
	}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	r.done = make(chan struct{})
	r.tickrate.Store(int64(tickrateHz))
	// 确保脚本/宏目录存在, 供热重载监视
	for _, d := range []string{r.scriptsDir, r.macrosDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, fmt.Errorf("create dir %s: %w", d, err)
		}
	}
	level := zerolog.InfoLevel
	if opts.Debug {
		level = zerolog.DebugLevel
	}
	r.log = logger.NewWithOutput("mhub", opts.LogOutput).Level(level)

	r.injector = opts.Injector
	if r.injector == nil {
		r.injector = winInjector{}
	}
	r.keys = opts.KeyState
	if r.keys == nil {
		r.keys = winKeyState{}
	}
	r.initLockBits()
	r.focus = opts.Focus
	if r.focus == nil {
		r.focus = winFocus{}
	}
	r.cursor = opts.Cursor
	if r.cursor == nil {
		r.cursor = winCursor{}
	}
	r.newLoader = opts.NewLoader
	if r.newLoader == nil {
		r.newLoader = func(logf func(format string, args ...any)) Loader {
			return newYaegiLoader(logf)
		}
	}
	r.loader = r.newLoader(r.logf)

	// 加载脚本/宏时 Init 会调用包级脚本 API, 注册为全局的实例必须先行注册
	if registerGlobal {
		setGlobal(r)
	}
	// 热键消息泵先启动, 脚本 Init 里 RegisterHotkey 才能注册成功
	r.startHotkeyPump()
	// 鼠标低级钩子: 事件驱动标准按钮 1..5 (失败仅影响按钮事件, 不阻断启动)
	r.startMouseHook()
	if err := r.reloadLocked(); err != nil {
		globalMu.Lock()
		if globalRT == r {
			globalRT = nil
		}
		globalMu.Unlock()
		r.Close()
		return nil, err
	}
	r.startBackground()
	return r, nil
}

func (r *Runtime) startBackground() {
	// 同步注册文件监视, 避免 New 返回后立刻改文件却漏事件
	if !r.opts.DisableWatch {
		if err := r.startWatcher(); err != nil {
			r.log.Warn().Err(err).Msg("watcher: hot reload disabled")
		}
	}
	go r.eventLoop()
	if r.opts.PollInterval > 0 {
		go r.lockPollLoop()
	}
	go r.focusLoop()
	if !r.opts.DisableDeviceExtensions {
		go r.startDeviceExtensions()
	}
	if r.watcher != nil {
		go r.watchLoop()
	}
}

// Close 停止运行时: 取消所有宏、关闭脚本、停止后台 goroutine
// 若该 Runtime 是全局 Runtime, 关闭后会自动用相同 Options 重建
// (可通过 Options.DisableAutoRecreate 关闭)
func (r *Runtime) Close() error {
	r.closeOnce.Do(func() {
		r.cancel()
		// 等待进行中的 Reload 结束, 避免关闭后仍有脚本激活
		r.mu.Lock()
		_ = 0
		//lint:ignore SA2001
		// 空临界区是有意的, 作为等待 r.mu 持有者 (Reload) 完成的同步屏障
		r.mu.Unlock()
		r.stopAllMacros()
		r.stopScriptLocked()
		r.watcherMu.Lock()
		if w := r.watcher; w != nil {
			w.Close()
			r.watcher = nil
		}
		r.watcherMu.Unlock()
		r.closeDeviceExtensions()
		r.closeHotkeys()
		if r.loader != nil {
			r.loader.Close()
		}
		close(r.done)
	})
	globalMu.Lock()
	isGlobal := globalRT == r
	if isGlobal {
		globalRT = nil
		opts := r.opts
		globalMu.Unlock()
		if !r.opts.DisableAutoRecreate {
			nr, err := newRuntime(opts, true)
			if err != nil {
				r.log.Error().Err(err).Msg("close: recreate global runtime failed")
			} else {
				setGlobal(nr)
			}
		}
		return nil
	}
	globalMu.Unlock()
	return nil
}

// Reset 关闭当前 Runtime, 并用相同 Options 重建一个全新实例并返回
// 若当前 Runtime 是全局 Runtime, 新实例会接替成为全局; 否则全局保持不变
// 调用后旧实例已关闭, 应使用返回的新实例
func (r *Runtime) Reset() (*Runtime, error) {
	r.resetMu.Lock()
	defer r.resetMu.Unlock()

	globalMu.Lock()
	isGlobal := globalRT == r
	if isGlobal {
		globalRT = nil
	}
	globalMu.Unlock()

	if err := r.Close(); err != nil {
		return nil, err
	}
	nr, err := newRuntime(r.opts, isGlobal)
	if err != nil {
		return nil, err
	}
	if isGlobal {
		setGlobal(nr)
	}
	return nr, nil
}

// Done 在运行时关闭时返回
func (r *Runtime) Done() <-chan struct{} {
	return r.done
}

// ActiveScript 返回当前活动脚本名 (配置 File, 无 .go 后缀)
func (r *Runtime) ActiveScript() string {
	r.dispatchMu.Lock()
	defer r.dispatchMu.Unlock()
	return r.activeName
}

// dispatchEvent 异步派发事件; 队列满时丢弃并记录
func (r *Runtime) dispatchEvent(event Event, arg int, family Family) {
	msg := eventMsg{event: event, arg: arg, family: family, session: r.session.Load()}
	select {
	case r.events <- msg:
	default:
		r.log.Debug().Str("event", string(event)).Int("arg", arg).Msg("event queue full, dropping")
	}
}

func (r *Runtime) eventLoop() {
	for {
		select {
		case <-r.ctx.Done():
			return
		case msg := <-r.events:
			if msg.session != r.session.Load() {
				continue
			}
			r.dispatchMu.Lock()
			if a := r.active; a != nil {
				a.callOnEvent(r, msg.event, msg.arg, msg.family)
			}
			r.dispatchMu.Unlock()
		case expr := <-r.injectCh:
			r.injectLocked(expr)
		case fn := <-r.hotkeyCh:
			r.dispatchMu.Lock()
			fn()
			r.dispatchMu.Unlock()
		}
	}
}

// injectLocked 对活动脚本解释器执行表达式注入 (调用方需持有 dispatchMu)
func (r *Runtime) injectLocked(expr string) {
	if a := r.active; a != nil {
		if err := a.callEval(expr); err != nil {
			r.log.Warn().Str("expr", expr).Err(err).Msg("remote inject failed")
		}
	}
}

// hotkeyEntry 是一条热键注册: 回调 + 注册来源
type hotkeyEntry struct {
	fn     func()
	source logSource
}

// RegisterHotkey 注册一个系统热键 (修饰键 + 虚拟键码), 按下时调用 fn
// 例如 RegisterHotkey(MOD_ALT, VK_UP, fn) 注册 Alt+Up
// 热键由脚本激活时注册, 脚本停用时自动注销
func (r *Runtime) RegisterHotkey(mods Modifier, key KeyCode, fn func()) error {
	return r.registerHotkey(logSource{}, mods, key, fn)
}

// registerHotkey 记录注册来源的热键注册, 供脚本解释器绑定版本调用
func (r *Runtime) registerHotkey(src logSource, mods Modifier, key KeyCode, fn func()) error {
	if mods == 0 {
		return errors.New("mhub: hotkey requires at least one modifier")
	}
	if key == 0 {
		return errors.New("mhub: hotkey key is 0")
	}
	if fn == nil {
		return errors.New("mhub: hotkey has nil callback")
	}

	r.hotkeyMu.Lock()
	if r.hotkeyCh == nil {
		r.hotkeyMu.Unlock()
		return errors.New("mhub: hotkey pump not started")
	}
	// 等待消息泵窗口就绪, 避免 hwnd=0 注册导致消息丢失
	ready := r.hotkeyReady
	r.hotkeyMu.Unlock()
	select {
	case <-ready:
	case <-r.ctx.Done():
		return errors.New("mhub: runtime closed")
	}
	// 窗口创建失败时 hwnd 仍为 0
	if r.hotkeyHWND == 0 {
		return errors.New("mhub: hotkey pump unavailable")
	}

	r.hotkeyMu.Lock()
	r.hotkeySeq++
	id := r.hotkeySeq
	r.hotkeys[id] = hotkeyEntry{fn: fn, source: src}
	r.hotkeyMu.Unlock()

	req := hotkeyMsg{reg: true, id: id, mods: hotkeyMods(mods), vk: uint16(key), done: make(chan error, 1)}
	select {
	case r.hotkeyRegCh <- req:
	case <-r.ctx.Done():
		return errors.New("mhub: runtime closed")
	}
	select {
	case err := <-req.done:
		if err != nil {
			r.hotkeyMu.Lock()
			delete(r.hotkeys, id)
			r.hotkeyMu.Unlock()
			return fmt.Errorf("mhub: register hotkey: %w", err)
		}
	case <-time.After(hotkeyPumpTimeout):
		r.hotkeyMu.Lock()
		delete(r.hotkeys, id)
		r.hotkeyMu.Unlock()
		return errors.New("mhub: register hotkey: pump not responding")
	}
	return nil
}

// removeHotkeysBySource 注销指定来源注册的全部热键 (脚本停用时清理)
func (r *Runtime) removeHotkeysBySource(src logSource) {
	r.hotkeyMu.Lock()
	var toUnreg []int
	for id, entry := range r.hotkeys {
		if entry.source == src {
			toUnreg = append(toUnreg, id)
			delete(r.hotkeys, id)
		}
	}
	r.hotkeyMu.Unlock()
	for _, id := range toUnreg {
		req := hotkeyMsg{reg: false, id: id, done: make(chan error, 1)}
		select {
		case r.hotkeyRegCh <- req:
			select {
			case <-req.done:
			case <-time.After(hotkeyPumpTimeout):
			}
		case <-r.ctx.Done():
			return
		}
	}
}

// closeHotkeys 注销全部热键并停止消息泵
func (r *Runtime) closeHotkeys() {
	r.hotkeyMu.Lock()
	ids := make([]int, 0, len(r.hotkeys))
	for id := range r.hotkeys {
		ids = append(ids, id)
	}
	r.hotkeys = map[int]hotkeyEntry{}
	r.hotkeyMu.Unlock()
	for _, id := range ids {
		req := hotkeyMsg{reg: false, id: id, done: make(chan error, 1)}
		select {
		case r.hotkeyRegCh <- req:
			select {
			case <-req.done:
			case <-time.After(hotkeyPumpTimeout):
			}
		default:
		}
	}
}

// InjectState 以 "key = value" 形式注入状态到活动脚本
func (r *Runtime) InjectState(key string, value any) error {
	expr, err := stateAssignExpr(key, value)
	if err != nil {
		return err
	}
	return r.InjectExpr(expr)
}

// InjectExpr 注入任意表达式到活动脚本解释器 (异步, 事件循环串行执行)
func (r *Runtime) InjectExpr(expr string) error {
	if expr == "" {
		return fmt.Errorf("mhub: empty inject expr")
	}
	select {
	case r.injectCh <- expr:
		return nil
	default:
		return fmt.Errorf("mhub: inject queue full")
	}
}

// stateAssignExpr 把 key/value 转成 "key = <literal>" 赋值表达式
func stateAssignExpr(key string, value any) (string, error) {
	if !isIdentifier(key) {
		return "", fmt.Errorf("mhub: invalid state key %q", key)
	}
	var lit string
	switch v := value.(type) {
	case float64:
		lit = strconv.FormatFloat(v, 'g', -1, 64)
	case float32:
		lit = strconv.FormatFloat(float64(v), 'g', -1, 32)
	case int:
		lit = strconv.Itoa(v)
	case int64:
		lit = strconv.FormatInt(v, 10)
	case bool:
		lit = strconv.FormatBool(v)
	case string:
		lit = strconv.Quote(v)
	case nil:
		lit = "nil"
	default:
		return "", fmt.Errorf("mhub: unsupported state value type %T", value)
	}
	return key + " = " + lit, nil
}

// isIdentifier 判断字符串是否为合法 Go 标识符
func isIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if r != '_' && !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') {
				return false
			}
			continue
		}
		if r != '_' && !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func (r *Runtime) focusLoop() {
	ticker := time.NewTicker(r.opts.FocusInterval)
	defer ticker.Stop()
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			r.checkFocus()
		}
	}
}

func (r *Runtime) checkFocus() {
	process, title, err := r.focus.Foreground()
	if err != nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	target := r.selectScript(process, title)
	if target == r.activeName {
		return
	}
	r.log.Info().Str("process", process).Str("title", title).Str("script", target).Msg("focus changed")
	r.switchToLocked(target)
}

// selectScript 选择活动脚本: 绑定命中优先 (按文件顺序),
// 其次 Enabled 兜底; 都不满足返回空字符串
func (r *Runtime) selectScript(process, title string) string {
	for _, name := range r.scriptOrder {
		if r.scripts[name].meta.matches(process, title) {
			return name
		}
	}
	for _, name := range r.scriptOrder {
		if r.scripts[name].meta.Enabled {
			return name
		}
	}
	return ""
}

// stopScriptLocked 停用当前脚本: 作废旧会话、派发 PROFILE_DEACTIVATED、调用 Close
// 调用方需持有 r.mu
func (r *Runtime) stopScriptLocked() {
	r.session.Add(1)
	r.drainEvents()
	r.dispatchMu.Lock()
	old := r.active
	r.active = nil
	r.activeName = ""
	r.pollMu.Lock()
	for i := range r.lockPrev {
		r.lockPrev[i] = r.keys.Down(lockKeyOrder[i])
	}
	r.pollMu.Unlock()
	if old != nil {
		r.removeMacrosBySource(logSource{kind: "_script", name: old.name})
		r.removeHotkeysBySource(logSource{kind: "_script", name: old.name})
		old.callOnEvent(r, EVENT_PROFILE_DEACTIVATED, 0, "")
		old.callClose(r)
	}
	r.dispatchMu.Unlock()
}

func (r *Runtime) drainEvents() {
	for {
		select {
		case <-r.events:
		default:
			return
		}
	}
}

// switchToLocked 切换到指定脚本; name 为空表示停用调用方需持有 r.mu
func (r *Runtime) switchToLocked(name string) {
	if name == r.activeName {
		return
	}
	r.stopScriptLocked()
	r.activateLocked(name)
}

// activateLocked 激活脚本: Init() 后派发 PROFILE_ACTIVATED 调用方需持有 r.mu
func (r *Runtime) activateLocked(name string) {
	r.dispatchMu.Lock()
	r.activeName = name
	r.active = r.scripts[name]
	next := r.active
	if next != nil {
		if err := next.callInit(); err != nil {
			r.log.Error().Str("script", next.name).Err(err).Msg("script Init failed")
		}
		next.callOnEvent(r, EVENT_PROFILE_ACTIVATED, 0, "")
	}
	r.dispatchMu.Unlock()
}

// logf 保留给 printf 风格的扩展/加载器回调 (ExtensionFactory 与 LoaderFactory 的签名约束)
func (r *Runtime) logf(format string, args ...any) {
	r.log.Info().Msgf(format, args...)
}

// ZeroLog 返回运行时的 zerolog.Logger, 方便宿主程序与脚本共享同一份日志输出
func (r *Runtime) ZeroLog() *zerolog.Logger {
	return &r.log
}
