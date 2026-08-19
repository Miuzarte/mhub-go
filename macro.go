package mhub

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	// ErrMacroNotFound 表示宏未注册
	ErrMacroNotFound = errors.New("mhub: macro not found")
	// ErrMacroExists 表示宏名已注册
	ErrMacroExists = errors.New("mhub: macro already registered")
)

type macroRun struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// logSource 是日志来源标记: kind 为字段名 (_script/_macro), name 为来源名
type logSource struct {
	kind string
	name string
}

// macroEntry 是一条宏注册: 函数体 + 注册来源
type macroEntry struct {
	fn     func(context.Context)
	source logSource
}

// RegisterMacro 注册一个宏同名宏同时只允许一个实例运行;
// 重复注册返回 ErrMacroExists
func (r *Runtime) RegisterMacro(name string, fn func(ctx context.Context)) error {
	return r.registerMacro(logSource{}, name, fn)
}

// registerMacro 记录注册来源的宏注册, 供脚本/宏解释器绑定版本调用
func (r *Runtime) registerMacro(src logSource, name string, fn func(ctx context.Context)) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("mhub: macro name is empty")
	}
	if fn == nil {
		return fmt.Errorf("mhub: macro %q has nil body", name)
	}
	r.macrosMu.Lock()
	defer r.macrosMu.Unlock()
	if _, ok := r.macros[name]; ok {
		return fmt.Errorf("%w: %q", ErrMacroExists, name)
	}
	r.macros[name] = macroEntry{fn: fn, source: src}
	return nil
}

// StartMacro 启动宏; 已在运行时幂等返回 nil
func (r *Runtime) StartMacro(name string) error {
	r.macrosMu.Lock()
	entry, ok := r.macros[name]
	if !ok {
		r.macrosMu.Unlock()
		return fmt.Errorf("%w: %q", ErrMacroNotFound, name)
	}
	if _, running := r.running[name]; running {
		r.macrosMu.Unlock()
		return nil
	}
	ctx, cancel := context.WithCancel(r.ctx)
	run := &macroRun{cancel: cancel, done: make(chan struct{})}
	r.running[name] = run
	r.macrosMu.Unlock()

	go func() {
		gid := currentGID()
		r.setMacroSource(gid, entry.source)
		defer r.clearMacroSource(gid)
		defer func() {
			if rec := recover(); rec != nil {
				r.log.Error().Str("macro", name).Any("panic", rec).Msg("macro panicked")
			}
			r.macrosMu.Lock()
			if r.running[name] == run {
				delete(r.running, name)
			}
			r.macrosMu.Unlock()
			close(run.done)
		}()
		entry.fn(ctx)
	}()
	return nil
}

// StopMacro 通过 context 取消停止宏; 未运行时幂等返回 nil
// 取消是异步的: 宏作者应监听 ctx.Done() 及时退出
func (r *Runtime) StopMacro(name string) error {
	r.macrosMu.Lock()
	run, ok := r.running[name]
	r.macrosMu.Unlock()
	if !ok {
		return nil
	}
	run.cancel()
	return nil
}

// ToggleMacro 在运行/停止之间切换
func (r *Runtime) ToggleMacro(name string) error {
	r.macrosMu.Lock()
	_, running := r.running[name]
	r.macrosMu.Unlock()
	if running {
		return r.StopMacro(name)
	}
	return r.StartMacro(name)
}

// IsMacroRunning 返回宏当前是否在运行
func (r *Runtime) IsMacroRunning(name string) bool {
	r.macrosMu.Lock()
	defer r.macrosMu.Unlock()
	_, ok := r.running[name]
	return ok
}

// setMacroSource 记录 goroutine 正在执行的宏的注册来源
func (r *Runtime) setMacroSource(gid uint64, src logSource) {
	r.macroSrcMu.Lock()
	defer r.macroSrcMu.Unlock()
	r.macroSrc[gid] = src
}

// clearMacroSource 清除 goroutine 的宏来源
func (r *Runtime) clearMacroSource(gid uint64) {
	r.macroSrcMu.Lock()
	defer r.macroSrcMu.Unlock()
	delete(r.macroSrc, gid)
}

// currentMacroSource 返回当前 goroutine 正在执行的宏的注册来源
func (r *Runtime) currentMacroSource() (logSource, bool) {
	gid := currentGID()
	r.macroSrcMu.Lock()
	defer r.macroSrcMu.Unlock()
	src, ok := r.macroSrc[gid]
	return src, ok
}

// removeMacrosBySource 停止并回收指定来源注册的宏
// (脚本停用时清理脚本在 Init/OnEvent 里注册的宏, 避免污染 Runtime)
func (r *Runtime) removeMacrosBySource(src logSource) {
	r.macrosMu.Lock()
	var toStop []string
	for name, entry := range r.macros {
		if entry.source == src {
			toStop = append(toStop, name)
			delete(r.macros, name)
		}
	}
	r.macrosMu.Unlock()
	for _, name := range toStop {
		_ = r.StopMacro(name)
	}
}

// stopAllMacros 取消所有宏并等待 (带超时) 旧 goroutine 退出
func (r *Runtime) stopAllMacros() {
	r.macrosMu.Lock()
	runs := r.running
	r.running = make(map[string]*macroRun)
	r.macrosMu.Unlock()
	if len(runs) == 0 {
		return
	}
	for _, run := range runs {
		run.cancel()
	}
	deadline := time.Now().Add(r.opts.MacroStopTimeout)
	for _, run := range runs {
		wait := time.Until(deadline)
		if wait <= 0 {
			r.log.Warn().Msg("reload: macro goroutines still running after timeout")
			break
		}
		select {
		case <-run.done:
		case <-time.After(wait):
		}
	}
}
