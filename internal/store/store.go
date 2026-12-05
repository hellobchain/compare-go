// Package store 任务存储：storage/tasks/<task_id>/ 下 result.json + pages/ + uploads/。
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/hellobchain/compare-go/internal/config"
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

// TaskData 任务元数据（列表页用，不含大字段）。
type TaskData struct {
	TaskID       string         `json:"task_id"`
	StandardName string         `json:"standard_name"`
	CompareName  string         `json:"compare_name"`
	Similarity   float64        `json:"similarity"`
	RenderedBy   map[string]any `json:"rendered_by"`
	Counts       map[string]any `json:"counts"`
	CreatedAt    int64          `json:"created_at"`
}

// ListTasks 扫描 tasks/ 目录，返回全部任务元数据，按创建时间倒序。
func ListTasks() []TaskData {
	entries, err := os.ReadDir(config.TasksDir)
	if err != nil {
		return nil
	}
	var out []TaskData
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		taskID := e.Name()
		fi, err := e.Info()
		if err != nil {
			continue
		}
		result, ok := LoadResult(taskID)
		if !ok {
			continue
		}
		out = append(out, TaskData{
			TaskID:       taskID,
			StandardName: str(taskID, result, "standard_name"),
			CompareName:  str(taskID, result, "compare_name"),
			Similarity:   sim(result),
			RenderedBy:   mapAny(result, "rendered_by"),
			Counts:       mapAny(result, "counts"),
			CreatedAt:    fi.ModTime().UnixMilli(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out
}

func str(taskID string, result map[string]any, key string) string {
	if v, ok := result[key].(string); ok {
		return v
	}
	return taskID
}

func sim(result map[string]any) float64 {
	switch v := result["similarity"].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	}
	return 0
}

func mapAny(result map[string]any, key string) map[string]any {
	if m, ok := result[key].(map[string]any); ok {
		return m
	}
	return nil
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