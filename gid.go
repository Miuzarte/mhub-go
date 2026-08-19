package mhub

import (
	"runtime"
	"strconv"
)

// currentGID 返回当前 goroutine 的 ID
// Go 未公开 goroutine ID, 从 runtime.Stack 头部解析, 仅用于给宏日志标记来源
func currentGID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	s := string(buf[:n])
	const prefix = "goroutine "
	if len(s) < len(prefix) || s[:len(prefix)] != prefix {
		return 0
	}
	s = s[len(prefix):]
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	id, _ := strconv.ParseUint(s[:i], 10, 64)
	return id
}
