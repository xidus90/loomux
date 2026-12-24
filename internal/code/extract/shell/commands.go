package shell

import (
	"path"
	"slices"
	"strings"

	gts "github.com/odvcencio/gotreesitter"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/model"
)

// wrappers run the command their operands name; none of them runs a
// function.
var wrappers = []string{"builtin", "command", "env", "exec", "nice", "nohup", "sudo"}

// interpreters run the script their first operand names.
var interpreters = []string{"bash", "dash", "ksh", "sh"}

// command reads the words of one simple command of source: a call of the
// function it names, or an import of the script it sources or runs.
func (x *extractor) command(words []*gts.Node, source model.NodeID) {
	call := func(n *gts.Node) {
		if name, ok := x.value(n); ok && name != "" && !strings.ContainsAny(name, "/ \t\n") {
			x.calls = append(x.calls, extract.RawEdge{
				Source: source, Relation: model.RelationCalls, Name: name, File: x.doc.Rel, Line: line(n),
			})
		}
	}
	call(words[0])
	name, _ := x.value(words[0])
	if name == "time" && len(words) > 1 {
		words = words[1:] // a keyword: what follows is a command of its own
		call(words[0])
		name, _ = x.value(words[0])
	}
	// A handler of trap that is one word runs in the script itself.
	if name == "trap" && len(words) > 1 {
		call(words[1])
	}
	for slices.Contains(wrappers, name) {
		words = words[1:]
		// An option's own operand stays and names no script: no edge, where
		// skipping it would be a guess.
		for len(words) > 0 && skipped(x.doc.Text(words[0])) {
			words = words[1:]
		}
		if len(words) == 0 {
			return
		}
		name, _ = x.value(words[0])
	}
	switch {
	case name == "source" || name == ".":
		if len(words) > 1 && x.doc.Text(words[1]) == "--" {
			words = words[1:]
		}
		// source -p looks the file up on a path of its own.
		if len(words) > 1 && !strings.HasPrefix(x.doc.Text(words[1]), "-") {
			x.load(words[1], "source")
		}
	case slices.Contains(interpreters, path.Base(name)):
		if script := x.operand(words[1:]); script != nil {
			x.load(script, "run")
		}
	case strings.Contains(name, "/"):
		x.load(words[0], "run")
	}
}

// skipped says whether a wrapper's word stands before the command it runs:
// an option, or an assignment of env.
func skipped(word string) bool {
	return strings.HasPrefix(word, "-") || strings.Contains(word, "=")
}

// words are the name and the arguments of a command.
func (x *extractor) words(cmd *gts.Node) []*gts.Node {
	var out []*gts.Node
	for _, c := range cmd.Children() {
		switch t := x.doc.Type(c); {
		case t == "command_name":
			out = append(out, c.Child(0))
		case t == "variable_assignment" || strings.HasSuffix(t, "_redirect"):
		default:
			out = append(out, c)
		}
	}
	return out
}

// operand is the script an interpreter's arguments name, nil for none: with
// -c the commands stand in the line, with -s they come from stdin.
func (x *extractor) operand(args []*gts.Node) *gts.Node {
	for i := 0; i < len(args); i++ {
		switch a := x.doc.Text(args[i]); {
		case a == "--":
			args = args[i+1:]
			if len(args) == 0 {
				return nil
			}
			return args[0]
		case a == "--rcfile" || a == "--init-file":
			i++
		case strings.HasPrefix(a, "--"):
		case strings.HasPrefix(a, "-") && strings.ContainsAny(a, "cs"):
			return nil
		case strings.HasPrefix(a, "-") || strings.HasPrefix(a, "+"):
			if strings.ContainsAny(a, "oO") {
				i++ // the option's name
			}
		default:
			return args[i]
		}
	}
	return nil
}

// load records an import of the script n names, when n says which.
func (x *extractor) load(n *gts.Node, kind string) {
	p, ok := x.value(n)
	if !ok || p == "" {
		return
	}
	x.imports = append(x.imports, extract.Import{Path: p, Kind: kind})
	x.importEdges = append(x.importEdges, extract.RawEdge{
		Source: x.fileID, Relation: model.RelationImports, Specifier: p, File: x.doc.Rel, Line: line(n),
	})
}

// value is the text a word stands for, false when it holds an expansion
// other than the script's own directory.
func (x *extractor) value(n *gts.Node) (string, bool) {
	text := x.doc.Text(n)
	switch x.doc.Type(n) {
	case "word":
		return unescape(text), true
	case "number", "string_content":
		return text, true
	case "raw_string":
		return strings.Trim(text, "'"), true
	case "string", "concatenation":
		out := ""
		for _, c := range n.Children() {
			if x.doc.Text(c) == "\"" {
				continue
			}
			v, ok := x.value(c)
			// White space opens a token only where it is part of the string.
			if !ok || x.doc.Type(c) != "string_content" && strings.TrimLeft(x.doc.Text(c), " \t\n") != x.doc.Text(c) {
				return "", false
			}
			out += v
		}
		return out, true
	case "simple_expansion", "expansion":
		if v, ok := x.vars[strings.Trim(text, "${}")]; ok {
			return v, true
		}
		return extract.ScriptDir, slices.Contains([]string{"${0%/*}", "${BASH_SOURCE%/*}", "${BASH_SOURCE[0]%/*}"}, text)
	case "command_substitution":
		return x.ownDir(n)
	}
	return "", false
}

// unescape drops the backslashes of an unquoted word.
func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// ownDir reads the substitutions that print a directory by way of the
// script's own: $(dirname "$0"), with BASH_SOURCE for $0, $(dirname DIR) and
// $(cd DIR && pwd), each DIR a path below extract.ScriptDir. $0 in a sourced file names
// the script that sources it; the edge still needs the file to be there.
func (x *extractor) ownDir(sub *gts.Node) (string, bool) {
	kids := sub.Children()
	if len(kids) != 3 {
		return "", false
	}
	cmd := kids[1]
	if x.doc.Type(cmd) == "list" {
		// cd DIR && pwd, the cd perhaps with its output sent away.
		parts := cmd.Children()
		if x.doc.Text(parts[1]) != "&&" || !slices.Contains([]string{"pwd", "pwd -P"}, x.doc.Text(parts[2])) {
			return "", false
		}
		if cmd = parts[0]; x.doc.Type(cmd) == "redirected_statement" {
			cmd = cmd.Child(0)
		}
		if arg := x.argument(cmd, "cd"); arg != nil {
			v, ok := x.value(arg)
			return v, ok && strings.HasPrefix(v, extract.ScriptDir)
		}
		return "", false
	}
	arg := x.argument(cmd, "dirname")
	if arg == nil {
		return "", false
	}
	switch strings.Trim(x.doc.Text(arg), "\"") {
	case "$0", "${0}", "$BASH_SOURCE", "${BASH_SOURCE}", "${BASH_SOURCE[0]}", "${BASH_SOURCE[0]:-$0}":
		return extract.ScriptDir, true
	}
	v, ok := x.value(arg)
	return v + "/..", ok && strings.HasPrefix(v, extract.ScriptDir)
}

// argument is the one argument of a command called name, options aside, nil
// for any other command.
func (x *extractor) argument(cmd *gts.Node, name string) *gts.Node {
	if x.doc.Type(cmd) != "command" {
		return nil
	}
	words := x.words(cmd)
	if len(words) == 0 || x.doc.Text(words[0]) != name {
		return nil
	}
	words = slices.DeleteFunc(words[1:], func(w *gts.Node) bool { return strings.HasPrefix(x.doc.Text(w), "-") })
	if len(words) != 1 {
		return nil
	}
	return words[0]
}

// ownVars fills vars with every variable the file binds once, by an
// assignment, to a path below extract.ScriptDir. A variable read assigns or one the
// environment sets is not seen as a second binding.
func (x *extractor) ownVars() {
	bound := map[string]int{}
	var assigned []*gts.Node
	var scan func(n *gts.Node)
	scan = func(n *gts.Node) {
		t := x.doc.Type(n)
		for _, c := range n.Children() {
			if x.doc.Type(c) == "variable_name" && t != "simple_expansion" && t != "expansion" {
				bound[x.doc.Text(c)]++
				if t == "variable_assignment" {
					assigned = append(assigned, n)
				}
			}
			scan(c)
		}
	}
	scan(x.doc.Root)
	for _, a := range assigned {
		kids := a.Children()
		name := x.doc.Text(kids[0])
		if bound[name] != 1 || len(kids) != 3 || x.doc.Text(kids[1]) != "=" {
			continue
		}
		if v, ok := x.value(kids[2]); ok && strings.HasPrefix(v, extract.ScriptDir) {
			x.vars[name] = v
		}
	}
}

// line is the 1-based line n starts on.
func line(n *gts.Node) int { return int(n.StartPoint().Row) + 1 }
