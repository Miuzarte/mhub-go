// Package mhub 是 G Hub Lua 脚本运行时的 Go 版本
//
// 它复刻 G Hub 的鼠标/键盘/宏能力: 脚本使用 Go 编写并通过 Yaegi
// 解释执行, 脚本或宏修改后无需重新编译主程序同一个时间只有一个
// 活动脚本, 由脚本自己声明绑定 (嵌入 ScriptMeta) 随前台窗口自动切换
//
// 脚本文件约定 (scripts/ 目录):
//
//	package main
//
//	import . "github.com/Miuzarte/mhub-go"
//
//	type Script struct{ /* 自带数据 */ }
//
//	func NewScript() *Script { return &Script{} }
//
//	func (s *Script) Init() error { return nil }
//	func (s *Script) OnEvent(event Event, arg int, family Family) {}
//	func (s *Script) Close() {}
//
// [Event]/[Family] 是自定义字符串类型, 取值分别是 EVENT_* / FAMILY_* 常量
//
// 脚本 API 是 mhub 包里的真实包级函数 (Sleep/OutputLogMessage/RegisterMacro/
// StartMacro/Reset 等), IDE 可直接补全和静态检查它们委托给全局 Runtime
// (Viper 式单例): New 会把新 Runtime 注册为全局, SetDefaultRuntime 可手动
// 切换; 全局 Runtime 被 Close 后会自动用相同 Options 重建, Reset() 可主动
// 重建, 任意 Runtime 实例也可调用 Reset() (*Runtime, error) 重建自己
//
// 绑定信息通过嵌入 ScriptMeta 声明 (零值默认, 只重写需要的字段):
//
//	type Script struct {
//		ScriptMeta
//	}
//
//	func NewScript() *Script {
//		s := &Script{}
//		s.ProcessNames = []string{"RainbowSix.exe"}
//		return s
//	}
//
// 宏文件约定 (macros/ 目录): 每个 .go 文件导出
//
//	func Init() { RegisterMacro("name", func(ctx context.Context){}) }
//
// 宏执行次数 (单次/按住循环/切换循环...) 由编写方决定, Stop 与热重载通过 context 取消终止
//
// 设备事件 (侧键等) 由编译进宿主程序的设备扩展提供: 扩展包在 init 里调用
// RegisterExtension 注册, 宿主程序空白导入扩展包即可启用 (如
// github.com/Miuzarte/mhub-logi); 按钮逻辑键号由扩展按 G Hub 编号约定定义,
// 1..5 为标准鼠标键, 6+ 为扩展键
package mhub
