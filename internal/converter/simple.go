package converter

import (
	"os"
	"path/filepath"

	"github.com/go-pdf/fpdf"

	"github.com/hellobchain/compare-go/internal/config"
)

// FindCJKFont 返回可用的中文字体：优先项目 fonts/ 目录，其次 Windows 系统字体。
func FindCJKFont() string {
	for _, name := range []string{"msyh.ttc", "simsun.ttc", "simhei.ttf"} {
		p := filepath.Join(config.FontsDir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	for _, p := range []string{
		`C:\Windows\Fonts\msyh.ttc`, `C:\Windows\Fonts\simsun.ttc`,
		`C:\Windows\Fonts\simhei.ttf`, `C:\Windows\Fonts\msyh.ttf`,
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// AddCJKFont 向 fpdf 注册中文字体（直接加载 TTF，无需 makefont 定义文件）。
// 返回是否成功注册（无中文字体时返回 false，调用方回退标准字体）。
func AddCJKFont(pdf *fpdf.Fpdf) bool {
	fontPath := FindCJKFont()
	if fontPath == "" {
		return false
	}
	pdf.SetFontLocation(filepath.Dir(fontPath))
	pdf.AddUTF8Font("cjk", "", filepath.Base(fontPath))
	return true
}

// renderTextToPDF 段落文本按简易版式写入 A4 PDF（页面图与 bbox 由此产出）。
func renderTextToPDF(paragraphs []string, outPDF string) error {
	pdf := fpdf.New("P", "pt", "A4", "")
	pdf.SetAutoPageBreak(true, 60)
	pdf.AddPage()

	cjk := AddCJKFont(pdf)
	if cjk {
		pdf.SetFont("cjk", "", 11)
	} else {
		pdf.SetFont("Helvetica", "", 11)
	}

	for _, para := range paragraphs {
		pdf.MultiCell(0, 19, para, "", "L", false)
		pdf.Ln(4)
	}
	return pdf.OutputFileAndClose(outPDF)
}