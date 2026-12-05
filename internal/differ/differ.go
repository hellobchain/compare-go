// Package differ 差异引擎：页对齐 + 行级 SequenceMatcher，行内再做词元级细分。
//
// 状态映射沿用上游：change（修改）/ delete（删除）/ insert（增加）。
// 行级对齐后，修改行对内在词元序列上细分，只标注真正变化的词元片段。
package differ

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/pmezard/go-difflib/difflib"

	"github.com/hellobchain/compare-go/internal/converter"
)

// StatusText 状态中文名。
var StatusText = map[string]string{"change": "修改", "delete": "删除", "insert": "增加"}

// MinEqualTokens 相邻差异片段间隔 ≤ N 个词元时合并为一个片段，避免碎片化。
const MinEqualTokens = 2

// tokenRe 词元：数字/字母串（含内部 ./:/% 连接）| 单个汉字 | 其他单字符。
var tokenRe = regexp.MustCompile(`[0-9A-Za-z]+(?:[./:%][0-9A-Za-z]+)*|[\x{3400}-\x{4dbf}\x{4e00}-\x{9fff}\x{f900}-\x{faff}]|.`)

// Diff 一条差异。
type Diff struct {
	Index      int         `json:"index"`
	Page1      int         `json:"page1"`
	Page2      int         `json:"page2"`
	Status     string      `json:"status"`
	StatusText string      `json:"status_text"`
	Text1      string      `json:"text1"`
	Text2      string      `json:"text2"`
	Ignored    int         `json:"ignored"`
	IsStamp    int         `json:"is_stamp"`
	Boxes1     [][4]float64 `json:"boxes1"`
	Boxes2     [][4]float64 `json:"boxes2"`
}

// token 词元及其字符区间。
type token struct {
	text string
	lo   int
	hi   int
}

// mergeBoxes 合并多个 bbox 为包络。
func mergeBoxes(boxes [][4]float64) [4]float64 {
	if len(boxes) == 0 {
		return [4]float64{}
	}
	x0, y0, x1, y1 := boxes[0][0], boxes[0][1], boxes[0][2], boxes[0][3]
	for _, b := range boxes[1:] {
		if b[0] < x0 {
			x0 = b[0]
		}
		if b[1] < y0 {
			y0 = b[1]
		}
		if b[2] > x1 {
			x1 = b[2]
		}
		if b[3] > y1 {
			y1 = b[3]
		}
	}
	return [4]float64{round2(x0), round2(y0), round2(x1), round2(y1)}
}

func round2(f float64) float64 {
	return float64(int(f*100+0.5)) / 100
}

func mkDiff(index, page1, page2 int, status, text1, text2 string,
	boxes1, boxes2 [][4]float64) Diff {
	return Diff{
		Index: index, Page1: page1, Page2: page2, Status: status,
		StatusText: StatusText[status], Text1: text1, Text2: text2,
		Ignored: 0, IsStamp: 0, Boxes1: boxes1, Boxes2: boxes2,
	}
}

// tokens 把行文本切为词元。
func tokens(text string) []token {
	var out []token
	for _, m := range tokenRe.FindAllStringIndex(text, -1) {
		out = append(out, token{text: text[m[0]:m[1]], lo: m[0], hi: m[1]})
	}
	return out
}

// segBoxes 行内 [c0, c1) 字符片段的 bbox 包络；无字符坐标时回退整行 bbox。
func segBoxes(line converter.Line, c0, c1 int) [][4]float64 {
	var boxes [][4]float64
	for i := c0; i < c1 && i < len(line.Chars); i++ {
		if b, ok := line.Chars[i][1].([]any); ok {
			boxes = append(boxes, anyToBox(b))
		}
	}
	if len(boxes) > 0 {
		return [][4]float64{mergeBoxes(boxes)}
	}
	return [][4]float64{line.BBox}
}

func anyToBox(v []any) [4]float64 {
	var b [4]float64
	for i := 0; i < 4 && i < len(v); i++ {
		b[i] = toFloat(v[i])
	}
	return b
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

// runesToStrings 把字符串转为单字符字符串数组（用于字符级 SequenceMatcher）。
func runesToStrings(s string) []string {
	out := make([]string, 0, len(s))
	for _, r := range s {
		out = append(out, string(r))
	}
	return out
}

// mergeClose 合并间隔过短的相邻差异片段。
func mergeClose(blocks []difflib.OpCode) []difflib.OpCode {
	var out []difflib.OpCode
	for _, op := range blocks {
		if op.Tag != 'e' && len(out) >= 2 && out[len(out)-1].Tag == 'e' &&
			out[len(out)-1].I2-out[len(out)-1].I1 <= MinEqualTokens &&
			out[len(out)-2].Tag != 'e' {
			// 合并前一个差异块与当前差异块（跳过中间的短 equal）
			prev := out[len(out)-2]
			out = out[:len(out)-2]
			out = append(out, difflib.OpCode{Tag: 'r', I1: prev.I1, I2: op.I1,
				J1: prev.J1, J2: op.J1})
		} else {
			out = append(out, op)
		}
	}
	return out
}

// tokenDiffs 修改行对的词元级细分。返回 (相似字符数, 差异片段)。
func tokenDiffs(la, lb converter.Line) (int, []Diff) {
	ta, tb := tokens(la.Text), tokens(lb.Text)
	taText := make([]string, len(ta))
	for i, t := range ta {
		taText[i] = t.text
	}
	tbText := make([]string, len(tb))
	for i, t := range tb {
		tbText[i] = t.text
	}
	sm := difflib.NewMatcherWithJunk(taText, tbText, false, nil)
	equalChars := 0
	var segs []Diff
	for _, op := range mergeClose(sm.GetOpCodes()) {
		if op.Tag == 'e' {
			for k := op.I1; k < op.I2; k++ {
				equalChars += utf8.RuneCountInString(ta[k].text)
			}
			continue
		}
		ca0, ca1 := 0, 0
		if op.I2 > op.I1 {
			ca0 = ta[op.I1].lo
			ca1 = ta[op.I2-1].hi
		} else {
			ca0 = len(la.Text)
			ca1 = ca0
		}
		cb0, cb1 := 0, 0
		if op.J2 > op.J1 {
			cb0 = tb[op.J1].lo
			cb1 = tb[op.J2-1].hi
		} else {
			cb0 = len(lb.Text)
			cb1 = cb0
		}
		segA, segB := la.Text[ca0:ca1], lb.Text[cb0:cb1]
		if segA == "" && segB == "" {
			continue
		}
		if segA != "" && segB != "" {
			// 修改片段内仍按字符级累积相似字符
			ra, rb := runesToStrings(segA), runesToStrings(segB)
			sm2 := difflib.NewMatcherWithJunk(ra, rb, false, nil)
			for _, mb := range sm2.GetMatchingBlocks() {
				equalChars += mb.Size
			}
		}
		status := "change"
		if segA == "" {
			status = "insert"
		} else if segB == "" {
			status = "delete"
		}
		segs = append(segs, mkDiff(0, 0, 0, status, segA, segB,
			segBoxes(la, ca0, ca1), segBoxes(lb, cb0, cb1)))
	}
	return equalChars, segs
}

// lineRef 全局行引用：携带所在页号与行号，用于跨页全局对齐后还原 page 信息。
type lineRef struct {
	page int
	line converter.Line
}

// flatten 把文档所有页的行拍平为全局序列（带页号）。
func flatten(doc *converter.ParsedDoc) []lineRef {
	var out []lineRef
	for _, p := range doc.Pages {
		for _, l := range p.Lines {
			out = append(out, lineRef{page: p.Index, line: l})
		}
	}
	return out
}

// Compare 输入两个 ParsedDoc，返回 (diffs, similarity)。
//
// 采用「全局行对齐」而非按页号对齐：真实合同页数可能不同、内容可能跨页错位，
// 按页号对齐会产生大量误报的 delete/insert。这里把两文档所有行拍平为全局序列，
// 用 SequenceMatcher 全局对齐，差异的 page 信息从行引用还原。
func Compare(doc1, doc2 *converter.ParsedDoc) ([]Diff, float64) {
	flat1, flat2 := flatten(doc1), flatten(doc2)
	lines1 := make([]string, len(flat1))
	for i, r := range flat1 {
		lines1[i] = r.line.Text
	}
	lines2 := make([]string, len(flat2))
	for i, r := range flat2 {
		lines2[i] = r.line.Text
	}

	var diffs []Diff
	equalChars, total1, total2 := 0, 0, 0
	for _, t := range lines1 {
		total1 += len([]rune(t))
	}
	for _, t := range lines2 {
		total2 += len([]rune(t))
	}

	sm := difflib.NewMatcherWithJunk(lines1, lines2, false, nil)
	for _, op := range sm.GetOpCodes() {
		switch op.Tag {
		case 'e':
			for k := op.I1; k < op.I2; k++ {
				equalChars += len([]rune(lines1[k]))
			}
		case 'r':
			pairs := op.I2 - op.I1
			if op.J2-op.J1 < pairs {
				pairs = op.J2 - op.J1
			}
			for k := 0; k < pairs; k++ {
				la, lb := flat1[op.I1+k].line, flat2[op.J1+k].line
				eq, segs := tokenDiffs(la, lb)
				equalChars += eq
				for _, s := range segs {
					s.Index = len(diffs) + 1
					s.Page1, s.Page2 = flat1[op.I1+k].page, flat2[op.J1+k].page
					diffs = append(diffs, s)
				}
			}
			if op.I2-op.I1 > pairs {
				var boxes [][4]float64
				for k := op.I1 + pairs; k < op.I2; k++ {
					boxes = append(boxes, flat1[k].line.BBox)
				}
				diffs = append(diffs, mkDiff(len(diffs)+1, flat1[op.I1+pairs].page,
					flat2[op.J1].page, "delete",
					strings.Join(lines1[op.I1+pairs:op.I2], " "), "",
					[][4]float64{mergeBoxes(boxes)}, nil))
			}
			if op.J2-op.J1 > pairs {
				var boxes [][4]float64
				for k := op.J1 + pairs; k < op.J2; k++ {
					boxes = append(boxes, flat2[k].line.BBox)
				}
				diffs = append(diffs, mkDiff(len(diffs)+1, flat1[op.I1].page,
					flat2[op.J1+pairs].page, "insert",
					"", strings.Join(lines2[op.J1+pairs:op.J2], " "),
					nil, [][4]float64{mergeBoxes(boxes)}))
			}
		case 'd':
			var boxes [][4]float64
			for k := op.I1; k < op.I2; k++ {
				boxes = append(boxes, flat1[k].line.BBox)
			}
			diffs = append(diffs, mkDiff(len(diffs)+1, flat1[op.I1].page,
				flat2[op.J1].page, "delete",
				strings.Join(lines1[op.I1:op.I2], " "), "",
				[][4]float64{mergeBoxes(boxes)}, nil))
		case 'i':
			var boxes [][4]float64
			for k := op.J1; k < op.J2; k++ {
				boxes = append(boxes, flat2[k].line.BBox)
			}
			diffs = append(diffs, mkDiff(len(diffs)+1, flat1[op.I1].page,
				flat2[op.J1].page, "insert",
				"", strings.Join(lines2[op.J1:op.J2], " "),
				nil, [][4]float64{mergeBoxes(boxes)}))
		}
	}

	denom := max(total2, total1)
	if denom == 0 {
		denom = 1
	}
	similarity := float64(equalChars) / float64(denom)
	return diffs, similarity
}

// Counts 差异计数。
type Counts struct {
	Total   int `json:"total"`
	Ignored int `json:"ignored"`
	Change  int `json:"change"`
	Delete  int `json:"delete"`
	Insert  int `json:"insert"`
	Stamp   int `json:"stamp"`
}

// ComputeCounts 计算差异计数。
func ComputeCounts(diffs []Diff) Counts {
	c := Counts{}
	for _, d := range diffs {
		if d.Ignored != 0 {
			c.Ignored++
			continue
		}
		c.Total++
		switch d.Status {
		case "change":
			c.Change++
		case "delete":
			c.Delete++
		case "insert":
			c.Insert++
		}
	}
	return c
}