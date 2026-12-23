package compat

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// fakeUp answers from a map keyed by source; a missing source is an error.
// A version that is not plain digits stands for a pre-release. The key
// "eol:<runtime>" lists the runtime's versions for EOL, a trailing "!" marking
// one past end of support.
type fakeUp map[string][]string

func (f fakeUp) EOL(runtime string) (map[string]bool, error) {
	vs, ok := f["eol:"+runtime]
	if !ok {
		return nil, errors.New("no end-of-support answer")
	}
	out := map[string]bool{}
	for _, v := range vs {
		name, past := strings.CutSuffix(v, "!")
		out[name] = past
	}
	return out, nil
}

func (f fakeUp) Releases(source string) ([]Release, error) {
	r, ok := f[source]
	if !ok {
		return nil, errors.New("no answer")
	}
	out := make([]Release, len(r))
	for i, v := range r {
		_, plain := parseVer(v)
		out[i] = Release{Version: v, Pre: !plain}
	}
	return out, nil
}

func gdunit(godot string) Entry {
	return Entry{Stack: "gdscript", Runtime: "godot", Version: godot, Fixture: "godot4-gdunit4",
		Kinds:  []string{"lint", "test"},
		Addons: []Addon{{"gdUnit4", "6.2.2"}, {"NanoCoverage", "0.1.1"}},
		Tools:  map[string]string{"gdtoolkit": "4.*"}}
}

func godot3() Entry {
	return Entry{Stack: "gdscript", Runtime: "godot", Version: "3.6", Fixture: "godot3-gut",
		Kinds: []string{"lint"}, Addons: []Addon{{"GUT", "7.4.3"}}, Tools: map[string]string{"gdtoolkit": "3.*"}}
}

func py(v string) Entry {
	return Entry{Stack: "python", Runtime: "python", Version: v, Fixture: "python-mypy", Kinds: []string{"lint"},
		Tools: map[string]string{"ruff": "0.17.*", "pytest": "9.1.*"}}
}

// calm is an upstream that holds nothing newer than the entries above.
func calm() fakeUp {
	return fakeUp{
		godotSource:  {"4.7", "4.7.1", "3.6.2", "4.5"},
		pythonSource: {"3.15.0", "3.14.2"},
		goSource:     {"1.27.2"},
		"eol:godot":  {"3.6", "4.5", "4.7", "4.9", "9.9"},
		"eol:python": {"3.11", "3.14", "3.15"},
		"eol:go":     {"1.26", "1.27", "1.28"},
		"https://api.github.com/repos/godot-gdunit-labs/gdUnit4/releases?per_page=100":      {"6.2.2", "6.2.1"},
		"https://api.github.com/repos/IgorBayerl/nano-coverage-godot/releases?per_page=100": {"0.1.1"},
		"https://api.github.com/repos/bitwes/Gut/releases?per_page=100":                     {"7.4.3"},
		"https://pypi.org/pypi/gdtoolkit/json":                                              {"3.6.0", "4.5.0"},
		"https://pypi.org/pypi/ruff/json":                                                   {"0.17.4"},
		"https://pypi.org/pypi/pytest/json":                                                 {"9.1.9"},
	}
}

func scout(t *testing.T, up fakeUp, entries ...Entry) []Finding {
	t.Helper()
	got, err := Scout(entries, up)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestScoutNothingNew(t *testing.T) {
	if got := scout(t, calm(), gdunit("4.5"), gdunit("4.7"), godot3(), py("3.15")); len(got) != 0 {
		t.Fatalf("findings %+v", got)
	}
}

func TestScoutNewMinorHasProbeAndTOML(t *testing.T) {
	up := calm()
	up[godotSource] = []string{"4.8-rc1", "4.8", "4.8.1", "4.7", "3.7"}
	got := scout(t, up, gdunit("4.5"), gdunit("4.7"), godot3())
	// Godot 3 gets no finding for a 4.x; its own line has 3.7 (a new minor).
	if len(got) != 2 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if f.Line != "godot4-gdunit4/godot" || f.Version != "4.8" || IssueTitle(f) != "compat: godot4-gdunit4/godot 4.8 is out" {
		t.Errorf("finding %+v", f)
	}
	if f.Probe.Version != "4.8" || f.Probe.Fixture != "godot4-gdunit4" || len(f.Probe.Addons) != 2 {
		t.Errorf("probe %+v", f.Probe)
	}
	if got[1].Line != "godot3-gut/godot" || got[1].Version != "3.7" {
		t.Errorf("godot 3 finding %+v", got[1])
	}
	want := "[[entry]]\nstack = \"gdscript\"\nruntime = \"godot\"\nversion = \"4.8\"\nfixture = \"godot4-gdunit4\"\n" +
		"kinds = [\"lint\", \"test\"]\naddons = [{ name = \"gdUnit4\", version = \"6.2.2\" }, { name = \"NanoCoverage\", version = \"0.1.1\" }]\n" +
		"tools = { gdtoolkit = \"4.*\" }\n"
	if f.TOML != want {
		t.Errorf("toml\n%s", f.TOML)
	}
	// The block is the form compat.toml reads back.
	es, err := parse([]byte(f.TOML), "probe")
	if err != nil || es[0].Key() != f.Probe.Key() {
		t.Errorf("parse: %v %+v", err, es)
	}
}

func TestScoutPatchNeverCounts(t *testing.T) {
	up := calm()
	up[godotSource] = []string{"4.7.5"}
	up[pythonSource] = []string{"3.15.9"}
	if got := scout(t, up, gdunit("4.7"), py("3.15")); len(got) != 0 {
		t.Fatalf("findings %+v", got)
	}
}

func goE(v string) Entry {
	return Entry{Stack: "go", Runtime: "go", Version: v, Fixture: "go-module", Kinds: []string{"lint"}}
}

func TestScoutFindsNewestPreReleaseOfNextVersion(t *testing.T) {
	up := calm()
	up[goSource] = []string{"1.28rc1", "1.28rc2", "1.27.3", "1.26.10"}
	got := scout(t, up, goE("1.26"), goE("1.27"))
	if len(got) != 1 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if f.Kind != "pre" || f.Line != "go-module/go" || f.Version != "1.28rc2" ||
		f.Probe.Version != "1.28" || f.Probe.Pre != "1.28rc2" || f.TOML != "" {
		t.Errorf("finding %+v probe %+v", f, f.Probe)
	}
	if f.Title != "compat: go-module/go 1.28rc2 is out" || f.Probe.Key() != "go/go-1.28rc2/go-module" {
		t.Errorf("title %q key %q", f.Title, f.Probe.Key())
	}
}

func TestScoutIgnoresPreReleaseOfListedVersion(t *testing.T) {
	up := calm()
	up[goSource] = []string{"1.27rc3", "1.27.3"}
	if got := scout(t, up, goE("1.27")); len(got) != 0 {
		t.Fatalf("findings %+v", got)
	}
}

func TestScoutPrefersStableOverPreRelease(t *testing.T) {
	up := calm()
	up[goSource] = []string{"1.28", "1.28rc2", "1.27.3"}
	got := scout(t, up, goE("1.27"))
	if len(got) != 1 || got[0].Kind != "new" || got[0].Version != "1.28" || got[0].Probe.Pre != "" {
		t.Fatalf("findings %+v", got)
	}
}

// A syntax entry pins what a Go version reads; go-module carries the line.
func TestScoutSkipsSyntaxEntries(t *testing.T) {
	up := calm()
	up[goSource] = []string{"1.28", "1.27.3"}
	syntax := Entry{Stack: "go", Runtime: "go", Version: "1.27", Fixture: "go-syntax-1.27", Kinds: []string{"graph"}}
	got := scout(t, up, goE("1.27"), syntax)
	if len(got) != 1 || got[0].Line != "go-module/go" || got[0].Version != "1.28" {
		t.Fatalf("findings %+v", got)
	}
}

func TestScoutPreReleaseOfEveryRuntime(t *testing.T) {
	up := calm()
	up[pythonSource] = []string{"3.15.0", "3.16.0a1"}
	up[godotSource] = []string{"4.7.2", "4.8-dev7", "4.8-beta2"}
	got := scout(t, up, py("3.15"), gdunit("4.7"))
	pres := map[string]string{}
	for _, f := range got {
		if f.Kind == "pre" {
			pres[f.Line] = f.Probe.Pre
		}
	}
	if pres["python-mypy/python"] != "3.16.0a1" || pres["godot4-gdunit4/godot"] != "4.8-beta2" || len(got) != 2 {
		t.Fatalf("findings %+v", got)
	}
}

func TestScoutFindsPreReleaseOfNextMajor(t *testing.T) {
	up := calm()
	up[godotSource] = []string{"4.7.1", "5.0-beta1"}
	got := scout(t, up, gdunit("4.7"))
	if len(got) != 1 || got[0].Kind != "pre" || got[0].Line != "godot4-gdunit4/godot" ||
		got[0].Probe.Version != "5.0" || got[0].Probe.Pre != "5.0-beta1" {
		t.Fatalf("findings %+v", got)
	}
}

// A next major belongs to the line with the highest major only, as for a
// stable release: Godot 3 gets no finding for a 4.x candidate.
func TestScoutPreReleaseOfNextMajorOnlyForTopLine(t *testing.T) {
	up := calm()
	up[godotSource] = []string{"4.7.1", "3.6.2", "4.8-beta2"}
	got := scout(t, up, godot3(), gdunit("4.7"))
	if len(got) != 1 || got[0].Kind != "pre" || got[0].Line != "godot4-gdunit4/godot" || got[0].Version != "4.8-beta2" {
		t.Fatalf("findings %+v", got)
	}
}

func TestScoutPreReleaseOnlyForRuntimes(t *testing.T) {
	up := calm()
	up["https://pypi.org/pypi/ruff/json"] = []string{"0.17.4", "0.18.0rc1"}
	up["https://api.github.com/repos/godot-gdunit-labs/gdUnit4/releases?per_page=100"] = []string{"6.2.2", "6.3.0-rc1"}
	if got := scout(t, up, gdunit("4.7"), py("3.15")); len(got) != 0 {
		t.Fatalf("findings %+v", got)
	}
}

func TestScoutReportsEndOfSupport(t *testing.T) {
	up := calm()
	up["eol:python"] = []string{"3.10!", "3.11", "3.15"}
	got := scout(t, up, py("3.10"), py("3.11"), py("3.15"))
	if len(got) != 1 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if f.Kind != "eol" || f.Line != "python" || f.Version != "3.10" || f.Probe != nil || f.TOML != "" ||
		f.Title != "compat: python 3.10 is past end of support" {
		t.Errorf("finding %+v", f)
	}
}

func TestScoutEOLIsPerRuntimeNotPerFixture(t *testing.T) {
	up := calm()
	up["eol:godot"] = []string{"4.5!", "4.7"}
	g := gdunit("4.5")
	g.Fixture = "godot4-plain"
	// The second fixture's line also gets a "new" finding for 4.7; only the
	// end of support is counted here.
	var eol []Finding
	for _, f := range scout(t, up, gdunit("4.5"), g, gdunit("4.7")) {
		if f.Kind == "eol" {
			eol = append(eol, f)
		}
	}
	if len(eol) != 1 || eol[0].Line != "godot" || eol[0].Version != "4.5" {
		t.Fatalf("findings %+v", eol)
	}
}

func TestScoutFailsWhenEOLUnknown(t *testing.T) {
	up := calm()
	delete(up, "eol:python")
	if _, err := Scout([]Entry{py("3.15")}, up); err == nil || !strings.Contains(err.Error(), "python") {
		t.Errorf("no answer: %v", err)
	}
	up = calm()
	up["eol:python"] = []string{"3.15"}
	if _, err := Scout([]Entry{py("3.14")}, up); err == nil || !strings.Contains(err.Error(), "python 3.14") {
		t.Errorf("unknown version: %v", err)
	}
}

func TestSupersededPreRelease(t *testing.T) {
	rc1 := "compat: go-module/go 1.28rc1 is out"
	rc2 := Finding{Kind: "pre", Line: "go-module/go", Version: "1.28rc2"}
	rc2.Title = IssueTitle(rc2)
	for _, c := range []struct {
		title    string
		findings []Finding
		want     bool
	}{
		{rc1, []Finding{rc2}, true},
		{rc1, nil, true},
		{rc2.Title, []Finding{rc2}, false},
		{"compat: go-module/go 1.28 is out", nil, false},
		{"compat: python 3.10 is past end of support", nil, false},
		{"something else", nil, false},
	} {
		if got := Superseded(c.title, c.findings); got != c.want {
			t.Errorf("%q with %d findings = %v, want %v", c.title, len(c.findings), got, c.want)
		}
	}
}

func TestResolvedEOL(t *testing.T) {
	title := "compat: python 3.10 is past end of support"
	if Resolved([]Entry{py("3.10"), py("3.11")}, title) {
		t.Error("resolved while 3.10 is listed")
	}
	if !Resolved([]Entry{py("3.11")}, title) {
		t.Error("open after 3.10 left the list")
	}
}

func TestParsePre(t *testing.T) {
	for s, want := range map[string][]int{
		"1.28rc1": {1, 28}, "1.28beta1": {1, 28}, "3.16.0a1": {3, 16}, "3.16.0b2": {3, 16}, "3.16.0rc1": {3, 16},
		"4.8-beta2": {4, 8}, "4.8-rc1": {4, 8}, "4.8-dev3": {4, 8},
		"11.0.0-preview.7": {11, 0}, "11.0.0-rc.2": {11, 0},
		"26-draft": {26}, "28-ea": {28}, "8.6.0RC5": {8, 6}, "3.6.0-rc.20": {3, 6}, "5.0.0-next.272": {5, 0},
		"27.0.0-alpha.0.0.0": {27}, "27.0.0-alpha.1": {27}, "26.4.0-rc.0": {26, 4},
		"5.4-alpha": {5, 4}, "5.4-beta": {5, 4}, "5.4-rc1": {5, 4},
	} {
		if got, ok := parsePre(s); !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %v %v", s, got, ok)
		}
	}
	for _, s := range []string{"1.28", "1.28.1", "", "x1.2rc1", "1rc1", "1.28rc", "4.8-gamma1", "3.16.0a", "26", "26-draft1", "1.28-draft", "28-ea1", "1.28-ea", "27.0.0-alpha", "27-alpha.0", "5.4-rc", "5.4.1-beta"} {
		if _, ok := parsePre(s); ok {
			t.Errorf("%q read as a pre-release", s)
		}
	}
}

func TestScoutNewMajorOnlyForHighestMajorLine(t *testing.T) {
	up := calm()
	up[pythonSource] = []string{"4.0.1", "3.15.0"}
	up[godotSource] = []string{"5.0", "4.7", "3.6"}
	got := scout(t, up, godot3(), gdunit("4.7"), py("3.15"))
	var lines []string
	for _, f := range got {
		lines = append(lines, f.Line+" "+f.Version)
	}
	want := []string{"godot4-gdunit4/godot 5.0", "python-mypy/python 4.0"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("findings %v, want %v", lines, want)
	}
}

func TestScoutMajorKeptByNewestEntryOfLine(t *testing.T) {
	up := calm()
	up[pythonSource] = []string{"3.16.1"}
	got := scout(t, up, py("3.15"), py("3.11"), py("3.14"))
	if len(got) != 1 || got[0].Probe.Version != "3.16" || got[0].Probe.Tools["ruff"] != "0.17.*" {
		t.Fatalf("findings %+v", got)
	}
}

func TestScoutAddonLine(t *testing.T) {
	up := calm()
	up["https://api.github.com/repos/godot-gdunit-labs/gdUnit4/releases?per_page=100"] = []string{"6.3.2", "6.3.0", "6.2.9", "7.0.0-rc1"}
	up["https://api.github.com/repos/bitwes/Gut/releases?per_page=100"] = []string{"9.9.0", "9.7.1", "7.5.0"}
	gut4 := Entry{Stack: "gdscript", Runtime: "godot", Version: "4.7", Fixture: "godot4-gut", Kinds: []string{"test"}, Addons: []Addon{{"GUT", "9.7.1"}}}
	got := scout(t, up, godot3(), gut4, gdunit("4.7"))
	if len(got) != 3 {
		t.Fatalf("findings %+v", got)
	}
	g := got[0]
	if g.Line != "godot3-gut/GUT" || g.Version != "7.5" || g.Probe.Addons[0].Version != "7.5.0" {
		t.Errorf("gut %+v", g)
	}
	if g4 := got[1]; g4.Line != "godot4-gut/GUT" || g4.Version != "9.9" {
		t.Errorf("gut 4 %+v", g4)
	}
	d := got[2]
	if d.Line != "godot4-gdunit4/gdUnit4" || d.Version != "6.3" || d.Probe.Addons[0].Version != "6.3.2" || d.Probe.Addons[1].Version != "0.1.1" {
		t.Errorf("gdunit %+v", d)
	}
	if g.Probe.Addons[0].Name != "GUT" || godot3().Addons[0].Version != "7.4.3" {
		t.Error("probe aliases the entry")
	}
}

func TestScoutToolLines(t *testing.T) {
	up := calm()
	up["https://pypi.org/pypi/ruff/json"] = []string{"0.17.9", "0.18.0", "0.18.3"}
	up["https://pypi.org/pypi/pytest/json"] = []string{"9.1.1", "10.0.0"}
	up["https://pypi.org/pypi/gdtoolkit/json"] = []string{"3.6.0", "4.5.0", "5.0.0", "4.6.0"}
	got := scout(t, up, godot3(), gdunit("4.7"), py("3.15"))
	if len(got) != 2 {
		t.Fatalf("findings %+v", got)
	}
	byLine := map[string]Finding{}
	for _, f := range got {
		byLine[f.Line] = f
	}
	if f := byLine["python-mypy/ruff"]; f.Version != "0.18" || f.Probe.Tools["ruff"] != "0.18.*" || f.Probe.Tools["pytest"] != "9.1.*" {
		t.Errorf("ruff %+v", f)
	}
	// "9.1.*" pins a minor; a new major of pytest counts, as 10 is above 9.
	if f := byLine["python-mypy/pytest"]; f.Version != "10.0" || f.Probe.Tools["pytest"] != "10.0.*" {
		t.Errorf("pytest %+v", f)
	}
	if _, ok := byLine["godot4-gdunit4/gdtoolkit"]; ok {
		t.Error("gdtoolkit follows Godot's major")
	}
}

func TestScoutPinnedMajorTool(t *testing.T) {
	up := calm()
	up["https://pypi.org/pypi/ruff/json"] = []string{"0.17.4", "1.0.0", "1.2.0"}
	e := py("3.15")
	e.Tools = map[string]string{"ruff": "0.*"}
	got := scout(t, up, e)
	if len(got) != 1 || got[0].Version != "1" || got[0].Probe.Tools["ruff"] != "1.*" {
		t.Fatalf("findings %+v", got)
	}
	if IssueTitle(got[0]) != "compat: python-mypy/ruff 1 is out" {
		t.Errorf("title %q", IssueTitle(got[0]))
	}
}

func TestScoutComparesNumerically(t *testing.T) {
	up := calm()
	up[godotSource] = []string{"4.10", "4.9"}
	got := scout(t, up, gdunit("4.9"))
	if len(got) != 1 || got[0].Version != "4.10" {
		t.Fatalf("findings %+v", got)
	}
}

func TestScoutSourceErrors(t *testing.T) {
	up := calm()
	delete(up, pythonSource)
	if _, err := Scout([]Entry{py("3.15")}, up); err == nil || !strings.Contains(err.Error(), pythonSource) {
		t.Errorf("failing source: %v", err)
	}
	up[pythonSource] = []string{"nightly", "3.15rc1"}
	if _, err := Scout([]Entry{py("3.15")}, up); err == nil || !strings.Contains(err.Error(), pythonSource) {
		t.Errorf("junk source: %v", err)
	}
	e := gdunit("4.7")
	e.Addons = []Addon{{"Mystery", "1.0"}}
	if _, err := Scout([]Entry{e}, calm()); err == nil || !strings.Contains(err.Error(), "Mystery") {
		t.Errorf("unknown addon: %v", err)
	}
	e = py("3.15")
	e.Tools = map[string]string{"ruff": "latest"}
	if _, err := Scout([]Entry{e}, calm()); err == nil || !strings.Contains(err.Error(), "latest") {
		t.Errorf("junk pin: %v", err)
	}
	e = py("3.15")
	e.Runtime = "ruby"
	if _, err := Scout([]Entry{e}, calm()); err == nil || !strings.Contains(err.Error(), "ruby") {
		t.Errorf("unknown runtime: %v", err)
	}
}

// A finding's title is the one Resolved reads: open until the probe is in
// the list, resolved after.
func TestFindingTitleRoundTripsThroughResolved(t *testing.T) {
	up := calm()
	up[godotSource] = []string{"4.8"}
	up["https://api.github.com/repos/godot-gdunit-labs/gdUnit4/releases?per_page=100"] = []string{"6.3.0"}
	up["https://pypi.org/pypi/ruff/json"] = []string{"0.18.0"}
	up["https://pypi.org/pypi/pytest/json"] = []string{"10.0.0"}
	entries := []Entry{gdunit("4.7"), py("3.15")}
	got := scout(t, up, entries...)
	if len(got) != 4 {
		t.Fatalf("findings %+v", got)
	}
	for _, f := range got {
		if f.Title != IssueTitle(f) {
			t.Errorf("title %q, want %q", f.Title, IssueTitle(f))
		}
		if Resolved(entries, f.Title) {
			t.Errorf("%q resolved before the probe is in the list", f.Title)
		}
		if !Resolved(append(slices.Clone(entries), *f.Probe), f.Title) {
			t.Errorf("%q not resolved once the probe is in the list", f.Title)
		}
	}
}

func TestResolved(t *testing.T) {
	es := []Entry{gdunit("4.7"), godot3(), py("3.15")}
	for title, want := range map[string]bool{
		"compat: godot4-gdunit4/godot 4.7 is out":        true,
		"compat: godot4-gdunit4/godot 4.6 is out":        true,
		"compat: godot4-gdunit4/godot 4.8 is out":        false,
		"compat: godot4-gdunit4/godot 5.0 is out":        false,
		"compat: godot4-gdunit4/gdUnit4 6.2 is out":      true,
		"compat: godot4-gdunit4/gdUnit4 6.3 is out":      false,
		"compat: python-mypy/ruff 0.17 is out":           true,
		"compat: python-mypy/ruff 0.18 is out":           false,
		"compat: python-mypy/pytest 10 is out":           false,
		"compat: gone-fixture/godot 4.7 is out":          false,
		"compat: python-mypy/python x is out":            false,
		"something else":                                 false,
		"compat: python-mypy/python 3.15 is out":         true,
		"compat: godot3-gut/godot 3.7 is out":            false,
		"compat: godot4-gdunit4/NanoCoverage 0.1 is out": true,
	} {
		if got := Resolved(es, title); got != want {
			t.Errorf("%q = %v, want %v", title, got, want)
		}
	}
}

// The bodies below are trimmed from the real answers of 2026-11-08: go.dev
// with include=all lists an RC as stable:false, python.org flags an alpha as
// pre_release, and godot-builds flags betas as prerelease and tags a stable
// release with its patch and -stable.
func TestParseReleasesMarksPreReleases(t *testing.T) {
	gh := `[{"tag_name":"4.8-beta2","prerelease":true},{"tag_name":"4.8-dev7","prerelease":true},{"tag_name":"4.7.2-stable","prerelease":false},{"tag_name":"3.6.3-stable"},{"tag_name":"4.9-rc1"},{"tag_name":"4.5-stable","draft":true}]`
	want := []Release{{"4.8-beta2", true}, {"4.8-dev7", true}, {"4.7.2", false}, {"3.6.3", false}}
	if got, err := parseReleases(godotSource, []byte(gh)); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("godot %v %v", got, err)
	}
	gh = `[{"tag_name":"v6.3.1"},{"tag_name":"v6.3.0-rc1"},{"tag_name":"v6.2.2","prerelease":true}]`
	if got, err := parseReleases("https://api.github.com/repos/x/y/releases", []byte(gh)); err != nil || !reflect.DeepEqual(got, []Release{{"6.3.1", false}, {"6.3.0-rc1", false}}) {
		t.Errorf("addon %v %v", got, err)
	}
	pyBody := `[{"name":"Python 3.15.0","pre_release":false},{"name":"Python 3.16.0a1","pre_release":true},{"name":"Python install manager 26.4 beta 3","pre_release":true},{"name":"Jython 2.7","pre_release":false}]`
	if got, err := parseReleases(pythonSource, []byte(pyBody)); err != nil || !reflect.DeepEqual(got, []Release{{"3.15.0", false}, {"3.16.0a1", true}}) {
		t.Errorf("python %v %v", got, err)
	}
	goBody := `[{"version":"go1.27.3","stable":true},{"version":"go1.27rc3","stable":false},{"version":"go1.26.10","stable":true}]`
	if got, err := parseReleases(goSource, []byte(goBody)); err != nil || !reflect.DeepEqual(got, []Release{{"1.27.3", false}, {"1.27rc3", true}, {"1.26.10", false}}) {
		t.Errorf("go %v %v", got, err)
	}
	pypi := `{"releases":{"0.17.1":[{"yanked":false}],"0.18.0":[{"yanked":false},{"yanked":true}],"0.19.0":[{"yanked":true}],"0.20.0":[]}}`
	if got, err := parseReleases("https://pypi.org/pypi/ruff/json", []byte(pypi)); err != nil || !reflect.DeepEqual(got, []Release{{"0.17.1", false}, {"0.18.0", false}}) {
		t.Errorf("pypi %v %v", got, err)
	}
	pre := `{"releases":{"4.6.1":[{"yanked":false}],"4.7.0a1":[{"yanked":false}]}}`
	if got, err := parseReleases(runtimeSources["sqlfluff"], []byte(pre)); err != nil || !reflect.DeepEqual(got, []Release{{"4.6.1", false}, {"4.7.0a1", true}}) {
		t.Errorf("pypi pre-release %v %v", got, err)
	}
	for _, src := range []string{godotSource, pythonSource, goSource, dotnetSource, adoptiumSource, "https://pypi.org/pypi/ruff/json"} {
		if _, err := parseReleases(src, []byte("<html>")); err == nil {
			t.Errorf("%s: junk read", src)
		}
	}
}

// testdata/dotnet-releases-index.json is the real index of 2026-10-13, cut
// to its first three channels: 11.0 at a release candidate, 10.0 and 9.0
// stable. The preview line is from the index of 2026-08-11.
func TestParseReleasesReadsTheDotnetIndex(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "dotnet-releases-index.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Release{{"11.0.0-rc.2", true}, {"10.0.13", false}, {"9.0.21", false}}
	if got, err := parseReleases(dotnetSource, body); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("index %v %v", got, err)
	}
	preview := `{"releases-index":[{"channel-version":"11.0","latest-release":"11.0.0-preview.7","support-phase":"preview"}]}`
	if got, err := parseReleases(dotnetSource, []byte(preview)); err != nil || !reflect.DeepEqual(got, []Release{{"11.0.0-preview.7", true}}) {
		t.Errorf("preview %v %v", got, err)
	}
}

func TestScoutFindsTheNextDotnetCandidate(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "dotnet-releases-index.json"))
	if err != nil {
		t.Fatal(err)
	}
	rels, err := parseReleases(dotnetSource, body)
	if err != nil {
		t.Fatal(err)
	}
	up := calm()
	up[dotnetSource] = nil
	for _, r := range rels {
		up[dotnetSource] = append(up[dotnetSource], r.Version)
	}
	// endoflife.date names a .NET release by its major.
	up["eol:dotnet"] = []string{"11", "10", "9"}
	e := Entry{Stack: "csharp", Runtime: "dotnet", Version: "10.0", Fixture: "csharp-xunit", Kinds: []string{"test"}}
	got := scout(t, up, e)
	if len(got) != 1 || got[0].Kind != "pre" || got[0].Version != "11.0.0-rc.2" || got[0].Probe.Version != "11.0" {
		t.Fatalf("findings %+v", got)
	}
	if err := check(*got[0].Probe, references(), true); err != nil {
		t.Errorf("the probe does not load: %v", err)
	}
	// A release candidate comes after the previews of its version.
	up[dotnetSource] = []string{"10.0.13", "11.0.0-rc.1", "11.0.0-preview.7"}
	if got := scout(t, up, e); len(got) != 1 || got[0].Version != "11.0.0-rc.1" {
		t.Fatalf("findings %+v", got)
	}
	up["eol:dotnet"] = []string{"10!"}
	if got := scout(t, up, e); len(got) != 2 || got[1].Kind != "eol" || got[1].Version != "10.0" {
		t.Fatalf("findings %+v", got)
	}
}

// testdata/adoptium-available-releases.json is the real answer of
// 2026-11-11: 27 is the newest feature release, the tip 28 has early-access
// builds only.
func TestParseReleasesReadsAdoptium(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "adoptium-available-releases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var want []Release
	for _, v := range []string{"8", "11", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25", "26", "27"} {
		want = append(want, Release{Version: v})
	}
	want = append(want, Release{"28-ea", true})
	if got, err := parseReleases(adoptiumSource, body); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("releases %v %v", got, err)
	}
	// Once the tip is released, it is no pre-release.
	released := `{"available_releases":[27,28],"most_recent_feature_release":28,"tip_version":28}`
	if got, err := parseReleases(adoptiumSource, []byte(released)); err != nil || !reflect.DeepEqual(got, []Release{{"27", false}, {"28", false}}) {
		t.Errorf("released %v %v", got, err)
	}
}

func javaEntry(version, fixture string) Entry {
	return Entry{Stack: "java", Runtime: "java", Version: version, Fixture: fixture, Kinds: []string{"test"}}
}

// Only the line holding the newest version probes the next one, and
// endoflife.date names a Temurin release by its major.
func TestScoutProbesTheNextJavaFeatureRelease(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "adoptium-available-releases.json"))
	if err != nil {
		t.Fatal(err)
	}
	rels, err := parseReleases(adoptiumSource, body)
	if err != nil {
		t.Fatal(err)
	}
	up := calm()
	for _, r := range rels {
		up[adoptiumSource] = append(up[adoptiumSource], r.Version)
	}
	up["eol:java"] = []string{"8", "11", "17", "21", "25", "26!", "27"}
	entries := []Entry{javaEntry("8", "java-maven-junit5"), javaEntry("11", "java-maven-junit5"),
		javaEntry("17", "java-maven-junit6-17"), javaEntry("21", "java-maven-junit6"),
		javaEntry("25", "java-maven-junit6"), javaEntry("27", "java-maven-junit6"),
		javaEntry("21", "java-gradle-junit6")}
	got := scout(t, up, entries...)
	if len(got) != 1 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if f.Kind != "pre" || f.Line != "java-maven-junit6/java" || f.Version != "28-ea" ||
		f.Probe.Version != "28" || f.Probe.Pre != "28-ea" || f.Probe.Key() != "java/java-28-ea/java-maven-junit6" {
		t.Fatalf("finding %+v, probe %+v", f, f.Probe)
	}
	if err := check(*f.Probe, references(), true); err != nil {
		t.Errorf("the probe does not load: %v", err)
	}
	up["eol:java"][0] = "8!"
	if got := scout(t, up, entries...); len(got) != 2 || got[1].Kind != "eol" || got[1].Line != "java" || got[1].Version != "8" {
		t.Fatalf("findings %+v", got)
	}
}

// testdata/php-releases.json and php-release-candidates.json are php.net's
// real answers of 2026-11-11: 8.5.12 the newest release, 8.6.0 at its fifth
// candidate, 8.4.28 and 8.5.13 at their first, 8.2.27 and 8.3.31 disabled.
func phpAnswers(t *testing.T) (releases, candidates []byte) {
	t.Helper()
	releases, err := os.ReadFile(filepath.Join("testdata", "php-releases.json"))
	if err != nil {
		t.Fatal(err)
	}
	candidates, err = os.ReadFile(filepath.Join("testdata", "php-release-candidates.json"))
	if err != nil {
		t.Fatal(err)
	}
	return releases, candidates
}

func TestParseReleasesReadsPHP(t *testing.T) {
	releases, candidates := phpAnswers(t)
	if got, err := parseReleases(phpSource, releases); err != nil || !reflect.DeepEqual(got, []Release{{"8.5.12", false}}) {
		t.Errorf("releases %v %v", got, err)
	}
	want := []Release{{"8.4.28RC1", true}, {"8.5.13RC1", true}, {"8.6.0RC5", true}}
	if got, err := parseReleases(phpCandidatesSource, candidates); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("candidates %v %v", got, err)
	}
	for _, src := range []string{phpSource, phpCandidatesSource} {
		if _, err := parseReleases(src, []byte("<html>")); err == nil {
			t.Errorf("%s: junk read", src)
		}
	}
	if _, err := parseReleases(phpCandidatesSource, []byte(`{"8.6.0":["8.6.0RC5"]}`)); err == nil {
		t.Error("a branch that is no object read")
	}
}

// byURL serves one body per URL and fails every other request.
type byURL map[string]string

func (b byURL) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := b[req.URL.String()]
	if !ok {
		return nil, errors.New("no answer for " + req.URL.String())
	}
	return &http.Response{StatusCode: 200, Status: "200 OK", Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
}

// php.net lists its candidates apart from its releases; the runtime's
// releases are both answers, and either failing fails them.
func TestHTTPUpstreamAsksPHPTwice(t *testing.T) {
	releases, candidates := phpAnswers(t)
	answers := byURL{phpSource: string(releases), phpCandidatesSource: string(candidates)}
	h := HTTPUpstream{Client: &http.Client{Transport: answers}}
	got, err := h.Releases(phpSource)
	if err != nil || len(got) != 4 || got[0] != (Release{"8.5.12", false}) || got[3] != (Release{"8.6.0RC5", true}) {
		t.Fatalf("%v %v", got, err)
	}
	delete(answers, phpCandidatesSource)
	if _, err := h.Releases(phpSource); err == nil {
		t.Error("a failed candidate list read")
	}
	delete(answers, phpSource)
	if _, err := h.Releases(phpSource); err == nil {
		t.Error("a failed release list read")
	}
}

func phpEntry(version, fixture string) Entry {
	return Entry{Stack: "php", Runtime: "php", Version: version, Fixture: fixture, Kinds: []string{"test"}}
}

func held(e Entry, why string) Entry {
	e.Held = &why
	return e
}

// Each PHPUnit major has its own floor, so the PHP versions spread over
// three fixtures, and the lines of PHPUnit 11 and 12 are marked held: only
// php-phpunit13 probes the next minor, a release candidate of it as of a
// release; a patch candidate is none. Unmarked, the held lines report too.
func TestScoutProbesTheNextPHPMinor(t *testing.T) {
	releases, candidates := phpAnswers(t)
	h := HTTPUpstream{Client: &http.Client{Transport: byURL{phpSource: string(releases), phpCandidatesSource: string(candidates)}}}
	rels, err := h.Releases(phpSource)
	if err != nil {
		t.Fatal(err)
	}
	up := calm()
	for _, r := range rels {
		up[phpSource] = append(up[phpSource], r.Version)
	}
	up["eol:php"] = []string{"8.2", "8.3", "8.4", "8.5"}
	unmarked := []Entry{phpEntry("8.2", "php-phpunit11"), phpEntry("8.3", "php-phpunit12"),
		phpEntry("8.4", "php-phpunit13"), phpEntry("8.5", "php-phpunit13")}
	if got := scout(t, up, unmarked...); len(got) != 3 || got[0].Line != "php-phpunit11/php" || got[0].Version != "8.5" {
		t.Fatalf("unmarked findings %+v", got)
	}
	list, _ := Load()
	for _, e := range list {
		if marked := e.Held != nil; marked != (e.Fixture == "php-phpunit11" || e.Fixture == "php-phpunit12") {
			t.Errorf("%s: held %v", e.Key(), marked)
		}
	}
	entries := slices.Clone(unmarked)
	entries[0] = held(entries[0], "PHPUnit 11 runs the oldest PHP")
	entries[1] = held(entries[1], "PHPUnit 12 runs the oldest PHP but one")
	got := scout(t, up, entries...)
	if len(got) != 1 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if f.Kind != "pre" || f.Line != "php-phpunit13/php" || f.Version != "8.6.0RC5" ||
		f.Probe.Version != "8.6" || f.Probe.Pre != "8.6.0RC5" || f.Probe.Key() != "php/php-8.6.0RC5/php-phpunit13" {
		t.Fatalf("finding %+v, probe %+v", f, f.Probe)
	}
	if err := check(*f.Probe, references(), true); err != nil {
		t.Errorf("the probe does not load: %v", err)
	}
	up[phpSource] = append(up[phpSource], "8.6.0")
	if got := scout(t, up, entries...); len(got) != 1 || got[0].Kind != "new" || got[0].Line != "php-phpunit13/php" || got[0].Version != "8.6" {
		t.Fatalf("findings %+v", got)
	}
}

// A line below the newest of its runtime without the mark has simply not
// moved up yet: it keeps reporting until someone acts.
func TestScoutAnUnmarkedLaggingLineStillReports(t *testing.T) {
	up := calm()
	up[godotSource] = []string{"4.8", "4.7", "3.6.2"}
	up["eol:godot"] = append(up["eol:godot"], "4.8")
	gut := gdunit("4.7")
	gut.Fixture = "godot4-gut"
	got := scout(t, up, gdunit("4.8"), gut)
	if len(got) != 1 || got[0].Line != "godot4-gut/godot" || got[0].Version != "4.8" {
		t.Fatalf("findings %+v", got)
	}
	// The mark travels into the block of a probe.
	e := held(phpEntry("8.2", "php-phpunit11"), "PHPUnit 11")
	if s := entryTOML(e); !strings.Contains(s, "held = \"PHPUnit 11\"\n") {
		t.Errorf("toml\n%s", s)
	}
}

// testdata/node-releases.json is trimmed from nodejs.org's dist index of
// 2026-11-12: 27 at its first alpha, 26.13.1 the newest release.
func nodeReleases(t *testing.T) []Release {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "node-releases.json"))
	if err != nil {
		t.Fatal(err)
	}
	rels, err := parseReleases(nodeSource, body)
	if err != nil {
		t.Fatal(err)
	}
	return rels
}

func TestParseReleasesReadsNode(t *testing.T) {
	want := []Release{{"27.0.0-alpha.0.0.0", true}, {"26.13.1", false}, {"26.13.0", false}, {"25.9.0", false},
		{"24.22.3", false}, {"23.11.1", false}, {"22.23.5", false}}
	if got := nodeReleases(t); !reflect.DeepEqual(got, want) {
		t.Errorf("releases %v", got)
	}
	if _, err := parseReleases(nodeSource, []byte("<html>")); err == nil {
		t.Error("junk read")
	}
}

func nodeEntry(version, fixture string) Entry {
	return Entry{Stack: "typescript", Runtime: "node", Version: version, Fixture: fixture, Kinds: []string{"test"}}
}

// The entries name a Node line by its major, so only the top line probes,
// the next major's alpha; a candidate of a new minor of a listed line is no
// version of the list. endoflife.date names a Node line by its major.
func TestScoutProbesTheNextNodeLine(t *testing.T) {
	up := calm()
	for _, r := range nodeReleases(t) {
		up[nodeSource] = append(up[nodeSource], r.Version)
	}
	up["eol:node"] = []string{"22", "24", "26"}
	entries := []Entry{nodeEntry("22", "ts-vitest-eslint"), nodeEntry("24", "ts-vitest-eslint"), nodeEntry("26", "ts-vitest-eslint")}
	got := scout(t, up, entries...)
	if len(got) != 1 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if f.Kind != "pre" || f.Line != "ts-vitest-eslint/node" || f.Version != "27.0.0-alpha.0.0.0" ||
		f.Probe.Version != "27" || f.Probe.Pre != "27.0.0-alpha.0.0.0" || f.Probe.Key() != "typescript/node-27.0.0-alpha.0.0.0/ts-vitest-eslint" {
		t.Fatalf("finding %+v, probe %+v", f, f.Probe)
	}
	if err := check(*f.Probe, references(), true); err != nil {
		t.Errorf("the probe does not load: %v", err)
	}
	// A later alpha wins by its number, wherever the index lists it.
	up[nodeSource] = append(up[nodeSource], "26.4.0-rc.0", "27.0.0-alpha.1.0.0")
	if got := scout(t, up, entries...); len(got) != 1 || got[0].Version != "27.0.0-alpha.1.0.0" {
		t.Fatalf("findings %+v", got)
	}
	// Without the next major's alpha, the minor's candidate gives nothing.
	up[nodeSource] = []string{"26.13.1", "26.4.0-rc.0", "24.22.3", "22.23.5"}
	if got := scout(t, up, entries...); len(got) != 0 {
		t.Fatalf("findings %+v", got)
	}
	up[nodeSource] = append(up[nodeSource], "27.0.0")
	up["eol:node"][0] = "22!"
	got = scout(t, up, entries...)
	if len(got) != 2 || got[0].Kind != "new" || got[0].Version != "27" || got[1].Kind != "eol" || got[1].Version != "22" {
		t.Fatalf("findings %+v", got)
	}
}

// A fixture two stacks share is a line per stack: each moves on by itself,
// under a title of its own, and is done only when its own stack holds the
// version.
func TestScoutKeepsTheStacksOfASharedFixtureApart(t *testing.T) {
	web := func(stack, version string) Entry {
		return Entry{Stack: stack, Runtime: "node", Version: version, Fixture: "web-site", Kinds: []string{"lint"}}
	}
	up := calm()
	up[nodeSource] = []string{"27.0.0", "26.13.1"}
	up["eol:node"] = []string{"26", "27"}
	got := scout(t, up, web("html", "26"), web("css", "26"))
	if len(got) != 2 || got[0].Probe.Key() != "html/node-27/web-site" || got[1].Probe.Key() != "css/node-27/web-site" ||
		got[0].Title != "compat: web-site@html/node 27 is out" || got[1].Title != "compat: web-site@css/node 27 is out" {
		t.Fatalf("findings %+v", got)
	}
	// css moved on; html still waits.
	got = scout(t, up, web("html", "26"), web("css", "26"), web("css", "27"))
	if len(got) != 1 || got[0].Probe.Key() != "html/node-27/web-site" {
		t.Fatalf("findings %+v", got)
	}
	list := []Entry{web("html", "26"), web("css", "27")}
	if Resolved(list, got[0].Title) || !Resolved(list, "compat: web-site@css/node 27 is out") {
		t.Error("a stack's line resolves by another stack's entry")
	}
}

// The two web-site entries of Node 26 give one probe each of the next
// alpha, so each runs the break of its own stack.
func TestScoutProbesWebSiteOncePerStack(t *testing.T) {
	list, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var entries []Entry
	up := calm()
	for _, e := range list {
		if e.Runtime == "node" {
			entries = append(entries, e)
			for name, version := range e.Packages {
				up[npmRegistry+name] = []string{version}
			}
		}
	}
	up[nodeSource] = []string{"27.0.0-alpha.0.1.0", "26.13.1", "24.22.3", "22.23.5"}
	up["eol:node"] = []string{"22", "24", "26"}
	var web []Finding
	for _, f := range scout(t, up, entries...) {
		if f.Kind == "pre" && f.Probe.Fixture == "web-site" {
			web = append(web, f)
		}
	}
	if len(web) != 2 || web[0].Probe.Key() != "html/node-27.0.0-alpha.0.1.0/web-site" || web[1].Probe.Key() != "css/node-27.0.0-alpha.0.1.0/web-site" {
		t.Fatalf("findings %+v", web)
	}
}

func cppEntry(version, fixture string, kinds ...string) Entry {
	return Entry{Stack: "cpp", Runtime: "cpp", Version: version, Fixture: fixture, Kinds: kinds}
}

// C++ has no machine-readable source of its standards: the real upstream
// answers them from code, with the next standard as a pre-release, and the
// scout asks no one about end of support. The transport fails every request,
// so neither question may leave the process.
func TestScoutProbesTheNextCppStandard(t *testing.T) {
	up := HTTPUpstream{Client: &http.Client{Transport: &roundTrip{err: errors.New("no network")}}}
	got, err := Scout([]Entry{
		cppEntry("17", "cpp-cmake-gtest", "test"), cppEntry("20", "cpp-cmake-gtest", "test"),
		cppEntry("23", "cpp-cmake-gtest", "test"), cppEntry("23", "cpp-syntax-23", "graph"),
		cppEntry("17", "godot4-cpp", "graph"),
	}, up)
	if err != nil || len(got) != 1 {
		t.Fatalf("findings %+v %v", got, err)
	}
	f := got[0]
	if f.Kind != "pre" || f.Line != "cpp-cmake-gtest/cpp" || f.Version != "26-draft" || f.TOML != "" ||
		f.Probe.Version != "26" || f.Probe.Pre != "26-draft" || f.Probe.Key() != "cpp/cpp-26-draft/cpp-cmake-gtest" {
		t.Fatalf("finding %+v, probe %+v", f, f.Probe)
	}
	if err := check(*f.Probe, references(), true); err != nil {
		t.Errorf("the probe does not load: %v", err)
	}
	// The issue closes once the draft leaves the source.
	if Superseded(f.Title, got) || !Superseded(f.Title, nil) {
		t.Errorf("superseded wrong for %q", f.Title)
	}
	// Once 26 is listed, nothing is newer.
	if got, err := Scout([]Entry{cppEntry("26", "cpp-cmake-gtest", "test")}, up); err != nil || len(got) != 0 {
		t.Errorf("findings %+v %v", got, err)
	}
}

// Bash's releases are the archives of an index page. Its pre-releases come
// without a number but for the candidates, an archive with patches applied
// is no version of its own, and nobody is asked about end of support.
func TestScoutProbesTheNextBash(t *testing.T) {
	page := func(names ...string) HTTPUpstream {
		body := ""
		for _, n := range names {
			body += `<a href="` + n + `">` + n + "</a>\n"
		}
		return HTTPUpstream{Client: &http.Client{Transport: &roundTrip{status: 200, body: body}}}
	}
	entry := func(fixture string, kinds ...string) Entry {
		return Entry{Stack: "shell", Runtime: "bash", Version: "5.3", Fixture: fixture, Kinds: kinds}
	}
	entries := []Entry{entry("shell-bats", "lint", "test"), entry("bash-syntax-5.3", "graph")}
	base := []string{"bash-2.05b.tar.gz", "bash-5.2.37.tar.gz", "bash-5.3-alpha.tar.gz", "bash-5.3-rc2.tar.gz", "bash-5.3.tar.gz",
		"bash-5.3.tar.gz.sig", "bash-doc-3.2.tar.gz", "bash-5.3-patches/"}
	if got, err := Scout(entries, page(base...)); err != nil || len(got) != 0 {
		t.Fatalf("findings %+v %v", got, err)
	}
	for _, c := range []struct {
		names         []string
		kind, version string
	}{
		{[]string{"bash-5.4-alpha.tar.gz"}, "pre", "5.4-alpha"},
		{[]string{"bash-5.4-beta.tar.gz", "bash-5.4-alpha.tar.gz"}, "pre", "5.4-beta"},
		{[]string{"bash-5.4-beta.tar.gz", "bash-5.4-rc1.tar.gz"}, "pre", "5.4-rc1"},
		{[]string{"bash-5.4-rc1.tar.gz", "bash-5.4.tar.gz"}, "new", "5.4"},
	} {
		got, err := Scout(entries, page(append(slices.Clone(base), c.names...)...))
		if err != nil || len(got) != 1 {
			t.Fatalf("%v: findings %+v %v", c.names, got, err)
		}
		f := got[0]
		if f.Kind != c.kind || f.Version != c.version || f.Line != "shell-bats/bash" || f.Probe.Key() != "shell/bash-"+c.version+"/shell-bats" {
			t.Errorf("%v: %+v, probe %+v", c.names, f, f.Probe)
		}
		if err := check(*f.Probe, references(), true); err != nil {
			t.Errorf("the probe does not load: %v", err)
		}
	}
	if _, err := Scout(entries, page()); err == nil {
		t.Error("an empty page passed for one without news")
	}
}

// A pre-release names its own version: a probe of 26 does not pass as one
// of 23.
func TestAPreReleaseMustNameItsVersion(t *testing.T) {
	e := cppEntry("23", "cpp-cmake-gtest", "test")
	e.Pre = "26-draft"
	if err := check(e, references(), true); err == nil || !strings.Contains(err.Error(), `pre "26-draft" is no pre-release of 23`) {
		t.Errorf("err %v", err)
	}
}

// roundTrip serves canned answers and keeps the last request.
type roundTrip struct {
	status int
	body   string
	seen   *http.Request
	err    error
}

func (r *roundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	r.seen = req
	if r.err != nil {
		return nil, r.err
	}
	return &http.Response{StatusCode: r.status, Status: strconv.Itoa(r.status) + " status", Body: io.NopCloser(strings.NewReader(r.body)), Header: http.Header{}}, nil
}

func TestHTTPUpstream(t *testing.T) {
	rt := &roundTrip{status: 200, body: `[{"tag_name":"4.8-stable"}]`}
	h := HTTPUpstream{Client: &http.Client{Transport: rt}, Token: "tok"}
	got, err := h.Releases(godotSource)
	if err != nil || !reflect.DeepEqual(got, []Release{{"4.8", false}}) {
		t.Fatalf("%v %v", got, err)
	}
	if rt.seen.Header.Get("Authorization") != "Bearer tok" {
		t.Errorf("GitHub request carries %q", rt.seen.Header.Get("Authorization"))
	}
	rt.body = `{"releases":{}}`
	if _, err := h.Releases("https://pypi.org/pypi/ruff/json"); err != nil || rt.seen.Header.Get("Authorization") != "" {
		t.Errorf("pypi: %v, auth %q", err, rt.seen.Header.Get("Authorization"))
	}
	rt.status = 503
	if _, err := h.Releases(godotSource); err == nil || !strings.Contains(err.Error(), "503") {
		t.Errorf("status: %v", err)
	}
	rt.status, rt.body = 200, "junk"
	if _, err := h.Releases(godotSource); err == nil || !strings.Contains(err.Error(), "unreadable") {
		t.Errorf("junk: %v", err)
	}
	rt.err = errors.New("offline")
	if _, err := h.Releases(godotSource); err == nil {
		t.Error("transport error read")
	}
	if _, err := h.Releases("://bad"); err == nil {
		t.Error("bad url read")
	}
	// The zero value uses the default client; only the failure path runs here.
	if _, err := (HTTPUpstream{}).Releases("http://127.0.0.1:1/"); err == nil {
		t.Error("closed port read")
	}
	rt.err, rt.status = nil, 200
	rt.body = ""
	if _, err := (HTTPUpstream{Client: &http.Client{Transport: errBody{}}}).Releases(goSource); err == nil {
		t.Error("broken body read")
	}
}

type errBody struct{}

func (errBody) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(iotestErr{})}, nil
}

type iotestErr struct{}

func (iotestErr) Read([]byte) (int, error) { return 0, errors.New("reset") }

func TestSourceOf(t *testing.T) {
	if _, err := sourceOf("runtime", "ruby"); err == nil {
		t.Error("unknown runtime has a source")
	}
	if _, err := sourceOf("addon", "Mystery"); err == nil {
		t.Error("unknown addon has a source")
	}
	if s, err := sourceOf("tool", "ruff"); err != nil || s != "https://pypi.org/pypi/ruff/json" {
		t.Errorf("tool %q %v", s, err)
	}
}

func TestLoadEntryAndProbes(t *testing.T) {
	dir := t.TempDir()
	good := `{"stack":"go","runtime":"go","version":"1.28","fixture":"go-module","kinds":["lint"]}`
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	e, err := LoadEntry(write("e.json", good))
	if err != nil || e.Key() != "go/go-1.28/go-module" {
		t.Fatalf("%+v %v", e, err)
	}
	es, err := LoadProbes(write("p.json", "["+good+"]"))
	if err != nil || len(es) != 1 {
		t.Fatalf("%+v %v", es, err)
	}
	for name, body := range map[string]string{
		"nofixture.json": `{"stack":"go","runtime":"go","version":"1.28","fixture":"nope","kinds":["lint"]}`,
		"unknown.json":   `{"stack":"go","bogus":1}`,
		"junk.json":      `nonsense`,
	} {
		p := write(name, body)
		if _, err := LoadEntry(p); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: entry %v", name, err)
		}
		if _, err := LoadProbes(write("l"+name, "["+body+"]")); err == nil {
			t.Errorf("%s: probes read", name)
		}
	}
	if _, err := LoadEntry(filepath.Join(dir, "missing.json")); err == nil {
		t.Error("missing file read")
	}
}

func TestProbeMatrix(t *testing.T) {
	e := Entry{Stack: "go", Runtime: "go", Version: "1.28", Fixture: "go-module", Kinds: []string{"lint"}}
	jobs := ProbeMatrix([]Entry{e})
	if len(jobs) != 2 || jobs[0].OS != "linux" || jobs[1].OS != "windows" || jobs[0].Entry != e.Key() ||
		jobs[0].Probe != `{"stack":"go","runtime":"go","version":"1.28","fixture":"go-module","kinds":["lint"]}` {
		t.Fatalf("%+v", jobs)
	}
	if got := ProbeMatrix(nil); got == nil || len(got) != 0 {
		t.Errorf("empty = %v", got)
	}
}

func TestRunWithEntryRunsProbe(t *testing.T) {
	e := Entry{Stack: "go", Runtime: "go", Version: "9.9", Fixture: "go-module", Kinds: []string{"lint"}}
	rep, err := Run(RunOptions{Entry: &e, Work: t.TempDir(),
		Check: func(string, []string) ([]LaneResult, error) {
			return []LaneResult{{Lane: "lint/go", State: "ok"}}, nil
		}})
	if err != nil || rep.Entry != e.Key() {
		t.Fatalf("%+v %v", rep, err)
	}
}

// The body is trimmed from the real answer of endoflife.date on 2026-11-08.
func TestHTTPUpstreamEOL(t *testing.T) {
	rt := &roundTrip{status: 200, body: `{"schema_version":"1.2.1","result":{"name":"python","releases":[{"name":"3.11","isEol":false,"eolFrom":"2027-10-31"},{"name":"3.10","isEol":true,"isMaintained":false}]}}`}
	h := HTTPUpstream{Client: &http.Client{Transport: rt}, Token: "tok"}
	got, err := h.EOL("python")
	if err != nil || !reflect.DeepEqual(got, map[string]bool{"3.11": false, "3.10": true}) {
		t.Fatalf("%v %v", got, err)
	}
	if rt.seen.URL.String() != "https://endoflife.date/api/v1/products/python" || rt.seen.Header.Get("Authorization") != "" {
		t.Errorf("asked %s with auth %q", rt.seen.URL, rt.seen.Header.Get("Authorization"))
	}
	// Java runs on Temurin, whose support endoflife.date tracks.
	if _, err := h.EOL("java"); err != nil || rt.seen.URL.String() != "https://endoflife.date/api/v1/products/eclipse-temurin" {
		t.Errorf("java asked %s: %v", rt.seen.URL, err)
	}
	if _, err := h.EOL("node"); err != nil || rt.seen.URL.String() != "https://endoflife.date/api/v1/products/nodejs" {
		t.Errorf("node asked %s: %v", rt.seen.URL, err)
	}
	rt.status = 404
	if _, err := h.EOL("nope"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("status: %v", err)
	}
	rt.status, rt.body = 200, "junk"
	if _, err := h.EOL("python"); err == nil || !strings.Contains(err.Error(), "unreadable") {
		t.Errorf("junk: %v", err)
	}
}

// testdata/rust-channel-stable.toml and rust-channel-beta.toml are the head
// of the channel manifests static.rust-lang.org served on 2026-11-14, cut
// after the first target of pkg.cargo and pkg.rust: 1.100.0 the stable
// release, 1.101.0-beta.2 the beta. pkg.cargo comes first and carries its
// own version (0.101.0), which must not be mistaken for the compiler's.
func rustChannel(t *testing.T, channel string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "rust-channel-"+channel+".toml"))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestParseReleasesReadsTheRustChannels(t *testing.T) {
	if got, err := parseReleases(rustSource, rustChannel(t, "stable")); err != nil || !reflect.DeepEqual(got, []Release{{"1.100.0", false}}) {
		t.Errorf("stable %v %v", got, err)
	}
	if got, err := parseReleases(rustBetaSource, rustChannel(t, "beta")); err != nil || !reflect.DeepEqual(got, []Release{{"1.101.0-beta.2", true}}) {
		t.Errorf("beta %v %v", got, err)
	}
	for name, body := range map[string]string{
		"junk":             "<html>",
		"no compiler":      "[pkg.cargo]\nversion = \"0.101.0 (3acc79c0c 2026-11-05)\"\n",
		"an empty version": "[pkg.rust]\nversion = \"\"\n",
		"a blank version":  "[pkg.rust]\nversion = \"  \"\n",
	} {
		if got, err := parseReleases(rustSource, []byte(body)); err == nil {
			t.Errorf("%s: read %v", name, got)
		}
	}
}

// The stable manifest names the stable release, the beta manifest the
// pre-release; the runtime's releases are both, and either failing fails them.
func TestHTTPUpstreamAsksRustTwice(t *testing.T) {
	answers := byURL{rustSource: string(rustChannel(t, "stable")), rustBetaSource: string(rustChannel(t, "beta"))}
	h := HTTPUpstream{Client: &http.Client{Transport: answers}}
	got, err := h.Releases(rustSource)
	if err != nil || !reflect.DeepEqual(got, []Release{{"1.100.0", false}, {"1.101.0-beta.2", true}}) {
		t.Fatalf("%v %v", got, err)
	}
	delete(answers, rustBetaSource)
	if _, err := h.Releases(rustSource); err == nil {
		t.Error("a failed beta read")
	}
	delete(answers, rustSource)
	if _, err := h.Releases(rustSource); err == nil {
		t.Error("a failed stable read")
	}
}

// rustList is the Rust entries of the list: the toolchain's own fixture and
// the three that only prove the graph.
func rustList(t *testing.T) []Entry {
	t.Helper()
	list, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var out []Entry
	for _, e := range list {
		if e.Runtime == "rust" {
			out = append(out, e)
		}
	}
	if len(out) != 4 {
		t.Fatalf("rust entries %+v", out)
	}
	return out
}

// Every Rust entry holds the same version, so a new stable moves all four:
// the probe is the entry that runs the toolchain (the others only read
// syntax), the TOML a block for each.
func TestScoutMovesEveryRustEntryTogether(t *testing.T) {
	up := calm()
	up[rustSource] = []string{"1.101.0"}
	up["eol:rust"] = []string{"1.99", "1.98!"}
	got := scout(t, up, rustList(t)...)
	if len(got) != 1 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if f.Kind != "new" || f.Line != "rust-cargo/rust" || f.Version != "1.101" || f.Title != "compat: rust-cargo/rust 1.101 is out" ||
		f.Probe.Key() != "rust/rust-1.101/rust-cargo" {
		t.Fatalf("finding %+v, probe %+v", f, f.Probe)
	}
	moved, err := parse([]byte(f.TOML), "toml")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []string
	for _, e := range moved {
		if e.Version != "1.101" || e.Runtime != "rust" {
			t.Errorf("moved %+v", e)
		}
		fixtures = append(fixtures, e.Fixture)
	}
	want := []string{"rust-cargo", "rust-syntax-2021", "rust-syntax-2024", "godot4-rust"}
	if !slices.Equal(fixtures, want) {
		t.Errorf("moved fixtures %v, want %v", fixtures, want)
	}
	if !Resolved(moved, f.Title) || Resolved(rustList(t), f.Title) {
		t.Error("resolved wrong")
	}
}

// Another stack's syntax entries stay at their version when its line moves.
func TestScoutLeavesTheSyntaxEntriesOfOtherStacksBehind(t *testing.T) {
	up := calm()
	up[cppSource] = []string{"17", "20", "23", "26"}
	up["eol:cpp"] = nil
	got := scout(t, up, cppEntry("23", "cpp-cmake-gtest", "test"), cppEntry("23", "cpp-syntax-23", "graph"))
	if len(got) != 1 || got[0].Kind != "new" || strings.Count(got[0].TOML, "[[entry]]") != 1 {
		t.Fatalf("findings %+v", got)
	}
}

// sqlfluff publishes no end of support, so the scout asks for none: a fake
// without an answer for it would fail the run.
func TestScoutFollowsSqlfluff(t *testing.T) {
	e := Entry{Stack: "sql", Runtime: "sqlfluff", Version: "4.6", Fixture: "sql-dialects", Kinds: []string{"lint", "graph"}}
	for _, c := range []struct {
		releases  []string
		kind, key string
	}{
		{[]string{"4.5.0", "4.6.1"}, "", ""},
		{[]string{"4.6.1", "4.7.0"}, "new", "sql/sqlfluff-4.7/sql-dialects"},
		{[]string{"4.6.1", "5.0.0a1"}, "pre", "sql/sqlfluff-5.0.0a1/sql-dialects"},
	} {
		up := calm()
		up[runtimeSources["sqlfluff"]] = c.releases
		got := scout(t, up, e)
		if c.kind == "" {
			if len(got) != 0 {
				t.Errorf("%v: findings %+v", c.releases, got)
			}
			continue
		}
		if len(got) != 1 || got[0].Kind != c.kind || got[0].Probe.Key() != c.key {
			t.Fatalf("%v: findings %+v", c.releases, got)
		}
		if err := check(*got[0].Probe, references(), true); err != nil {
			t.Errorf("the probe does not load: %v", err)
		}
	}
}

func TestScoutFindsTheRustBeta(t *testing.T) {
	up := calm()
	up[rustSource] = []string{"1.100.0", "1.101.0-beta.2"}
	up["eol:rust"] = []string{"1.99", "1.98!"}
	got := scout(t, up, rustList(t)...)
	if len(got) != 1 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if f.Kind != "pre" || f.Version != "1.101.0-beta.2" || f.TOML != "" || f.Probe.Key() != "rust/rust-1.101.0-beta.2/rust-cargo" {
		t.Fatalf("finding %+v, probe %+v", f, f.Probe)
	}
	if err := check(*f.Probe, references(), true); err != nil {
		t.Errorf("the probe does not load: %v", err)
	}
}

// endoflife.date lags a release or two behind the toolchain (it lacked 1.100
// on 2026-11-14): a version newer than every cycle it knows is not past
// end of support, and not an error. One it should know, because a newer
// cycle exists, still is, and so is an answer without any cycle.
func TestScoutSkipsRustVersionsTheEOLSourceDoesNotKnowYet(t *testing.T) {
	up := calm()
	up[rustSource] = []string{"1.100.0"}
	up["eol:rust"] = []string{"1.99", "1.98!", "1.97!"}
	entries := rustList(t)
	if got := scout(t, up, entries...); len(got) != 0 {
		t.Fatalf("findings %+v", got)
	}
	old := slices.Clone(entries)
	old[0].Version = "1.98"
	if got := scout(t, up, old...); len(got) != 2 || got[1].Kind != "eol" || got[1].Line != "rust" || got[1].Version != "1.98" {
		t.Errorf("an old version: %+v", got)
	}
	up["eol:rust"] = []string{"1.99", "1.97!"}
	if _, err := Scout(old, up); err == nil || !strings.Contains(err.Error(), "rust 1.98") {
		t.Errorf("a gap below the newest cycle: %v", err)
	}
	up["eol:rust"] = nil
	if _, err := Scout(entries, up); err == nil || !strings.Contains(err.Error(), "rust 1.100") {
		t.Errorf("no cycle at all: %v", err)
	}
	// Only Rust gets the leniency.
	up = calm()
	up["eol:python"] = []string{"3.11", "3.14"}
	if _, err := Scout([]Entry{py("3.15")}, up); err == nil {
		t.Error("python 3.15 beyond the newest cycle passed")
	}
}

// testdata/crates-godot.json is the answer of crates.io for the godot crate
// on 2026-11-14 (0.5.5 the newest of 27 versions, 0.1.0 yanked), cut to the
// fields the scout reads.
func godotCrateAnswer(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "crates-godot.json"))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestSourceOfACrateIsCratesIO(t *testing.T) {
	if s, err := sourceOf("crate", "godot"); err != nil || s != "https://crates.io/api/v1/crates/godot" {
		t.Errorf("crate %q %v", s, err)
	}
}

func TestParseReleasesReadsACrate(t *testing.T) {
	got, err := parseReleases("https://crates.io/api/v1/crates/godot", godotCrateAnswer(t))
	if err != nil || len(got) != 26 || got[0] != (Release{"0.5.5", false}) || slices.Contains(got, Release{"0.1.0", false}) {
		t.Fatalf("%d releases, first %v, %v", len(got), got[:1], err)
	}
	pre, err := parseReleases("https://crates.io/api/v1/crates/x", []byte(`{"versions":[{"num":"0.7.0-rc.1","yanked":false}]}`))
	if err != nil || !reflect.DeepEqual(pre, []Release{{"0.7.0-rc.1", true}}) {
		t.Errorf("a pre-release %v %v", pre, err)
	}
	if _, err := parseReleases("https://crates.io/api/v1/crates/godot", []byte("<html>")); err == nil {
		t.Error("junk read")
	}
}

// crates.io turns away a client without a User-Agent; it is a generic name.
func TestHTTPUpstreamIntroducesItself(t *testing.T) {
	rt := &roundTrip{status: 200, body: `{"versions":[]}`}
	if _, err := (HTTPUpstream{Client: &http.Client{Transport: rt}}).Releases("https://crates.io/api/v1/crates/godot"); err != nil {
		t.Fatal(err)
	}
	if ua := rt.seen.Header.Get("User-Agent"); ua != "loomux-compat-scout" {
		t.Errorf("User-Agent %q", ua)
	}
}

func godotCrateEntry(t *testing.T) Entry {
	t.Helper()
	list, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range list {
		if e.Stack == "gdscript" && e.Fixture == "godot4-rust" {
			return e
		}
	}
	t.Fatal("no gdscript godot4-rust entry")
	return Entry{}
}

// The crate of the godot4-rust fixture follows crates.io: a new minor of 0.x
// is the next line, a patch release and a pre-release are not. The entry
// that holds it also holds Godot 4.7, whose line is a finding of its own
// kind: the two never answer for one another.
func TestScoutFollowsTheGodotCrate(t *testing.T) {
	e := godotCrateEntry(t)
	// The fixture runs on two stacks, so its lines name theirs.
	entries := []Entry{e, rustList(t)[3]}
	up := calm()
	up["eol:rust"] = []string{"1.99", "1.98!"}
	up[sourceOfMust(t, "crate", "godot")] = []string{"0.6.0", "0.5.6", "0.5.5", "0.7.0-rc.1"}
	up["https://api.github.com/repos/godot-gdunit-labs/gdUnit4/releases?per_page=100"] = []string{"6.2.2"}
	got := scout(t, up, entries...)
	if len(got) != 1 {
		t.Fatalf("findings %+v", got)
	}
	f := got[0]
	if err := check(*f.Probe, references(), true); err != nil {
		t.Errorf("the probe does not load: %v", err)
	}
	if f.Kind != "new" || f.Line != "godot4-rust@gdscript/crate:godot" || f.Version != "0.6" || f.Title != "compat: godot4-rust@gdscript/crate:godot 0.6 is out" ||
		f.Probe.Crates["godot"] != "0.6.0" || e.Crates["godot"] != "0.5.5" || !strings.Contains(f.TOML, `crates = { godot = "0.6.0" }`) {
		t.Fatalf("finding %+v, probe %+v", f, f.Probe)
	}
	moved, err := parse([]byte(f.TOML), "toml")
	if err != nil || len(moved) != 1 || moved[0].Crates["godot"] != "0.6.0" {
		t.Fatalf("the TOML does not load: %v %+v", err, moved)
	}
	if !Resolved(moved, f.Title) || Resolved([]Entry{e}, f.Title) {
		t.Error("resolved wrong: the engine's 4.7 must not answer for crate 0.6")
	}
	if got := scout(t, calmWithCrate(t), entries...); len(got) != 0 {
		t.Errorf("nothing newer: %+v", got)
	}
}

func packageEntry(version string, packages map[string]string) Entry {
	return Entry{Stack: "typescript", Runtime: "node", Version: version, Fixture: "ts-vitest-eslint", Kinds: []string{"test"}, Packages: packages}
}

// calmNode is an upstream that holds nothing newer than Node 26, beside the
// releases of the packages "ui" and "@scope/kit".
func calmNode(ui, kit []string) fakeUp {
	return fakeUp{nodeSource: {"26.1.0"}, "eol:node": {"24", "26"},
		"https://registry.npmjs.org/ui": ui, "https://registry.npmjs.org/@scope/kit": kit}
}

// An npm package an entry names follows the registry: a new minor or major
// is the next line, a patch is not, and the newest Node line probes it.
func TestScoutFollowsAPackage(t *testing.T) {
	pins := map[string]string{"ui": "3.5.48", "@scope/kit": "1.2.3"}
	entries := []Entry{packageEntry("24", pins), packageEntry("26", pins)}
	if got := scout(t, calmNode([]string{"3.5.49", "3.5.50-beta.1", "2.9.0"}, []string{"1.2.9"}), entries...); len(got) != 0 {
		t.Errorf("nothing newer: %+v", got)
	}
	got := scout(t, calmNode([]string{"3.5.48", "3.6.1", "3.7.0-beta.1"}, []string{"2.0.0", "1.3.0"}), entries...)
	if len(got) != 2 {
		t.Fatalf("findings %+v", got)
	}
	for i, want := range []struct{ line, version, name, pin, toml string }{
		{"ts-vitest-eslint/package:@scope/kit", "2.0", "@scope/kit", "2.0.0", `packages = { "@scope/kit" = "2.0.0", "ui" = "3.5.48" }`},
		{"ts-vitest-eslint/package:ui", "3.6", "ui", "3.6.1", `packages = { "@scope/kit" = "1.2.3", "ui" = "3.6.1" }`},
	} {
		f := got[i]
		if f.Kind != "new" || f.Line != want.line || f.Version != want.version || f.Probe.Version != "26" || f.Probe.Packages[want.name] != want.pin || !strings.Contains(f.TOML, want.toml) {
			t.Errorf("finding %+v, probe %+v", f, f.Probe)
		}
		moved, err := parse([]byte(f.TOML), "toml")
		if err != nil || moved[0].Packages[want.name] != want.pin {
			t.Fatalf("the TOML does not load: %v %+v", err, moved)
		}
		if !Resolved(moved, f.Title) || Resolved(entries, f.Title) {
			t.Errorf("%s resolved wrong", f.Title)
		}
	}
	if pins["ui"] != "3.5.48" {
		t.Error("a probe changed the list")
	}
}

// Without a stable release the newest pre-release of a package's next
// version is a finding; its probe holds it and runs on a released Node.
func TestScoutFindsThePreReleaseOfAPackage(t *testing.T) {
	entries := []Entry{packageEntry("26", map[string]string{"ui": "3.5.48"})}
	for want, releases := range map[string][]string{
		"3.6.0-rc.20":  {"3.5.48", "3.6.0-rc.20", "3.6.0-rc.9", "3.6.0-beta.21", "3.5.49-rc.30", "3.6.0-canary.1"},
		"4.0.0-beta.1": {"3.5.48", "4.0.0-alpha.7", "4.0.0-beta.1", "3.6.0-rc.1"},
		"4.0.0-next.2": {"3.5.48", "4.0.0-next.2", "4.0.0-next.1"},
	} {
		got := scout(t, calmNode(releases, nil), entries...)
		if len(got) != 1 {
			t.Fatalf("%s: findings %+v", want, got)
		}
		f := got[0]
		if f.Kind != "pre" || f.Version != want || f.TOML != "" || f.Title != "compat: ts-vitest-eslint/package:ui "+want+" is out" ||
			f.Probe.Packages["ui"] != want || f.Probe.Version != "26" || f.Probe.Pre != "" {
			t.Errorf("finding %+v, probe %+v", f, f.Probe)
		}
		if err := check(*f.Probe, references(), true); err != nil {
			t.Errorf("the probe does not load: %v", err)
		}
		if Superseded(f.Title, got) || !Superseded(f.Title, nil) {
			t.Errorf("%s superseded wrong", f.Title)
		}
	}
	if entries[0].Packages["ui"] != "3.5.48" {
		t.Error("a probe changed the list")
	}
}

func TestParseReleasesReadsThePackageRegistry(t *testing.T) {
	const source = "https://registry.npmjs.org/ui"
	got, err := parseReleases(source, []byte(`{"versions":{"3.6.0-rc.1":{},"3.5.1":{"deprecated":""},"3.5.0":{"deprecated":"broken"},"3.4.0":{"deprecated":false}}}`))
	if want := []Release{{"3.4.0", false}, {"3.5.1", false}, {"3.6.0-rc.1", true}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v %v, want %v", got, err, want)
	}
	if _, err := parseReleases(source, []byte("<html>")); err == nil {
		t.Error("junk read")
	}
}

func calmWithCrate(t *testing.T) fakeUp {
	up := calm()
	up["eol:rust"] = []string{"1.99", "1.98!"}
	up[sourceOfMust(t, "crate", "godot")] = []string{"0.5.6", "0.5.5"}
	up["https://api.github.com/repos/godot-gdunit-labs/gdUnit4/releases?per_page=100"] = []string{"6.2.2"}
	return up
}

func sourceOfMust(t *testing.T, kind, name string) string {
	t.Helper()
	s, err := sourceOf(kind, name)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
