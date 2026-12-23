package verify

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/xidus90/loomux/internal/code/corpus"
	"github.com/xidus90/loomux/internal/pathkey"
	"github.com/xidus90/loomux/internal/shellwords"
)

// Scope says who asked: `loomux check` for the whole project, or post-edit
// for one file.
type Scope int

const (
	ScopeCheck Scope = iota
	ScopeEdit
)

// Request is what a run should check. File is relative to the repository
// root with forward slashes, and only the edit scope has one.
type Request struct {
	Kinds []string
	Scope Scope
	File  string
}

// State is how a lane ended, or why it never started.
type State string

const (
	StateOK            State = "ok"
	StateFailed        State = "failed"
	StateTimedOut      State = "timed-out"
	StateBudget        State = "budget"
	StateBlocked       State = "blocked"
	StateMissingTool   State = "missing-tool"
	StateUnready       State = "unready"
	StateUnavailable   State = "unavailable"
	StateNotApplicable State = "not-applicable"
)

// Job is one lane of a run: a kind of one stack in one area. After is the
// index of the job it waits for, or -1. Pre is a state the plan already
// decided, so the job never starts. Reads are the coverage files it expects
// a predecessor or its Measure step to have written.
type Job struct {
	Name, Kind, Stack, Area, Origin string
	Dir                             string
	Argvs                           [][]string
	Threaded                        bool
	Measure                         []string
	After                           int
	Env                             []string
	Pre                             State
	Note                            string
	Fn                              func() (string, error)
	Reads                           []string
	// Consumes says the job reads what its predecessor writes: a coverage
	// file by name, or Python's data file through COVERAGE_FILE.
	Consumes bool
	// Skipped says skip_when_only took the lane out; a lane after it that
	// reads its files still links to it and inherits not-applicable, one that
	// only orders after it runs.
	Skipped bool
	// Lock is the lock file the job holds while its processes run, "" for none.
	Lock string
}

// PlanEnv is what a plan needs from outside: where it runs, which binary
// {loomux} names, and the three questions that touch the disk.
type PlanEnv struct {
	Root, Loomux, RunID string
	HasTests            func(root string, patterns []string) bool
	ImportReady         func(dir string) bool
	// GraphReady says whether the graph lanes can mean anything at root, and
	// why not. nil means they cannot.
	GraphReady func(root string) (bool, string)
	// RulesReady says whether the rules lane has an index to read, and why
	// not. nil means it has: the real one.
	RulesReady func(root string) (bool, string)
	// GraphEnv is the extra environment of the root jobs (graph and rules): a
	// child's environment loses the git pointers a surrounding hook exports,
	// and the lanes need the index that hook hands in. nil means none.
	GraphEnv func(root string) []string
	// Changed are the paths a commit or a turn end changes; nil outside both,
	// and then every lane runs.
	Changed []string
	// Godot finds the binary {godot} names for the project in dir, or says why
	// the lane cannot run; nil means a lane naming {godot} is missing-tool.
	Godot func(dir string) (bin string, pre State, note string)
	// GoWork is the extra environment of every Go lane, or why none can run
	// (see GoWork); nil means none.
	GoWork func() (env []string, pre State, note string)
}

// ImportReady says whether Godot knows the global classes a headless test
// run resolves in the project in dir: for Godot 4 once it has imported the
// project, for Godot 3 once project.godot lists them (ClassListMissing).
func ImportReady(dir string) bool {
	if missing, godot3 := ClassListMissing(dir); godot3 {
		return len(missing) == 0
	}
	_, err := os.Stat(filepath.Join(dir, ".godot", "global_script_class_cache.cfg"))
	return err == nil
}

// Strict says whether request names its kinds, so that each must have had
// something to check (CheckVerdict): a list of kinds, or a profile the
// project's file sets. `all` and a built-in profile name none -- they are
// what loomux runs, not what the project asked for.
func Strict(cfg Config, request string) bool {
	if _, ok := cfg.Profiles[request]; ok {
		return cfg.SetProfiles[request]
	}
	return request != "all"
}

// ExpandProfile turns what a user asked for into kinds: all of them, a
// profile, or a comma list of kinds, each named once in the order given. The
// rules kind is left out of a project without a [rules] table.
func ExpandProfile(cfg Config, request string) ([]string, error) {
	kinds, err := expandProfile(cfg, request)
	if !cfg.Rules {
		kinds = slices.DeleteFunc(kinds, func(k string) bool { return k == "rules" })
	}
	return kinds, err
}

func expandProfile(cfg Config, request string) ([]string, error) {
	if request == "all" {
		return Kinds(), nil
	}
	if kinds, ok := cfg.Profiles[request]; ok {
		return slices.Clone(kinds), nil
	}
	out := []string{}
	for _, part := range strings.Split(request, ",") {
		part = strings.TrimSpace(part)
		if part == "" || slices.Contains(out, part) {
			continue
		}
		if !slices.Contains(Kinds(), part) {
			return nil, fmt.Errorf("unknown check %q; kinds: %s; profiles: %s", part,
				strings.Join(Kinds(), ", "), strings.Join(slices.Sorted(maps.Keys(cfg.Profiles)), ", "))
		}
		out = append(out, part)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%q names no check", request)
	}
	return out, nil
}

// target is one stack and the areas a plan runs it in.
type target struct {
	stack string
	areas []string
}

// link is what a job needs to settle its after, which can only happen once
// every job exists. Hidden are files the job reads without naming them, so
// they find a writer but are not checked for. Measuring says the job runs
// its measuring form in this run, which makes it a writer of its stack's
// coverage files.
type link struct {
	after, measure string
	reads, hidden  []string
	// pairs are the placeholders every step of the lane shares, and godot the
	// binary the lane's commands named; the measure step looks for its own
	// only when it is taken.
	pairs     []string
	godot     string
	measuring bool
	// tools are the pinned versions of the lane's stack, for every step.
	tools map[string]string
}

// replacer fills the lane's placeholders, {godot} with godot.
func (l link) replacer(godot string) *strings.Replacer {
	return strings.NewReplacer(append([]string{placeholderGodot, godot}, l.pairs...)...)
}

// godotFor is the binary for the project in dir, or the state a lane without
// one takes.
func (e PlanEnv) godotFor(dir string) (bin string, pre State, note string) {
	if e.Godot == nil {
		return "", StateMissingTool, "{godot} has no finder in this run"
	}
	return e.Godot(dir)
}

// Plan lays out the lanes of a run: kinds as requested, stacks in byte
// order, areas in byte order. Edges come only from after; what cannot run
// is decided here and carried as Pre. The graph and rules kinds run at most
// once: the highest-ranked stack with a command of the kind (carrierRank)
// carries it, wherever it stands in the walk, and every other stack with one
// stands aside with a note naming that stack -- unless one stack's table
// switches the kind off, which switches it off for the whole project. The
// stacks of nodeStacks share their lanes per area (nodeNote). The
// rules kind exists only in a project with a [rules] table.
func Plan(eff Effective, req Request, env PlanEnv) ([]Job, error) {
	jobs := []Job{}
	links := []link{}
	for _, kind := range req.Kinds {
		// Without a [rules] table there is nothing to check.
		if kind == "rules" && !eff.Config.Rules {
			continue
		}
		ts := rootTargets(eff, req, env, kind)
		// carrier is the stack whose job of a root kind this run plans; only
		// those kinds set it.
		carrier, off := "", ""
		if isRootKind(kind) && req.Scope == ScopeCheck {
			off, carrier = rootOff(eff, req, kind, ts), rootCarrier(eff, req, env, kind, ts)
		}
		for _, t := range ts {
			areas := t.areas
			if isRootKind(kind) {
				// The graph and the rules belong to the root: one job, not
				// one per area, nor one per stack with such a lane.
				areas = []string{"."}
			}
			for _, area := range areas {
				note := ""
				switch {
				case off != "":
					note = kind + " switched off under [verify." + off + "]"
				case isRootKind(kind) && carrier != "" && carrier != t.stack && hasCommand(eff, req, t.stack, area, kind):
					note = kind + " covered by " + kind + "/" + carrier
				default:
					note = nodeNote(eff, req, env, kind, t.stack, area)
				}
				if note != "" {
					job := baseJob(eff, env, kind, t.stack, area)
					job.Pre, job.Note = StateNotApplicable, note
					jobs = append(jobs, job)
					links = append(links, link{})
					continue
				}
				job, l, ok, err := planJob(eff, req, env, kind, t.stack, area)
				if err != nil {
					return nil, err
				}
				if ok {
					jobs = append(jobs, job)
					links = append(links, l)
				}
			}
		}
	}
	for i := range jobs {
		if err := settle(jobs, links, i, req, env); err != nil {
			return nil, err
		}
	}
	return jobs, nil
}

// carrierRank lists the stacks that carry the graph ahead of the others,
// highest first: the first of them with a graph command carries it. A stack
// outside the list ranks after all of them, and among those the byte order
// decides.
var carrierRank = []string{"go", "python", "gdscript", "csharp", "cpp", "java", "php", "typescript", "css", "html", "rust", "vue", "svelte", "shell", "sql"}

// nodeStacks are the stacks an npm project checks with the same tools, in the
// order in which they take a lane they share.
var nodeStacks = []string{"vue", "svelte", "typescript"}

// nodeNote says why a Node stack's lane stands aside in an area it shares
// with another, "" when it runs. ESLint, the test runner and its coverage take
// the whole area, so one stack runs them for all: the first whose table shapes
// the lane, else the first of nodeStacks; test and coverage go together,
// since the one measures for the other. A component stack's type checker
// reads the .ts files too, so tsc rests where one is there to run. A lane the
// stack's own table shapes always runs. An edit has one stack, its file's.
func nodeNote(eff Effective, req Request, env PlanEnv, kind, stack, area string) string {
	shaped := func(s string, kinds ...string) bool {
		return slices.ContainsFunc(kinds, func(k string) bool { return eff.Lanes(s, area)[k].Origin == "config" })
	}
	if req.Scope != ScopeCheck || isRootKind(kind) || !slices.Contains(nodeStacks, stack) || shaped(stack, kind) {
		return ""
	}
	beside := slices.DeleteFunc(slices.Clone(nodeStacks), func(s string) bool { return !slices.Contains(eff.Areas[s], area) })
	owner := beside[0]
	if kind == "types" {
		i := slices.IndexFunc(beside, func(s string) bool {
			return s != "typescript" && hasCommand(eff, req, s, area, kind) &&
				env.foundAll(filepath.Join(env.Root, area), eff.Lanes(s, area)[kind].Lane.WhenFound)
		})
		if stack != "typescript" || i < 0 {
			return ""
		}
		owner = beside[i]
	} else {
		group := []string{kind}
		if kind != "lint" {
			group = []string{"test", "coverage"}
		}
		if i := slices.IndexFunc(beside, func(s string) bool { return shaped(s, group...) }); i >= 0 {
			owner = beside[i]
		}
	}
	switch {
	case owner == stack:
		return ""
	case eff.Lanes(owner, area)[kind].Lane.Off:
		return kind + " switched off under [verify." + owner + "]"
	}
	return kind + " covered by " + baseJob(eff, env, kind, owner, area).Name
}

// isRootKind says the kind belongs to the repository root: it runs once, not
// once per stack and area.
func isRootKind(kind string) bool { return kind == "graph" || kind == "rules" }

// rootTargets are the targets of a kind. The rules kind in an edit is the
// exception to targets(): its one job does not hang on the file's stack, only
// on the file being a source or the config, and the carrier plans it.
func rootTargets(eff Effective, req Request, env PlanEnv, kind string) []target {
	if kind != "rules" || req.Scope != ScopeEdit {
		return targets(eff, req)
	}
	if !EditsRules(req.File) {
		return nil
	}
	all := []target{}
	for _, stack := range slices.Sorted(slices.Values(eff.Active)) {
		all = append(all, target{stack, []string{"."}})
	}
	if rootOff(eff, req, kind, all) != "" {
		return nil
	}
	carrier := rootCarrier(eff, req, env, kind, all)
	if carrier == "" {
		return nil
	}
	return []target{{carrier, []string{"."}}}
}

// EditsRules says an edit of file, relative to the root, can change what the
// rules find: a source, or the config that declares them.
func EditsRules(file string) bool {
	return file == ".loomux/config.toml" || IsSource(file)
}

// IsSource says whether the rules read a file as a source: the extractors'
// extensions, matched exactly as they match them, so A.GD is none.
func IsSource(rel string) bool {
	return slices.Contains([]string{".go", ".py", ".gd", ".cs", ".cpp", ".cc", ".cxx", ".c++", ".hpp", ".hh", ".hxx", ".h++", ".h", ".inl", ".ipp", ".tpp", ".java", ".php", ".js", ".mjs", ".cjs", ".jsx", ".ts", ".mts", ".cts", ".tsx", ".html", ".htm", ".css", ".scss", ".vue", ".svelte", ".rs", ".sh", ".bash", ".sql"}, filepath.Ext(rel))
}

// rootCarrier is the stack whose job of a root kind a check plans: the
// highest-ranked active stack with a command of that kind that does not sit
// out this run. "" when no stack has such a command: a lane that sits out
// rebuilds nothing for the others.
func rootCarrier(eff Effective, req Request, env PlanEnv, kind string, ts []target) string {
	carrier, best := "", len(carrierRank)+1
	for _, t := range ts {
		if !hasCommand(eff, req, t.stack, ".", kind) || skippedBy(req, eff.Lanes(t.stack, ".")[kind].Lane, env.Changed) != "" {
			continue
		}
		rank := slices.Index(carrierRank, t.stack)
		if rank < 0 {
			rank = len(carrierRank)
		}
		if rank < best {
			carrier, best = t.stack, rank
		}
	}
	return carrier
}

// rootOff is the first active stack, in byte order, whose table switches a
// root kind off with `<kind> = false`, when some active stack would still
// carry it without it. "" otherwise: when no table switches it off, and when
// no stack is left with a command of that kind -- the lanes then say "no
// command" as they did before a second stack could carry the kind, and a Go
// repository with `graph = false` reads as it always has. A switch under a
// stack the project does not have is none of its business.
func rootOff(eff Effective, req Request, kind string, ts []target) string {
	off, carried := "", false
	for _, t := range ts {
		if off == "" && eff.Config.Stacks[t.stack][kind].Lane.Off {
			off = t.stack
		}
		carried = carried || hasCommand(eff, req, t.stack, ".", kind)
	}
	if !carried {
		return ""
	}
	return off
}

// targets are every active stack in every area for a check. For an edit they
// are the file's stack in the one area holding the file, and beside it the
// project lanes; a file no active stack claims gets nothing, not even those.
func targets(eff Effective, req Request) []target {
	out := []target{}
	fileStack := eff.Extensions[strings.ToLower(filepath.Ext(req.File))]
	if req.Scope == ScopeEdit && !slices.Contains(eff.Active, fileStack) {
		return out
	}
	for _, stack := range slices.Sorted(slices.Values(eff.Active)) {
		switch {
		case req.Scope == ScopeCheck:
			out = append(out, target{stack, slices.Sorted(slices.Values(eff.Areas[stack]))})
		case stack == fileStack:
			out = append(out, target{stack, []string{editArea(eff.Areas[stack], req.File)}})
		case stack == "project":
			out = append(out, target{stack, []string{"."}})
		}
	}
	return out
}

// editArea is the deepest area holding file, the root if none does.
func editArea(areas []string, file string) string {
	best := ""
	for _, a := range areas {
		if a != "." && strings.HasPrefix(file, a+"/") && len(a) > len(best) {
			best = a
		}
	}
	if best == "" {
		return "."
	}
	return best
}

// commandsFor picks what a lane runs in a scope: an edit prefers the form
// for one file, and a project lane has nothing to run on one file without it.
func commandsFor(req Request, stack string, lane Lane) []string {
	if req.Scope == ScopeCheck {
		return lane.Commands
	}
	if len(lane.OnFile) > 0 {
		return lane.OnFile
	}
	if stack == "project" {
		return nil
	}
	return lane.Commands
}

// hasCommand says whether a stack's lane of kind in area has something to
// run in the request's scope.
func hasCommand(eff Effective, req Request, stack, area, kind string) bool {
	r := eff.Lanes(stack, area)[kind]
	return r.Defined && len(commandsFor(req, stack, r.Lane)) > 0
}

// baseJob is a lane before the plan has decided anything about it. The graph
// and rules kinds run once at the root, so their names carry no area.
func baseJob(eff Effective, env PlanEnv, kind, stack, area string) Job {
	r := eff.Lanes(stack, area)[kind]
	job := Job{Name: kind + "/" + stack, Kind: kind, Stack: stack, Area: area, Origin: r.Origin,
		Dir: filepath.Join(env.Root, area), Threaded: r.Lane.Threaded, After: -1}
	if len(eff.Areas[stack]) > 1 && !isRootKind(kind) {
		job.Name += "@" + area
	}
	return job
}

func planJob(eff Effective, req Request, env PlanEnv, kind, stack, area string) (Job, link, bool, error) {
	r := eff.Lanes(stack, area)[kind]
	job := baseJob(eff, env, kind, stack, area)
	dir := job.Dir
	// A graph lane rebuilds the graph, which no edit should wait for.
	if kind == "graph" && req.Scope == ScopeEdit {
		return Job{}, link{}, false, nil
	}
	if !hasCommand(eff, req, stack, area, kind) {
		if req.Scope == ScopeEdit {
			return Job{}, link{}, false, nil
		}
		job.Pre, job.Note = StateNotApplicable, "no command"
		return job, link{}, true, nil
	}
	if note := skippedBy(req, r.Lane, env.Changed); note != "" {
		job.Pre, job.Note, job.Skipped = StateNotApplicable, note, true
		return job, link{}, true, nil
	}
	cmds := commandsFor(req, stack, r.Lane)
	// Asked only for a stack with a graph lane: the probe costs git calls.
	if kind == "graph" {
		ready, note := false, "graph lanes need a graph probe"
		if env.GraphReady != nil {
			ready, note = env.GraphReady(env.Root)
		}
		if !ready {
			job.Pre, job.Note = StateNotApplicable, note
			return job, link{}, true, nil
		}
	}
	if kind == "rules" && env.RulesReady != nil {
		if ready, note := env.RulesReady(env.Root); !ready {
			job.Pre, job.Note = StateNotApplicable, note
			return job, link{}, true, nil
		}
	}
	measured := kind == "test" || kind == "coverage"
	patterns := eff.TestsWhen[stack]
	if measured && len(patterns) > 0 && !eff.Configured[stack] && !env.found(dir, patterns) {
		job.Pre, job.Note = StateUnavailable, "no tests found"
		return job, link{}, true, nil
	}
	for _, p := range r.Lane.WhenFound {
		if env.found(dir, []string{p}) {
			continue
		}
		// A missing path guards only the commands naming it, so php -l
		// still parses an edited file before composer install; where it
		// guards all of them or none, the lane goes.
		kept := slices.DeleteFunc(slices.Clone(cmds), func(c string) bool { return strings.Contains(c, p) })
		if literalPath(p) && len(kept) > 0 && len(kept) < len(cmds) {
			cmds = kept
			continue
		}
		job.Pre, job.Note = StateUnavailable, "none found: "+p
		return job, link{}, true, nil
	}
	if measured && stack == "gdscript" && eff.Config.ImportCheck && !env.ImportReady(dir) {
		job.Pre, job.Note = StateUnready, "run loomux godot rescan"+rescanRoot(area)+" to import the project"
		return job, link{}, true, nil
	}
	// Needs guard the whole-project commands: the form for one file reads
	// that file, not a build tree.
	needs := r.Lane.Needs
	if req.Scope == ScopeEdit && len(r.Lane.OnFile) > 0 {
		needs = nil
	}
	for _, need := range needs {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(need))); err != nil {
			job.Pre, job.Note = StateUnready, need+" is missing: configure the build first"
			return job, link{}, true, nil
		}
	}
	// The measuring form may need what the coverage lane waits for, such as
	// vitest's coverage provider: without it the test runs as it would alone.
	measuring := kind == "test" && r.Lane.Measuring != "" && slices.Contains(req.Kinds, "coverage") &&
		env.foundAll(dir, eff.Lanes(stack, area)["coverage"].Lane.WhenFound)
	if measuring {
		cmds = []string{r.Lane.Measuring}
	}
	// Only a lane whose commands of this run name {godot} asks for the binary
	// here: each ask can cost a --version. A measure step asks when it is
	// taken (see settle), which a lane after a skipped one never does.
	godot := ""
	if slices.ContainsFunc(cmds, func(c string) bool { return strings.Contains(c, placeholderGodot) }) {
		bin, pre, note := env.godotFor(dir)
		if pre != "" {
			job.Pre, job.Note = pre, note
			return job, link{}, true, nil
		}
		godot = bin
	}
	var goEnv []string
	if stack == "go" && env.GoWork != nil {
		e, pre, note := env.GoWork()
		if pre != "" {
			job.Pre, job.Note = pre, note
			return job, link{}, true, nil
		}
		goEnv = e
	}
	profile, data := CoverPaths(env.Root, env.RunID, stack, area)
	pairs := []string{"{area}", dir, "{coverprofile}", profile, "{coverdata}", data, "{loomux}", env.Loomux}
	if slices.ContainsFunc(append(slices.Clone(cmds), r.Lane.Measure), func(c string) bool { return strings.Contains(c, placeholderSolution) }) {
		pairs = append(pairs, placeholderSolution, solutionIn(dir))
	}
	if slices.ContainsFunc(append(slices.Clone(cmds), r.Lane.Measure), func(c string) bool { return strings.Contains(c, placeholderGradle) }) {
		pairs = append(pairs, placeholderGradle, gradleIn(dir))
	}
	if stack == "php" {
		php, sources := phpDefaults(dir)
		if !sources && slices.ContainsFunc(cmds, func(c string) bool { return strings.Contains(c, "{phpstan-defaults}") }) {
			job.Pre, job.Note = StateUnavailable, "none found: phpstan.neon, composer.json autoload or src"
			return job, link{}, true, nil
		}
		pairs = append(pairs, php...)
	}
	if stack == "sql" && slices.ContainsFunc(cmds, func(c string) bool {
		return strings.Contains(c, "{from:sqlfluff}") && !strings.Contains(c, "--dialect")
	}) {
		start := dir
		if req.File != "" {
			start = filepath.Join(env.Root, filepath.FromSlash(path.Dir(req.File)))
		}
		if !sqlDialect(start) {
			job.Pre, job.Note = StateUnavailable, "none found: a dialect in .sqlfluff, pyproject.toml, setup.cfg, tox.ini or pep8.ini"
			return job, link{}, true, nil
		}
	}
	// lists are the files of the placeholders that name each one, by the mark
	// that holds their place.
	var lists map[string][]string
	if stack == "html" || stack == "css" {
		web, files, note := webDefaults(env, cmds, dir, req.File)
		if note != "" {
			job.Pre, job.Note = StateUnavailable, note
			return job, link{}, true, nil
		}
		pairs, lists = append(pairs, web...), map[string][]string{pagesMark: files}
	}
	if stack == "shell" {
		names, files, note := shellFiles(cmds, dir)
		if note != "" {
			job.Pre, job.Note = StateUnavailable, note
			return job, link{}, true, nil
		}
		pairs, lists = append(pairs, names...), files
	}
	if req.Scope == ScopeEdit {
		file := req.File
		if area != "." {
			file = strings.TrimPrefix(file, area+"/")
		}
		pairs = append(pairs, placeholderFile, file)
	}
	l := link{after: r.Lane.After, measure: r.Lane.Measure, pairs: pairs, godot: godot, measuring: measuring, tools: eff.Config.Tools[stack]}
	repl := l.replacer(godot)
	for _, c := range cmds {
		argv, err := expand(c, repl, l.tools)
		if err != nil {
			return Job{}, link{}, false, err
		}
		if at := slices.IndexFunc(argv, func(a string) bool { return lists[a] != nil }); at >= 0 {
			files := lists[argv[at]]
			job.Argvs = append(job.Argvs, batchArgv(slices.Delete(argv, at, at+1), at, files, maxCommandLine)...)
			continue
		}
		job.Argvs = append(job.Argvs, argv)
	}
	if slices.ContainsFunc(cmds, namesProfile) {
		l.reads = append(l.reads, profile)
	}
	if slices.ContainsFunc(cmds, func(c string) bool { return strings.Contains(c, "{coverdata}") }) {
		l.reads = append(l.reads, data)
	}
	// coverage.py's reporting finds its data file through the environment,
	// so a Python coverage lane that reports with it reads the file whether
	// or not its command names it. Any other lane reads nothing from there.
	if stack == "python" {
		job.Env = []string{"COVERAGE_FILE=" + data}
		if kind == "coverage" && reportsWithCoveragePy(job.Argvs) {
			l.hidden = []string{data}
		}
	}
	job.Env = append(job.Env, goEnv...)
	if isRootKind(kind) && env.GraphEnv != nil {
		job.Env = append(job.Env, env.GraphEnv(env.Root)...)
	}
	if !isRootKind(kind) && locksArea(eff.Lanes(stack, area)) {
		lockArea := area
		if stack == "csharp" {
			// A project builds the projects it references into their own
			// obj/ and bin/, whichever area they lie in.
			lockArea = "."
		}
		job.Lock = LockPath(env.Root, stack, lockArea)
	}
	return job, l, true, nil
}

// locksArea says whether some lane of a stack locks its areas, which binds
// every lane there: one that rewrites the sources on disk, as a Godot suite
// under coverage does, must not run beside one that reads them. It asks the
// stack, not the plan, so an edit's lint waits for a suite another run holds.
func locksArea(lanes map[string]Resolved) bool {
	for _, r := range lanes {
		if r.Lane.Lock {
			return true
		}
	}
	return false
}

// skippedBy is the note of a lane that sits out this run, or "": only a
// commit or a turn end hands changed paths in, and every one of them has to
// match a glob of the lane. A glob that fails to match for an error does not
// match, so the lane runs.
func skippedBy(req Request, lane Lane, changed []string) string {
	if req.Scope != ScopeCheck || len(changed) == 0 {
		return ""
	}
	for _, p := range changed {
		if !slices.ContainsFunc(lane.SkipWhenOnly, func(glob string) bool {
			ok, _ := pathkey.Glob(glob, p)
			return ok
		}) {
			return ""
		}
	}
	note := "only skip_when_only paths changed (" + changed[0]
	if len(changed) > 1 {
		note += fmt.Sprintf(", +%d", len(changed)-1)
	}
	return note + ")"
}

// reportsWithCoveragePy says whether some argv runs coverage.py's reporting:
// the word coverage, and after it in the same argv one of its report commands.
func reportsWithCoveragePy(argvs [][]string) bool {
	return slices.ContainsFunc(argvs, func(argv []string) bool {
		i := slices.Index(argv, "coverage")
		return i >= 0 && slices.ContainsFunc(argv[i+1:], func(a string) bool {
			return slices.Contains([]string{"report", "xml", "json", "html", "lcov"}, a)
		})
	})
}

const placeholderSolution = "{solution}"

// solutionIn is the one .sln or .slnx file in dir, "" with none or several:
// dotnet then picks the folder's project itself, or names the choice.
func solutionIn(dir string) string {
	entries, _ := os.ReadDir(dir)
	var found []string
	for _, e := range entries {
		if ext := filepath.Ext(e.Name()); !e.IsDir() && (ext == ".sln" || ext == ".slnx") {
			found = append(found, e.Name())
		}
	}
	if len(found) != 1 {
		return ""
	}
	return found[0]
}

// argSep joins the arguments one placeholder stands for; expand splits them,
// so a path holding a space stays one argument.
const argSep = "\x00"

// phpDefaults fills the placeholders of the arguments PHP_CodeSniffer and
// PHPStan take where the project has no configuration for them: given there,
// they would override what the configuration says. Each tool is looked for
// where it looks itself: PHP_CodeSniffer from dir upwards, PHPStan in dir.
// sources is false where PHPStan has neither a configuration nor sources to
// be named.
func phpDefaults(dir string) (pairs []string, sources bool) {
	pairs = []string{"{phpcs-standard}", "", "{phpcs-files}", "", "{phpstan-defaults}", ""}
	if !configUp(dir, ".phpcs.xml", "phpcs.xml", ".phpcs.xml.dist", "phpcs.xml.dist") {
		pairs[1], pairs[3] = "--standard=PSR12", strings.Join([]string{"--extensions=php", "--ignore=*/vendor/*", "."}, argSep)
	}
	if slices.ContainsFunc([]string{"phpstan.neon", "phpstan.neon.dist", "phpstan.dist.neon"}, func(n string) bool { return exists(filepath.Join(dir, n)) }) {
		return pairs, true
	}
	paths := autoloadPaths(dir)
	if len(paths) == 0 && exists(filepath.Join(dir, "src")) {
		paths = []string{"src"}
	}
	pairs[5] = strings.Join(append([]string{"--level=max"}, paths...), argSep)
	return pairs, len(paths) > 0
}

// autoloadPaths are the directories and files composer.json loads the
// project's own classes from (autoload; autoload-dev holds the tests), those
// inside dir that exist, sorted. The root itself is left out: it holds vendor/.
func autoloadPaths(dir string) []string {
	var c struct {
		Autoload struct {
			PSR4     map[string]any `json:"psr-4"`
			PSR0     map[string]any `json:"psr-0"`
			Classmap []string       `json:"classmap"`
		} `json:"autoload"`
	}
	data, _ := os.ReadFile(filepath.Join(dir, "composer.json"))
	if json.Unmarshal(data, &c) != nil {
		return nil
	}
	named := slices.Clone(c.Autoload.Classmap)
	// A namespace maps to one path or to a list of them.
	for _, v := range slices.Concat(slices.Collect(maps.Values(c.Autoload.PSR4)), slices.Collect(maps.Values(c.Autoload.PSR0))) {
		switch v := v.(type) {
		case string:
			named = append(named, v)
		case []any:
			for _, s := range v {
				if s, ok := s.(string); ok {
					named = append(named, s)
				}
			}
		}
	}
	var out []string
	for _, p := range named {
		p = path.Clean(p)
		if p != "." && filepath.IsLocal(filepath.FromSlash(p)) && exists(filepath.Join(dir, filepath.FromSlash(p))) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// The pinned tools of the web stacks, run where the project has none of its
// own. stylelint moves with its shared configuration, whose major names the
// stylelint it accepts as a peer.
const (
	pinHTMLValidate = "npx --yes html-validate@11.21.1"
	pinHTMLHint     = "npx --yes htmlhint@1.9.2"
	pinStylelint    = "npx --yes -p stylelint@18.0.0 -p stylelint-config-standard-scss@18.0.0 stylelint"
)

// pagesMark holds the place of {html-files} in an argv until batchArgv
// spreads the pages over as many commands as their length needs.
const pagesMark = "\x01pages"

// maxCommandLine bounds one command joined with spaces: on Windows npx is
// npx.cmd, which runs through cmd.exe and its 8191 characters, so the bound
// leaves room for the quotes and the wrapper. It holds on every platform.
const maxCommandLine = 8000

// stylelintConfigs are the files stylelint's configuration search finds,
// cosmiconfig's defaults for the name stylelint; a package.json counts only
// with a "stylelint" key.
var stylelintConfigs = []string{
	".stylelintrc", ".stylelintrc.json", ".stylelintrc.yaml", ".stylelintrc.yml",
	".stylelintrc.js", ".stylelintrc.ts", ".stylelintrc.cjs", ".stylelintrc.mjs",
	".config/stylelintrc", ".config/stylelintrc.json", ".config/stylelintrc.yaml", ".config/stylelintrc.yml",
	".config/stylelintrc.js", ".config/stylelintrc.ts", ".config/stylelintrc.cjs", ".config/stylelintrc.mjs",
	"stylelint.config.js", "stylelint.config.ts", "stylelint.config.cjs", "stylelint.config.mjs",
}

// webDefaults fills the placeholders of the html and css stacks that cmds
// name. A tool is the project's, installed in node_modules/.bin of dir or a
// directory above it up to the root, else the pinned one; stylelint is the
// project's only beside the project's configuration, since loomux's default
// extends the shared configuration npx installs beside the pinned one. The
// configuration is looked for from the edited file's directory, else from
// dir. pages are the area's pages {html-files} stands for. A note says why
// the lane cannot run.
func webDefaults(env PlanEnv, cmds []string, dir, file string) (pairs, pages []string, note string) {
	names := func(p string) bool {
		return slices.ContainsFunc(cmds, func(c string) bool { return strings.Contains(c, p) })
	}
	start := dir
	if file != "" {
		start = filepath.Join(env.Root, filepath.FromSlash(path.Dir(file)))
	}
	configured := names("{stylelint") && stylelintConfigured(start)
	pairs = []string{
		"{html-validate}", nodeTool(env, dir, "html-validate", pinHTMLValidate),
		"{htmlhint}", nodeTool(env, dir, "htmlhint", pinHTMLHint),
		"{stylelint}", strings.Join(strings.Fields(pinStylelint), argSep),
		"{stylelint-config}", "",
		"{css-files}", cssFiles(),
		"{html-files}", pagesMark,
	}
	if configured {
		pairs[5] = nodeTool(env, dir, "stylelint", pinStylelint)
	} else {
		pairs[7] = "--config" + argSep + StylelintConfig()
	}
	// The default configuration is SCSS, which reads neither Less nor the
	// indented syntax.
	if ext := path.Ext(file); names("{stylelint-config}") && !configured && (ext == ".less" || ext == ".sass") {
		return nil, nil, "no stylelint configuration for " + ext
	}
	if names("{html-files}") {
		if pages = areaFiles(dir, ".html", ".htm"); len(pages) == 0 {
			return nil, nil, "none found: *.html, *.htm"
		}
	}
	return pairs, pages, ""
}

// nodeTool is the command of tool: npx on the project's installed one, else
// the pinned command.
func nodeTool(env PlanEnv, dir, tool, pinned string) string {
	if env.found(dir, []string{"node_modules/.bin/" + tool}) {
		return "npx" + argSep + tool
	}
	return strings.Join(strings.Fields(pinned), argSep)
}

// cssFiles is what stylelint is named in place of a list, as PHP_CodeSniffer
// is: its glob, without the directories a walk prunes and without minified
// stylesheets. Its glob passes dot directories by itself.
func cssFiles() string {
	args := []string{"--allow-empty-input"}
	for _, d := range corpus.PruneDirs() {
		args = append(args, "--ignore-pattern", "**/"+d+"/**")
	}
	return strings.Join(append(args, "--ignore-pattern", "**/*.min.css", "**/*.{css,scss}"), argSep)
}

// stylelintConfigured says whether stylelint finds a configuration of the
// project from dir upwards.
func stylelintConfigured(dir string) bool {
	for {
		var pkg map[string]json.RawMessage
		data, _ := os.ReadFile(filepath.Join(dir, "package.json"))
		if json.Unmarshal(data, &pkg) == nil && len(pkg["stylelint"]) > 0 && string(pkg["stylelint"]) != "null" ||
			slices.ContainsFunc(stylelintConfigs, func(n string) bool { return exists(filepath.Join(dir, n)) }) {
			return true
		}
		up := filepath.Dir(dir)
		if up == dir {
			return false
		}
		dir = up
	}
}

// shellFiles fills the placeholders of the shell stack that cmds name: each
// stands for the files shellcheck or bats is named, neither of which leaves
// a directory out by itself. lists holds them by their mark; a note says that
// there are none.
func shellFiles(cmds []string, dir string) (pairs []string, lists map[string][]string, note string) {
	lists = map[string][]string{}
	for _, p := range []struct {
		name string
		exts []string
	}{{"{shell-files}", []string{".bash", ".bats", ".sh"}}, {"{bats-files}", []string{".bats"}}} {
		if !slices.ContainsFunc(cmds, func(c string) bool { return strings.Contains(c, p.name) }) {
			continue
		}
		files := areaFiles(dir, p.exts...)
		if len(files) == 0 {
			return nil, nil, "none found: *" + strings.Join(p.exts, ", *")
		}
		mark := "\x01" + p.name
		pairs, lists[mark] = append(pairs, p.name, mark), files
	}
	return pairs, lists, ""
}

// areaFiles are the files under dir with one of exts, relative with forward
// slashes and sorted, outside every directory a walk prunes and every nested
// repository: a submodule, such as Bats' helper libraries, is not the
// project's to check.
func areaFiles(dir string, exts ...string) []string {
	var out []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && p != dir && (corpus.SkipSegment(d.Name()) || exists(filepath.Join(p, ".git"))) {
			return filepath.SkipDir
		}
		if err == nil && !d.IsDir() && slices.Contains(exts, strings.ToLower(filepath.Ext(p))) {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(out)
	return out
}

// batchArgv puts files into argv at index at, as many per command as keep it
// within limit characters joined with spaces; a file too long for any
// command still gets one of its own.
func batchArgv(argv []string, at int, files []string, limit int) [][]string {
	head, tail := argv[:at], argv[at:]
	base := len(strings.Join(argv, " "))
	var out [][]string
	for len(files) > 0 {
		n, size := 1, base+1+len(files[0])
		for n < len(files) && size+1+len(files[n]) <= limit {
			size += 1 + len(files[n])
			n++
		}
		out = append(out, slices.Concat(head, files[:n], tail))
		files = files[n:]
	}
	return out
}

// sqlDialect says whether a sqlfluff configuration in dir or a directory
// above it names a dialect, without which sqlfluff refuses to run.
//
// shortcut: a dialect only a comment in each file or the user's own
// configuration names is not seen; read those too if a project relies on one.
func sqlDialect(dir string) bool {
	for {
		for _, name := range []string{".sqlfluff", "pyproject.toml", "setup.cfg", "tox.ini", "pep8.ini"} {
			data, _ := os.ReadFile(filepath.Join(dir, name))
			if namesDialect(string(data)) {
				return true
			}
		}
		up := filepath.Dir(dir)
		if up == dir {
			return false
		}
		dir = up
	}
}

// namesDialect says whether sqlfluff's core section of an INI file or of
// pyproject.toml sets a dialect.
func namesDialect(config string) bool {
	core := false
	for _, line := range strings.Split(config, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			core = line == "[sqlfluff]" || line == "[tool.sqlfluff.core]"
			continue
		}
		if i := strings.IndexAny(line, "=:"); core && i > 0 && strings.TrimSpace(line[:i]) == "dialect" {
			value := strings.Trim(strings.TrimSpace(line[i+1:]), "\"'")
			return value != "" && value != "None"
		}
	}
	return false
}

// configUp says whether one of names lies in dir or a directory above it.
func configUp(dir string, names ...string) bool {
	for {
		if slices.ContainsFunc(names, func(n string) bool { return exists(filepath.Join(dir, n)) }) {
			return true
		}
		up := filepath.Dir(dir)
		if up == dir {
			return false
		}
		dir = up
	}
}

const placeholderGradle = "{gradle}"

// wrapperName is the Gradle wrapper a build runs on this system: the shell
// script is no program on Windows.
func wrapperName() string {
	return map[bool]string{true: "gradlew.bat", false: "gradlew"}[runtime.GOOS == "windows"]
}

// gradleIn is the wrapper in dir by its absolute path, since a bare name is
// looked up on the PATH only, or gradle from the PATH without one.
func gradleIn(dir string) string {
	if w := filepath.Join(dir, wrapperName()); exists(w) {
		return w
	}
	return "gradle"
}

// expand splits a command and fills the placeholders of each argument, the
// tools of the lane's stack included (toolArg); the argv is new, so the lane
// it came from stays as the presets hold it.
func expand(command string, repl *strings.Replacer, tools map[string]string) ([]string, error) {
	words, err := shellwords.Split(command)
	if err != nil {
		return nil, err
	}
	argv := make([]string, 0, len(words))
	for i, a := range words {
		a, keep := toolArg(a, tools)
		if !keep {
			continue
		}
		if repl != nil {
			// A placeholder that stands alone and names nothing, such as
			// {solution} in a folder without one, leaves no argument.
			if a = repl.Replace(a); a == "" && words[i] != "" {
				continue
			}
		}
		argv = append(argv, strings.Split(a, argSep)...)
	}
	return argv, nil
}

// settle ties a job to the predecessor its after names, when that runs in
// this plan and writes what the job reads. Otherwise the job measures by
// itself, and without a measure step a job that reads coverage has nothing
// to read. A predecessor switched off counts as not requested: it would
// measure nothing, while one that found no tests still hands on its state.
func settle(jobs []Job, links []link, i int, req Request, env PlanEnv) error {
	job, l := &jobs[i], links[i]
	if job.Pre != "" || l.after == "" {
		return nil
	}
	note := "`" + l.after + "` did not run and there is no measure step"
	needs := slices.Concat(l.reads, l.hidden)
	if slices.Contains(req.Kinds, l.after) {
		for j, p := range jobs {
			if p.Kind != l.after || p.Stack != job.Stack || p.Area != job.Area {
				continue
			}
			// A lane that sat this run out is still the one a reading lane
			// follows: it hands its not-applicable on instead of letting a
			// measure step run the suite it skipped. A lane that only orders
			// after it has nothing to inherit and runs.
			if p.Skipped && len(needs) > 0 {
				job.After, job.Reads, job.Consumes = j, l.reads, true
				return nil
			}
			if p.Pre == StateNotApplicable {
				continue
			}
			if p.Pre != "" || writesAny(p, links[j], needs) {
				job.After, job.Reads, job.Consumes = j, l.reads, len(needs) > 0
				return nil
			}
			note = "`" + l.after + "` does not write what this lane reads and there is no measure step"
		}
	}
	if l.measure != "" {
		godot := l.godot
		if godot == "" && strings.Contains(l.measure, placeholderGodot) {
			bin, pre, note := env.godotFor(job.Dir)
			if pre != "" {
				job.Pre, job.Note = pre, note
				return nil
			}
			godot = bin
		}
		argv, err := expand(l.measure, l.replacer(godot), l.tools)
		if err != nil {
			return err
		}
		job.Measure, job.Reads = argv, l.reads
		return nil
	}
	if len(needs) > 0 {
		job.Pre, job.Note = StateFailed, note
	}
	return nil
}

// writesAny says whether a planned job writes one of paths: it runs its
// measuring form, or its argv names the path. The environment does not
// count, since every Python lane carries COVERAGE_FILE, measuring or not.
// With nothing to read, any predecessor will do: the order is all it gives.
func writesAny(p Job, pl link, paths []string) bool {
	if len(paths) == 0 || pl.measuring {
		return true
	}
	args := slices.Concat(p.Argvs...)
	return slices.ContainsFunc(paths, func(path string) bool {
		return slices.ContainsFunc(args, func(a string) bool { return strings.Contains(a, path) })
	})
}

// rescanRoot is the --root argument `loomux godot rescan` takes for an area:
// none for the checkout root itself.
func rescanRoot(area string) string {
	if area == "." {
		return ""
	}
	return " --root " + area
}
