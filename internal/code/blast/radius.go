package blast

import (
	"maps"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/xidus90/loomux/internal/code/diff"
	"github.com/xidus90/loomux/internal/code/model"
)

// Signal says whether a test that reaches a changed area changed with it.
type Signal string

const (
	// SignalChanged: a test file that reaches the area is part of the diff.
	SignalChanged Signal = "changed"
	// SignalStale: test files reach the area, none of them is in the diff.
	SignalStale Signal = "stale"
	// SignalNone: no test file reaches the area.
	SignalNone Signal = "none"
	// SignalNA: the area is a test file itself, or no seed is behaviour.
	SignalNA Signal = "na"
)

// The caps on quoted diff lines, the original's MAX_EVIDENCE and MAX_LINES.
const (
	MaxEvidence      = 4
	MaxEvidenceLines = 6
)

// Seed is a node a changed file's hunks touch, with its incoming walk edges.
type Seed struct {
	Node     *model.Node `json:"node"`
	InDegree int         `json:"in_degree"`
}

// Area is one changed file: what it seeds and the test signal for it.
type Area struct {
	Path   string      `json:"path"`
	Status diff.Status `json:"status"`
	Seeds  []Seed      `json:"seeds"`
	Signal Signal      `json:"signal"`
	Tests  []string    `json:"tests,omitempty"`
}

// RadiusHit is a node some changed file's walk reached.
type RadiusHit struct {
	Hit
	From []string `json:"from"` // changed files whose walk reached it
}

// Evidence quotes the diff lines inside one changed symbol.
type Evidence struct {
	Node  *model.Node `json:"node"`
	Lines []string    `json:"lines"`
	More  int         `json:"more,omitempty"`
}

// Report is the blast radius of a whole diff.
type Report struct {
	Areas        []Area      `json:"areas"`
	Hits         []RadiusHit `json:"hits"`
	Deleted      []string    `json:"deleted,omitempty"`
	Unindexed    []string    `json:"unindexed,omitempty"`
	Evidence     []Evidence  `json:"evidence,omitempty"`
	MoreEvidence int         `json:"more_evidence,omitempty"`
}

// Radius is the blast radius of a change: per changed file the symbols its
// hunks touch, what reaches them, and whether a test that reaches them
// changed too. withheld are paths of the same diff the caller keeps out of
// the report: they count as changed for the test signal and are neither
// areas, walked nor quoted.
//
// Ported from src/blast/blast.ts (MIT; origin under "Ported sources" in
// NOTICE.md), with the corrections of the G4 delta (among the working papers
// of the archive release `archive/parity-recordings`): the file node is a seed
// only when no symbol was hit, and it is walked as itself, not expanded.
func Radius(g *model.Graph, x *Index, changed []diff.File, withheld []string, depth Depth) Report {
	spans := model.FileSpans(g)
	files := map[string]*model.Node{}
	for i := range g.Nodes {
		if g.Nodes[i].Kind == model.KindFile {
			files[g.Nodes[i].Path] = &g.Nodes[i]
		}
	}
	inDiff := map[string]bool{}
	hunks := map[string][]diff.Hunk{}
	for _, f := range changed {
		inDiff[f.Path] = true
		hunks[f.Path] = f.Hunks
	}
	for _, p := range withheld {
		inDiff[p] = true
	}
	rep := Report{}
	hitAt := map[model.NodeID]int{}
	var evidenceSeeds []evidenceSeed
	for _, f := range changed {
		// The status decides, not the range: git reports a deleted file's
		// hunk as the line 1-1 like any other pure deletion.
		if f.Status == diff.Deleted {
			rep.Deleted = append(rep.Deleted, f.Path)
			continue
		}
		fileNode := files[f.Path]
		if fileNode == nil {
			rep.Unindexed = append(rep.Unindexed, f.Path)
			continue
		}
		seeds := seedsOf(spans[f.Path], f.Hunks)
		if len(seeds) == 0 {
			seeds = []*model.Node{fileNode}
		} else {
			for _, s := range seeds {
				evidenceSeeds = append(evidenceSeeds, evidenceSeed{s, f.Hunks})
			}
		}
		area := Area{Path: f.Path, Status: f.Status}
		ids := make([]model.NodeID, len(seeds))
		for i, s := range seeds {
			ids[i] = s.ID
			area.Seeds = append(area.Seeds, Seed{Node: s, InDegree: x.InDegree(s.ID)})
		}
		area.Signal, area.Tests = signal(x, f.Path, seeds, inDiff, hunks)
		rep.Areas = append(rep.Areas, area)
		for _, h := range x.Reach(ids, In, depth) {
			if h.Node == nil {
				continue
			}
			if i, seen := hitAt[h.ID]; seen {
				switch prev := &rep.Hits[i]; {
				case h.Depth < prev.Depth:
					prev.Depth, prev.Relation, prev.Inferred = h.Depth, h.Relation, h.Inferred
				case h.Depth == prev.Depth && prev.Inferred && !h.Inferred:
					prev.Relation, prev.Inferred = h.Relation, false
				}
				if !slices.Contains(rep.Hits[i].From, f.Path) {
					rep.Hits[i].From = append(rep.Hits[i].From, f.Path)
				}
				continue
			}
			hitAt[h.ID] = len(rep.Hits)
			rep.Hits = append(rep.Hits, RadiusHit{Hit: h, From: []string{f.Path}})
		}
	}
	sort.SliceStable(rep.Hits, func(i, j int) bool { return rep.Hits[i].Depth < rep.Hits[j].Depth })
	rep.Evidence, rep.MoreEvidence = evidence(evidenceSeeds)
	return rep
}

// seedsOf is the innermost symbols every hunk touches, each once, in the
// order the hunks meet them.
func seedsOf(spans []model.SymbolSpan, hunks []diff.Hunk) []*model.Node {
	var out []*model.Node
	seen := map[model.NodeID]bool{}
	for _, h := range hunks {
		for _, n := range model.Innermost(spans, h.From, h.To) {
			if !seen[n.ID] {
				seen[n.ID] = true
				out = append(out, n)
			}
		}
	}
	return out
}

// signal says whether a test covers the area and changed with it. The walk
// to the tests is always the closure: a test that reaches through a helper
// still reaches.
//
// A test file counts as changed when its path is in the diff. A test node in a
// production file counts only when a hunk of that file touches its span; a path
// without hunks (withheld, or listed with none) counts whole.
func signal(x *Index, path string, seeds []*model.Node, inDiff map[string]bool, hunks map[string][]diff.Hunk) (Signal, []string) {
	if IsTestPath(path) {
		return SignalNA, nil
	}
	var ids []model.NodeID
	for _, s := range seeds {
		if s.Test {
			continue
		}
		// Behaviour is a function or a method; a Go type has no test that
		// calls it. A Python class seed falls under the same rule, and that
		// is an open gap rather than a choice: a constructor call reaches a
		// class that defines no __init__ itself, yet a change to such a
		// class, or to a class attribute, gets na and passes blast-audit.
		if s.Kind == "function" || s.Kind == "method" {
			ids = append(ids, s.ID)
		}
	}
	if len(ids) == 0 {
		return SignalNA, nil
	}
	set := map[string]bool{}
	touched := false
	for _, h := range x.Reach(ids, In, All) {
		if !IsTestNode(h.Node) {
			continue
		}
		set[h.Node.Path] = true
		touched = touched || testChanged(h.Node, inDiff, hunks[h.Node.Path])
	}
	switch tests := slices.Sorted(maps.Keys(set)); {
	case len(tests) == 0:
		return SignalNone, nil
	case touched:
		return SignalChanged, tests
	default:
		return SignalStale, tests
	}
}

// testChanged says whether the diff changed the test node n: a node of a test
// file with the file, an inline one only where a hunk touches its span.
func testChanged(n *model.Node, inDiff map[string]bool, hunks []diff.Hunk) bool {
	if !inDiff[n.Path] {
		return false
	}
	from, to, ok := n.Span.Lines()
	if IsTestPath(n.Path) || len(hunks) == 0 || !ok {
		return true
	}
	return slices.ContainsFunc(hunks, func(h diff.Hunk) bool { return h.To >= from && h.From <= to })
}

// IsTestNode reports whether n is test code: its file is a test file, or the
// extractor marked the node itself.
func IsTestNode(n *model.Node) bool { return n != nil && (n.Test || IsTestPath(n.Path)) }

type evidenceSeed struct {
	node  *model.Node
	hunks []diff.Hunk
}

// evidence quotes the hunks inside the first MaxEvidence seeds' spans.
func evidence(seeds []evidenceSeed) ([]Evidence, int) {
	var out []Evidence
	for i, s := range seeds {
		if i == MaxEvidence {
			return out, len(seeds) - MaxEvidence
		}
		// Every seed came out of Innermost over FileSpans, which keeps only
		// nodes whose span reads, so the ok is always true here.
		from, to, _ := s.node.Span.Lines()
		var lines []string
		for _, h := range s.hunks {
			if h.To >= from && h.From <= to {
				lines = append(lines, h.Lines...)
			}
		}
		e := Evidence{Node: s.node, Lines: lines}
		if len(lines) > MaxEvidenceLines {
			e.Lines, e.More = lines[:MaxEvidenceLines], len(lines)-MaxEvidenceLines
		}
		out = append(out, e)
	}
	return out, 0
}

// IsTestPath reports whether p, a slash path relative to the root, is a test
// file by its language's own convention. The extension picks the language and
// matches exactly, as the source set does. Go: the _test.go suffix the go tool
// compiles only for tests. Python: test_*.py and *_test.py (pytest's default
// collection), tests.py (Django's app template, and a name unittest's
// test*.py finds), conftest.py (pytest's fixtures), and every file under a
// directory tests/ or test/ (the helpers beside the tests). GDScript: *_test.gd,
// and every file under a directory test/ or tests/ (gdUnit4's default lookup
// folder); a scene (.tscn) or resource (.tres) counts under those folders
// alone, and project.godot never does. C#: *Tests.cs and *Test.cs, a directory
// ending in .Test or .Tests (a .NET test project), and every file under a
// directory Tests/ or Test/, in any case. C++: see isCppTestPath. Java:
// every file under src/test/ (Maven's and Gradle's test source root), and
// *Test.java, *Tests.java, *TestCase.java, *IT.java and Test*.java (what
// Surefire and Failsafe run), case as written. PHP: *Test.php (what PHPUnit
// runs), case as written, and every file under a directory tests/ or test/,
// in any case. JavaScript and TypeScript: *.test.* and *.spec.* (what Jest
// and Vitest run), and every file under a directory __tests__/, test/ or
// tests/, case as written. Rust: every file under a directory tests/ or
// benches/ (Cargo's integration test and benchmark targets), and a file named
// tests.rs or test.rs (the out-of-line `mod tests;`); unit tests inside a
// production file are marked on the node instead (model.Node.Test). Shell:
// test_* and *_test, and every file under a directory test/ or tests/ (what
// a Bats suite loads, test_helper.bash say). SQL: every file under a directory
// test/ or tests/, case as written (where pgTAP, Supabase and dbt keep them).
func IsTestPath(p string) bool {
	switch path.Ext(p) {
	case ".rs":
		base := path.Base(p)
		return base == "tests.rs" || base == "test.rs" || underDir(p, "tests") || underDir(p, "benches")
	case ".go":
		return strings.HasSuffix(p, "_test.go")
	case ".py":
		base := path.Base(p)
		return strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py") ||
			base == "tests.py" || base == "conftest.py" || underDir(p, "tests") || underDir(p, "test")
	case ".gd":
		// gdUnit4 looks for suites under test/ by default; a project that
		// moves its test_lookup_folder in project.godot is not followed, this
		// predicate sees a path and no project.
		return strings.HasSuffix(p, "_test.gd") || underDir(p, "test") || underDir(p, "tests")
	case ".cs":
		// *Tests.cs and *Test.cs are the xUnit, NUnit and MSTest file names;
		// a project named Game.Tests holds nothing but tests, whatever its
		// files are called.
		return strings.HasSuffix(p, "Tests.cs") || strings.HasSuffix(p, "Test.cs") || underTestDir(p)
	case ".cpp", ".cc", ".cxx", ".c++", ".hpp", ".hh", ".hxx", ".h++", ".h", ".inl", ".ipp", ".tpp":
		return isCppTestPath(p)
	case ".java":
		stem := strings.TrimSuffix(path.Base(p), ".java")
		return strings.HasPrefix(p, "src/test/") || strings.Contains(p, "/src/test/") || strings.HasPrefix(stem, "Test") ||
			strings.HasSuffix(stem, "Test") || strings.HasSuffix(stem, "Tests") || strings.HasSuffix(stem, "TestCase") || strings.HasSuffix(stem, "IT")
	case ".php":
		dirs := strings.Split(path.Dir(p), "/")
		return strings.HasSuffix(p, "Test.php") || slices.ContainsFunc(dirs, func(s string) bool {
			return strings.EqualFold(s, "test") || strings.EqualFold(s, "tests")
		})
	case ".js", ".mjs", ".cjs", ".jsx", ".ts", ".mts", ".cts", ".tsx", ".vue", ".svelte":
		base := path.Base(p)
		return strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") ||
			underDir(p, "__tests__") || underDir(p, "test") || underDir(p, "tests")
	case ".sh", ".bash":
		base := path.Base(p)
		return strings.HasPrefix(base, "test_") || strings.HasSuffix(strings.TrimSuffix(base, path.Ext(base)), "_test") ||
			underDir(p, "test") || underDir(p, "tests")
	case ".sql", ".tscn", ".tres":
		// A scene or resource under the test folders is a fixture of the suites.
		return underDir(p, "test") || underDir(p, "tests")
	}
	return false
}

// isCppTestPath reports whether slash path p, a C++ file, is a test: its stem
// is test_*, *_test, *_tests, *Test or *Tests (GoogleTest, Catch2 and doctest
// projects name files so), or a directory above it is test, tests or
// unittest, in any case. Contest.cpp and latest_version.cpp match neither.
func isCppTestPath(p string) bool {
	base := path.Base(p)
	stem := strings.TrimSuffix(base, path.Ext(base))
	if strings.HasPrefix(stem, "test_") {
		return true
	}
	for _, suffix := range []string{"_test", "_tests", "Test", "Tests"} {
		if strings.HasSuffix(stem, suffix) {
			return true
		}
	}
	segments := strings.Split(p, "/")
	return slices.ContainsFunc(segments[:len(segments)-1], func(s string) bool {
		return strings.EqualFold(s, "test") || strings.EqualFold(s, "tests") || strings.EqualFold(s, "unittest")
	})
}

// underTestDir reports whether a directory segment of slash path p is a .NET
// test folder: Tests or Test in any case (C# projects write Tests/), or a test
// project's name ending in .Test or .Tests.
func underTestDir(p string) bool {
	segments := strings.Split(p, "/")
	return slices.ContainsFunc(segments[:len(segments)-1], func(s string) bool {
		return strings.EqualFold(s, "tests") || strings.EqualFold(s, "test") ||
			strings.HasSuffix(s, ".Tests") || strings.HasSuffix(s, ".Test")
	})
}

// underDir reports whether slash path p lies below a directory named dir, at
// the root or deeper; a directory whose name merely ends in dir does not count.
func underDir(p, dir string) bool {
	return strings.HasPrefix(p, dir+"/") || strings.Contains(p, "/"+dir+"/")
}
