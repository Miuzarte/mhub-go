package mhub

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// fsnotifyWatcher 是 fsnotify.Watcher 的薄包装, 便于测试
type fsnotifyWatcher struct {
	*fsnotify.Watcher
}

// Reload 全量重建: 重新读取配置、加载宏与所有脚本, 停用旧脚本/宏后切换
// 任何加载失败都会中止且不改动当前运行状态
func (r *Runtime) Reload() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.reloadLocked()
}

func (r *Runtime) reloadLocked() error {
	cfg, err := loadConfigFile(r.cfgPath)
	if err != nil {
		return err
	}
	if cfg.Tickrate > 0 {
		_ = r.SetTickrate(cfg.Tickrate)
	}

	loader := r.newLoader(r.logf)

	// 暂存宏注册表: LoadMacro 内部调用 RegisterMacro 写 r.macros
	r.macrosMu.Lock()
	oldMacros := r.macros
	r.macros = make(map[string]macroEntry)
	r.macrosMu.Unlock()
	restoreMacros := func() {
		r.macrosMu.Lock()
		r.macros = oldMacros
		r.macrosMu.Unlock()
	}

	macroFiles, err := listGoFiles(r.macrosDir)
	if err != nil {
		restoreMacros()
		loader.Close()
		return fmt.Errorf("list macros: %w", err)
	}
	for _, f := range macroFiles {
		if err := loader.LoadMacro(f, r); err != nil {
			restoreMacros()
			loader.Close()
			return fmt.Errorf("macro %s: %w", filepath.Base(f), err)
		}
	}

	scriptFiles, err := listGoFiles(r.scriptsDir)
	if err != nil {
		restoreMacros()
		loader.Close()
		return fmt.Errorf("list scripts: %w", err)
	}
	scripts := make(map[string]*ScriptInstance, len(scriptFiles))
	scriptOrder := make([]string, 0, len(scriptFiles))
	for _, f := range scriptFiles {
		si, err := loader.LoadScript(f, r)
		if err != nil {
			restoreMacros()
			loader.Close()
			return fmt.Errorf("script %s: %w", filepath.Base(f), err)
		}
		scripts[si.name] = si
		scriptOrder = append(scriptOrder, si.name)
	}

	// 全部加载成功: 替换运行时状态
	r.stopAllMacros()
	r.stopScriptLocked()
	r.scripts = scripts
	r.scriptOrder = scriptOrder
	r.macroFiles = macroFiles
	r.loader.Close()
	r.loader = loader

	process, title, _ := r.focus.Foreground()
	target := r.selectScript(process, title)
	r.log.Info().
		Int("scripts", len(scripts)).
		Int("macros", len(macroFiles)).
		Str("active", target).
		Msg("reloaded")
	r.activateLocked(target)
	return nil
}

func listGoFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		files = append(files, filepath.Join(dir, name))
	}
	sort.Strings(files)
	return files, nil
}

// startWatcher 同步创建 fsnotify 监视器并注册 scripts/、macros/ 与配置文件
// 所在目录, 确保 New 返回前监视已生效
func (r *Runtime) startWatcher() error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	r.watcherMu.Lock()
	r.watcher = &fsnotifyWatcher{Watcher: w}
	r.watcherMu.Unlock()

	dirs := []string{r.scriptsDir, r.macrosDir, filepath.Dir(r.cfgPath)}
	seen := map[string]bool{}
	for _, dir := range dirs {
		key := strings.ToLower(filepath.Clean(dir))
		if seen[key] {
			continue
		}
		seen[key] = true
		if err := w.Add(dir); err != nil {
			w.Close()
			r.watcherMu.Lock()
			r.watcher = nil
			r.watcherMu.Unlock()
			return fmt.Errorf("add %s: %w", dir, err)
		}
	}
	return nil
}

// watchLoop 处理文件事件: scripts/macros 下或配置文件本身的变更
// 防抖后自动 Reload
func (r *Runtime) watchLoop() {
	r.watcherMu.Lock()
	w := r.watcher
	r.watcherMu.Unlock()
	if w == nil {
		return
	}
	defer w.Close()

	var timer *time.Timer
	var timerC <-chan time.Time
	for {
		select {
		case <-r.ctx.Done():
			return
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			if ev.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			if !r.isWatchedPath(ev.Name) {
				continue
			}
			r.log.Debug().Str("file", ev.Name).Str("op", ev.Op.String()).Msg("watcher event")
			if timer == nil {
				timer = time.NewTimer(r.opts.Debounce)
				timerC = timer.C
			} else {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(r.opts.Debounce)
			}
		case <-timerC:
			timerC = nil
			timer = nil
			go func() {
				if err := r.Reload(); err != nil {
					r.log.Error().Err(err).Msg("reload failed")
				}
			}()
		case err, ok := <-w.Errors:
			if !ok {
				return
			}
			r.log.Error().Err(err).Msg("watcher error")
		}
	}
}

// isWatchedPath 判断事件路径是否属于 scripts/、macros/ 或配置文件
func (r *Runtime) isWatchedPath(name string) bool {
	if pathEqualFold(name, r.cfgPath) {
		return true
	}
	return pathInDir(name, r.scriptsDir) || pathInDir(name, r.macrosDir)
}

func pathEqualFold(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func pathInDir(p, dir string) bool {
	p = filepath.Clean(p)
	dir = filepath.Clean(dir)
	if pathEqualFold(p, dir) {
		return false // 目录本身的事件不算内容变更
	}
	rel, err := filepath.Rel(dir, p)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}
	return true
}
