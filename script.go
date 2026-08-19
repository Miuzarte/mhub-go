package mhub

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/traefik/yaegi/interp"
)

var (
	errorType      = reflect.TypeFor[error]()
	scriptMetaType = reflect.TypeFor[ScriptMeta]()
	eventType      = reflect.TypeFor[Event]()
	familyType     = reflect.TypeFor[Family]()
)

// ScriptMeta 脚本声明的绑定信息
//
// 脚本在自己的 Script 结构体里嵌入 ScriptMeta, 只重写需要修改的字段,
// 其余保持零值默认 (Enabled=false, ProcessNames/WindowTitles 为空) :
//
//	type Script struct {
//		ScriptMeta
//		// 其他字段...
//	}
//
//	func NewScript() *Script {
//		s := &Script{}
//		s.ProcessNames = []string{"RainbowSix.exe"}
//		return s
//	}
type ScriptMeta struct {
	// Enabled 在无前台绑定命中时也启用
	Enabled bool
	// ProcessNames 前台进程名 (精确匹配, 大小写不敏感)
	ProcessNames []string
	// WindowTitles 前台窗口标题 (子串匹配, 大小写不敏感)
	WindowTitles []string
}

func (m *ScriptMeta) matches(process, title string) bool {
	for _, p := range m.ProcessNames {
		if p != "" && strings.EqualFold(strings.TrimSpace(p), process) {
			return true
		}
	}
	for _, t := range m.WindowTitles {
		if t != "" && title != "" && strings.Contains(strings.ToLower(title), strings.ToLower(t)) {
			return true
		}
	}
	return false
}

// ScriptInstance 包装一个加载后的脚本: 解释器 + 解释器内保留的实例变量
type ScriptInstance struct {
	i        *interp.Interpreter
	name     string
	hasClose bool
	meta     ScriptMeta
}

func (s *ScriptInstance) validate() error {
	init, err := s.i.Eval(interpScriptVar + ".Init")
	if err != nil {
		return fmt.Errorf("script is missing Init() error")
	}
	t := init.Type()
	if t.NumIn() != 0 {
		return fmt.Errorf("invalid Init signature, want Init() error, got %v", t)
	}
	if t.NumOut() > 1 || (t.NumOut() == 1 && !t.Out(0).Implements(errorType)) {
		return fmt.Errorf("invalid Init return, want error or nothing, got %v", t)
	}
	onEvent, err := s.i.Eval(interpScriptVar + ".OnEvent")
	if err != nil {
		return fmt.Errorf("script is missing OnEvent(event Event, arg int, family Family)")
	}
	ot := onEvent.Type()
	if ot.NumIn() != 3 || ot.In(0) != eventType || ot.In(1).Kind() != reflect.Int || ot.In(2) != familyType {
		return fmt.Errorf("invalid OnEvent signature, want OnEvent(event Event, arg int, family Family), got %v", ot)
	}
	if close, err := s.i.Eval(interpScriptVar + ".Close"); err == nil {
		ct := close.Type()
		if ct.NumIn() != 0 || ct.NumOut() > 1 || (ct.NumOut() == 1 && !ct.Out(0).Implements(errorType)) {
			return fmt.Errorf("Close signature must be Close() or Close() error, got %v", ct)
		}
		s.hasClose = true
	}
	return nil
}

// readMeta 从解释实例里按类型找出嵌入的 ScriptMeta 并读回,
// 脚本未嵌入时保持零值默认, 不报错
func (s *ScriptInstance) readMeta() {
	v, err := s.i.Eval(interpScriptVar)
	if err != nil {
		return
	}
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	for _, f := range v.Fields() {
		if f.Type() != scriptMetaType {
			continue
		}
		if m, ok := f.Interface().(ScriptMeta); ok {
			s.meta = m
		}
		return
	}
}

func (s *ScriptInstance) callInit() error {
	if err := callScriptInit(s.i); err != nil {
		return fmt.Errorf("script %s Init: %w", s.name, err)
	}
	return nil
}

func (s *ScriptInstance) callOnEvent(r *Runtime, event Event, arg int, family Family) {
	if err := callScriptOnEvent(s.i, event, arg, family); err != nil {
		r.log.Error().
			Str("script", s.name).
			Str("event", string(event)).
			Int("arg", arg).
			Str("family", string(family)).
			Err(err).
			Msg("script OnEvent failed")
	}
}

func (s *ScriptInstance) callClose(r *Runtime) {
	if !s.hasClose {
		return
	}
	if err := callScriptClose(s.i); err != nil {
		r.log.Error().Str("script", s.name).Err(err).Msg("script Close failed")
	}
}

// callEval 在脚本解释器内执行表达式 (远程状态注入用)
func (s *ScriptInstance) callEval(expr string) error {
	_, err := s.i.Eval(expr)
	return err
}
