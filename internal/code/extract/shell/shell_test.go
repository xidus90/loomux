package shell_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/shell"
	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/model"
)

func read(t *testing.T, src string) extract.Result {
	t.Helper()
	r, err := shell.File("ci/a.sh", src)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// calls are the call edges as "source name line", the file as "-".
func calls(r extract.Result) []string {
	var out []string
	for _, e := range r.Edges {
		if e.Relation == model.RelationCalls {
			src := "-"
			if len(e.Source) > len("ci/a.sh#") {
				src = string(e.Source)[len("ci/a.sh#"):]
			}
			out = append(out, fmt.Sprintf("%s %s L%d", src, e.Name, e.Line))
		}
	}
	return out
}

func same(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %q\nwant %q", what, got, want)
	}
}

func TestLanguage(t *testing.T) {
	l := shell.Language{}
	if l.Name() != "shell" || l.Version() != "shell/1@"+treesitter.Parser || !slices.Equal(l.Extensions(), []string{".bash", ".sh"}) {
		t.Errorf("%s %s %v", l.Name(), l.Version(), l.Extensions())
	}
	r, err := l.File("a.sh", "")
	if err != nil || len(r.Nodes) != 1 || r.Language != "shell" || r.ParseErrors != 0 {
		t.Errorf("an empty script: %+v, %v", r, err)
	}
}

func TestFunctionsOfBothForms(t *testing.T) {
	r := read(t, `#!/bin/sh
f() { echo hi; }
function g { :; }
function h() ( : )
do.it-now::fast()
{
	:
}
if true; then k() { :; }; fi
outer() {
	inner() { :; }
}
f() if true; then :; fi
`)
	var got []string
	for _, n := range r.Nodes[1:] {
		if n.Kind != "function" || !n.Exported || n.Owner != "" {
			t.Errorf("node %+v", n)
		}
		got = append(got, fmt.Sprintf("%s %s %s", n.ID, n.Span, n.Signature))
	}
	same(t, "nodes", got, []string{
		"ci/a.sh#f L2-L2 f()",
		"ci/a.sh#g L3-L3 function g",
		"ci/a.sh#h L4-L4 function h()",
		"ci/a.sh#do.it-now::fast L5-L8 do.it-now::fast()",
		"ci/a.sh#k L9-L9 k()",
		"ci/a.sh#outer L10-L12 outer()",
		"ci/a.sh#inner L11-L11 inner()",
		"ci/a.sh#f~2 L13-L13 f()",
	})
	for i, e := range r.Edges[:8] {
		if e.Relation != model.RelationContains || e.Source != "ci/a.sh" || e.TargetID != r.Nodes[i+1].ID {
			t.Errorf("contains edge %+v", e)
		}
	}
	if r.ParseErrors != 0 {
		t.Errorf("%d parse errors", r.ParseErrors)
	}
}

func TestCallsBelongToTheInnermostFunction(t *testing.T) {
	r := read(t, `main() {
	a "$(b)"
	in() { c; }
	if ! d; then e | f && g; fi
}
main "$@"
x=$(h)
X=1 i
"j" 'k'
cat <<EOF
$(l)
EOF
time m
trap n EXIT
trap 'o $?' INT
trap
`)
	same(t, "calls", calls(r), []string{
		"main a L2", "main b L2", "in c L3", "main d L4", "main e L4", "main f L4", "main g L4",
		"- main L6", "- h L7", "- i L8", "- j L9", "- cat L10", "- l L11", "- time L13", "- m L13",
		"- trap L14", "- n L14", "- trap L15", "- trap L16",
	})
}

func TestWhatIsNoCall(t *testing.T) {
	r := read(t, `if (( f )); then :; fi
(( f && g ))
$f x
"$f" x
"a b" x
> out
x=1
[ f ]
[[ f == g ]]
`)
	same(t, "calls", calls(r), []string{"- : L1"})
}

func TestImports(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		// Sourced files.
		{". ./lib.sh", "source ./lib.sh"},
		{"source lib.sh arg", "source lib.sh"},
		{`. "lib/b c.sh"`, "source lib/b c.sh"},
		{`. 'lib.sh'`, "source lib.sh"},
		{`. ./my\ lib.sh`, "source ./my lib.sh"},
		{". -- lib.sh", "source lib.sh"},
		{"[ -f lib.sh ] && . lib.sh || exit 1", "source lib.sh"},
		{"source -p dir lib.sh", ""},
		{".", ""},
		{`. ""`, ""},
		// Scripts that run.
		{"./x.sh a", "run ./x.sh"},
		{"X=1 ci/x.sh", "run ci/x.sh"},
		{"sh x.sh a", "run x.sh"},
		{"/bin/bash -eu -o pipefail x.sh", "run x.sh"},
		{"bash +O extglob --norc --rcfile rc -- x.sh", "run x.sh"},
		{"bash --", ""},
		{"bash", ""},
		{"bash -ec x.sh", ""},
		{"bash -s x.sh", ""},
		{"exec sh ./x.sh", "run ./x.sh"},
		{"env -i A=1 bash x.sh", "run x.sh"},
		{"sudo -u root sh x.sh", ""},
		{"time sh x.sh", "run x.sh"},
		{"exec", ""},
		{"exec 3>&1", ""},
		{"echo ./x.sh", ""},
		// Expansions.
		{`. "$DIR/lib.sh"`, ""},
		{`"$bin" x`, ""},
		{`sh "x-$1.sh"`, ""},
		{`. "a $(b)"`, ""},
		{`. <(gen)`, ""},
		{`. "$(dirname "$0") $(dirname "$0")"`, ""},
		// The script's own directory.
		{`. "$(dirname "$0")/lib.sh"`, "source ${0%/*}/lib.sh"},
		{`. "$(dirname -- "$0")"/lib.sh`, "source ${0%/*}/lib.sh"},
		{". $(dirname $0)/lib.sh", "source ${0%/*}/lib.sh"},
		{". `dirname $0`/lib.sh", "source ${0%/*}/lib.sh"},
		{`sh "${0%/*}/x.sh"`, "run ${0%/*}/x.sh"},
		{`. "${BASH_SOURCE%/*}/lib.sh"`, "source ${0%/*}/lib.sh"},
		{`"$(dirname "${BASH_SOURCE[0]}")/x.sh"`, "run ${0%/*}/x.sh"},
		{`. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib.sh"`, "source ${0%/*}/lib.sh"},
		{`. "$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd -P )/lib.sh"`, "source ${0%/*}/lib.sh"},
		{`. "$(cd "$(dirname "$0")/.." && pwd)/lib.sh"`, "source ${0%/*}/../lib.sh"},
		{`. "$(dirname "$(dirname "$0")")/lib.sh"`, "source ${0%/*}/../lib.sh"},
		{`. "$(cd "$(dirname "$0")" || pwd)/lib.sh"`, ""},
		{`. "$(cd "$(dirname "$0")" && ls)/lib.sh"`, ""},
		{`. "$(cd /etc && pwd)/lib.sh"`, ""},
		{`. "$(cd && pwd)/lib.sh"`, ""},
		{`. "$({ cd x; } && pwd)/lib.sh"`, ""},
		{`. "$(dirname "$1")/lib.sh"`, ""},
		{`. "$(dirname a b)/lib.sh"`, ""},
		{`. "$(git rev-parse --show-toplevel)/lib.sh"`, ""},
		{`. "$(a; b)/lib.sh"`, ""},
		{`. "$(>x)/lib.sh"`, ""},
	} {
		r := read(t, c.src+"\n")
		got, edge := "", ""
		for _, i := range r.Imports {
			got += i.Kind + " " + i.Path
		}
		for _, e := range r.Edges {
			if e.Relation == model.RelationImports {
				edge += e.Specifier
				if e.Source != "ci/a.sh" || e.Line != 1 || e.File != "ci/a.sh" {
					t.Errorf("%s: edge %+v", c.src, e)
				}
			}
		}
		if got != c.want || len(r.Imports) > 0 && edge != r.Imports[0].Path {
			t.Errorf("%s: import %q, edge %q; want %q", c.src, got, edge, c.want)
		}
	}
}

func TestAVariableHoldsTheOwnDirectoryWhenItIsSetOnce(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{`D="$(cd "$(dirname "$0")" && pwd)"`, "${0%/*}/x"},
		{`readonly D=$(dirname "$0")`, "${0%/*}/x"},
		{`B="$(dirname "$0")"; D="$B/.."`, "${0%/*}/../x"},
		{`B="$(dirname "$0")"; D="$(dirname "$B")"`, "${0%/*}/../x"},
		{`D="$(dirname "$0")"; D=/other`, ""},
		{`D="$(dirname "$0")"; for D in a b; do :; done`, ""},
		{`D+="$(dirname "$0")"`, ""},
		{"D=/etc", ""},
		{"D=", ""},
		{`D="${D:-$(dirname "$0")}"`, ""},
	} {
		r := read(t, c.src+"\n. \"$D/x\"\n")
		got := ""
		for _, i := range r.Imports {
			got += i.Path
		}
		if got != c.want {
			t.Errorf("%s: import %q, want %q", c.src, got, c.want)
		}
	}
}

func TestTheFormsTheGrammarLacksKeepTheirFunction(t *testing.T) {
	r := read(t, `g() {
	x=${ f; }
	y="${| REPLY=$(h); }"
	coproc W { i; }
	j
}
last() { k; }
`)
	same(t, "calls", calls(r), []string{"g f L2", "g h L3", "g i L4", "g j L5", "last k L7"})
	if r.ParseErrors != 0 || r.Nodes[1].Span != "L1-L6" || !strings.Contains(r.Nodes[1].BodyText, "x=${ f; }") {
		t.Errorf("%d parse errors, %+v", r.ParseErrors, r.Nodes[1])
	}
}

// A regular expression that opens with a group and goes on quoted is beyond
// the grammar, which gives up on everything from there on.
const rejected = "two() {\n\t[[ $a =~ (^|:)\"$b\" ]]\n}\n"

func TestAnErrorCostsNoOtherFunction(t *testing.T) {
	r := read(t, "D=$(dirname \"$0\")\none() { :; }\n"+rejected+
		"cat <<-'EOF'\n\ttext\nno() { :; }\n\tEOF\necho $((1<<n))\nfunction three {\n\tone\n}\nfour () { :; }\n. x.sh\n. $D/y.sh\n")
	var got []string
	for _, n := range r.Nodes[1:] {
		got = append(got, string(n.ID)+" "+string(n.Span))
	}
	same(t, "nodes", got, []string{"ci/a.sh#one L2-L2", "ci/a.sh#three L11-L13", "ci/a.sh#four L14-L14"})
	same(t, "calls", calls(r), []string{"- dirname L1", "one : L2", "three one L12", "four : L14", "- . L15", "- . L16"})
	// Whether D is set once is not known.
	if r.ParseErrors == 0 || len(r.Imports) != 1 || r.Imports[0].Path != "x.sh" {
		t.Errorf("%d parse errors, imports %v", r.ParseErrors, r.Imports)
	}
}

func TestAnErrorWithNoFunctionAfterItLeavesTheTree(t *testing.T) {
	r := read(t, "D=$(dirname \"$0\")\n. $D/x.sh\none() { :; }\n"+
		"case $x in\n*\"\\\"r\\\":\\\"${r}\\\"\"*\"b\"*) p ;;\nesac\n")
	if r.ParseErrors == 0 || len(r.Nodes) != 2 || len(r.Imports) != 1 {
		t.Errorf("%d parse errors, %d nodes, imports %v", r.ParseErrors, len(r.Nodes), r.Imports)
	}
}

func TestRejectedTextGivesNothing(t *testing.T) {
	r := read(t, "r() for i in a; do f; done\ng() { h; }\n")
	if r.ParseErrors == 0 {
		t.Error("no parse error: the grammar reads a for loop as a body now")
	}
	if n := r.Nodes[len(r.Nodes)-1]; n.ID != "ci/a.sh#g" {
		t.Errorf("last node %s, want g", n.ID)
	}
}
