package exporter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hellobchain/compare-go/internal/converter"
	"github.com/hellobchain/compare-go/internal/differ"
	"github.com/hellobchain/compare-go/internal/samples"
)

func TestExporters(t *testing.T) {
	p1, p2, err := samples.CreateSamplePair("pdf")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	tmp := filepath.Join(os.TempDir(), "cmp_export_test")
	os.MkdirAll(tmp, 0o755)
	d1, _ := converter.Convert(p1, tmp, "t6")
	d2, _ := converter.Convert(p2, tmp, "t7")
	diffs, sim := differ.Compare(d1, d2)

	result := map[string]any{
		"task_id":       "task_y",
		"similarity":    sim,
		"standard_name": d1.Name,
		"compare_name":  d2.Name,
		"counts":        map[string]any{"total": 10, "ignored": 0, "change": 8, "delete": 1, "insert": 1, "stamp": 0},
	}
	var diffList []any
	for _, d := range diffs {
		diffList = append(diffList, map[string]any{
			"index": d.Index, "status": d.Status, "status_text": d.StatusText,
			"page1": d.Page1, "page2": d.Page2, "text1": d.Text1, "text2": d.Text2,
			"ignored": d.Ignored,
		})
	}
	result["diff_list"] = diffList

	if err := ExportExcel(result, filepath.Join(tmp, "r.xlsx")); err != nil {
		t.Fatalf("excel: %v", err)
	}
	if err := ExportWord(result, filepath.Join(tmp, "r.docx")); err != nil {
		t.Fatalf("word: %v", err)
	}
	if err := ExportPDF(result, filepath.Join(tmp, "r.pdf")); err != nil {
		t.Fatalf("pdf: %v", err)
	}
	for _, name := range []string{"r.xlsx", "r.docx", "r.pdf"} {
		fi, err := os.Stat(filepath.Join(tmp, name))
		if err != nil {
			t.Fatalf("stat %s: %v", name, err)
		}
		if fi.Size() <= 0 {
			t.Errorf("%s empty", name)
		}
	}
}