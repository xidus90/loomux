package sql

import (
	"slices"
	"strings"
)

// tokenKind is what a token is to the readers of this package.
type tokenKind int

const (
	word   tokenKind = iota // a keyword, an unquoted name or a number
	quoted                  // a name in "x", `x` or [x]
	text                    // a string literal, dollar-quoted or not
	punct                   // one character of anything else
	stop                    // the end of a statement as a client marks it
)

// token is src[from:to], and for a text token src[inner:innerEnd] is what
// stands between its quotes.
type token struct {
	kind            tokenKind
	from, to        int
	inner, innerEnd int
}

// scanner cuts a file into tokens, at the file's own offsets.
type scanner struct {
	src       string
	pos       int
	delimiter string // what a MySQL client's DELIMITER set, "" for ";"
	// backslash says a string escapes its quote with a backslash. MySQL
	// does in every string, the standard in none; the backtick tells them
	// apart, since next to no other dialect has it.
	backslash bool
	flat      bool // comments do not nest: MySQL's, and in a file where one would never end
	executed  bool // inside a comment MySQL executes: /*!50003 CREATE ... */
	out       []token
}

// scan cuts src[from:to] into tokens, whatever the dialect. Comments, but for
// those MySQL executes, the commands of psql and the rows of a COPY ... FROM
// stdin leave none, and a line only a client reads -- DELIMITER, GO, a "/"
// alone -- leaves a stop.
func scan(src string, from, to int) []token {
	s := &scanner{src: src[:to], pos: from, backslash: strings.Contains(src, "`")}
	for fresh := true; s.pos < to; {
		switch c := s.src[s.pos]; {
		case c == '\n':
			fresh = true
			s.pos++
		case c == ' ' || c == '\t' || c == '\r':
			s.pos++
		case s.ahead("--"), fresh && (c == '\\' || c == '#' && s.backslash):
			s.pos = s.lineEnd()
		case s.ahead("/*!"):
			s.executed = true
			for s.pos += 3; s.pos < to && src[s.pos] >= '0' && src[s.pos] <= '9'; {
				s.pos++
			}
		case s.executed && s.ahead("*/"):
			s.executed = false
			s.pos += 2
		case s.ahead("/*"):
			s.pos = s.comment()
		case fresh && s.client():
		default:
			fresh = false
			s.token()
		}
	}
	return s.out
}

func (s *scanner) ahead(prefix string) bool { return strings.HasPrefix(s.src[s.pos:], prefix) }

// comment is the offset behind the comment at the current offset. PostgreSQL
// and T-SQL nest them.
func (s *scanner) comment() int {
	for i, depth := s.pos+2, 1; !s.flat && !s.backslash && i < len(s.src); i++ {
		switch {
		case strings.HasPrefix(s.src[i:], "/*"):
			depth++
			i++
		case strings.HasPrefix(s.src[i:], "*/"):
			if depth--; depth == 0 {
				return i + 2
			}
			i++
		}
	}
	s.flat = true
	return s.after("*/", s.pos+2)
}

// after is the offset behind the next end at or after from, or the end.
func (s *scanner) after(end string, from int) int {
	from = min(from, len(s.src))
	if i := strings.Index(s.src[from:], end); i >= 0 {
		return from + i + len(end)
	}
	return len(s.src)
}

func (s *scanner) lineEnd() int {
	if i := strings.IndexByte(s.src[s.pos:], '\n'); i >= 0 {
		return s.pos + i
	}
	return len(s.src)
}

// add appends a token from the current offset to to and moves behind it.
func (s *scanner) add(kind tokenKind, to int) {
	s.out = append(s.out, token{kind: kind, from: s.pos, to: to})
	s.pos = to
}

// client takes a line that only a client reads, at its first character.
func (s *scanner) client() bool {
	line := strings.Fields(s.src[s.pos:s.lineEnd()])
	switch {
	case len(line) == 2 && strings.EqualFold(line[0], "DELIMITER"):
		if s.delimiter = line[1]; s.delimiter == ";" {
			s.delimiter = ""
		}
	case len(line) == 1 && (line[0] == "/" || strings.EqualFold(line[0], "GO")):
	default:
		return false
	}
	s.add(stop, s.lineEnd())
	return true
}

// token takes the one token at the current offset.
func (s *scanner) token() {
	c := s.src[s.pos]
	switch {
	case s.delimiter != "" && s.ahead(s.delimiter):
		s.add(stop, s.pos+len(s.delimiter))
	case c == '\'':
		// The E of PostgreSQL's E'...' is the token before.
		last := len(s.out) - 1
		escape := last >= 0 && s.out[last].to == s.pos && strings.EqualFold(s.src[s.out[last].from:s.pos], "e")
		s.literal(s.quoteEnd(s.backslash || escape), 1)
	case c == '"' || c == '`':
		s.add(quoted, s.quoteEnd(false))
	case c == '[' && s.bracketed() > 0:
		s.add(quoted, s.bracketed())
	case c == '$' && s.dollar() > 0:
		tag := s.src[s.pos : s.pos+s.dollar()]
		s.literal(s.after(tag, s.pos+len(tag)), len(tag))
	case letter(c) || c >= '0' && c <= '9' || (c == '@' || c == '#') && s.pos+1 < len(s.src) && letter(s.src[s.pos+1]):
		end := s.pos + 1
		for end < len(s.src) && (letter(s.src[end]) || s.src[end] >= '0' && s.src[end] <= '9' || s.src[end] == '$') {
			end++
		}
		s.add(word, end)
	default:
		s.add(punct, s.pos+1)
		if c == ';' {
			s.skipCopy()
		}
	}
}

// literal adds a string up to end whose quotes are width bytes long.
func (s *scanner) literal(end, width int) {
	inner := min(s.pos+width, end)
	s.add(text, end)
	t := &s.out[len(s.out)-1]
	t.inner, t.innerEnd = inner, max(inner, end-width)
}

// quoteEnd is the offset behind the quote closing the one at the current
// offset; a doubled quote stands for itself.
func (s *scanner) quoteEnd(escape bool) int {
	quote := s.src[s.pos]
	for i := s.pos + 1; i < len(s.src); i++ {
		switch {
		case escape && s.src[i] == '\\':
			i++
		case s.src[i] != quote:
		case i+1 < len(s.src) && s.src[i+1] == quote:
			i++
		default:
			return i + 1
		}
	}
	return len(s.src)
}

// bracketed is the offset behind a T-SQL name [x] at the current offset, 0
// for the subscript of an array.
func (s *scanner) bracketed() int {
	if last := len(s.out) - 1; last >= 0 && s.out[last].to == s.pos && s.src[s.pos-1] != '.' && s.src[s.pos-1] != '(' && s.src[s.pos-1] != ',' {
		return 0
	}
	// 128 characters are the longest name T-SQL takes.
	end := strings.IndexAny(s.src[s.pos:min(s.pos+130, len(s.src))], "]\n")
	if end < 2 || s.src[s.pos+end] == '\n' || !letter(s.src[s.pos+1]) {
		return 0
	}
	return s.pos + end + 1
}

// dollar is the length of the $tag$ at the current offset, 0 for none.
func (s *scanner) dollar() int {
	for i := s.pos + 1; i < len(s.src); i++ {
		switch c := s.src[i]; {
		case c == '$':
			return i + 1 - s.pos
		case !letter(c) && (c < '0' || c > '9' || i == s.pos+1):
			return 0
		}
	}
	return 0
}

// skipCopy moves behind the rows that follow COPY ... FROM stdin;.
func (s *scanner) skipCopy() {
	stmt := s.out[:len(s.out)-1]
	for i := len(stmt) - 1; i >= 0; i-- {
		if stmt[i].kind == stop || s.src[stmt[i].from:stmt[i].to] == ";" {
			stmt = stmt[i+1:]
			break
		}
	}
	if len(stmt) == 0 || !is(s.src, stmt[0], "copy") {
		return
	}
	for i := range stmt[1:] {
		if is(s.src, stmt[i], "from") && is(s.src, stmt[i+1], "stdin") {
			s.pos = s.after("\n\\.", s.pos)
			return
		}
	}
}

func letter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c >= 0x80
}

// is says whether t is one of the keywords, given in lower case.
func is(src string, t token, keywords ...string) bool {
	return t.kind == word && slices.Contains(keywords, strings.ToLower(src[t.from:t.to]))
}

// split cuts tokens into statements at each ";" and each stop, and before a
// CREATE TABLE and its like, which T-SQL lets follow without either. A trigger
// or routine written with BEGIN ... END holds its body's semicolons.
//
// shortcut: PL/SQL's declarations stand before that BEGIN, and a T-SQL body
// may have none, so what follows their first ";" belongs to the file; keep the
// statement open up to the "/" or GO if a project needs those edges.
func split(src string, toks []token) [][]token {
	var out [][]token
	start, depth, routine := 0, 0, false
	for i, t := range toks {
		if t.kind == stop || depth == 0 && src[t.from:t.to] == ";" {
			if i > start {
				out = append(out, toks[start:i])
			}
			start, depth, routine = i+1, 0, false
			continue
		}
		var next token
		if i+1 < len(toks) {
			next = toks[i+1]
		}
		if i > start && !routine && is(src, t, "create") && next.kind == word && kinds[strings.ToLower(src[next.from:next.to])] != "" &&
			!is(src, toks[i-1], "grant", "revoke", "deny", "show") && src[toks[i-1].from] != ',' {
			out = append(out, toks[start:i])
			start = i
		}
		if !is(src, toks[start], "create", "alter") {
			continue
		}
		switch {
		case is(src, t, "trigger", "function", "procedure", "proc", "event"):
			routine = true
		case !routine:
		case is(src, t, "begin") && !is(src, next, "tran", "transaction"), depth > 0 && is(src, t, "case") && !is(src, toks[i-1], "end"):
			depth++
		case is(src, t, "end") && !is(src, next, "if", "loop", "while", "repeat", "for"):
			depth = max(0, depth-1)
		}
	}
	if start < len(toks) {
		out = append(out, toks[start:])
	}
	return out
}
