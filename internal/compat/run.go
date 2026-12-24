package compat

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/xidus90/loomux/internal/code/model"
	"github.com/xidus90/loomux/internal/code/query"
	"github.com/xidus90/loomux/internal/verify"
)

// LaneResult is how one lane of a check ended: its name (<kind>/<stack>),
// its verify state and what it printed.
type LaneResult struct{ Lane, State, Output string }

// RunOptions is one run of an entry: the work directory its copies go into,
// the directory holding one folder per addon name, and the check that runs
// kinds at a root. Rescan has Godot import a gdscript project before its
// lanes run. Entry, when set, is run instead of the entry named Key; it need
// not be in the list.
type RunOptions struct {
	Key, Work, Addons string
	Entry             *Entry
	Check             func(root string, kinds []string) ([]LaneResult, error)
	Rescan            func(root string) error
}

// Report is the verdict on one entry; each line is a deviation, its first
// line naming lane, state and wanted state, the rest the tail of its output.
type Report struct {
	Entry string   `json:"entry"`
	Green bool     `json:"green"`
	Lines []string `json:"lines"`
}

// tailLines is how much of a red lane's output a report line keeps.
const tailLines = 20

// addonDirs are the folders under addons/ the real addons install into.
var addonDirs = map[string]string{"GUT": "gut", "gdUnit4": "gdUnit4", "NanoCoverage": "nano_coverage_godot"}

// buildGraph is query.Build; a test stands in for a build that fails.
var buildGraph = query.Build

// cmake runs CMake in dir and answers what it printed; a test stands in for
// it.
var cmake = func(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("cmake", args...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

// composer runs Composer in dir and answers what it printed; a test stands
// in for it.
var composer = func(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("composer", args...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

// npm runs npm in dir and answers what it printed; a test stands in for it.
var npm = func(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("npm", args...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

var featuresRe = regexp.MustCompile(`(config/features=PackedStringArray\(")\d+\.\d+`)

// Run runs the entry key for real: every kind but graph must end ok, the
// graph must hold the fixture's edges, and each break must turn exactly its
// kind red.
func Run(o RunOptions) (Report, error) {
	if o.Entry != nil {
		return runEntry(*o.Entry, o)
	}
	entries, _ := Load() // the embedded list is validated by the tests
	i := slices.IndexFunc(entries, func(e Entry) bool { return e.Key() == o.Key })
	if i < 0 {
		return Report{}, fmt.Errorf("unknown entry %q", o.Key)
	}
	return runEntry(entries[i], o)
}

func runEntry(e Entry, o RunOptions) (Report, error) {
	expect, err := LoadExpect(e.Fixture)
	if err != nil {
		return Report{}, err
	}
	work, _ := filepath.Abs(o.Work)
	work = cmp.Or(work, o.Work)
	kinds := slices.DeleteFunc(slices.Clone(e.Kinds), func(k string) bool { return k == "graph" })
	r := Report{Entry: e.Key(), Lines: []string{}}

	dir := filepath.Join(work, "entry")
	lines, err := runCopy(e, o, dir, kinds, nil)
	if err != nil {
		return Report{}, err
	}
	r.Lines = append(r.Lines, lines...)
	if slices.Contains(e.Kinds, "graph") {
		r.Lines = append(r.Lines, graphLines(dir, expect.Edges)...)
	}
	for i, b := range expect.Breaks {
		if !b.ranBy(e) {
			continue
		}
		lines, err := runCopy(e, o, filepath.Join(work, fmt.Sprintf("break-%d-%s", i+1, b.Kind)), kinds, &b)
		if err != nil {
			return Report{}, err
		}
		for _, l := range lines {
			r.Lines = append(r.Lines, "break "+b.Kind+": "+l)
		}
	}
	r.Green = len(r.Lines) == 0
	return r, nil
}

// runCopy lays out a fresh work copy at dir, with b applied when not nil,
// checks kinds there and answers the deviations.
func runCopy(e Entry, o RunOptions, dir string, kinds []string, b *Break) ([]string, error) {
	if err := prepare(e, o, dir, b); err != nil {
		return nil, err
	}
	var lines []string
	if e.Stack == "gdscript" {
		if err := o.Rescan(godotProject(dir)); err != nil {
			lines = append(lines, "rescan: "+err.Error())
		}
	}
	if err := configureCMake(dir, e); err != nil {
		lines = append(lines, "configure: "+err.Error())
	}
	if len(kinds) == 0 {
		// A graph-only entry has no lane, and the check refuses an empty request.
		return lines, nil
	}
	if err := installComposer(dir, e); err != nil {
		lines = append(lines, "composer: "+err.Error())
	}
	if err := installNPM(dir, e); err != nil {
		lines = append(lines, "npm: "+err.Error())
	}
	results, err := o.Check(dir, kinds)
	if err != nil {
		return nil, err
	}
	return append(lines, judge(results, kinds, b)...), nil
}

// prepare copies the fixture with the entry's addons, engine version and
// tool pins, and applies b.
func prepare(e Entry, o RunOptions, dir string, b *Break) error {
	if err := errors.Join(os.RemoveAll(dir), CopyFixture(e.Fixture, dir)); err != nil {
		return err
	}
	for _, a := range e.Addons {
		sub, ok := addonDirs[a.Name]
		if !ok {
			return fmt.Errorf("addon %s: no folder known under addons/", a.Name)
		}
		dst := filepath.Join(godotProject(dir), "addons", sub)
		if err := errors.Join(os.RemoveAll(dst), os.CopyFS(dst, os.DirFS(filepath.Join(o.Addons, a.Name)))); err != nil {
			return fmt.Errorf("addon %s: %w", a.Name, err)
		}
	}
	// verify.Line matches the engine by major.minor, and one Godot 4 fixture
	// serves several versions; Godot 3 projects carry no features line.
	if e.Stack == "gdscript" {
		project := filepath.Join(godotProject(dir), "project.godot")
		data, err := os.ReadFile(project)
		if err != nil {
			return err
		}
		// The read just succeeded; a failed write leaves the lanes to say so.
		os.WriteFile(project, featuresRe.ReplaceAll(data, []byte("${1}"+e.Version)), 0o644)
	}
	return errors.Join(pinPython(dir, e), pinTools(dir, e), targetDotnet(dir, e), pinDotnet(dir, e), pinRust(e), pinCrates(dir, e), targetJava(dir, e), applyBreak(dir, b))
}

// godotProject is the directory holding project.godot: the root of the copy,
// or the folder below it that a layout like the godot-rust template's godot/
// keeps the project in.
func godotProject(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "project.godot")); err == nil {
		return dir
	}
	subs, _ := os.ReadDir(dir) // an unreadable dir leaves the root, and its reads say why
	for _, d := range subs {
		if _, err := os.Stat(filepath.Join(dir, d.Name(), "project.godot")); err == nil {
			return filepath.Join(dir, d.Name())
		}
	}
	return dir
}

// pinCrates has the Cargo.toml of the work copy pin each crate of the entry
// to its version, wherever the fixture pins it (`name = { version = "=X" }`
// or `name = "=X"`). A Cargo.lock beside a changed pin goes: it names the old
// version, and cargo resolves the crate and its own dependencies anew on the
// next build.
func pinCrates(dir string, e Entry) error {
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(e.Crates)) {
		re := regexp.MustCompile(`(?m)^(` + regexp.QuoteMeta(name) + `\s*=\s*(?:\{[^}]*\bversion\s*=\s*)?")=[^"]*"`)
		pinned := false
		// Unreadable entries of a copy just made are left to the build.
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || d.Name() != "Cargo.toml" {
				return nil
			}
			data, _ := os.ReadFile(path)
			if !re.Match(data) {
				return nil
			}
			pinned = true
			if next := re.ReplaceAll(data, []byte("${1}="+e.Crates[name]+`"`)); !bytes.Equal(next, data) {
				errs = append(errs, os.WriteFile(path, next, 0o644))
				os.Remove(filepath.Join(filepath.Dir(path), "Cargo.lock")) // none is the same as a stale one
			}
			return nil
		})
		if !pinned {
			errs = append(errs, fmt.Errorf("crate %s: no Cargo.toml pins it", name))
		}
	}
	return errors.Join(errs...)
}

// rustToolchain is what rustup calls the toolchain of e: its version, or the
// beta channel for a probe of a beta, which has no toolchain of its own yet.
func rustToolchain(e Entry) string {
	if e.Pre != "" {
		return "beta"
	}
	return e.Version
}

// pinRust has the lanes of a Rust entry run on the toolchain of its version:
// rustup answers with its default one otherwise, whatever the entry says. It
// takes major.minor as it is, and resolves it to the newest patch release.
func pinRust(e Entry) error {
	if e.Runtime != "rust" {
		return nil
	}
	return os.Setenv("RUSTUP_TOOLCHAIN", rustToolchain(e))
}

var javaLevelRe = regexp.MustCompile(`(<maven\.compiler\.(?:release|source|target)>|JavaLanguageVersion\.of\()\d+`)

// targetJava has a Java fixture, which may serve several versions, compile
// at the entry's: Maven's release, or source and target where the fixture
// runs on Java 8, whose javac takes no --release, and Gradle's toolchain.
// The copy loses the wrapper script's mode, and Gradle runs as that program.
func targetJava(dir string, e Entry) error {
	if e.Runtime != "java" {
		return nil
	}
	var errs []error
	for _, name := range []string{"pom.xml", "build.gradle"} {
		p := filepath.Join(dir, name)
		data, err := os.ReadFile(p)
		if err != nil {
			continue // a fixture builds with one of them
		}
		errs = append(errs, os.WriteFile(p, javaLevelRe.ReplaceAll(data, []byte("${1}"+e.Version)), 0o644))
	}
	if _, err := os.Stat(filepath.Join(dir, "gradlew")); err == nil {
		errs = append(errs, os.Chmod(filepath.Join(dir, "gradlew"), 0o755))
	}
	return errors.Join(errs...)
}

// installComposer fills vendor/ of a PHP fixture from its composer.lock:
// the PHP lanes run their tools from there and are unavailable without it.
// Only lanes need it, so a graph-only entry never gets here.
func installComposer(dir string, e Entry) error {
	if e.Runtime != "php" {
		return nil
	}
	out, err := composer(dir, "install", "--no-interaction", "--prefer-dist")
	if err != nil {
		return fmt.Errorf("%w\n%s", err, tail(string(out)))
	}
	return nil
}

// installNPM fills node_modules/ of a Node fixture from its
// package-lock.json: the lanes run their tools from node_modules/.bin and
// are unavailable without it. A fixture without a lock has nothing to
// install. A package the entry holds at another version than the fixture, as
// a probe does, npm installs over the lock, and the peers of a pre-release
// are not asked: no range admits one.
func installNPM(dir string, e Entry) error {
	if e.Runtime != "node" {
		return nil
	}
	moved, err := movedPackages(dir, e)
	if err != nil {
		return err
	}
	args := []string{"ci", "--no-audit", "--no-fund"}
	if len(moved) > 0 {
		args = append([]string{"install", "--save-exact", "--no-audit", "--no-fund"}, moved...)
		if slices.ContainsFunc(moved, func(m string) bool { return strings.Contains(m[strings.LastIndex(m, "@"):], "-") }) {
			args = append(args, "--legacy-peer-deps")
		}
	} else if _, err := os.Stat(filepath.Join(dir, "package-lock.json")); err != nil {
		return nil
	}
	out, err := npm(dir, args...)
	if err != nil {
		return fmt.Errorf("%w\n%s", err, tail(string(out)))
	}
	return nil
}

// movedPackages are the packages of e, as name@version, that the
// package.json in dir pins at another version.
func movedPackages(dir string, e Entry) ([]string, error) {
	if len(e.Packages) == 0 {
		return nil, nil
	}
	var doc struct{ Dependencies, DevDependencies map[string]string }
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("package.json: %w", err)
	}
	var moved []string
	for _, name := range slices.Sorted(maps.Keys(e.Packages)) {
		switch cmp.Or(doc.Dependencies[name], doc.DevDependencies[name]) {
		case "":
			return nil, fmt.Errorf("package %s: package.json does not pin it", name)
		case e.Packages[name]:
		default:
			moved = append(moved, name+"@"+e.Packages[name])
		}
	}
	return moved, nil
}

// configureCMake configures build/ in the entry's C++ standard: the lanes on
// the build tree wait for a CMakeCache.txt, and one fixture serves every
// standard. A fixture without CMakeLists.txt only feeds the graph.
func configureCMake(dir string, e Entry) error {
	if e.Runtime != "cpp" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(dir, "CMakeLists.txt")); err != nil {
		return nil
	}
	out, err := cmake(dir, "-S", ".", "-B", "build", "-DCMAKE_CXX_STANDARD="+e.Version)
	if err != nil {
		return fmt.Errorf("%w\n%s", err, tail(string(out)))
	}
	return nil
}

// pinDotnet keeps the run on an SDK of the entry's major: without a
// global.json the highest installed SDK builds, whatever the entry says. A
// pre-release sorts below its release, so a probe pins the first preview and
// allows pre-releases. A fixture that ships its own pin keeps it; one whose
// global.json says something else, such as the test runner, gets the pin
// beside it.
func pinDotnet(dir string, e Entry) error {
	if e.Runtime != "dotnet" {
		return nil
	}
	path := filepath.Join(dir, "global.json")
	doc := map[string]json.RawMessage{}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	if _, ok := doc["sdk"]; ok {
		return nil
	}
	major, _, _ := strings.Cut(e.Version, ".")
	version, pre := major+".0.100", e.Pre != ""
	if pre {
		version += "-preview.1"
	}
	doc["sdk"] = json.RawMessage(fmt.Sprintf(`{"version":%q,"rollForward":"latestFeature","allowPrerelease":%t}`, version, pre))
	// Every value is valid JSON: parsed above, or written just now.
	data, _ := json.Marshal(doc)
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

var frameworkRe = regexp.MustCompile(`(<TargetFramework>)net\d+\.\d+(</TargetFramework>)`)

// targetDotnet has the projects of a .NET fixture, which serves every listed
// version, target the entry's: a runner holding only that runtime could run
// no test built for another.
func targetDotnet(dir string, e Entry) error {
	if e.Runtime != "dotnet" {
		return nil
	}
	var errs []error
	for _, pattern := range []string{"*.csproj", "*/*.csproj"} {
		projects, _ := filepath.Glob(filepath.Join(dir, pattern)) // the pattern is well-formed
		for _, p := range projects {
			data, err := os.ReadFile(p)
			if err == nil {
				err = os.WriteFile(p, frameworkRe.ReplaceAll(data, []byte("${1}net"+e.Version+"${2}")), 0o644)
			}
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// pinPython has uv run the entry's Python, not the newest it finds, and
// binds the entry's tools as uv constraints: a preset variant may run a tool
// with a bare `uv run`, which no {tool:} placeholder reaches, and the
// fixture's dependency groups leave the tools unpinned.
func pinPython(dir string, e Entry) error {
	if e.Stack != "python" {
		return nil
	}
	project := filepath.Join(dir, "pyproject.toml")
	old, err := os.ReadFile(project)
	if err != nil {
		return err
	}
	var reqs []string
	for _, name := range slices.Sorted(maps.Keys(e.Tools)) {
		reqs = append(reqs, strconv.Quote(requirement(name, e.Tools[name])))
	}
	constraints := "\n[tool.uv]\nconstraint-dependencies = [" + strings.Join(reqs, ", ") + "]\n"
	return errors.Join(
		os.WriteFile(filepath.Join(dir, ".python-version"), []byte(e.Version+"\n"), 0o644),
		os.WriteFile(project, append(old, constraints...), 0o644))
}

// requirement is name pinned to spec in PEP 440 form, as verify fills a
// {tool:} placeholder: mypy==2.4.*, or mypy>=2 where spec brings its operator.
func requirement(name, spec string) string {
	if strings.IndexAny(spec, "=<>!~") == 0 {
		return name + spec
	}
	return name + "==" + spec
}

// pinTools appends the entry's tools as [verify.<stack>.tools] to the work
// copy's config.
func pinTools(dir string, e Entry) error {
	tools := e.Tools
	if e.Runtime == "sqlfluff" {
		// The one tool that is the runtime of its stack.
		tools = map[string]string{"sqlfluff": cmp.Or(e.Pre, e.Version+".*")}
	}
	if len(tools) == 0 {
		return nil
	}
	cfg := filepath.Join(dir, ".loomux", "config.toml")
	old, _ := os.ReadFile(cfg) // no fixture has one yet
	pins := fmt.Sprintf("\n[verify.%s.tools]\n", e.Stack)
	for _, name := range slices.Sorted(maps.Keys(tools)) {
		pins += fmt.Sprintf("%s = %q\n", name, tools[name])
	}
	return errors.Join(os.MkdirAll(filepath.Dir(cfg), 0o755), os.WriteFile(cfg, append(old, pins...), 0o644))
}

func applyBreak(dir string, b *Break) error {
	if b == nil {
		return nil
	}
	file := filepath.Join(dir, filepath.FromSlash(b.File))
	return errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(b.Content), 0o644))
}

// judge holds each lane to ok, and each kind to a lane that ran; one that
// stands aside for another stack's lane is neither. In a run of
// a break, its kind and those it also breaks must end failed, in its stack's
// lanes alone when it names one, and a lane behind them may be blocked; only
// a red lane blocks, and any other red is a line of its own.
func judge(results []LaneResult, kinds []string, b *Break) []string {
	var broken []string
	if b != nil {
		broken = append([]string{b.Kind}, b.Also...)
	}
	results = slices.DeleteFunc(slices.Clone(results), func(r LaneResult) bool { return r.State == string(verify.StateNotApplicable) })
	var lines []string
	for _, k := range kinds {
		if !slices.ContainsFunc(results, func(r LaneResult) bool { return kindOf(r) == k }) {
			lines = append(lines, k+": no lane ran")
		}
	}
	for _, r := range results {
		want := "ok"
		if slices.Contains(broken, kindOf(r)) && (b.Stack == "" || stackOf(r) == b.Stack) {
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

func kindOf(r LaneResult) string {
	kind, _, _ := strings.Cut(r.Lane, "/")
	return kind
}

// stackOf is the stack of a lane, without the area a stack of several
// areas names after "@".
func stackOf(r LaneResult) string {
	_, rest, _ := strings.Cut(r.Lane, "/")
	stack, _, _ := strings.Cut(rest, "@")
	return stack
}

func tail(output string) string {
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	return strings.Join(lines[max(0, len(lines)-tailLines):], "\n")
}

// graphLines builds the graph of dir and names each edge it lacks.
func graphLines(dir string, edges [][3]string) []string {
	g, _, err := buildGraph(dir, func(string) {})
	if err != nil {
		return []string{"graph: " + err.Error()}
	}
	var lines []string
	for _, edge := range edges {
		if !slices.ContainsFunc(g.Edges, func(x model.Edge) bool {
			return string(x.Source) == edge[0] && string(x.Relation) == edge[1] && string(x.Target) == edge[2]
		}) {
			lines = append(lines, "graph: no edge "+strings.Join(edge[:], " "))
		}
	}
	return lines
}

// Markdown is the report for a job summary: the verdict as a heading, each
// line an item with its output in a code block.
func (r Report) Markdown() string {
	verdict := "red"
	if r.Green {
		verdict = "green"
	}
	out := fmt.Sprintf("### %s: %s\n", r.Entry, verdict)
	if len(r.Lines) > 0 {
		out += "\n"
	}
	for _, l := range r.Lines {
		head, rest, _ := strings.Cut(l, "\n")
		out += "- " + head + "\n"
		if rest != "" {
			out += "\n  ```\n  " + strings.ReplaceAll(rest, "\n", "\n  ") + "\n  ```\n"
		}
	}
	return out
}

// AddonSource says where an addon comes from: its repository, the folder of
// the addon inside the clone (or the release asset), and the asset to
// download instead of the clone when the repository does not hold the built
// addon. Tag is "v" + the addon's version.
type AddonSource struct {
	Name  string `json:"name"`
	Repo  string `json:"repo"`
	Tag   string `json:"tag"`
	Dir   string `json:"dir"`
	Asset string `json:"asset"`
}

// Description is what CI installs for an entry.
type Description struct {
	Stack   string `json:"stack"`
	Runtime string `json:"runtime"`
	Version string `json:"version"`
	// Install is the pre-release, else the version, as the runtime's
	// installer spells it.
	Install string        `json:"install"`
	Addons  []AddonSource `json:"addons"`
}

// addonSources are the repositories of the addons; Asset is a format with
// the version. NanoCoverage's repository holds no built extension, only its
// release zip does.
var addonSources = map[string]AddonSource{
	"GUT":          {Repo: "https://github.com/bitwes/Gut", Dir: "addons/gut"},
	"gdUnit4":      {Repo: "https://github.com/godot-gdunit-labs/gdUnit4", Dir: "addons/gdUnit4"},
	"NanoCoverage": {Repo: "https://github.com/IgorBayerl/nano-coverage-godot", Dir: "addons/nano_coverage_godot", Asset: "nano_coverage_godot_v%s.zip"},
}

// Describe names the runtime and addon sources of the entry key.
func Describe(key string) (Description, error) {
	entries, _ := Load() // the embedded list is validated by the tests
	i := slices.IndexFunc(entries, func(e Entry) bool { return e.Key() == key })
	if i < 0 {
		return Description{}, fmt.Errorf("unknown entry %q", key)
	}
	return DescribeEntry(entries[i])
}

// DescribeEntry names the runtime and addon sources of e.
func DescribeEntry(e Entry) (Description, error) {
	d := Description{Stack: e.Stack, Runtime: e.Runtime, Version: e.Version, Install: cmp.Or(e.Pre, e.Version), Addons: []AddonSource{}}
	if e.Runtime == "rust" {
		d.Install = rustToolchain(e)
	}
	if e.Runtime == "go" && e.Pre != "" {
		// actions/setup-go takes a native Go pre-release only with its prefix.
		d.Install = "go" + e.Pre
	}
	for _, a := range e.Addons {
		s, ok := addonSources[a.Name]
		if !ok {
			return Description{}, fmt.Errorf("addon %s: no source known", a.Name)
		}
		s.Name, s.Tag = a.Name, "v"+a.Version
		if s.Asset != "" {
			s.Asset = fmt.Sprintf(s.Asset, a.Version)
		}
		d.Addons = append(d.Addons, s)
	}
	return d, nil
}
