// Package samples 样例生成：现场生成含修改/删除/增加差异的合同样例文件对。
package samples

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-pdf/fpdf"
	"github.com/gomutex/godocx"

	"github.com/hellobchain/compare-go/internal/converter"
)

// Sample 样例描述。
type Sample struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

// Samples 样例列表。
var Samples = []Sample{
	{Kind: "pdf", Label: "PDF 样例（购销合同，含修改/删除/增加差异）"},
	{Kind: "docx", Label: "Word 样例（.docx，同上）"},
	{Kind: "mixed", Label: "混合样例（PDF 标准 ↔ Word 比对）"},
}

var doc1Lines = []string{
	"购销合同",
	"合同编号：HT-2026-001",
	"甲方（购方）：北京某某科技有限公司",
	"乙方（供方）：上海某某设备有限公司",
	"签订日期：2026年12月1日",
	"一、产品名称：工业级智能传感器",
	"二、产品型号：S-3000 型",
	"三、产品数量：100 台",
	"四、单价：人民币 2,950 元/台",
	"五、总金额：人民币 295,000 元",
	"六、交货日期：2026年12月20日前",
	"七、交货地点：北京市海淀区中关村软件园 8 号楼",
	"八、付款方式：签约后 10 个工作日内电汇支付",
	"九、质量标准：符合国家 GB/T 标准及行业标准",
	"十、验收方式：货到后 7 日内验收，逾期视为合格",
	"十一、违约责任：任一方违约应支付合同总额 5% 的违约金",
	"十二、争议解决：协商不成，提交北京仲裁委员会仲裁",
	"十三、本合同一式两份，双方各执一份，具有同等法律效力",
}

var doc2Lines = []string{
	"购销合同",
	"合同编号：HT-2026-001",
	"甲方（购方）：北京某某科技有限公司",
	"乙方（供方）：上海某某设备有限公司",
	"签订日期：2026年12月3日",
	"一、产品名称：工业级智能传感器",
	"二、产品型号：S-5000 型",
	"三、产品数量：120 台",
	"四、单价：人民币 2,880 元/台",
	"五、总金额：人民币 345,600 元",
	"六、交货日期：2026年12月25日前",
	"七、交货地点：北京市海淀区中关村软件园 8 号楼",
	"八、付款方式：签约后 10 个工作日内电汇支付",
	"十、验收方式：货到后 7 日内验收，逾期视为合格",
	"十一、违约责任：任一方违约应支付合同总额 8% 的违约金",
	"十二、争议解决：协商不成，提交上海仲裁委员会仲裁",
	"十二点五、保密义务：双方对本合同内容负有保密责任",
	"十三、本合同一式两份，双方各执一份，具有同等法律效力",
}

// writePDF 用 fpdf 生成样例 PDF。
func writePDF(lines []string, out string) error {
	pdf := fpdf.New("P", "pt", "A4", "")
	pdf.AddPage()
	cjk := converter.AddCJKFont(pdf)
	y := 50.0
	for i, text := range lines {
		size := 11.0
		if i == 0 {
			size = 16
		}
		if cjk {
			pdf.SetFont("cjk", "", size)
		} else {
			pdf.SetFont("Helvetica", "", size)
		}
		pdf.SetXY(60, y)
		pdf.Cell(0, 20, text)
		if i == 0 {
			y += 24
		} else {
			y += 20
		}
	}
	return pdf.OutputFileAndClose(out)
}

// writeDocx 用 godocx 生成样例 docx。
func writeDocx(lines []string, out string) error {
	doc, err := godocx.NewDocument()
	if err != nil {
		return err
	}
	for i, text := range lines {
		p := doc.AddParagraph(text)
		if i == 0 {
			p.AddRun().Bold(true)
		}
	}
	return doc.SaveTo(out)
}

// CreateSamplePair 返回 (标准文件, 比对文件) 两个临时路径。kind: pdf / docx / mixed。
func CreateSamplePair(kind string) (string, string, error) {
	tmp, err := os.MkdirTemp("", "cmp_sample_")
	if err != nil {
		return "", "", err
	}
	switch kind {
	case "pdf":
		p1 := filepath.Join(tmp, "购销合同_标准版.pdf")
		p2 := filepath.Join(tmp, "购销合同_比对版.pdf")
		if err := writePDF(doc1Lines, p1); err != nil {
			return "", "", err
		}
		if err := writePDF(doc2Lines, p2); err != nil {
			return "", "", err
		}
		return p1, p2, nil
	case "docx":
		p1 := filepath.Join(tmp, "购销合同_标准版.docx")
		p2 := filepath.Join(tmp, "购销合同_比对版.docx")
		if err := writeDocx(doc1Lines, p1); err != nil {
			return "", "", err
		}
		if err := writeDocx(doc2Lines, p2); err != nil {
			return "", "", err
		}
		return p1, p2, nil
	case "mixed":
		p1 := filepath.Join(tmp, "购销合同_标准版.pdf")
		p2 := filepath.Join(tmp, "购销合同_比对版.docx")
		if err := writePDF(doc1Lines, p1); err != nil {
			return "", "", err
		}
		if err := writeDocx(doc2Lines, p2); err != nil {
			return "", "", err
		}
		return p1, p2, nil
	default:
		return "", "", fmt.Errorf("UNSUPPORTED_KIND: %s", kind)
	}
}