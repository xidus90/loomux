package resolve_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/python"
	"github.com/xidus90/loomux/internal/code/extract/shell"
	"github.com/xidus90/loomux/internal/code/model"
	"github.com/xidus90/loomux/internal/code/resolve"
)

// shellEdges is every edge but containment of a tree of scripts, as
// "source relation target Lline".
func shellEdges(t *testing.T, tree map[string]string, more ...extract.Result) []string {
	t.Helper()
	files := more
	for p, src := range tree {
		r, err := shell.File(p, src)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, r)
	}
	var out []string
	for _, e := range validated(t, resolve.Graph(files, nil, stamp)).Edges {
		if e.Relation != model.RelationContains {
			if e.Confidence != model.ConfidenceExtracted {
				t.Errorf("edge %+v is not extracted", e)
			}
			out = append(out, fmt.Sprintf("%s %s %s L%d", e.Source, e.Relation, e.Target, e.Line))
		}
	}
	slices.Sort(out)
	return out
}

func wantShell(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("edges %q\nwant  %q", got, want)
	}
}

func TestShellCallsReachTheNearestSourcedFunction(t *testing.T) {
	wantShell(t, shellEdges(t, map[string]string{
		"main.sh":  ". lib/a.sh\nown() { :; }\nrun() { own; near; far; both; grep; }\nrun\n",
		"lib/a.sh": ". \"$(dirname \"$0\")/b.sh\"\nnear() { far; }\nown() { :; }\n",
		// A cycle back to a.sh ends.
		"lib/b.sh": ". lib/a.sh\nfar() { near; }\nnear() { :; }\nboth() { :; }\nboth() { :; }\n",
	}),
		"lib/a.sh imports lib/b.sh L1",
		"lib/a.sh#near calls lib/b.sh#far L2",
		"lib/b.sh imports lib/a.sh L1",
		"lib/b.sh#far calls lib/b.sh#near L2",
		"main.sh calls main.sh#run L4",
		"main.sh imports lib/a.sh L1",
		"main.sh#run calls lib/a.sh#near L3",
		"main.sh#run calls lib/b.sh#far L3",
		"main.sh#run calls main.sh#own L3",
	)
}

func TestShellARunScriptDefinesNothingInItsCaller(t *testing.T) {
	wantShell(t, shellEdges(t, map[string]string{
		"ci/a.sh": "sh ci/b.sh\nci/b.sh again\nf\n",
		"ci/b.sh": "f() { :; }\n",
	}), "ci/a.sh imports ci/b.sh L1")
}

func TestShellPaths(t *testing.T) {
	tree := func(line string) map[string]string {
		return map[string]string{"ci/a.sh": line + "\n", "ci/x.sh": "", "ci/both.sh": "", "both.sh": "", "root.sh": ""}
	}
	for line, want := range map[string]string{
		". ./x.sh":                        "ci/x.sh",
		". ci/x.sh":                       "ci/x.sh",
		". ./root.sh":                     "root.sh",
		". ../root.sh":                    "root.sh",
		"sh both.sh":                      "", // the root's or the one beside: a guess
		`sh "$(dirname "$0")/both.sh"`:    "ci/both.sh",
		`sh "$(dirname "$0")/../both.sh"`: "both.sh",
		`sh "$(dirname "$0")/root.sh"`:    "",
		". /root.sh":                      "",
		". gone.sh":                       "",
		"./tool.py":                       "tool.py",
	} {
		py, err := python.File("tool.py", "")
		if err != nil {
			t.Fatal(err)
		}
		if want != "" {
			want = "ci/a.sh imports " + want + " L1"
		}
		if got := shellEdges(t, tree(line), py); want == "" && len(got) != 0 || want != "" && !slices.Equal(got, []string{want}) {
			t.Errorf("%s: edges %q, want %q", line, got, want)
		}
	}
	// At the root both places are one.
	wantShell(t, shellEdges(t, map[string]string{"a.sh": ". ./b.sh\n", "b.sh": ""}), "a.sh imports b.sh L1")
}
