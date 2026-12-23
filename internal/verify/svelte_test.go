package verify

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/xidus90/loomux/internal/detect"
)

// svelteProject is a SvelteKit project as npm create svelte lays it out, its
// node_modules/.bin holding tools, with the facts detection reads from it.
func svelteProject(t *testing.T, tools ...string) (detect.Facts, PlanEnv) {
	t.Helper()
	root := t.TempDir()
	put(t, root, "package.json", `{"devDependencies": {"vitest": "5.1.2"}}`)
	for _, f := range []string{"svelte.config.js", "tsconfig.json", "vite.config.ts", "src/App.svelte", "src/lib/B.svelte", "src/lib/b.test.ts", "tests/C.svelte"} {
		put(t, root, f, "")
	}
	for _, tool := range tools {
		put(t, root, "node_modules/.bin/"+tool, "")
	}
	put(t, root, "node_modules/@vitest/coverage-v8/package.json", "{}")
	e := env(root)
	e.HasTests = HasTests
	return detect.Detect(os.DirFS(root)), e
}

// lanesOf are the planned jobs, each "name state note command".
func lanesOf(t *testing.T, src string, facts detect.Facts, req Request, e PlanEnv) []string {
	t.Helper()
	jobs, err := Plan(effFor(t, src, facts), req, e)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, j := range jobs {
		run := ""
		if len(j.Argvs) > 0 {
			run = fmt.Sprint(j.Argvs[0])
		}
		out = append(out, fmt.Sprintf("%s|%s|%s|%s", j.Name, j.Pre, j.Note, run))
	}
	return out
}

func wantLanes(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

var svelteKinds = Request{Kinds: []string{"lint", "types", "test", "coverage"}}

const (
	eslintRuns  = "|||[npx eslint .]"
	vitestRuns  = "|||[npx vitest run --coverage --coverage.reporter=lcov]"
	linecovRuns = `|||[C:\bin\loomux.exe check linecov --report coverage/lcov.info]`
	checkerRuns = "|||[npx svelte-check]"
)

func covered(kind string) string {
	return fmt.Sprintf("%[1]s/typescript|not-applicable|%[1]s covered by %[1]s/svelte|", kind)
}

// The two stacks share the project's area and check no file twice: one lane
// of each kind runs, and svelte-check stands for tsc.
func TestSvelteAndTypeScriptRunEachLaneOnce(t *testing.T) {
	facts, e := svelteProject(t, "eslint", "vitest", "svelte-check", "tsc")
	wantLanes(t, "installed", lanesOf(t, "", facts, svelteKinds, e),
		"lint/svelte"+eslintRuns, covered("lint"), "types/svelte"+checkerRuns, covered("types"),
		"test/svelte"+vitestRuns, covered("test"), "coverage/svelte"+linecovRuns, covered("coverage"))
	// Without svelte-check the type check of the .ts files stays.
	facts, e = svelteProject(t, "tsc")
	wantLanes(t, "no svelte-check", lanesOf(t, "", facts, Request{Kinds: []string{"types"}}, e),
		"types/svelte|unavailable|none found: node_modules/.bin/svelte-check|", "types/typescript|||[npx tsc --noEmit]")
}

// Nothing is installed: no lane of either stack is red.
func TestSvelteLanesWaitForTheirTools(t *testing.T) {
	facts, e := svelteProject(t)
	alone := detect.Facts{Stacks: []string{"svelte"}, Areas: map[string][]string{"svelte": {"."}}}
	for _, f := range []detect.Facts{facts, alone} {
		jobs, err := Plan(effFor(t, "", f), svelteKinds, e)
		if err != nil || len(jobs) != 4*len(f.Areas) {
			t.Fatalf("%v, jobs %s", err, names(jobs))
		}
		for _, j := range jobs {
			if j.Pre == "" || Red(j.Pre, ScopeCheck) {
				t.Errorf("%s: %q %s", j.Name, j.Pre, j.Note)
			}
		}
	}
}

// The project's tools choose the variant; typescript in another area covers
// nothing here.
func TestSvelteRunsItsOwnLanes(t *testing.T) {
	_, e := svelteProject(t, "eslint", "biome", "vitest", "jest", "svelte-check")
	at := map[string][]string{"svelte": {"."}, "typescript": {"tools"}}
	wantLanes(t, "vitest", lanesOf(t, "", detect.Facts{Stacks: []string{"svelte"}, Areas: at}, svelteKinds, e),
		"lint/svelte"+eslintRuns, "types/svelte"+checkerRuns, "test/svelte"+vitestRuns, "coverage/svelte"+linecovRuns)
	wantLanes(t, "variants", lanesOf(t, "", detect.Facts{Stacks: []string{"biome", "jest", "svelte", "tsconfig-app"}, Areas: at}, svelteKinds, e),
		"lint/svelte|||[npx biome check .]", "types/svelte|||[npx svelte-check --tsconfig ./tsconfig.app.json]",
		"test/svelte|||[npx jest --ci --coverage --coverageReporters=lcov]", "coverage/svelte"+linecovRuns)
	wantLanes(t, "elsewhere", lanesOf(t, "", detect.Facts{Stacks: []string{"svelte", "typescript"}, Areas: at}, checkLint, e),
		"lint/svelte"+eslintRuns, "lint/typescript|||[npx eslint .]")
}

// A table under [verify.typescript] keeps its meaning: its command runs in
// place of the shared one, and its switch holds for both.
func TestSvelteLanesFollowTheProjectsTable(t *testing.T) {
	facts, e := svelteProject(t, "eslint", "vitest", "svelte-check", "tsc")
	wantLanes(t, "typescript's own", lanesOf(t, "[verify.typescript.lint]\ncommands = [\"npx oxlint\"]\n", facts, checkLint, e),
		"lint/svelte|not-applicable|lint covered by lint/typescript|", "lint/typescript|||[npx oxlint]")
	wantLanes(t, "each its own", lanesOf(t, "[verify.svelte.lint]\ncommands = [\"npx eslint src\"]\n[verify.typescript.lint]\ncommands = [\"npx oxlint\"]\n", facts, checkLint, e),
		"lint/svelte|||[npx eslint src]", "lint/typescript|||[npx oxlint]")
	wantLanes(t, "off", lanesOf(t, "[verify.typescript]\nlint = false\n", facts, checkLint, e),
		"lint/svelte|not-applicable|lint switched off under [verify.typescript]|", "lint/typescript|not-applicable|no command|")
	types := Request{Kinds: []string{"types"}}
	wantLanes(t, "typescript's types", lanesOf(t, "[verify.typescript.types]\ncommands = [\"npx tsc -b\"]\n", facts, types, e),
		"types/svelte"+checkerRuns, "types/typescript|||[npx tsc -b]")
	wantLanes(t, "svelte's types off", lanesOf(t, "[verify.svelte]\ntypes = false\n", facts, types, e),
		"types/svelte|not-applicable|no command|", "types/typescript|||[npx tsc --noEmit]")
	// The coverage of one stack reads what its own test run measured.
	jobs, err := Plan(effFor(t, "[verify.typescript]\ntest = \"npx vitest run src\"\n", facts), Request{Kinds: []string{"test", "coverage"}}, e)
	if err != nil || jobs[0].Note != "test covered by test/typescript" || jobs[2].Note != "coverage covered by coverage/typescript" {
		t.Errorf("test and coverage as a pair: %v %+v", err, jobs)
	}
}

// An area may hold components of both kinds, as an Astro or a migrating
// project does: the shared tools run once, each checker reads its own
// components, and tsc rests as soon as one of the two is there.
func TestVueAndSvelteShareAnArea(t *testing.T) {
	both := func(tools ...string) (detect.Facts, PlanEnv) {
		_, e := svelteProject(t, tools...)
		put(t, e.Root, "package.json", `{"devDependencies": {"vitest": "5.1.2", "vue": "3.5.48"}}`)
		put(t, e.Root, "src/Card.vue", "")
		return detect.Detect(os.DirFS(e.Root)), e
	}
	aside := func(kind, stack string) string {
		return fmt.Sprintf("%[1]s/%[2]s|not-applicable|%[1]s covered by %[1]s/vue|", kind, stack)
	}
	facts, e := both("eslint", "vitest", "svelte-check", "vue-tsc", "tsc")
	wantLanes(t, "installed", lanesOf(t, "", facts, svelteKinds, e),
		aside("lint", "svelte"), aside("lint", "typescript"), "lint/vue"+eslintRuns,
		"types/svelte"+checkerRuns, aside("types", "typescript"), "types/vue|||[npx vue-tsc --noEmit]",
		aside("test", "svelte"), aside("test", "typescript"), "test/vue"+vitestRuns,
		aside("coverage", "svelte"), aside("coverage", "typescript"), "coverage/vue"+linecovRuns)
	facts, e = both("svelte-check", "tsc")
	wantLanes(t, "svelte-check alone", lanesOf(t, "", facts, Request{Kinds: []string{"types"}}, e),
		"types/svelte"+checkerRuns, "types/typescript|not-applicable|types covered by types/svelte|",
		"types/vue|unavailable|none found: node_modules/.bin/vue-tsc|")
}

// An edit runs the file's stack alone, with the linter on that file.
func TestSvelteEditLintsTheComponent(t *testing.T) {
	facts, e := svelteProject(t, "eslint", "svelte-check", "tsc")
	req := Request{Kinds: []string{"lint", "types"}, Scope: ScopeEdit, File: "src/App.svelte"}
	wantLanes(t, "component", lanesOf(t, "", facts, req, e), "lint/svelte|||[npx eslint --cache src/App.svelte]", "types/svelte"+checkerRuns)
	req.File = "vite.config.ts"
	wantLanes(t, "module", lanesOf(t, "", facts, req, e), "lint/typescript|||[npx eslint --cache vite.config.ts]", "types/typescript|||[npx tsc --noEmit]")
}
