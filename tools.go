package mhub

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

// Sleep 阻塞当前 goroutine 指定时长 (time.Duration)
// 宏建议使用 SleepCtx 以便热重载/Stop 及时终止
func (r *Runtime) Sleep(d time.Duration) {
	time.Sleep(d)
}

// SleepCtx 等待 ctx 或指定时长, 返回 false 表示被取消
func (r *Runtime) SleepCtx(ctx context.Context, d time.Duration) bool {
	if ctx == nil {
		ctx = context.Background()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// GetRunningTime 返回运行时已运行毫秒数
func (r *Runtime) GetRunningTime() int64 {
	return time.Since(r.startedAt).Milliseconds()
}

// GetDate 返回格式化日期/时间, 镜像 Lua os.date (strftime 格式)
// 默认格式为 dd-mm-yyyy; "*t" 表格模式不支持, 返回空字符串
func (r *Runtime) GetDate(format ...string) string {
	f := "%d-%m-%Y"
	if len(format) > 0 && format[0] != "" {
		f = format[0]
	}
	if f == "*t" {
		r.log.Debug().Str("format", f).Msg("GetDate table mode is not supported")
		return ""
	}
	return strftime(time.Now(), f)
}

func strftime(t time.Time, format string) string {
	repl := map[string]string{
		"%Y": t.Format("2006"),
		"%y": t.Format("06"),
		"%m": t.Format("01"),
		"%d": t.Format("02"),
		"%H": t.Format("15"),
		"%M": t.Format("04"),
		"%S": t.Format("05"),
		"%A": t.Format("Monday"),
		"%a": t.Format("Mon"),
		"%B": t.Format("January"),
		"%b": t.Format("Jan"),
		"%p": t.Format("PM"),
		"%j": fmt.Sprintf("%03d", t.YearDay()),
		"%z": t.Format("-0700"),
		"%Z": t.Format("MST"),
		"%%": "%",
	}
	var b strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] == '%' && i+1 < len(format) {
			if v, ok := repl[format[i:i+2]]; ok {
				b.WriteString(v)
				i++
				continue
			}
		}
		b.WriteByte(format[i])
	}
	return b.String()
}

// OutputLogMessage 以 printf 风格写日志 (无自动换行)
func (r *Runtime) OutputLogMessage(format string, args ...any) error {
	return r.logFromSource(logSource{}, zerolog.InfoLevel, format, args...)
}

// OutputDebugMessage 以 printf 风格写调试日志, 仅 Debug 模式输出
func (r *Runtime) OutputDebugMessage(format string, args ...any) error {
	return r.logFromSource(logSource{}, zerolog.DebugLevel, format, args...)
}

// logFromSource 写日志, src 非空时附带来源字段 (脚本 _script, 宏 _macro),
// 用于区分脚本/宏与程序自身日志
// 宏 goroutine 内优先使用宏的注册来源, 回退到解释器绑定来源
func (r *Runtime) logFromSource(src logSource, level zerolog.Level, format string, args ...any) error {
	if cur, ok := r.currentMacroSource(); ok {
		src = cur
	}
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	if src.kind != "" {
		l := r.log.With().Str(src.kind, src.name).Logger()
		l.WithLevel(level).Msg(msg)
		return nil
	}
	r.log.WithLevel(level).Msg(msg)
	return nil
}

// ClearLog 清空日志输出; 输出目标未实现 Clear 接口时为 no-op
func (r *Runtime) ClearLog() {
	// zerolog 无清除语义, 保持 no-op
}

// GetMKeyState 返回软件内存态 M 键状态 (1..3, family 参数保留兼容)
func (r *Runtime) GetMKeyState(family ...string) int {
	return int(r.mKey.Load())
}

// SetMKeyState 设置软件内存态 M 键状态 (family 参数保留兼容)
func (r *Runtime) SetMKeyState(mkey int, family ...string) {
	r.mKey.Store(int32(mkey))
}
