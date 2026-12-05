package differ

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hellobchain/compare-go/internal/converter"
	"github.com/hellobchain/compare-go/internal/samples"
)

var tmpDir = filepath.Join(os.TempDir(), "cmp_test_go")

func runPair(t *testing.T, kind string) ([]Diff, float64) {
	t.Helper()
	p1, p2, err := samples.CreateSamplePair(kind)
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	os.MkdirAll(tmpDir, 0o755)
	d1, err := converter.Convert(p1, tmpDir, "t1")
	if err != nil {
		t.Fatalf("convert1: %v", err)
	}
	d2, err := converter.Convert(p2, tmpDir, "t2")
	if err != nil {
		t.Fatalf("convert2: %v", err)
	}
	return Compare(d1, d2)
}

func TestPDFPairDiffTypes(t *testing.T) {
	diffs, sim := runPair(t, "pdf")
	statuses := map[string]bool{}
	for _, d := range diffs {
		statuses[d.Status] = true
	}
	for _, s := range []string{"change", "delete", "insert"} {
		if !statuses[s] {
			t.Errorf("missing status %s", s)
		}
	}
	if sim <= 0 || sim >= 1 {
		t.Errorf("similarity out of range: %v", sim)
	}
}

func TestDocxFallbackLayout(t *testing.T) {
	p1, _, err := samples.CreateSamplePair("docx")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	os.MkdirAll(tmpDir, 0o755)
	d1, err := converter.Convert(p1, tmpDir, "t3")
	if err != nil {
		t.Fatalf("convert1: %v", err)
	}
	if len(d1.Pages) == 0 {
		t.Error("no pages")
	}
	if d1.RenderedBy != "word_com" && d1.RenderedBy != "libreoffice" && d1.RenderedBy != "simple_layout" {
		t.Errorf("unexpected rendered_by: %s", d1.RenderedBy)
	}
	diffs, _ := runPair(t, "docx")
	statuses := map[string]bool{}
	for _, d := range diffs {
		statuses[d.Status] = true
	}
	for _, s := range []string{"change", "delete", "insert"} {
		if !statuses[s] {
			t.Errorf("missing status %s", s)
		}
	}
}

func TestMixedPairSameDiffs(t *testing.T) {
	diffs, _ := runPair(t, "mixed")
	statuses := map[string]bool{}
	for _, d := range diffs {
		statuses[d.Status] = true
	}
	for _, s := range []string{"change", "delete", "insert"} {
		if !statuses[s] {
			t.Errorf("missing status %s", s)
		}
	}
}

func TestResultShape(t *testing.T) {
	p1, p2, err := samples.CreateSamplePair("pdf")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	os.MkdirAll(tmpDir, 0o755)
	d1, _ := converter.Convert(p1, tmpDir, "t4")
	d2, _ := converter.Convert(p2, tmpDir, "t5")
	diffs, sim := Compare(d1, d2)
	if sim <= 0 {
		t.Error("similarity should be > 0")
	}
	if len(diffs) == 0 {
		t.Error("no diffs")
	}
	d := diffs[0]
	if d.Index == 0 || d.Page1 == 0 || d.Page2 == 0 || d.Status == "" {
		t.Errorf("diff shape wrong: %+v", d)
	}
}