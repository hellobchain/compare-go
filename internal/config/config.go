// Package config 全局配置：目录、限制常量。
package config

import (
	"os"
	"path/filepath"
	"runtime"
)

// 目录布局（与 Python 版一致）。
// 默认基于本文件位置推导项目根；容器内可用环境变量 APP_ROOT 覆盖（如 /app）。
var (
	RootDir    = getEnv("APP_ROOT", projectRoot())   // 项目根
	StorageDir = filepath.Join(RootDir, "storage")   // 任务数据（result.json + 页面图）
	TasksDir   = filepath.Join(StorageDir, "tasks")  // 各任务子目录
	StaticDir  = filepath.Join(RootDir, "frontend")  // 纯原生前端
	FontsDir   = filepath.Join(RootDir, "fonts")     // 中文字体
)

// projectRoot 基于本文件位置推导项目根（internal/config/config.go → 上两级）。
// 注意：编译后 runtime.Caller(0) 返回的是编译时源码路径，容器内需用 APP_ROOT 覆盖。
func projectRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

// 限制常量
const (
	MaxFileSize = 20 * 1024 * 1024 // 单文件 ≤ 20MB
	MaxPages    = 100              // 页数上限
)

// AllowedExts 支持的文件扩展名
var AllowedExts = map[string]bool{".pdf": true, ".docx": true, ".doc": true}

// Python 解释器（用于调用 pypdfium2 解析脚本）。
// 默认 "python"；Docker 容器内通常为 "python3"，可用环境变量 PYTHON_CMD 覆盖。
var PythonCmd = getEnv("PYTHON_CMD", "python")

func init() {
	os.MkdirAll(TasksDir, 0o755)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}