package resolve_test

import (
	"testing"

	"github.com/xidus90/loomux/internal/code/resolve"
)

func vueGraph(t *testing.T, tree map[string]string, mods ...resolve.Module) (edges func(want ...string)) {
	t.Helper()
	g, _ := resolve.GraphWith(webFiles(t, tree), mods, stamp)
	validated(t, g)
	return func(want ...string) {
		t.Helper()
		wantEdges(t, g, want...)
	}
}

// Components, scripts and stylesheets import each other, relative and
// through the aliases of a tsconfig; an import of a component carries its
// extension.
func TestVueImports(t *testing.T) {
	vueGraph(t, map[string]string{
		"src/main.ts": "import App from '@/App.vue'\nimport Gone from '@/App'\n",
		"src/App.vue": "<script setup lang=\"ts\">\nimport Btn from './Btn.vue'\nimport { f } from '@/f'\nimport './a.css'\n</script>\n<style src=\"./b.css\"></style>\n",
		"src/Btn.vue": "<script src=\"./btn.js\"></script>\n",
		"src/btn.js":  "", "src/f.ts": "", "src/a.css": "", "src/b.css": "",
	}, resolve.Module{TS: &resolve.TSConfig{Paths: map[string][]string{"@/*": {"./src/*"}}}})(
		"src/App.vue -imports-> src/Btn.vue extracted",
		"src/App.vue -imports-> src/a.css extracted",
		"src/App.vue -imports-> src/b.css extracted",
		"src/App.vue -imports-> src/f.ts extracted",
		"src/Btn.vue -imports-> src/btn.js extracted",
		"src/main.ts -imports-> src/App.vue extracted",
	)
}

// A tag reaches what the script binds under its name, in the spellings the
// compiler tries: a component's file, also through an index, or a function
// component. A type, a package and a tag nothing binds give none.
func TestVueTagsReachComponents(t *testing.T) {
	vueGraph(t, map[string]string{
		"A.vue": `<script setup lang="ts">
import MyBtn from './MyBtn.vue'
import { Card, Kind } from './ui'
import * as ui from './ui'
import type { Row } from './types'
import { ElButton } from 'element-plus'
const fnComp = () => null
</script>
<template><my-btn/><Card/><ui.Chip/><fn-comp/><Row/><ElButton/><router-view/><ui.None/><A/><no-/></template>
`,
		"MyBtn.vue":   "<template><p/></template>\n",
		"Card.vue":    "<script>\nexport const size = () => 1\nexport default {}\n</script>\n",
		"ui/index.ts": "export { default as Card } from '../Card.vue'\nexport function Chip() {}\n",
		"types.ts":    "export interface Row {}\n",
	})(
		"A.vue -imports-> MyBtn.vue extracted",
		"A.vue -imports-> types.ts extracted",
		"A.vue -imports-> ui/index.ts extracted",
		"A.vue -references-> A.vue#fnComp extracted",
		"A.vue -references-> Card.vue extracted",
		"A.vue -references-> MyBtn.vue extracted",
		"A.vue -references-> ui/index.ts#Chip extracted",
		"ui/index.ts -imports-> Card.vue extracted",
	)
}

// A handler reaches a function of the script or one it imports; a method of
// an options object has no node, and so no edge.
func TestVueHandlersReachFunctions(t *testing.T) {
	vueGraph(t, map[string]string{
		"A.vue": `<script setup>
import { save } from './save.js'
function go() { save() }
</script>
<template><a @click="go" @keyup="save($event)" @blur="gone"/></template>
`,
		"save.js": "export function save() {}\n",
		"B.vue":   "<script>\nexport default { methods: { go() {} } }\n</script>\n<template><a @click=\"go\"/></template>\n",
	})(
		"A.vue -calls-> A.vue#go extracted",
		"A.vue -calls-> save.js#save extracted",
		"A.vue -imports-> save.js extracted",
		"A.vue#go -calls-> save.js#save extracted",
	)
}

// A class reaches the rules of the component's own styles, of the sheets
// its styles name with src and of those its script imports, and no other
// component's.
func TestVueClassesReachStyles(t *testing.T) {
	vueGraph(t, map[string]string{
		"A.vue": `<script setup>
import './site.css'
</script>
<template><p class="own nested linked site other"/></template>
<style scoped>.own {}</style>
<style lang="scss">.own { .nested {} }</style>
<style src="./linked.css"></style>
`,
		"linked.css": ".linked {}\n", "site.css": ".site {}\n", "far.css": ".own {}\n",
		"B.vue": "<style>.other {}</style>\n",
	})(
		"A.vue -imports-> linked.css extracted",
		"A.vue -imports-> site.css extracted",
		"A.vue -references-> A.vue#.own extracted",
		"A.vue -references-> A.vue#.own › .nested extracted",
		"A.vue -references-> A.vue#.own~2 extracted",
		"A.vue -references-> linked.css#.linked extracted",
		"A.vue -references-> site.css#.site extracted",
	)
}
