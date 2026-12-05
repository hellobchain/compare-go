// Package handler Gin 路由 + API 契约 + 静态托管。
package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/hellobchain/compare-go/internal/config"
	"github.com/hellobchain/compare-go/internal/converter"
	"github.com/hellobchain/compare-go/internal/differ"
	"github.com/hellobchain/compare-go/internal/exporter"
	"github.com/hellobchain/compare-go/internal/samples"
	"github.com/hellobchain/compare-go/internal/store"
)

// apiError 业务错误。
type apiError struct {
	Code    string
	Message string
	Status  int
}

func (e *apiError) Error() string { return e.Message }

func badRequest(code, msg string) *apiError {
	return &apiError{Code: code, Message: msg, Status: http.StatusBadRequest}
}

func notFound(code, msg string) *apiError {
	return &apiError{Code: code, Message: msg, Status: http.StatusNotFound}
}

// validateExt 校验文件扩展名。
func validateExt(filename string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	if !config.AllowedExts[ext] {
		return "", badRequest("UNSUPPORTED_TYPE",
			fmt.Sprintf("暂不支持的文件类型「%s」，支持 .pdf / .docx / .doc", ext))
	}
	return ext, nil
}

// runPair 转换 + 比对 + 保存结果。
func runPair(file1, file2, taskID, tdir string) (map[string]any, error) {
	pagesDir := filepath.Join(tdir, "pages")
	doc1, err := converter.Convert(file1, pagesDir, "1")
	if err != nil {
		return nil, badRequest("CONVERT_FAILED", err.Error())
	}
	doc2, err := converter.Convert(file2, pagesDir, "2")
	if err != nil {
		return nil, badRequest("CONVERT_FAILED", err.Error())
	}
	if len(doc1.Pages) > config.MaxPages || len(doc2.Pages) > config.MaxPages {
		return nil, badRequest("TOO_MANY_PAGES", fmt.Sprintf("页数超过 %d 页限制", config.MaxPages))
	}
	diffs, sim := differ.Compare(doc1, doc2)
	result := buildResult(taskID, doc1, doc2, diffs, sim)
	if err := store.SaveResult(taskID, result); err != nil {
		return nil, badRequest("CONVERT_FAILED", err.Error())
	}
	return result, nil
}

// buildResult 组装上游数据契约的 result 对象。
func buildResult(taskID string, doc1, doc2 *converter.ParsedDoc, diffs []differ.Diff, sim float64) map[string]any {
	pageList := func(doc *converter.ParsedDoc, docNo int) []any {
		var out []any
		for _, p := range doc.Pages {
			var lines []string
			for _, l := range p.Lines {
				lines = append(lines, l.Text)
			}
			out = append(out, map[string]any{
				"index":       p.Index,
				"url":         fmt.Sprintf("/api/contracts/v1/file/api_download?from=doc_compare&page_id=%s_%d_%d", taskID, docNo, p.Index),
				"text":        strings.Join(lines, "\n"),
				"page_width":  p.Width,
				"page_height": p.Height,
				"type":        "png",
				"diff_list":   []any{},
			})
		}
		return out
	}

	pl1, pl2 := pageList(doc1, 1), pageList(doc2, 2)
	for _, d := range diffs {
		if len(d.Boxes1) > 0 {
			page := pl1[d.Page1-1].(map[string]any)
			page["diff_list"] = append(page["diff_list"].([]any), map[string]any{
				"pi": d.Index, "pos": d.Boxes1, "text": d.Text1,
				"type": "text", "status": d.Status, "is_stamp": 0})
		}
		if len(d.Boxes2) > 0 {
			page := pl2[d.Page2-1].(map[string]any)
			page["diff_list"] = append(page["diff_list"].([]any), map[string]any{
				"pi": d.Index, "pos": d.Boxes2, "text": d.Text2,
				"type": "text", "status": d.Status, "is_stamp": 0})
		}
	}

	// diff_list 转 []any
	var diffList []any
	for _, d := range diffs {
		diffList = append(diffList, map[string]any{
			"index": d.Index, "page1": d.Page1, "page2": d.Page2,
			"status": d.Status, "status_text": d.StatusText,
			"text1": d.Text1, "text2": d.Text2,
			"ignored": d.Ignored, "is_stamp": d.IsStamp,
			"boxes1": d.Boxes1, "boxes2": d.Boxes2,
		})
	}

	counts := differ.ComputeCounts(diffs)
	return map[string]any{
		"task_id":       taskID,
		"similarity":    sim,
		"apply_stamp":   0,
		"stamp_sum":     0,
		"standard_name": doc1.Name,
		"compare_name":  doc2.Name,
		"rendered_by":   map[string]any{"1": doc1.RenderedBy, "2": doc2.RenderedBy},
		"page_list1":    pl1,
		"page_list2":    pl2,
		"diff_list":     diffList,
		"counts": map[string]any{
			"total": counts.Total, "ignored": counts.Ignored,
			"change": counts.Change, "delete": counts.Delete,
			"insert": counts.Insert, "stamp": counts.Stamp,
		},
	}
}

// Register 注册路由。
func Register(r *gin.Engine) {
	api := r.Group("/api/contracts/v1")
	{
		api.POST("/compare/tasks", createTask)
		api.GET("/compare/tasks/:task_id", getTask)
		api.GET("/tasks", listTasks)
		api.POST("/compare/tasks/:task_id/diffs/:index/ignore", ignoreDiff)
		api.GET("/compare/tasks/:task_id/export", exportReport)
		api.GET("/file/api_download", pageImage)
		api.GET("/samples", samplesList)
		api.POST("/samples/create", samplesCreate)
	}

	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(config.StaticDir, "index.html"))
	})
	r.GET("/tasks", func(c *gin.Context) {
		c.File(filepath.Join(config.StaticDir, "tasks.html"))
	})
	r.GET("/robot/contract", func(c *gin.Context) {
		c.File(filepath.Join(config.StaticDir, "compare.html"))
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.Static("/static", config.StaticDir)
}

func createTask(c *gin.Context) {
	sf, err := c.FormFile("standard_file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "BAD_REQUEST", "message": "缺少 standard_file"})
		return
	}
	cf, err := c.FormFile("compare_file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "BAD_REQUEST", "message": "缺少 compare_file"})
		return
	}
	if _, err := validateExt(sf.Filename); err != nil {
		writeErr(c, err)
		return
	}
	if _, err := validateExt(cf.Filename); err != nil {
		writeErr(c, err)
		return
	}

	taskID, tdir := store.NewTaskDir()
	up := filepath.Join(tdir, "uploads")
	f1 := filepath.Join(up, filepath.Base(sf.Filename))
	f2 := filepath.Join(up, filepath.Base(cf.Filename))
	if err := c.SaveUploadedFile(sf, f1); err != nil {
		writeErr(c, badRequest("CONVERT_FAILED", err.Error()))
		return
	}
	if err := c.SaveUploadedFile(cf, f2); err != nil {
		writeErr(c, badRequest("CONVERT_FAILED", err.Error()))
		return
	}
	if size := fileSize(f1); size > config.MaxFileSize {
		writeErr(c, badRequest("FILE_TOO_LARGE", fmt.Sprintf("文件「%s」超过 20MB 限制", sf.Filename)))
		return
	}
	if size := fileSize(f2); size > config.MaxFileSize {
		writeErr(c, badRequest("FILE_TOO_LARGE", fmt.Sprintf("文件「%s」超过 20MB 限制", cf.Filename)))
		return
	}

	result, err := runPair(f1, f2, taskID, tdir)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID, "similarity": result["similarity"],
		"rendered_by": result["rendered_by"], "counts": result["counts"],
	})
}

func listTasks(c *gin.Context) {
	c.JSON(http.StatusOK, store.ListTasks())
}

func getTask(c *gin.Context) {
	taskID := c.Param("task_id")
	result, ok := store.LoadResult(taskID)
	if !ok {
		writeErr(c, notFound("TASK_NOT_FOUND", "任务不存在或已过期"))
		return
	}
	c.JSON(http.StatusOK, result)
}

func pageImage(c *gin.Context) {
	from := c.Query("from")
	pageID := c.Query("page_id")
	parts := strings.Split(pageID, "_")
	if from != "doc_compare" || len(parts) != 3 {
		writeErr(c, badRequest("BAD_PAGE_ID", "page_id 格式错误"))
		return
	}
	taskID, docNo, pageNo := parts[0], parts[1], parts[2]
	if !isDigits(docNo) || !isDigits(pageNo) {
		writeErr(c, badRequest("BAD_PAGE_ID", "page_id 格式错误"))
		return
	}
	dn, _ := strconv.Atoi(docNo)
	pn, _ := strconv.Atoi(pageNo)
	img := store.PageImage(taskID, dn, pn)
	if img == "" {
		writeErr(c, notFound("PAGE_NOT_FOUND", "页面不存在"))
		return
	}
	c.File(img)
}

func ignoreDiff(c *gin.Context) {
	taskID := c.Param("task_id")
	index, err := strconv.Atoi(c.Param("index"))
	if err != nil {
		writeErr(c, badRequest("BAD_INDEX", "index 格式错误"))
		return
	}
	var body struct {
		Ignored int `json:"ignored"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		writeErr(c, badRequest("BAD_REQUEST", "请求体格式错误"))
		return
	}
	result, ok := store.LoadResult(taskID)
	if !ok {
		writeErr(c, notFound("TASK_NOT_FOUND", "任务不存在或已过期"))
		return
	}
	diffs := result["diff_list"].([]any)
	var target map[string]any
	for _, d := range diffs {
		dm := d.(map[string]any)
		if int(toFloat(dm["index"])) == index {
			target = dm
			break
		}
	}
	if target == nil {
		writeErr(c, notFound("DIFF_NOT_FOUND", fmt.Sprintf("差异 #%d 不存在", index)))
		return
	}
	target["ignored"] = body.Ignored
	// 重算 counts
	var ds []differ.Diff
	for _, d := range diffs {
		dm := d.(map[string]any)
		ds = append(ds, differ.Diff{
			Index: int(toFloat(dm["index"])), Status: dm["status"].(string),
			Ignored: int(toFloat(dm["ignored"])),
		})
	}
	counts := differ.ComputeCounts(ds)
	result["counts"] = map[string]any{
		"total": counts.Total, "ignored": counts.Ignored,
		"change": counts.Change, "delete": counts.Delete,
		"insert": counts.Insert, "stamp": counts.Stamp,
	}
	store.SaveResult(taskID, result)
	c.JSON(http.StatusOK, gin.H{"counts": result["counts"], "diff": target})
}

func exportReport(c *gin.Context) {
	taskID := c.Param("task_id")
	format := c.DefaultQuery("format", "excel")
	ext := map[string]string{"excel": "xlsx", "word": "docx", "pdf": "pdf"}[format]
	if ext == "" {
		writeErr(c, badRequest("BAD_FORMAT", "format 仅支持 excel / word / pdf"))
		return
	}
	result, ok := store.LoadResult(taskID)
	if !ok {
		writeErr(c, notFound("TASK_NOT_FOUND", "任务不存在或已过期"))
		return
	}
	tdir := store.TaskDir(taskID)
	out := filepath.Join(tdir, "diff_report."+ext)
	var err error
	switch format {
	case "excel":
		err = exporter.ExportExcel(result, out)
	case "word":
		err = exporter.ExportWord(result, out)
	case "pdf":
		err = exporter.ExportPDF(result, out)
	}
	if err != nil {
		writeErr(c, badRequest("EXPORT_FAILED", err.Error()))
		return
	}
	c.FileAttachment(out, fmt.Sprintf("差异报告_%s.%s", taskID[:8], ext))
}

func samplesList(c *gin.Context) {
	c.JSON(http.StatusOK, samples.Samples)
}

func samplesCreate(c *gin.Context) {
	kind := c.DefaultQuery("kind", "pdf")
	p1, p2, err := samples.CreateSamplePair(kind)
	if err != nil {
		writeErr(c, badRequest("CONVERT_FAILED", err.Error()))
		return
	}
	taskID, tdir := store.NewTaskDir()
	up := filepath.Join(tdir, "uploads")
	f1 := filepath.Join(up, filepath.Base(p1))
	f2 := filepath.Join(up, filepath.Base(p2))
	copyFile(p1, f1)
	copyFile(p2, f2)
	result, err := runPair(f1, f2, taskID, tdir)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID, "similarity": result["similarity"],
		"rendered_by": result["rendered_by"], "counts": result["counts"],
	})
}

func writeErr(c *gin.Context, err error) {
	if ae, ok := err.(*apiError); ok {
		c.JSON(ae.Status, gin.H{"code": ae.Code, "message": ae.Message})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{"code": "CONVERT_FAILED", "message": err.Error()})
}

func fileSize(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.Size()
}

func copyFile(src, dst string) {
	data, err := os.ReadFile(src)
	if err != nil {
		return
	}
	os.WriteFile(dst, data, 0o644)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}