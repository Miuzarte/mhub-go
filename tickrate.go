package mhub

import (
	"fmt"
	"time"
)

// GetTickrate 返回当前标准鼠标按钮轮询频率 (Hz)
// 脚本/宏可用它计算 sleep: 例如 r.Sleep(time.Second / time.Duration(r.GetTickrate()))
func (r *Runtime) GetTickrate() int {
	return int(r.tickrate.Load())
}

// SetTickrate 动态调整轮询频率 (1..2000 Hz)
// 轮询循环会在下一个 tick 使用新频率
func (r *Runtime) SetTickrate(hz int) error {
	if hz < 1 || hz > 2000 {
		return fmt.Errorf("mhub: tickrate %d out of range (1..2000)", hz)
	}
	r.tickrate.Store(int64(hz))
	r.opts.PollInterval = time.Second / time.Duration(hz)
	return nil
}

// currentPollInterval 返回按当前 tickrate 计算的下次轮询间隔
func (r *Runtime) currentPollInterval() time.Duration {
	hz := r.tickrate.Load()
	if hz < 1 {
		hz = 250
	}
	return time.Second / time.Duration(hz)
}
