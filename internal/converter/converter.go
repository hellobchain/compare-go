// Package converter 文档解析管线：PDF / DOCX / DOC → 统一 ParsedDoc（页面图 + 行级文本 + bbox）。
//
// PDF 解析通过调用 scripts/pdf_parse.py（pypdfium2）完成：渲染页面图 + 提取字符级坐标。
// Word 三级降级：Word COM → LibreOffice → 简易布局兜底（与 Python 版一致）。
package converter

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/hellobchain/compare-go/internal/config"
)

// Line 一行文本及其 bbox（单位 pt，原点左上）。
type Line struct {
	Text  string      `json:"text"`
	BBox  [4]float64  `json:"bbox"`
	Chars [][2]any    `json:"chars"` // [[字符, [x0,y0,x1,y1]], ...]
}

// Page 一页。
type Page struct {
	Index  int     `json:"index"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Lines  []Line  `json:"lines"`
}

// ParsedDoc 解析后的文档。
type ParsedDoc struct {
	Name       string
	Pages      []Page
	RenderedBy string // pdf_native / word_com / libreoffice / simple_layout
}

// parseResult 对应 pdf_parse.py 的 stdout JSON。
type parseResult struct {
	Pages []Page `json:"pages"`
}

// parsePDF 调用 pypdfium2 脚本解析 PDF，页面图写入 pagesDir/{tag}_p{n}.png。
func parsePDF(pdfPath, pagesDir, tag string) ([]Page, error) {
	script := filepath.Join(config.RootDir, "scripts", "pdf_parse.py")
	cmd := exec.Command(config.PythonCmd, script, pdfPath, pagesDir, tag)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("pdf_parse 失败: %v: %s", err, strings.TrimSpace(string(out)))
	}
	var res parseResult
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, fmt.Errorf("pdf_parse 输出解析失败: %v", err)
	}
	return res.Pages, nil
}

// Convert 任意支持格式 → ParsedDoc。
func Convert(filePath, pagesDir, tag string) (*ParsedDoc, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".pdf":
		pages, err := parsePDF(filePath, pagesDir, tag)
		if err != nil {
			return nil, err
		}
		return &ParsedDoc{Name: filepath.Base(filePath), Pages: pages, RenderedBy: "pdf_native"}, nil
	case ".docx", ".doc":
		return convertWord(filePath, pagesDir, tag, ext)
	default:
		return nil, fmt.Errorf("UNSUPPORTED_TYPE: 暂不支持的文件类型 %s", ext)
	}
}

// convertWord Word → PDF 三级降级。
func convertWord(filePath, pagesDir, tag, ext string) (*ParsedDoc, error) {
	tmp, err := os.MkdirTemp("", "cmp_conv_")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	// ① Word COM（Windows 本机，Linux 容器内不可用）
	if hit, by := convertViaWord(filePath, tmp); hit != "" {
		pages, err := parsePDF(hit, pagesDir, tag)
		if err != nil {
			return nil, err
		}
		return &ParsedDoc{Name: filepath.Base(filePath), Pages: pages, RenderedBy: by}, nil
	}

	// ② LibreOffice headless（Linux 容器内的首选，支持 .doc/.docx）
	if hit, by := convertViaLibreOffice(filePath, tmp); hit != "" {
		pages, err := parsePDF(hit, pagesDir, tag)
		if err != nil {
			return nil, err
		}
		return &ParsedDoc{Name: filepath.Base(filePath), Pages: pages, RenderedBy: by}, nil
	}

	// ③ 简易布局兜底（仅 .docx）
	if ext == ".docx" {
		paras, err := extractDocxParagraphs(filePath)
		if err != nil {
			return nil, err
		}
		simple := filepath.Join(tmp, filepath.Base(filePath)+"_simple.pdf")
		if err := renderTextToPDF(paras, simple); err != nil {
			return nil, err
		}
		pages, err := parsePDF(simple, pagesDir, tag)
		if err != nil {
			return nil, err
		}
		return &ParsedDoc{Name: filepath.Base(filePath), Pages: pages, RenderedBy: "simple_layout"}, nil
	}

	return nil, fmt.Errorf("UNSUPPORTED: .doc 需要本机 Microsoft Word 或 LibreOffice 才能解析")
}