package verify

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// shellcheck and bats are named their files: neither leaves out what a walk
// prunes, nor a submodule such as Bats' helper libraries.
func TestShellLanesNameTheAreasFiles(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"a.sh", "lib/b.bash", "test/a.bats", "test/unit/b.bats", "node_modules/x/c.sh", ".cache/d.sh", "e.zsh",
		"test/test_helper/bats-support/.git", "test/test_helper/bats-support/load.bash", "test/test_helper/bats-support/test/x.bats"} {
		put(t, root, f, "")
	}
	e := env(root)
	e.HasTests = HasTests
	for kind, want := range map[string][]string{
		"lint": {"shellcheck", "-x", "-P", "SCRIPTDIR", "a.sh", "lib/b.bash", "test/a.bats", "test/unit/b.bats"},
		"test": {"bats", "test/a.bats", "test/unit/b.bats"},
	} {
		job := lintArgvs(t, factsOf("shell"), Request{Kinds: []string{kind}}, e)
		if job.Pre != "" || !slices.EqualFunc(job.Argvs, [][]string{want}, slices.Equal) {
			t.Errorf("%s: %q %s", kind, job.Argvs, job.Note)
		}
	}
	job := lintArgvs(t, factsOf("shell"), Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "test/a.bats"}, e)
	if !slices.EqualFunc(job.Argvs, [][]string{{"shellcheck", "-x", "-P", "SCRIPTDIR", "test/a.bats"}}, slices.Equal) {
		t.Errorf("edit: %q", job.Argvs)
	}
}

// A lane that names both lists gives each command its own.
func TestShellPlaceholdersInOneLane(t *testing.T) {
	root := t.TempDir()
	put(t, root, "a.sh", "")
	put(t, root, "b.bats", "")
	jobs, err := Plan(effFor(t, "[verify.shell.lint]\ncommands = [\"x {bats-files}\", \"y {shell-files} z\"]\n", factsOf("shell")), checkLint, env(root))
	if err != nil || !slices.EqualFunc(jobs[0].Argvs, [][]string{{"x", "b.bats"}, {"y", "a.sh", "b.bats", "z"}}, slices.Equal) {
		t.Fatalf("%v %+v", err, jobs)
	}
}

func TestShellLanesWithoutFilesAreUnavailable(t *testing.T) {
	root := t.TempDir()
	e := env(root)
	job := lintArgvs(t, factsOf("shell"), checkLint, e)
	if job.Pre != StateUnavailable || job.Note != "none found: *.bash, *.bats, *.sh" {
		t.Errorf("lint: %+v", job)
	}
	// Tests found, but every one of them in a submodule.
	put(t, root, "lib/.git", "")
	put(t, root, "lib/a.bats", "")
	e.HasTests = HasTests
	job = lintArgvs(t, factsOf("shell"), Request{Kinds: []string{"test"}}, e)
	if job.Pre != StateUnavailable || job.Note != "none found: *.bats" {
		t.Errorf("test: %+v", job)
	}
}

// shellcheck and bats come with no project, so a machine without them has
// no lane, not a red one; an edit goes on naming the tool.
func TestRunLeavesALaneWithoutAnOptionalToolUnavailable(t *testing.T) {
	for _, c := range []struct {
		argv  string
		scope Scope
		want  State
	}{
		{"shellcheck a.sh", ScopeCheck, StateUnavailable},
		{"bats a.bats", ScopeCheck, StateUnavailable},
		{"shellcheck a.sh", ScopeEdit, StateMissingTool},
		{"ruff check", ScopeCheck, StateMissingTool},
	} {
		o := opts(&fakeStart{answer: ok})
		o.Scope = c.scope
		o.Look = func(string) (string, error) { return "", errors.New("not found") }
		out := Run([]Job{job("lint/shell", -1, c.argv)}, o)
		if out[0].State != c.want || !strings.Contains(out[0].Output, "is not on PATH") {
			t.Errorf("%s: %+v", c.argv, out[0])
		}
	}
}
