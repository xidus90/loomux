package verify

import (
	"slices"
	"testing"

	"github.com/xidus90/loomux/internal/detect"
)

// sqlfluff refuses to run without a dialect, and which one the project speaks
// loomux cannot know: without one the lane is unavailable, never red.
func TestSQLLintWaitsForADialect(t *testing.T) {
	edit := Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "db/a.sql"}
	facts := detect.Facts{Stacks: []string{"sql"}, Areas: map[string][]string{"sql": {"db"}}}
	for name, c := range map[string]struct {
		file, body string
		runs       bool
	}{
		"no configuration":          {"db/a.sql", "SELECT 1;\n", false},
		"beside the files":          {"db/.sqlfluff", "[sqlfluff]\ndialect = postgres\n", true},
		"above the area":            {".sqlfluff", "[sqlfluff]\r\nmax_line_length = 90\r\ndialect=mysql\r\n", true},
		"in pyproject.toml":         {"pyproject.toml", "[project]\nname = \"x\"\n[tool.sqlfluff.core]\ndialect = \"tsql\"\n", true},
		"in setup.cfg":              {"setup.cfg", "[sqlfluff]\ndialect: sqlite\n", true},
		"configured without one":    {".sqlfluff", "[sqlfluff]\nmax_line_length = 90\n", false},
		"an empty one":              {".sqlfluff", "[sqlfluff]\ndialect =\n", false},
		"sqlfluff's own default":    {".sqlfluff", "[sqlfluff]\ndialect = None\n", false},
		"a rule's option, not core": {".sqlfluff", "[sqlfluff:rules]\ndialect = postgres\n", false},
		"below the area":            {"db/sub/.sqlfluff", "[sqlfluff]\ndialect = postgres\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			put(t, root, c.file, c.body)
			for req, target := range map[*Request]string{&checkLint: ".", &edit: "a.sql"} {
				job := lintArgvs(t, facts, *req, env(root))
				if !c.runs {
					if job.Pre != StateUnavailable || Red(job.Pre, req.Scope) {
						t.Errorf("%+v", job)
					}
					continue
				}
				if want := []string{"uvx", "sqlfluff", "lint", target}; job.Pre != "" || !slices.EqualFunc(job.Argvs, [][]string{want}, slices.Equal) {
					t.Errorf("%q %+v", job.Argvs, job)
				}
			}
		})
	}
}

// A lane of the project's own is run as written, and so is the preset's with
// a dialect on its command line; the pin reaches uvx.
func TestSQLLintOfTheProjectNeedsNoConfiguration(t *testing.T) {
	facts := factsOf("sql")
	for cfg, want := range map[string][]string{
		"[verify.sql]\nlint = \"sqlfluff lint .\"\n": {"sqlfluff", "lint", "."},
		"[verify.sql]\nlint = \"uvx {from:sqlfluff} sqlfluff lint . --dialect ansi\"\n[verify.sql.tools]\nsqlfluff = \"4.6.*\"\n": {"uvx", "--from=sqlfluff==4.6.*", "sqlfluff", "lint", ".", "--dialect", "ansi"},
	} {
		jobs, err := Plan(effFor(t, cfg, facts), checkLint, env(t.TempDir()))
		if err != nil || jobs[0].Pre != "" || !slices.Equal(jobs[0].Argvs[0], want) {
			t.Errorf("%v %+v", err, jobs)
		}
	}
}
