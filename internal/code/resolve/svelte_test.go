package resolve_test

import (
	"testing"

	"github.com/xidus90/loomux/internal/code/model"
	"github.com/xidus90/loomux/internal/code/resolve"
)

// An import, a component's tag and its default export all mean the
// component's file; the functions of a module script are exports by name.
func TestSvelteComponentsAndModulesImportEachOther(t *testing.T) {
	g := webGraph(t, map[string]string{
		"src/App.svelte": `<script lang="ts">
import Card, { open } from "./ui/Card.svelte";
import * as ui from "./ui";
import { counter } from "./counter.svelte.js";
import Missing from "./Missing.svelte";
import Pkg from "pkg";
function start() { open(); counter(); }
</script>
<Card /><ui.Button /><Missing /><Pkg /><Card>{counter()}</Card>
`,
		"src/ui/Card.svelte":    "<script module>export function open() {}</script>\n",
		"src/ui/Button.svelte":  "<button>x</button>\n",
		"src/ui/index.ts":       "export { default as Button } from \"./Button.svelte\";\n",
		"src/counter.svelte.ts": "export function counter() {}\n",
		"src/main.ts":           "import App from \"./App.svelte\";\nfunction run() { new App({}); }\n",
	})
	wantEdges(t, g,
		"src/App.svelte -calls-> src/counter.svelte.ts#counter extracted",
		"src/App.svelte -imports-> src/counter.svelte.ts extracted",
		"src/App.svelte -imports-> src/ui/Card.svelte extracted",
		"src/App.svelte -imports-> src/ui/index.ts extracted",
		"src/App.svelte -references-> src/ui/Button.svelte extracted",
		"src/App.svelte -references-> src/ui/Card.svelte extracted",
		"src/App.svelte#start -calls-> src/counter.svelte.ts#counter extracted",
		"src/App.svelte#start -calls-> src/ui/Card.svelte#open extracted",
		"src/main.ts -imports-> src/App.svelte extracted",
		"src/main.ts#run -calls-> src/App.svelte extracted",
		"src/ui/index.ts -imports-> src/ui/Button.svelte extracted",
	)
}

// A handler and a call of the template reach the script's functions and the
// ones it imports; a name nobody binds, or the template binds, nothing.
func TestSvelteTemplateReachesTheScript(t *testing.T) {
	g := webGraph(t, map[string]string{
		"C.svelte": `<script>
import { save, tip } from "./lib.js";
import * as lib from "./lib.js";
let { onclose } = $props();
function go() {}
function item() {}
const pick = (x) => x;
</script>
<button onclick={go} on:blur={save} onfocus={lib.load} use:tip {onclose} onkeydown={nowhere}>{pick(1)}</button>
{#each items as item}{item()}{/each}
`,
		"lib.js":     "export function save() {}\nexport function tip() {}\nexport function load() {}\n",
		"nowhere.js": "export function nowhere() {}\nexport function onclose() {}\n",
	})
	wantEdges(t, g,
		"C.svelte -calls-> C.svelte#go extracted",
		"C.svelte -calls-> C.svelte#pick extracted",
		"C.svelte -calls-> lib.js#load extracted",
		"C.svelte -calls-> lib.js#save extracted",
		"C.svelte -calls-> lib.js#tip extracted",
		"C.svelte -imports-> lib.js extracted",
	)
}

// Classes land on the component's own rules and those of the stylesheets its
// script imports; Svelte scopes styles, so no other component's rule counts.
func TestSvelteClassesReachTheirRules(t *testing.T) {
	g := webGraph(t, map[string]string{
		"A.svelte": `<script>
import "./a.scss";
</script>
<p class="own shared other" class:on={x}>x</p>
<style>
.own {} .on {}
</style>
`,
		"a.scss":   ".shared {}\n",
		"B.svelte": "<style>.other {}</style>\n",
		"b.css":    ".other {}\n",
	})
	wantEdges(t, g,
		"A.svelte -imports-> a.scss extracted",
		"A.svelte -references-> A.svelte#.on extracted",
		"A.svelte -references-> A.svelte#.own extracted",
		"A.svelte -references-> a.scss#.shared extracted",
	)
}

// $lib is an alias like any: a config in the tree states it or it names
// nothing.
func TestSvelteLibIsNoBuiltInAlias(t *testing.T) {
	files := webFiles(t, map[string]string{
		"src/routes/+page.svelte": "<script>\nimport Card from \"$lib/Card.svelte\";\n</script>\n<Card />\n",
		"src/lib/Card.svelte":     "<p>x</p>\n",
	})
	g, _ := resolve.GraphWith(files, nil, stamp)
	wantEdges(t, validated(t, g))
	mods := []resolve.Module{{TS: &resolve.TSConfig{Paths: map[string][]string{"$lib/*": {"src/lib/*"}}}}}
	g, _ = resolve.GraphWith(files, mods, stamp)
	wantEdges(t, validated(t, g),
		"src/routes/+page.svelte -imports-> src/lib/Card.svelte extracted",
		"src/routes/+page.svelte -references-> src/lib/Card.svelte extracted",
	)
	if e := edgeBetween(g, "src/routes/+page.svelte", "src/lib/Card.svelte", model.RelationReferences); e == nil || e.Line != 4 {
		t.Errorf("reference = %+v, want the tag's line 4", e)
	}
}

// Svelte takes a tag's name as written: the other cases are Vue's rule.
func TestSvelteTagsHaveOneSpelling(t *testing.T) {
	g := webGraph(t, map[string]string{
		"A.svelte":    "<script>\nimport View from \"./View.svelte\";\nlet { view } = $props();\n</script>\n<svelte:component this={view} />\n",
		"View.svelte": "<p>x</p>\n",
	})
	wantEdges(t, g, "A.svelte -imports-> View.svelte extracted")
}

// A component that imports itself to recurse refers to no other.
func TestSvelteRecursionGivesNoEdge(t *testing.T) {
	g := webGraph(t, map[string]string{"Tree.svelte": "<script>\nimport Self from \"./Tree.svelte\";\n</script>\n<Self />\n"})
	wantEdges(t, g)
}
