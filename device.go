package mhub

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

// DeviceEvent 是设备扩展上报的按键事件
type DeviceEvent struct {
	// Family 事件族, 一般为 FAMILY_MOUSE
	Family Family
	// Button 逻辑键号: 1..5 为标准鼠标键, 6+ 由扩展定义 (与 G Hub 编号一致)
	Button int
	// Pressed true 表示按下, false 表示抬起
	Pressed bool
}

// DeviceExtension 是鼠标/键盘厂商设备扩展接口, 由扩展包实现并通过
// RegisterExtension 注册; 同一扩展在运行时内只启动一个实例
type DeviceExtension interface {
	// Start 启动后台监听, 返回后应已开始向 Events 投递事件
	// 返回错误时运行时会关闭该扩展; 内部会重试的扩展应返回 nil 并自行处理
	Start(ctx context.Context) error
	// Events 返回按键事件流, 停止时返回的 channel 应结束
	Events() <-chan DeviceEvent
	// ButtonDown 查询逻辑按钮当前是否按下 (供 IsMouseButtonPressed 聚合查询)
	ButtonDown(button int) bool
	// Close 停止监听并释放资源
	Close() error
}

// ExtensionFactory 根据扩展配置创建设备扩展
// settings 是 Options.DeviceExtensionSettings[name] 的原始 JSON
type ExtensionFactory func(settings json.RawMessage, logf func(format string, args ...any)) (DeviceExtension, error)

var (
	extMu       sync.RWMutex
	extRegistry = map[string]ExtensionFactory{}
)

// RegisterExtension 注册设备扩展, 重复注册同一名字返回错误
func RegisterExtension(name string, factory ExtensionFactory) error {
	if name == "" {
		return fmt.Errorf("mhub: extension name is empty")
	}
	if factory == nil {
		return fmt.Errorf("mhub: extension %q factory is nil", name)
	}
	extMu.Lock()
	defer extMu.Unlock()
	if _, ok := extRegistry[name]; ok {
		return fmt.Errorf("mhub: extension %q already registered", name)
	}
	extRegistry[name] = factory
	return nil
}

// UnregisterExtension 注销设备扩展 (主要供测试与动态卸载使用)
func UnregisterExtension(name string) {
	extMu.Lock()
	defer extMu.Unlock()
	delete(extRegistry, name)
}

// RegisteredExtensions 返回已注册扩展名 (按名称排序)
func RegisteredExtensions() []string {
	extMu.RLock()
	defer extMu.RUnlock()
	names := make([]string, 0, len(extRegistry))
	for n := range extRegistry {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func registeredFactories() map[string]ExtensionFactory {
	extMu.RLock()
	defer extMu.RUnlock()
	out := make(map[string]ExtensionFactory, len(extRegistry))
	for n, f := range extRegistry {
		out[n] = f
	}
	return out
}

// startDeviceExtensions 启动白名单内的设备扩展 (按名称排序, 保证顺序确定)
func (r *Runtime) startDeviceExtensions() {
	factories := registeredFactories()
	for _, name := range r.enabledExtensionNames(factories) {
		settings := r.opts.DeviceExtensionSettings[name]
		ext, err := factories[name](settings, r.logf)
		if err != nil {
			r.log.Error().Str("extension", name).Err(err).Msg("device extension create failed")
			continue
		}
		if err := ext.Start(r.ctx); err != nil {
			r.log.Error().Str("extension", name).Err(err).Msg("device extension start failed")
			_ = ext.Close()
			continue
		}
		r.devicesMu.Lock()
		if r.ctx.Err() != nil {
			r.devicesMu.Unlock()
			_ = ext.Close()
			return
		}
		r.devices[name] = ext
		r.devicesMu.Unlock()
		go r.deviceEventLoop(name, ext)
		r.log.Info().Str("extension", name).Msg("device extension started")
	}
}

func (r *Runtime) enabledExtensionNames(factories map[string]ExtensionFactory) []string {
	names := make([]string, 0, len(factories))
	if len(r.opts.DeviceExtensions) == 0 {
		for n := range factories {
			names = append(names, n)
		}
	} else {
		for _, n := range r.opts.DeviceExtensions {
			if _, ok := factories[n]; ok {
				names = append(names, n)
			}
		}
	}
	sort.Strings(names)
	return names
}

func (r *Runtime) deviceEventLoop(name string, ext DeviceExtension) {
	ch := ext.Events()
	for {
		select {
		case <-r.ctx.Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			event := EVENT_MOUSE_BUTTON_PRESSED
			if !ev.Pressed {
				event = EVENT_MOUSE_BUTTON_RELEASED
			}
			r.dispatchEvent(event, ev.Button, ev.Family)
		}
	}
}

// isDeviceButtonDown 聚合查询所有已启动扩展 (任一报告按下即视为按下)
func (r *Runtime) isDeviceButtonDown(button int) bool {
	r.devicesMu.Lock()
	defer r.devicesMu.Unlock()
	for _, ext := range r.devices {
		if ext.ButtonDown(button) {
			return true
		}
	}
	return false
}

// closeDeviceExtensions 关闭全部已启动扩展
func (r *Runtime) closeDeviceExtensions() {
	r.devicesMu.Lock()
	exts := r.devices
	r.devices = map[string]DeviceExtension{}
	r.devicesMu.Unlock()
	for name, ext := range exts {
		if err := ext.Close(); err != nil {
			r.log.Error().Str("extension", name).Err(err).Msg("device extension close failed")
		}
	}
}
