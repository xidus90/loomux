package compat

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
)

// Release is one version a source publishes, without a leading "v" or other
// decoration; Pre marks an alpha, beta, release candidate or dev build.
type Release struct {
	Version string
	Pre     bool
}

// Upstream answers the releases a source publishes, and for a runtime which
// of its major.minor versions are past end of support.
type Upstream interface {
	Releases(source string) ([]Release, error)
	EOL(runtime string) (map[string]bool, error)
}

// Finding is what the scout reports for a line, of one Kind:
//   - "new": a version newer than everything the line holds. Line is
//     <fixture>/<name>, or <fixture>@<stack>/<name> for a fixture several
//     stacks share, Version the new major.minor (the major for a pin of a
//     major), Probe the entry that would try it and TOML that entry as an
//     [[entry]] block, ready to paste into compat.toml.
//   - "pre": a pre-release of the next version of the runtime or of an npm
//     package. Version is the pre-release itself, the probe carries it as Pre
//     or in Packages, and TOML stays empty:
//     an entry proven only on a pre-release never goes into the list.
//   - "eol": a listed runtime version past end of support. Line is the
//     runtime, there is no probe and no TOML: the entries are to go.
type Finding struct {
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Line    string `json:"line"`
	Version string `json:"version"`
	Probe   *Entry `json:"probe,omitempty"`
	TOML    string `json:"toml"`
}

// IssueTitle is the title the finding's issue carries.
func IssueTitle(f Finding) string {
	if f.Kind == "eol" {
		return "compat: " + f.Line + " " + f.Version + " is past end of support"
	}
	return "compat: " + f.Line + " " + f.Version + " is out"
}

// preRe reads a pre-release the way the runtimes spell it: Go "1.28rc1" and
// "1.28beta1", Python "3.16.0a1", Godot "4.8-beta2", .NET "11.0.0-preview.7"
// and "11.0.0-rc.2", a C++ standard ISO has yet to publish "26-draft" (see
// cppReleases), a Java feature release with early-access builds only
// "28-ea", as actions/setup-java takes it, PHP "8.6.0RC5", an npm package
// "3.6.0-rc.20" or "5.0.0-next.272", the alpha of a Node line
// "27.0.0-alpha.0.0.0", which leads to the line, the major alone, and Bash
// "5.4-alpha", the one without a number.
// The Node form comes first: the general one would read it as 27.0.
// Compiled on first use: package start has an allocation budget (cmd/loomux
// start_test.go).
var preRe = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^(\d+)(?:\.0\.0-(alpha)\.(\d+)(?:\.\d+)*|\.(\d+)(?:\.\d+)?-?(dev|a|alpha|b|beta|preview|next|rc|RC)\.?(\d+)|\.(\d+)-(alpha|beta)|-draft|-ea)$`)
})

// parsePre reads the version a pre-release leads to, major.minor or, for a
// draft, an early access or a Node alpha, the major alone; anything else
// does not parse.
func parsePre(s string) ([]int, bool) {
	m := preRe().FindStringSubmatch(s)
	if m == nil {
		return nil, false
	}
	major, _ := strconv.Atoi(m[1]) // digits only, see parseVer
	digits := cmp.Or(m[4], m[7])
	if digits == "" {
		return []int{major}, true
	}
	minor, _ := strconv.Atoi(digits)
	return []int{major, minor}, true
}

// versionString writes v as the list spells a version: "1.28", "26".
func versionString(v []int) string {
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ".")
}

// preOrder ranks pre-releases of one major.minor: dev before alpha before
// beta (or preview, or next) before rc, then by number. s must parse with
// parsePre.
func preOrder(s string) []int {
	m := preRe().FindStringSubmatch(s)
	stage := map[string]int{"dev": 0, "a": 1, "alpha": 1, "b": 2, "beta": 2, "preview": 2, "next": 2, "rc": 3, "RC": 3}[cmp.Or(m[2], m[5], m[8])]
	n, _ := strconv.Atoi(cmp.Or(m[3], m[6]))
	return []int{stage, n}
}

const (
	// godot-builds holds the pre-releases too; godotengine/godot only the
	// stable ones.
	godotSource  = "https://api.github.com/repos/godotengine/godot-builds/releases?per_page=100"
	pythonSource = "https://www.python.org/api/v2/downloads/release/?is_published=true"
	// Without include=all go.dev lists only the maintained stable releases.
	goSource = "https://go.dev/dl/?mode=json&include=all"
	// The index holds one line per channel with its latest release, a
	// preview or release candidate while the channel has no stable one yet.
	dotnetSource   = "https://raw.githubusercontent.com/dotnet/core/main/release-notes/releases-index.json"
	githubReleases = "https://api.github.com/repos/%s/releases?per_page=100"
	// The feature releases Temurin builds, and the tip, the next one.
	adoptiumSource = "https://api.adoptium.net/v3/info/available_releases"
	// php.net answers the newest release of PHP 8 alone, and its release
	// candidates apart; HTTPUpstream reads both for phpSource.
	phpSource           = "https://www.php.net/releases/index.php?json&version=8"
	phpCandidatesSource = "https://www.php.net/release-candidates.php?format=json"
	// Every Node release, newest first, with the alpha of the next line.
	nodeSource = "https://nodejs.org/dist/index.json"
	// The channel manifests of Rust's stable release and of its beta, the
	// pre-release of the next stable; HTTPUpstream reads both for rustSource.
	rustSource     = "https://static.rust-lang.org/dist/channel-rust-stable.toml"
	rustBetaSource = "https://static.rust-lang.org/dist/channel-rust-beta.toml"
	// The directory of Bash's source archives, pre-releases among them.
	bashSource = "https://ftp.gnu.org/gnu/bash/"
	// eolSource covers go, python, godot, dotnet and php under those names,
	// java and node under eolProducts; python.org and Godot publish no machine-readable
	// end of support of their own.
	eolSource  = "https://endoflife.date/api/v1/products/%s"
	pypiSource = "https://pypi.org/pypi/%s/json"
	// crates.io lists every version of a crate, yanked ones flagged.
	cratesSource = "https://crates.io/api/v1/crates/%s"
	// The npm registry lists every version of a package, deprecated ones
	// with the reason.
	npmRegistry = "https://registry.npmjs.org/"
)

// cppSource names the C++ standards, which no one publishes in a form a
// program reads: HTTPUpstream answers it from cppReleases and never fetches
// it.
const cppSource = "iso:cpp"

// cppReleases are the published standards and the next one as a
// pre-release, until ISO publishes it; then it turns stable here and its
// entries go into the list by hand.
var cppReleases = []Release{{"17", false}, {"20", false}, {"23", false}, {"26-draft", true}}

var runtimeSources = map[string]string{"godot": godotSource, "python": pythonSource, "go": goSource, "dotnet": dotnetSource, "cpp": cppSource, "java": adoptiumSource, "php": phpSource, "node": nodeSource, "rust": rustSource, "bash": bashSource, "sqlfluff": "https://pypi.org/pypi/sqlfluff/json"}

// eolProducts are the endoflife.date products of runtimes it names
// otherwise: the list's Java is Eclipse Temurin.
var eolProducts = map[string]string{"java": "eclipse-temurin", "node": "nodejs"}

var addonRepos = map[string]string{
	"GUT":          "bitwes/Gut",
	"gdUnit4":      "godot-gdunit-labs/gdUnit4",
	"NanoCoverage": "IgorBayerl/nano-coverage-godot",
}

// companions are the sources a runtime's releases come with: the pre-releases
// a source lists apart from its stable ones.
var companions = map[string]string{phpSource: phpCandidatesSource, rustSource: rustBetaSource}

// togetherRuntimes are the runtimes whose every entry holds one version: a
// new stable moves the entries that only prove the graph with the one that
// runs the toolchain, where for other runtimes each syntax entry keeps the
// version whose syntax it proves.
var togetherRuntimes = map[string]bool{"rust": true}

// sourceOf is where the releases of a runtime, addon or tool come from.
func sourceOf(kind, name string) (string, error) {
	switch kind {
	case "runtime":
		if s, ok := runtimeSources[name]; ok {
			return s, nil
		}
	case "addon":
		if r, ok := addonRepos[name]; ok {
			return fmt.Sprintf(githubReleases, r), nil
		}
	case "crate":
		return fmt.Sprintf(cratesSource, name), nil
	case "package":
		return npmRegistry + name, nil
	default:
		return fmt.Sprintf(pypiSource, name), nil
	}
	return "", fmt.Errorf("no source known for %s %s", kind, name)
}

var plainVersionRe = regexp.MustCompile(`^\d+(\.\d+)*$`)

// parseVer reads a plain numeric version; a pre-release or anything else
// does not parse.
func parseVer(s string) ([]int, bool) {
	s = strings.TrimPrefix(s, "v")
	if !plainVersionRe.MatchString(s) {
		return nil, false
	}
	var v []int
	for _, p := range strings.Split(s, ".") {
		n, _ := strconv.Atoi(p) // digits only; an absurdly long one reads as 0
		v = append(v, n)
	}
	return v, true
}

func part(v []int, i int) int {
	if i < len(v) {
		return v[i]
	}
	return 0
}

// cmpVer compares numerically per component; a missing one is 0.
func cmpVer(a, b []int) int {
	for i := range max(len(a), len(b)) {
		if c := cmp.Compare(part(a, i), part(b, i)); c != 0 {
			return c
		}
	}
	return 0
}

// subject is one thing an entry pins: its runtime, an addon, a tool, a crate
// or an npm package.
type subject struct{ kind, name, version string }

// label names the subject in a line: a crate and a package carry their kind,
// as the godot crate and the Godot engine share a name and an entry.
func (s subject) label() string {
	if s.kind == "crate" || s.kind == "package" {
		return s.kind + ":" + s.name
	}
	return s.name
}

func subjectsOf(e Entry) []subject {
	out := []subject{{"runtime", e.Runtime, e.Version}}
	for _, a := range e.Addons {
		out = append(out, subject{"addon", a.Name, a.Version})
	}
	for _, name := range slices.Sorted(maps.Keys(e.Tools)) {
		// A pin is a glob: "0.17.*" holds 0.17, "3.*" holds 3.
		out = append(out, subject{"tool", name, strings.TrimSuffix(strings.TrimSuffix(e.Tools[name], "*"), ".")})
	}
	for _, name := range slices.Sorted(maps.Keys(e.Crates)) {
		out = append(out, subject{"crate", name, e.Crates[name]})
	}
	for _, name := range slices.Sorted(maps.Keys(e.Packages)) {
		out = append(out, subject{"package", name, e.Packages[name]})
	}
	return out
}

// group is a line at one major: the entries of a fixture and stack pinning
// one subject. line names it in a finding: <fixture>/<name>, with "@<stack>"
// after the fixture where several stacks share it.
type group struct {
	fixture, stack, line string
	subject
	major  int
	parts  int   // version parts that count: 1 for a pinned major, else 2
	max    []int // the highest version of the line
	newest Entry // the entry with the highest runtime version
}

// Scout answers what up knows that the list does not: per line, the newest
// minor within its major, or a newer major when the line holds the highest
// major of its subject. Patch releases and pre-releases never count. A held
// entry asks for nothing; any other line below the newest of its runtime
// keeps reporting until someone moves it up.
func Scout(entries []Entry, up Upstream) ([]Finding, error) {
	var groups []*group
	top := map[string]int{} // kind/name -> highest major in the list
	stacks := map[string]map[string]bool{}
	for _, e := range entries {
		if stacks[e.Fixture] == nil {
			stacks[e.Fixture] = map[string]bool{}
		}
		stacks[e.Fixture][e.Stack] = true
	}
	for _, e := range entries {
		if e.syntax() {
			continue // its version's other entry carries the line
		}
		if e.Held != nil {
			continue // its fixture ends there on purpose (Entry.Held)
		}
		ev, _ := parseVer(e.Version) // the list is validated MAJOR.MINOR
		for _, s := range subjectsOf(e) {
			v, ok := parseVer(s.version)
			if !ok {
				return nil, fmt.Errorf("%s: %s %q is no version", e.Key(), s.name, s.version)
			}
			top[s.kind+"/"+s.name] = max(top[s.kind+"/"+s.name], v[0])
			i := slices.IndexFunc(groups, func(g *group) bool {
				return g.fixture == e.Fixture && g.stack == e.Stack && g.subject.kind == s.kind && g.name == s.name && g.major == v[0]
			})
			if i < 0 {
				line := e.Fixture + "/" + s.label()
				if len(stacks[e.Fixture]) > 1 {
					line = e.Fixture + "@" + e.Stack + "/" + s.label()
				}
				groups = append(groups, &group{fixture: e.Fixture, stack: e.Stack, line: line, subject: s, major: v[0], parts: min(len(v), 2), max: v, newest: e})
				continue
			}
			g := groups[i]
			if cmpVer(v, g.max) > 0 {
				g.max = v
			}
			if gv, _ := parseVer(g.newest.Version); cmpVer(ev, gv) >= 0 {
				g.newest = e
			}
		}
	}
	cache := map[string][]Release{}
	var out []Finding
	for _, g := range groups {
		src, err := sourceOf(g.kind, g.name)
		if err != nil {
			return nil, err
		}
		rels, ok := cache[src]
		if !ok {
			if rels, err = up.Releases(src); err != nil {
				return nil, fmt.Errorf("%s: %w", src, err)
			}
			if !slices.ContainsFunc(rels, func(r Release) bool { _, ok := parseVer(r.Version); return ok && !r.Pre }) {
				return nil, fmt.Errorf("%s: no release versions", src)
			}
			cache[src] = rels
		}
		if f, ok := scoutGroup(g, rels, topOf(g, groups, top[g.kind+"/"+g.name])); ok {
			if f.Kind == "new" && g.kind == "runtime" && togetherRuntimes[g.name] {
				f.TOML = withRiders(entries, g, f)
			}
			out = append(out, f)
		}
	}
	eol, err := scoutEOL(entries, up)
	if err != nil {
		return nil, err
	}
	return append(out, eol...), nil
}

// withRiders is the TOML of f followed by a block for each syntax entry that
// holds the version the line leaves, at the new one.
func withRiders(entries []Entry, g *group, f Finding) string {
	blocks := f.TOML
	for _, e := range entries {
		if e.syntax() && e.Runtime == g.name && e.Version == g.newest.Version {
			e.Version = f.Probe.Version
			blocks += "\n" + entryTOML(e)
		}
	}
	return blocks
}

// scoutEOL reports each listed runtime version past end of support, once per
// runtime and version however many fixtures run it. A version the source
// does not know is an error: silence would read as "still supported". Rust
// is the exception for a version newer than every cycle the source lists,
// which lags behind the toolchain's own releases.
func scoutEOL(entries []Entry, up Upstream) ([]Finding, error) {
	versions := map[string][]string{}
	for _, e := range entries {
		if !slices.Contains(versions[e.Runtime], e.Version) {
			versions[e.Runtime] = append(versions[e.Runtime], e.Version)
		}
	}
	// ISO withdraws no standard in a form a program reads; a C++ version
	// leaves the list by hand.
	delete(versions, "cpp")
	// GNU names no end of support and patches the newest Bash alone: the
	// finding of a new release is the one that ends the listed version's.
	delete(versions, "bash")
	// sqlfluff announces none either: its fixes go into the newest release
	// alone, which the runtime line follows.
	delete(versions, "sqlfluff")
	var out []Finding
	for _, runtime := range slices.Sorted(maps.Keys(versions)) {
		eol, err := up.EOL(runtime)
		if err != nil {
			return nil, fmt.Errorf("end of support of %s: %w", runtime, err)
		}
		for _, v := range slices.Sorted(slices.Values(versions[runtime])) {
			past, ok := eol[v]
			if !ok && runtime == "dotnet" {
				// endoflife.date names a .NET release by its major: "10" for 10.0.
				past, ok = eol[strings.TrimSuffix(v, ".0")]
			}
			if !ok && runtime == "rust" && beyond(v, eol) {
				continue
			}
			if !ok {
				return nil, fmt.Errorf("end of support: the source knows no %s %s", runtime, v)
			}
			if past {
				f := Finding{Kind: "eol", Line: runtime, Version: v}
				f.Title = IssueTitle(f)
				out = append(out, f)
			}
		}
	}
	return out, nil
}

// beyond reports whether v is newer than every version of known; with none
// it is not.
func beyond(v string, known map[string]bool) bool {
	var newest []int
	for name := range known {
		if k, ok := parseVer(name); ok && cmpVer(k, newest) > 0 {
			newest = k
		}
	}
	pv, _ := parseVer(v) // the list is validated MAJOR.MINOR
	return newest != nil && cmpVer(pv, newest) > 0
}

// topOf is the major a group counts as the highest of its subject: top,
// except for the highest line of a stack whose fixture another stack has
// already moved to top. That line stays behind on no purpose of its own, so
// it is taken for the top and may follow.
func topOf(g *group, groups []*group, top int) int {
	same := func(o *group) bool {
		return o.fixture == g.fixture && o.subject.kind == g.subject.kind && o.name == g.name
	}
	if slices.ContainsFunc(groups, func(o *group) bool { return same(o) && o.stack == g.stack && o.major > g.major }) {
		return top
	}
	if slices.ContainsFunc(groups, func(o *group) bool { return same(o) && o.major == top }) {
		return g.major
	}
	return top
}

// scoutGroup finds the newest release that is a new minor of the line's
// major or, for the line holding the highest major, a newer major.
func scoutGroup(g *group, rels []Release, topMajor int) (Finding, bool) {
	var best []int
	var raw string
	for _, rel := range rels {
		r := rel.Version
		v, ok := parseVer(r)
		if !ok || rel.Pre {
			continue
		}
		// gdtoolkit follows Godot's major, which the runtime line decides.
		newMajor := v[0] > g.major && g.major == topMajor && g.name != "gdtoolkit"
		newMinor := g.parts == 2 && v[0] == g.major && part(v, 1) > part(g.max, 1)
		if (newMajor || newMinor) && (best == nil || cmpVer(v, best) > 0) {
			best, raw = v, strings.TrimPrefix(r, "v")
		}
	}
	if best == nil {
		if g.kind == "runtime" || g.kind == "package" {
			return scoutPre(g, rels, topMajor)
		}
		return Finding{}, false
	}
	version := strconv.Itoa(best[0])
	if g.parts == 2 {
		version += "." + strconv.Itoa(part(best, 1))
	}
	probe := g.newest
	probe.Addons = slices.Clone(probe.Addons)
	probe.Tools = maps.Clone(probe.Tools)
	probe.Crates = maps.Clone(probe.Crates)
	probe.Packages = maps.Clone(probe.Packages)
	switch g.kind {
	case "runtime":
		probe.Version = version
	case "addon":
		for i := range probe.Addons {
			if probe.Addons[i].Name == g.name {
				probe.Addons[i].Version = raw
			}
		}
	case "crate":
		probe.Crates[g.name] = raw
	case "package":
		probe.Packages[g.name] = raw
	default:
		probe.Tools[g.name] = version + ".*"
	}
	f := Finding{Kind: "new", Line: g.line, Version: version, Probe: &probe, TOML: entryTOML(probe)}
	f.Title = IssueTitle(f)
	return f, true
}

// scoutPre finds the newest pre-release of a line's next version, by
// the same rule a stable one would have to meet. It runs only when no stable
// release is new, so a released version always wins over its candidates.
func scoutPre(g *group, rels []Release, topMajor int) (Finding, bool) {
	var best []int
	var raw string
	for _, rel := range rels {
		v, ok := parsePre(rel.Version)
		if !ok || !rel.Pre {
			continue
		}
		newMajor := v[0] > g.major && g.major == topMajor
		newMinor := g.parts == 2 && v[0] == g.major && part(v, 1) > part(g.max, 1)
		if !newMajor && !newMinor {
			continue
		}
		// major, minor, stage, number: the newest candidate sorts last.
		if key := append([]int{v[0], part(v, 1)}, preOrder(rel.Version)...); best == nil || cmpVer(key, best) > 0 {
			best, raw = key, rel.Version
		}
	}
	if best == nil {
		return Finding{}, false
	}
	probe := g.newest
	probe.Addons = slices.Clone(probe.Addons)
	probe.Tools = maps.Clone(probe.Tools)
	probe.Packages = maps.Clone(probe.Packages)
	if g.kind == "package" {
		probe.Packages[g.name] = raw
	} else {
		pre, _ := parsePre(raw) // best came from it
		probe.Version = versionString(pre)
		probe.Pre = raw
	}
	f := Finding{Kind: "pre", Line: g.line, Version: raw, Probe: &probe}
	f.Title = IssueTitle(f)
	return f, true
}

// entryTOML writes e as an [[entry]] block in the form compat.toml uses.
func entryTOML(e Entry) string {
	q := strconv.Quote
	var b strings.Builder
	fmt.Fprintf(&b, "[[entry]]\nstack = %s\nruntime = %s\nversion = %s\nfixture = %s\n", q(e.Stack), q(e.Runtime), q(e.Version), q(e.Fixture))
	kinds := make([]string, len(e.Kinds))
	for i, k := range e.Kinds {
		kinds[i] = q(k)
	}
	fmt.Fprintf(&b, "kinds = [%s]\n", strings.Join(kinds, ", "))
	if len(e.Addons) > 0 {
		var as []string
		for _, a := range e.Addons {
			as = append(as, fmt.Sprintf("{ name = %s, version = %s }", q(a.Name), q(a.Version)))
		}
		fmt.Fprintf(&b, "addons = [%s]\n", strings.Join(as, ", "))
	}
	if len(e.Tools) > 0 {
		var ts []string
		for _, n := range slices.Sorted(maps.Keys(e.Tools)) {
			ts = append(ts, n+" = "+q(e.Tools[n]))
		}
		fmt.Fprintf(&b, "tools = { %s }\n", strings.Join(ts, ", "))
	}
	if len(e.Crates) > 0 {
		var cs []string
		for _, n := range slices.Sorted(maps.Keys(e.Crates)) {
			cs = append(cs, n+" = "+q(e.Crates[n]))
		}
		fmt.Fprintf(&b, "crates = { %s }\n", strings.Join(cs, ", "))
	}
	if len(e.Packages) > 0 {
		var ps []string
		for _, n := range slices.Sorted(maps.Keys(e.Packages)) {
			ps = append(ps, q(n)+" = "+q(e.Packages[n])) // a scope is no bare key
		}
		fmt.Fprintf(&b, "packages = { %s }\n", strings.Join(ps, ", "))
	}
	if e.Held != nil {
		fmt.Fprintf(&b, "held = %s\n", q(*e.Held))
	}
	return b.String()
}

var titleRe = regexp.MustCompile(`^compat: ([^\s/]+)/(\S+) (\S+) is out$`)

// eolTitleRe is compiled on first use, like preRe.
var eolTitleRe = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^compat: (\S+) (\S+) is past end of support$`)
})

// Resolved reports whether the list holds, for the line of an issue title,
// a version at least the one the title announces; for an end-of-support
// title, whether the list no longer holds that runtime version.
func Resolved(entries []Entry, title string) bool {
	if m := eolTitleRe().FindStringSubmatch(title); m != nil {
		return !slices.ContainsFunc(entries, func(e Entry) bool { return e.Runtime == m[1] && e.Version == m[2] })
	}
	m := titleRe.FindStringSubmatch(title)
	if m == nil {
		return false
	}
	want, ok := parseVer(m[3])
	if !ok {
		return false
	}
	fixture, stack, _ := strings.Cut(m[1], "@")
	for _, e := range entries {
		if e.Fixture != fixture || (stack != "" && e.Stack != stack) {
			continue
		}
		for _, s := range subjectsOf(e) {
			if v, ok := parseVer(s.version); ok && s.label() == m[2] && cmpVer(v[:min(len(v), len(want))], want) >= 0 {
				return true
			}
		}
	}
	return false
}

// Superseded reports whether title announces a pre-release that none of the
// current findings carries: a newer candidate or the stable version took its
// place, or the line no longer looks for one.
func Superseded(title string, findings []Finding) bool {
	m := titleRe.FindStringSubmatch(title)
	if m == nil {
		return false
	}
	if _, pre := parsePre(m[3]); !pre {
		return false
	}
	return !slices.ContainsFunc(findings, func(f Finding) bool { return f.Title == title })
}

// HTTPUpstream reads the real sources. Client may be nil; Token, when set, is
// sent to the GitHub API.
type HTTPUpstream struct {
	Client *http.Client
	Token  string
}

// Releases fetches source and reads its releases; cppSource is answered
// without a fetch, a source with a companion with its pre-releases too.
func (h HTTPUpstream) Releases(source string) ([]Release, error) {
	if source == cppSource {
		return cppReleases, nil
	}
	out, err := h.read(source)
	companion, ok := companions[source]
	if err != nil || !ok {
		return out, err
	}
	pre, err := h.read(companion)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", companion, err)
	}
	return append(out, pre...), nil
}

// read fetches one source and reads its releases.
func (h HTTPUpstream) read(source string) ([]Release, error) {
	body, err := h.get(source)
	if err != nil {
		return nil, err
	}
	vs, err := parseReleases(source, body)
	if err != nil {
		return nil, fmt.Errorf("unreadable answer: %w", err)
	}
	return vs, nil
}

// EOL fetches the runtime's releases from endoflife.date and reads which
// major.minor versions are past end of support.
func (h HTTPUpstream) EOL(runtime string) (map[string]bool, error) {
	body, err := h.get(fmt.Sprintf(eolSource, cmp.Or(eolProducts[runtime], runtime)))
	if err != nil {
		return nil, err
	}
	var doc struct {
		Result struct {
			Releases []struct {
				Name  string `json:"name"`
				IsEOL bool   `json:"isEol"`
			} `json:"releases"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("unreadable answer: %w", err)
	}
	out := map[string]bool{}
	for _, r := range doc.Result.Releases {
		out[r.Name] = r.IsEOL
	}
	return out, nil
}

// get fetches source; the GitHub API gets the token when there is one.
func (h HTTPUpstream) get(source string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	// crates.io turns away a client that does not introduce itself.
	req.Header.Set("User-Agent", "loomux-compat-scout")
	if h.Token != "" && strings.HasPrefix(source, "https://api.github.com/") {
		req.Header.Set("Authorization", "Bearer "+h.Token)
	}
	resp, err := cmp.Or(h.Client, http.DefaultClient).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// parseReleases reads the releases out of the answer of source, each in its
// own format. The runtimes' sources, crates.io and the npm registry report
// pre-releases; for addons and tools a flagged pre-release is left out, as
// the list never pins one.
func parseReleases(source string, body []byte) ([]Release, error) {
	var out []Release
	switch {
	case source == pythonSource:
		var rs []struct {
			Name string `json:"name"`
			Pre  bool   `json:"pre_release"`
		}
		if err := json.Unmarshal(body, &rs); err != nil {
			return nil, err
		}
		for _, r := range rs {
			// python.org also lists "Python install manager 26.4 beta 3".
			if v, ok := strings.CutPrefix(r.Name, "Python "); ok && v != "" && v[0] >= '0' && v[0] <= '9' {
				out = append(out, Release{v, r.Pre})
			}
		}
	case source == goSource:
		var rs []struct {
			Version string `json:"version"`
			Stable  bool   `json:"stable"`
		}
		if err := json.Unmarshal(body, &rs); err != nil {
			return nil, err
		}
		for _, r := range rs {
			out = append(out, Release{strings.TrimPrefix(r.Version, "go"), !r.Stable})
		}
	case source == adoptiumSource:
		var doc struct {
			Releases []int `json:"available_releases"`
			Newest   int   `json:"most_recent_feature_release"`
			Tip      int   `json:"tip_version"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		for _, v := range doc.Releases {
			out = append(out, Release{Version: strconv.Itoa(v)})
		}
		if doc.Tip > doc.Newest {
			out = append(out, Release{strconv.Itoa(doc.Tip) + "-ea", true})
		}
	case source == phpSource:
		var doc struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		out = append(out, Release{Version: doc.Version})
	case source == phpCandidatesSource:
		// One key per branch, named by its next release, beside lists
		// ("reported", "releases"); a branch between candidates has its
		// release disabled.
		var doc map[string]json.RawMessage
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		for _, key := range slices.Sorted(maps.Keys(doc)) {
			var branch struct {
				Release struct {
					Version string `json:"version"`
					Enabled *bool  `json:"enabled"`
				} `json:"release"`
			}
			if _, ok := parseVer(key); !ok {
				continue
			}
			if err := json.Unmarshal(doc[key], &branch); err != nil {
				return nil, err
			}
			if r := branch.Release; r.Enabled == nil || *r.Enabled {
				out = append(out, Release{r.Version, true})
			}
		}
	case source == rustSource || source == rustBetaSource:
		// pkg.cargo comes first and has a version of its own; the compiler's
		// reads "1.100.0 (0ef1bc386 2026-11-09)", a beta "1.101.0-beta.2 (...)".
		var doc struct {
			Pkg struct {
				Rust struct {
					Version string `toml:"version"`
				} `toml:"rust"`
			} `toml:"pkg"`
		}
		if err := toml.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		fields := strings.Fields(doc.Pkg.Rust.Version)
		if len(fields) == 0 {
			return nil, errors.New("no pkg.rust.version")
		}
		_, plain := parseVer(fields[0])
		out = append(out, Release{fields[0], !plain})
	case source == bashSource:
		// An index page: bash-5.3.tar.gz, bash-5.3-rc1.tar.gz. Archives with
		// patches applied (bash-5.2.37.tar.gz) and manuals are passed over.
		re := regexp.MustCompile(`href="bash-(\d+\.\d+(-(?:alpha|beta|rc)\d*)?)\.tar\.gz"`)
		for _, m := range re.FindAllSubmatch(body, -1) {
			out = append(out, Release{string(m[1]), len(m[2]) > 0})
		}
	case source == nodeSource:
		var rs []struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(body, &rs); err != nil {
			return nil, err
		}
		for _, r := range rs {
			v := strings.TrimPrefix(r.Version, "v")
			_, plain := parseVer(v)
			out = append(out, Release{v, !plain})
		}
	case strings.HasPrefix(source, npmRegistry):
		var doc struct {
			Versions map[string]struct {
				Deprecated any `json:"deprecated"`
			} `json:"versions"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		for _, v := range slices.Sorted(maps.Keys(doc.Versions)) {
			// A package taken back from its deprecation keeps an empty reason.
			if d := doc.Versions[v].Deprecated; d == nil || d == "" || d == false {
				_, plain := parseVer(v)
				out = append(out, Release{v, !plain})
			}
		}
	case source == dotnetSource:
		var doc struct {
			Index []struct {
				Latest string `json:"latest-release"`
			} `json:"releases-index"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		for _, c := range doc.Index {
			_, pre := parsePre(c.Latest)
			out = append(out, Release{c.Latest, pre})
		}
	case strings.HasPrefix(source, "https://crates.io/"):
		var doc struct {
			Versions []struct {
				Num    string `json:"num"`
				Yanked bool   `json:"yanked"`
			} `json:"versions"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		for _, v := range doc.Versions {
			if !v.Yanked {
				_, plain := parseVer(v.Num)
				out = append(out, Release{v.Num, !plain})
			}
		}
	case strings.HasPrefix(source, "https://pypi.org/"):
		var doc struct {
			Releases map[string][]pypiFile `json:"releases"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		// A release without files, or with every file yanked, is not one; a
		// version with letters in it (4.7.0a1) is no stable one.
		for _, v := range slices.Sorted(maps.Keys(doc.Releases)) {
			if slices.ContainsFunc(doc.Releases[v], func(f pypiFile) bool { return !f.Yanked }) {
				out = append(out, Release{v, !plainVersionRe.MatchString(v)})
			}
		}
	default: // GitHub releases
		var rs []struct {
			Tag   string `json:"tag_name"`
			Draft bool   `json:"draft"`
			Pre   bool   `json:"prerelease"`
		}
		if err := json.Unmarshal(body, &rs); err != nil {
			return nil, err
		}
		for _, r := range rs {
			if r.Draft {
				continue
			}
			if source != godotSource {
				if !r.Pre {
					out = append(out, Release{Version: strings.TrimPrefix(r.Tag, "v")})
				}
				continue
			}
			// Godot tags a stable release "<version>-stable" and flags a
			// pre-release such as "4.8-beta2"; an unflagged tag without
			// -stable is neither.
			if v, stable := strings.CutSuffix(r.Tag, "-stable"); stable && !r.Pre {
				out = append(out, Release{Version: v})
			} else if r.Pre {
				out = append(out, Release{r.Tag, true})
			}
		}
	}
	return out, nil
}

// pypiFile is the part of a PyPI release file that decides whether it counts.
type pypiFile struct {
	Yanked bool `json:"yanked"`
}
