// Package svelte extracts the nodes and raw edges of one Svelte component on
// the shared tree-sitter core, with its script and its styles as embedded
// parts.
//
// The one node of its own is the file, which stands for the component. The
// bodies of its <script> elements, the instance script and the module script
// (module, context="module"), share one scope and are one part, TypeScript as
// soon as one of them says so (lang="ts", lang="typescript" or
// type="text/typescript"); the bodies of its <style> elements are a CSS or, with
// lang="scss", an SCSS part. Both are read by those languages' extractors
// from a copy of the component with everything else blanked (embed.Mask).
// Only an element at the top level of the component is its script or its
// style: one inside <svelte:head> or an {#if} is markup. Sass's indented
// syntax, Less and Stylus are not read.
//
// From the template, all from the file node:
//
//   - a component tag, <Child>, <ui.Child> or <svelte:component this={Child}>,
//     is a references edge with Member component, once per name
//   - every class of a class attribute and every class:name directive is a
//     references edge with Member css.class, once per name
//   - an attribute whose value is a function by its name is a calls edge:
//     onclick={go}, on:click={go}, {onclick}, use:go, transition:go, in:go,
//     out:go, animate:go and {@attach go}
//   - what an expression calls is what the JavaScript or TypeScript extractor
//     finds in it. The expressions are read together, each as [expression],
//     from a copy of the component that holds nothing else
//
// A name the template itself binds, by {#each}, {:then}, {:catch},
// {#snippet}, {@const}, a declaration tag or let:, is no name of the script:
// nothing that uses it in the template gives an edge, anywhere in the file.
//
// Three forms the grammar rejects are blanked before it reads the
// component: the word of {@attach …}, which leaves a shorthand attribute, the
// type parameters of {#snippet name<T>(…)}, and an & that starts no entity. Three gaps stay: {#each …}
// without "as" loses the calls of its own expression, a comment between the
// attributes of a tag takes the attributes up to the next value with it, and
// a class in an expression, class={[…]}, is no class.
//
// The node types read here, as gotreesitter builds them
// (treesitter.Parser):
//
//	document                         elements, blocks, tags, text as children; ERROR when an
//	                                 element is left open, its tags then bare inside it
//	script_element, style_element    a start_tag, a raw_text when the body holds anything, an
//	                                 end_tag
//	start_tag, self_closing_tag      "<", a tag_name, attribute children, ">" or "/>"
//	attribute                        an attribute_name, then "=" and an expression, an
//	                                 attribute_value or a quoted_attribute_value; for {name} and
//	                                 {...rest} an attribute_name that holds the braces
//	raw_text                         the body of a script or a style
//	svelte_raw_text                  the code of an expression, a block or a tag, unparsed
//	each_start                       the list, "as", then binding, index and (key) as one text
//	await_start                      the promise, with "then x" or "catch x" in the same text
//	then_start, catch_start          the name they bind
//	snippet_start                    a snippet_name and the parameters
//	const_tag                        "@const", then the declaration
//	expression                       {…}, a declaration tag {const …} or {let …} too
//	ERROR                            what the grammar rejected, tags and elements inside it
package svelte

import (
	"bytes"
	"cmp"
	"regexp"
	"slices"
	"strings"
	"sync"

	gts "github.com/odvcencio/gotreesitter"
	sveltegrammar "github.com/odvcencio/gotreesitter/grammars/svelte"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/embed"
	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/model"
)

// version is this extractor's identity. Bump it by hand whenever the nodes
// or edges below change shape or meaning; the extract cache and the graph's
// meta key on it (see golang.Version for what a forgotten bump costs). A
// component's cache entry carries its parts as well, so it is bumped with
// the version of every extractor it embeds; TestEmbeddedVersionsArePinned
// fails when one moves.
const version = "svelte/1"

// Language is the Svelte extractor as extract.Language describes one.
type Language struct{}

// Name is "svelte".
func (Language) Name() string { return "svelte" }

// Version is the Svelte version plus the tree-sitter runtime: a new runtime
// can build other trees from the same source.
func (Language) Version() string { return version + "@" + treesitter.Parser }

// Extensions is the component's; .svelte.js and .svelte.ts are modules of
// JavaScript and TypeScript.
func (Language) Extensions() []string { return []string{".svelte"} }

// File is this package's File.
func (Language) File(rel, source string) (extract.Result, error) { return File(rel, source) }

// File extracts one component. rel is its repo-relative, slash-separated
// path; source is its contents.
func File(rel, source string) (extract.Result, error) {
	return file(sveltegrammar.Language(), rel, source, embed.Read)
}

// file is File with the grammar and the reader of the parts handed in: the
// grammars build a tree from any input, and only a missing grammar makes a
// parse fail.
func file(lang *gts.Language, rel, source string, read func(lang, rel, source string) (extract.Result, error)) (extract.Result, error) {
	doc, err := treesitter.Parse(lang, rel, readable(source))
	if err != nil {
		return extract.Result{}, err
	}
	defer doc.Close()

	x := &extractor{doc: doc, source: source, fileID: model.NodeID(rel), handed: map[extract.RawEdge]bool{}, bound: map[string]bool{}}
	treesitter.Walk(doc.Root, x.visit)
	script := "javascript"
	if x.ts {
		script = "typescript"
	}
	parts, err := embed.Parts(rel, source, []embed.Part{
		{Lang: script, Spans: x.scripts, Sep: ';'},
		{Lang: "css", Spans: x.css},
		{Lang: "scss", Spans: x.scss},
	}, map[string]bool{}, read)
	if err != nil {
		return extract.Result{}, err
	}
	template, err := read(script, rel, bracketed(source, x.exprs))
	if err != nil {
		return extract.Result{}, err
	}
	for _, e := range template.Edges {
		// A function the template declares makes no node, so what it calls
		// is the component's.
		if e.Relation != model.RelationContains {
			e.Source = x.fileID
			x.edges = append(x.edges, e)
		}
	}
	return extract.Result{
		Path:     rel,
		Language: "svelte",
		Imports:  template.Imports,
		Nodes:    []model.Node{extract.FileNode(rel, source, embed.Covered(parts))},
		Edges: slices.DeleteFunc(x.edges, func(e extract.RawEdge) bool {
			return (e.Relation == model.RelationCalls || e.Member == "component") && x.bound[cmp.Or(e.Receiver, e.Name)]
		}),
		ParseErrors: doc.ParseErrors() + template.ParseErrors,
		Embedded:    parts,
	}, nil
}

// rejected are the forms the grammar rejects, each with what to blank as a
// group: the word of an attachment, the type parameters of a snippet, a bare
// ampersand.
var rejected = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`\{(@attach)\s|\{#snippet\s+[\w$]+\s*(<[^()]*>)\s*\(|(&)\s`)
})

// readable is source as the grammar reads it, at the same offsets.
func readable(source string) []byte {
	src := []byte(source)
	for _, m := range rejected().FindAllSubmatchIndex(src, -1) {
		for g := 2; g < len(m); g += 2 {
			if m[g] >= 0 {
				treesitter.Blank(src[m[g]:m[g+1]])
			}
		}
	}
	return src
}

// bracketed is source with everything outside spans blanked and each span
// written as [span], which makes any expression a statement of its own. A ;
// goes into the first blank before the next span; without one, [a][b] is no
// call either.
func bracketed(source string, spans [][2]int) string {
	out := []byte(embed.Mask(source, spans, 0))
	for i, s := range spans {
		out[s[0]-1], out[s[1]] = '[', ']'
		if i > 0 {
			between := out[spans[i-1][1]+1 : s[0]-1]
			if blank := bytes.IndexByte(between, ' '); blank >= 0 {
				between[blank] = ';'
			}
		}
	}
	return string(out)
}

// extractor gathers one component's edges and part bodies in document
// order.
type extractor struct {
	doc    *treesitter.Doc
	source string
	fileID model.NodeID

	edges  []extract.RawEdge
	handed map[extract.RawEdge]bool // every reference so far, without its line
	bound  map[string]bool          // the names the template binds

	scripts, css, scss [][2]int // byte spans of the bodies of each part
	ts                 bool     // a script says it is TypeScript
	exprs              [][2]int // byte spans of the template's expressions
}

// visit reads one node of the tree and goes on below it.
func (x *extractor) visit(n *gts.Node) bool {
	switch x.doc.Type(n) {
	case "start_tag", "self_closing_tag":
		x.tag(n)
	case "raw_text":
		x.body(n)
	case "snippet_name":
		x.bind(x.doc.Text(n))
	case "svelte_raw_text":
		x.code(n)
	}
	return true
}

// identifiers finds every name in a text.
var identifiers = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`[A-Za-z_$][\w$]*`) })

// bind files every name of pattern, a binding with its types and defaults,
// as one the template binds. A type's or a default's name among them costs
// an edge and never makes one.
func (x *extractor) bind(pattern string) {
	for _, name := range identifiers().FindAllString(pattern, -1) {
		x.bound[name] = true
	}
}

// awaited is a promise with the name it binds in the same tag.
var awaited = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?s)^(.*)\s(?:then|catch)(\s.*)$`) })

// declared is the text of a declaration tag, {const x = …} or {let x = …}.
var declared = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\s*(?:const|let)\s`) })

// stray is the text of a block's tag the grammar took for an expression,
// {/each} after an {#each} it rejected.
var stray = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\s*(?:[#:@]|/[a-z]+$)`) })

// code reads one piece of the template's code: what it binds, and the rest
// as an expression.
func (x *extractor) code(n *gts.Node) {
	from, to := int(n.StartByte()), int(n.EndByte())
	text := x.source[from:to]
	switch x.doc.Type(n.Parent()) {
	case "ERROR", "debug_tag":
		return
	case "snippet_start", "then_start", "catch_start":
		x.bind(text)
		return
	case "each_start":
		if p := n.PrevSibling(); x.doc.Type(p) == "as" {
			key := keyStart(text)
			x.bind(text[:key])
			from += key
		}
	case "await_start":
		if m := awaited().FindStringSubmatchIndex(text); m != nil {
			x.bind(text[m[4]:])
			to = from + m[3]
		}
	case "const_tag":
		from += x.declaration(text)
	case "expression":
		if stray().MatchString(text) {
			return
		}
		if declared().MatchString(text) {
			from += x.declaration(text)
		}
	default:
		// {...rest} in a tag: the dots are no part of the expression.
		if rest := strings.TrimLeft(text, " \t\r\n"); strings.HasPrefix(rest, "...") {
			from = to - len(rest) + len("...")
		}
	}
	if from < to {
		x.exprs = append(x.exprs, [2]int{from, to})
	}
}

// declaration binds the names of a declaration, the text before its first
// =, and is where its value starts: the end of text without one.
func (x *extractor) declaration(text string) int {
	names, _, _ := strings.Cut(text, "=")
	x.bind(names)
	return min(len(names)+1, len(text))
}

// keyStart is where the (key) of an {#each}'s binding starts, outside every
// bracket of the binding itself; the end of binding without one.
func keyStart(binding string) int {
	depth := 0
	for i, c := range binding {
		switch c {
		case '{', '[':
			depth++
		case '}', ']':
			depth--
		case '(':
			if depth == 0 {
				return i
			}
		}
	}
	return len(binding)
}

// named is a value that is one name, {f} or {ns.f}, in quotes or not.
var named = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^["']?\{\s*(?:([A-Za-z_$][\w$]*)\.)?([A-Za-z_$][\w$]*)\s*\}["']?$`)
})

// component is the name of a tag that renders a component: Child, or a
// member of any object. A lowercase name is an element.
var component = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^(?:([A-Za-z_$][\w$]*)\.)?([A-Za-z_$][\w$]*)$`)
})

// runs are the directives whose name is the function they run.
var runs = []string{"use", "transition", "in", "out", "animate"}

// tag reads one start or self-closing tag: the component it renders, its
// classes, and the functions its attributes hand over by name.
func (x *extractor) tag(t *gts.Node) {
	name := ""
	for _, c := range t.Children() {
		switch x.doc.Type(c) {
		case "tag_name":
			name = x.doc.Text(c)
			if m := component().FindStringSubmatch(name); m != nil && (m[1] != "" || name[0] >= 'A' && name[0] <= 'Z') {
				x.reference(m[1], m[2], "component", c)
			}
		case "attribute":
			x.attribute(name, c)
		}
	}
}

// attribute reads one attribute of the tag named tag.
func (x *extractor) attribute(tag string, a *gts.Node) {
	name, value := x.nameValue(a)
	function := named().FindStringSubmatch(value)
	directive, arg, _ := strings.Cut(name, ":")
	arg, _, _ = strings.Cut(arg, "|")
	switch {
	case name == "class":
		for _, c := range strings.Fields(static(value)) {
			if !strings.Contains(c, "{") {
				x.reference("", c, "css.class", a)
			}
		}
	case directive == "class":
		x.reference("", arg, "css.class", a)
	case directive == "let":
		x.bind(arg)
		x.bind(value)
	case tag == "svelte:component" && name == "this" && function != nil:
		x.reference(function[1], function[2], "component", a)
	case slices.Contains(runs, directive) && arg != "":
		recv, f, ok := strings.Cut(arg, ".")
		if !ok {
			recv, f = "", arg
		}
		x.call(recv, f, a)
	case strings.HasPrefix(name, "on") && function != nil:
		x.call(function[1], function[2], a)
	case strings.HasPrefix(name, "{"):
		// {onclick} is onclick={onclick}; {@attach go} arrives without its
		// word.
		m := named().FindStringSubmatch(name)
		if m != nil && (strings.HasPrefix(m[2], "on") && m[1] == "" || strings.HasPrefix(x.source[a.StartByte():], "{@attach")) {
			x.call(m[1], m[2], a)
		}
	}
}

// nameValue is an attribute's name and its value as written, "" for a name
// alone.
func (x *extractor) nameValue(a *gts.Node) (name, value string) {
	for _, c := range a.Children() {
		switch x.doc.Type(c) {
		case "attribute_name":
			name = x.doc.Text(c)
		case "attribute_value", "quoted_attribute_value", "expression":
			value = x.doc.Text(c)
		}
	}
	return name, value
}

// static is a value without its quotes and with a { for each expression, so
// that a class glued to one, btn-{size}, shows it.
// shortcut: a lone brace in a string of an expression miscounts and loses
// the classes after it, read the tree's expression nodes if that occurs.
func static(value string) string {
	var b strings.Builder
	depth := 0
	for _, c := range strings.Trim(value, "\"'") {
		switch {
		case c == '{':
			if depth == 0 {
				b.WriteRune(c)
			}
			depth++
		case c == '}':
			depth--
		case depth == 0:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// reference records a component or a class the template names at n, once
// per name.
func (x *extractor) reference(receiver, name string, member model.Kind, n *gts.Node) {
	e := extract.RawEdge{Source: x.fileID, Relation: model.RelationReferences, Receiver: receiver, Name: name, Member: member, File: x.doc.Rel}
	if x.handed[e] {
		return
	}
	x.handed[e] = true
	e.Line = line(n)
	x.edges = append(x.edges, e)
}

// call records a function the attribute n hands over by its name.
func (x *extractor) call(receiver, name string, n *gts.Node) {
	x.edges = append(x.edges, extract.RawEdge{Source: x.fileID, Relation: model.RelationCalls, Receiver: receiver, Name: name, File: x.doc.Rel, Line: line(n)})
}

// line is the 1-based line a node starts on.
func line(n *gts.Node) int { return int(n.StartPoint().Row) + 1 }

// body files the body of a script or a style of the component under its
// part. Its tag is the start_tag before it: inside its element, or beside it
// where an element left open broke the tree up.
func (x *extractor) body(n *gts.Node) {
	holder := n.Parent()
	if t := x.doc.Type(holder); t == "script_element" || t == "style_element" {
		holder = holder.Parent()
	}
	t := n.PrevSibling()
	if holder.Parent() != nil || x.doc.Type(t) != "start_tag" {
		return
	}
	tag, lang, typ := "", "", ""
	for _, c := range t.Children() {
		switch x.doc.Type(c) {
		case "tag_name":
			tag = x.doc.Text(c)
		case "attribute":
			switch name, value := x.nameValue(c); name {
			case "lang":
				lang = static(value)
			case "type":
				typ = static(value)
			}
		}
	}
	span := [2]int{int(n.StartByte()), int(n.EndByte())}
	switch {
	case tag == "script":
		x.scripts = append(x.scripts, span)
		x.ts = x.ts || lang == "ts" || lang == "typescript" || typ == "text/typescript"
	case lang == "scss" || typ == "text/scss":
		x.scss = append(x.scss, span)
	case lang == "" || lang == "css" || lang == "postcss":
		x.css = append(x.css, span)
	}
}
