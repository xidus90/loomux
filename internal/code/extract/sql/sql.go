// Package sql extracts the nodes and raw edges of one SQL file.
//
// Raw, as in the other extractors: a reference names its target, and which
// definition that is needs every file of the repository, which is
// internal/code/resolve's job.
//
// Nodes are the file and what its CREATE statements define: tables, views
// (materialized ones too), functions, procedures, triggers, indexes and types
// (domains too). A schema stays out of ids and names; the contains edge
// carries it for the resolver. A CREATE inside a body defines nothing in the
// project, and hides its name in the rest of that body.
//
// References are the table of an ALTER TABLE, an index or a trigger, a
// REFERENCES, and every table or view a query or an INSERT, UPDATE or DELETE
// names; calls are every name before the parenthesis of arguments, the function
// a trigger executes, and CALL and EXEC. They belong to the definition holding them, body included;
// outside one to the file, and a REFERENCES in an ALTER TABLE to the table
// when the file itself defines it.
//
// The grammar, m-novikov/tree-sitter-sql, knows PostgreSQL alone, and little
// of it: IN (SELECT ...), UNION, a trigger on two events, GENERATED ... AS
// IDENTITY and most of what MySQL or T-SQL add end in an ERROR, which can take
// the statements after it along. So it reads no file and no definition as a
// whole. The tokens of a file (scan.go) say where its statements end and what
// each one defines, in every dialect alike, and the grammar gets the queries
// alone, one at a time (queries.go).
package sql

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	gts "github.com/odvcencio/gotreesitter"
	sgrammar "github.com/odvcencio/gotreesitter/grammars/sql"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/model"
)

// version is this extractor's identity. Bump it by hand whenever the nodes or
// edges below change shape or meaning; the extract cache and the graph's meta
// key on it (see golang.Version for what a forgotten bump costs).
const version = "sql/1"

// langName is the language as the graph's meta lists it and as a Result carries it.
const langName = "sql"

// Language is the SQL extractor as extract.Language describes one.
type Language struct{}

// Name is "sql".
func (Language) Name() string { return langName }

// Version is this package's version plus the tree-sitter runtime: a new
// runtime can build other trees from the same source.
func (Language) Version() string { return version + "@" + treesitter.Parser }

// Extensions is ".sql" alone.
func (Language) Extensions() []string { return []string{".sql"} }

// File is this package's File.
func (Language) File(rel, source string) (extract.Result, error) { return File(rel, source) }

// File extracts one SQL file. rel is its repo-relative, slash-separated
// path; source is its contents.
func File(rel, source string) (extract.Result, error) {
	return file(sgrammar.Language(), rel, source)
}

// file is File with the grammar handed in: only a missing one makes a parse
// fail.
func file(lang *gts.Language, rel, source string) (extract.Result, error) {
	x := &extractor{
		lang: lang, rel: rel, src: source, fileID: model.NodeID(rel), budget: parseBudget(len(source)),
		minted: map[string]bool{}, covered: map[int]bool{}, tables: map[string]model.NodeID{}, parsed: map[string]bool{},
	}
	for i := range len(source) {
		if source[i] == '\n' {
			x.breaks = append(x.breaks, i)
		}
	}
	for _, stmt := range split(source, scan(source, 0, len(source))) {
		x.statement(stmt)
	}
	if x.err != nil {
		return extract.Result{}, x.err
	}
	return extract.Result{
		Path:     rel,
		Language: langName,
		// Every definition is covered by now, as FileNode requires.
		Nodes:       append([]model.Node{extract.FileNode(rel, source, x.covered)}, x.nodes...),
		Edges:       slices.Concat(x.contains, x.refs),
		ParseErrors: x.errors,
	}, nil
}

// extractor gathers one file's nodes and edges in source order.
type extractor struct {
	lang   *gts.Language
	rel    string
	src    string
	fileID model.NodeID
	breaks []int // the offset of every line break

	minted  map[string]bool         // ids handed out so far, for extract.MintID
	covered map[int]bool            // 1-based lines a definition covers
	tables  map[string]model.NodeID // the file's tables by folded schema and name
	parsed  map[string]bool         // source and text of the queries read so far
	budget  int                     // bytes the grammar may still read
	errors  int
	err     error

	nodes          []model.Node
	contains, refs []extract.RawEdge
}

// name is a possibly qualified name: its last part as written without
// quotes, and both parts as SQL compares them.
type name struct {
	shown, schema, last string
	from, to            int // the offsets of its first part and behind it
	next                int // the index of the token after it
}

// key is the name with its schema, for a map.
func (n name) key() string { return n.schema + "." + n.last }

// name reads the name at toks[i]; false when none stands there.
func (x *extractor) name(toks []token, i int) (name, bool) {
	var n name
	for first := i; ; i += 2 {
		if i >= len(toks) || toks[i].kind != word && toks[i].kind != quoted {
			return name{}, false
		}
		t := toks[i]
		n.schema, n.shown, n.last = n.last, unquote(x.src[t.from:t.to]), fold(x.src[t.from:t.to])
		n.from, n.to, n.next = toks[first].from, t.to, i+1
		if !x.char(toks, i+1, '.') {
			return n, true
		}
	}
}

// unquote is a name without its quotes.
func unquote(s string) string {
	if len(s) > 1 && strings.IndexByte("\"`[", s[0]) >= 0 {
		return s[1 : len(s)-1]
	}
	return s
}

// fold is a name as SQL compares it: without regard to case, unless double
// quotes give it a case of its own. A quoted name in one case throughout is
// the unquoted one, "users" to PostgreSQL and "USERS" to Oracle; a backtick
// or a bracket only quotes.
func fold(s string) string {
	bare := unquote(s)
	lower := strings.ToLower(bare)
	if s[0] == '"' && bare != lower && bare != strings.ToUpper(bare) {
		return s
	}
	return lower
}

// is says whether toks[i] is one of the keywords; false beyond the end.
func (x *extractor) is(toks []token, i int, keywords ...string) bool {
	return i >= 0 && i < len(toks) && is(x.src, toks[i], keywords...)
}

// char says whether toks[i] is the character c; false beyond the end.
func (x *extractor) char(toks []token, i int, c byte) bool {
	return i >= 0 && i < len(toks) && toks[i].kind == punct && x.src[toks[i].from] == c
}

// line is the 1-based line of an offset.
func (x *extractor) line(pos int) int { return sort.SearchInts(x.breaks, pos) + 1 }

// refer records that source names n.
func (x *extractor) refer(source model.NodeID, rel model.Relation, n name) {
	x.refs = append(x.refs, extract.RawEdge{
		Source: source, Relation: rel, Name: n.last, Receiver: n.schema, File: x.rel, Line: x.line(n.from),
	})
}

// referTo records the name at toks[i], when one stands there.
func (x *extractor) referTo(source model.NodeID, rel model.Relation, toks []token, i int) {
	if n, ok := x.name(toks, i); ok {
		x.refer(source, rel, n)
	}
}

// statement reads one statement.
func (x *extractor) statement(toks []token) {
	switch {
	case x.is(toks, 0, "create"):
		x.create(toks)
	case x.is(toks, 0, "alter") && x.is(toks, 1, "table"):
		i := 2
		for x.is(toks, i, "if", "exists", "only") {
			i++
		}
		n, ok := x.name(toks, i)
		if !ok {
			return
		}
		x.refer(x.fileID, model.RelationReferences, n)
		source := x.fileID
		if id := x.tables[n.key()]; id != "" {
			source = id
		}
		x.body(source, toks[n.next:])
	case x.is(toks, 0, "grant", "revoke", "comment", "drop"):
		// Names what it is about, not what it uses; SELECT is a privilege here.
	default:
		x.body(x.fileID, toks)
	}
}

// kinds are the objects that get a node, by the keyword of their CREATE.
var kinds = map[string]model.Kind{
	"table": "table", "view": "view", "function": "function", "procedure": "procedure", "proc": "procedure",
	"trigger": "trigger", "index": "index", "type": "type", "domain": "type",
}

// create reads a CREATE statement: the node of what it defines, and what its
// body names. A word between CREATE and the kind is an option, unless one
// behind it shows that this is no kind: CREATE PUBLICATION p FOR TABLE t.
func (x *extractor) create(toks []token) {
	i, kind := 1, model.Kind("")
	for ; i < len(toks) && kind == "" && !x.is(toks, i, "as", "on", "for", "method") && !x.char(toks, i, '('); i++ {
		if toks[i].kind == word {
			kind = kinds[strings.ToLower(x.src[toks[i].from:toks[i].to])]
		}
	}
	for x.is(toks, i, "if", "not", "exists", "concurrently", "nonconcurrently") {
		i++
	}
	n, ok := x.name(toks, i)
	source, rest := x.fileID, i
	// CREATE INDEX ON t leaves the name to the database, and a T-SQL #t lives
	// for a session.
	if kind != "" && ok && !x.is(toks, i, "on") && !strings.HasPrefix(n.shown, "#") {
		source, rest = x.define(kind, n, toks), n.next
	}
	if kind == "index" || kind == "trigger" {
		on := x.find(toks, rest, "on")
		if x.is(toks, on+1, "only") {
			on++
		}
		rest = min(on+1, len(toks))
		if table, ok := x.name(toks, on+1); ok {
			x.refer(source, model.RelationReferences, table)
			rest = table.next
		}
	}
	x.body(source, toks[rest:])
}

// find is the index of the first token from i on that is keyword, or the
// number of tokens.
func (x *extractor) find(toks []token, i int, keyword string) int {
	for i < len(toks) && !x.is(toks, i, keyword) {
		i++
	}
	return i
}

// define makes the node of a definition called n, and the edge to it.
func (x *extractor) define(kind model.Kind, n name, toks []token) model.NodeID {
	from, to := toks[0].from, toks[len(toks)-1].to
	first, last := x.line(from), x.line(to)
	for l := first; l <= last; l++ {
		x.covered[l] = true
	}
	// The signature ends at the parameters of a routine, at the table of an
	// index or trigger, else at the name.
	head := n.to
	switch {
	case kind == "index" || kind == "trigger":
		if on, ok := x.name(toks, x.find(toks, n.next, "on")+1); ok {
			head = on.to
		}
	case (kind == "function" || kind == "procedure") && x.char(toks, n.next, '('):
		head = toks[x.closing(toks, n.next)].to
	}
	body := x.src[from:to]
	id := model.NodeID(extract.MintID(x.rel+"#"+n.shown, x.minted))
	x.nodes = append(x.nodes, model.Node{
		ID: id, Name: n.shown, Kind: kind, Path: x.rel,
		Span:      model.Span(fmt.Sprintf("L%d-L%d", first, last)),
		Signature: extract.Collapse(x.src[from:head]),
		Exported:  true,
		BodyHash:  extract.Hash(body),
		BodyText:  extract.Collapse(body),
	})
	var member model.Kind
	if x.is(toks, 1, "temp", "temporary") || x.is(toks, 2, "temp", "temporary") || x.is(toks, 3, "temp", "temporary") {
		member = "temp"
	}
	x.contains = append(x.contains, extract.RawEdge{
		Source: x.fileID, Relation: model.RelationContains, TargetID: id, Name: n.last, Receiver: n.schema, Member: member, File: x.rel,
	})
	if kind == "table" {
		x.tables[n.key()] = id
	}
	return id
}

// defining are the words before a name whose parenthesis holds columns or
// parameters, not arguments; behind the last ones body has read the call.
var defining = []string{
	"into", "insert", "replace", "copy", "references", "table", "view", "exists", "index", "key", "unique", "constraint", "aggregate",
	"function", "procedure", "call", "exec", "execute",
}

// uncalled are the keywords that stand most before a parenthesis: no
// function of a project is called so, and a dump has one in every row.
var uncalled = []string{"values", "in", "and", "or", "not", "on", "as", "using", "key", "check", "where", "when", "then", "over", "select", "any", "all",
	"materialized", "lateral", "conflict", "varchar"}

// closing is the index of the parenthesis closing the one at toks[open], or
// of the last token.
func (x *extractor) closing(toks []token, open int) int {
	depth := 0
	for i := open; i < len(toks); i++ {
		switch {
		case x.char(toks, i, '('):
			depth++
		case x.char(toks, i, ')'):
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(toks) - 1
}

// body records what the tokens behind a statement's head name: REFERENCES,
// the tables a table is a part or a copy of, calls, and the queries, also
// those of a routine whose body is a string of SQL or PL/pgSQL.
func (x *extractor) body(source model.NodeID, toks []token) {
	foreign, hidden := false, x.hidden(toks)
	for i := range toks {
		switch {
		case x.is(toks, i, "references"), x.is(toks, i, "of") && x.is(toks, i-1, "partition"),
			x.is(toks, i, "partition") && x.is(toks, i-1, "attach", "detach"),
			x.is(toks, i, "like") && (i == 0 || x.char(toks, i-1, '(') || x.char(toks, i-1, ',')):
			x.referTo(source, model.RelationReferences, toks, i+1)
		case x.is(toks, i, "inherits") && x.char(toks, i+1, '('):
			n, ok := x.name(toks, i+2)
			for ok {
				x.refer(source, model.RelationReferences, n)
				if ok = x.char(toks, n.next, ','); ok {
					n, ok = x.name(toks, n.next+1)
				}
			}
		case x.is(toks, i, "view") && x.is(toks, i-1, "materialized") && x.is(toks, i-2, "refresh"):
			if x.is(toks, i+1, "concurrently") {
				i++
			}
			x.referTo(source, model.RelationReferences, toks, i+1)
		case x.is(toks, i, "call", "exec", "execute"):
			if x.is(toks, i+1, "function", "procedure") {
				i++
			}
			x.referTo(source, model.RelationCalls, toks, i+1)
		case x.is(toks, i, "language") && i+1 < len(toks):
			lang := strings.ToLower(strings.Trim(x.src[toks[i+1].from:toks[i+1].to], "'\""))
			foreign = lang != "sql" && lang != "plpgsql"
		default:
			if n, ok := x.name(toks, i); ok && x.char(toks, n.next, '(') && !x.char(toks, i-1, '.') && !x.is(toks, i-1, defining...) &&
				!x.is(toks, n.next-1, uncalled...) && (n.schema != "" || !hidden[n.last]) {
				x.refer(source, model.RelationCalls, n)
			}
		}
	}
	x.queries(source, toks, hidden)
	for i, t := range toks {
		if t.kind == text && !foreign && (x.is(toks, i-1, "as", "do") || x.src[t.from] == '$') {
			x.body(source, scan(x.src, t.inner, t.innerEnd))
		}
	}
}
