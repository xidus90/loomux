// Package shell extracts the nodes and raw edges of one Bash or POSIX shell
// script on the shared tree-sitter core.
//
// Raw, as in the other extractors: a call names its target, and resolving
// the name needs the files a script sources, which is internal/code/resolve's
// job.
//
// Nodes are the file and every function, in both forms, f() { … } and
// function f { … }. A shell function is global wherever its definition runs
// -- inside an if or another function -- so each gets its node at the file.
// Every call belongs to the innermost function with a node, else to the
// file.
//
// A script leaves an imports edge for a file it sources (source x, . x) and
// for one it runs: x/y.sh by its path, or as the first operand of sh, bash,
// dash or ksh, also behind exec, env, sudo and the like. The path has to be
// written out. The one expansion read is the script's own directory, in the
// idioms ownDir knows and through a variable the file sets exactly once; it
// stands as the prefix extract.ScriptDir in the path. Any other expansion gives no edge.
//
// Bash 5.3's command substitutions ${ cmd; } and ${| cmd; } and a coproc
// before a group are beyond the grammar and would end the function around
// them early, or swallow the rest of the file; the parser gets them masked
// (mask.go).
//
// The node types and fields read here, as gotreesitter builds them
// (treesitter.Parser):
//
//	program                  statements as children
//	function_definition      an optional function token, a word child, "(" and ")", then the
//	                         body: any compound command
//	command                  file_redirect and variable_assignment children, command_name, and
//	                         the arguments: word, string, raw_string, number, concatenation,
//	                         expansion, simple_expansion, command_substitution, …
//	command_name             one child, one of the argument types
//	string                   '"' tokens around string_content and expansions; the token of
//	                         an expansion or the closing quote starts with the white
//	                         space before it
//	command_substitution     "$(" or a backtick, the statements, the closing token
//	list                     two statements with "&&" or "||" between them
//	redirected_statement     a statement and its redirects
//	variable_assignment      variable_name (or subscript), "=" or "+=", the value
//	for_statement            variable_name directly below it, as every binding has; a use has
//	                         it below simple_expansion or expansion
//	subshell                 ( … ), and also an arithmetic (( … )), whose names then read as
//	                         commands: one whose text starts with "((" is skipped
//
// The grammar can wrap most of a file in one ERROR for a single pattern it
// does not know. From the first broken statement that swallowed a function
// on, the file is read again function by function (recover.go), so that one
// costs itself and not the rest.
//
// Zsh is not read: its grammar differs enough (for x (a b), files=(*(.N)))
// that a file is lost from the first such form on.
package shell

import (
	"bytes"
	"slices"
	"strings"

	gts "github.com/odvcencio/gotreesitter"
	bgrammar "github.com/odvcencio/gotreesitter/grammars/bash"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/model"
)

// version is this extractor's identity. Bump it by hand whenever the nodes or
// edges below change shape or meaning; the extract cache and the graph's meta
// key on it (see golang.Version for what a forgotten bump costs).
const version = "shell/1"

// langName is the language as the graph's meta lists it and as a Result carries it.
const langName = "shell"

// Language is the shell extractor as extract.Language describes one.
type Language struct{}

// Name is "shell".
func (Language) Name() string { return langName }

// Version is this package's version plus the tree-sitter runtime: a new
// runtime can build other trees from the same source.
func (Language) Version() string { return version + "@" + treesitter.Parser }

// Extensions is ".sh" and ".bash".
func (Language) Extensions() []string { return []string{".bash", ".sh"} }

// File is this package's File.
func (Language) File(rel, source string) (extract.Result, error) { return File(rel, source) }

// File extracts one script. rel is its repo-relative, slash-separated path;
// source is its contents.
func File(rel, source string) (extract.Result, error) {
	return file(bgrammar.Language(), rel, source)
}

// file is File with the grammar handed in: the Bash grammar builds a tree
// from any input, and only a missing grammar makes the parse fail.
func file(lang *gts.Language, rel, source string) (extract.Result, error) {
	masked := mask([]byte(source))
	doc, err := treesitter.Parse(lang, rel, masked)
	if err != nil {
		return extract.Result{}, err
	}
	defer doc.Close()
	// The mask keeps every offset, so the tree cuts the text as written.
	doc.Src = []byte(source)

	x := &extractor{doc: doc, fileID: model.NodeID(rel), vars: map[string]string{}}
	starts := x.broken()
	errs := doc.ParseErrors()
	if len(starts) == 0 {
		x.ownVars()
		x.walk(doc.Root.Children(), x.fileID)
	} else {
		// No ownVars: whether a variable is set once takes the whole file.
		x.walk(slices.DeleteFunc(doc.Root.Children(), func(c *gts.Node) bool { return int(c.StartByte()) >= starts[0] }), x.fileID)
	}
	for i := 0; i < len(starts) && doc.ReparseChunk(masked, starts, i) == nil; i++ {
		x.walk(doc.Root.Children(), x.fileID)
		errs += doc.ParseErrors()
	}
	return extract.Result{
		Path:     rel,
		Language: langName,
		Imports:  x.imports,
		// walk has run every Symbol by now, as FileNode requires: its body
		// text is what no symbol covers.
		Nodes:       append([]model.Node{doc.FileNode()}, x.nodes...),
		Edges:       slices.Concat(x.contains, x.importEdges, x.calls),
		ParseErrors: errs,
	}, nil
}

// extractor gathers one file's nodes and edges in source order.
type extractor struct {
	doc    *treesitter.Doc
	fileID model.NodeID
	vars   map[string]string // variables that hold a path below extract.ScriptDir

	nodes    []model.Node
	contains []extract.RawEdge
	calls    []extract.RawEdge

	imports     []extract.Import
	importEdges []extract.RawEdge
}

// walk reads nodes and what is below them; source is the node a call found
// here belongs to.
func (x *extractor) walk(nodes []*gts.Node, source model.NodeID) {
	for _, c := range nodes {
		switch x.doc.Type(c) {
		case "ERROR":
			// Text the grammar rejected: a definition in it would be a
			// guess, and a call in it would be credited to the scope around.
			continue
		case "subshell":
			if strings.HasPrefix(x.doc.Text(c), "((") {
				continue // arithmetic; Bash too tries that first
			}
		case "function_definition":
			x.walk(c.Children(), x.function(c))
			continue
		case "command":
			// Without a name it is redirects or assignments alone; before
			// a "(" it is the name of a definition the grammar rejected.
			words := x.words(c)
			if len(words) > 0 && !bytes.HasPrefix(bytes.TrimLeft(x.doc.Src[c.EndByte():], " \t"), []byte("(")) {
				x.command(words, source)
			}
		}
		x.walk(c.Children(), source)
	}
}

// function makes the node of one function definition.
func (x *extractor) function(def *gts.Node) model.NodeID {
	// The header is the function token, the name and the parentheses.
	var name *gts.Node
	end := def.StartByte()
	for _, c := range def.Children() {
		t := x.doc.Type(c)
		if t == "word" {
			name = c
		} else if t != "function" && t != "(" && t != ")" {
			break
		}
		end = c.EndByte()
	}
	n := x.doc.Symbol(treesitter.Sym{
		Outer:     def,
		Head:      def.StartByte(),
		HeaderEnd: end,
		Name:      x.doc.Text(name),
		Qualified: x.doc.Text(name),
		Kind:      "function",
		Exported:  true,
	})
	x.nodes = append(x.nodes, n)
	x.contains = append(x.contains, extract.RawEdge{
		Source: x.fileID, Relation: model.RelationContains, TargetID: n.ID, File: x.doc.Rel,
	})
	return n.ID
}
