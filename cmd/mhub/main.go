// mhub 是 mhub 运行时的命令行入口
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/Miuzarte/mhub-go"
	"github.com/Miuzarte/mhub-go/logger"
)

func main() {
	var (
		root     = flag.String("root", ".", "runtime root（含 config.json、scripts/、macros/）")
		config   = flag.String("config", "", "配置文件路径（默认 <root>/config.json）")
		scripts  = flag.String("scripts", "", "脚本目录（默认 <root>/scripts）")
		macros   = flag.String("macros", "", "宏目录（默认 <root>/macros）")
		noWatch  = flag.Bool("no-watch", false, "关闭文件热重载")
		noDevice = flag.Bool("no-device", false, "关闭所有设备扩展")
		debug    = flag.Bool("debug", false, "输出 Debug 日志")
		logiPID  = flag.Uint("logi-pid", 0, "Logitech 鼠标 PID（支持 0x 前缀，如 0xC547）")
		listExt  = flag.Bool("list-extensions", false, "列出已注册的设备扩展后退出")
		listen   = flag.String("listen", "", "远程注入监听地址（如 127.0.0.1:9000，空则禁用）")
	)
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "用法: mhub [选项]\n\nG Hub Lua 脚本运行时的 Go 版本。\n\n选项:\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *listExt {
		exts := mhub.RegisteredExtensions()
		if len(exts) == 0 {
			fmt.Println("(none)")
		} else {
			fmt.Println(strings.Join(exts, ", "))
		}
		return
	}

	rootAbs, err := filepath.Abs(*root)
	if err != nil {
		fatal(err)
	}
	opts := mhub.Options{
		RootDir:                 rootAbs,
		DisableWatch:            *noWatch,
		DisableDeviceExtensions: *noDevice,
		Debug:                   *debug,
	}
	if *config != "" {
		opts.ConfigFile = *config
	}
	if *scripts != "" {
		opts.ScriptsDir = *scripts
	}
	if *macros != "" {
		opts.MacrosDir = *macros
	}
	if *logiPID > 0 && *logiPID <= 0xFFFF {
		if !slices.Contains(mhub.RegisteredExtensions(), "logitech") {
			fmt.Fprintln(os.Stderr, "警告: -logi-pid 已指定, 但当前构建未包含 logitech 扩展")
		}
		opts.DeviceExtensionSettings = map[string]json.RawMessage{
			"logitech": json.RawMessage(fmt.Sprintf(`{"pid":%d}`, *logiPID)),
		}
	}

	r, err := mhub.New(opts)
	if err != nil {
		fatal(fmt.Errorf("启动失败: %w", err))
	}

	var remoteSrv *mhub.RemoteServer
	if *listen != "" {
		remoteSrv, err = mhub.NewRemoteServer(r, *listen)
		if err != nil {
			fatal(fmt.Errorf("远程注入服务启动失败: %w", err))
		}
	}

	log := logger.New("mhub")
	log.Info().
		Str("root", rootAbs).
		Str("config", opts.ConfigFile).
		Str("scripts", opts.ScriptsDir).
		Str("macros", opts.MacrosDir).
		Bool("watch", !opts.DisableWatch).
		Msg("mhub 已启动，Ctrl+C 退出")
	if remoteSrv != nil {
		log.Info().Str("addr", remoteSrv.Addr().String()).Msg("远程注入服务已启动")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	if remoteSrv != nil {
		_ = remoteSrv.Close()
	}
	r.Close()
	log.Info().Msg("mhub 已退出")
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
