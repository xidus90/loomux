// Package vue extracts the nodes and raw edges of one Vue single-file
// component on the shared tree-sitter core, with its scripts and styles as
// embedded parts.
//
// The component is its file: the one node of its own. The bodies of
// <script> and <script setup> of one language are read as one part
// (extract.Result.Embedded) by the ECMAScript extractor -- JavaScript
// without a lang or with js, TypeScript with ts --, those of <style> as CSS
// without a lang or with css or postcss, and as SCSS with scss, from a copy
// of the file with everything else blanked (embed.Mask). Any other lang --
// tsx, jsx, less, sass, stylus -- makes no part. A block with src is an
// extract.Import of Kind "script" or "stylesheet" and has no body.
//
// The <template> hands over from the file, once per name, on the first line
// that names it: a component tag, <MyButton>, <my-button> or <Form.Input>,
// as a references edge with Member "component"; every class of a plain
// class attribute as a references edge with Member css.class; and the
// function a @click or v-on:click names, go, or starts by calling, go($event),
// as a calls edge. A lowercase tag without a hyphen is an HTML element. A
// template in another language (pug) and a custom block (<docs>, <i18n>)
// name nothing.
//
// Not read: a bound :class, an arrow function or a member as a handler,
// v-on with an object, and calls in {{ }} and in any other directive. The
// methods of an options object, export default { methods: … }, have no
// node, as in any JavaScript file, so a handler that names one has no edge.
//
// The node types read here, as gotreesitter builds them
// (treesitter.Parser):
//
//	document                         the blocks: script_element, style_element, template_element,
//	                                 element for a custom block, comment
//	script_element, style_element    a start_tag, a raw_text (empty for an empty body), an end_tag
//	template_element                 a start_tag, elements, text, interpolation, an end_tag; a
//	                                 <template> inside the template too
//	element                          a start_tag, children and an end_tag, or a self_closing_tag
//	start_tag, self_closing_tag      "<", a tag_name, attribute and directive_attribute children
//	attribute                        an attribute_name, then "=" and a quoted_attribute_value or an
//	                                 attribute_value; a name alone for a boolean
//	directive_attribute              "@" or a directive_name (v-on), then ":" and a directive_value,
//	                                 directive_modifiers, "=" and the value as above; a directive
//	                                 without a value takes the one after it into its node
//	quoted_attribute_value           the quotes around one attribute_value, none when empty
//	raw_text                         the body of a script or a style
package vue

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	gts "github.com/odvcencio/gotreesitter"
	vuegrammar "github.com/odvcencio/gotreesitter/grammars/vue"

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
const version = "vue/1"

// Language is the Vue extractor as extract.Language describes one.
type Language struct{}

// Name is "vue".
func (Language) Name() string { return "vue" }

// Version is the Vue version plus the tree-sitter runtime: a new runtime
// can build other trees from the same source.
func (Language) Version() string { return version + "@" + treesitter.Parser }

// Extensions is ".vue" alone.
func (Language) Extensions() []string { return []string{".vue"} }

// File is this package's File.
func (Language) File(rel, source string) (extract.Result, error) { return File(rel, source) }

// File extracts one component. rel is its repo-relative, slash-separated
// path; source is its contents.
func File(rel, source string) (extract.Result, error) {
	return file(vuegrammar.Language(), rel, source, embed.Read)
}

// file is File with the grammar and the reader of the parts handed in: the
// grammars build a tree from any input, and only a missing grammar makes a
// parse fail.
func file(lang *gts.Language, rel, source string, read func(lang, rel, source string) (extract.Result, error)) (extract.Result, error) {
	doc, err := treesitter.Parse(lang, rel, []byte(source))
	if err != nil {
		return extract.Result{}, err
	}
	defer doc.Close()

	x := &extractor{doc: doc, bodies: map[string][][2]int{}, handed: map[extract.RawEdge]bool{}}
	for _, c := range doc.Root.Children() {
		switch doc.Type(c) {
		case "script_element":
			x.block(c, "script", scriptLangs)
		case "style_element":
			x.block(c, "stylesheet", styleLangs)
		case "template_element":
			if l := get(x.attributes(c.Child(0)), "lang"); l == "" || l == "html" {
				treesitter.Walk(c, x.visit)
			}
		}
	}
	parts, err := embed.Parts(rel, source, []embed.Part{
		{Lang: "javascript", Spans: x.bodies["javascript"], Sep: ';'},
		{Lang: "typescript", Spans: x.bodies["typescript"], Sep: ';'},
		{Lang: "css", Spans: x.bodies["css"]},
		{Lang: "scss", Spans: x.bodies["scss"]},
	}, map[string]bool{}, read)
	if err != nil {
		return extract.Result{}, err
	}
	return extract.Result{
		Path:        rel,
		Language:    "vue",
		Imports:     x.imports,
		Nodes:       []model.Node{extract.FileNode(rel, source, embed.Covered(parts))},
		Edges:       x.edges,
		ParseErrors: doc.ParseErrors(),
		Embedded:    parts,
	}, nil
}

// scriptLangs and styleLangs are the part a block's lang is read in; one
// not listed has none.
var (
	scriptLangs = map[string]string{"": "javascript", "js": "javascript", "ts": "typescript"}
	styleLangs  = map[string]string{"": "css", "css": "css", "postcss": "css", "scss": "scss"}
)

// extractor gathers one component's edges and part bodies in document order.
type extractor struct {
	doc     *treesitter.Doc
	imports []extract.Import
	edges   []extract.RawEdge
	handed  map[extract.RawEdge]bool // every handover so far, without its line
	bodies  map[string][][2]int      // part language -> byte spans of its bodies
}

// block files the body of a <script> or <style> under its part, or the file
// its src names as an import of kind.
func (x *extractor) block(n *gts.Node, kind string, langs map[string]string) {
	as := x.attributes(n.Child(0))
	if src := get(as, "src"); src != "" {
		x.imports = append(x.imports, extract.Import{Kind: kind, Path: src})
		x.edges = append(x.edges, extract.RawEdge{
			Source: model.NodeID(x.doc.Rel), Relation: model.RelationImports, Specifier: src, File: x.doc.Rel, Line: line(n),
		})
		return
	}
	lang, ok := langs[get(as, "lang")]
	for _, c := range n.Children() {
		if ok && x.doc.Type(c) == "raw_text" && c.StartByte() < c.EndByte() {
			x.bodies[lang] = append(x.bodies[lang], [2]int{int(c.StartByte()), int(c.EndByte())})
		}
	}
}

// visit reads one node of the template and goes on below it.
func (x *extractor) visit(n *gts.Node) bool {
	switch x.doc.Type(n) {
	case "tag_name":
		if x.doc.Type(n.Parent()) != "end_tag" {
			x.component(x.doc.Text(n), line(n))
		}
	case "attribute", "directive_attribute":
		a := x.attribute(n)
		switch {
		case a.name == "class":
			for _, c := range strings.Fields(a.value) {
				x.handoff(extract.RawEdge{Relation: model.RelationReferences, Name: c, Member: model.Kind(extract.NamespaceCSSClass)}, line(n))
			}
		case x.listens(n):
			if m := handler().FindStringSubmatch(a.value); m != nil {
				x.handoff(extract.RawEdge{Relation: model.RelationCalls, Name: m[1]}, line(n))
			}
		}
	}
	return true
}

// listens says whether the value of a directive is an event handler: one of
// @x or v-on:x. The grammar joins a directive without a value and the next
// one, :title @close="go", in one node; the last of them has the value. It
// splits v-on:update:x at the second colon, and that handler is lost;
// @update:x is one node.
func (x *extractor) listens(n *gts.Node) bool {
	on, name, end := false, "", uint32(0)
	for _, c := range n.Children() {
		switch x.doc.Type(c) {
		case "=":
			return on
		case "directive_name":
			on, name = false, x.doc.Text(c)
		case "@", "#", ":":
			// One right after an argument belongs to it: @update:open.
			if name != "" || c.StartByte() != end {
				on, name = x.doc.Type(c) == "@" || name == "v-on", ""
			}
		}
		end = c.EndByte()
	}
	return false
}

// component hands over a tag that can only be a component: one with a
// capital, a hyphen or a member of a namespace.
func (x *extractor) component(tag string, line int) {
	if !strings.ContainsAny(tag, "-.") && !strings.ContainsFunc(tag, unicode.IsUpper) {
		return
	}
	recv, name, member := strings.Cut(tag, ".")
	if !member {
		recv, name = "", tag
	}
	x.handoff(extract.RawEdge{Relation: model.RelationReferences, Name: name, Receiver: recv, Member: "component"}, line)
}

// handler is a handler that is one name, or starts with a plain call.
var handler = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\s*([A-Za-z_$][\w$]*)\s*(?:\(|$)`) })

// handoff records e from the file, once per name, on the first line.
func (x *extractor) handoff(e extract.RawEdge, line int) {
	if x.handed[e] {
		return
	}
	x.handed[e] = true
	e.Source, e.File, e.Line = model.NodeID(x.doc.Rel), x.doc.Rel, line
	x.edges = append(x.edges, e)
}

// attribute is one attribute of a tag with its value as written, "" for a
// boolean. A directive's name is its shorthand or v-x, without the argument.
type attribute struct{ name, value string }

// attributes are the attributes of a tag in order.
func (x *extractor) attributes(t *gts.Node) []attribute {
	var out []attribute
	for _, c := range t.Children() {
		if x.doc.Type(c) == "attribute" {
			out = append(out, x.attribute(c))
		}
	}
	return out
}

// attribute reads one attribute or directive_attribute.
func (x *extractor) attribute(n *gts.Node) attribute {
	a := attribute{name: x.doc.Text(n.Child(0))}
	switch v := n.Child(n.ChildCount() - 1); x.doc.Type(v) {
	case "attribute_value":
		a.value = x.doc.Text(v)
	case "quoted_attribute_value":
		a.value = strings.Trim(x.doc.Text(v), `"'`)
	}
	return a
}

// get is the value of the attribute name, "" without one.
func get(as []attribute, name string) string {
	if i := slices.IndexFunc(as, func(a attribute) bool { return a.name == name }); i >= 0 {
		return as[i].value
	}
	return ""
}

// line is the 1-based line a node starts on.
func line(n *gts.Node) int { return int(n.StartPoint().Row) + 1 }
