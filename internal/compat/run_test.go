package compat

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/xidus90/loomux/internal/code/model"
	"github.com/xidus90/loomux/internal/code/query"
)

const (
	pyKey     = "python/python-3.11/python-mypy"
	gdunitKey = "gdscript/godot-4.7/godot4-gdunit4"
)

// runOf names the run a work copy belongs to: "" for the entry itself, else
// the kind its break breaks.
func runOf(root string) string {
	base := filepath.Base(root)
	if !strings.HasPrefix(base, "break-") {
		return ""
	}
	return strings.SplitN(base, "-", 3)[2]
}

// honest answers what a working toolchain would: every lane ok, and in a
// break's run its kind failed and coverage blocked behind a failed test.
func honest(run, kind string) (state, output string) {
	switch {
	case run == kind:
		return "failed", "boom"
	case run == "test" && kind == "coverage":
		return "blocked", ""
	}
	return "ok", ""
}

// fakeCheck reports one lane per kind asked for, in the state answer gives.
func fakeCheck(answer func(run, kind string) (string, string)) func(string, []string) ([]LaneResult, error) {
	return func(root string, kinds []string) ([]LaneResult, error) {
		var out []LaneResult
		for _, k := range kinds {
			state, output := answer(runOf(root), k)
			out = append(out, LaneResult{Lane: k + "/stack", State: state, Output: output})
		}
		return out, nil
	}
}

func runEntryKey(t *testing.T, key string, check func(string, []string) ([]LaneResult, error)) (Report, string) {
	t.Helper()
	work := t.TempDir()
	rep, err := Run(RunOptions{Key: key, Work: work, Check: check})
	if err != nil {
		t.Fatal(err)
	}
	return rep, work
}

func TestAnEntryWhoseLanesAreAllOkIsGreen(t *testing.T) {
	var asked [][]string
	check := fakeCheck(honest)
	rep, work := runEntryKey(t, pyKey, func(root string, kinds []string) ([]LaneResult, error) {
		asked = append(asked, kinds)
		return check(root, kinds)
	})
	if !rep.Green || len(rep.Lines) != 0 || rep.Entry != pyKey {
		t.Fatalf("report %+v", rep)
	}
	// The entry and each of its four breaks; graph is never a lane.
	if len(asked) != 5 || !slices.Equal(asked[0], []string{"lint", "types", "test", "coverage"}) {
		t.Fatalf("asked %v", asked)
	}
	cfg, err := os.ReadFile(filepath.Join(work, "entry", ".loomux", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[verify.python.tools]", `coverage = "7.16.*"`, `mypy = "2.4.*"`, `pytest = "9.1.*"`, `ruff = "0.17.*"`} {
		if !strings.Contains(string(cfg), want) {
			t.Errorf("config.toml lacks %s:\n%s", want, cfg)
		}
	}
	if v, _ := os.ReadFile(filepath.Join(work, "entry", ".python-version")); string(v) != "3.11\n" {
		t.Errorf(".python-version = %q", v)
	}
	if _, err := os.Stat(filepath.Join(work, "break-1-lint", "pkg", "ambiguous.py")); err != nil {
		t.Errorf("the lint break was not applied: %v", err)
	}
}

func TestASkippedLaneIsRed(t *testing.T) {
	rep, _ := runEntryKey(t, pyKey, fakeCheck(func(run, kind string) (string, string) {
		if run == "" && kind == "types" {
			return "missing-tool", "uv not found\nlooked on PATH"
		}
		return honest(run, kind)
	}))
	if rep.Green || len(rep.Lines) != 1 {
		t.Fatalf("report %+v", rep)
	}
	if l := rep.Lines[0]; !strings.HasPrefix(l, "types/stack: missing-tool, want ok\n") || !strings.Contains(l, "looked on PATH") {
		t.Fatalf("line %q", l)
	}
}

func TestAKindWithoutALaneIsRed(t *testing.T) {
	rep, _ := runEntryKey(t, pyKey, func(root string, kinds []string) ([]LaneResult, error) {
		return fakeCheck(honest)(root, slices.DeleteFunc(slices.Clone(kinds), func(k string) bool { return k == "types" && runOf(root) == "" }))
	})
	if rep.Green || !slices.Equal(rep.Lines, []string{"types: no lane ran"}) {
		t.Fatalf("report %+v", rep)
	}
}

func TestABreakThatLeavesItsKindGreenIsRed(t *testing.T) {
	rep, _ := runEntryKey(t, pyKey, fakeCheck(func(run, kind string) (string, string) {
		if run == "lint" {
			return "ok", ""
		}
		return honest(run, kind)
	}))
	if rep.Green || !slices.Equal(rep.Lines, []string{"break lint: lint/stack: ok, want failed"}) {
		t.Fatalf("report %+v", rep)
	}
}

func TestABreakThatAlsoBreaksAnotherKindIsRed(t *testing.T) {
	rep, _ := runEntryKey(t, pyKey, fakeCheck(func(run, kind string) (string, string) {
		if run == "lint" && kind == "test" {
			return "failed", "AssertionError"
		}
		return honest(run, kind)
	}))
	if rep.Green || !slices.Equal(rep.Lines, []string{"break lint: test/stack: failed, want ok\nAssertionError"}) {
		t.Fatalf("report %+v", rep)
	}
}

// A lane that stands aside for another stack's of the same kind is no
// deviation, and no proof that the kind ran.
func TestALaneThatStandsAsideIsNoVerdict(t *testing.T) {
	results := []LaneResult{{Lane: "lint/typescript", State: "not-applicable"}, {Lane: "lint/vue", State: "ok"}}
	if got := judge(results, []string{"lint"}, nil); len(got) != 0 {
		t.Fatalf("judge = %q", got)
	}
	if got := judge(results[:1], []string{"lint"}, nil); !slices.Equal(got, []string{"lint: no lane ran"}) {
		t.Fatalf("judge = %q", got)
	}
	if len(results) != 2 || results[1].Lane != "lint/vue" {
		t.Fatalf("judge changed its input: %v", results)
	}
}

// A break may name kinds it turns red as well: a compile error fails Gradle's
// checkstyle tasks, which compile first. Those must fail too.
func TestABreakHoldsTheKindsItAlsoBreaksToFailed(t *testing.T) {
	b := &Break{Kind: "types", Also: []string{"lint"}}
	kinds := []string{"lint", "types", "test"}
	results := []LaneResult{{Lane: "lint/java", State: "failed"}, {Lane: "types/java", State: "failed"}, {Lane: "test/java", State: "blocked"}}
	if got := judge(results, kinds, b); len(got) != 0 {
		t.Fatalf("judge = %q", got)
	}
	results[0].State = "ok"
	if got := judge(results, kinds, b); !slices.Equal(got, []string{"lint/java: ok, want failed"}) {
		t.Fatalf("judge = %q", got)
	}
}

func TestABreakWhoseKindDoesNotRunIsRed(t *testing.T) {
	rep, _ := runEntryKey(t, pyKey, fakeCheck(func(run, kind string) (string, string) {
		if run == "types" && kind == "types" {
			return "missing-tool", "no mypy"
		}
		return honest(run, kind)
	}))
	if rep.Green || !slices.Equal(rep.Lines, []string{"break types: types/stack: missing-tool, want failed\nno mypy"}) {
		t.Fatalf("report %+v", rep)
	}
}

func TestAMissingEdgeIsRed(t *testing.T) {
	check := fakeCheck(honest)
	rep, _ := runEntryKey(t, pyKey, func(root string, kinds []string) ([]LaneResult, error) {
		// The graph is built after the check, from what the check left.
		if runOf(root) == "" {
			os.Remove(filepath.Join(root, "tests", "test_core.py"))
		}
		return check(root, kinds)
	})
	if rep.Green || !slices.Equal(rep.Lines, []string{"graph: no edge tests/test_core.py imports pkg/core.py"}) {
		t.Fatalf("report %+v", rep)
	}
}

func TestOnlyTheTailOfAnOutputIsReported(t *testing.T) {
	long := strings.Repeat("line\n", 30) + "last\n"
	rep, _ := runEntryKey(t, pyKey, fakeCheck(func(run, kind string) (string, string) {
		if run == "" && kind == "lint" {
			return "failed", long
		}
		return honest(run, kind)
	}))
	got := strings.Split(rep.Lines[0], "\n")
	if len(got) != 1+tailLines || got[len(got)-1] != "last" {
		t.Fatalf("line %q", rep.Lines[0])
	}
}

func addonsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"gdUnit4", "NanoCoverage"} {
		if err := os.MkdirAll(filepath.Join(dir, name, "bin"), 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, name, "plugin.cfg"), []byte("real "+name), 0o644)
		os.WriteFile(filepath.Join(dir, name, "bin", "tool.gd"), []byte("x"), 0o644)
	}
	return dir
}

func TestAGodotEntryGetsItsAddonsItsVersionAndARescan(t *testing.T) {
	work := t.TempDir()
	var rescanned []string
	rep, err := Run(RunOptions{Key: gdunitKey, Work: work, Addons: addonsDir(t), Check: fakeCheck(honest),
		Rescan: func(root string) error { rescanned = append(rescanned, filepath.Base(root)); return nil }})
	if err != nil || !rep.Green {
		t.Fatalf("report %+v, err %v", rep, err)
	}
	if !slices.Equal(rescanned, []string{"entry", "break-1-lint", "break-2-test", "break-3-coverage"}) {
		t.Fatalf("rescanned %v", rescanned)
	}
	entry := filepath.Join(work, "entry")
	for file, want := range map[string]string{
		"addons/gdUnit4/plugin.cfg":              "real gdUnit4",
		"addons/gdUnit4/bin/tool.gd":             "x",
		"addons/nano_coverage_godot/plugin.cfg":  "real NanoCoverage",
		"addons/nano_coverage_godot/bin/tool.gd": "x",
	} {
		if got, _ := os.ReadFile(filepath.Join(entry, file)); string(got) != want {
			t.Errorf("%s = %q, want %q", file, got, want)
		}
	}
	project, _ := os.ReadFile(filepath.Join(entry, "project.godot"))
	if !strings.Contains(string(project), `config/features=PackedStringArray("4.7")`) {
		t.Errorf("project.godot:\n%s", project)
	}
	cfg, _ := os.ReadFile(filepath.Join(entry, ".loomux", "config.toml"))
	if !strings.Contains(string(cfg), "[verify.gdscript.tools]\ngdtoolkit = \"4.*\"\n") {
		t.Errorf("config.toml:\n%s", cfg)
	}
}

func TestAFailedRescanIsRed(t *testing.T) {
	rep, err := Run(RunOptions{Key: gdunitKey, Work: t.TempDir(), Addons: addonsDir(t), Check: fakeCheck(honest),
		Rescan: func(root string) error { return errors.New("the engine failed") }})
	if err != nil || rep.Green || len(rep.Lines) != 4 || rep.Lines[0] != "rescan: the engine failed" || rep.Lines[1] != "break lint: rescan: the engine failed" {
		t.Fatalf("report %+v, err %v", rep, err)
	}
}

func TestRunRefusesWhatItCannotPrepare(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	os.WriteFile(file, nil, 0o644)
	failing := func(string, []string) ([]LaneResult, error) { return nil, errors.New("no plan") }
	for name, o := range map[string]RunOptions{
		"unknown entry":  {Key: "nope", Work: t.TempDir(), Check: fakeCheck(honest)},
		"missing addons": {Key: gdunitKey, Work: t.TempDir(), Addons: t.TempDir(), Check: fakeCheck(honest)},
		"work in a file": {Key: pyKey, Work: file, Check: fakeCheck(honest)},
		"failing check":  {Key: pyKey, Work: t.TempDir(), Check: failing},
		"failing break check": {Key: pyKey, Work: t.TempDir(), Check: func(root string, kinds []string) ([]LaneResult, error) {
			if runOf(root) != "" {
				return failing(root, kinds)
			}
			return fakeCheck(honest)(root, kinds)
		}},
	} {
		if _, err := Run(o); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	for name, e := range map[string]Entry{
		"unknown addon":     {Stack: "gdscript", Fixture: "godot4-plain", Addons: []Addon{{Name: "Nope"}}},
		"no project.godot":  {Stack: "gdscript", Fixture: "go-module", Version: "4.5"},
		"no pyproject.toml": {Stack: "python", Fixture: "go-module", Version: "3.11"},
		"no expect.toml":    {Stack: "go", Fixture: "nowhere"},
	} {
		if _, err := runEntry(e, RunOptions{Work: t.TempDir(), Check: fakeCheck(honest)}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestTheReportReadsAsMarkdown(t *testing.T) {
	if got := (Report{Entry: "k", Green: true}).Markdown(); got != "### k: green\n" {
		t.Errorf("green: %q", got)
	}
	got := Report{Entry: "k", Lines: []string{"graph: no edge a b c", "lint/go: failed, want ok\nout"}}.Markdown()
	want := "### k: red\n\n- graph: no edge a b c\n- lint/go: failed, want ok\n\n  ```\n  out\n  ```\n"
	if got != want {
		t.Errorf("red:\n%q\nwant\n%q", got, want)
	}
}

func TestAGoEntryNeedsNoPins(t *testing.T) {
	rep, work := runEntryKey(t, "go/go-1.27/go-module", fakeCheck(honest))
	if !rep.Green {
		t.Fatalf("report %+v", rep)
	}
	if _, err := os.Stat(filepath.Join(work, "entry", ".loomux", "config.toml")); err == nil {
		t.Error("a config was written without pins")
	}
}

// sqlfluff is the runtime of the SQL stack and the tool its lane pins: a run
// takes the newest patch of the entry's version, a probe its pre-release.
func TestASQLEntryPinsItsRuntime(t *testing.T) {
	rep, work := runEntryKey(t, "sql/sqlfluff-4.6/sql-dialects", fakeCheck(honest))
	if !rep.Green {
		t.Fatalf("report %+v", rep)
	}
	cfg, _ := os.ReadFile(filepath.Join(work, "entry", ".loomux", "config.toml"))
	if string(cfg) != "\n[verify.sql.tools]\nsqlfluff = \"4.6.*\"\n" {
		t.Errorf("config.toml = %q", cfg)
	}
	dir := t.TempDir()
	if err := pinTools(dir, Entry{Stack: "sql", Runtime: "sqlfluff", Version: "4.7", Pre: "4.7.0a1"}); err != nil {
		t.Fatal(err)
	}
	if cfg, _ := os.ReadFile(filepath.Join(dir, ".loomux", "config.toml")); !strings.Contains(string(cfg), "sqlfluff = \"4.7.0a1\"") {
		t.Errorf("probe: config.toml = %q", cfg)
	}
}

func TestAGraphThatDoesNotBuildIsRed(t *testing.T) {
	old := buildGraph
	t.Cleanup(func() { buildGraph = old })
	buildGraph = func(string, func(string)) (*model.Graph, query.Stats, error) {
		return nil, query.Stats{}, errors.New("no extractor")
	}
	rep, _ := runEntryKey(t, pyKey, fakeCheck(honest))
	if rep.Green || !slices.Equal(rep.Lines, []string{"graph: no extractor"}) {
		t.Fatalf("report %+v", rep)
	}
}

func TestADotnetEntryTargetsItsVersion(t *testing.T) {
	rep, work := runEntryKey(t, "csharp/dotnet-11.0/csharp-xunit", fakeCheck(honest))
	if !rep.Green {
		t.Fatalf("report %+v", rep)
	}
	for _, p := range []string{"Lib/Lib.csproj", "Lib.Tests/Lib.Tests.csproj"} {
		data, err := os.ReadFile(filepath.Join(work, "entry", p))
		if err != nil || !strings.Contains(string(data), "<TargetFramework>net11.0</TargetFramework>") {
			t.Errorf("%s: %v\n%s", p, err, data)
		}
	}
}

// The highest installed SDK wins without a global.json; the pin keeps the
// run in the entry's major, a pre-release probe on that major's previews.
func TestADotnetEntryPinsTheSDKOfItsMajor(t *testing.T) {
	for _, c := range []struct {
		e    Entry
		want string
	}{
		{Entry{Runtime: "dotnet", Version: "10.0", Fixture: "csharp-xunit"},
			`{"sdk":{"version":"10.0.100","rollForward":"latestFeature","allowPrerelease":false}}`},
		{Entry{Runtime: "dotnet", Version: "12.0", Pre: "12.0.0-preview.7", Fixture: "csharp-xunit"},
			`{"sdk":{"version":"12.0.100-preview.1","rollForward":"latestFeature","allowPrerelease":true}}`},
	} {
		dir := filepath.Join(t.TempDir(), "w")
		if err := prepare(c.e, RunOptions{}, dir, nil); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(filepath.Join(dir, "global.json")); err != nil || strings.TrimSpace(string(got)) != c.want {
			t.Errorf("%s: global.json %s, %v; want %s", c.e.Key(), got, err, c.want)
		}
	}
	// A fixture that ships its own pin keeps it.
	dir := t.TempDir()
	own := []byte(`{"sdk":{"version":"9.0.100"}}`)
	if err := os.WriteFile(filepath.Join(dir, "global.json"), own, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := pinDotnet(dir, Entry{Runtime: "dotnet", Version: "10.0"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "global.json")); string(got) != string(own) {
		t.Errorf("the fixture's pin became %s", got)
	}
	if err := pinDotnet(filepath.Join(dir, "global.json", "below"), Entry{Runtime: "dotnet", Version: "10.0"}); err == nil {
		t.Error("a pin below a file was written")
	}
	// One that chooses only the test runner gets the pin beside its choice.
	runner := []byte(`{"test": {"runner": "Microsoft.Testing.Platform"}}`)
	if err := os.WriteFile(filepath.Join(dir, "global.json"), runner, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := pinDotnet(dir, Entry{Runtime: "dotnet", Version: "10.0"}); err != nil {
		t.Fatal(err)
	}
	want := `{"sdk":{"version":"10.0.100","rollForward":"latestFeature","allowPrerelease":false},"test":{"runner":"Microsoft.Testing.Platform"}}`
	if got, _ := os.ReadFile(filepath.Join(dir, "global.json")); strings.TrimSpace(string(got)) != want {
		t.Errorf("the runner's global.json became %s", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "global.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := pinDotnet(dir, Entry{Runtime: "dotnet", Version: "10.0"}); err == nil {
		t.Error("an unreadable global.json was overwritten")
	}
}

// fakeCMake stands in for CMake and records each call as its work copy and
// arguments; fail, when not empty, is the output of a call that fails.
func fakeCMake(t *testing.T, fail string) *[]string {
	t.Helper()
	var calls []string
	old := cmake
	t.Cleanup(func() { cmake = old })
	cmake = func(dir string, args ...string) ([]byte, error) {
		calls = append(calls, filepath.Base(dir)+": "+strings.Join(args, " "))
		if fail != "" {
			return []byte(fail), errors.New("exit status 1")
		}
		return nil, nil
	}
	return &calls
}

func TestACppEntryConfiguresItsStandard(t *testing.T) {
	calls := fakeCMake(t, "")
	rep, _ := runEntryKey(t, "cpp/cpp-20/cpp-cmake-gtest", fakeCheck(honest))
	if !rep.Green {
		t.Fatalf("report %+v", rep)
	}
	want := []string{"entry", "break-1-lint", "break-2-types", "break-3-test", "break-4-coverage"}
	for i := range want {
		want[i] += ": -S . -B build -DCMAKE_CXX_STANDARD=20"
	}
	if !slices.Equal(*calls, want) {
		t.Errorf("cmake calls %q, want %q", *calls, want)
	}
	// A fixture without CMakeLists.txt is configured by no one.
	*calls = nil
	if rep, _ := runEntryKey(t, "cpp/cpp-20/cpp-syntax-20", fakeCheck(honest)); !rep.Green || len(*calls) != 0 {
		t.Errorf("report %+v, cmake calls %q", rep, *calls)
	}
}

func TestAFailedConfigureIsRed(t *testing.T) {
	fakeCMake(t, "CMake Error: no CXX compiler")
	rep, _ := runEntryKey(t, "cpp/cpp-23/cpp-cmake-gtest", fakeCheck(honest))
	if rep.Green || len(rep.Lines) != 5 || rep.Lines[0] != "configure: exit status 1\nCMake Error: no CXX compiler" {
		t.Fatalf("report %+v", rep)
	}
}

func TestCMakeRunsTheTool(t *testing.T) {
	t.Setenv("PATH", "")
	if _, err := cmake(t.TempDir(), "--version"); err == nil {
		t.Error("cmake ran without a PATH")
	}
}

// fakeComposer stands in for Composer like fakeCMake for CMake.
func fakeComposer(t *testing.T, fail string) *[]string {
	t.Helper()
	var calls []string
	old := composer
	t.Cleanup(func() { composer = old })
	composer = func(dir string, args ...string) ([]byte, error) {
		calls = append(calls, filepath.Base(dir)+": "+strings.Join(args, " "))
		if fail != "" {
			return []byte(fail), errors.New("exit status 1")
		}
		return nil, nil
	}
	return &calls
}

// The PHP tools run from vendor/, which the fixture's lock fills in each
// work copy; a fixture without composer.json needs none.
func TestAPHPEntryInstallsItsLock(t *testing.T) {
	calls := fakeComposer(t, "")
	rep, _ := runEntryKey(t, "php/php-8.4/php-phpunit13", fakeCheck(honest))
	if !rep.Green {
		t.Fatalf("report %+v", rep)
	}
	want := []string{"entry", "break-1-lint", "break-2-types", "break-3-test", "break-4-coverage"}
	for i := range want {
		want[i] += ": install --no-interaction --prefer-dist"
	}
	if !slices.Equal(*calls, want) {
		t.Errorf("composer calls %q, want %q", *calls, want)
	}
	*calls = nil
	if rep, _ := runEntryKey(t, "php/php-8.5/php-syntax-8.5", fakeCheck(honest)); !rep.Green || len(*calls) != 0 {
		t.Errorf("report %+v, composer calls %q", rep, *calls)
	}
}

func TestAFailedComposerInstallIsRed(t *testing.T) {
	fakeComposer(t, "Your lock file does not contain a compatible set of packages.")
	rep, _ := runEntryKey(t, "php/php-8.2/php-phpunit11", fakeCheck(honest))
	if rep.Green || len(rep.Lines) != 5 || rep.Lines[0] != "composer: exit status 1\nYour lock file does not contain a compatible set of packages." {
		t.Fatalf("report %+v", rep)
	}
}

func TestComposerRunsTheTool(t *testing.T) {
	t.Setenv("PATH", "")
	if _, err := composer(t.TempDir(), "--version"); err == nil {
		t.Error("composer ran without a PATH")
	}
}

// fakeNPM stands in for npm like fakeComposer for Composer.
func fakeNPM(t *testing.T, fail string) *[]string {
	t.Helper()
	var calls []string
	old := npm
	t.Cleanup(func() { npm = old })
	npm = func(dir string, args ...string) ([]byte, error) {
		calls = append(calls, filepath.Base(dir)+": "+strings.Join(args, " "))
		if fail != "" {
			return []byte(fail), errors.New("exit status 1")
		}
		return nil, nil
	}
	return &calls
}

// The Node tools run from node_modules/, which the fixture's lock fills in
// each work copy; a syntax fixture has neither lock nor lanes.
func TestANodeEntryInstallsItsLock(t *testing.T) {
	calls := fakeNPM(t, "")
	rep, _ := runEntryKey(t, "typescript/node-26/ts7-vitest", fakeCheck(honest))
	if !rep.Green {
		t.Fatalf("report %+v", rep)
	}
	want := []string{"entry", "break-1-types", "break-2-test", "break-3-coverage"}
	for i := range want {
		want[i] += ": ci --no-audit --no-fund"
	}
	if !slices.Equal(*calls, want) {
		t.Errorf("npm calls %q, want %q", *calls, want)
	}
	*calls = nil
	if rep, _ := runEntryKey(t, "typescript/node-26/js-syntax-26", fakeCheck(honest)); !rep.Green || len(*calls) != 0 {
		t.Errorf("report %+v, npm calls %q", rep, *calls)
	}
	// A Node fixture with lanes but no lock installs nothing.
	e := Entry{Stack: "typescript", Runtime: "node", Version: "26", Fixture: "ts7-vitest", Kinds: []string{"test"}}
	dir := t.TempDir()
	if err := installNPM(dir, e); err != nil || len(*calls) != 0 {
		t.Errorf("%v, npm calls %q", err, *calls)
	}
}

// A probe holds a package at another version than its fixture: npm installs
// that one over the lock, without asking the peers of a pre-release.
func TestAPackageTakesTheVersionOfTheEntry(t *testing.T) {
	calls := fakeNPM(t, "")
	dir := filepath.Join(t.TempDir(), "w")
	if err := CopyFixture("ts-vitest-eslint", dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"dependencies": {"ui": "3.5.48"}, "devDependencies": {"@scope/kit": "1.0.0"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	install := func(packages map[string]string) error {
		return installNPM(dir, Entry{Runtime: "node", Packages: packages})
	}
	for _, packages := range []map[string]string{
		{"ui": "3.5.48", "@scope/kit": "1.0.0"}, {"ui": "3.6.0", "@scope/kit": "1.1.0"}, {"ui": "3.6.0-rc.20", "@scope/kit": "1.0.0"},
	} {
		if err := install(packages); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"w: ci --no-audit --no-fund",
		"w: install --save-exact --no-audit --no-fund @scope/kit@1.1.0 ui@3.6.0",
		"w: install --save-exact --no-audit --no-fund ui@3.6.0-rc.20 --legacy-peer-deps"}
	if !slices.Equal(*calls, want) {
		t.Errorf("npm calls %q, want %q", *calls, want)
	}
	if err := install(map[string]string{"nowhere": "1.0.0"}); err == nil || err.Error() != "package nowhere: package.json does not pin it" {
		t.Errorf("a package no package.json pins: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "package.json"), []byte("{"), 0o644)
	if err := install(map[string]string{"ui": "3.6.0"}); err == nil || !strings.Contains(err.Error(), "package.json: ") {
		t.Errorf("a broken package.json: %v", err)
	}
	os.Remove(filepath.Join(dir, "package.json"))
	if err := install(map[string]string{"ui": "3.6.0"}); err == nil {
		t.Error("installed without a package.json")
	}
}

func TestAFailedNPMInstallIsRed(t *testing.T) {
	fakeNPM(t, "npm error code EUSAGE")
	rep, _ := runEntryKey(t, "typescript/node-22/ts-vitest-eslint", fakeCheck(honest))
	if rep.Green || len(rep.Lines) != 5 || rep.Lines[0] != "npm: exit status 1\nnpm error code EUSAGE" {
		t.Fatalf("report %+v", rep)
	}
}

func TestNPMRunsTheTool(t *testing.T) {
	t.Setenv("PATH", "")
	if _, err := npm(t.TempDir(), "--version"); err == nil {
		t.Error("npm ran without a PATH")
	}
}

// One Maven fixture serves several versions: a run compiles it at the
// entry's, through source and target on Java 8, whose javac takes no
// --release. The Gradle fixture's toolchain follows the same way, and its
// wrapper is a program again.
func TestAJavaEntryCompilesAtItsVersion(t *testing.T) {
	for _, c := range []struct {
		e          Entry
		file, want string
	}{
		{Entry{Runtime: "java", Version: "11", Fixture: "java-maven-junit5"}, "pom.xml",
			"<maven.compiler.source>11</maven.compiler.source>\n    <maven.compiler.target>11</maven.compiler.target>"},
		{Entry{Runtime: "java", Version: "27", Fixture: "java-maven-junit6"}, "pom.xml",
			"<maven.compiler.release>27</maven.compiler.release>"},
		{Entry{Runtime: "java", Version: "25", Fixture: "java-gradle-junit6"}, "build.gradle",
			"JavaLanguageVersion.of(25)"},
	} {
		dir := filepath.Join(t.TempDir(), "w")
		if err := prepare(c.e, RunOptions{}, dir, nil); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(filepath.Join(dir, c.file)); err != nil || !strings.Contains(string(got), c.want) {
			t.Errorf("%s %s: %v\n%s", c.e.Fixture, c.file, err, got)
		}
	}
	dir := filepath.Join(t.TempDir(), "w")
	if err := prepare(Entry{Runtime: "java", Version: "21", Fixture: "java-gradle-junit6"}, RunOptions{}, dir, nil); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dir, "gradlew")); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0) {
		t.Errorf("gradlew: %v %v", info, err)
	}
}

const syntaxKey = "go/go-1.27/go-syntax-1.27"

func TestASyntaxEntryRunsOnlyItsGraph(t *testing.T) {
	// The real check refuses an empty request, so a graph-only entry must never ask it.
	rep, _ := runEntryKey(t, syntaxKey, func(root string, kinds []string) ([]LaneResult, error) {
		if len(kinds) == 0 {
			return nil, errors.New(`"" names no check`)
		}
		return fakeCheck(honest)(root, kinds)
	})
	if !rep.Green {
		t.Fatalf("report %+v", rep)
	}
	old := buildGraph
	t.Cleanup(func() { buildGraph = old })
	buildGraph = func(string, func(string)) (*model.Graph, query.Stats, error) {
		return &model.Graph{}, query.Stats{}, nil
	}
	rep, _ = runEntryKey(t, syntaxKey, fakeCheck(honest))
	if rep.Green || len(rep.Lines) == 0 || !strings.HasPrefix(rep.Lines[0], "graph: no edge syntax.go#") {
		t.Fatalf("report %+v", rep)
	}
}

// A break of one stack turns only that stack's lane of its kind red; the
// lanes of the same kind of the other stacks stay ok.
func TestABreakOfOneStackHoldsOnlyItsLane(t *testing.T) {
	b := &Break{Kind: "lint", Stack: "css"}
	kinds := []string{"lint"}
	results := []LaneResult{{Lane: "lint/html", State: "ok"}, {Lane: "lint/css", State: "failed"}, {Lane: "lint/css@sub", State: "failed"}}
	if got := judge(results, kinds, b); len(got) != 0 {
		t.Fatalf("judge = %q", got)
	}
	results[0].State, results[1].State = "failed", "ok"
	if got := judge(results, kinds, b); !slices.Equal(got, []string{"lint/html: failed, want ok", "lint/css: ok, want failed"}) {
		t.Fatalf("judge = %q", got)
	}
}

// webCheck answers as html-validate and stylelint would on web-site: each
// lint lane fails on its own stack's break.
func webCheck(root string, _ []string) ([]LaneResult, error) {
	page, _ := os.ReadFile(filepath.Join(root, "index.html"))
	sheet, _ := os.ReadFile(filepath.Join(root, "css", "site.css"))
	state := func(broken bool) string {
		if broken {
			return "failed"
		}
		return "ok"
	}
	return []LaneResult{
		{Lane: "lint/html", State: state(strings.Contains(string(page), `id="twice"`))},
		{Lane: "lint/css", State: state(strings.Contains(string(sheet), "colr"))},
	}, nil
}

// Each entry of web-site runs only the break of its own stack.
func TestAnEntryRunsOnlyTheBreaksOfItsStack(t *testing.T) {
	for stack, run := range map[string]string{"html": "break-1-lint", "css": "break-2-lint"} {
		var asked []string
		rep, _ := runEntryKey(t, stack+"/node-26/web-site", func(root string, kinds []string) ([]LaneResult, error) {
			asked = append(asked, filepath.Base(root))
			return webCheck(root, kinds)
		})
		if !rep.Green || !slices.Equal(asked, []string{"entry", run}) {
			t.Fatalf("%s: report %+v, asked %v", stack, rep, asked)
		}
	}
}

// judgeWithoutStack is judge as it was before a break could name a stack.
func judgeWithoutStack(results []LaneResult, kinds []string, b *Break) []string {
	var broken []string
	if b != nil {
		broken = append([]string{b.Kind}, b.Also...)
	}
	var lines []string
	for _, k := range kinds {
		if !slices.ContainsFunc(results, func(r LaneResult) bool { return kindOf(r) == k }) {
			lines = append(lines, k+": no lane ran")
		}
	}
	for _, r := range results {
		want := "ok"
		if slices.Contains(broken, kindOf(r)) {
			want = "failed"
		}
		if r.State == want || (b != nil && want == "ok" && r.State == "blocked") {
			continue
		}
		line := fmt.Sprintf("%s: %s, want %s", r.Lane, r.State, want)
		if tail := tail(r.Output); tail != "" {
			line += "\n" + tail
		}
		lines = append(lines, line)
	}
	return lines
}

// Every fixture but web-site and godot4-rust names no stack in its breaks:
// each entry runs all of them, and judge decides on them as it did before.
// The two are shared by entries of several stacks, which run the breaks of
// their own.
func TestBreakStackLeavesEveryVerdict(t *testing.T) {
	list, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range list {
		if e.Fixture == "web-site" || e.Fixture == "godot4-rust" {
			continue
		}
		want, err := LoadExpect(e.Fixture)
		if err != nil {
			t.Fatal(err)
		}
		kinds := slices.DeleteFunc(slices.Clone(e.Kinds), func(k string) bool { return k == "graph" })
		for _, b := range want.Breaks {
			if b.Stack != "" || !b.ranBy(e) {
				t.Errorf("%s: break of %s names stack %q", e.Key(), b.Kind, b.Stack)
			}
			b := Break{Kind: b.Kind, Also: b.Also}
			broken := func(k string) bool { return k == b.Kind || slices.Contains(b.Also, k) }
			pick := func(yes, no string) func(string) string {
				return func(k string) string {
					if broken(k) {
						return yes
					}
					return no
				}
			}
			for name, state := range map[string]func(string) string{
				"all ok":         pick("ok", "ok"),
				"break kind red": pick("failed", "ok"),
				"other kind red": pick("ok", "failed"),
				"blocked behind": pick("failed", "blocked"),
			} {
				var results []LaneResult
				for _, k := range kinds {
					results = append(results, LaneResult{Lane: k + "/" + e.Stack, State: state(k), Output: "out"})
				}
				if got, old := judge(results, kinds, &b), judgeWithoutStack(results, kinds, &b); !slices.Equal(got, old) {
					t.Errorf("%s, break %s, %s: judge %q, before %q", e.Key(), b.Kind, name, got, old)
				}
			}
		}
	}
}

// rustup answers with its default toolchain unless the environment names
// one, and takes major.minor as the newest patch release of it.
func TestARustEntryRunsOnItsToolchain(t *testing.T) {
	t.Setenv("RUSTUP_TOOLCHAIN", "")
	rep, _ := runEntryKey(t, "rust/rust-1.100/rust-cargo", fakeCheck(func(run, kind string) (string, string) {
		// Code that does not compile fails clippy and the tests as well.
		if run == "types" && (kind == "lint" || kind == "test") {
			return "failed", "boom"
		}
		return honest(run, kind)
	}))
	if !rep.Green {
		t.Fatalf("report %+v", rep)
	}
	if got := os.Getenv("RUSTUP_TOOLCHAIN"); got != "1.100" {
		t.Errorf("RUSTUP_TOOLCHAIN = %q, want 1.100", got)
	}
}

// A probe of a beta has no toolchain named after its version yet: the beta
// channel is the one rustup knows.
func TestARustProbeOfABetaRunsOnTheBetaChannel(t *testing.T) {
	t.Setenv("RUSTUP_TOOLCHAIN", "")
	if err := pinRust(Entry{Runtime: "rust", Version: "1.101", Pre: "1.101.0-beta.2"}); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("RUSTUP_TOOLCHAIN"); got != "beta" {
		t.Errorf("RUSTUP_TOOLCHAIN = %q, want beta", got)
	}
}

func TestAnEntryOfAnotherRuntimeLeavesTheToolchainAlone(t *testing.T) {
	t.Setenv("RUSTUP_TOOLCHAIN", "stable")
	runEntryKey(t, pyKey, fakeCheck(honest))
	if got := os.Getenv("RUSTUP_TOOLCHAIN"); got != "stable" {
		t.Errorf("RUSTUP_TOOLCHAIN = %q, want stable", got)
	}
}

// godot4-rust keeps its Godot project in godot/, beside the crate: the
// addons, the engine version and the rescan belong to that directory.
func TestAGodotProjectBelowTheRootGetsItsAddonsVersionAndRescan(t *testing.T) {
	work := t.TempDir()
	var rescanned []string
	check := func(root string, kinds []string) ([]LaneResult, error) {
		state := "ok"
		if strings.HasPrefix(filepath.Base(root), "break-") {
			state = "failed"
		}
		var out []LaneResult
		for _, k := range kinds {
			out = append(out, LaneResult{Lane: k + "/gdscript", State: state})
		}
		return out, nil
	}
	rep, err := Run(RunOptions{Key: "gdscript/godot-4.7/godot4-rust", Work: work, Addons: addonsDir(t), Check: check,
		Rescan: func(root string) error { rescanned = append(rescanned, root); return nil }})
	if err != nil || !rep.Green {
		t.Fatalf("report %+v, err %v", rep, err)
	}
	want := []string{filepath.Join(work, "entry", "godot"), filepath.Join(work, "break-1-test", "godot")}
	if !slices.Equal(rescanned, want) {
		t.Errorf("rescanned %v, want %v", rescanned, want)
	}
	if got, _ := os.ReadFile(filepath.Join(work, "entry", "godot", "addons", "gdUnit4", "plugin.cfg")); string(got) != "real gdUnit4" {
		t.Errorf("plugin.cfg = %q", got)
	}
	if _, err := os.Stat(filepath.Join(work, "entry", "addons")); err == nil {
		t.Error("addons landed beside the project, not in it")
	}

	dir := filepath.Join(t.TempDir(), "w")
	e := Entry{Stack: "gdscript", Runtime: "godot", Version: "4.5", Fixture: "godot4-rust"}
	if err := prepare(e, RunOptions{}, dir, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "godot", "project.godot")); !strings.Contains(string(got), `PackedStringArray("4.5")`) {
		t.Errorf("project.godot:\n%s", got)
	}
}

// The Rust entry of the same fixture proves the graph alone: no lane, no
// rescan, and the break of the GDScript entry stays unrun.
func TestTheRustEntryOfGodot4RustRunsOnlyTheGraph(t *testing.T) {
	t.Setenv("RUSTUP_TOOLCHAIN", "")
	work := t.TempDir()
	rep, err := Run(RunOptions{Key: "rust/rust-1.100/godot4-rust", Work: work,
		Check:  func(string, []string) ([]LaneResult, error) { return nil, errors.New("no lane expected") },
		Rescan: func(string) error { return errors.New("no rescan expected") }})
	if err != nil || !rep.Green {
		t.Fatalf("report %+v, err %v", rep, err)
	}
	if _, err := os.Stat(filepath.Join(work, "break-1-test")); err == nil {
		t.Error("the break of the GDScript entry ran")
	}
}

func TestGodotProjectIsTheDirectoryHoldingProjectGodot(t *testing.T) {
	root := t.TempDir()
	if got := godotProject(root); got != root {
		t.Errorf("no project: %q, want the root", got)
	}
	sub := filepath.Join(root, "godot")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(sub, "project.godot"), nil, 0o644)
	if got := godotProject(root); got != sub {
		t.Errorf("project below: %q, want %q", got, sub)
	}
	os.WriteFile(filepath.Join(root, "project.godot"), nil, 0o644)
	if got := godotProject(root); got != root {
		t.Errorf("project at the root: %q, want the root", got)
	}
}

// An entry names the version of a crate its fixture pins: the work copy
// builds with it, and the lock beside the pin, which names the old one,
// goes, so that cargo resolves the crate and its own dependencies anew. The
// committed fixture keeps its pin and its lock.
func TestACrateTakesTheVersionOfTheEntryAndItsLockIsRegenerated(t *testing.T) {
	e := godotCrateEntry(t)
	e.Addons = nil
	cargo := func(dir string) string {
		data, err := os.ReadFile(filepath.Join(dir, "rust", "Cargo.toml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	lock := func(dir string) bool {
		_, err := os.Stat(filepath.Join(dir, "rust", "Cargo.lock"))
		return err == nil
	}

	dir := filepath.Join(t.TempDir(), "w")
	e.Crates = map[string]string{"godot": "0.6.0"}
	if err := prepare(e, RunOptions{}, dir, nil); err != nil {
		t.Fatal(err)
	}
	if got := cargo(dir); !strings.Contains(got, `godot = { version = "=0.6.0", features = ["api-4-7"] }`) {
		t.Errorf("Cargo.toml:\n%s", got)
	}
	if lock(dir) {
		t.Error("the lock of the old version stayed")
	}

	// The version the fixture pins already leaves both as they are.
	e.Crates = map[string]string{"godot": "0.5.5"}
	if err := prepare(e, RunOptions{}, dir, nil); err != nil {
		t.Fatal(err)
	}
	if got := cargo(dir); !strings.Contains(got, `version = "=0.5.5"`) || !lock(dir) {
		t.Errorf("the pinned version changed something; lock %v:\n%s", lock(dir), got)
	}

	e.Crates = map[string]string{"nowhere": "1.0.0"}
	if err := prepare(e, RunOptions{}, dir, nil); err == nil || !strings.Contains(err.Error(), "crate nowhere") {
		t.Errorf("a crate no Cargo.toml pins: %v", err)
	}
}

// A plain `name = "=1.2.3"` pin is rewritten like a table with a version.
func TestACrateWrittenAsAStringIsPinnedToo(t *testing.T) {
	dir := t.TempDir()
	cargo := filepath.Join(dir, "Cargo.toml")
	os.WriteFile(cargo, []byte("[dependencies]\nserde = \"=1.0.1\"\nserde_json = \"=2.0.0\"\n"), 0o644)
	if err := pinCrates(dir, Entry{Crates: map[string]string{"serde": "1.0.2"}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(cargo); string(got) != "[dependencies]\nserde = \"=1.0.2\"\nserde_json = \"=2.0.0\"\n" {
		t.Errorf("Cargo.toml:\n%s", got)
	}
}

// rustup reads rust-toolchain.toml in the crate's directory, and CI installs
// the channel it names for the GDScript job of godot4-rust. A GDScript entry
// has no Rust version of its own, so the file holds the one of the Rust
// entries, which move together.
func TestTheToolchainFileOfGodot4RustHoldsTheVersionOfTheRustEntries(t *testing.T) {
	data, err := fixtures.ReadFile("testdata/godot4-rust/rust/rust-toolchain.toml")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Toolchain struct{ Channel string }
	}
	if _, err := toml.Decode(string(data), &file); err != nil {
		t.Fatal(err)
	}
	list, _ := Load()
	for _, e := range list {
		if e.Runtime == "rust" && e.Version != file.Toolchain.Channel {
			t.Errorf("%s is at %s, rust-toolchain.toml of godot4-rust names %q: move it with the entries", e.Key(), e.Version, file.Toolchain.Channel)
		}
	}
}
