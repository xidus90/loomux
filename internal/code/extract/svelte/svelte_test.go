package svelte_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/ecmascript"
	"github.com/xidus90/loomux/internal/code/extract/stylesheet"
	"github.com/xidus90/loomux/internal/code/extract/svelte"
	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/model"
)

// extractSrc calls the package function and not Language{}.File: the code
// graph follows a package selector, and so sees these tests reach the
// extractor.
func extractSrc(t *testing.T, src string) extract.Result {
	t.Helper()
	r, err := svelte.File("C.svelte", src)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// view is a node as the tests compare it: everything but its body.
func view(n model.Node) string { return fmt.Sprintf("%s %s %s", n.ID, n.Kind, n.Span) }

// part is the embedded part of language lang, failing the test without one.
func part(t *testing.T, r extract.Result, lang string) extract.Result {
	t.Helper()
	for _, p := range r.Embedded {
		if p.Language == lang {
			return p
		}
	}
	t.Fatalf("no %s part among %d", lang, len(r.Embedded))
	return extract.Result{}
}

// wantNodes compares a part's nodes, as view prints them.
func wantNodes(t *testing.T, r extract.Result, want ...string) {
	t.Helper()
	var got []string
	for _, n := range r.Nodes {
		got = append(got, view(n))
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("nodes = %q, want %q", got, want)
	}
}

// uses are the component's own edges, "calls ui.f:3" or "component X:1",
// all of which leave its file node.
func uses(t *testing.T, r extract.Result) []string {
	t.Helper()
	got := []string{}
	for _, e := range r.Edges {
		if e.Source != "C.svelte" || e.File != "C.svelte" {
			t.Errorf("edge %+v does not leave the component", e)
		}
		what := string(e.Relation)
		if e.Member != "" {
			what = string(e.Member)
		}
		name := e.Name + e.Specifier
		if e.Receiver != "" {
			name = e.Receiver + "." + name
		}
		got = append(got, fmt.Sprintf("%s %s:%d", what, name, e.Line))
	}
	return got
}

// wantUses compares the edges of a component without parse errors.
func wantUses(t *testing.T, src string, want ...string) {
	t.Helper()
	r := extractSrc(t, src)
	if got := uses(t, r); !reflect.DeepEqual(got, append([]string{}, want...)) {
		t.Errorf("%s\n got %q\nwant %q", src, got, want)
	}
	if r.ParseErrors != 0 {
		t.Errorf("%s\n%d parse errors, want none", src, r.ParseErrors)
	}
}

func TestLanguageDescribesItself(t *testing.T) {
	l := svelte.Language{}
	if l.Name() != "svelte" || l.Version() != "svelte/1@"+treesitter.Parser || !reflect.DeepEqual(l.Extensions(), []string{".svelte"}) {
		t.Errorf("Language = %s %s %v, want svelte svelte/1@%s [.svelte]", l.Name(), l.Version(), l.Extensions(), treesitter.Parser)
	}
	r, err := l.File("a/B.svelte", "<p>x</p>\n")
	if err != nil || r.Language != "svelte" || r.Path != "a/B.svelte" {
		t.Errorf("File = %s %s, %v; want a/B.svelte svelte", r.Path, r.Language, err)
	}
	wantNodes(t, r, "a/B.svelte file L1-L2")
}

// A component's cache entry carries its parts but is keyed on svelte's
// version alone: when an embedded extractor's version moves, svelte's must
// move with it, or cached components keep parts of the old shape.
func TestEmbeddedVersionsArePinned(t *testing.T) {
	for _, c := range []struct {
		l    extract.Language
		want string
	}{
		{ecmascript.JavaScript{}, "javascript/1@" + treesitter.Parser},
		{ecmascript.TypeScript{}, "typescript/1@" + treesitter.Parser},
		{stylesheet.CSS{}, "css/1@" + treesitter.Parser},
		{stylesheet.SCSS{}, "scss/1@" + treesitter.Parser},
	} {
		if got := c.l.Version(); got != c.want {
			t.Errorf("%s is %s, pinned at %s: bump svelte's version with it, then the pin", c.l.Name(), got, c.want)
		}
	}
}

func TestBothScriptsAreOnePart(t *testing.T) {
	for _, module := range []string{"module", `context="module"`} {
		r := extractSrc(t, "<script "+module+`>
export function load() {}
</script>
<script>
import Child from "./Child.svelte";
function go() { load(); }
</script>
`)
		js := part(t, r, "javascript")
		wantNodes(t, js, "C.svelte#load function L2-L2", "C.svelte#go function L6-L6")
		if len(r.Embedded) != 1 || len(js.Imports) != 1 || js.Imports[0].Path != "./Child.svelte" || js.ParseErrors != 0 {
			t.Errorf("%s: %d parts, imports %+v", module, len(r.Embedded), js.Imports)
		}
		if strings.Contains(r.Nodes[0].BodyText, "load();") || !strings.Contains(r.Nodes[0].BodyText, "import Child") {
			t.Errorf("%s: file body %q, want it without the functions", module, r.Nodes[0].BodyText)
		}
	}
}

// One script in TypeScript makes the component TypeScript, its template too.
func TestOneTypeScriptScriptDecides(t *testing.T) {
	for _, attr := range []string{`lang="ts"`, "lang=ts", "lang='typescript'", `type="text/typescript"`} {
		r := extractSrc(t, "<script module>const a = 1</script>\n<script "+attr+`>
function go(e: Event) {}
</script>
<p>{go(x as Event)}</p>
`)
		ts := part(t, r, "typescript")
		wantNodes(t, ts, "C.svelte#go function L3-L3")
		if len(r.Embedded) != 1 || ts.ParseErrors != 0 || r.ParseErrors != 0 || !reflect.DeepEqual(uses(t, r), []string{"calls go:5"}) {
			t.Errorf("%s: %d parts, %d and %d errors, uses %q", attr, len(r.Embedded), ts.ParseErrors, r.ParseErrors, uses(t, r))
		}
	}
}

func TestStylesByTheirLanguage(t *testing.T) {
	for attr, lang := range map[string]string{
		"": "css", ` lang="css"`: "css", ` lang="postcss"`: "css", ` lang="scss"`: "scss", ` type="text/scss"`: "scss",
		` lang="sass"`: "", ` lang="less"`: "", ` lang="stylus"`: "",
	} {
		r := extractSrc(t, "<p class=\"a\">x</p>\n<style"+attr+">\n.a { color: red; }\n</style>\n")
		if lang == "" {
			if len(r.Embedded) != 0 {
				t.Errorf("%q gives a %s part, want none", attr, r.Embedded[0].Language)
			}
			continue
		}
		wantNodes(t, part(t, r, lang), "C.svelte#.a rule L3-L3")
	}
}

// A script or a style inside markup is markup, not the component's own.
func TestNestedScriptsAndStylesAreMarkup(t *testing.T) {
	r := extractSrc(t, `<svelte:head>
<script>function tracker() {}</script>
<style>.a {}</style>
</svelte:head>
{#if x}<script>function other() {}</script>{/if}
`)
	if len(r.Embedded) != 0 {
		t.Errorf("parts = %+v, want none", r.Embedded)
	}
}

// An element left open breaks the tree up; the script and the style after it
// are read all the same.
func TestPartsAfterAnOpenElement(t *testing.T) {
	r := extractSrc(t, "<ul><li>a<li>b</ul>\n<p>\n<script lang=\"ts\">\nfunction f(a: string) {}\n</script>\n<style>\n.x {}\n</style>\n<p class=\"x\">y\n")
	wantNodes(t, part(t, r, "typescript"), "C.svelte#f function L4-L4")
	wantNodes(t, part(t, r, "css"), "C.svelte#.x rule L7-L7")
}

func TestComponentTags(t *testing.T) {
	wantUses(t, `<Child a={1} />
<ui.Button>x</ui.Button>
<Child></Child>
<svelte:component this={Child2} />
<svelte:component this="{ui.Card}" />
<svelte:component this={pick ? A : B} />
<svelte:self />
<p>x</p>
<a.b.c />
`, "component Child:1", "component ui.Button:2", "component Child2:4", "component ui.Card:5")
}

func TestClasses(t *testing.T) {
	wantUses(t, `<p class="a b a">x</p>
<p class=c class:active class:on={x}>x</p>
<p class="btn-{size} d {x ? "y" : {}} e" class:a>x</p>
<p class={cls} className="no">x</p>
`, "css.class a:1", "css.class b:1", "css.class c:2", "css.class active:2", "css.class on:2", "css.class d:3", "css.class e:3")
}

func TestFunctionsHandedOverByName(t *testing.T) {
	wantUses(t, `<button onclick={go} on:click={go2} on:click|preventDefault={go3}
	on:submit="{go4}" onkeydown={ keys.down } {onblur} on:focus>x</button>
<p use:tip use:lib.act={{a: 1}} transition:fade|local in:fly={{y: 2}} out:slide animate:flip>x</p>
<Child onselect={pick} title={name} {name} {...rest} />
<p onclick="plain()">x</p>
`, "calls go:1", "calls go2:1", "calls go3:1", "calls go4:2", "calls keys.down:2", "calls onblur:2",
		"calls tip:3", "calls lib.act:3", "calls fade:3", "calls fly:3", "calls slide:3", "calls flip:3",
		"component Child:4", "calls pick:4")
}

func TestExpressionsCall(t *testing.T) {
	wantUses(t, `<p title="a {one(1)} b" {...two()} style={{a: three()}}>{four("}")}{five(`+"`${six()}`"+`)}</p>
<button onclick={() => seven(8)} onblur={(e) => { eight(e); }}>{ns.nine()}</button>
{#if ten()}{:else if eleven()}{/if}
{#each twelve(1) as row (key13(row))}{row}{/each}
{#await load14() then v}{v}{:catch e}{e}{/await}
{#await load15()}wait{:then}x{/await}
{#key sixteen()}x{/key}
{@html seventeen()}
{@render eighteen()}
{@const a = nineteen()}
{const b = twenty()}
{let c = 1, d}
{obj.a.b()} {x} {/* c */ y()}
`, "calls one:1", "calls two:1", "calls three:1", "calls four:1", "calls five:1", "calls six:1",
		"calls seven:2", "calls eight:2", "calls ns.nine:2", "calls ten:3", "calls eleven:3",
		"calls twelve:4", "calls key13:4", "calls load14:5", "calls load15:6", "calls sixteen:7",
		"calls seventeen:8", "calls eighteen:9", "calls nineteen:10", "calls twenty:11", "calls y:13")
}

// What the template binds is no function and no component of the script.
func TestNamesTheTemplateBinds(t *testing.T) {
	wantUses(t, `{#each fns as { a, b: [c] }, i (a.id)}{a()}{c()}{i()}<c.X />{/each}
{#each tabs as Tab}<Tab onclick={Tab} />{/each}
{#await p}{:then d}{d()}{:catch e}{e()}{/await}
{#await p then f}{f()}{/await}
{#snippet row(g, h = 1)}{g()}{h.x()}{/snippet}
{@render row(1)}
{@const j = 1}{j()}
{let k = 1}{k()}{const l}{l()}
<List let:item let:other={m}>{item()}{m()}</List>
`, "component List:9")
}

// Forms the grammar rejects are blanked before it reads them.
func TestRejectedSyntax(t *testing.T) {
	wantUses(t, `<p {@attach tip} {@attach ns.tip} {@attach make(1)} class="a">x</p>
{#snippet foo<T, U>(x: T)}{x()}<i class="b">x</i>{/snippet}
<p class="c">x & y {f(a & b)}</p>
`, "calls tip:1", "calls ns.tip:1", "css.class a:1", "css.class b:2", "css.class c:3", "calls make:1", "calls f:3")
}

// {#each} without "as" is a gap of the grammar: its own expression is lost
// and nothing else is.
func TestGapsLeaveTheRest(t *testing.T) {
	r := extractSrc(t, `{#each list(8), rank}
<Cell {rank} onclick={go} />
{/each}
<p class="a">{after()}</p>
{@debug x}
<style>.a {}</style>
`)
	if got, want := uses(t, r), []string{"component Cell:2", "calls go:2", "css.class a:4", "calls after:4"}; !reflect.DeepEqual(got, want) {
		t.Errorf("uses = %q, want %q", got, want)
	}
	if r.ParseErrors == 0 {
		t.Error("no parse error: the gap is closed, drop it from the package comment")
	}
	wantNodes(t, part(t, r, "css"), "C.svelte#.a rule L6-L6")
}

// import() in the template loads a file as one in the script does.
func TestTemplateImports(t *testing.T) {
	r := extractSrc(t, "{#await import(\"./Lazy.svelte\") then m}<m.default />{/await}\n")
	if got := uses(t, r); !reflect.DeepEqual(got, []string{"imports ./Lazy.svelte:1"}) || len(r.Imports) != 1 || r.Imports[0].Kind != "dynamic" {
		t.Errorf("uses = %q, imports = %+v", got, r.Imports)
	}
}

func TestEmptyComponent(t *testing.T) {
	r := extractSrc(t, "")
	wantNodes(t, r, "C.svelte file L1-L1")
	if len(r.Edges) != 0 || len(r.Embedded) != 0 || r.ParseErrors != 0 {
		t.Errorf("result = %+v, want the file alone", r)
	}
}
