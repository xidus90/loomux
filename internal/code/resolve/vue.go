package resolve

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/model"
)

// component is the node a component tag names in its file, "" for none: what
// the script declares or imports under the tag as written and, in a .vue file
// alone, in camelCase or in PascalCase, the names Vue's compiler tries in this order for a <script
// setup>. The import counts as registered in an options component too, where
// components: { MyBtn } repeats its name. A type is no component.
func (x *esIndex) component(raw extract.RawEdge) model.NodeID {
	names := []string{raw.Name}
	if path.Ext(raw.File) == ".vue" {
		camel := camelize(raw.Name)
		names = append(names, camel, capitalize(camel))
	}
	for _, name := range names {
		id := x.target(raw.File, raw.Receiver, name)
		if k := x.nodes[id].Kind; id != "" && k != "interface" && k != "type" {
			return id
		}
	}
	return ""
}

// camelize is my-btn as myBtn.
func camelize(s string) string {
	head, rest, ok := strings.Cut(s, "-")
	for ok {
		var part string
		part, rest, ok = strings.Cut(rest, "-")
		head += capitalize(part)
	}
	return head
}

// capitalize is s with its first letter in upper case.
func capitalize(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return ""
	}
	return string(unicode.ToUpper(r)) + s[n:]
}
