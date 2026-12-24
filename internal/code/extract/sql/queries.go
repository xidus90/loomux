package sql

import (
	gts "github.com/odvcencio/gotreesitter"

	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/model"
)

// The node types and fields read here, as gotreesitter builds them
// (treesitter.Parser):
//
//	from_clause         identifier and dotted_name children, one per table; alias,
//	                    join_clause, select_subexpression and function_call beside them
//	join_clause         the same, nested to the left; join_condition and using_clause
//	alias               the name as its child
//
// Next to an ERROR the lexer cuts a name at a keyword it starts with: orgs
// becomes gs. A name counts only where it covers the tokens it stands on.

// maxQuery is the longest query the grammar gets. A query of the size of a
// dump lists values; the grammar needs up to 15 s for 1 MB of errors.
const maxQuery = 100_000

// parseBudget is how many bytes of queries the grammar reads for a file of
// size bytes: a subquery is read alone after the query around it, so deep
// nesting would otherwise cost the square of its depth.
// shortcut: beyond 500 kB the queries of a file give no edge but the table an
// INSERT or MERGE changes; raise it once the grammar reads errors faster than
// 100 kB/s.
func parseBudget(size int) int { return min(4*size+maxQuery, 500_000) }

// queries reads the queries among the tokens of a statement or a body, each
// from its verb to the next one beside it. A subquery is read with the query
// around it and once more alone, since the grammar knows it only behind FROM.
func (x *extractor) queries(source model.NodeID, toks []token, hidden map[string]bool) {
	type level struct{ start int } // the token a query started at, -1 for none
	open := []level{{-1}}
	end := func(i int) {
		if at := &open[len(open)-1]; at.start >= 0 {
			x.query(source, toks, at.start, i, hidden)
			at.start = -1
		}
	}
	for i := range toks {
		switch {
		case x.char(toks, i, '('):
			open = append(open, level{-1})
		case x.char(toks, i, ')'):
			end(i)
			if len(open) > 1 {
				open = open[:len(open)-1]
			}
		case x.char(toks, i, ';'), x.is(toks, i, "union", "intersect", "except", "minus", "loop", "values"),
			x.is(toks, i, "default") && x.is(toks, i+1, "values"):
			end(i)
		case x.is(toks, i, "replace", "merge") && x.is(toks, i+1, "into"), x.is(toks, i, "select", "insert", "update", "delete", "perform", "return") &&
			!x.is(toks, i-1, "for", "on", "do", "key", "or", "of", "before", "after") && !x.char(toks, i-1, ','):
			end(i)
			open[len(open)-1].start = i
		}
	}
	for len(open) > 0 {
		end(len(toks))
		open = open[:len(open)-1]
	}
}

// hidden are the names that stand for no table of the project in these
// tokens: the common table expressions, and the tables they create.
func (x *extractor) hidden(toks []token) map[string]bool {
	out := map[string]bool{}
	closes := map[int]int{} // "(" -> its ")"
	var open []int
	for i := range toks {
		if x.char(toks, i, '(') {
			open = append(open, i)
		} else if n := len(open); n > 0 && x.char(toks, i, ')') {
			closes[open[n-1]] = i
			open = open[:n-1]
		}
	}
	for i := range toks {
		at := i
		switch {
		case x.is(toks, i, "table") && !x.is(toks, i-1, "alter", "drop"):
			for x.is(toks, at+1, "if", "not", "exists") {
				at++
			}
			if n, ok := x.name(toks, at+1); ok {
				out[n.last] = true
			}
		case x.is(toks, i, "with", "recursive") || x.char(toks, i, ','):
			n, ok := x.name(toks, i+1)
			if !ok {
				continue
			}
			at = n.next
			if end, ok := closes[at]; ok {
				at = end + 1
			}
			if !x.is(toks, at, "as") {
				continue
			}
			for x.is(toks, at+1, "not", "materialized") {
				at++
			}
			if x.char(toks, at+1, '(') {
				out[n.last] = true
			}
		}
	}
	return out
}

// query has the grammar read toks[from:to] and records the tables it finds
// for source.
func (x *extractor) query(source model.NodeID, toks []token, from, to int, hidden map[string]bool) {
	toks = toks[from:to]
	base := toks[0].from
	table := func(n name) {
		if n.last != "" && (n.schema != "" || !hidden[n.last]) {
			x.refer(source, model.RelationReferences, n)
		}
	}
	// The grammar takes no schema behind UPDATE and few forms of INSERT, so
	// the tokens name the table a statement changes. An INSERT holds nothing
	// else to read: the SELECT behind it is a query of its own.
	changed := x.changed(toks)
	if x.is(toks, 0, "insert", "replace", "merge") {
		table(changed)
		if x.is(toks, 0, "merge") {
			using, _ := x.name(toks, x.find(toks, 1, "using")+1)
			table(using)
		}
		return
	}
	size := toks[len(toks)-1].to - base
	if size > maxQuery || size > x.budget {
		return
	}
	src := x.plain(toks)
	seen := string(source) + "\x00" + src
	if x.parsed[seen] {
		return
	}
	x.parsed[seen] = true
	x.budget -= size
	doc, err := treesitter.Parse(x.lang, x.rel, []byte(src))
	if err != nil {
		x.err = err
		return
	}
	defer doc.Close()
	x.errors += doc.ParseErrors()

	at := map[int]int{} // offset -> the token that starts there
	for i, t := range toks {
		at[t.from] = i
	}
	named := func(n *gts.Node) (name, bool) {
		if t := doc.Type(n); t != "identifier" && t != "dotted_name" {
			return name{}, false
		}
		i, ok := at[base+int(n.StartByte())]
		if !ok {
			return name{}, false
		}
		found, _ := x.name(toks, i)
		return found, found.to == base+int(n.EndByte())
	}
	aliases := map[string]bool{}
	treesitter.Walk(doc.Root, func(n *gts.Node) bool {
		switch doc.Type(n) {
		case "from_clause", "join_clause":
			for _, c := range n.Children() {
				if found, ok := named(c); ok {
					table(found)
				}
			}
		case "alias":
			if a, ok := named(n.Child(n.ChildCount() - 1)); ok {
				aliases[a.last] = true
			}
		}
		return true
	})
	// UPDATE u SET ... FROM users u changes no table u.
	if x.is(toks, 0, "update") && !aliases[changed.last] {
		table(changed)
	}
}

// changed is the table the statement changes, behind its INTO or its verb; no
// name for WHEN MATCHED THEN UPDATE SET, which has none.
func (x *extractor) changed(toks []token) name {
	i := 1
	// Not a search to the end: a query nested in others is as long as its tail.
	head := toks[:min(4, len(toks))]
	if into := x.find(head, 1, "into"); into < len(head) {
		i = into + 1 // INSERT OR IGNORE INTO
	}
	if x.is(toks, i, "only") {
		i++
	}
	if n, ok := x.name(toks, i); ok && !x.is(toks, i, "set", "values") {
		return n
	}
	return name{}
}

// plain is the text of a query in the words the grammar knows, every token at
// its offset and nothing between them: a name in backticks or brackets in
// double quotes, PERFORM and RETURN as SELECT, a CROSS or NATURAL JOIN, the
// USING of a DELETE and the FROM of EXTRACT(year FROM x) as a comma; and
// without the text of strings, their prefixes (N'x', _utf8'x'), LATERAL, ONLY
// and the BOTH of TRIM.
func (x *extractor) plain(toks []token) string {
	base := toks[0].from
	out := []byte(x.src[base:toks[len(toks)-1].to])
	treesitter.Blank(out)
	query := []bool{true} // whether each open parenthesis holds a query
	for i, t := range toks {
		if x.char(toks, i, '(') {
			query = append(query, x.is(toks, i+1, "select", "with", "delete"))
		} else if len(query) > 1 && x.char(toks, i, ')') {
			query = query[:len(query)-1]
		}
		at, s := out[t.from-base:t.to-base], x.src[t.from:t.to]
		switch {
		case t.kind == text:
			at[0], at[len(at)-1] = '\'', '\''
			continue
		case t.kind == quoted:
			s = "\"" + unquote(s) + "\""
		case i+1 < len(toks) && toks[i+1].kind == text && toks[i+1].from == t.to && t.kind == word,
			x.is(toks, i, "join") && x.is(toks, i-1, "cross", "natural"),
			x.is(toks, i, "lateral", "only"), x.is(toks, i, "both", "leading", "trailing") && x.char(toks, i-1, '('):
			continue
		case i == 0 && x.is(toks, i, "perform", "return"):
			s = "SELECT"
		case x.is(toks, i, "cross", "natural"), x.is(toks, i, "from") && !query[len(query)-1],
			x.is(toks, i, "using") && x.is(toks, 0, "delete") && !x.char(toks, i+1, '('):
			s = ","
		}
		copy(at, s)
	}
	return string(out)
}
