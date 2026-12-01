// Package store 任务存储：storage/tasks/<task_id>/ 下 result.json + pages/ + uploads/。
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"compare-go/internal/config"
)

// NewTaskDir 创建新任务目录，返回 (task_id, 目录)。
func NewTaskDir() (string, string) {
	taskID := newID()
	d := filepath.Join(config.TasksDir, taskID)
	os.MkdirAll(filepath.Join(d, "pages"), 0o755)
	os.MkdirAll(filepath.Join(d, "uploads"), 0o755)
	return taskID, d
}

// TaskDir 返回任务目录（若 result.json 存在）。
func TaskDir(taskID string) string {
	d := filepath.Join(config.TasksDir, taskID)
	if _, err := os.Stat(filepath.Join(d, "result.json")); err != nil {
		return ""
	}
	return d
}

// LoadResult 加载任务结果。
func LoadResult(taskID string) (map[string]any, bool) {
	d := TaskDir(taskID)
	if d == "" {
		return nil, false
	}
	data, err := os.ReadFile(filepath.Join(d, "result.json"))
	if err != nil {
		return nil, false
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, false
	}
	return result, true
}

// SaveResult 保存任务结果。
func SaveResult(taskID string, result map[string]any) error {
	d := filepath.Join(config.TasksDir, taskID)
	os.MkdirAll(d, 0o755)
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d, "result.json"), data, 0o644)
}

// PageImage 返回页面图路径。
func PageImage(taskID string, docNo, pageNo int) string {
	d := TaskDir(taskID)
	if d == "" {
		return ""
	}
	return filepath.Join(d, "pages", fmt.Sprintf("%d_p%d.png", docNo, pageNo))
}

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}