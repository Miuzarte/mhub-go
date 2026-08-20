package mhub

import (
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
)

// 解释器内部的保留全局变量名 (避免与脚本作者变量冲突)
const (
	interpScriptVar = "__mhub_script"
)

// yaegiLoader 用 Yaegi 解释执行 .go 源码
// 允许导入: 标准库 (interp.Symbols) + mhub 运行时 (Symbols) + zerolog
type yaegiLoader struct {
	interps []*interp.Interpreter
	logf    func(format string, args ...any)
}

func newYaegiLoader(logf func(format string, args ...any)) *yaegiLoader {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	return &yaegiLoader{logf: logf}
}

// newInterp 创建解释器并注入 mhub 运行时符号
// logKey/logName 非空时, 解释器内的日志 API (OutputLogMessage/OutputDebugMessage/ZeroLog)
// 会带上来源字段 (脚本 _script, 宏 _macro), 与程序自身日志区分
func (l *yaegiLoader) newInterp(r *Runtime, logKey, logName string) *interp.Interpreter {
	// Yaegi 在解释代码 panic 时会向 stderr 打印一行定位信息 (即使被 recover),
	// 把它路由到运行时日志输出, 避免脚本/宏的错误裸刷 stderr
	i := interp.New(interp.Options{Stderr: r.opts.LogOutput})
	_ = i.Use(stdlib.Symbols)
	syms := make(map[string]map[string]reflect.Value, len(Symbols))
	for k, v := range Symbols {
		m := make(map[string]reflect.Value, len(v))
		maps.Copy(m, v)
		syms[k] = m
	}
	if logKey != "" && logName != "" {
		l.bindSourceSymbols(r, syms, logKey, logName)
	}
	_ = i.Use(syms)
	l.interps = append(l.interps, i)
	return i
}

// bindSourceSymbols 把解释器内的日志/宏注册 API 绑定到来源 (脚本/宏),
// 让脚本/宏调用的日志带上 _script/_macro 字段, 并记录宏的注册来源
func (l *yaegiLoader) bindSourceSymbols(r *Runtime, syms map[string]map[string]reflect.Value, key, name string) {
	src := logSource{kind: key, name: name}
	pkg := syms["github.com/Miuzarte/mhub-go/mhub"]
	pkg["OutputLogMessage"] = reflect.ValueOf(func(format string, args ...any) error {
		return r.logFromSource(src, zerolog.InfoLevel, format, args...)
	})
	pkg["OutputDebugMessage"] = reflect.ValueOf(func(format string, args ...any) error {
		return r.logFromSource(src, zerolog.DebugLevel, format, args...)
	})
	pkg["ZeroLog"] = reflect.ValueOf(func() *zerolog.Logger {
		l := r.log.With().Str(key, name).Logger()
		return &l
	})
	pkg["RegisterMacro"] = reflect.ValueOf(func(macroName string, fn func(context.Context)) error {
		regSrc := src
		if key == "_macro" {
			// 宏文件的注册来源按注册宏名标记, 同一文件多个宏可区分
			regSrc = logSource{kind: key, name: macroName}
		}
		return r.registerMacro(regSrc, macroName, fn)
	})
	pkg["RegisterHotkey"] = reflect.ValueOf(func(mods Modifier, key KeyCode, fn func()) error {
		return r.registerHotkey(src, mods, key, fn)
	})
}

// checkImports 校验源码只导入标准库与 mhub 运行时
func (l *yaegiLoader) checkImports(name, src string) error {
	f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
	if err != nil {
		return fmt.Errorf("parse imports: %w", err)
	}
	for _, imp := range f.Imports {
		p := strings.Trim(imp.Path.Value, `"`)
		if p == "github.com/Miuzarte/mhub-go" {
			continue
		}
		if p == "github.com/rs/zerolog" {
			continue
		}
		// stdlib.Symbols 的键是 "importPath/packageName", 包名可能与
		// 路径最后一段不同 (如 math/rand/v2 → math/rand/v2/rand), 前缀匹配
		prefix := p + "/"
		allowed := false
		for k := range stdlib.Symbols {
			if strings.HasPrefix(k, prefix) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("import %q is not allowed (stdlib + github.com/Miuzarte/mhub-go + github.com/rs/zerolog only)", p)
		}
	}
	return nil
}

// LoadScript 加载脚本文件: 要求导出 func NewScript() *Script,
// Script 实现 Init/OnEvent (可选 Close)
func (l *yaegiLoader) LoadScript(path string, r *Runtime) (*ScriptInstance, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	name := filepath.Base(path)
	if err := l.checkImports(name, string(src)); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	i := l.newInterp(r, "_script", strings.TrimSuffix(name, filepath.Ext(name)))
	if _, err := i.Eval(string(src)); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if _, err := i.Eval(`var ` + interpScriptVar + ` = NewScript()`); err != nil {
		return nil, fmt.Errorf("%s: NewScript: %w", name, err)
	}
	si := &ScriptInstance{
		i:    i,
		name: strings.TrimSuffix(name, filepath.Ext(name)),
	}
	if err := si.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	si.readMeta()
	return si, nil
}

// LoadMacro 加载宏文件: 要求导出 func Init() (可返回 error),
// 内部通过 RegisterMacro 注册一个或多个宏
func (l *yaegiLoader) LoadMacro(path string, r *Runtime) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	name := filepath.Base(path)
	if err := l.checkImports(name, string(src)); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	i := l.newInterp(r, "_macro", strings.TrimSuffix(name, filepath.Ext(name)))
	if _, err := i.Eval(string(src)); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	fn, err := i.Eval("Init")
	if err != nil {
		return fmt.Errorf("%s: Init: %w", name, err)
	}
	t := fn.Type()
	if t.Kind() != reflect.Func {
		return fmt.Errorf("%s: Init must be func(), got %v", name, t)
	}
	if t.NumIn() != 0 {
		return fmt.Errorf("%s: Init signature must be Init(), got %v", name, t)
	}
	if t.NumOut() > 1 || (t.NumOut() == 1 && !t.Out(0).Implements(errorType)) {
		return fmt.Errorf("%s: Init must return error or nothing, got %v", name, t)
	}
	res, err := i.Eval("Init()")
	if err != nil {
		return fmt.Errorf("%s: Init: %w", name, err)
	}
	if res.IsValid() && res.Kind() == reflect.Interface && !res.IsNil() {
		if err, ok := res.Interface().(error); ok {
			return fmt.Errorf("%s: Init: %w", name, err)
		}
	}
	return nil
}

func (l *yaegiLoader) Close() error {
	l.interps = nil
	return nil
}

// 以下是脚本实例在解释器内部的调用辅助

func callScriptInit(i *interp.Interpreter) error {
	res, err := i.Eval(interpScriptVar + ".Init()")
	if err != nil {
		return err
	}
	if res.IsValid() && res.Kind() == reflect.Interface && !res.IsNil() {
		if err, ok := res.Interface().(error); ok {
			return err
		}
	}
	return nil
}

func callScriptOnEvent(i *interp.Interpreter, event Event, arg int, family Family) error {
	src := interpScriptVar + ".OnEvent(" +
		strconv.Quote(string(event)) + ", " + strconv.Itoa(arg) + ", " + strconv.Quote(string(family)) + ")"
	_, err := i.Eval(src)
	return err
}

func callScriptClose(i *interp.Interpreter) error {
	_, err := i.Eval(interpScriptVar + ".Close()")
	return err
}
