package mhub

import "errors"

// Loader 负责加载脚本与宏
type Loader interface {
	// LoadScript 加载脚本文件并返回脚本实例
	LoadScript(path string, r *Runtime) (*ScriptInstance, error)
	// LoadMacro 加载宏文件并调用其 Init() (内部会 RegisterMacro)
	LoadMacro(path string, r *Runtime) error
	Close() error
}

// CompiledLoader 为将来 c-shared DLL 真编译加载预留的接口
type CompiledLoader interface {
	LoadScript(path string, r *Runtime) (*ScriptInstance, error)
	LoadMacro(path string, r *Runtime) error
	Close() error
}

// ErrCompiledNotImplemented 表示 v1 尚未实现真编译 DLL 加载
var ErrCompiledNotImplemented = errors.New("mhub: compiled DLL loading is not implemented in v1")
