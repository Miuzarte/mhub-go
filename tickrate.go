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

// SetTickrate 动态调整轮询频率 (>= minTickrate, 无上限)
// 轮询循环会在下一个 tick 使用新频率; 调高会缩短边沿检测窗口, 代价是 CPU
func (r *Runtime) SetTickrate(hz int) error {
	if hz < minTickrate {
		return fmt.Errorf("mhub: tickrate %d below minimum %d", hz, minTickrate)
	}
	r.tickrate.Store(int64(hz))
	r.opts.PollInterval = time.Second / time.Duration(hz)
	return nil
}

// currentPollInterval 返回按当前 tickrate 计算的下次轮询间隔
func (r *Runtime) currentPollInterval() time.Duration {
	hz := r.tickrate.Load()
	if hz < 1 {
		hz = defaultTickrate
	}
	return time.Second / time.Duration(hz)
}
