// Package sourceset is the file set a graph build looks at, and the stat
// metadata a freshness probe needs.
//
// It is a package of its own and not a part of the extractor, for the reason
// the original gives (src/graph/source-files.ts): the probe has to enumerate
// exactly the same files as the build, and importing the builder to learn them
// would tie the hook path to the parser. Two enumerations that can drift are
// two answers to "did anything change".
//
// The same reason keeps the list of extensions here rather than asking
// extract/all for it: all imports every language's extractor, and the probe
// runs on the hook path. The copy cannot drift unnoticed -- all's own test
// compares its Extensions with this package's.
//
// Ported from src/graph/source-files.ts and src/ingest/fs.ts (MIT; origin under
// "Ported sources" in NOTICE.md).
package sourceset

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/xidus90/loomux/internal/code/corpus"
)

// maxFileBytes is where a hand-written file stops. Above it a file is
// generated or vendored in practice; one repository indexed 4,484 files of
// vendored code against 121 written by hand, and queries slowed enough that a
// hook's budget could no longer hold them.
const maxFileBytes = 1_000_000

// extensions are the extensions of every extracted language, dot included,
// matched exactly: x.GO is no Go file to the Go toolchain, so it is none to
// the graph either. .cs is C#. .c++, .cc, .cpp, .cxx, .h, .h++, .hh, .hpp,
// .hxx, .inl, .ipp and .tpp are C++; .c is not, the graph leaves C alone. .java
// is Java, .php PHP, .rs Rust. .js, .mjs, .cjs and .jsx are JavaScript, .ts,
// .mts, .cts and .tsx TypeScript. .html and .htm are HTML, .vue is Vue,
// .svelte Svelte. .css
// is CSS and .scss SCSS; the indented .sass and .less are not read. .sh and
// .bash are shell scripts, .sql SQL. .godot, .tres and .tscn are the
// project file, resources and scenes of a Godot project, read with its
// scripts, and .uid the uid Godot 4.4 keeps beside a script. A literal and
// nothing parsed: see the package comment for why it is not taken from
// extract/all.
var extensions = []string{
	".bash", ".c++", ".cc", ".cjs", ".cpp", ".cs", ".css", ".cts", ".cxx", ".gd", ".go", ".godot", ".h", ".h++", ".hh", ".hpp", ".htm", ".html", ".hxx",
	".inl", ".ipp", ".java", ".js", ".jsx", ".mjs", ".mts", ".php", ".py", ".rs", ".scss", ".sh", ".sql", ".svelte", ".tpp", ".tres", ".ts", ".tscn", ".tsx", ".uid", ".vue",
}

// Extensions is a copy of the extensions the walk takes, so no caller can
// change what the next walk looks at.
func Extensions() []string {
	return slices.Clone(extensions)
}

// SourceFile is one file of the set, with what a freshness probe compares.
type SourceFile struct {
	Abs   string
	Rel   string
	Size  int64
	MTime int64
}

// List returns the repo-relative paths of the source files of every extracted
// language a build looks at, sorted in byte order.
func List(root string) ([]string, error) {
	files, err := Stat(root)
	if err != nil {
		return nil, err
	}
	rels := make([]string, 0, len(files))
	for _, f := range files {
		rels = append(rels, f.Rel)
	}
	return rels, nil
}

// Stat returns the file set with each file's size and modification time.
//
// The enumeration is corpus.Walk's with git's ignore rules, the same walk the
// search index uses; the filter (FromListing) is the graph's: nothing git
// ignores, the extensions, one megabyte, and no file below a pruned directory
// segment. A dot directory never reaches the filter, because the walk does not
// enter one. Outside a git repository nothing is ignored.
//
// The rules come from the search corpus record while its ignore sources
// stand (corpus.StandingRules): a probe runs before every graph question, and
// asking git costs one process per question asked of it, about 70 ms each on
// Windows. Otherwise they come from git.
//
// A file that vanishes between the walk and the stat is dropped rather than
// reported: the next probe will see the same thing and call it removed.
//
// It is a variable so a test of another package can count the graph's walks
// of one call.
var Stat = stat

func stat(root string) ([]SourceFile, error) {
	rules, ok := corpus.StandingRules(root)
	if !ok {
		var err error
		if rules, _, err = corpus.Load(root); err != nil {
			return nil, err
		}
	}
	var m corpus.Matcher
	if rules != nil {
		m = rules
	}
	listing, err := corpus.Walk(root, m)
	if err != nil {
		return nil, err
	}
	return FromListing(listing), nil
}

// FromListing is Stat's filter over a walk the caller already ran, for a
// caller whose walk serves another probe too. The walk must have run with the
// ignore rules: an Entry's Ignored flag drops it, a walk without rules sets
// none.
func FromListing(l corpus.Listing) []SourceFile {
	out := make([]SourceFile, 0, len(l.Entries))
	for _, e := range l.Entries {
		if e.Ignored || !slices.Contains(extensions, filepath.Ext(e.Abs)) {
			continue
		}
		if e.Size > maxFileBytes || minified(e.Rel) {
			continue
		}
		if hasPrunedSegment(e.Rel) {
			continue
		}
		out = append(out, SourceFile{Abs: e.Abs, Rel: e.Rel, Size: e.Size, MTime: e.MTime})
	}
	return out
}

// minified names a minified bundle, app.min.js or site.min.css: generated,
// yet often under the size limit, and seconds of parsing into parse errors
// (a 280 KB d3.min.js took 2 s and gave 16).
func minified(rel string) bool {
	return slices.ContainsFunc([]string{".min.js", ".min.mjs", ".min.cjs", ".min.css"}, func(s string) bool { return strings.HasSuffix(rel, s) })
}

// hasPrunedSegment reports whether a repo-relative path has a directory
// segment the graph never descends into. Only pruneDirs count: a dot directory
// is already absent from the walk, and a file named like one is a file.
func hasPrunedSegment(rel string) bool {
	for _, segment := range strings.Split(rel, "/") {
		if corpus.PrunedDir(segment) {
			return true
		}
	}
	return false
}

// SkipDir reports whether a directory of this name is walked.
//
// Every dot directory is skipped wholesale -- .git, .github, .loomux and the
// state the graph itself writes into it. That last one matters: a graph that
// indexed its own output would grow on every build.
//
// Exported so every directory walk this package's callers run agrees with
// this one on what counts as source: internal/code/query's moduleFiles walks
// with it, so a module file under testdata/ stays out of resolution like the
// sources beside it. The list itself lives in
// corpus.pruneDirs and is shared with the search index's walk; only this
// predicate is anyone else's business.
func SkipDir(name string) bool {
	return corpus.SkipSegment(name)
}
