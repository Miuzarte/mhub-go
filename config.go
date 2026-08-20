package mhub

import (
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"os"
)

// Config 是 mhub 的 JSON 配置
type Config struct {
	// Tickrate 标准鼠标按钮轮询频率 (Hz); 0 表示保持 Options 默认
	Tickrate int `json:"tickrate,omitempty"`
}

// loadConfigFile 读取 JSON 配置; 文件不存在时返回默认配置
func loadConfigFile(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("read config %s: %w", path, err)
	}
	// v2 默认区分大小写匹配字段名, v1 不区分; 配置文件由用户编辑,
	// 加 MatchCaseInsensitiveNames 保持 v1 的宽容行为
	if err := jsonv2.Unmarshal(data, &cfg, jsonv2.MatchCaseInsensitiveNames(true)); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", path, err)
	}
	return cfg, nil
}
