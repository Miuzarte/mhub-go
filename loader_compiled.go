package mhub

// compiledLoader 是 CompiledLoader 的 v1 占位实现, 只返回 "未实现"
type compiledLoader struct{}

// NewCompiledLoader 返回一个总是返回 ErrCompiledNotImplemented 的加载器
func NewCompiledLoader() CompiledLoader {
	return compiledLoader{}
}

func (compiledLoader) LoadScript(string, *Runtime) (*ScriptInstance, error) {
	return nil, ErrCompiledNotImplemented
}

func (compiledLoader) LoadMacro(string, *Runtime) error {
	return ErrCompiledNotImplemented
}

func (compiledLoader) Close() error {
	return nil
}
