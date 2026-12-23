package embed

import (
	"errors"
	"testing"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/model"
)

func TestReadPicksTheExtractor(t *testing.T) {
	for lang, src := range map[string]string{
		"javascript": "function f() {}\n",
		"typescript": "interface F {}\n",
		"css":        ".f { color: red; }\n",
		"scss":       "@mixin f { color: red; }\n",
	} {
		r, err := Read(lang, "p", src)
		if err != nil || r.Language != lang || len(r.Nodes) != 1 {
			t.Errorf("Read(%s) = %q, %d nodes, %v; want one node", lang, r.Language, len(r.Nodes), err)
		}
	}
}

func TestPartsMintsIDsOnceAndPointsAtThem(t *testing.T) {
	src := "function f() {}|function f() {}"
	parts := []Part{{Lang: "javascript", Spans: [][2]int{{0, 15}}}, {Lang: "css"}, {Lang: "typescript", Spans: [][2]int{{16, 31}}}}
	read := func(lang, rel, source string) (extract.Result, error) {
		r, err := Read(lang, rel, source)
		r.Exports = append(r.Exports, extract.Export{Name: "f", Target: r.Nodes[0].ID})
		return r, err
	}
	got, err := Parts("p", src, parts, map[string]bool{"p#f": true}, read)
	if err != nil || len(got) != 2 {
		t.Fatalf("Parts = %d parts, %v; want 2, the empty one left out", len(got), err)
	}
	for i, want := range []model.NodeID{"p#f~2", "p#f~3"} {
		r := got[i]
		if r.Nodes[0].ID != want || r.Exports[len(r.Exports)-1].Target != want || r.Edges[0].Source != "p" || r.Edges[0].TargetID != want {
			t.Errorf("part %d = %+v, want id %s throughout", i, r, want)
		}
	}
}

func TestCoveredAreTheLinesOfTheDefinitions(t *testing.T) {
	got := Covered([]extract.Result{
		{Nodes: []model.Node{{Span: "L2-L3"}, {Span: "L3-L3"}}}, {}, {Nodes: []model.Node{{Span: "L6-L6"}}},
	})
	if len(got) != 3 || !got[2] || !got[3] || !got[6] {
		t.Errorf("Covered = %v, want lines 2, 3 and 6", got)
	}
}

func TestPartsReportsAFailingPart(t *testing.T) {
	broken := errors.New("broken")
	_, err := Parts("p", "x", []Part{{Lang: "css", Spans: [][2]int{{0, 1}}}}, map[string]bool{}, func(string, string, string) (extract.Result, error) { return extract.Result{}, broken })
	if !errors.Is(err, broken) {
		t.Errorf("Parts = %v, want the part's error", err)
	}
}

func TestMask(t *testing.T) {
	src := "<s>ab\r\ncd</s>\n<s>e</s>"
	for _, c := range []struct {
		sep  byte
		want string
	}{
		{';', "   ab\r\ncd;   \n   e;   "},
		{0, "   ab\r\ncd    \n   e    "},
	} {
		if got := Mask(src, [][2]int{{3, 9}, {17, 18}}, c.sep); got != c.want {
			t.Errorf("Mask(sep %q) = %q, want %q", c.sep, got, c.want)
		}
	}
	// Line breaks outside the spans stay; a span that runs to the end has
	// no byte after it for sep.
	if got := Mask("a\r\nb<s>cd", [][2]int{{7, 9}}, ';'); got != " \r\n    cd" {
		t.Errorf("Mask(to the end) = %q", got)
	}
}
