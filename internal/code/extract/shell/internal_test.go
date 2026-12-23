package shell

import (
	"strings"
	"testing"
)

func TestFileReportsAParseFailure(t *testing.T) {
	// The Bash grammar builds a tree from any input; only a missing grammar
	// makes the parse itself fail.
	_, err := file(nil, "a.sh", "f() { :; }\n")
	if err == nil || !strings.Contains(err.Error(), "parse a.sh") {
		t.Errorf("file(nil grammar) = %v, want an error naming the file", err)
	}
}

func TestMaskKeepsEveryOffset(t *testing.T) {
	for src, want := range map[string]string{
		"x=${ f; }":                     "x=$( f; )",
		"x=${| REPLY=1; }":              "x=$(  REPLY=1; )",
		"x=${\tf; }":                    "x=$(\tf; )",
		"x=${\nf\n}":                    "x=$(\nf\n)",
		"x=${ a ${ b; }; }":             "x=$( a $( b; ); )",
		"x=${ { a; }; }":                "x=$( { a; }; )",
		`x=${ a "}" '}' \} "\"}"; }`:    `x=$( a "}" '}' \} "\"}"; )`,
		"x=${ f":                        "x=${ f",
		`x=${ "f`:                       `x=${ "f`,
		"x=${y} ${#y} ${y:-a}":          "x=${y} ${#y} ${y:-a}",
		"${":                            "${",
		"":                              "",
		"coproc W { f; }":               "         { f; }",
		"a; coproc { f; }":              "a;        { f; }",
		"  coproc W ( f )":              "           ( f )",
		"coproc f; { g; }":              "coproc f; { g; }",
		"echo coproc W { f; }":          "echo coproc W { f; }",
		"g() { coproc W { f; }; f; }\n": "g() {          { f; }; f; }\n",
	} {
		if got := string(mask([]byte(src))); got != want {
			t.Errorf("mask(%q) = %q, want %q", src, got, want)
		}
	}
}
