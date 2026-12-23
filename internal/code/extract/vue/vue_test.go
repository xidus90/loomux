package vue_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/ecmascript"
	"github.com/xidus90/loomux/internal/code/extract/stylesheet"
	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/extract/vue"
	"github.com/xidus90/loomux/internal/code/model"
)

// extractSrc calls the package function and not Language{}.File: the code
// graph follows a package selector, and so sees these tests reach the
// extractor.
func extractSrc(t *testing.T, src string) extract.Result {
	t.Helper()
	r, err := vue.File("C.vue", src)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// nodes are the ids and spans of the parts' nodes, after their language.
func nodes(r extract.Result) []string {
	var out []string
	for _, p := range r.Embedded {
		for _, n := range p.Nodes {
			out = append(out, fmt.Sprintf("%s %s %s", p.Language, n.ID, n.Span))
		}
	}
	return out
}

// edges are the component's own edges as "line relation member receiver.name
// specifier".
func edges(r extract.Result) []string {
	var out []string
	for _, e := range r.Edges {
		name := e.Name
		if e.Receiver != "" {
			name = e.Receiver + "." + name
		}
		out = append(out, fmt.Sprintf("%d %s %s:%s%s", e.Line, e.Relation, e.Member, name, e.Specifier))
	}
	return out
}

// same compares two lists and treats nil and empty as equal.
func same[T any](t *testing.T, what string, got, want []T) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

func TestLanguageDescribesItself(t *testing.T) {
	l := vue.Language{}
	if l.Name() != "vue" || l.Version() != "vue/1@"+treesitter.Parser || !reflect.DeepEqual(l.Extensions(), []string{".vue"}) {
		t.Errorf("Language = %s %s %v, want vue vue/1@%s [.vue]", l.Name(), l.Version(), l.Extensions(), treesitter.Parser)
	}
	r, err := l.File("a.vue", "")
	if err != nil || r.Language != "vue" || r.Path != "a.vue" || len(r.Nodes) != 1 || r.Nodes[0].Kind != model.KindFile {
		t.Errorf("File = %+v, %v; want a.vue with its file node", r, err)
	}
}

// A component's cache entry carries its parts but is keyed on vue's version
// alone: when an embedded extractor's version moves, vue's must move with
// it, or cached components keep parts of the old shape.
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
			t.Errorf("%s is %s, pinned at %s: bump vue's version with it, then the pin", c.l.Name(), got, c.want)
		}
	}
}

// The two scripts of a component share one part, the styles one per
// language, and every span points into the file.
func TestBlocksAreParts(t *testing.T) {
	r := extractSrc(t, `<script lang="ts">
export interface Item { id: number }
export default { inheritAttrs: false }
</script>

<script setup lang="ts" generic="T extends Item">
import Card from './Card.vue'
defineProps<{ items: T[] }>()
function pick(i: T) {
  return i.id
}
</script>

<template>
  <Card v-for="i in items" :key="i.id" />
</template>

<style scoped>
.row :deep(.cell) { color: v-bind(color); }
</style>
<style lang="scss" module>
.grid { .cell { margin: 0; } }
</style>
<style lang="postcss">
.p { top: 0; }
</style>
`)
	same(t, "nodes", nodes(r), []string{
		"typescript C.vue#Item L2-L2",
		"typescript C.vue#pick L9-L11",
		"css C.vue#.row :deep(.cell) L19-L19",
		"css C.vue#.p L25-L25",
		"scss C.vue#.grid L22-L22",
		"scss C.vue#.grid › .cell L22-L22",
	})
	if r.ParseErrors != 0 {
		t.Errorf("ParseErrors = %d, want none", r.ParseErrors)
	}
	for _, p := range r.Embedded {
		if p.ParseErrors != 0 {
			t.Errorf("%s: ParseErrors = %d, want none", p.Language, p.ParseErrors)
		}
	}
	same(t, "imports of the script", r.Embedded[0].Imports, []extract.Import{{Path: "./Card.vue", Name: "default", Alias: "Card"}})
	// What the parts define stands on their nodes, not on the file's.
	if got := r.Nodes[0].BodyText; got == "" || strings.Contains(got, "i.id }") || strings.Contains(got, ".grid") {
		t.Errorf("body text of the file = %q", got)
	}
}

// A language no part reads gives no part and no crash; the rest of the
// component stays.
func TestBlocksInOtherLanguagesMakeNoPart(t *testing.T) {
	r := extractSrc(t, `<script lang="tsx">
export function f() { return <b/> }
</script>
<script setup lang="jsx">
function g() { return <b/> }
</script>
<style lang="less">
.a { .b; }
</style>
<style lang="stylus">
.a
  top 0
</style>
<template lang="pug">
MyBtn.big(@click="go")
</template>
<i18n lang="json">
{ "en": { "a": "<Fake class='x'/>" } }
</i18n>
<docs><Other/></docs>
<style></style>
<script></script>
`)
	if len(r.Embedded) != 0 || len(r.Edges) != 0 || len(r.Imports) != 0 {
		t.Errorf("parts %v, edges %v, imports %v; want none", nodes(r), edges(r), r.Imports)
	}
}

func TestBlocksWithSrcAreImports(t *testing.T) {
	r := extractSrc(t, `<template src="./c.html"></template>
<script src="./c.ts" lang="ts">function ignored() {}</script>
<style src='./c.css'></style>
<style src=./d.scss lang="scss"></style>
`)
	same(t, "imports", r.Imports, []extract.Import{
		{Kind: "script", Path: "./c.ts"}, {Kind: "stylesheet", Path: "./c.css"}, {Kind: "stylesheet", Path: "./d.scss"},
	})
	same(t, "edges", edges(r), []string{"2 imports :./c.ts", "3 imports :./c.css", "4 imports :./d.scss"})
	same(t, "parts", r.Embedded, nil)
}

// Every spelling of a component tag, each once per name, and no element.
func TestTagsNameComponents(t *testing.T) {
	r := extractSrc(t, `<template>
  <div><p>text {{ msg }}
    <MyBtn label="x" />
    <my-btn>y</my-btn>
    <MyBtn></MyBtn>
    <Form.Input />
    <ui.Card><template #head="{ item }"><Badge :item /></template></ui.Card>
    <component :is="Dyn" />
  </div>
</template>
`)
	same(t, "edges", edges(r), []string{
		"3 references component:MyBtn", "4 references component:my-btn", "6 references component:Form.Input",
		"7 references component:ui.Card", "7 references component:Badge",
	})
	if r.Edges[0].Source != "C.vue" || r.Edges[0].File != "C.vue" {
		t.Errorf("edge = %+v, want it from the file", r.Edges[0])
	}
}

func TestHandlersNameFunctions(t *testing.T) {
	r := extractSrc(t, `<template>
  <a @click="go">1</a>
  <a @click.prevent.stop="stop($event); go()">2</a>
  <a v-on:keyup.enter=" submit ">3</a>
  <a @[evt]="dyn">4</a>
  <a @click=bare>5</a>
  <a @a="open = true" @b="() => arrow()" @c="$emit('x')" @d="obj.m()" @e.stop v-on="map" @f="" :g="bound()">6</a>
  <a @click="go()">7</a>
  <a :title @close="close" @open.once :href="link()" #head v-on:x="named" v-else @y>8</a>
  <a @update:open="opened" v-on:update:x="split" :title @update:open="joined">9</a>
</template>
`)
	same(t, "edges", edges(r), []string{
		"2 calls :go", "3 calls :stop", "4 calls :submit", "5 calls :dyn", "6 calls :bare", "7 calls :$emit", "9 calls :close", "9 calls :named",
		"10 calls :opened", "10 calls :joined",
	})
}

func TestStaticClassesReachStyles(t *testing.T) {
	r := extractSrc(t, `<template>
  <p class="a  b" :class="{ c: on }">x</p>
  <p class='b
    d'>y</p>
  <p class>z</p>
</template>
`)
	same(t, "edges", edges(r), []string{"2 references css.class:a", "2 references css.class:b", "3 references css.class:d"})
}
