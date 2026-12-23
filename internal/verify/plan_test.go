package verify

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/detect"
)

func env(root string) PlanEnv {
	return PlanEnv{
		Root: root, Loomux: `C:\bin\loomux.exe`, RunID: "R",
		HasTests:    func(string, []string) bool { return true },
		ImportReady: func(string) bool { return true },
	}
}

func effFor(t *testing.T, src string, facts detect.Facts) Effective {
	t.Helper()
	cfg, err := parse(t, src)
	if err != nil {
		t.Fatal(err)
	}
	eff, err := Resolve(cfg, presetsFor(t), facts)
	if err != nil {
		t.Fatal(err)
	}
	return eff
}

var goOnly = detect.Facts{Stacks: []string{"go"}, Areas: map[string][]string{"go": {"."}}}

var pythonOnly = detect.Facts{Stacks: []string{"python"}, Areas: map[string][]string{"python": {"."}}}

func names(jobs []Job) string {
	out := []string{}
	for _, j := range jobs {
		out = append(out, j.Name)
	}
	return strings.Join(out, " ")
}

func TestPlanLinksCoverageToTestAndMeasuresInTest(t *testing.T) {
	root := t.TempDir()
	jobs, err := Plan(effFor(t, "", goOnly), Request{Kinds: []string{"lint", "types", "test", "coverage"}}, env(root))
	if err != nil {
		t.Fatal(err)
	}
	if names(jobs) != "lint/go types/go test/go coverage/go" {
		t.Fatalf("%v", names(jobs))
	}
	if jobs[1].Pre != StateNotApplicable || jobs[1].Note != "no command" {
		t.Fatalf("types/go: %+v", jobs[1])
	}
	profile, _ := CoverPaths(root, "R", "go", ".")
	if !slices.Contains(jobs[2].Argvs[0], "-coverprofile="+profile) {
		t.Fatalf("test measures: %v", jobs[2].Argvs)
	}
	if jobs[3].After != 2 || jobs[3].Measure != nil {
		t.Fatalf("coverage: %+v", jobs[3])
	}
	if jobs[3].Argvs[0][0] != `C:\bin\loomux.exe` {
		t.Fatalf("{loomux}: %v", jobs[3].Argvs[0])
	}
	if !slices.Equal(jobs[3].Reads, []string{profile}) || jobs[2].Reads != nil {
		t.Fatalf("reads: %v / %v", jobs[3].Reads, jobs[2].Reads)
	}
	if !jobs[0].Threaded || jobs[0].Origin != "preset" || jobs[0].Dir != root || jobs[0].After != -1 {
		t.Fatalf("lint/go: %+v", jobs[0])
	}
}

func TestPlanLetsCoverageMeasureAlone(t *testing.T) {
	root := t.TempDir()
	jobs, _ := Plan(effFor(t, "", goOnly), Request{Kinds: []string{"coverage"}}, env(root))
	if jobs[0].After != -1 || jobs[0].Measure == nil {
		t.Fatalf("%+v", jobs[0])
	}
	profile, _ := CoverPaths(root, "R", "go", ".")
	if !slices.Contains(jobs[0].Measure, "-coverprofile="+profile) || !slices.Equal(jobs[0].Reads, []string{profile}) {
		t.Fatalf("%+v", jobs[0])
	}
}

func TestPlanTestWithoutCoverageDoesNotMeasure(t *testing.T) {
	jobs, _ := Plan(effFor(t, "", goOnly), Request{Kinds: []string{"test"}}, env(t.TempDir()))
	if strings.Join(jobs[0].Argvs[0], " ") != "go test ./... -count=1" {
		t.Fatalf("%v", jobs[0].Argvs)
	}
}

func TestPlanFailsCoverageThatCannotMeasure(t *testing.T) {
	src := "[verify.go]\ncoverage = \"{loomux} check gocover --profile {coverprofile}\"\n"
	jobs, _ := Plan(effFor(t, src, goOnly), Request{Kinds: []string{"coverage"}}, env(t.TempDir()))
	if jobs[0].Pre != StateFailed || !strings.Contains(jobs[0].Note, "no measure step") || jobs[0].Reads != nil {
		t.Fatalf("%+v", jobs[0])
	}
	if jobs[0].Origin != "config" {
		t.Fatalf("origin: %q", jobs[0].Origin)
	}
}

func TestPlanLeavesCoverageThatReadsNothingAlone(t *testing.T) {
	src := "[verify.go]\ncoverage = \"gcov-check\"\n"
	jobs, _ := Plan(effFor(t, src, goOnly), Request{Kinds: []string{"coverage"}}, env(t.TempDir()))
	if jobs[0].Pre != "" || jobs[0].After != -1 || jobs[0].Measure != nil || jobs[0].Reads != nil {
		t.Fatalf("%+v", jobs[0])
	}
}

func TestPlanMarksMissingTestsUnavailable(t *testing.T) {
	root := t.TempDir()
	e := env(root)
	var seen []string
	e.HasTests = func(dir string, patterns []string) bool {
		seen = append(seen, dir+" "+strings.Join(patterns, ","))
		return false
	}
	jobs, _ := Plan(effFor(t, "", goOnly), Request{Kinds: []string{"test", "coverage"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[1].Pre != StateUnavailable || jobs[0].Note != "no tests found" {
		t.Fatalf("%+v", jobs)
	}
	if len(seen) != 2 || seen[0] != root+" *_test.go" {
		t.Fatalf("%v", seen)
	}
}

func TestPlanTrustsAConfiguredTestLane(t *testing.T) {
	e := env(t.TempDir())
	e.HasTests = func(string, []string) bool { return false }
	jobs, _ := Plan(effFor(t, "[verify.go]\ntest = \"go test ./...\"\n", goOnly), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != "" {
		t.Fatalf("%+v", jobs[0])
	}
}

func TestPlanEditScopeRunsOnFileInTheFilesArea(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"typescript"}, Areas: map[string][]string{"typescript": {"admin", "web"}}}
	root := t.TempDir()
	jobs, _ := Plan(effFor(t, "", facts), Request{Kinds: []string{"lint", "types"}, Scope: ScopeEdit, File: "web/src/a.ts"}, env(root))
	if len(jobs) != 2 || jobs[0].Name != "lint/typescript@web" || jobs[0].Dir != filepath.Join(root, "web") {
		t.Fatalf("%+v", jobs)
	}
	if strings.Join(jobs[0].Argvs[0], " ") != "npx eslint --cache src/a.ts" {
		t.Fatalf("%v", jobs[0].Argvs)
	}
	if strings.Join(jobs[1].Argvs[0], " ") != "npx tsc --noEmit" {
		t.Fatalf("types falls back to commands: %v", jobs[1].Argvs)
	}
}

func TestPlanEditScopePicksTheLongestArea(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"typescript"}, Areas: map[string][]string{"typescript": {"web", "web/app"}}}
	eff := effFor(t, "", facts)
	req := Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "web/app/X.TS"}
	jobs, _ := Plan(eff, req, env(t.TempDir()))
	if names(jobs) != "lint/typescript@web/app" || jobs[0].Argvs[0][3] != "X.TS" {
		t.Fatalf("%+v", jobs)
	}
	req.File = "top.ts"
	jobs, _ = Plan(eff, req, env(t.TempDir()))
	if names(jobs) != "lint/typescript@." || jobs[0].Argvs[0][3] != "top.ts" {
		t.Fatalf("%+v", jobs)
	}
}

func TestPlanEditScopeSkipsUndefinedLanes(t *testing.T) {
	jobs, _ := Plan(effFor(t, "", goOnly), Request{Kinds: []string{"lint", "types"}, Scope: ScopeEdit, File: "a.go"}, env(t.TempDir()))
	if names(jobs) != "lint/go" {
		t.Fatalf("%v", names(jobs))
	}
}

func TestPlanEditScopeWithoutAStack(t *testing.T) {
	eff := effFor(t, "", goOnly)
	for _, file := range []string{"a.py", "notes.xyz", "Makefile"} {
		jobs, err := Plan(eff, Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: file}, env(t.TempDir()))
		if err != nil || len(jobs) != 0 {
			t.Fatalf("%s: %+v %v", file, jobs, err)
		}
	}
}

func TestPlanProjectRunsInEditScopeOnlyWithOnFile(t *testing.T) {
	req := Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "sub/a.go"}
	jobs, _ := Plan(effFor(t, "[verify.project]\nlint = \"make lint\"\n", goOnly), req, env(t.TempDir()))
	if names(jobs) != "lint/go" {
		t.Fatalf("%v", names(jobs))
	}
	root := t.TempDir()
	src := "[verify.project.lint]\non_file = [\"fmt {file} {area}\"]\n"
	jobs, _ = Plan(effFor(t, src, goOnly), req, env(root))
	if names(jobs) != "lint/go lint/project" {
		t.Fatalf("%v", names(jobs))
	}
	if strings.Join(jobs[1].Argvs[0], " ") != "fmt sub/a.go "+root {
		t.Fatalf("%v", jobs[1].Argvs)
	}
	jobs, _ = Plan(effFor(t, "[verify.project]\nlint = \"make lint\"\n", goOnly), Request{Kinds: []string{"lint"}}, env(root))
	if names(jobs) != "lint/go lint/project" || strings.Join(jobs[1].Argvs[0], " ") != "make lint" {
		t.Fatalf("%+v", jobs)
	}
}

func TestPlanProjectNeedsAnActiveFileStack(t *testing.T) {
	eff := effFor(t, "[verify.project.lint]\non_file = [\"x {file}\"]\n", goOnly)
	for _, file := range []string{"notes.xyz", "a.py"} {
		jobs, err := Plan(eff, Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: file}, env(t.TempDir()))
		if err != nil || len(jobs) != 0 {
			t.Fatalf("%s: %+v %v", file, jobs, err)
		}
	}
	jobs, _ := Plan(eff, Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "a.go"}, env(t.TempDir()))
	if names(jobs) != "lint/go lint/project" || strings.Join(jobs[1].Argvs[0], " ") != "x a.go" {
		t.Fatalf("%+v", jobs)
	}
}

func TestPlanMarksGodotUnready(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"game"}}}
	root := t.TempDir()
	e := env(root)
	var asked string
	e.ImportReady = func(dir string) bool { asked = dir; return false }
	src := "[verify.gdscript]\ntest = \"sh run_tests.sh\"\n"
	jobs, _ := Plan(effFor(t, src, facts), Request{Kinds: []string{"lint", "test"}}, e)
	if names(jobs) != "lint/gdscript test/gdscript" || jobs[0].Pre != "" || jobs[1].Pre != StateUnready || jobs[1].Note != "run loomux godot rescan --root game to import the project" {
		t.Fatalf("%+v", jobs)
	}
	if asked != filepath.Join(root, "game") {
		t.Fatalf("asked %q", asked)
	}
	jobs, _ = Plan(effFor(t, src+"import_check = false\n", facts), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != "" {
		t.Fatalf("%+v", jobs)
	}
}

func TestPlanPutsTheGodotBinaryIn(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"game"}}}
	root := t.TempDir()
	src := "[verify.gdscript.test]\ncommands = [\"{godot} --headless -s run.gd\"]\n"
	e := env(root)
	var asked string
	e.Godot = func(dir string) (string, State, string) { asked = dir; return `C:\g\godot_console.exe`, "", "" }
	jobs, err := Plan(effFor(t, src, facts), Request{Kinds: []string{"lint", "test"}}, e)
	if err != nil || jobs[1].Argvs[0][0] != `C:\g\godot_console.exe` || asked != filepath.Join(root, "game") {
		t.Fatalf("%v %+v asked %q", err, jobs, asked)
	}
	e.Godot = func(string) (string, State, string) { return "", StateUnready, "Godot 4.8 found" }
	jobs, _ = Plan(effFor(t, src, facts), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != StateUnready || jobs[0].Note != "Godot 4.8 found" {
		t.Fatalf("%+v", jobs[0])
	}
	e.Godot = nil
	jobs, _ = Plan(effFor(t, src, facts), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != StateMissingTool {
		t.Fatalf("%+v", jobs[0])
	}
	// A lane without {godot} never asks, nor one whose commands name it while
	// this run drives its measuring form, which does not.
	e.Godot = func(string) (string, State, string) { t.Fatal("asked"); return "", "", "" }
	Plan(effFor(t, "", facts), Request{Kinds: []string{"lint"}}, e)
	measured := src + "measuring = \"sh measure.sh {coverprofile}\"\n[verify.gdscript.coverage]\ncommands = [\"report {coverprofile}\"]\nafter = \"test\"\n"
	Plan(effFor(t, measured, facts), Request{Kinds: []string{"test", "coverage"}}, e)
}

// A coverage lane's measure step runs the suite itself, so it asks too, and
// the binary lands in it.
func TestPlanPutsTheGodotBinaryIntoAMeasureStep(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"."}}}
	src := "[verify.gdscript.test]\ncommands = [\"sh run.sh\"]\n[verify.gdscript.coverage]\ncommands = [\"report {coverprofile}\"]\nmeasure = \"{godot} --cover {coverprofile}\"\nafter = \"test\"\n"
	e := env(t.TempDir())
	var asked string
	e.Godot = func(dir string) (string, State, string) { asked = dir; return "/g/godot", "", "" }
	jobs, err := Plan(effFor(t, src, facts), Request{Kinds: []string{"coverage"}}, e)
	if err != nil || len(jobs) != 1 || len(jobs[0].Measure) == 0 || jobs[0].Measure[0] != "/g/godot" || asked != jobs[0].Dir {
		t.Fatalf("%v %+v asked %q", err, jobs, asked)
	}
	e.Godot = func(string) (string, State, string) { return "", StateUnready, "no match" }
	jobs, _ = Plan(effFor(t, src, facts), Request{Kinds: []string{"coverage"}}, e)
	if jobs[0].Pre != StateUnready || jobs[0].Note != "no match" || len(jobs[0].Measure) != 0 {
		t.Fatalf("%+v", jobs[0])
	}
	// Commands and measure step naming it share one answer.
	both := "[verify.gdscript.coverage]\ncommands = [\"{godot} report {coverprofile}\"]\nmeasure = \"{godot} --cover {coverprofile}\"\nafter = \"test\"\n"
	asks := 0
	e.Godot = func(string) (string, State, string) { asks++; return "/g/godot", "", "" }
	jobs, err = Plan(effFor(t, both, facts), Request{Kinds: []string{"coverage"}}, e)
	if err != nil || asks != 1 || jobs[0].Argvs[0][0] != "/g/godot" || jobs[0].Measure[0] != "/g/godot" {
		t.Fatalf("%v %+v asked %d", err, jobs, asks)
	}
}

// A lane that sits a commit out does not run --version for it either.
func TestPlanDoesNotAskForGodotWhenTheLaneSitsOut(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"."}}}
	src := "[verify.gdscript.test]\ncommands = [\"{godot} --headless\"]\nskip_when_only = [\"docs/**\"]\n"
	e := env(t.TempDir())
	e.Godot = func(string) (string, State, string) { t.Fatal("asked"); return "", "", "" }
	e.Changed = []string{"docs/a.md"}
	jobs, err := Plan(effFor(t, src, facts), Request{Kinds: []string{"test"}}, e)
	if err != nil || jobs[0].Pre != StateNotApplicable || !jobs[0].Skipped {
		t.Fatalf("%v %+v", err, jobs)
	}
}

// A lane that reads a skipped predecessor's files inherits its not-applicable
// at run time, so its measure step, which would run the suite the commit sat
// out, is never taken and never asks for the binary.
func TestPlanAReadingLaneAfterASkippedOneNeverAsksForGodot(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"."}}}
	src := "[verify.gdscript.test]\ncommands = [\"sh run.sh {coverprofile}\"]\nmeasuring = \"sh run.sh {coverprofile}\"\nskip_when_only = [\"docs/**\"]\n" +
		"[verify.gdscript.coverage]\ncommands = [\"report {coverprofile}\"]\nmeasure = \"{godot} --cover {coverprofile}\"\nafter = \"test\"\n"
	e := env(t.TempDir())
	e.Godot = func(string) (string, State, string) { t.Error("asked"); return "", StateMissingTool, "no Godot binary" }
	e.Changed = []string{"docs/a.md"}
	jobs, err := Plan(effFor(t, src, facts), Request{Kinds: []string{"test", "coverage"}}, e)
	if err != nil || len(jobs) != 2 {
		t.Fatalf("%v %+v", err, jobs)
	}
	if cov := jobs[1]; cov.Pre != "" || cov.After != 0 || !cov.Consumes || len(cov.Measure) != 0 {
		t.Fatalf("%+v", cov)
	}
	// A running predecessor links the same way.
	e.Changed = nil
	if jobs, err = Plan(effFor(t, src, facts), Request{Kinds: []string{"test", "coverage"}}, e); err != nil || jobs[1].Pre != "" || jobs[1].After != 0 {
		t.Fatalf("%v %+v", err, jobs)
	}
}

// Where the measure step is taken, it asks, and without a finder the lane is
// missing-tool.
func TestPlanAMeasureStepWithoutAFinderIsMissingTool(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"."}}}
	src := "[verify.gdscript.coverage]\ncommands = [\"report {coverprofile}\"]\nmeasure = \"{godot} --cover {coverprofile}\"\nafter = \"test\"\n"
	jobs, err := Plan(effFor(t, src, facts), Request{Kinds: []string{"coverage"}}, env(t.TempDir()))
	if err != nil || jobs[0].Pre != StateMissingTool || jobs[0].Note != "{godot} has no finder in this run" {
		t.Fatalf("%v %+v", err, jobs)
	}
}

func gdFacts() detect.Facts {
	return detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"."}}}
}

// With both addons the chain measures once: test runs its measuring form and
// coverage reads the data it wrote.
func TestPlanGdscriptChainMeasuresOnceAndCoverageReadsTheData(t *testing.T) {
	e := env(t.TempDir())
	e.Godot = func(string) (string, State, string) { return "/g/godot", "", "" }
	jobs, err := Plan(effFor(t, "", gdFacts()), Request{Kinds: []string{"test", "coverage"}}, e)
	if err != nil || names(jobs) != "test/gdscript coverage/gdscript" {
		t.Fatalf("%v %+v", err, jobs)
	}
	test, cov := jobs[0], jobs[1]
	argv := test.Argvs[0]
	if len(argv) < 3 || !slices.Contains(argv, "/g/godot") || argv[len(argv)-2] != "--coverage" {
		t.Fatalf("test argv = %v", test.Argvs)
	}
	if len(cov.Reads) != 1 || cov.Reads[0] != argv[len(argv)-1] || cov.Measure != nil {
		t.Errorf("coverage = %+v", cov)
	}
}

// A docs-only commit sits both lanes out without ever looking for a binary.
func TestPlanGdscriptDocsOnlyCommitNeverAsksForGodot(t *testing.T) {
	src := "[verify.gdscript.test]\nskip_when_only = [\"docs/**\"]\n"
	e := env(t.TempDir())
	e.Godot = func(string) (string, State, string) { t.Error("asked"); return "", StateMissingTool, "" }
	e.Changed = []string{"docs/a.md"}
	jobs, err := Plan(effFor(t, src, gdFacts()), Request{Kinds: []string{"test", "coverage"}}, e)
	if err != nil || len(jobs) != 2 || jobs[0].Pre != StateNotApplicable || !jobs[0].Skipped {
		t.Fatalf("%v %+v", err, jobs)
	}
	// coverage inherits the not-applicable at run time and takes no measure step.
	if cov := jobs[1]; !cov.Consumes || cov.After != 0 || len(cov.Measure) != 0 {
		t.Fatalf("%+v", cov)
	}
}

// Without Nano Coverage the project still tests, unmeasured: the suite's
// --coverage needs the addon, and nothing would read its data.
func TestPlanGdscriptWithoutNanoCoverageHasOnlyTheTestLane(t *testing.T) {
	e := env(t.TempDir())
	e.HasTests = func(_ string, p []string) bool { return p[0] == `plugin.cfg:name="gdUnit4"` }
	e.Godot = func(string) (string, State, string) { return "/g/godot", "", "" }
	jobs, err := Plan(effFor(t, "", gdFacts()), Request{Kinds: []string{"test", "coverage"}}, e)
	if err != nil || len(jobs) != 2 || jobs[0].Pre != "" || jobs[1].Pre != StateUnavailable || jobs[1].Note != `none found: plugin.cfg:name="NanoCoverage"` {
		t.Fatalf("%v %+v", err, jobs)
	}
	if slices.Contains(jobs[0].Argvs[0], "--coverage") {
		t.Fatalf("measured: %q", jobs[0].Argvs)
	}
}

// Without gdUnit4 neither lane runs, and the import is not asked for.
func TestPlanGdscriptWithoutGdUnitHasNoSuite(t *testing.T) {
	e := env(t.TempDir())
	e.HasTests = func(string, []string) bool { return false }
	e.ImportReady = func(string) bool { t.Error("import asked"); return false }
	jobs, err := Plan(effFor(t, "", gdFacts()), Request{Kinds: []string{"test", "coverage"}}, e)
	if err != nil || len(jobs) != 2 {
		t.Fatalf("%v %+v", err, jobs)
	}
	for _, j := range jobs {
		if j.Pre != StateUnavailable || j.Note != `none found: plugin.cfg:name="gdUnit4"` {
			t.Errorf("%s: %q %q", j.Name, j.Pre, j.Note)
		}
	}
}

// A project whose Godot binary is not called `godot` names it in its own
// configuration: the table form replaces the command and keeps the rest of
// the lane, the import check included.
func TestPlanRunsTheGodotBinaryAProjectNames(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"."}}}
	src := "[verify.gdscript.test]\ncommands = [\"'C:/Program Files/Godot/Godot_v4.7.1-stable_mono_win64.exe' --headless --quit\"]\n"
	e := env(t.TempDir())
	jobs, err := Plan(effFor(t, src, facts), Request{Kinds: []string{"test"}}, e)
	want := []string{"C:/Program Files/Godot/Godot_v4.7.1-stable_mono_win64.exe", "--headless", "--quit"}
	if err != nil || len(jobs) != 1 || jobs[0].Pre != "" || jobs[0].Origin != "config" || !slices.Equal(jobs[0].Argvs[0], want) {
		t.Fatalf("%v %+v", err, jobs)
	}
	e.ImportReady = func(string) bool { return false }
	jobs, _ = Plan(effFor(t, src, facts), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != StateUnready {
		t.Fatalf("%+v", jobs)
	}
}

func TestPlanGivesPythonItsOwnCoverageFile(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"go", "python"}, Areas: map[string][]string{"python": {"py"}}}
	root := t.TempDir()
	jobs, _ := Plan(effFor(t, "", facts), Request{Kinds: []string{"coverage"}}, env(root))
	if names(jobs) != "coverage/go coverage/python" {
		t.Fatalf("%v", names(jobs))
	}
	_, data := CoverPaths(root, "R", "python", "py")
	if jobs[0].Env != nil || !slices.Equal(jobs[1].Env, []string{"COVERAGE_FILE=" + data}) {
		t.Fatalf("%v / %v", jobs[0].Env, jobs[1].Env)
	}
	if jobs[1].Measure == nil || jobs[1].Reads != nil {
		t.Fatalf("%+v", jobs[1])
	}
}

// dotnet's lanes all restore into obj/ and bin/, so they lock the area; the
// test lane measures into this run's data directory, and coverage reads the
// collector's report from the GUID directory below it, nothing older.
func TestPlanRunsDotnetForACSharpFolder(t *testing.T) {
	root := t.TempDir()
	facts := detect.Facts{Stacks: []string{"csharp"}, Areas: map[string][]string{"csharp": {"."}}}
	jobs, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"lint", "types", "test", "coverage"}}, env(root))
	if err != nil || names(jobs) != "lint/csharp types/csharp test/csharp coverage/csharp" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	_, data := CoverPaths(root, "R", "csharp", ".")
	want := [][]string{
		{"dotnet", "format", "--verify-no-changes"},
		{"dotnet", "build", "--nologo", "--no-incremental", "-warnaserror"},
		{"dotnet", "test", "--nologo", "--collect", "XPlat Code Coverage", "--results-directory", data},
		{`C:\bin\loomux.exe`, "check", "linecov", "--report", data + "/*/coverage.cobertura.xml"},
	}
	for i, j := range jobs {
		if j.Pre != "" || !slices.EqualFunc(j.Argvs, want[i:i+1], slices.Equal) || j.Lock == "" {
			t.Errorf("%s: %+v", j.Name, j)
		}
	}
	if jobs[3].After != 2 || !slices.Equal(jobs[3].Reads, []string{data}) {
		t.Fatalf("coverage: %+v", jobs[3])
	}
	jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"test", "lint"}, Scope: ScopeEdit, File: "src/A.cs"}, env(root))
	if names(jobs) != "test/csharp lint/csharp" || !slices.Equal(jobs[0].Argvs[0], []string{"dotnet", "test", "--nologo"}) ||
		!slices.Equal(jobs[1].Argvs[0], []string{"dotnet", "format", "--verify-no-changes", "--include", "src/A.cs"}) {
		t.Fatalf("edit: %+v", jobs)
	}
}

// global.json choosing Microsoft.Testing.Platform takes dotnet test off the
// VSTest collector. The test lane runs the suite plainly, since a project
// without Microsoft's coverage extension rejects --coverage; coverage runs it
// again through the extension, which writes a GUID-named Cobertura report
// flat into this run's data directory. A test project on xunit.v3 needs no
// Microsoft.NET.Test.Sdk to count as one.
func TestPlanRunsACSharpFolderOnMTP(t *testing.T) {
	root := t.TempDir()
	put(t, root, "Game.sln", "")
	put(t, root, "Game.Tests/Game.Tests.csproj", `<PackageReference Include="xunit.v3" Version="4.0.3" />`)
	facts := detect.Facts{Stacks: []string{"csharp", "mtp"}, Areas: map[string][]string{"csharp": {"."}}}
	e := env(root)
	e.HasTests = HasTests
	kinds := Request{Kinds: []string{"test", "coverage"}}
	jobs, err := Plan(effFor(t, "", facts), kinds, e)
	if err != nil || names(jobs) != "test/csharp coverage/csharp" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	if jobs[0].Pre != "" || !slices.EqualFunc(jobs[0].Argvs, [][]string{{"dotnet", "test", "Game.sln", "--nologo"}}, slices.Equal) {
		t.Errorf("test: %+v", jobs[0])
	}
	if jobs[1].Pre != StateUnavailable || jobs[1].Note != "none found: *.csproj:Microsoft.Testing.Extensions.CodeCoverage" {
		t.Errorf("coverage without the extension: %+v", jobs[1])
	}
	put(t, root, "Game.Tests/Game.Tests.csproj", `<PackageReference Include="xunit.v3" Version="4.0.3" />
<PackageReference Include="Microsoft.Testing.Extensions.CodeCoverage" Version="18.12.0" />`)
	jobs, _ = Plan(effFor(t, "", facts), kinds, e)
	_, data := CoverPaths(root, "R", "csharp", ".")
	report := []string{`C:\bin\loomux.exe`, "check", "linecov", "--report", data + "/*.cobertura.xml"}
	measure := []string{"dotnet", "test", "Game.sln", "--nologo", "--results-directory", data, "--", "--coverage", "--coverage-output-format", "cobertura"}
	if jobs[1].Pre != "" || !slices.EqualFunc(jobs[1].Argvs, [][]string{report}, slices.Equal) || !slices.Equal(jobs[1].Measure, measure) {
		t.Errorf("coverage: %+v", jobs[1])
	}
	for _, j := range jobs {
		if j.Lock != LockPath(root, "csharp", ".") {
			t.Errorf("%s: lock %q", j.Name, j.Lock)
		}
	}
}

// Maven's lanes build into target/ and lock the area. Coverage reads the
// JaCoCo report of the root and of modules one level down; the test lane
// writes them when it measures, through the plugin's full coordinates, so a
// project needs no JaCoCo configuration of its own.
func TestPlanRunsMavenForAJavaProject(t *testing.T) {
	root := t.TempDir()
	facts := detect.Facts{Stacks: []string{"java", "maven"}, Areas: map[string][]string{"java": {"."}}}
	jobs, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"lint", "types", "test", "coverage"}}, env(root))
	if err != nil || names(jobs) != "lint/java types/java test/java coverage/java" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	jacoco := "org.jacoco:jacoco-maven-plugin:0.8.16:"
	want := [][]string{
		{"mvn", "-B", "-q", "checkstyle:check"},
		{"mvn", "-B", "-q", "-DskipTests", "compile", "test-compile"},
		{"mvn", "-B", "-q", jacoco + "prepare-agent", "test", jacoco + "report"},
		{`C:\bin\loomux.exe`, "check", "linecov", "--report", "target/site/jacoco/jacoco.xml", "--report", "*/target/site/jacoco/jacoco.xml"},
	}
	for i, j := range jobs {
		if j.Pre != "" || !slices.EqualFunc(j.Argvs, want[i:i+1], slices.Equal) || j.Lock != LockPath(root, "java", ".") {
			t.Errorf("%s: %+v", j.Name, j)
		}
	}
	if jobs[3].After != 2 {
		t.Fatalf("coverage: %+v", jobs[3])
	}
	jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"test"}}, env(root))
	if !slices.Equal(jobs[0].Argvs[0], []string{"mvn", "-B", "-q", "test"}) {
		t.Fatalf("test alone: %q", jobs[0].Argvs)
	}
	jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"coverage"}}, env(root))
	if !slices.Equal(jobs[0].Measure, want[2]) {
		t.Fatalf("coverage alone measures: %q", jobs[0].Measure)
	}
}

// No Checkstyle runs on every Java version, so the project's pom.xml brings
// its own; without one there is no lint.
func TestPlanLintsMavenOnlyWithCheckstyle(t *testing.T) {
	e := env(t.TempDir())
	var asked []string
	e.HasTests = func(_ string, p []string) bool { asked = append(asked, p...); return false }
	facts := detect.Facts{Stacks: []string{"java", "maven"}, Areas: map[string][]string{"java": {"."}}}
	jobs, _ := Plan(effFor(t, "", facts), Request{Kinds: []string{"lint"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[0].Note != "none found: pom.xml:maven-checkstyle-plugin" {
		t.Fatalf("%+v %v", jobs[0], asked)
	}
}

// Gradle runs through the area's wrapper where it has one, by its absolute
// path (a relative one would be looked up on the PATH), else from the PATH.
func TestPlanRunsGradleThroughItsWrapper(t *testing.T) {
	root := t.TempDir()
	facts := detect.Facts{Stacks: []string{"gradle", "java"}, Areas: map[string][]string{"java": {"."}}}
	kinds := Request{Kinds: []string{"lint", "types", "test", "coverage"}}
	report := []string{`C:\bin\loomux.exe`, "check", "linecov", "--report", "build/reports/jacoco/test/jacocoTestReport.xml", "--report", "*/build/reports/jacoco/test/jacocoTestReport.xml"}
	for _, gradle := range []string{"gradle", filepath.Join(root, wrapperName())} {
		jobs, err := Plan(effFor(t, "", facts), kinds, env(root))
		if err != nil || names(jobs) != "lint/java types/java test/java coverage/java" {
			t.Fatalf("%v %v", err, names(jobs))
		}
		want := [][][]string{
			{{gradle, "checkstyleMain", "checkstyleTest"}},
			{{gradle, "compileJava", "compileTestJava"}},
			{{gradle, "test"}},
			{{gradle, "jacocoTestReport"}, report},
		}
		for i, j := range jobs {
			if j.Pre != "" || !slices.EqualFunc(j.Argvs, want[i], slices.Equal) || j.Lock != LockPath(root, "java", ".") {
				t.Errorf("%s: %q %+v", gradle, j.Argvs, j)
			}
		}
		if jobs[3].After != 2 {
			t.Errorf("coverage: %+v", jobs[3])
		}
		jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"coverage"}}, env(root))
		if !slices.Equal(jobs[0].Measure, []string{gradle, "test", "jacocoTestReport"}) {
			t.Errorf("coverage alone measures: %q", jobs[0].Measure)
		}
		os.WriteFile(filepath.Join(root, wrapperName()), nil, 0o755)
	}
}

// Maven in one area and Gradle in another: each area runs its own build.
func TestPlanRunsEachAreasOwnJavaBuild(t *testing.T) {
	root := t.TempDir()
	facts := detect.Facts{
		Stacks: []string{"gradle", "java", "maven"},
		Areas:  map[string][]string{"java": {"a", "b"}, "maven": {"a"}, "gradle": {"b"}},
	}
	jobs, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"types"}}, env(root))
	if err != nil || names(jobs) != "types/java@a types/java@b" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	if jobs[0].Argvs[0][0] != "mvn" || jobs[0].Origin != "preset" {
		t.Errorf("a: %+v", jobs[0])
	}
	if jobs[1].Argvs[0][0] != "gradle" || jobs[1].Origin != "preset, variant gradle" || jobs[1].Lock != LockPath(root, "java", "b") {
		t.Errorf("b: %+v", jobs[1])
	}
}

// Gradle lints through the checkstyle plugin's tasks, so only a build that
// applies the plugin has a lint.
func TestPlanLintsGradleOnlyWithCheckstyle(t *testing.T) {
	e := env(t.TempDir())
	e.HasTests = func(_ string, p []string) bool { return !slices.Contains(p, "build.gradle*:checkstyle") }
	facts := detect.Facts{Stacks: []string{"gradle", "java"}, Areas: map[string][]string{"java": {"."}}}
	jobs, _ := Plan(effFor(t, "", facts), Request{Kinds: []string{"lint"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[0].Note != "none found: build.gradle*:checkstyle" {
		t.Fatalf("%+v", jobs[0])
	}
}

// An Android build has no compileJava, so its area plans no Gradle lane; a
// plain module beside it keeps its own.
func TestPlanRunsNoJavaBuildForAndroid(t *testing.T) {
	facts := detect.Facts{
		Stacks: []string{"android", "gradle", "java"},
		Areas:  map[string][]string{"java": {"app", "lib"}, "gradle": {"app", "lib"}, "android": {"app"}},
	}
	jobs, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"types"}}, env(t.TempDir()))
	if err != nil || names(jobs) != "types/java@app types/java@lib" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	if jobs[0].Pre != StateNotApplicable || jobs[0].Note != "no command" || jobs[1].Pre != "" {
		t.Fatalf("%+v", jobs)
	}
}

// A Gradle build without the jacoco plugin has no jacocoTestReport task: its
// coverage lane is unavailable, and the test lane stays plain beside it.
func TestPlanSkipsGradleCoverageWithoutJacoco(t *testing.T) {
	e := env(t.TempDir())
	e.HasTests = func(_ string, p []string) bool { return !slices.Contains(p, "build.gradle*:jacoco") }
	facts := detect.Facts{Stacks: []string{"gradle", "java"}, Areas: map[string][]string{"java": {"."}}}
	jobs, _ := Plan(effFor(t, "", facts), Request{Kinds: []string{"test", "coverage"}}, e)
	if !slices.Equal(jobs[0].Argvs[0], []string{"gradle", "test"}) || jobs[0].Pre != "" {
		t.Fatalf("test: %+v", jobs[0])
	}
	if jobs[1].Pre != StateUnavailable || jobs[1].Note != "none found: build.gradle*:jacoco" {
		t.Fatalf("coverage: %+v", jobs[1])
	}
}

var phpOnly = detect.Facts{Stacks: []string{"php"}, Areas: map[string][]string{"php": {"."}}}

// put writes a file below root, its directories included.
func put(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Composer's proxies are PHP scripts, so php runs each tool: a proxy without
// an extension is no program on Windows. Without a configuration of its own
// PHP_CodeSniffer checks PSR-12 and PHPStan the highest level on src; with
// one, each reads it. Coverage is PHPUnit's Cobertura report through linecov.
func TestPlanRunsPHPToolsFromVendor(t *testing.T) {
	root := t.TempDir()
	put(t, root, "src/A.php", "<?php\n")
	_, data := CoverPaths(root, "R", "php", ".")
	all := Request{Kinds: []string{"lint", "types", "test", "coverage"}}
	jobs, err := Plan(effFor(t, "", phpOnly), all, env(root))
	if err != nil || names(jobs) != "lint/php types/php test/php coverage/php" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	want := [][]string{
		{"php", "vendor/bin/phpcs", "--standard=PSR12", "--extensions=php", "--ignore=*/vendor/*", "."},
		{"php", "vendor/bin/phpstan", "analyse", "--no-progress", "--level=max", "src"},
		{"php", "-d", "xdebug.mode=coverage", "vendor/bin/phpunit", "--coverage-cobertura", data},
		{`C:\bin\loomux.exe`, "check", "linecov", "--report", data},
	}
	for i, j := range jobs {
		if j.Pre != "" || !slices.EqualFunc(j.Argvs, want[i:i+1], slices.Equal) {
			t.Errorf("%s: %q %+v", j.Name, j.Argvs, j)
		}
	}
	if jobs[3].After != 2 || jobs[2].After != -1 {
		t.Fatalf("coverage after test only: %+v", jobs)
	}
	jobs, _ = Plan(effFor(t, "", phpOnly), Request{Kinds: []string{"test"}}, env(root))
	if !slices.Equal(jobs[0].Argvs[0], []string{"php", "vendor/bin/phpunit"}) {
		t.Fatalf("test alone: %q", jobs[0].Argvs)
	}
	jobs, _ = Plan(effFor(t, "", phpOnly), Request{Kinds: []string{"coverage"}}, env(root))
	if !slices.Equal(jobs[0].Measure, want[2]) {
		t.Fatalf("coverage alone measures: %q", jobs[0].Measure)
	}
	put(t, root, ".phpcs.xml.dist", "")
	put(t, root, "phpstan.dist.neon", "")
	jobs, _ = Plan(effFor(t, "", phpOnly), Request{Kinds: []string{"lint", "types"}}, env(root))
	if !slices.Equal(jobs[0].Argvs[0], []string{"php", "vendor/bin/phpcs"}) ||
		!slices.Equal(jobs[1].Argvs[0], []string{"php", "vendor/bin/phpstan", "analyse", "--no-progress"}) {
		t.Fatalf("configured: %+v", jobs)
	}
}

// PHP_CodeSniffer looks for its configuration up from the working directory,
// PHPStan only in it: an area below the root's files takes the root's
// phpcs.xml, but not its phpstan.neon.
func TestPlanFindsThePHPConfigurationWhereEachToolLooks(t *testing.T) {
	root := t.TempDir()
	put(t, root, "app/src/A.php", "<?php\n")
	put(t, root, "phpcs.xml", "")
	put(t, root, "phpstan.neon", "")
	facts := detect.Facts{Stacks: []string{"php"}, Areas: map[string][]string{"php": {"app"}}}
	jobs, _ := Plan(effFor(t, "", facts), Request{Kinds: []string{"lint", "types"}}, env(root))
	if !slices.Equal(jobs[0].Argvs[0], []string{"php", "vendor/bin/phpcs"}) ||
		!slices.Equal(jobs[1].Argvs[0], []string{"php", "vendor/bin/phpstan", "analyse", "--no-progress", "--level=max", "src"}) {
		t.Fatalf("%+v", jobs)
	}
}

// Without a configuration PHPStan checks the directories composer.json loads
// the project's classes from (autoload, not autoload-dev), those that exist;
// without any, src; without src either, the lane has nothing to check.
func TestPlanFindsThePHPSourcesForPHPStan(t *testing.T) {
	types := func(root string) Job {
		t.Helper()
		jobs, err := Plan(effFor(t, "", phpOnly), Request{Kinds: []string{"types"}}, env(root))
		if err != nil {
			t.Fatal(err)
		}
		return jobs[0]
	}
	analyse := []string{"php", "vendor/bin/phpstan", "analyse", "--no-progress", "--level=max"}
	laravel := t.TempDir()
	put(t, laravel, "composer.json", `{"autoload": {"psr-4": {"App\\": "app/", "Root\\": "", "Up\\": "../up/", "Database\\Seeders\\": "database/seeders/"},
		"psr-0": {"Old_": ["lib/", "missing/"]}, "classmap": ["database/seeders/", "helpers.php"]},
		"autoload-dev": {"psr-4": {"Tests\\": "tests/"}}}`)
	for _, f := range []string{"app/A.php", "database/seeders/S.php", "lib/Old/L.php", "helpers.php", "tests/ATest.php", "src/B.php"} {
		put(t, laravel, f, "<?php\n")
	}
	if got := types(laravel); got.Pre != "" || !slices.Equal(got.Argvs[0], append(slices.Clone(analyse), "app", "database/seeders", "helpers.php", "lib")) {
		t.Errorf("autoload: %+v", got)
	}
	plain := t.TempDir()
	put(t, plain, "composer.json", `{"autoload": {"psr-4": {"App\\": "missing/"}}}`)
	put(t, plain, "src/A.php", "<?php\n")
	if got := types(plain); got.Pre != "" || !slices.Equal(got.Argvs[0], append(slices.Clone(analyse), "src")) {
		t.Errorf("src: %+v", got)
	}
	put(t, plain, "composer.json", `{"autoload": `)
	if got := types(plain); got.Pre != "" || !slices.Equal(got.Argvs[0], append(slices.Clone(analyse), "src")) {
		t.Errorf("unreadable composer.json: %+v", got)
	}
	bare := t.TempDir()
	put(t, bare, "composer.json", `{"autoload": {"psr-4": {"App\\": ["", 1, "missing/"]}}}`)
	if got := types(bare); got.Pre != StateUnavailable || got.Note != "none found: phpstan.neon, composer.json autoload or src" || Red(got.Pre, ScopeCheck) {
		t.Errorf("nothing to check: %+v", got)
	}
	put(t, bare, "phpstan.neon", "")
	if got := types(bare); got.Pre != "" || !slices.Equal(got.Argvs[0], analyse[:4]) {
		t.Errorf("configured: %+v", got)
	}
}

// An edit sniffs its own file and has php parse it, in the standard the
// project chose or PSR-12.
func TestPlanLintsAnEditedPHPFile(t *testing.T) {
	root := t.TempDir()
	req := Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "src/A.php"}
	for _, standard := range [][]string{{"--standard=PSR12"}, nil} {
		jobs, _ := Plan(effFor(t, "", phpOnly), req, env(root))
		want := [][]string{append(append([]string{"php", "vendor/bin/phpcs"}, standard...), "src/A.php"), {"php", "-l", "src/A.php"}}
		if !slices.EqualFunc(jobs[0].Argvs, want, slices.Equal) {
			t.Errorf("%q", jobs[0].Argvs)
		}
		put(t, root, "phpcs.xml", "")
	}
}

// Review Focus 5: before composer install there is no vendor/bin, and every
// lane on a tool from there is unavailable, not red; the graph still runs.
// php -l needs php alone, so an edit still has the file parsed.
func TestPHPLanesWithoutVendorAreUnavailable(t *testing.T) {
	root := t.TempDir()
	put(t, root, "tests/ATest.php", "")
	put(t, root, "src/A.php", "")
	e := env(root)
	e.HasTests = HasTests
	edit := Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "src/A.php"}
	jobs, _ := Plan(effFor(t, "", phpOnly), edit, e)
	if jobs[0].Pre != "" || !slices.EqualFunc(jobs[0].Argvs, [][]string{{"php", "-l", "src/A.php"}}, slices.Equal) {
		t.Errorf("edit: %+v", jobs[0])
	}
	all := Request{Kinds: []string{"lint", "types", "test", "coverage"}}
	jobs, _ = Plan(effFor(t, "", phpOnly), all, e)
	for i, tool := range []string{"phpcs", "phpstan", "phpunit", "phpunit"} {
		if jobs[i].Pre != StateUnavailable || jobs[i].Note != "none found: vendor/bin/"+tool || Red(jobs[i].Pre, ScopeCheck) {
			t.Errorf("%s: %+v", jobs[i].Name, jobs[i])
		}
	}
	put(t, root, "vendor/bin/phpunit", "")
	jobs, _ = Plan(effFor(t, "", phpOnly), all, e)
	if jobs[0].Pre != StateUnavailable || jobs[2].Pre != "" || jobs[3].Pre != "" {
		t.Fatalf("with PHPUnit alone: %+v", jobs)
	}
}

var tsOnly = detect.Facts{Stacks: []string{"typescript"}, Areas: map[string][]string{"typescript": {"."}}}

// nodeProject is a TypeScript project before npm install: vitest named in
// package.json, a tsconfig.json and one source.
func nodeProject(t *testing.T) (string, PlanEnv) {
	t.Helper()
	root := t.TempDir()
	put(t, root, "package.json", `{"devDependencies": {"vitest": "5.1.0"}}`)
	put(t, root, "tsconfig.json", "{}")
	put(t, root, "src/a.ts", "")
	put(t, root, "src/a.test.ts", "")
	e := env(root)
	e.HasTests = HasTests
	return root, e
}

// Without a TTY npx answers its own install prompt and fetches the newest
// tool unpinned: before npm install every lane is unavailable, not red, and
// none runs npx.
func TestTypescriptLanesWithoutNodeModulesAreUnavailable(t *testing.T) {
	root, e := nodeProject(t)
	all := Request{Kinds: []string{"lint", "types", "test", "coverage"}}
	jobs, _ := Plan(effFor(t, "", tsOnly), all, e)
	for i, tool := range []string{"eslint", "tsc", "vitest", "vitest"} {
		if jobs[i].Pre != StateUnavailable || jobs[i].Note != "none found: node_modules/.bin/"+tool || Red(jobs[i].Pre, ScopeCheck) {
			t.Errorf("%s: %+v", jobs[i].Name, jobs[i])
		}
	}
	edit := Request{Kinds: []string{"lint", "types"}, Scope: ScopeEdit, File: "src/a.ts"}
	jobs, _ = Plan(effFor(t, "", tsOnly), edit, e)
	if len(jobs) != 2 || jobs[0].Pre != StateUnavailable || jobs[1].Pre != StateUnavailable {
		t.Errorf("edit: %+v", jobs)
	}
	// tsc looks for its tsconfig.json from the area upwards, so one in a
	// subdirectory leaves it nothing of the project's to check.
	put(t, root, "node_modules/.bin/tsc", "")
	os.Remove(filepath.Join(root, "tsconfig.json"))
	put(t, root, "e2e/tsconfig.json", "{}")
	jobs, _ = Plan(effFor(t, "", tsOnly), Request{Kinds: []string{"types"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[0].Note != "none found: ./tsconfig.json" {
		t.Errorf("without tsconfig.json: %+v", jobs[0])
	}
	// A variant does not inherit the guard of the lane it replaces.
	put(t, root, "node_modules/.bin/eslint", "")
	biome := detect.Facts{Stacks: []string{"biome", "typescript"}, Areas: tsOnly.Areas}
	jobs, _ = Plan(effFor(t, "", biome), Request{Kinds: []string{"lint"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[0].Note != "none found: node_modules/.bin/biome" {
		t.Errorf("biome: %+v", jobs[0])
	}
	put(t, root, "node_modules/.bin/biome", "")
	jobs, _ = Plan(effFor(t, "", biome), Request{Kinds: []string{"lint"}}, e)
	if jobs[0].Pre != "" || !slices.Equal(jobs[0].Argvs[0], []string{"npx", "biome", "check", "."}) {
		t.Errorf("biome installed: %+v", jobs[0])
	}
}

// With the tools installed the lanes run them, and coverage is vitest's lcov
// report through linecov, measured in the test lane when both run.
func TestPlanRunsTheInstalledNodeTools(t *testing.T) {
	root, e := nodeProject(t)
	for _, tool := range []string{"node_modules/.bin/eslint", "node_modules/.bin/tsc", "node_modules/.bin/vitest", "node_modules/@vitest/coverage-v8/package.json"} {
		put(t, root, tool, "")
	}
	measuring := []string{"npx", "vitest", "run", "--coverage", "--coverage.reporter=lcov"}
	all := Request{Kinds: []string{"lint", "types", "test", "coverage"}}
	jobs, err := Plan(effFor(t, "", tsOnly), all, e)
	if err != nil || names(jobs) != "lint/typescript types/typescript test/typescript coverage/typescript" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	want := [][]string{
		{"npx", "eslint", "."},
		{"npx", "tsc", "--noEmit"},
		measuring,
		{`C:\bin\loomux.exe`, "check", "linecov", "--report", "coverage/lcov.info"},
	}
	for i, j := range jobs {
		if j.Pre != "" || !slices.EqualFunc(j.Argvs, want[i:i+1], slices.Equal) {
			t.Errorf("%s: %q %+v", j.Name, j.Argvs, j)
		}
	}
	if jobs[3].After != 2 {
		t.Fatalf("coverage after test: %+v", jobs[3])
	}
	jobs, _ = Plan(effFor(t, "", tsOnly), Request{Kinds: []string{"coverage"}}, e)
	if !slices.Equal(jobs[0].Measure, measuring) {
		t.Fatalf("coverage alone measures: %q", jobs[0].Measure)
	}
	// Without the coverage provider vitest --coverage fails: the test lane
	// runs plain, and coverage has nothing to read.
	os.RemoveAll(filepath.Join(root, "node_modules", "@vitest"))
	jobs, _ = Plan(effFor(t, "", tsOnly), all, e)
	if !slices.EqualFunc(jobs[2].Argvs, [][]string{{"npx", "vitest", "run"}}, slices.Equal) ||
		jobs[3].Pre != StateUnavailable || jobs[3].Note != "none found: node_modules/@vitest/coverage-v8/package.json" {
		t.Fatalf("without coverage-v8: %+v", jobs[2:])
	}
}

// Jest is a variant like Maven and Gradle: its lanes run jest in CI mode,
// measure with lcov for linecov, and wait for jest in node_modules.
func TestJestVariantRunsJest(t *testing.T) {
	root := t.TempDir()
	put(t, root, "package.json", `{"devDependencies": {"jest": "30.5.2"}}`)
	put(t, root, "src/a.js", "")
	put(t, root, "src/a.test.js", "")
	e := env(root)
	e.HasTests = HasTests
	jest := detect.Facts{Stacks: []string{"jest", "typescript"}, Areas: map[string][]string{"typescript": {"."}, "jest": {"."}}}
	all := Request{Kinds: []string{"test", "coverage"}}
	jobs, _ := Plan(effFor(t, "", jest), all, e)
	for _, j := range jobs {
		if j.Pre != StateUnavailable || j.Note != "none found: node_modules/.bin/jest" {
			t.Errorf("before npm install %s: %+v", j.Name, j)
		}
	}
	put(t, root, "node_modules/.bin/jest", "")
	jobs, _ = Plan(effFor(t, "", jest), all, e)
	measuring := []string{"npx", "jest", "--ci", "--coverage", "--coverageReporters=lcov"}
	if !slices.EqualFunc(jobs[0].Argvs, [][]string{measuring}, slices.Equal) ||
		!slices.EqualFunc(jobs[1].Argvs, [][]string{{`C:\bin\loomux.exe`, "check", "linecov", "--report", "coverage/lcov.info"}}, slices.Equal) {
		t.Errorf("installed: %q %q", jobs[0].Argvs, jobs[1].Argvs)
	}
	jobs, _ = Plan(effFor(t, "", jest), Request{Kinds: []string{"test"}}, e)
	if !slices.EqualFunc(jobs[0].Argvs, [][]string{{"npx", "jest", "--ci"}}, slices.Equal) {
		t.Errorf("test alone: %q", jobs[0].Argvs)
	}
	// biome shapes lint alone, jest test and coverage: both apply.
	put(t, root, "node_modules/.bin/biome", "")
	both := detect.Facts{Stacks: []string{"biome", "jest", "typescript"}, Areas: jest.Areas}
	jobs, _ = Plan(effFor(t, "", both), Request{Kinds: []string{"lint", "test"}}, e)
	if !slices.EqualFunc(jobs[0].Argvs, [][]string{{"npx", "biome", "check", "."}}, slices.Equal) ||
		!slices.EqualFunc(jobs[1].Argvs, [][]string{{"npx", "jest", "--ci"}}, slices.Equal) {
		t.Errorf("biome and jest: %+v", jobs)
	}
	// jest without a test file to find would fail; the lanes wait for one.
	os.Remove(filepath.Join(root, "src", "a.test.js"))
	jobs, _ = Plan(effFor(t, "", jest), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[0].Note != "no tests found" {
		t.Errorf("without test files: %+v", jobs[0])
	}
}

// Only a measuring test asks for the coverage lane's guard: an edit of a
// GDScript file walks no tree for plugin.cfg.
func TestOnlyAMeasuringTestLooksForTheCoverageGuard(t *testing.T) {
	e := env(t.TempDir())
	calls := 0
	e.HasTests = func(string, []string) bool { calls++; return true }
	facts := detect.Facts{Stacks: []string{"gdscript"}, Areas: map[string][]string{"gdscript": {"."}}}
	if _, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "a.gd"}, e); err != nil || calls != 0 {
		t.Fatalf("%v, %d walks", err, calls)
	}
}

// This repository's own gate: dsh-loomux/ is a JavaScript package without
// dependencies, tsconfig.json or vitest. It becomes a typescript area, yet
// no lane of it runs, and the verdict of the run stays green.
func TestAPackageWithoutToolsLeavesTheGateGreen(t *testing.T) {
	root := t.TempDir()
	put(t, root, "go.mod", "module x\n")
	put(t, root, "dsh-loomux/package.json", `{"name": "dsh-loomux", "type": "module", "scripts": {"test": "node --test"}}`)
	put(t, root, "dsh-loomux/index.js", "export {}\n")
	put(t, root, "dsh-loomux/test/a.test.js", "import test from 'node:test'\n")
	facts := detect.Detect(os.DirFS(root))
	if !slices.Equal(facts.Areas["typescript"], []string{"dsh-loomux"}) {
		t.Fatalf("%+v", facts)
	}
	e := env(root)
	e.HasTests = HasTests
	e.GraphReady = func(string) (bool, string) { return true, "" }
	kinds := Kinds()
	jobs, err := Plan(effFor(t, withRules, facts), Request{Kinds: kinds}, e)
	if err != nil {
		t.Fatal(err)
	}
	notes := map[string]string{
		"lint":     "none found: node_modules/.bin/eslint",
		"types":    "none found: ./tsconfig.json",
		"test":     "none found: node_modules/.bin/vitest",
		"coverage": "none found: node_modules/.bin/vitest",
		"graph":    "graph covered by graph/go",
		"rules":    "rules covered by rules/go",
	}
	outs := []Outcome{}
	for _, j := range jobs {
		if j.Stack == "typescript" && (j.Pre == "" || j.Note != notes[j.Kind] || len(j.Argvs) != 0) {
			t.Errorf("%s runs: %+v", j.Name, j)
		}
		outs = append(outs, Outcome{Job: j, State: cmp.Or(j.Pre, StateOK)})
	}
	if code, _ := CheckVerdict(kinds, outs, false); code != 0 {
		t.Fatalf("verdict %d", code)
	}
}

// A workspace member finds the tools and the vitest its root hoists, as npx
// does: node_modules and package.json are looked for from the area up to
// the repository root. ./tsconfig.json stays the area's own, and a
// sibling's package.json names nothing for it.
func TestWorkspaceMemberFindsWhatItsRootHoists(t *testing.T) {
	root := t.TempDir()
	put(t, root, "package.json", `{"workspaces": ["packages/*"], "devDependencies": {"vitest": "5.1.0"}}`)
	put(t, root, "tsconfig.json", "{}")
	for _, tool := range []string{"node_modules/.bin/eslint", "node_modules/.bin/tsc", "node_modules/.bin/vitest", "node_modules/@vitest/coverage-v8/package.json"} {
		put(t, root, tool, "")
	}
	put(t, root, "packages/a/package.json", `{"name": "a"}`)
	put(t, root, "packages/a/src/x.ts", "")
	e := env(root)
	e.HasTests = HasTests
	member := detect.Facts{Stacks: []string{"typescript"}, Areas: map[string][]string{"typescript": {"packages/a"}}}
	all := Request{Kinds: []string{"lint", "types", "test", "coverage"}}
	// The root's vitest gives a member without test files no test lane: the
	// runner would fail on finding none.
	jobs, _ := Plan(effFor(t, "", member), all, e)
	for _, j := range jobs[2:] {
		if j.Pre != StateUnavailable || j.Note != "no tests found" {
			t.Errorf("without test files %s: %+v", j.Name, j)
		}
	}
	put(t, root, "packages/a/src/x.test.ts", "")
	jobs, _ = Plan(effFor(t, "", member), all, e)
	want := []struct {
		pre  State
		note string
	}{{"", ""}, {StateUnavailable, "none found: ./tsconfig.json"}, {"", ""}, {"", ""}}
	for i, w := range want {
		if jobs[i].Pre != w.pre || jobs[i].Note != w.note {
			t.Errorf("%s: %+v", jobs[i].Name, jobs[i])
		}
	}
	if len(jobs[2].Argvs) == 0 || !slices.Contains(jobs[2].Argvs[0], "--coverage") {
		t.Errorf("test runs unmeasured: %q", jobs[2].Argvs)
	}
	var b strings.Builder
	WriteShow(&b, effFor(t, "", member), []string{"test"}, e)
	if !strings.Contains(b.String(), "# typescript: areas packages/a, tests found") {
		t.Errorf("show: %s", b.String())
	}
	// vitest only in a sibling's package.json is no test signal here.
	put(t, root, "package.json", `{"workspaces": ["packages/*"]}`)
	put(t, root, "packages/b/package.json", `{"devDependencies": {"vitest": "5.1.0"}}`)
	jobs, _ = Plan(effFor(t, "", member), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[0].Note != "none found: package.json:vitest" {
		t.Errorf("sibling's vitest: %+v", jobs[0])
	}
}

// Other stacks keep their guards in the area: PHP's vendor/bin and Python's
// pyproject.toml in the root speak for no member.
func TestOnlyNodeGuardsLookAboveTheArea(t *testing.T) {
	root := t.TempDir()
	put(t, root, "vendor/bin/phpunit", "")
	put(t, root, "pyproject.toml", "[tool.pytest.ini_options]\n")
	put(t, root, "m/src/a.py", "")
	put(t, root, "m/ATest.php", "")
	e := env(root)
	e.HasTests = HasTests
	php := detect.Facts{Stacks: []string{"php"}, Areas: map[string][]string{"php": {"m"}}}
	jobs, _ := Plan(effFor(t, "", php), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[0].Note != "none found: vendor/bin/phpunit" {
		t.Errorf("php: %+v", jobs[0])
	}
	python := detect.Facts{Stacks: []string{"python"}, Areas: map[string][]string{"python": {"m"}}}
	jobs, _ = Plan(effFor(t, "", python), Request{Kinds: []string{"test"}}, e)
	if jobs[0].Pre != StateUnavailable || jobs[0].Note != "no tests found" {
		t.Errorf("python: %+v", jobs[0])
	}
}

// A test project builds the project it references into that project's obj/
// and bin/, beside the build of the project itself: every C# area shares the
// one lock of the repository.
func TestPlanLocksEveryCSharpAreaWithOneLock(t *testing.T) {
	root := t.TempDir()
	facts := detect.Facts{Stacks: []string{"csharp"}, Areas: map[string][]string{"csharp": {"App", "App.Tests"}}}
	jobs, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"types", "test"}}, env(root))
	if err != nil || len(jobs) != 4 {
		t.Fatalf("%v %v", err, names(jobs))
	}
	for _, j := range jobs {
		if j.Lock != LockPath(root, "csharp", ".") {
			t.Errorf("%s: lock %q", j.Name, j.Lock)
		}
	}
}

// Godot writes Game.sln beside Game.csproj, and dotnet without a target
// refuses a folder with both: the lanes name the area's one solution. Two
// solutions name none, and dotnet says which to pick.
func TestPlanNamesTheSolutionBesideItsProject(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"Game.sln", "Game.csproj"} {
		os.WriteFile(filepath.Join(root, f), nil, 0o644)
	}
	facts := detect.Facts{Stacks: []string{"csharp"}, Areas: map[string][]string{"csharp": {"."}}}
	jobs, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"lint", "types", "test", "coverage"}}, env(root))
	if err != nil {
		t.Fatal(err)
	}
	_, data := CoverPaths(root, "R", "csharp", ".")
	want := [][]string{
		{"dotnet", "format", "Game.sln", "--verify-no-changes"},
		{"dotnet", "build", "Game.sln", "--nologo", "--no-incremental", "-warnaserror"},
		{"dotnet", "test", "Game.sln", "--nologo", "--collect", "XPlat Code Coverage", "--results-directory", data},
	}
	for i, w := range want {
		if !slices.Equal(jobs[i].Argvs[0], w) {
			t.Errorf("%s: %q", jobs[i].Name, jobs[i].Argvs)
		}
	}
	jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"coverage"}}, env(root))
	if !slices.Equal(jobs[0].Measure, want[2]) {
		t.Errorf("measure: %q", jobs[0].Measure)
	}
	jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "A.cs"}, env(root))
	if !slices.Equal(jobs[0].Argvs[0], []string{"dotnet", "format", "Game.sln", "--verify-no-changes", "--include", "A.cs"}) {
		t.Errorf("edit: %q", jobs[0].Argvs)
	}
	os.WriteFile(filepath.Join(root, "Tools.slnx"), nil, 0o644)
	jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"types"}}, env(root))
	if !slices.Equal(jobs[0].Argvs[0], []string{"dotnet", "build", "--nologo", "--no-incremental", "-warnaserror"}) {
		t.Errorf("two solutions: %q", jobs[0].Argvs)
	}
}

func TestPlanNamesEveryAreaInOrder(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"typescript"}, Areas: map[string][]string{"typescript": {"web", "admin"}}}
	jobs, _ := Plan(effFor(t, "", facts), Request{Kinds: []string{"test", "lint"}}, env(t.TempDir()))
	if names(jobs) != "test/typescript@admin test/typescript@web lint/typescript@admin lint/typescript@web" {
		t.Fatalf("%v", names(jobs))
	}
}

func TestPlanLinksPerArea(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"go"}, Areas: map[string][]string{"go": {"b", "a"}}}
	root := t.TempDir()
	jobs, _ := Plan(effFor(t, "", facts), Request{Kinds: []string{"test", "coverage"}}, env(root))
	if names(jobs) != "test/go@a test/go@b coverage/go@a coverage/go@b" || jobs[2].After != 0 || jobs[3].After != 1 {
		t.Fatalf("%+v", jobs)
	}
	profile, data := CoverPaths(root, "R", "go", "b")
	if !slices.Equal(jobs[3].Reads, []string{profile}) || data == profile {
		t.Fatalf("%v", jobs[3].Reads)
	}
}

func TestPlanKeepsUnknownPlaceholders(t *testing.T) {
	root := t.TempDir()
	src := "[verify.go]\nlint = [\"echo {x} {area}\", \"echo {coverdata}\"]\n"
	jobs, _ := Plan(effFor(t, src, goOnly), Request{Kinds: []string{"lint"}}, env(root))
	_, data := CoverPaths(root, "R", "go", ".")
	if strings.Join(jobs[0].Argvs[0], " ") != "echo {x} "+root || jobs[0].Argvs[1][1] != data {
		t.Fatalf("%v", jobs[0].Argvs)
	}
}

func TestPlanDoesNotWriteIntoTheLane(t *testing.T) {
	eff := effFor(t, "", goOnly)
	before := slices.Clone(eff.Stacks["go"]["coverage"].Lane.Commands)
	if _, err := Plan(eff, Request{Kinds: []string{"coverage"}}, env(t.TempDir())); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(eff.Stacks["go"]["coverage"].Lane.Commands, before) {
		t.Fatalf("%v", eff.Stacks["go"]["coverage"].Lane.Commands)
	}
}

func TestPlanReturnsASplitError(t *testing.T) {
	bad := func(l Lane) Effective {
		return Effective{
			Stacks: map[string]map[string]Resolved{"go": {"coverage": {Lane: l, Defined: true}}},
			Areas:  map[string][]string{"go": {"."}},
			Active: []string{"go"},
		}
	}
	for _, l := range []Lane{
		{Commands: []string{"a 'b"}},
		{Commands: []string{"{coverprofile}"}, Measure: "a 'b", After: "test"},
	} {
		if _, err := Plan(bad(l), Request{Kinds: []string{"coverage"}}, env(t.TempDir())); err == nil || !strings.Contains(err.Error(), "unclosed quote") {
			t.Fatalf("%+v: %v", l, err)
		}
	}
}

func TestExpandProfile(t *testing.T) {
	cfg, _ := parse(t, "")
	cases := []struct {
		in   string
		want []string
		err  string
	}{
		{"all", []string{"lint", "types", "test", "coverage", "graph"}, ""},
		{"rules", nil, ""},
		{"graph", []string{"graph"}, ""},
		{"edit", []string{"lint", "types"}, ""},
		{" test , lint,test ", []string{"test", "lint"}, ""},
		{"coverage", []string{"coverage"}, ""},
		{"lint,style", nil, `unknown check "style"; kinds: lint, types, test, coverage, graph, rules; profiles: edit, precommit, stop`},
		{"", nil, `"" names no check`},
		{" , ", nil, `" , " names no check`},
	}
	for _, c := range cases {
		got, err := ExpandProfile(cfg, c.in)
		if c.err != "" {
			if err == nil || err.Error() != c.err {
				t.Fatalf("%q: %v", c.in, err)
			}
			continue
		}
		if err != nil || !slices.Equal(got, c.want) {
			t.Fatalf("%q: %v %v", c.in, got, err)
		}
	}
	got, _ := ExpandProfile(cfg, "precommit")
	got[0] = "x"
	if cfg.Profiles["precommit"][0] != "lint" {
		t.Fatal("ExpandProfile hands out the profile itself")
	}
}

// A request names its kinds when it lists them or calls a profile the
// project set itself; a built-in profile and `all` name none.
func TestStrictMeansAskedForByName(t *testing.T) {
	cfg, _ := parse(t, "[verify.profiles]\nprecommit = [\"lint\", \"test\"]\nfast = [\"lint\"]\n")
	for request, want := range map[string]bool{
		"all": false, "stop": false, "edit": false,
		"precommit": true, "fast": true, "test": true, "lint,types": true,
	} {
		if got := Strict(cfg, request); got != want {
			t.Errorf("%q: %v, want %v", request, got, want)
		}
	}
	if def, _ := parse(t, ""); Strict(def, "precommit") {
		t.Error("the built-in precommit profile names its kinds")
	}
}

func TestImportReadyAsksForTheClassCache(t *testing.T) {
	dir := t.TempDir()
	if ImportReady(dir) {
		t.Fatal("a project never imported is not ready")
	}
	os.MkdirAll(filepath.Join(dir, ".godot"), 0o755)
	os.WriteFile(filepath.Join(dir, ".godot", "global_script_class_cache.cfg"), nil, 0o644)
	if !ImportReady(dir) {
		t.Fatal("the class cache marks an imported project")
	}
}

// A test lane switched off names no command, so nobody has vouched for tests:
// the coverage lane still asks whether there are any.
func TestPlanDoesNotTrustATestLaneSwitchedOff(t *testing.T) {
	e := env(t.TempDir())
	e.HasTests = func(string, []string) bool { return false }
	jobs, err := Plan(effFor(t, "[verify.go]\ntest = false\n", goOnly), Request{Kinds: []string{"coverage"}}, e)
	if err != nil || len(jobs) != 1 || jobs[0].Pre != StateUnavailable {
		t.Fatalf("%v %+v", err, jobs)
	}
}

// A test lane switched off measures nothing, so coverage cannot wait for it:
// it measures by itself, or fails where it has no measure step.
func TestPlanCoverageMeasuresItselfWhenTestIsSwitchedOff(t *testing.T) {
	req := Request{Kinds: []string{"test", "coverage"}}
	jobs, err := Plan(effFor(t, "[verify.go]\ntest = false\n", goOnly), req, env(t.TempDir()))
	if err != nil || len(jobs) != 2 || jobs[0].Pre != StateNotApplicable {
		t.Fatalf("%v %+v", err, jobs)
	}
	if cov := jobs[1]; cov.After != -1 || len(cov.Measure) == 0 || cov.Pre != "" {
		t.Fatalf("%+v", cov)
	}

	// {coverdata}: the load check already refuses a lone {coverprofile}.
	src := "[verify.go]\ntest = false\ncoverage = \"report {coverdata}\"\n"
	jobs, err = Plan(effFor(t, src, goOnly), req, env(t.TempDir()))
	if err != nil || jobs[1].Pre != StateFailed || jobs[1].After != -1 {
		t.Fatalf("%v %+v", err, jobs[1])
	}
}

// A test lane that found no tests still hands its state on: coverage waits
// for it and inherits unavailable.
func TestSettleStillLinksATestLaneWithoutTests(t *testing.T) {
	jobs := []Job{
		{Name: "test/go", Kind: "test", Stack: "go", Area: ".", After: -1, Pre: StateUnavailable},
		{Name: "coverage/go", Kind: "coverage", Stack: "go", Area: ".", After: -1},
	}
	l := link{after: "test", measure: "go test ./..."}
	if err := settle(jobs, []link{{}, l}, 1, Request{Kinds: []string{"test", "coverage"}}, PlanEnv{}); err != nil {
		t.Fatal(err)
	}
	if jobs[1].After != 0 || len(jobs[1].Measure) != 0 {
		t.Fatalf("%+v", jobs[1])
	}
}

// A string override of test drops the preset's measuring, so the test lane
// writes no profile: coverage must not wait for it to, and measures itself.
func TestPlanCoverageMeasuresItselfWhenTestWritesNothingItReads(t *testing.T) {
	root := t.TempDir()
	req := Request{Kinds: []string{"test", "coverage"}}
	jobs, err := Plan(effFor(t, "[verify.go]\ntest = \"go test ./...\"\n", goOnly), req, env(root))
	if err != nil || len(jobs) != 2 {
		t.Fatalf("%v %+v", err, jobs)
	}
	profile, _ := CoverPaths(root, "R", "go", ".")
	cov := jobs[1]
	if cov.After != -1 || !slices.Contains(cov.Measure, "-coverprofile="+profile) || !slices.Equal(cov.Reads, []string{profile}) {
		t.Fatalf("%+v", cov)
	}

	// Without a measure step nothing in the run writes the profile.
	src := "[verify.go]\ntest = \"go test ./...\"\ncoverage = \"report {coverdata}\"\n"
	jobs, err = Plan(effFor(t, src, goOnly), req, env(root))
	if err != nil || jobs[1].Pre != StateFailed || jobs[1].After != -1 || !strings.Contains(jobs[1].Note, "does not write") {
		t.Fatalf("%v %+v", err, jobs[1])
	}
}

// Every Python lane gets COVERAGE_FILE, measuring or not, so the environment
// cannot tell a writer. The preset's test runs its measuring form: coverage
// waits for it, and reads the data file through that variable, unchecked.
func TestPlanLinksPythonCoverageToTheMeasuringTestLane(t *testing.T) {
	jobs, err := Plan(effFor(t, "", pythonOnly), Request{Kinds: []string{"test", "coverage"}}, env(t.TempDir()))
	if err != nil || jobs[1].After != 0 || jobs[1].Measure != nil || jobs[1].Reads != nil {
		t.Fatalf("%v %+v", err, jobs[1])
	}
}

func TestSettleMarksALaneThatReadsItsPredecessor(t *testing.T) {
	req := Request{Kinds: []string{"test", "coverage"}}
	jobs, _ := Plan(effFor(t, "", goOnly), req, env(t.TempDir()))
	if jobs[0].Consumes || !jobs[1].Consumes || jobs[1].After != 0 {
		t.Fatalf("go: %+v", jobs)
	}
	// Python's report reads the data file through the environment.
	jobs, _ = Plan(effFor(t, "", pythonOnly), req, env(t.TempDir()))
	if !jobs[1].Consumes || jobs[1].Reads != nil || jobs[1].After != 0 {
		t.Fatalf("python: %+v", jobs[1])
	}
	// after only orders: a lane that reads nothing waits and consumes nothing.
	src := "[verify.go.coverage]\ncommands = [\"echo\"]\nafter = \"test\"\n"
	jobs, _ = Plan(effFor(t, src, goOnly), req, env(t.TempDir()))
	if jobs[1].Consumes || jobs[1].After != 0 {
		t.Fatalf("ordering only: %+v", jobs[1])
	}
}

// A string override of test drops the measuring form; the test lane still
// carries COVERAGE_FILE but writes nothing, so coverage measures itself, and
// without a measure step it has nothing to report on.
func TestPlanPythonCoverageMeasuresItselfBesideATestOverride(t *testing.T) {
	req := Request{Kinds: []string{"test", "coverage"}}
	src := "[verify.python]\ntest = \"uv run pytest\"\n"
	jobs, err := Plan(effFor(t, src, pythonOnly), req, env(t.TempDir()))
	if err != nil || jobs[1].After != -1 || !slices.Contains(jobs[1].Measure, "coverage") || jobs[1].Reads != nil {
		t.Fatalf("%v %+v", err, jobs[1])
	}
	src += "coverage = \"uv run coverage report\"\n"
	jobs, err = Plan(effFor(t, src, pythonOnly), req, env(t.TempDir()))
	if err != nil || jobs[1].Pre != StateFailed || jobs[1].After != -1 || !strings.Contains(jobs[1].Note, "does not write") {
		t.Fatalf("%v %+v", err, jobs[1])
	}
}

// A coverage lane that does not report with coverage.py reads no data file,
// however the environment is set: alone it just runs, and beside a test
// that measures nothing it waits for it like any lane that reads nothing.
func TestPlanPythonCoverageWithoutCoveragePyReadsNothing(t *testing.T) {
	src := "[verify.python]\ncoverage = \"uv run pytest --cov=src --cov-fail-under=100\"\n"
	jobs, err := Plan(effFor(t, src, pythonOnly), Request{Kinds: []string{"coverage"}}, env(t.TempDir()))
	if err != nil || jobs[0].Pre != "" || jobs[0].After != -1 || jobs[0].Measure != nil || len(jobs[0].Argvs) != 1 {
		t.Fatalf("%v %+v", err, jobs[0])
	}
	src += "test = \"uv run pytest\"\n"
	jobs, err = Plan(effFor(t, src, pythonOnly), Request{Kinds: []string{"test", "coverage"}}, env(t.TempDir()))
	if err != nil || jobs[1].Pre != "" || jobs[1].After != 0 || jobs[1].Measure != nil {
		t.Fatalf("%v %+v", err, jobs[1])
	}
}

func TestReportsWithCoveragePy(t *testing.T) {
	for argv, want := range map[string]bool{
		"uv run coverage report -m":                 true,
		"coverage xml":                              true,
		"python -m coverage json -o x":              true,
		"coverage html":                             true,
		"coverage lcov":                             true,
		"uv run pytest --cov=src":                   false,
		"report coverage":                           false,
		"uv run coverage run -m pytest -q":          false,
		"uv run --with coverage coverage report -m": true,
		"uv run --with coverage --with pytest coverage run -m pytest": false,
	} {
		if got := reportsWithCoveragePy([][]string{strings.Fields(argv)}); got != want {
			t.Errorf("%q: %v", argv, got)
		}
	}
}

// An override that names the data file in its argv is a writer by that.
func TestPlanLinksPythonCoverageToATestOverrideNamingTheDataFile(t *testing.T) {
	src := "[verify.python]\ntest = \"uv run coverage run --data-file={coverdata} -m pytest\"\n"
	jobs, err := Plan(effFor(t, src, pythonOnly), Request{Kinds: []string{"test", "coverage"}}, env(t.TempDir()))
	if err != nil || jobs[1].After != 0 || jobs[1].Measure != nil {
		t.Fatalf("%v %+v", err, jobs[1])
	}
}

// A lane whose needed file is missing cannot mean anything, and the note
// names the file. Needs guard the whole-project commands only: the edit form
// of the C++ lint formats one file and runs without a build tree.
func TestPlanMarksALaneUnreadyWithoutTheFilesItNeeds(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"cpp"}, Areas: map[string][]string{"cpp": {"."}}}
	root := t.TempDir()
	eff := effFor(t, "", facts)
	note := "build/CMakeCache.txt is missing: configure the build first"
	for _, req := range []Request{{Kinds: fourKinds}, {Kinds: []string{"lint", "types"}, Scope: ScopeEdit, File: "a.cpp"}} {
		jobs, err := Plan(eff, req, env(root))
		if err != nil || len(jobs) != len(req.Kinds) {
			t.Fatalf("%+v %v", jobs, err)
		}
		for _, j := range jobs {
			want, wantNote := State(StateUnready), note
			if req.Scope == ScopeEdit && j.Kind == "lint" {
				want, wantNote = "", ""
				if len(j.Argvs) != 1 || j.Argvs[0][0] != "clang-format" {
					t.Fatalf("edit lint: %+v", j)
				}
			}
			if j.Pre != want || j.Note != wantNote {
				t.Fatalf("scope %d: %+v", req.Scope, j)
			}
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "build", "CMakeCache.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	jobs, _ := Plan(eff, Request{Kinds: fourKinds}, env(root))
	for _, j := range jobs {
		if j.Pre != "" {
			t.Fatalf("configured: %+v", j)
		}
	}
}

// fourKinds are the kinds that check code; the graph kind is left out where
// a test is about those lanes alone.
var fourKinds = []string{"lint", "types", "test", "coverage"}

// graphEnv is env with a graph probe that answers ready and note, and counts
// how often it was asked.
func graphEnv(root string, ready bool, note string, calls *int) PlanEnv {
	e := env(root)
	e.GraphReady = func(r string) (bool, string) {
		if r != root {
			panic("GraphReady asked about " + r)
		}
		*calls++
		return ready, note
	}
	return e
}

var goTwoAreas = detect.Facts{Stacks: []string{"go"}, Areas: map[string][]string{"go": {".", "tools"}}}

// The graph belongs to the root: a stack in two areas gets one graph job,
// in ".", named without an area.
func TestPlanRunsTheGraphKindOnceAtTheRoot(t *testing.T) {
	root := t.TempDir()
	calls := 0
	jobs, err := Plan(effFor(t, "", goTwoAreas), Request{Kinds: []string{"graph"}}, graphEnv(root, true, "", &calls))
	if err != nil {
		t.Fatal(err)
	}
	if names(jobs) != "graph/go" || jobs[0].Area != "." || jobs[0].Dir != root || jobs[0].Pre != "" || calls != 1 {
		t.Fatalf("%+v, %d probes", jobs, calls)
	}
	if !slices.EqualFunc(jobs[0].Argvs, graphArgvs, slices.Equal) {
		t.Fatalf("argvs %q", jobs[0].Argvs)
	}
	lint, _ := Plan(effFor(t, "", goTwoAreas), Request{Kinds: []string{"lint"}}, graphEnv(root, true, "", &calls))
	if names(lint) != "lint/go@. lint/go@tools" {
		t.Fatalf("the other kinds keep one job per area: %s", names(lint))
	}
}

// A probe that says no makes the lane not-applicable with its note, and a
// plan without a probe cannot know, so the lane stands aside too.
func TestPlanAsksTheGraphProbe(t *testing.T) {
	root := t.TempDir()
	calls := 0
	jobs, _ := Plan(effFor(t, "", goOnly), Request{Kinds: []string{"graph"}}, graphEnv(root, false, "no graph", &calls))
	if len(jobs) != 1 || jobs[0].Pre != StateNotApplicable || jobs[0].Note != "no graph" || jobs[0].Argvs != nil {
		t.Fatalf("%+v", jobs)
	}
	jobs, _ = Plan(effFor(t, "", goOnly), Request{Kinds: []string{"graph"}}, env(root))
	if len(jobs) != 1 || jobs[0].Pre != StateNotApplicable || jobs[0].Note != "graph lanes need a graph probe" {
		t.Fatalf("%+v", jobs)
	}
}

// The graph lane's commands run as child processes whose environment loses
// the hook's GIT_INDEX_FILE; GraphEnv hands it back to that job alone. Without
// GraphEnv the job carries nothing extra.
func TestPlanHandsTheGraphJobItsGraphEnv(t *testing.T) {
	root := t.TempDir()
	calls := 0
	e := graphEnv(root, true, "", &calls)
	e.GraphEnv = func(r string) []string {
		if r != root {
			panic("GraphEnv asked about " + r)
		}
		return []string{"GIT_INDEX_FILE=" + filepath.Join(root, ".git", "index.lock")}
	}
	jobs, err := Plan(effFor(t, "", goOnly), Request{Kinds: []string{"lint", "graph"}}, e)
	if err != nil {
		t.Fatal(err)
	}
	if names(jobs) != "lint/go graph/go" {
		t.Fatalf("%s", names(jobs))
	}
	if jobs[0].Env != nil {
		t.Fatalf("lint job env %q", jobs[0].Env)
	}
	want := []string{"GIT_INDEX_FILE=" + filepath.Join(root, ".git", "index.lock")}
	if !slices.Equal(jobs[1].Env, want) {
		t.Fatalf("graph job env %q, want %q", jobs[1].Env, want)
	}
	jobs, _ = Plan(effFor(t, "", goOnly), Request{Kinds: []string{"graph"}}, graphEnv(root, true, "", &calls))
	if len(jobs) != 1 || jobs[0].Env != nil {
		t.Fatalf("without GraphEnv: %+v", jobs)
	}
}

// An edit never runs the graph lane: it would rebuild the graph at every edit.
// Nor does a second stack with a graph command stand aside in an edit: with
// no job carrying the graph there is nothing to cover.
func TestPlanLeavesTheGraphKindOutOfAnEdit(t *testing.T) {
	calls := 0
	jobs, err := Plan(effFor(t, "", goOnly), Request{Kinds: []string{"graph"}, Scope: ScopeEdit, File: "a.go"},
		graphEnv(t.TempDir(), true, "", &calls))
	if err != nil || len(jobs) != 0 || calls != 0 {
		t.Fatalf("%+v %v, %d probes", jobs, err, calls)
	}
	src := "[verify.project.graph]\non_file = [\"audit {file}\"]\n"
	jobs, err = Plan(effFor(t, src, goOnly), Request{Kinds: []string{"graph"}, Scope: ScopeEdit, File: "a.go"},
		graphEnv(t.TempDir(), true, "", &calls))
	if err != nil || len(jobs) != 0 || calls != 0 {
		t.Fatalf("with a project graph lane: %+v %v, %d probes", jobs, err, calls)
	}
}

// projectTest makes the project stack active: a stack no preset gives a
// graph lane.
const projectTest = "[verify.project]\ntest = \"x\"\n"

// A stack without a graph lane has no command for it, and the probe, which
// costs git calls, is not asked on its behalf.
func TestPlanDoesNotProbeForAStackWithoutAGraphLane(t *testing.T) {
	calls := 0
	jobs, _ := Plan(effFor(t, projectTest, detect.Facts{}), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", &calls))
	if names(jobs) != "graph/project" || jobs[0].Pre != StateNotApplicable || jobs[0].Note != "no command" || calls != 0 {
		t.Fatalf("%+v, %d probes", jobs, calls)
	}
}

var goAndPython = detect.Facts{Stacks: []string{"go", "python"}, Areas: map[string][]string{"go": {"."}, "python": {"."}}}

// graphArgvs are the graph lane's commands as the presets hold them, expanded
// for env's loomux.
var graphArgvs = [][]string{
	{`C:\bin\loomux.exe`, "check", "graph-fresh"},
	{`C:\bin\loomux.exe`, "check", "blast-audit", "--cached", "--threshold", "5"},
}

// The graph belongs to the root, not to a stack: of two stacks with a graph
// command the highest-ranked carries the one job of the run, and the
// other stands aside with a note naming it, without asking the probe again.
func TestGraphRunsOncePerRun(t *testing.T) {
	root := t.TempDir()
	calls := 0
	jobs, err := Plan(effFor(t, "", goAndPython), Request{Kinds: []string{"graph"}}, graphEnv(root, true, "", &calls))
	if err != nil {
		t.Fatal(err)
	}
	if names(jobs) != "graph/go graph/python" || calls != 1 {
		t.Fatalf("%s, %d probes", names(jobs), calls)
	}
	if jobs[0].Pre != "" || !slices.EqualFunc(jobs[0].Argvs, graphArgvs, slices.Equal) {
		t.Fatalf("graph/go: %+v", jobs[0])
	}
	py := jobs[1]
	if py.Pre != StateNotApplicable || py.Note != "graph covered by graph/go" || py.Argvs != nil {
		t.Fatalf("graph/python: %+v", py)
	}
	if py.Kind != "graph" || py.Stack != "python" || py.Area != "." || py.Dir != jobs[0].Dir || py.Origin != "preset" || py.After != -1 {
		t.Fatalf("graph/python carries the fields of a planned job: %+v", py)
	}
}

// A repository with Go and lanes of its own has one stack with a graph lane:
// its report is the one it had before a second stack could carry the graph,
// graph/go running and graph/project without a command.
func TestGoOnlyGraphPlanUnchanged(t *testing.T) {
	root := t.TempDir()
	calls := 0
	jobs, err := Plan(effFor(t, projectTest, goOnly), Request{Kinds: []string{"graph"}}, graphEnv(root, true, "", &calls))
	if err != nil {
		t.Fatal(err)
	}
	if names(jobs) != "graph/go graph/project" || calls != 1 {
		t.Fatalf("%s, %d probes", names(jobs), calls)
	}
	if jobs[0].Pre != "" || !slices.EqualFunc(jobs[0].Argvs, graphArgvs, slices.Equal) {
		t.Fatalf("graph/go: %+v", jobs[0])
	}
	if jobs[1].Pre != StateNotApplicable || jobs[1].Note != "no command" || jobs[1].Area != "." {
		t.Fatalf("graph/project: %+v", jobs[1])
	}
}

// A Python repository has a graph lane of its own.
func TestPythonOnlyGraphRuns(t *testing.T) {
	root := t.TempDir()
	calls := 0
	jobs, err := Plan(effFor(t, "", pythonOnly), Request{Kinds: []string{"graph"}}, graphEnv(root, true, "", &calls))
	if err != nil {
		t.Fatal(err)
	}
	if names(jobs) != "graph/python" || jobs[0].Pre != "" || calls != 1 {
		t.Fatalf("%+v, %d probes", jobs, calls)
	}
	if !slices.EqualFunc(jobs[0].Argvs, graphArgvs, slices.Equal) {
		t.Fatalf("argvs %q", jobs[0].Argvs)
	}
}

// Who carries the graph follows the command, not the probe: when the probe
// says no, the carrier stands aside with the probe's note, and the second
// stack still names it instead of asking again.
func TestGraphNotReadyStillNamesCarrier(t *testing.T) {
	calls := 0
	jobs, _ := Plan(effFor(t, "", goAndPython), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), false, "nothing staged", &calls))
	if names(jobs) != "graph/go graph/python" || calls != 1 {
		t.Fatalf("%s, %d probes", names(jobs), calls)
	}
	if jobs[0].Pre != StateNotApplicable || jobs[0].Note != "nothing staged" {
		t.Fatalf("graph/go: %+v", jobs[0])
	}
	if jobs[1].Pre != StateNotApplicable || jobs[1].Note != "graph covered by graph/go" {
		t.Fatalf("graph/python: %+v", jobs[1])
	}
}

func factsOf(stacks ...string) detect.Facts {
	f := detect.Facts{Stacks: stacks, Areas: map[string][]string{}}
	for _, s := range stacks {
		f.Areas[s] = []string{"."}
	}
	return f
}

// The carrier follows the rank go, python, gdscript, csharp, cpp, java, php, typescript, css, html, rust, vue, svelte, shell, sql, then byte order, not the
// walk: the jobs stay in byte order, and the carrier may stand later in it.
func TestGraphCarrierFollowsTheRankNotTheWalk(t *testing.T) {
	covered := func(c string) string { return "graph covered by graph/" + c }
	for _, c := range []struct {
		name   string
		src    string
		stacks []string
		want   [][3]string
	}{
		{"go beats gdscript", "", []string{"gdscript", "go"},
			[][3]string{{"graph/gdscript", "not-applicable", covered("go")}, {"graph/go", "", ""}}},
		{"python beats gdscript", "", []string{"gdscript", "python"},
			[][3]string{{"graph/gdscript", "not-applicable", covered("python")}, {"graph/python", "", ""}}},
		{"go beats python beats gdscript", "", []string{"gdscript", "go", "python"},
			[][3]string{{"graph/gdscript", "not-applicable", covered("go")}, {"graph/go", "", ""},
				{"graph/python", "not-applicable", covered("go")}}},
		{"a stack without a graph command does not carry", projectTest, []string{"project", "rust"},
			[][3]string{{"graph/project", "not-applicable", "no command"}, {"graph/rust", "", ""}}},
		{"gdscript alone", "", []string{"gdscript"}, [][3]string{{"graph/gdscript", "", ""}}},
		{"gdscript beats a stack without a rank", "[verify.project.graph]\ncommands = [\"b\"]\n", []string{"gdscript", "project"},
			[][3]string{{"graph/gdscript", "", ""}, {"graph/project", "not-applicable", covered("gdscript")}}},
		{"gdscript beats csharp", "", []string{"csharp", "gdscript"},
			[][3]string{{"graph/csharp", "not-applicable", covered("gdscript")}, {"graph/gdscript", "", ""}}},
		{"csharp beats cpp", "", []string{"cpp", "csharp"},
			[][3]string{{"graph/cpp", "not-applicable", covered("csharp")}, {"graph/csharp", "", ""}}},
		{"cpp beats java", "", []string{"cpp", "java"},
			[][3]string{{"graph/cpp", "", ""}, {"graph/java", "not-applicable", covered("cpp")}}},
		{"java beats php", "", []string{"java", "php"},
			[][3]string{{"graph/java", "", ""}, {"graph/php", "not-applicable", covered("java")}}},
		{"php beats typescript", "", []string{"php", "typescript"},
			[][3]string{{"graph/php", "", ""}, {"graph/typescript", "not-applicable", covered("php")}}},
		{"typescript alone", "", []string{"typescript"}, [][3]string{{"graph/typescript", "", ""}}},
		{"typescript beats a stack without a rank", "[verify.project.graph]\ncommands = [\"b\"]\n", []string{"project", "typescript"},
			[][3]string{{"graph/project", "not-applicable", covered("typescript")}, {"graph/typescript", "", ""}}},
		{"typescript beats css", "", []string{"css", "typescript"},
			[][3]string{{"graph/css", "not-applicable", covered("typescript")}, {"graph/typescript", "", ""}}},
		{"rust beats vue", "", []string{"rust", "vue"},
			[][3]string{{"graph/rust", "", ""}, {"graph/vue", "not-applicable", covered("rust")}}},
		{"vue beats svelte", "", []string{"svelte", "vue"},
			[][3]string{{"graph/svelte", "not-applicable", covered("vue")}, {"graph/vue", "", ""}}},
		{"svelte beats shell", "", []string{"shell", "svelte"},
			[][3]string{{"graph/shell", "not-applicable", covered("svelte")}, {"graph/svelte", "", ""}}},
		{"vue beats shell", "", []string{"shell", "vue"},
			[][3]string{{"graph/shell", "not-applicable", covered("vue")}, {"graph/vue", "", ""}}},
		{"css beats html", "", []string{"css", "html"},
			[][3]string{{"graph/css", "", ""}, {"graph/html", "not-applicable", covered("css")}}},
		{"rust beats a stack without a rank that sorts before it", "[verify.project.graph]\ncommands = [\"b\"]\n", []string{"project", "rust"},
			[][3]string{{"graph/project", "not-applicable", covered("rust")}, {"graph/rust", "", ""}}},
		{"html beats rust", "", []string{"html", "rust"},
			[][3]string{{"graph/html", "", ""}, {"graph/rust", "not-applicable", covered("html")}}},
		{"rust beats shell", "", []string{"rust", "shell"},
			[][3]string{{"graph/rust", "", ""}, {"graph/shell", "not-applicable", covered("rust")}}},
		{"shell beats a stack without a rank that sorts before it", "[verify.project.graph]\ncommands = [\"b\"]\n", []string{"project", "shell"},
			[][3]string{{"graph/project", "not-applicable", covered("shell")}, {"graph/shell", "", ""}}},
		{"shell beats sql", "", []string{"shell", "sql"},
			[][3]string{{"graph/shell", "", ""}, {"graph/sql", "not-applicable", covered("shell")}}},
		{"a stack without a rank alone", "[verify.project.graph]\ncommands = [\"b\"]\n", []string{"project"}, [][3]string{{"graph/project", "", ""}}},
	} {
		calls := 0
		jobs, err := Plan(effFor(t, c.src, factsOf(c.stacks...)), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", &calls))
		if err != nil || calls != 1 || len(jobs) != len(c.want) {
			t.Fatalf("%s: %s %v, %d probes", c.name, names(jobs), err, calls)
		}
		for i, w := range c.want {
			j := jobs[i]
			if j.Name != w[0] || string(j.Pre) != w[1] || j.Note != w[2] || (w[1] == "" && j.Argvs == nil) {
				t.Errorf("%s: job %d = %s %q %q, want %q", c.name, i, j.Name, j.Pre, j.Note, w)
			}
		}
	}
}

// Stacks outside the rank carry in byte order, behind every ranked one.
func TestGraphCarrierWithoutARankIsTheFirstInByteOrder(t *testing.T) {
	rank := carrierRank
	t.Cleanup(func() { carrierRank = rank })
	carrierRank = []string{"go"}
	jobs, err := Plan(effFor(t, "", factsOf("java", "css")), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", new(int)))
	if err != nil || names(jobs) != "graph/css graph/java" || jobs[0].Pre != "" || jobs[1].Note != "graph covered by graph/css" {
		t.Fatalf("%v %+v", err, jobs)
	}
}

// A command override under the carrier's own table is the one that runs; the
// stack that stands aside has none run in its place.
func TestGraphCarrierRunsItsOwnOverride(t *testing.T) {
	src := "[verify.go.graph]\ncommands = [\"audit mine\"]\n"
	jobs, err := Plan(effFor(t, src, factsOf("gdscript", "go")), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", new(int)))
	if err != nil || names(jobs) != "graph/gdscript graph/go" {
		t.Fatalf("%s %v", names(jobs), err)
	}
	if jobs[0].Note != "graph covered by graph/go" || jobs[0].Argvs != nil || jobs[1].Pre != "" ||
		len(jobs[1].Argvs) != 1 || jobs[1].Argvs[0][0] != "audit" || jobs[1].Origin != "config" {
		t.Fatalf("%+v %+v", jobs[0], jobs[1])
	}
}

// wantGraphJobs checks each graph job's name, state and note, and that none
// of them runs anything.
func wantGraphJobs(t *testing.T, jobs []Job, want ...[3]string) {
	t.Helper()
	if len(jobs) != len(want) {
		t.Fatalf("jobs %s, want %d", names(jobs), len(want))
	}
	for i, w := range want {
		j := jobs[i]
		if j.Name != w[0] || string(j.Pre) != w[1] || j.Note != w[2] || j.Argvs != nil {
			t.Errorf("job %d = %s %q %q %v, want %q", i, j.Name, j.Pre, j.Note, j.Argvs, w)
		}
	}
}

// The graph belongs to the root, so `graph = false` under one stack switches
// the project's graph off: no other stack carries it in its place, and the
// probe, which costs git calls, is not asked.
func TestGraphSwitchedOffUnderOneStackIsOffForTheProject(t *testing.T) {
	for _, c := range []struct{ src, note string }{
		{"[verify.go]\ngraph = false\n", "graph switched off under [verify.go]"},
		{"[verify.python]\ngraph = false\n", "graph switched off under [verify.python]"},
	} {
		calls := 0
		jobs, err := Plan(effFor(t, c.src, goAndPython), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", &calls))
		if err != nil || calls != 0 {
			t.Fatalf("%q: %v, %d probes", c.src, err, calls)
		}
		wantGraphJobs(t, jobs,
			[3]string{"graph/go", "not-applicable", c.note},
			[3]string{"graph/python", "not-applicable", c.note})
	}
	// Every graph job says so, a stack without a graph lane too; the first
	// switch in byte order is the one named.
	facts := detect.Facts{Stacks: []string{"go", "python", "shell"}, Areas: map[string][]string{"go": {"."}, "python": {"."}, "shell": {"ci"}}}
	calls := 0
	jobs, _ := Plan(effFor(t, "[verify.shell]\ngraph = false\n[verify.python]\ngraph = false\n", facts),
		Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", &calls))
	note := "graph switched off under [verify.python]"
	wantGraphJobs(t, jobs,
		[3]string{"graph/go", "not-applicable", note},
		[3]string{"graph/python", "not-applicable", note},
		[3]string{"graph/shell", "not-applicable", note})
}

// Where no stack is left with a graph command, a switch changes nothing:
// the lanes say "no command" as they did before a second stack could carry
// the graph -- a Go repository with `graph = false` reads as it always did.
func TestGraphSwitchedOffWithNoOtherCarrierReadsAsBefore(t *testing.T) {
	for _, c := range []struct {
		src   string
		facts detect.Facts
		want  []string
	}{
		{"[verify.go]\ngraph = false\n", goOnly, []string{"graph/go"}},
		{"[verify.go]\ngraph = false\n" + projectTest, goOnly, []string{"graph/go", "graph/project"}},
		{"[verify.go]\ngraph = false\n[verify.python]\ngraph = false\n", goAndPython, []string{"graph/go", "graph/python"}},
	} {
		calls := 0
		jobs, _ := Plan(effFor(t, c.src, c.facts), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", &calls))
		var want [][3]string
		for _, name := range c.want {
			want = append(want, [3]string{name, "not-applicable", "no command"})
		}
		wantGraphJobs(t, jobs, want...)
		if calls != 0 {
			t.Errorf("%q: %d probes", c.src, calls)
		}
	}
}

// A switch under a stack the project does not have is no switch of this
// project's graph, and an edit plans no graph job either way.
func TestGraphSwitchOnlyCountsForAnActiveStackAndACheck(t *testing.T) {
	calls := 0
	jobs, _ := Plan(effFor(t, "[verify.python]\ngraph = false\n", goOnly), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", &calls))
	if names(jobs) != "graph/go" || jobs[0].Pre != "" || !slices.EqualFunc(jobs[0].Argvs, graphArgvs, slices.Equal) || calls != 1 {
		t.Fatalf("graph/go: %+v, %d probes", jobs, calls)
	}
	jobs, err := Plan(effFor(t, "[verify.go]\ngraph = false\n", goAndPython),
		Request{Kinds: []string{"graph"}, Scope: ScopeEdit, File: "a.go"}, graphEnv(t.TempDir(), true, "", &calls))
	if err != nil || len(jobs) != 0 {
		t.Fatalf("an edit: %+v %v", jobs, err)
	}
}

func skipEnv(root string, changed ...string) PlanEnv {
	e := env(root)
	e.Changed = changed
	return e
}

const skipDocs = "[verify.go.test]\nskip_when_only = [\"docs/**\", \"**/*.md\"]\n"

func TestPlanSkipsALaneWhenEveryChangedPathIsNamed(t *testing.T) {
	req := Request{Kinds: []string{"lint", "test", "coverage"}}
	jobs, err := Plan(effFor(t, skipDocs, goOnly), req, skipEnv(t.TempDir(), "docs/a.go", "README.md", "x/y.md"))
	if err != nil || names(jobs) != "lint/go test/go coverage/go" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	if jobs[0].Pre != "" {
		t.Fatalf("lint names no glob: %+v", jobs[0])
	}
	if jobs[1].Pre != StateNotApplicable || !jobs[1].Skipped || jobs[1].Note != "only skip_when_only paths changed (docs/a.go, +2)" {
		t.Fatalf("test: %+v", jobs[1])
	}
	// coverage keeps its link and inherits; it must not measure the suite itself.
	if cov := jobs[2]; cov.After != 1 || cov.Measure != nil || cov.Pre != "" || !cov.Consumes {
		t.Fatalf("coverage: %+v", cov)
	}
}

// A lane that only waits for the skipped one, and reads nothing of it, is not
// tied to it: it runs.
func TestPlanDoesNotTieALaneThatOnlyOrdersToASkippedOne(t *testing.T) {
	src := skipDocs + "[verify.go.coverage]\ncommands = [\"echo\"]\nafter = \"test\"\n"
	req := Request{Kinds: []string{"test", "coverage"}}
	jobs, err := Plan(effFor(t, src, goOnly), req, skipEnv(t.TempDir(), "docs/a.md"))
	if err != nil || len(jobs) != 2 {
		t.Fatalf("%v %+v", err, jobs)
	}
	if !jobs[0].Skipped {
		t.Fatalf("test: %+v", jobs[0])
	}
	if cov := jobs[1]; cov.Pre != "" || cov.Consumes || cov.After != -1 {
		t.Fatalf("coverage: %+v", cov)
	}
}

func TestPlanRunsALaneWhenOneChangedPathIsNotNamed(t *testing.T) {
	req := Request{Kinds: []string{"test"}}
	for _, changed := range [][]string{{"docs/a.md", "a.go"}, {}, nil} {
		jobs, _ := Plan(effFor(t, skipDocs, goOnly), req, skipEnv(t.TempDir(), changed...))
		if jobs[0].Pre != "" || jobs[0].Skipped {
			t.Errorf("%q: %+v", changed, jobs[0])
		}
	}
}

func TestPlanNeverSkipsInAnEdit(t *testing.T) {
	src := "[verify.go.lint]\nskip_when_only = [\"*.go\"]\n"
	e := skipEnv(t.TempDir(), "a.go")
	jobs, _ := Plan(effFor(t, src, goOnly), Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "a.go"}, e)
	if len(jobs) != 1 || jobs[0].Pre != "" {
		t.Fatalf("%+v", jobs)
	}
}

// Off with false is not skipped: coverage measures itself, as before.
func TestPlanKeepsASwitchedOffTestApartFromASkippedOne(t *testing.T) {
	src := "[verify.go]\ntest = false\n"
	jobs, _ := Plan(effFor(t, src, goOnly), Request{Kinds: []string{"test", "coverage"}}, skipEnv(t.TempDir(), "docs/a.md"))
	if jobs[0].Skipped || jobs[1].After != -1 || jobs[1].Measure == nil {
		t.Fatalf("%+v", jobs)
	}
}

// One locked lane locks its whole stack and area: a lint beside a suite that
// rewrites the sources on disk would read them instrumented and hold them
// open against its rename. A lane's own lock = false does not opt it out.
func TestPlanHandsEveryLaneOfALockedStackItsLockFile(t *testing.T) {
	root := t.TempDir()
	src := "[verify.go.test]\nlock = true\n[verify.go.lint]\nlock = false\n"
	jobs, _ := Plan(effFor(t, src, goOnly), Request{Kinds: []string{"lint", "test"}}, env(root))
	if jobs[0].Lock != LockPath(root, "go", ".") || jobs[1].Lock != LockPath(root, "go", ".") {
		t.Fatalf("%q %q", jobs[0].Lock, jobs[1].Lock)
	}
	// An edit lints without the suite in its plan and still waits for it.
	jobs, _ = Plan(effFor(t, src, goOnly), Request{Kinds: []string{"lint"}, Scope: ScopeEdit, File: "a.go"}, env(root))
	if len(jobs) != 1 || jobs[0].Lock != LockPath(root, "go", ".") {
		t.Fatalf("%+v", jobs)
	}
	jobs, _ = Plan(effFor(t, "", goOnly), Request{Kinds: []string{"lint", "test"}}, env(root))
	if jobs[0].Lock != "" || jobs[1].Lock != "" {
		t.Fatalf("%q %q", jobs[0].Lock, jobs[1].Lock)
	}
}

// The root lanes run over the whole checkout, not an area; a stack's lock
// keeps to its areas.
func TestPlanKeepsTheRootLanesOutOfAStackLock(t *testing.T) {
	calls := 0
	src := "[verify.go.test]\nlock = true\n"
	jobs, _ := Plan(effFor(t, src, goOnly), Request{Kinds: []string{"graph"}}, graphEnv(t.TempDir(), true, "", &calls))
	if len(jobs) != 1 || jobs[0].Pre != "" || jobs[0].Lock != "" {
		t.Fatalf("%+v", jobs)
	}
}

// A graph lane that sits out carries nothing: the next stack with a graph
// command still rebuilds the graph instead of standing aside for it.
func TestPlanASkippedGraphLaneDoesNotCarryTheGraph(t *testing.T) {
	calls := 0
	src := "[verify.go.graph]\nskip_when_only = [\"docs/**\"]\n"
	e := graphEnv(t.TempDir(), true, "", &calls)
	e.Changed = []string{"docs/a.md"}
	jobs, err := Plan(effFor(t, src, goAndPython), Request{Kinds: []string{"graph"}}, e)
	if err != nil || names(jobs) != "graph/go graph/python" {
		t.Fatalf("%v %s", err, names(jobs))
	}
	if go1 := jobs[0]; go1.Pre != StateNotApplicable || go1.Note != "graph covered by graph/python" {
		t.Fatalf("graph/go: %+v", go1)
	}
	if py := jobs[1]; py.Pre != "" || py.Skipped || py.Note != "" || len(py.Argvs) == 0 {
		t.Fatalf("graph/python: %+v", py)
	}

	// With every graph lane sitting out there is no carrier, and each says so.
	src += "[verify.python.graph]\nskip_when_only = [\"docs/**\"]\n"
	jobs, err = Plan(effFor(t, src, goAndPython), Request{Kinds: []string{"graph"}}, e)
	if err != nil || len(jobs) != 2 || !jobs[0].Skipped || !jobs[1].Skipped || jobs[1].Note == "graph covered by graph/go" {
		t.Fatalf("%v %+v", err, jobs)
	}
}

func whenFoundLane() Effective {
	return oneLane(Lane{Commands: []string{"{godot} t"}, WhenFound: []string{"plugin.cfg:gdUnit4", "plugin.cfg:NanoCoverage"}})
}

func TestPlanWhenFoundMissingPatternMakesTheLaneUnavailableWithoutAskingForGodot(t *testing.T) {
	e := env(t.TempDir())
	e.HasTests = func(_ string, p []string) bool { return p[0] == "plugin.cfg:gdUnit4" }
	e.Godot = func(string) (string, State, string) { t.Fatal("Godot asked"); return "", "", "" }
	jobs, err := Plan(whenFoundLane(), Request{Kinds: []string{"test"}}, e)
	if err != nil || len(jobs) != 1 || jobs[0].Pre != StateUnavailable || jobs[0].Note != "none found: plugin.cfg:NanoCoverage" {
		t.Fatalf("%+v %v", jobs, err)
	}
}

func TestPlanWhenFoundAllPatternsFoundRunsTheLane(t *testing.T) {
	e := env(t.TempDir())
	e.Godot = func(string) (string, State, string) { return "godot", "", "" }
	jobs, err := Plan(whenFoundLane(), Request{Kinds: []string{"test"}}, e)
	if err != nil || len(jobs) != 1 || jobs[0].Pre != "" {
		t.Fatalf("%+v %v", jobs, err)
	}
}

func TestPlanNamesTheRescanWithoutRootForTheRootArea(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"gdscript"}}
	e := env(t.TempDir())
	e.ImportReady = func(string) bool { return false }
	jobs, _ := Plan(effFor(t, "[verify.gdscript]\ntest = \"sh run_tests.sh\"\n", facts), Request{Kinds: []string{"test"}}, e)
	if len(jobs) != 1 || jobs[0].Note != "run loomux godot rescan to import the project" {
		t.Fatalf("%+v", jobs)
	}
}

// cargo takes the lock on target/ itself, so the Rust lanes carry none of the
// plan. The test lane measures through cargo-llvm-cov into this run's data
// directory, and coverage reads the lcov report from there. The warnings level
// reaches cargo as one argument with its quotes: TOML needs them.
func TestPlanRunsCargoForARustCrate(t *testing.T) {
	root := t.TempDir()
	put(t, root, "Cargo.toml", "[package]\nname = \"t\"\n")
	put(t, root, "src/lib.rs", "#[test]\nfn t() {}\n")
	facts := detect.Facts{Stacks: []string{"rust"}, Areas: map[string][]string{"rust": {"."}}}
	e := env(root)
	e.HasTests = HasTests
	jobs, err := Plan(effFor(t, "", facts), Request{Kinds: fourKinds}, e)
	if err != nil || names(jobs) != "lint/rust types/rust test/rust coverage/rust" {
		t.Fatalf("%v %v", err, names(jobs))
	}
	profile, _ := CoverPaths(root, "R", "rust", ".")
	want := [][][]string{
		{{"cargo", "clippy", "--workspace", "--all-targets", "--config", `build.warnings="deny"`}, {"cargo", "fmt", "--all", "--check"}},
		{{"cargo", "check", "--workspace", "--all-targets"}},
		{{"cargo-llvm-cov", "llvm-cov", "--workspace", "--lcov", "--output-path", profile}},
		{{`C:\bin\loomux.exe`, "check", "linecov", "--report", profile}},
	}
	for i, j := range jobs {
		if j.Pre != "" || !slices.EqualFunc(j.Argvs, want[i], slices.Equal) || j.Lock != "" {
			t.Errorf("%s: %+v", j.Name, j)
		}
	}
	if jobs[3].After != 2 || !slices.Equal(jobs[3].Reads, []string{profile}) {
		t.Fatalf("coverage: %+v", jobs[3])
	}
	jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"test", "lint"}, Scope: ScopeEdit, File: "src/lib.rs"}, e)
	if names(jobs) != "test/rust lint/rust" || !slices.Equal(jobs[0].Argvs[0], []string{"cargo", "test", "--workspace"}) ||
		!slices.EqualFunc(jobs[1].Argvs, [][]string{{"cargo", "fmt", "--check", "--", "src/lib.rs"}}, slices.Equal) {
		t.Fatalf("edit: %+v", jobs)
	}
	// Coverage alone measures by itself.
	jobs, _ = Plan(effFor(t, "", facts), Request{Kinds: []string{"coverage"}}, e)
	if jobs[0].Pre != "" || !slices.Equal(jobs[0].Measure, []string{"cargo-llvm-cov", "llvm-cov", "--workspace", "--lcov", "--output-path", profile}) {
		t.Fatalf("coverage alone: %+v", jobs[0])
	}
}

// A crate has tests where a source holds #[test] (or an attribute path ending
// in ::test, such as tokio's) or a tests/ directory stands; a manifest alone
// does not make them.
func TestPlanFindsRustTestsByAttributeOrDirectory(t *testing.T) {
	facts := detect.Facts{Stacks: []string{"rust"}, Areas: map[string][]string{"rust": {"."}}}
	for _, c := range []struct {
		name  string
		files map[string]string
		want  State
	}{
		{"nothing but a manifest", map[string]string{"Cargo.toml": "", "src/lib.rs": "pub fn f() {}\n"}, StateUnavailable},
		{"an inline test", map[string]string{"Cargo.toml": "", "src/lib.rs": "#[test]\nfn t() {}\n"}, ""},
		{"an integration test", map[string]string{"Cargo.toml": "", "src/lib.rs": "", "tests/it.rs": ""}, ""},
		{"a tokio test", map[string]string{"Cargo.toml": "", "src/lib.rs": "#[tokio::test]\nasync fn t() {}\n"}, ""},
		{"a tokio test with arguments", map[string]string{"Cargo.toml": "", "src/lib.rs": "#[tokio::test(flavor = \"multi_thread\")]\nasync fn t() {}\n"}, ""},
		{"a test only under target", map[string]string{"Cargo.toml": "", "target/x.rs": "#[test]\n"}, StateUnavailable},
	} {
		root := t.TempDir()
		for rel, body := range c.files {
			put(t, root, rel, body)
		}
		e := env(root)
		e.HasTests = HasTests
		jobs, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"test"}}, e)
		if err != nil || len(jobs) != 1 || jobs[0].Pre != c.want {
			t.Errorf("%s: %v %+v", c.name, err, jobs)
		}
	}
}

// cargo-llvm-cov is looked up by its own name, so without it the test lane
// (measuring) ends as missing-tool, not as a failed cargo call, and the
// coverage lane behind it is blocked.
func TestRunNamesAMissingCargoLlvmCov(t *testing.T) {
	root := t.TempDir()
	put(t, root, "src/lib.rs", "#[test]\nfn t() {}\n")
	facts := detect.Facts{Stacks: []string{"rust"}, Areas: map[string][]string{"rust": {"."}}}
	e := env(root)
	e.HasTests = HasTests
	jobs, err := Plan(effFor(t, "", facts), Request{Kinds: []string{"test", "coverage"}}, e)
	if err != nil {
		t.Fatal(err)
	}
	o := opts(&fakeStart{answer: ok})
	o.Look = func(name string) (string, error) {
		if name == "cargo-llvm-cov" {
			return "", errors.New("not found")
		}
		return name, nil
	}
	out := Run(jobs, o)
	if out[0].State != StateMissingTool || !strings.Contains(out[0].Output, `"cargo-llvm-cov" is not on PATH`) || out[1].State != StateBlocked {
		t.Errorf("%s %q, %s", out[0].State, out[0].Output, out[1].State)
	}
}
