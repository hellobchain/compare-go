package converter

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/hellobchain/compare-go/internal/config"
)

// convertViaWord 尝试 Word COM（Python win32com/docx2pdf）→ PDF。
// 返回 (pdf路径, rendered_by)；失败返回 ("", "")。
func convertViaWord(docPath, outDir string) (string, string) {
	// 调用 Python 脚本：优先 docx2pdf，其次 win32com
	script := filepath.Join(config.RootDir, "scripts", "word_to_pdf.py")
	out := filepath.Join(outDir, strings.TrimSuffix(filepath.Base(docPath), filepath.Ext(docPath))+".pdf")
	cmd := exec.Command(config.PythonCmd, script, docPath, out)
	if err := cmd.Run(); err == nil {
		if _, err := os.Stat(out); err == nil {
			return out, "word_com"
		}
	}
	return "", ""
}

// convertViaLibreOffice 尝试 LibreOffice headless → PDF。
func convertViaLibreOffice(docPath, outDir string) (string, string) {
	soffice := findSoffice()
	if soffice == "" {
		return "", ""
	}
	out := filepath.Join(outDir, strings.TrimSuffix(filepath.Base(docPath), filepath.Ext(docPath))+".pdf")
	// 容器内以非 root（nobody）运行时，HOME 可能指向不可写目录，LibreOffice 首次启动
	// 需创建用户配置目录，失败会报 "User installation could not be completed"。
	// 这里显式指定可写的 UserInstallation 与 HOME，保证 headless 转换可用。
	userInstall := filepath.Join(outDir, ".lo_profile")
	cmd := exec.Command(soffice, "--headless",
		"-env:UserInstallation=file://"+filepath.ToSlash(userInstall),
		"--convert-to", "pdf", "--outdir", outDir, docPath)
	cmd.Env = append(os.Environ(), "HOME="+outDir)
	if err := cmd.Run(); err == nil {
		if _, err := os.Stat(out); err == nil {
			return out, "libreoffice"
		}
	}
	return "", ""
}

func findSoffice() string {
	if p, err := exec.LookPath("soffice"); err == nil {
		return p
	}
	if p, err := exec.LookPath("soffice.exe"); err == nil {
		return p
	}
	for _, cand := range []string{
		`C:\Program Files\LibreOffice\program\soffice.exe`,
		`C:\Program Files (x86)\LibreOffice\program\soffice.exe`,
	} {
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return ""
}

// extractDocxParagraphs 提取 docx 段落与表格行文本（简易布局兜底用）。
func extractDocxParagraphs(docPath string) ([]string, error) {
	// 调用 Python 脚本提取 docx 文本（python-docx 或宽松 XML 解析）
	script := filepath.Join(config.RootDir, "scripts", "docx_text.py")
	cmd := exec.Command(config.PythonCmd, script, docPath)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("docx 文本提取失败: %v", err)
	}
	var paras []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if s := strings.TrimSpace(line); s != "" {
			paras = append(paras, s)
		}
	}
	return paras, nil
}