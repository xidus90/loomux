package verify

import (
	"os"
	"slices"
	"testing"

	"github.com/xidus90/loomux/internal/detect"
)

// vueProject is a root whose tools are all installed, and the real file
// lookups.
func vueProject(t *testing.T) (string, PlanEnv) {
	t.Helper()
	root := t.TempDir()
	put(t, root, "package.json", `{"devDependencies": {"vue": "3", "vitest": "5"}}`)
	put(t, root, "tsconfig.json", "{}")
	put(t, root, "a.test.ts", "")
	put(t, root, "node_modules/@vitest/coverage-v8/package.json", "{}")
	for _, tool := range []string{"eslint", "biome", "vue-tsc", "tsc", "vitest", "jest"} {
		put(t, root, "node_modules/.bin/"+tool, "")
	}
	e := env(root)
	e.HasTests = HasTests
	return root, e
}

// states are the jobs as "name pre note", a running one with its first argv
// in place of the note.
func states(jobs []Job) []string {
	var out []string
	for _, j := range jobs {
		s := j.Name + " " + string(j.Pre) + " " + j.Note
		if j.Pre == "" {
			s = j.Name + " runs"
			for _, a := range j.Argvs[0] {
				s += " " + a
			}
		}
		out = append(out, s)
	}
	return out
}

var checkNode = Request{Kinds: []string{"lint", "types", "test", "coverage"}}

func planStates(t *testing.T, cfg string, facts detect.Facts, req Request, e PlanEnv) ([]Job, []string) {
	t.Helper()
	jobs, err := Plan(effFor(t, cfg, facts), req, e)
	if err != nil {
		t.Fatal(err)
	}
	return jobs, states(jobs)
}

const (
	eslintAll = " runs npx eslint ."
	vitestAll = " runs npx vitest run --coverage --coverage.reporter=lcov"
	linecov   = ` runs C:\bin\loomux.exe check linecov --report coverage/lcov.info`
)

// Vue and TypeScript in one area run each tool once, and coverage reads what
// the one test run measured. A table of one of them makes it the one to run,
// test and coverage as a pair, and a switch there holds for both.
func TestNodeStacksShareTheLanesOfAnArea(t *testing.T) {
	_, e := vueProject(t)
	facts := factsOf("typescript", "vue")
	for _, c := range []struct {
		name, cfg string
		want      []string
	}{
		{"presets", "", []string{
			"lint/typescript not-applicable lint covered by lint/vue", "lint/vue" + eslintAll,
			"types/typescript not-applicable types covered by types/vue", "types/vue runs npx vue-tsc --noEmit",
			"test/typescript not-applicable test covered by test/vue", "test/vue" + vitestAll,
			"coverage/typescript not-applicable coverage covered by coverage/vue", "coverage/vue" + linecov,
		}},
		{"a table under typescript", "[verify.typescript]\nlint = \"npx oxlint\"\ncoverage = false\ntypes = \"npx tsc -b\"\n", []string{
			"lint/typescript runs npx oxlint", "lint/vue not-applicable lint covered by lint/typescript",
			"types/typescript runs npx tsc -b", "types/vue runs npx vue-tsc --noEmit",
			"test/typescript" + vitestAll, "test/vue not-applicable test covered by test/typescript",
			"coverage/typescript not-applicable no command", "coverage/vue not-applicable coverage switched off under [verify.typescript]",
		}},
		{"a table under each", "[verify.typescript]\nlint = \"npx oxlint\"\n[verify.vue]\nlint = \"npx eslint src\"\ntypes = false\n", []string{
			"lint/typescript runs npx oxlint", "lint/vue runs npx eslint src",
			"types/typescript runs npx tsc --noEmit", "types/vue not-applicable no command",
			"test/typescript not-applicable test covered by test/vue", "test/vue" + vitestAll,
			"coverage/typescript not-applicable coverage covered by coverage/vue", "coverage/vue" + linecov,
		}},
	} {
		jobs, got := planStates(t, c.cfg, facts, checkNode, e)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
		for i, j := range jobs {
			if j.Kind == "coverage" && j.Pre == "" && (j.After < 0 || jobs[j.After].Stack != j.Stack || j.Measure != nil) {
				t.Errorf("%s: job %d %+v does not read its stack's test run", c.name, i, j)
			}
		}
	}
}

// Without vue-tsc the .ts files keep tsc, and an edit checks its file by its
// own stack.
func TestNodeStacksKeepTheirOwnWhereNothingIsShared(t *testing.T) {
	root, e := vueProject(t)
	facts := factsOf("typescript", "vue")
	for _, c := range []struct{ file, want string }{
		{"src/a.ts", "lint/typescript runs npx eslint --cache src/a.ts"}, {"src/A.vue", "lint/vue runs npx eslint --cache src/A.vue"},
	} {
		if _, got := planStates(t, "", facts, Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: c.file}, e); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: %q, want %q", c.file, got, c.want)
		}
	}
	apart := detect.Facts{Stacks: facts.Stacks, Areas: map[string][]string{"typescript": {"api"}, "vue": {"web", "shop"}}}
	if _, got := planStates(t, "", apart, checkLint, e); !slices.Equal(got, []string{"lint/typescript" + eslintAll, "lint/vue@shop" + eslintAll, "lint/vue@web" + eslintAll}) {
		t.Errorf("areas of their own: %q", got)
	}
	os.Remove(root + "/node_modules/.bin/vue-tsc")
	if _, got := planStates(t, "", facts, Request{Kinds: []string{"types"}}, e); !slices.Equal(got, []string{
		"types/typescript runs npx tsc --noEmit", "types/vue unavailable none found: node_modules/.bin/vue-tsc",
	}) {
		t.Errorf("without vue-tsc: %q", got)
	}
}

// Every lane of a bare checkout is unavailable, none red.
func TestVueLanesWaitForTheirTools(t *testing.T) {
	root := t.TempDir()
	put(t, root, "a.spec.ts", "")
	e := env(root)
	e.HasTests = HasTests
	jobs, got := planStates(t, "", factsOf("vue"), checkNode, e)
	for i, j := range jobs {
		if j.Pre != StateUnavailable {
			t.Errorf("%s", got[i])
		}
	}
}

func TestVueVariants(t *testing.T) {
	_, e := vueProject(t)
	_, got := planStates(t, "", factsOf("biome", "jest", "tsconfig-app", "vue"), checkNode, e)
	if want := []string{
		"lint/vue runs npx biome check .", "types/vue runs npx vue-tsc --build",
		"test/vue runs npx jest --ci --coverage --coverageReporters=lcov", "coverage/vue" + linecov,
	}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// A .ts file that imports a component is vue-tsc's, not tsc's.
	_, got = planStates(t, "", factsOf("typescript", "vue-tsc"), Request{Kinds: []string{"types"}, Scope: ScopeEdit, File: "a.ts"}, e)
	if want := []string{"types/typescript runs npx vue-tsc --noEmit"}; !slices.Equal(got, want) {
		t.Errorf("an edited .ts file: %q, want %q", got, want)
	}
}
