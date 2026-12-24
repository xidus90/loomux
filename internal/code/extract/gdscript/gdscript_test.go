package gdscript_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/gdscript"
	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/model"
)

const rel = "a/s.gd"

// extractSrc calls the package function and not Language{}.File: the code
// graph follows a package selector, and so sees these tests reach the
// extractor.
func extractSrc(t *testing.T, path, src string) extract.Result {
	t.Helper()
	r, err := gdscript.File(path, src)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// views is every node as most tests compare it: everything but its body.
func views(r extract.Result) []string {
	var out []string
	for _, n := range r.Nodes {
		out = append(out, fmt.Sprintf("%s %s owner=%s %s exported=%v sig=%q", n.ID, n.Kind, n.Owner, n.Span, n.Exported, n.Signature))
	}
	return out
}

func edgesOf(r extract.Result, rel model.Relation) []extract.RawEdge {
	var out []extract.RawEdge
	for _, e := range r.Edges {
		if e.Relation == rel {
			e.Line = 0 // lines are asserted in TestEdgeLines
			out = append(out, e)
		}
	}
	return out
}

func contains(src, dst model.NodeID) extract.RawEdge {
	return extract.RawEdge{Source: src, Relation: model.RelationContains, TargetID: dst, File: rel}
}

// same compares two lists and treats nil and empty as equal.
func same[T any](t *testing.T, what string, got, want []T) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got  %v\n want %v", what, got, want)
	}
}

const named = "@tool\nclass_name Sample\nextends Node\n\nsignal changed(value: int)\n\nstatic func make() -> Sample:\n\treturn null\n\nfunc _ready() -> void:\n\tpass\n\nclass Inner extends Node:\n\tfunc inner_fn():\n\t\tpass\n\n\tclass Deeper:\n\t\tfunc deep():\n\t\t\tpass\n"

func TestANamedScriptIsOneClassOverTheWholeFile(t *testing.T) {
	r := extractSrc(t, rel, named)
	same(t, "nodes", views(r), []string{
		`a/s.gd file owner= L1-L20 exported=true sig=""`,
		`a/s.gd#Sample class owner= L1-L19 exported=true sig="class_name Sample"`,
		`a/s.gd#Sample.changed signal owner=Sample L5-L5 exported=true sig="signal changed(value: int)"`,
		`a/s.gd#Sample.make method owner=Sample L7-L8 exported=true sig="static func make() -> Sample"`,
		`a/s.gd#Sample._ready method owner=Sample L10-L11 exported=false sig="func _ready() -> void"`,
		`a/s.gd#Sample.Inner class owner=Sample L13-L19 exported=true sig="class Inner extends Node"`,
		`a/s.gd#Sample.Inner.inner_fn method owner=Sample.Inner L14-L15 exported=true sig="func inner_fn()"`,
		`a/s.gd#Sample.Inner.Deeper class owner=Sample.Inner L17-L19 exported=true sig="class Deeper"`,
		`a/s.gd#Sample.Inner.Deeper.deep method owner=Sample.Inner.Deeper L18-L19 exported=true sig="func deep()"`,
	})
	same(t, "contains", edgesOf(r, model.RelationContains), []extract.RawEdge{
		contains("a/s.gd", "a/s.gd#Sample"),
		contains("a/s.gd#Sample", "a/s.gd#Sample.changed"),
		contains("a/s.gd#Sample", "a/s.gd#Sample.make"),
		contains("a/s.gd#Sample", "a/s.gd#Sample._ready"),
		contains("a/s.gd#Sample", "a/s.gd#Sample.Inner"),
		contains("a/s.gd#Sample.Inner", "a/s.gd#Sample.Inner.inner_fn"),
		contains("a/s.gd#Sample.Inner", "a/s.gd#Sample.Inner.Deeper"),
		contains("a/s.gd#Sample.Inner.Deeper", "a/s.gd#Sample.Inner.Deeper.deep"),
	})
	same(t, "extends", edgesOf(r, model.RelationExtends), []extract.RawEdge{
		{Source: "a/s.gd#Sample", Relation: model.RelationExtends, Name: "Node", File: rel},
		{Source: "a/s.gd#Sample.Inner", Relation: model.RelationExtends, Name: "Node", File: rel},
	})
	if r.Package != "Sample" || r.Language != "gdscript" || r.Path != rel || r.ParseErrors != 0 {
		t.Errorf("Package %q, Language %q, Path %q, ParseErrors %d", r.Package, r.Language, r.Path, r.ParseErrors)
	}
}

func TestAnUnnamedScriptHangsItsDefinitionsOnTheFile(t *testing.T) {
	r := extractSrc(t, rel, "extends Node\n\nsignal done\n\nfunc run():\n\tpass\n\nclass Helper:\n\tfunc help():\n\t\tpass\n")
	same(t, "nodes", views(r), []string{
		`a/s.gd file owner= L1-L11 exported=true sig=""`,
		`a/s.gd#done signal owner= L3-L3 exported=true sig="signal done"`,
		`a/s.gd#run function owner= L5-L6 exported=true sig="func run()"`,
		`a/s.gd#Helper class owner= L8-L10 exported=true sig="class Helper"`,
		`a/s.gd#Helper.help method owner=Helper L9-L10 exported=true sig="func help()"`,
	})
	same(t, "contains", edgesOf(r, model.RelationContains), []extract.RawEdge{
		contains("a/s.gd", "a/s.gd#done"),
		contains("a/s.gd", "a/s.gd#run"),
		contains("a/s.gd", "a/s.gd#Helper"),
		contains("a/s.gd#Helper", "a/s.gd#Helper.help"),
	})
	if r.Package != "" {
		t.Errorf("Package = %q, want none", r.Package)
	}
}

// Godot takes class_name anywhere at the top of the script, after extends
// too; the class still spans the file and owns every function.
func TestAClassNameAfterExtendsStillNamesTheScript(t *testing.T) {
	r := extractSrc(t, rel, "extends Node\nclass_name Late\nfunc f():\n\tpass\n")
	same(t, "nodes", views(r), []string{
		`a/s.gd file owner= L1-L5 exported=true sig=""`,
		`a/s.gd#Late class owner= L1-L4 exported=true sig="class_name Late"`,
		`a/s.gd#Late.f method owner=Late L3-L4 exported=true sig="func f()"`,
	})
}

// gotreesitter v0.55.1 reads `class_name` with no name on its line as a
// class named after the first word of the next line: here "func". Godot
// wants the name on the keyword's line, and so does the extractor.
func TestAClassNameWithoutANameOnItsLineNamesNothing(t *testing.T) {
	r := extractSrc(t, rel, "class_name\nfunc f():\n\tpass\n")
	same(t, "nodes", views(r), []string{`a/s.gd file owner= L1-L4 exported=true sig=""`})
	if r.Package != "" || r.ParseErrors == 0 {
		t.Errorf("Package %q, ParseErrors %d; want none and some", r.Package, r.ParseErrors)
	}
}

// A function the parser rebuilt around text it rejected gets no node; the
// next one it swallowed goes with it, the one after that is whole.
func TestABrokenHeaderGetsNoNode(t *testing.T) {
	r := extractSrc(t, rel, "func broken(:\n\tpass\n\nfunc after():\n\tpass\n\nfunc ok():\n\tpass\n")
	same(t, "nodes", views(r), []string{
		`a/s.gd file owner= L1-L9 exported=true sig=""`,
		`a/s.gd#ok function owner= L7-L8 exported=true sig="func ok()"`,
	})
	if r.ParseErrors == 0 {
		t.Error("ParseErrors = 0, want the rejected text counted")
	}
}

// func _init() is a constructor_definition without a name field; it is a
// method like any other, and what it calls and names is its own.
func TestAConstructorIsAMethodNamedInit(t *testing.T) {
	r := extractSrc(t, rel, "class_name X\n\nfunc _init(a: Foo):\n\tbar()\n")
	same(t, "nodes", views(r), []string{
		`a/s.gd file owner= L1-L5 exported=true sig=""`,
		`a/s.gd#X class owner= L1-L4 exported=true sig="class_name X"`,
		`a/s.gd#X._init method owner=X L3-L4 exported=false sig="func _init(a: Foo)"`,
	})
	const init = "a/s.gd#X._init"
	same(t, "calls", edgesOf(r, model.RelationCalls), []extract.RawEdge{edge(init, model.RelationCalls, "bar", "", "")})
	var refs []string
	for _, e := range edgesOf(r, model.RelationReferences) {
		refs = append(refs, string(e.Source)+" "+e.Name)
	}
	// A parameter hides any member of its name and is no reference.
	same(t, "references", refs, []string{init + " Foo"})
}

func TestAnEmptyScriptIsItsFileNode(t *testing.T) {
	r := extractSrc(t, rel, "")
	same(t, "nodes", views(r), []string{`a/s.gd file owner= L1-L1 exported=true sig=""`})
}

// Godot on Windows may save with CRLF; the nodes must not change with it.
func TestCRLFGivesTheSameNodes(t *testing.T) {
	lf := extractSrc(t, rel, named)
	crlf := extractSrc(t, rel, strings.ReplaceAll(named, "\n", "\r\n"))
	same(t, "nodes", views(crlf), views(lf))
	same(t, "edges", crlf.Edges, lf.Edges)
}

func TestLanguageDescribesTheExtractor(t *testing.T) {
	l := gdscript.Language{}
	if l.Name() != "gdscript" || l.Version() != "gdscript/10@"+treesitter.Parser || !reflect.DeepEqual(l.Extensions(), []string{".gd", ".godot", ".tres", ".tscn", ".uid"}) {
		t.Fatalf("Language = %q %q %v", l.Name(), l.Version(), l.Extensions())
	}
	r, err := l.File(rel, "func f():\n\tpass\n")
	if err != nil || len(r.Nodes) != 2 {
		t.Fatalf("Language.File = %v, %v", views(r), err)
	}
}

// edgeSrc holds every edge form of a script, probed on gotreesitter v0.55.1.
const edgeSrc = "class_name Sample extends \"res://base.gd\"\n\nconst Helper := preload(\"res://lib/helper.gd\")\nvar Scene = load(\"scenes/x.tscn\")\nvar nothing = preload()\n\nsignal changed\n\nfunc run(a: Foo = Foo.new()) -> Bar:\n\tbump()\n\tself.bump()\n\tHelper.make(1)\n\tOuter.Inner.go()\n\tself.box.open()\n\tselfish.go()\n\tsuper.run(a)\n\tsuper()\n\tchanged.emit()\n\temit_signal(\"changed\")\n\tget_node(\"x\").poke()\n\tvar r = load(\"res://y.gd\")\n\tif a is Qux:\n\t\tpass\n\treturn a as Quux\n\nclass Inner extends Outer.Base:\n\tpass\n"

func edge(src model.NodeID, r model.Relation, name, receiver, spec string) extract.RawEdge {
	return extract.RawEdge{Source: src, Relation: r, Name: name, Receiver: receiver, Specifier: spec, File: rel}
}

// callbacks are the edges an instance adds from src to the engine callbacks
// of a class: calls on the receiver of X.new(), references on the script a
// scene's node runs.
func callbacks(src model.NodeID, r model.Relation, receiver, spec string, line int) []extract.RawEdge {
	var out []extract.RawEdge
	for _, cb := range []string{
		"_init", "_notification", "_enter_tree", "_ready", "_exit_tree", "_process", "_physics_process",
		"_input", "_shortcut_input", "_unhandled_input", "_unhandled_key_input", "_gui_input", "_draw",
	} {
		file, _, _ := strings.Cut(string(src), "#")
		out = append(out, extract.RawEdge{Source: src, Relation: r, Name: cb, Receiver: receiver, Specifier: spec, File: file, Line: line})
	}
	return out
}

func TestEveryEdgeFormOfAScript(t *testing.T) {
	r := extractSrc(t, rel, edgeSrc)
	const run = "a/s.gd#Sample.run"
	same(t, "extends", edgesOf(r, model.RelationExtends), []extract.RawEdge{
		edge("a/s.gd#Sample", model.RelationExtends, "", "", "res://base.gd"),
		edge("a/s.gd#Sample.Inner", model.RelationExtends, "Base", "Outer", ""),
	})
	same(t, "imports", edgesOf(r, model.RelationImports), []extract.RawEdge{
		edge("a/s.gd", model.RelationImports, "", "", "res://lib/helper.gd"),
		edge("a/s.gd", model.RelationImports, "", "", "res://scenes/x.tscn"),
		edge("a/s.gd", model.RelationImports, "", "", "res://y.gd"),
	})
	same(t, "aliases", r.Imports, []extract.Import{
		{Alias: "Helper", Path: "res://lib/helper.gd"},
		{Alias: "Scene", Path: "res://scenes/x.tscn"},
	})
	same(t, "calls", edgesOf(r, model.RelationCalls), slices.Concat([]extract.RawEdge{
		edge(run, model.RelationCalls, "new", "Foo", ""),
	}, callbacks(run, model.RelationCalls, "Foo", "", 0), []extract.RawEdge{
		edge(run, model.RelationCalls, "bump", "", ""),
		edge(run, model.RelationCalls, "bump", "", ""),
		edge(run, model.RelationCalls, "make", "Helper", ""),
		edge(run, model.RelationCalls, "go", "Outer.Inner", ""),
		edge(run, model.RelationCalls, "open", "box", ""),
		// Only "self." is cut off; a name that starts with self is a name.
		edge(run, model.RelationCalls, "go", "selfish", ""),
		edge(run, model.RelationCalls, "run", "super", ""),
		edge(run, model.RelationCalls, "run", "super", ""),
		edge(run, model.RelationCalls, "emit", "changed", ""),
		edge(run, model.RelationCalls, "emit", "changed", ""),
		edge(run, model.RelationCalls, "get_node", "", ""),
	}))
	var refs []string
	for _, e := range edgesOf(r, model.RelationReferences) {
		refs = append(refs, string(e.Source)+" "+e.Name)
	}
	same(t, "references", refs, []string{
		run + " Foo", run + " Bar", run + " self", run + " Helper",
		run + " Outer", run + " selfish", run + " super", run + " changed", run + " Qux", run + " Quux",
	})
}

// A signal's parameter types are names it uses; its own name and its
// parameters are none.
func TestASignalReferencesItsParameterTypes(t *testing.T) {
	r := extractSrc(t, rel, "signal hit(t: Enemy)\n")
	same(t, "references", edgesOf(r, model.RelationReferences), []extract.RawEdge{
		edge("a/s.gd#hit", model.RelationReferences, "Enemy", "", ""),
	})
}

// `class_name A extends` with no base on its line: the parser takes the next
// line's first word for the base; the statement names nothing, as without a
// name, and the function after it is read as of a script without a class.
func TestAnExtendsWithoutABaseOnItsLineNamesNothing(t *testing.T) {
	r := extractSrc(t, rel, "class_name A extends\nfunc f():\n\tpass\n")
	same(t, "nodes", views(r), []string{`a/s.gd file owner= L1-L4 exported=true sig=""`})
	same(t, "extends", edgesOf(r, model.RelationExtends), nil)
	if r.Package != "" {
		t.Errorf("Package = %q, want none", r.Package)
	}
}

// A script without class_name has the file as the source of its base, its
// top-level calls and its references.
func TestAnUnnamedScriptIsTheSourceOfItsTopLevel(t *testing.T) {
	r := extractSrc(t, rel, "extends Base\n\nvar x: Thing = make()\n")
	same(t, "extends", edgesOf(r, model.RelationExtends), []extract.RawEdge{edge("a/s.gd", model.RelationExtends, "Base", "", "")})
	same(t, "calls", edgesOf(r, model.RelationCalls), []extract.RawEdge{edge("a/s.gd", model.RelationCalls, "make", "", "")})
	same(t, "references", edgesOf(r, model.RelationReferences), []extract.RawEdge{edge("a/s.gd", model.RelationReferences, "Thing", "", "")})
}

// super() outside a function has no name to look for, and an alias only
// counts at the top of the script.
func TestSuperOutsideAFunctionAndAnAliasInAClassGiveNothing(t *testing.T) {
	r := extractSrc(t, rel, "var v = super()\n\nclass C:\n\tconst H = preload(\"res://h.gd\")\n")
	same(t, "calls", edgesOf(r, model.RelationCalls), nil)
	same(t, "aliases", r.Imports, nil)
	same(t, "imports", edgesOf(r, model.RelationImports), []extract.RawEdge{edge("a/s.gd", model.RelationImports, "", "", "res://h.gd")})
}

// An abstract function (Godot 4.5) has no body and no colon; it is a node
// whose signature is the whole definition.
func TestAnAbstractFunctionIsANode(t *testing.T) {
	r := extractSrc(t, rel, "@abstract\nclass_name Shape\n\n@abstract func area() -> float\n")
	same(t, "nodes", views(r), []string{
		`a/s.gd file owner= L1-L5 exported=true sig=""`,
		`a/s.gd#Shape class owner= L1-L4 exported=true sig="class_name Shape"`,
		`a/s.gd#Shape.area method owner=Shape L4-L4 exported=true sig="@abstract func area() -> float"`,
	})
}

// A path followed by anything but inner class names is no base.
func TestAPathWithACallIsNoBase(t *testing.T) {
	r := extractSrc(t, rel, "extends \"res://a.gd\".make()\n")
	same(t, "extends", edgesOf(r, model.RelationExtends), nil)
}

// A call on a parameter or local whose annotation names a class is a call
// on that class; a type that is no name or chain of names, and a receiver
// without a type, stay as written.
func TestAnAnnotatedReceiverIsItsType(t *testing.T) {
	r := extractSrc(t, rel, "func f(a: World, b: Outer.Inner = null, c, d := 1):\n"+
		"\tvar e: World = null\n\tvar g: Array[World] = []\n"+
		"\ta.build()\n\tb.go()\n\tc.x()\n\td.y()\n\te.build()\n\te.done.emit()\n\tg.clear()\n")
	same(t, "calls", edgesOf(r, model.RelationCalls), []extract.RawEdge{
		edge("a/s.gd#f", model.RelationCalls, "build", "World", ""),
		edge("a/s.gd#f", model.RelationCalls, "go", "Outer.Inner", ""),
		edge("a/s.gd#f", model.RelationCalls, "x", "c", ""),
		edge("a/s.gd#f", model.RelationCalls, "y", "d", ""),
		edge("a/s.gd#f", model.RelationCalls, "build", "World", ""),
		edge("a/s.gd#f", model.RelationCalls, "emit", "World.done", ""),
		edge("a/s.gd#f", model.RelationCalls, "clear", "g", ""),
	})
}

// `:=` takes its class from the value: T.new(), `x as T`, or a call of a
// function of the script that declares its return type. `=` declares no
// type, and a name declared twice with two types has none.
func TestAnInferredReceiverIsItsValuesType(t *testing.T) {
	r := extractSrc(t, rel, "func make() -> Bar:\n\treturn null\n\nfunc none():\n\tpass\n\n"+
		"func f(v):\n\tvar a := World.new()\n\tvar b := v as Bar\n\tvar c := make()\n\tvar d := none()\n\tvar e = World.new()\n"+
		"\tvar g := v.new()\n\tvar h := 1\n\tvar k: World\n\tif v:\n\t\tvar k: Bar\n"+
		"\ta.x()\n\tb.x()\n\tc.x()\n\td.x()\n\te.x()\n\tg.x()\n\th.x()\n\tk.x()\n")
	var got []string
	for _, e := range edgesOf(r, model.RelationCalls) {
		if e.Name == "x" {
			got = append(got, e.Receiver)
		}
	}
	same(t, "receivers", got, []string{"World", "Bar", "Bar", "d", "e", "g", "h", "k"})
}

// A cast in parentheses is a receiver of its class, names after it
// included; the expression inside is walked as before. Parentheses around
// anything else type nothing.
func TestACastReceiverIsItsClass(t *testing.T) {
	r := extractSrc(t, rel, "func f(v):\n\t(v.get_node(\"%B\") as Bar).set_missing(1)\n\t(v as Bar).done.emit()\n\t(v).x()\n\t(v as Array[int]).clear()\n")
	same(t, "calls", edgesOf(r, model.RelationCalls), []extract.RawEdge{
		edge("a/s.gd#f", model.RelationCalls, "get_node", "v", ""),
		edge("a/s.gd#f", model.RelationCalls, "set_missing", "Bar", ""),
		edge("a/s.gd#f", model.RelationCalls, "emit", "Bar.done", ""),
	})
}

// A field of the class types its receiver in every function of the class,
// through self. too, unless a parameter or local of the same name hides it.
// An inner class has fields of its own and none of the class around it.
func TestATypedFieldIsItsClass(t *testing.T) {
	r := extractSrc(t, rel, "var w: World\n@onready var b: Bar = null\nvar n := World.new()\nvar m := make()\n\n"+
		"func make() -> Bar:\n\treturn null\n\n"+
		"func f(b):\n\tw.x()\n\tself.w.x()\n\tself.b.x()\n\tb.x()\n\tn.x()\n\tm.x()\n\tvar w := 1\n\n"+
		"class Inner:\n\tfunc g():\n\t\tw.x()\n")
	var got []string
	for _, e := range edgesOf(r, model.RelationCalls) {
		if e.Name == "x" {
			got = append(got, e.Receiver)
		}
	}
	same(t, "receivers", got, []string{"w", "World", "Bar", "b", "World", "Bar", "w"})
}

// Awaiting a signal of a typed receiver, Godot 4's await and Godot 3's
// yield, awaits the signal of its class.
func TestAwaitOnATypedReceiverIsOnItsClass(t *testing.T) {
	r := extractSrc(t, rel, "func f(w: World):\n\tawait w.done\n\tyield(w, \"done\")\n")
	same(t, "calls", edgesOf(r, model.RelationCalls), []extract.RawEdge{
		edge("a/s.gd#f", model.RelationCalls, "await", "World.done", ""),
		edge("a/s.gd#f", model.RelationCalls, "await", "World.done", ""),
	})
}

// emit_signal and preload with no string literal name nothing.
func TestCallsWithoutALiteralNameNothing(t *testing.T) {
	r := extractSrc(t, rel, "func f(p):\n\temit_signal(p)\n\tload(p)\n\tpreload()\n")
	same(t, "calls", edgesOf(r, model.RelationCalls), nil)
	same(t, "imports", edgesOf(r, model.RelationImports), nil)
}

// A base that is no plain name, no chain of names and no path names nothing;
// a chain whose last link is a name is a receiver and a name.
func TestABaseThatIsNoNameNamesNothing(t *testing.T) {
	for _, src := range []string{"extends Array[int]\n", "extends Foo.bar()\n", "class C extends :\n\tpass\n"} {
		r := extractSrc(t, rel, src)
		same(t, src, edgesOf(r, model.RelationExtends), nil)
	}
	r := extractSrc(t, rel, "extends Foo.Bar.baz\n")
	same(t, "chain", edgesOf(r, model.RelationExtends), []extract.RawEdge{edge("a/s.gd", model.RelationExtends, "baz", "Foo.Bar", "")})
}

// A class or a signal the parser rebuilt around rejected text gets no node;
// the class after it is whole.
func TestABrokenClassOrSignalGetsNoNode(t *testing.T) {
	r := extractSrc(t, rel, "class C(:\n\tpass\n\nclass D:\n\tpass\n\nsignal s(a,\n")
	same(t, "nodes", views(r), []string{
		`a/s.gd file owner= L1-L8 exported=true sig=""`,
		`a/s.gd#D class owner= L4-L5 exported=true sig="class D"`,
	})
}

func TestABrokenSignalGetsNoNode(t *testing.T) {
	for _, src := range []string{"signal s(a b)\n", "signal s(1)\n", "signal s(a:\n"} {
		same(t, src, views(extractSrc(t, rel, src))[1:], nil)
	}
}

// A class_name whose statement holds rejected text names nothing.
func TestAClassNameWithRejectedTextNamesNothing(t *testing.T) {
	for _, src := range []string{"class_name A extends B..C\n", "class_name A extends (B)\n"} {
		r := extractSrc(t, rel, src)
		same(t, src, views(r)[1:], nil)
		if r.Package != "" {
			t.Errorf("%q: Package = %q, want none", src, r.Package)
		}
	}
}

// A call inside text the parser rejected is no call.
func TestACallInRejectedTextCountsForNothing(t *testing.T) {
	for _, src := range []string{"func f():\n\tx = (bar()\n\ty = 2\n", "func f():\n\tx = [bar(]\n"} {
		r := extractSrc(t, rel, src)
		same(t, src, edgesOf(r, model.RelationCalls), nil)
	}
}

// Names inside the arguments of a call count, whatever form the call has.
func TestTheArgumentsOfACallAreWalked(t *testing.T) {
	r := extractSrc(t, rel, "func f():\n\tplain(one)\n\tobj.member(two)\n\ta.b().c(three)\n")
	var refs []string
	for _, e := range edgesOf(r, model.RelationReferences) {
		refs = append(refs, e.Name)
	}
	same(t, "references", refs, []string{"one", "obj", "two", "a", "three"})
	// After a call in the chain the receiver is no chain of names any more.
	same(t, "calls", edgesOf(r, model.RelationCalls), []extract.RawEdge{
		edge("a/s.gd#f", model.RelationCalls, "plain", "", ""),
		edge("a/s.gd#f", model.RelationCalls, "member", "obj", ""),
		edge("a/s.gd#f", model.RelationCalls, "b", "a", ""),
	})
}

// Single quotes quote a path as double quotes do.
func TestASingleQuotedPathIsAPath(t *testing.T) {
	r := extractSrc(t, rel, "const X = preload('res://a.gd')\nvar y = preload.foo(\"res://b.gd\")\n")
	same(t, "aliases", r.Imports, []extract.Import{{Alias: "X", Path: "res://a.gd"}})
	same(t, "imports", edgesOf(r, model.RelationImports), []extract.RawEdge{edge("a/s.gd", model.RelationImports, "", "", "res://a.gd")})
}

// Godot 4.6 allows a trailing comma in a preload.
func TestAPreloadMayEndInAComma(t *testing.T) {
	r := extractSrc(t, rel, "const X = preload(\"res://a.gd\",)\n\nfunc f():\n\tX.go()\n")
	same(t, "aliases", r.Imports, []extract.Import{{Alias: "X", Path: "res://a.gd"}})
	same(t, "calls", edgesOf(r, model.RelationCalls), []extract.RawEdge{edge("a/s.gd#f", model.RelationCalls, "go", "X", "")})
}

// load() resolves a path without a scheme from res://, preload() from the
// script's own folder; a path with a scheme is left as it is.
func TestALoadPathWithoutASchemeIsFromTheProjectRoot(t *testing.T) {
	r := extractSrc(t, "ui/s.gd", "const A = load(\"data/a.gd\")\nconst B = preload(\"data/b.gd\")\nconst C = load(\"uid://c\")\nconst D = load(\"user://d\")\n")
	same(t, "aliases", r.Imports, []extract.Import{
		{Alias: "A", Path: "res://data/a.gd"}, {Alias: "B", Path: "data/b.gd"},
		{Alias: "C", Path: "uid://c"}, {Alias: "D", Path: "user://d"},
	})
	same(t, "imports", edgesOf(r, model.RelationImports), []extract.RawEdge{
		{Source: "ui/s.gd", Relation: model.RelationImports, Specifier: "res://data/a.gd", File: "ui/s.gd"},
		{Source: "ui/s.gd", Relation: model.RelationImports, Specifier: "data/b.gd", File: "ui/s.gd"},
		{Source: "ui/s.gd", Relation: model.RelationImports, Specifier: "uid://c", File: "ui/s.gd"},
		{Source: "ui/s.gd", Relation: model.RelationImports, Specifier: "user://d", File: "ui/s.gd"},
	})
}

// emit_signal takes a StringName literal as it takes a string.
func TestEmitSignalTakesAStringNameLiteral(t *testing.T) {
	r := extractSrc(t, rel, "const S = load(&\"res://s.gd\")\n\nfunc f():\n\temit_signal(&\"sig\")\n\tload(&\"res://x.gd\")\n")
	same(t, "aliases", r.Imports, nil)
	same(t, "calls", edgesOf(r, model.RelationCalls), []extract.RawEdge{edge("a/s.gd#f", model.RelationCalls, "emit", "sig", "")})
	same(t, "imports", edgesOf(r, model.RelationImports), nil)
}

func TestCRLFGivesTheSameEdges(t *testing.T) {
	lf := extractSrc(t, rel, edgeSrc)
	crlf := extractSrc(t, rel, strings.ReplaceAll(edgeSrc, "\n", "\r\n"))
	same(t, "edges", crlf.Edges, lf.Edges)
	same(t, "aliases", crlf.Imports, lf.Imports)
}

func TestAResourceImportsWhatItsExtResourcesName(t *testing.T) {
	const p = "data/stats.tres"
	r := extractSrc(t, p, "[gd_resource type=\"Resource\" script_class=\"Stats\" load_steps=2 format=3]\n\n[ext_resource type=\"Script\" path=\"res://stats.gd\" id=\"1_s\"]\n[ext_resource type=\"Texture2D\" uid=\"uid://abc\" id=\"2_t\"]\n\n[resource]\nscript = ExtResource(\"1_s\")\nhp = 3\n")
	if len(r.Nodes) != 1 || r.Nodes[0].ID != p || r.Language != "gdscript" || len(r.Imports) != 0 {
		t.Fatalf("nodes %v, language %q, imports %v", views(r), r.Language, r.Imports)
	}
	same(t, "imports", noLines(r.Edges), []extract.RawEdge{
		{Source: p, Relation: model.RelationImports, Specifier: "res://stats.gd", File: p},
		// No path: the uid names the file, for the resolver to look up.
		{Source: p, Relation: model.RelationImports, Specifier: "uid://abc", File: p},
	})
}

// Both ends of a connection name a member of a script; only the edge can
// tell the handler from the signal.
func TestConnectionEndsCarryMember(t *testing.T) {
	const p = "s.tscn"
	r := extractSrc(t, p, "[gd_scene format=3]\n\n[ext_resource type=\"Script\" path=\"res://p.gd\" id=\"1\"]\n[ext_resource type=\"Script\" path=\"res://hud.gd\" id=\"2\"]\n\n"+
		"[node name=\"P\" type=\"Node\"]\nscript = ExtResource(\"1\")\n\n[node name=\"HUD\" type=\"Node\" parent=\".\"]\nscript = ExtResource(\"2\")\n\n"+
		"[connection signal=\"hit\" from=\".\" to=\"HUD\" method=\"on_hit\"]\n")
	var got []extract.RawEdge
	for _, e := range noLines(r.Edges) {
		if e.Relation == model.RelationReferences && e.Member != "class" {
			got = append(got, e)
		}
	}
	same(t, "connection", got, slices.Concat(
		callbacks(p, model.RelationReferences, "", "res://p.gd", 0),
		callbacks(p, model.RelationReferences, "", "res://hud.gd", 0),
		[]extract.RawEdge{
			{Source: p, Relation: model.RelationReferences, Name: "on_hit", Specifier: "res://hud.gd", File: p, Member: "method"},
			{Source: p, Relation: model.RelationReferences, Name: "hit", Specifier: "res://p.gd", File: p, Member: "signal"},
		}))
}

// A node's type is a reference of the class; a connection end on a node
// that runs no script names its member on that class. A node with a script
// keeps the script's end, and a node with neither gives no end.
func TestNodeTypesAndTheirConnectionEnds(t *testing.T) {
	const p = "s.tscn"
	r := extractSrc(t, p, "[gd_scene format=3]\n\n[ext_resource type=\"Script\" path=\"res://hud.gd\" id=\"1\"]\n\n"+
		"[node name=\"Main\" type=\"GDExample\"]\n\n[node name=\"HUD\" type=\"Control\" parent=\".\"]\nscript = ExtResource(\"1\")\n\n"+
		"[node name=\"Bare\" parent=\".\"]\n\n"+
		"[connection signal=\"position_changed\" from=\".\" to=\"HUD\" method=\"on_moved\"]\n"+
		"[connection signal=\"done\" from=\"HUD\" to=\".\" method=\"get_speed\"]\n"+
		"[connection signal=\"x\" from=\"Bare\" to=\"Bare\" method=\"y\"]\n")
	var got []extract.RawEdge
	for _, e := range r.Edges {
		if e.Relation == model.RelationReferences {
			got = append(got, e)
		}
	}
	same(t, "references", got, slices.Concat([]extract.RawEdge{
		{Source: p, Relation: model.RelationReferences, Name: "GDExample", File: p, Line: 5, Member: "class"},
		{Source: p, Relation: model.RelationReferences, Name: "Control", File: p, Line: 7, Member: "class"},
	}, callbacks(p, model.RelationReferences, "", "res://hud.gd", 7), []extract.RawEdge{
		{Source: p, Relation: model.RelationReferences, Name: "on_moved", Specifier: "res://hud.gd", File: p, Line: 12, Member: "method"},
		{Source: p, Relation: model.RelationReferences, Name: "position_changed", Receiver: "GDExample", File: p, Line: 12, Member: "signal"},
		{Source: p, Relation: model.RelationReferences, Name: "get_speed", Receiver: "GDExample", File: p, Line: 13, Member: "method"},
		{Source: p, Relation: model.RelationReferences, Name: "done", Specifier: "res://hud.gd", File: p, Line: 13, Member: "signal"},
	}))
}

// A quoted key is read as a bare one, so the sections after it still count;
// a line that starts with a quote but is no key -- the closing quote of a
// multi-line string, a string in a multi-line array -- is left as it is.
func TestAQuotedKeyLeavesTheSectionsAfterIt(t *testing.T) {
	const p = "s.tscn"
	r := extractSrc(t, p, "[gd_scene format=2]\n\n[sub_resource type=\"GDScript\" id=1]\nscript/source = \"extends Node\n\"\n"+
		"tags = [\n\"enemy\", \"boss\"\n]\n\"nodes/Animation 2/node\" = SubResource( 1 )\n\n[ext_resource path=\"res://a.gd\" type=\"Script\" id=2]\n")
	same(t, "imports", noLines(r.Edges), []extract.RawEdge{
		{Source: p, Relation: model.RelationImports, Specifier: "res://a.gd", File: p},
	})
}

func TestTheProjectFileNamesItsAutoloadsAndMainScene(t *testing.T) {
	const p = "game/project.godot"
	r := extractSrc(t, p, "; comment\nconfig_version=5\n\n[autoload]\n\nClock=\"*res://autoload/clock.gd\"\nGame=\"res://autoload/game.tscn\"\n\n[application]\n\nconfig/name=\"X\"\nrun/main_scene=\"res://main.tscn\"\n")
	// Only a "*" entry is a singleton with a global name; Game keeps its
	// imports edge below and has no alias.
	same(t, "autoloads", r.Imports, []extract.Import{
		{Alias: "Clock", Path: "res://autoload/clock.gd"},
	})
	same(t, "imports", noLines(r.Edges), []extract.RawEdge{
		{Source: p, Relation: model.RelationImports, Specifier: "res://autoload/clock.gd", File: p},
		{Source: p, Relation: model.RelationImports, Specifier: "res://autoload/game.tscn", File: p},
		{Source: p, Relation: model.RelationImports, Specifier: "res://main.tscn", File: p},
	})
}

// Only project.godot is the project file; another *.godot file, and an
// [autoload] section in a scene, name nothing.
func TestOnlyTheProjectFileHasAutoloads(t *testing.T) {
	const body = "[autoload]\n\nClock=\"*res://clock.gd\"\n\n[application]\n\nrun/main_scene=\"res://main.tscn\"\n"
	for _, p := range []string{"game/other.godot", "game/x.tscn"} {
		r := extractSrc(t, p, body)
		if len(r.Imports) != 0 || len(r.Edges) != 0 || len(r.Nodes) != 1 {
			t.Errorf("%s: imports %v, edges %v, nodes %v", p, r.Imports, r.Edges, views(r))
		}
	}
}

// gotreesitter v0.55.1 leaves an unclosed section header as loose tokens of
// the resource (probed): it is no section and names nothing, the parse counts
// errors for it, and the section after it is whole.
func TestAnUnclosedSectionNamesNothing(t *testing.T) {
	const p = "x.tscn"
	r := extractSrc(t, p, "[ext_resource path=\"res://a.gd\"\n[ext_resource type=\"Script\" path=\"res://b.gd\" id=\"1\"]\n")
	same(t, "imports", noLines(r.Edges), []extract.RawEdge{
		{Source: p, Relation: model.RelationImports, Specifier: "res://b.gd", File: p},
	})
}

// A path is an attribute of the header with a string value; a value that is
// no string, or a property of the section's body, names no file. Likewise an
// autoload is a property of the [autoload] body, not an attribute of its header.
func TestOnlyAStringAttributeNamesAResource(t *testing.T) {
	for p, src := range map[string]string{
		"a.tscn":        "[ext_resource path=2 id=\"1\"]\n",
		"b.tscn":        "[ext_resource type=\"Script\" id=\"1\"]\npath = \"res://x.gd\"\n",
		"project.godot": "[autoload foo=\"bar\"]\nBaz=5\n[application]\nrun/main_scene=3\n",
	} {
		r := extractSrc(t, p, src)
		if len(r.Edges) != 0 || len(r.Imports) != 0 {
			t.Errorf("%s: edges %v, imports %v", p, r.Edges, r.Imports)
		}
	}
}

// A resource that does not parse cleanly reports it.
func TestAResourceCountsItsParseErrors(t *testing.T) {
	if r := extractSrc(t, "x.tscn", "[ext_resource path=\"res://a.gd\"\n"); r.ParseErrors == 0 {
		t.Errorf("ParseErrors = 0, want the unclosed header counted")
	}
}

// A scene or the project file saved with CRLF reads as with LF.
func TestAResourceWithCRLFReadsLikeLF(t *testing.T) {
	scene := "[gd_scene format=3]\n\n[ext_resource type=\"Script\" path=\"res://a.gd\" id=\"1\"]\n[ext_resource type=\"Script\" path=\"res://b.gd\" id=\"2\"]\n\n[node name=\"N\" type=\"Node\"]\nscript = ExtResource(\"1\")\n"
	proj := "config_version=5\n\n[autoload]\n\nClock=\"*res://clock.gd\"\n\n[application]\n\nrun/main_scene=\"res://main.tscn\"\n"
	for p, src := range map[string]string{"s.tscn": scene, "project.godot": proj} {
		lf := extractSrc(t, p, src)
		crlf := extractSrc(t, p, strings.ReplaceAll(src, "\n", "\r\n"))
		if len(lf.Edges) == 0 {
			t.Fatalf("%s: no edges to compare", p)
		}
		same(t, p+" edges", crlf.Edges, lf.Edges)
		same(t, p+" imports", crlf.Imports, lf.Imports)
	}
}

// A key with a feature tag (run/main_scene.web) or a dash parses: the grammar
// takes neither "." nor "-" in a key, and errors from there on. The tagged
// key is no main scene.
func TestAKeyWithADotOrADashParses(t *testing.T) {
	const p = "project.godot"
	r := extractSrc(t, p, "; comment\nconfig_version=5\n\n[application]\n\nrun/main_scene.web=\"res://web.tscn\"\nrun/main_scene=\"res://main.tscn\"\n\n"+
		"[rendering]\n\nrenderer/rendering_method.mobile=\"gl_compatibility\"\nx-y=1\n\"a.b c\"=2\nshader = \"a.b = 1\nc\"\n")
	if r.ParseErrors != 0 {
		t.Errorf("ParseErrors = %d, want 0", r.ParseErrors)
	}
	same(t, "imports", noLines(r.Edges), []extract.RawEdge{
		{Source: p, Relation: model.RelationImports, Specifier: "res://main.tscn", File: p},
	})
}

// Valid GDScript the grammar rejects as written: a comment line indented
// other than the code after it, and Godot's `else: if` for elif. Both parse,
// and the function keeps the hash of its text as written.
func TestCommentIndentAndElseIfParse(t *testing.T) {
	for name, src := range map[string]string{
		"deeper comment in match": "func f(t):\n\tmatch t:\n\t\t\t# c\n\t\t1:\n\t\t\tpass\n\t\t2:\n\t\t\tpass\n\nfunc g():\n\tpass\n",
		"deeper comment in if":    "func f(t):\n\tif t:\n\t\t\t# c\n\t\tpass\n\telse:\n\t\tpass\n\nfunc g():\n\tpass\n",
		"shallower comment":       "func f(t):\n\tif t:\n# c\n\t\tpass\n\telse:\n\t\tpass\n\nfunc g():\n\tpass\n",
		"else: if":                "func f(a, b):\n\tif a:\n\t\tpass\n\telse: if b:\n\t\tpass\n\telse:\n\t\tpass\n\nfunc g():\n\tpass\n",
		"else:if crlf":            "func f(a, b):\r\n\tif a:\r\n\t\tpass\r\n\telse:if(b):\r\n\t\tpass\r\n\telse:\r\n\t\tpass\r\n\r\nfunc g():\r\n\tpass\r\n",
	} {
		r := extractSrc(t, rel, src)
		if r.ParseErrors != 0 || len(r.Nodes) != 3 {
			t.Errorf("%s: ParseErrors %d, nodes %v", name, r.ParseErrors, views(r))
			continue
		}
		end := strings.Index(src, "pass\n\nfunc g") + len("pass")
		if end < len("pass") {
			end = strings.Index(src, "pass\r\n\r\nfunc g") + len("pass")
		}
		if sum := sha256.Sum256([]byte(src[:end])); r.Nodes[1].BodyHash != hex.EncodeToString(sum[:]) {
			t.Errorf("%s: body hash of f is not over its text as written", name)
		}
	}
}

// A comment line inside a multi-line string that closes the string stays as
// it is.
func TestACommentLineClosingAStringStays(t *testing.T) {
	r := extractSrc(t, rel, "var s = \"\"\"\n\t# x \"\"\"\n\nfunc g():\n\tpass\n")
	if r.ParseErrors != 0 || len(r.Nodes) != 2 {
		t.Errorf("ParseErrors %d, nodes %v", r.ParseErrors, views(r))
	}
}

// noLines is edges with the line cleared; TestEdgeLines asserts lines.
func noLines(es []extract.RawEdge) []extract.RawEdge {
	out := make([]extract.RawEdge, len(es))
	for i, e := range es {
		e.Line = 0
		out[i] = e
	}
	return out
}
