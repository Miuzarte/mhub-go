# mhub — Go 版 G Hub 脚本运行时

`github.com/Miuzarte/mhub-go` 用 Go 复刻 G Hub Lua 的鼠标/键盘/宏能力，完全脱离 G Hub：

- 脚本用 **Go** 编写，通过 [Yaegi](https://github.com/traefik/yaegi) 解释执行，改脚本/宏**无需重新编译主程序**；
- 鼠标/键盘注入走 Windows `SendInput`，侧键等设备事件由可插拔的设备扩展提供（罗技见 [mhub-logi](https://github.com/Miuzarte/mhub-logi) 的 HID++ 0x8110 监听）；
- 脚本自己声明绑定（进程名/窗口标题），前台窗口自动激活/停用，同一时间只有一个活动脚本；
- 宏简化为“注册函数 + context 生命周期”，不再复刻 GHUB 的四种宏模式与 UI 编辑。

> v1 不做：键盘 G1-G18/M 键硬件事件、多脚本并行、GUI 切换、c-shared DLL 真编译加载。

## 目录结构

```text
B:\Git\mhub-go\
├─ cmd\mhub\           # CLI 入口
├─ build.ps1           # 发布构建脚本（core/logi 变体）
├─ examples\           # 参考脚本/宏（需复制到 scripts/、macros/ 使用）
├─ scripts\            # 运行时脚本目录（热重载监视）
├─ macros\             # 运行时宏目录（热重载监视）
└─ config.json         # 配置（tickrate 等，由 GUI 修改，用户无需直接编辑）
```

## 快速开始

```powershell
# 默认构建不含设备扩展；需要罗技侧键时加 -tags logi
go build -tags logi ./cmd/mhub
.\mhub.exe -root B:\Git\mhub-go -debug
```

发布构建用 `.\build.ps1 all`，产出 `dist\core\mhub.exe`（无扩展）与
`dist\logi\mhub.exe`（只带罗技扩展），后续新增 `razer` 变体只需在
`cmd\mhub\device_razer.go` 写 `//go:build razer` 的空白导入。

把 `examples\scripts\r6s.go` 复制到 `scripts\`，把 `examples\macros\quickclicker.go` 复制到
`macros\` 后，运行时会自动加载 `scripts/` 下全部脚本；之后修改文件即触发热重载。

## 作为库使用（嵌入 GoCVStreamer 等宿主程序）

mhub 核心是纯库，不绑定任何目录：脚本/宏目录与配置文件全部由**调用方**通过
`Options` 传入。GoCVStreamer 已按此方式接入（见其 `docs/mhub-integration.md`）：

```go
r, err := mhub.New(mhub.Options{
    RootDir:      "B:\\Git\\GoCVStreamer", // 仅作相对路径基准，可省略
    ConfigFile:   "B:\\Git\\GoCVStreamer\\mhub.json",
    ScriptsDir:   "B:\\Git\\GoCVStreamer\\scripts",
    MacrosDir:    "B:\\Git\\GoCVStreamer\\macros",
    Debug: false,
})
if err != nil { /* 处理 */ }
defer r.Close()
```

需要设备扩展时，在宿主程序里空白导入对应扩展包（扩展在 `init` 里注册）：

```go
import _ "github.com/Miuzarte/mhub-logi"
```

mhub 单独作为独立程序运行时（`cmd/mhub`）才读取自己的默认目录（`./config.json`、
`./scripts/`、`./macros/`），GUI 切换界面留到后续版本。

## 脚本模型

`scripts/` 下每个 `.go` 文件是一个脚本，约定导出 `NewScript()`，返回带自带数据的结构体：

```go
package main

import . "github.com/Miuzarte/mhub-go"

type Script struct{ ScriptMeta }

func NewScript() *Script { return &Script{} }

func (s *Script) Init() error {
	EnablePrimaryMouseButtonEvents(true)
	return nil
}

func (s *Script) OnEvent(event Event, arg int, family Family) {
	// event: EVENT_PROFILE_ACTIVATED / EVENT_PROFILE_DEACTIVATED /
	//        EVENT_MOUSE_BUTTON_PRESSED / EVENT_MOUSE_BUTTON_RELEASED
	// family: FAMILY_MOUSE / FAMILY_KEYBOARD / FAMILY_LHC；非硬件事件为 ""
	// Event/Family 是自定义类型，IDE 可跳转到类型声明查看全部取值
	// 直接调用 API：OutputLogMessage(...)、StartMacro(...) 等
}

// Close 可选
func (s *Script) Close() {}
```

`Init` 与 `OnEvent` 是必需的，签名不符会在加载时直接报错。

脚本/宏使用点导入 `import . "github.com/Miuzarte/mhub-go"`：脚本 API 是 mhub
包里的**真实包级函数**（`Sleep`、`OutputLogMessage`、`RegisterMacro`、
`StartMacro`、`Reset` 等），IDE 可以直接补全和静态检查，不需要持有
`*Runtime`（跟 G Hub Lua 的全局函数风格一致）。这些函数委托给全局 Runtime
（Viper 式单例）：`New` 会把新 Runtime 注册为全局，库代码也可以用
`SetDefaultRuntime` 手动切换；全局 Runtime 被 `Close()` 后会自动用相同
Options 重建，`Reset()` 可主动重建（脚本里也能直接调用）；任意 Runtime
实例也可以 `r.Reset()` 重建自己并拿到新实例——如果它是全局实例，新实例
会自动接替成为全局。未创建 Runtime 时调用会返回 `ErrNoDefaultRuntime`
（无返回值函数为 no-op/零值）。注意：这些函数名是保留的，脚本里不能再
声明同名函数/变量。

导入白名单 = 标准库 + `github.com/Miuzarte/mhub-go` + `github.com/rs/zerolog`。
脚本里可以 `import "github.com/rs/zerolog"` 后配合 `ZeroLog()` 链式写日志，
例如 `ZeroLog().Info().Str("k", "v").Msg("hello")`。

### 脚本绑定信息

脚本在自己的结构体里嵌入 `mhub.ScriptMeta`（零值默认），只重写需要修改的字段：

```go
type Script struct {
	mhub.ScriptMeta
	// 其他自带字段...
}

func NewScript() *Script {
	s := &Script{}
	s.ProcessNames = []string{"RainbowSix.exe"}
	s.WindowTitles = []string{"Rainbow Six Siege"}
	return s
}
```

前台窗口命中绑定即激活；多个脚本都命中时按文件顺序取第一个；无绑定命中时取
`Enabled=true` 的脚本兜底，都没有则无活动脚本。不嵌入 `ScriptMeta` 的脚本永不激活。

## 宏模型

`macros/` 下每个 `.go` 文件导出 `Init()`，内部注册一个或多个宏：

```go
package main

import (
	"context"
	"time"

	. "github.com/Miuzarte/mhub-go"
)

func Init() {
	RegisterMacro("QuickLeft", func(ctx context.Context) {
		for {
			if !SleepCtx(ctx, 20*time.Millisecond) {
				return // Stop/热重载通过 ctx 取消
			}
			PressAndReleaseMouseButton(1)
		}
	})
}
```

- 同名宏同时只运行一个实例；`StartMacro` / `StopMacro` 幂等，`ToggleMacro` 切换。
- 宏执行节奏由作者自己写循环，取消必须监听 `ctx.Done()`（可用 `SleepCtx(ctx, d time.Duration)`）。
- **不要用被点击键做触发或门控**：宏注入的点击会进入同一个输入流，
  `IsMouseButtonPressed` 读的是 `GetAsyncKeyState`，会被自己注入的 LEFTUP 带偏。
  激活/停止应由其他按键（侧键/中键）通过 `StartMacro/StopMacro` 驱动，
  示例见 `examples/scripts/r6s.go`（狙击键一 Start/Stop QuickLeft）。
- 注入的鼠标/键盘输入目前也会以事件形式进入 `OnEvent`（v1 不做物理/注入区分），
  因此不要把被点击键自身的事件当作触发条件。

## 设备扩展

设备扩展为 mhub 提供厂商相关的硬件事件（侧键等）。核心只定义接口，不依赖任何厂商代码：

- `mhub.DeviceExtension`：`Start(ctx)`、`Events()`、`ButtonDown(button)`、`Close()`
- `mhub.RegisterExtension(name, factory)` 在扩展包的 `init` 里注册，宿主程序空白导入即可生效
- `Options.DeviceExtensions` 白名单（空 = 全部）、`Options.DeviceExtensionSettings` 按名传原始 JSON、`Options.DisableDeviceExtensions` 总开关

罗技扩展是独立模块 `github.com/Miuzarte/mhub-logi`（注册名 `logitech`），配置支持
`{"pid": 50495}` 指定鼠标 PID：

```go
import _ "github.com/Miuzarte/mhub-logi"
```

第三方鼠标按同一接口写扩展，用户在宿主程序里空白导入并重新编译即可适配自己的鼠标：

```go
package myvendor

import (
	"context"
	"encoding/json"

	"github.com/Miuzarte/mhub-go"
)

func init() {
	mhub.RegisterExtension("myvendor", func(settings json.RawMessage, logf func(string, ...any)) (mhub.DeviceExtension, error) {
		return &ext{}, nil
	})
}
```

## 配置

```json
{
  "tickrate": 250
}
```

配置文件只保留运行参数（目前只有 `tickrate`）；脚本与侧键校准都不走配置。

## 运行时 API（全部 goroutine-safe）

与 G Hub Lua 同名镜像：

| 类别 | 方法 |
|---|---|
| 鼠标事件 | `EnablePrimaryMouseButtonEvents`、`IsMouseButtonPressed(1..5)`（`>5` 由设备扩展提供）、`PressMouseButton`、`ReleaseMouseButton`、`PressAndReleaseMouseButton` |
| 鼠标移动 | `MoveMouseRelative`、`MoveMouseTo`（0..65535 归一化）、`MoveMouseToVirtual`、`MoveMouseWheel`（格数）、`GetMousePosition`（归一化坐标） |
| 键盘 | `PressKey` / `ReleaseKey` / `PressAndReleaseKey`（VK 键码，可变参数）、`IsModifierPressed` / `IsKeyLockOn`（VK 键码）；键码用 `VK_*` 常量（完整 Windows 虚拟键码表） |
| 热键 | `RegisterHotkey(mods, key, fn)`：`mods` 用 `MOD_ALT`/`MOD_CONTROL`/`MOD_SHIFT`/`MOD_WIN` 组合，`key` 用 `VK_*` 键码（如 `RegisterHotkey(MOD_ALT, VK_UP, fn)`），脚本停用自动注销 |
| 宏 | `RegisterMacro`、`StartMacro`、`StopMacro`、`ToggleMacro`、`IsMacroRunning` |
| 工具 | `Sleep`、`SleepCtx`、`GetRunningTime`、`GetDate`、`OutputLogMessage`（printf 风格）、`OutputDebugMessage`、`ClearLog`、`ZeroLog`、`GetMKeyState`、`SetMKeyState` |
| 轮询频率 | `GetTickrate`、`SetTickrate(>=1, 无上限)`（锁键状态跟踪频率）；脚本/宏可用 `1000/GetTickrate()` 计算 sleep，配置也支持 `"tickrate"` |
| no-op 镜像 | `OutputLCDMessage`、`ClearLCD`、`SetBacklightColor/Blinking/Timeout`、`SetMouseDPITable/Index`、`SetSteeringWheelProperty`、`SetMouseSpeed/GetMouseSpeed/Increment/Decrement` |

标准鼠标按钮 1..5（左/右/中/后退/前进）由 `WH_MOUSE_LL` 低级钩子**事件驱动**（不再轮询，
按下/松开边沿零丢失，不受 tickrate 影响）；钩子自动过滤注入输入（`LLMHF_INJECTED`），
脚本自己注入的点击不会回灌 `OnEvent`。`SetTickrate` 只影响锁键（Caps/Num/Scroll）状态跟踪频率。
侧键事件来自设备扩展（罗技为 0x8110 位图 + 校准映射，见 mhub-logi，本身也是事件流）。
左/右键事件默认不派发，需要 `EnablePrimaryMouseButtonEvents(true)` 开启（与 G Hub 一致）。

锁键状态（`IsKeyLockOn`）不再依赖 GetKeyState 的线程消息循环：启动时读取一次当前值，
之后由轮询循环跟踪物理按键边沿自动切换，改脚本/切配置时状态保留。

## 热重载

默认启用 fsnotify 监视 `scripts/`、`macros/` 与 `config.json`，防抖 300ms 后全量重建：

1. 取消旧脚本/宏所有 goroutine（context cancel + 1s 等待超时）；
2. 丢弃旧 Yaegi 解释器，重新加载宏与 `scripts/` 下所有脚本；
3. 保留 M 键状态与运行时配置；
4. 按当前前台窗口重新选择脚本并派发 `EVENT_PROFILE_ACTIVATED`。

也可手动调用 `r.Reload()`。加载失败会中止本次重载并保持当前状态。
设备扩展不随热重载重启，只在运行时创建/关闭时启停。

## 侧键校准

侧键 bit 常量硬编码在 mhub-logi 模块的 `mapping.go`（逻辑键号 -> 0x8110 bit），
标准键常量记录在 logi-hidpp 的 `g502x.go`。先跑 mhub-logi 的引导式校准工具确认本机各按键对应的 bit：

```powershell
cd B:\Git\mhub-logi
go run ./cmd/mhubcalib -list
go run ./cmd/mhubcalib   # 按提示逐个按下各按键, 输出 bit 并生成常量建议
```

然后把实测结果直接填到 `B:\Git\mhub-logi\mapping.go` 与 `B:\Git\logi-hidpp\g502x.go` 里。

## 测试

```powershell
go test ./...
go vet ./...
go build ./...
```

单元测试覆盖：Yaegi 加载约定（缺 `NewScript`/`Init`/签名不符报错）、导入白名单、
宏注册/Start/Stop/Toggle/重复注册、context 取消、脚本自声明绑定激活/停用、VK 键码/按钮映射、
fake 注入层、fake 设备扩展事件、文件变更热重载。

## 已知限制

- `GetDate("*t")` 的 Lua 表格模式不支持，返回空字符串。
- M 键状态是进程内软件状态，不读写硬件。
- 宏 goroutine 若不监听 `ctx.Done()`，重载只会等 1 秒后丢弃引用（作者 bug）。
- 锁键状态由轮询边沿跟踪（默认 250Hz）：屏幕键盘（OSK）等非物理按键输入可能漏检；
  如需完整覆盖可后续接入 WH_KEYBOARD_LL 钩子。
- 本机 Go 1.26 的 `-race` 运行时当前有环境问题（`0xc0000139`），race 测试待工具链正常后补跑。
