// Package extract is what every language's extractor hands the resolver: one
// file's nodes, its raw edges and its imports, and the interface a language
// implements to produce them.
//
// A package of its own and tied to no language, because two sides depend on
// it that must not pull a parser along: the hook path, which extracts one Go
// file per edit and has a budget, and extract/all, which lists the languages.
// A language's dependencies stay in that language's package; nothing here
// may import one.
package extract

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"strings"

	"github.com/xidus90/loomux/internal/code/model"
)

// MaxBodyChars caps the searchable body. The original's figure; a definition
// longer than this is findable by its first 5000 characters or not at all.
const MaxBodyChars = 5000

// MintID returns base, or base with the lowest free ordinal appended.
//
// A loop and not a single "~2" guess: a qualified source name may itself end
// in "~2", and only the loop is tight against that.
func MintID(base string, minted map[string]bool) string {
	id := base
	for k := 2; minted[id]; k++ {
		id = base + "~" + itoa(k)
	}
	minted[id] = true
	return id
}

// itoa is strconv.Itoa without the import.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// Collapse turns a definition's text into one searchable line: every run of
// whitespace becomes a single space, and the result is capped.
func Collapse(text string) string {
	out := strings.Join(strings.Fields(text), " ")
	if len(out) > MaxBodyChars {
		return out[:MaxBodyChars]
	}
	return out
}

// Hash is sha256 as full hex. Truncating would save bytes in wiring.json and
// buy a collision nobody would debug.
func Hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// FileNode is the node that stands for a whole file. covered holds the
// 1-based lines some symbol's span covers; they stay out of its body text.
//
// Its id is the path itself, with no '#'. That is not cosmetic: an import edge
// has the file as its source, and model.Validate requires an edge's source to
// be a node of the graph.
//
// Its span is L1-L<newlines+1>: a trailing newline counts the empty line after
// it, where a symbol's span ends on the last line that holds any of the
// symbol. Every Go graph was built with this count, and changing it would
// change every file node.
func FileNode(rel, source string, covered map[int]bool) model.Node {
	return model.Node{
		ID:       model.NodeID(rel),
		Name:     path.Base(rel),
		Kind:     model.KindFile,
		Path:     rel,
		Span:     model.Span(fmt.Sprintf("L1-L%d", strings.Count(source, "\n")+1)),
		Exported: true,
		BodyHash: Hash(source),
		BodyText: Collapse(residual(source, covered)),
	}
}

// residual is the file's text outside every symbol span: the import header,
// module and package constants, the package comment or module docstring.
//
// Symbol bodies are indexed on their own nodes, so repeating them here would
// store most of the repository twice. What is left is exactly what makes a file
// findable by a word that lives in no definition.
func residual(source string, covered map[int]bool) string {
	var keep []string
	for i, line := range strings.Split(source, "\n") {
		if !covered[i+1] {
			keep = append(keep, line)
		}
	}
	return strings.Join(keep, "\n")
}

// Language is one extractor: the files it claims and what it reads out of
// one of them.
type Language interface {
	// Name is the language as the graph's meta lists it: "go".
	Name() string

	// Version is this extractor's identity, bumped by hand whenever its nodes
	// or edges change shape or meaning: "go/1".
	Version() string

	// Extensions are the file extensions it claims, dot included, and matched
	// exactly -- a file's extension in another case is not claimed: [".go"].
	Extensions() []string

	// File extracts one file. rel is its repo-relative, slash-separated path;
	// source is its contents, which the caller has already read in order to
	// hash it.
	File(rel, source string) (Result, error)
}

// Import is one import of a file, with the alias exactly as written.
//
// The alias is kept raw and not resolved to a name here, because resolving it
// needs the TARGET package's clause -- Go's `import "gopkg.in/yaml.v3"` binds
// `yaml` and not `v3` -- and an extractor parses one file at a time. Guessing
// the last path segment there would put the guess where nothing can correct
// it.
//
// Name is the imported name of Python's `from Path import Name`, where the
// file binds a name out of a module rather than the module itself. Go has no
// such form and leaves it empty.
//
// JavaScript and TypeScript make one Import per binding: Name is the name
// in the target file -- "default", "*" for the whole module, or the name
// itself -- and Alias the local name when the source writes one, so
// `import d from` has Alias "d" and `import { a } from` none.
//
// Alias "static" marks C#'s `using static` and Java's `import static`, and
// "module" Java's `import module`: neither keyword can be an alias.
//
// Rust makes one Import per bound name: Path is the path as written, with
// "::" and a leading "::" kept (`crate::a::b`, `::std::fmt`). A use inside an
// inline module is read from the file's own module, as the resolver binds per
// file: `use super::x` in `mod a { mod b }` is Path "self::a::x", and a super
// that climbs out of the file stays, one per level beyond it. Name is the name it
// binds -- its last segment, or "*" for a glob, whose Path is then the module --
// and Alias the one `as` gives, "_" included. `use a::{self}` is Path "a".
// `extern crate x as y` has Path "x" and Alias "y" and no Name.
type Import struct {
	Alias string `json:"alias,omitempty"`
	Path  string `json:"path"`
	Name  string `json:"name,omitempty"`
	// Global marks C#'s `global using`, which holds in every file of the
	// project and not only in its own.
	Global bool `json:"global,omitempty"`
	// System marks C++'s `#include <a/b.hpp>`, which the compiler looks
	// up on the include path and not next to the file first.
	System bool `json:"system,omitempty"`
	// Reexport marks Rust's `pub use` and `pub extern crate`, which hand the
	// name on to whoever imports this module.
	Reexport bool `json:"reexport,omitempty"`
	// Kind marks a PHP import of something other than a class or
	// namespace: "function" and "const" for `use function` and
	// `use const`, "require" for require and include, whose Path is the
	// file relative to the importing one. PHP keeps a real alias in Alias,
	// so the mark cannot go there.
	// In JavaScript and TypeScript, "" is a static import, "require" a
	// require("x") or `import x = require("x")`, "dynamic" an import("x")
	// with no binding, "reexport" an `export … from "x"` or a
	// `module.exports = require("x")` (Name "*" and "default"), and "export" an
	// export list without a path -- `export { a as b }`, `export default
	// a` and `module.exports = { a }` -- whose Name is the local name and
	// Alias the exported one. A declaration `export` names directly that a
	// list renames too gets one more, without Alias, for its own name.
	// In HTML, "script" is a <script src> and "stylesheet" a <link
	// rel="stylesheet" href>, the path as written. CSS leaves it "";
	// SCSS has "use", "forward" and "import" for its three at-rules. In
	// Vue, "script" and "stylesheet" are the src of a <script> and a
	// <style>; what the scripts import is their parts'.
	// In a shell script, "source" is a sourced file and "run" a script it
	// runs; a Path that starts with ScriptDir starts in the script's own
	// directory.
	Kind string `json:"kind,omitempty"`
}

// ScriptDir stands for a shell script's own directory at the start of an
// import's path, whichever idiom the script spells it in.
const ScriptDir = "${0%/*}"

// RawEdge is an edge whose target is not resolved yet.
//
// Three shapes of call reach the resolver, and the difference is exactly what
// the resolver is allowed to assume:
//
//   - Name alone      -- a bare call; the same file first, then a unique match
//   - Name and Owner  -- a member call on a local whose type is known
//   - Name and Receiver -- a selector whose receiver is declared nowhere in the
//     file; the resolver decides whether that receiver names a package, because
//     only it can see the target's package clause
//
// A Rust implements edge names the type that implements in Owner, as written
// without its path or generics. The type may be declared in another file; the
// edge's Source is then this file, and only the Owner says who implements. An
// imports edge of `mod x;` names the module in Name, with the #[path]
// attribute's value as Specifier and the inline module it is declared in as
// Receiver, "a::b" or empty.
type RawEdge struct {
	Source    model.NodeID   `json:"source"`
	Relation  model.Relation `json:"relation"`
	TargetID  model.NodeID   `json:"target_id,omitempty"`
	Name      string         `json:"name,omitempty"`
	Owner     string         `json:"owner,omitempty"`
	Receiver  string         `json:"receiver,omitempty"`
	Specifier string         `json:"specifier,omitempty"`
	File      string         `json:"file"`
	// Line is the 1-based line of the use; 0 only on a contains edge.
	Line int `json:"line,omitempty"`
	// Member is the kind of member a use names when the use alone says it
	// and its name does not: the signal or the handler end of a Godot
	// connection. On a calls edge, "new" marks a constructor call: new T()
	// names the type T, with Receiver and Name split like those of T.M().
	// In C++, "." marks a member call on an object, obj.f() or p->f():
	// its Receiver names the object and not a class or namespace. Java
	// marks obj.m() so when the file declares obj as a variable, or the
	// receiver is a field of this or super. PHP marks so every call
	// through -> or ?-> but one on $this itself, and $obj::m(), a static
	// call through an object; "::" marks its static call through a class,
	// X::m() or self::m(), which a function X\m() would otherwise split
	// alike.
	// In Rust, "." marks the same member call, x.f(): its Receiver is the
	// text of a plain object, a.b, and empty for any other. A call on self has
	// no mark and no Receiver; Owner is the type of the impl. "macro" marks a
	// macro invocation, f!(), named like a call. "guess" marks a call read from
	// the flat tokens of a macro's arguments, which the parser does not
	// structure: a path before a parenthesis, named like a call. "guess."
	// marks a name between "." and a parenthesis, a method call with no
	// Receiver.
	// On a contains edge of SQL, "temp" marks a temporary table or view, which
	// no other file can mean.
	// On a references edge, a Godot namespace -- "godot.method" or
	// "godot.signal" -- marks a C++ binding: Specifier is the name Godot
	// knows, Receiver the class and Name the bound method, empty for a
	// signal. In a Godot scene, "class" marks a node's type, named by Name,
	// and "method" or "signal" an end of a connection: on a script, named by
	// Specifier, or on a node that runs none, its type named by Receiver.
	// In JavaScript, "html.id" marks getElementById("x") and
	// querySelector("#x"), and "css.id" the latter once more: Name is the
	// id. "css.class" marks each class of className, classList.*,
	// getElementsByClassName and querySelector(".a"). The resolver hands
	// them over: html.id scoped by the pages that load the script, css.id
	// and css.class by the stylesheets it imports, those its pages link,
	// and the pages themselves.
	// An HTML page hands over from its file node: "css.class" on a
	// references edge for each class of a class attribute, "js.function"
	// on a calls edge for the function an on* attribute calls. In a Vue
	// component "css.class" is the same, and "component" marks a component
	// tag on a references edge, <ns.X> with the Receiver ns. On an SCSS
	// calls edge, "mixin" marks an @include and "function" a call in a
	// value.
	// Empty everywhere else.
	Member model.Kind `json:"member,omitempty"`
	// Via is the call whose first result receives this call: `New(g).Reach()`
	// carries `New(g)` here, and so does `x.Reach()` after `x := New(g)`.
	// Only resolve can type that result. Nil everywhere else.
	Via *RawEdge `json:"via,omitempty"`
}

// Result is what one file contributes to the graph.
//
// Language is the Name of the extractor that read the file. The resolver
// groups files by it: a call is resolved only against files of its own
// language, and a language without resolution rules keeps its nodes and its
// containment and nothing else.
//
// ParseErrors counts what a tolerant parser skipped over and still extracted
// around. go/parser refuses a broken file outright, so the Go extractor
// leaves it 0.
type Result struct {
	Path        string       `json:"path"`
	Language    string       `json:"language"`
	Package     string       `json:"package,omitempty"`
	Imports     []Import     `json:"imports,omitempty"`
	Nodes       []model.Node `json:"nodes"`
	Edges       []RawEdge    `json:"edges,omitempty"`
	ParseErrors int          `json:"parse_errors,omitempty"`
	Exports     []Export     `json:"exports,omitempty"`
	Bridges     []Bridge     `json:"bridges,omitempty"`
	// Enclosing is the namespace or package each type node is declared in,
	// "" for the global one, for the resolver. A language with one package
	// per file uses Package instead. C++ also names the namespace of each
	// free function, and for a method defined outside its class the
	// namespace plus the qualifier written before the name: "ns::A".
	// PHP names the namespace of each free function as well.
	Enclosing map[model.NodeID]string `json:"enclosing,omitempty"`
	// Embedded are the parts of the file in another language, an inline
	// script of an HTML page say: the same Path, lines of the whole file,
	// no file node of their own, at most one per language and never the
	// file's own, and no parts of their own.
	Embedded []Result `json:"embedded,omitempty"`
}

// Flatten is r followed by its embedded parts, each without parts: the
// list the resolver groups by language.
func (r Result) Flatten() []Result {
	parts := r.Embedded
	r.Embedded = nil
	out := []Result{r}
	for _, p := range parts {
		p.Embedded = nil
		out = append(out, p)
	}
	return out
}

// Namespace is where a name offered across a language boundary lives. The
// resolver knows each one's rules; the extractors only name it.
type Namespace string

const (
	NamespaceGodotClass  Namespace = "godot.class"  // a class Godot's ClassDB knows by name
	NamespaceGodotMethod Namespace = "godot.method" // a method a scene's connection may call
	NamespaceGodotSignal Namespace = "godot.signal" // a signal a scene's connection may listen to
	NamespaceHTMLID      Namespace = "html.id"      // an element of an HTML page by its id
	NamespaceCSSClass    Namespace = "css.class"    // a class a style rule's selector names
	NamespaceCSSID       Namespace = "css.id"       // an id a style rule's selector names
	NamespaceJSFunction  Namespace = "js.function"  // a top-level function of a classic script
)

// Namespaces is every namespace an extractor or resolver of the build may
// use.
var Namespaces = []Namespace{
	NamespaceGodotClass, NamespaceGodotMethod, NamespaceGodotSignal,
	NamespaceHTMLID, NamespaceCSSClass, NamespaceCSSID, NamespaceJSFunction,
}

// Export is a definition a file offers across a language boundary, under
// the name the offering side gives it: a C# signal delegate HitEventHandler
// is offered as Hit, because that is what a scene calls it. Class is the
// class a member belongs to, for a use that names the class and not a file.
type Export struct {
	Namespace Namespace    `json:"namespace"`
	Name      string       `json:"name"`
	Class     string       `json:"class,omitempty"`
	Target    model.NodeID `json:"target"`
}

// Bridge is a use that names a definition in another language. Scope
// lists the files the use itself names as the place to look, Class the
// class whose member it wants; empty, the namespace's rules decide.
type Bridge struct {
	Source    model.NodeID   `json:"source"`
	Relation  model.Relation `json:"relation"`
	Namespace Namespace      `json:"namespace"`
	Name      string         `json:"name"`
	Class     string         `json:"class,omitempty"`
	Scope     []string       `json:"scope,omitempty"`
	File      string         `json:"file"`
	Line      int            `json:"line,omitempty"`
}
