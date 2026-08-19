package mhub

// 以下函数在 G HUB 文档中标注 "not implemented in G HUB",
// v1 按 no-op 镜像签名, 保证脚本可移植

// OutputLCDMessage 镜像 G Hub 的 LCD 输出 (未实现, no-op)
func (r *Runtime) OutputLCDMessage(text string, timeout ...int) error {
	r.log.Debug().Str("text", text).Msg("OutputLCDMessage is not implemented")
	return nil
}

// ClearLCD 镜像 G Hub 的清屏 (未实现, no-op)
func (r *Runtime) ClearLCD() error {
	r.log.Debug().Msg("ClearLCD is not implemented")
	return nil
}

// SetBacklightColor 镜像 G Hub 背光颜色 (未实现, no-op)
func (r *Runtime) SetBacklightColor(red, green, blue int, family ...string) error {
	r.log.Debug().Int("red", red).Int("green", green).Int("blue", blue).Msg("SetBacklightColor is not implemented")
	return nil
}

// SetBacklightBlinking 镜像 G Hub 背光闪烁 (未实现, no-op)
func (r *Runtime) SetBacklightBlinking(red, green, blue int, family ...string) error {
	r.log.Debug().Msg("SetBacklightBlinking is not implemented")
	return nil
}

// SetBacklightTimeout 镜像 G Hub 背光超时 (未实现, no-op)
func (r *Runtime) SetBacklightTimeout(timeout int, family ...string) error {
	r.log.Debug().Msg("SetBacklightTimeout is not implemented")
	return nil
}

// SetMouseDPITable 镜像 G Hub DPI 表 (未实现, no-op)
func (r *Runtime) SetMouseDPITable(values []int, index ...int) error {
	r.log.Debug().Any("values", values).Msg("SetMouseDPITable is not implemented")
	return nil
}

// SetMouseDPITableIndex 镜像 G Hub DPI 表索引 (未实现, no-op)
func (r *Runtime) SetMouseDPITableIndex(index int) error {
	r.log.Debug().Int("index", index).Msg("SetMouseDPITableIndex is not implemented")
	return nil
}

// SetSteeringWheelProperty 镜像方向盘属性 (未实现, no-op)
func (r *Runtime) SetSteeringWheelProperty(device, property string, value any) error {
	r.log.Debug().Str("device", device).Str("property", property).Msg("SetSteeringWheelProperty is not implemented")
	return nil
}

// SetMouseSpeed 镜像 G13 鼠标速度 (未实现, no-op)
func (r *Runtime) SetMouseSpeed(speed int) error {
	r.log.Debug().Msg("SetMouseSpeed is not implemented")
	return nil
}

// GetMouseSpeed 镜像 G13 鼠标速度查询, 返回中性值 128 (未实现)
func (r *Runtime) GetMouseSpeed() int {
	return 128
}

// IncrementMouseSpeed 镜像 G13 鼠标速度增加 (未实现, no-op)
func (r *Runtime) IncrementMouseSpeed(delta ...int) error {
	r.log.Debug().Msg("IncrementMouseSpeed is not implemented")
	return nil
}

// DecrementMouseSpeed 镜像 G13 鼠标速度减少 (未实现, no-op)
func (r *Runtime) DecrementMouseSpeed(delta ...int) error {
	r.log.Debug().Msg("DecrementMouseSpeed is not implemented")
	return nil
}
