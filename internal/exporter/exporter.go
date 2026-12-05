// Package exporter 差异报告导出：Excel（excelize）/ Word（unioffice）/ PDF（fpdf）。
package exporter

import (
	"fmt"
	"strconv"

	"github.com/go-pdf/fpdf"
	"github.com/gomutex/godocx"
	"github.com/xuri/excelize/v2"

	"github.com/hellobchain/compare-go/internal/converter"
)

// Headers 表头。
var Headers = []string{"序号", "类型", "标准页", "比对页", "标准文本", "比对文本", "是否忽略"}

// statusFill 状态对应的填充色。
var statusFill = map[string]string{"change": "FFF4D6", "delete": "FDE2E2", "insert": "DFF7F6"}

// summary 生成报告摘要。
func summary(result map[string]any) string {
	sim := toFloat(result["similarity"]) * 100
	counts := result["counts"].(map[string]any)
	return fmt.Sprintf("标准文档：%v    比对文档：%v    比对相似度：%.2f%%    差异总数：%v",
		result["standard_name"], result["compare_name"], sim, counts["total"])
}

// ExportExcel 导出 Excel 报告。
func ExportExcel(result map[string]any, outPath string) error {
	f := excelize.NewFile()
	sheet := "差异报告"
	f.SetSheetName("Sheet1", sheet)

	f.SetCellValue(sheet, "A1", "合同差异报告")
	f.SetCellValue(sheet, "A2", summary(result))
	for i, h := range Headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 4)
		f.SetCellValue(sheet, cell, h)
	}

	diffs := result["diff_list"].([]any)
	for r, d := range diffs {
		dm := d.(map[string]any)
		row := r + 5
		vals := []any{dm["index"], dm["status_text"], dm["page1"], dm["page2"],
			dm["text1"], dm["text2"], "是"}
		if toInt(dm["ignored"]) == 0 {
			vals[6] = "否"
		}
		for c, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(c+1, row)
			f.SetCellValue(sheet, cell, v)
		}
		// 填充色
		if fill, ok := statusFill[dm["status"].(string)]; ok {
			style, _ := f.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern",
				Color: []string{fill}, Pattern: 1}})
			start, _ := excelize.CoordinatesToCellName(1, row)
			end, _ := excelize.CoordinatesToCellName(7, row)
			f.SetCellStyle(sheet, start, end, style)
		}
	}

	widths := []float64{8, 10, 10, 10, 45, 45, 10}
	for i, w := range widths {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, w)
	}
	return f.SaveAs(outPath)
}

// ExportWord 导出 Word 报告。
func ExportWord(result map[string]any, outPath string) error {
	doc, err := godocx.NewDocument()
	if err != nil {
		return err
	}
	doc.AddHeading("合同差异报告", 0)
	doc.AddParagraph(summary(result))

	table := doc.AddTable()
	row := table.AddRow()
	for _, h := range Headers {
		cell := row.AddCell()
		cell.AddParagraph(h).AddRun().Bold(true)
	}

	diffs := result["diff_list"].([]any)
	for _, d0 := range diffs {
		dm := d0.(map[string]any)
		ignored := "否"
		if toInt(dm["ignored"]) != 0 {
			ignored = "是"
		}
		vals := []string{fmt.Sprintf("%v", dm["index"]), fmt.Sprintf("%v", dm["status_text"]),
			fmt.Sprintf("%v", dm["page1"]), fmt.Sprintf("%v", dm["page2"]),
			fmt.Sprintf("%v", dm["text1"]), fmt.Sprintf("%v", dm["text2"]), ignored}
		row := table.AddRow()
		for _, v := range vals {
			row.AddCell().AddParagraph(v)
		}
	}
	return doc.SaveTo(outPath)
}

// ExportPDF 导出 PDF 报告（A4 表格）。
func ExportPDF(result map[string]any, outPath string) error {
	pdf := fpdf.New("P", "pt", "A4", "")
	pdf.SetAutoPageBreak(true, 40)
	pdf.AddPage()
	cjk := converter.AddCJKFont(pdf)

	// 标题
	if cjk {
		pdf.SetFont("cjk", "", 15)
	} else {
		pdf.SetFont("Helvetica", "", 15)
	}
	pdf.Cell(0, 20, "合同差异报告")
	pdf.Ln(24)

	// 摘要
	if cjk {
		pdf.SetFont("cjk", "", 9)
	} else {
		pdf.SetFont("Helvetica", "", 9)
	}
	pdf.MultiCell(0, 14, summary(result), "", "L", false)
	pdf.Ln(6)

	// 表头
	widths := []float64{34, 46, 40, 40, 190, 190, 40}
	drawRow(pdf, Headers, widths, true, cjk)
	pdf.Ln(2)

	diffs := result["diff_list"].([]any)
	for _, d0 := range diffs {
		dm := d0.(map[string]any)
		ignored := "否"
		if toInt(dm["ignored"]) != 0 {
			ignored = "是"
		}
		cells := []string{fmt.Sprintf("%v", dm["index"]), fmt.Sprintf("%v", dm["status_text"]),
			fmt.Sprintf("%v", dm["page1"]), fmt.Sprintf("%v", dm["page2"]),
			fmt.Sprintf("%v", dm["text1"]), fmt.Sprintf("%v", dm["text2"]), ignored}
		drawRow(pdf, cells, widths, false, cjk)
		pdf.Ln(2)
	}
	return pdf.OutputFileAndClose(outPath)
}

func drawRow(pdf *fpdf.Fpdf, cells []string, widths []float64, bold, cjk bool) {
	size := 9.0
	if bold {
		size = 9
	} else {
		size = 8.5
	}
	if cjk {
		pdf.SetFont("cjk", "", size)
	} else {
		pdf.SetFont("Helvetica", "", size)
	}
	x := pdf.GetX()
	for i, txt := range cells {
		pdf.SetX(x)
		pdf.CellFormat(widths[i], 20, truncate(pdf, txt, widths[i]-8), "", 0, "L", false, 0, "")
		x += widths[i]
	}
	pdf.Ln(22)
}

func truncate(pdf *fpdf.Fpdf, s string, maxW float64) string {
	if pdf.GetStringWidth(s) <= maxW {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		if pdf.GetStringWidth(string(runes)) <= maxW {
			return string(runes)
		}
	}
	return ""
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	}
	return 0
}

func toInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case string:
		i, _ := strconv.Atoi(n)
		return i
	}
	return 0
}