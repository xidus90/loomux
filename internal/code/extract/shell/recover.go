package shell

import (
	"bytes"
	"regexp"

	"github.com/xidus90/loomux/internal/code/extract/treesitter"
)

// maxChunks bounds how many parses read what the first tree lost. A rest
// with more functions is read in fewer, larger chunks.
const maxChunks = 256

// broken is where the chunks to read again start (treesitter.Chunks): the
// line of the first top-level node that holds an ERROR and runs across the
// start of a function, then every start of one after it. When the root
// itself is the ERROR, any node will do. Nil when the tree can be trusted.
func (x *extractor) broken() []int {
	var opens map[int]bool
	for _, c := range x.doc.Root.Children() {
		if !x.doc.Root.IsError() && !treesitter.HoldsError(c) {
			continue
		}
		if opens == nil {
			opens = functionLines(x.doc.Src)
		}
		// The ERROR can start behind the name of the function it lost.
		from := bytes.LastIndexByte(x.doc.Src[:c.StartByte()], '\n') + 1
		starts := treesitter.Chunks(x.doc.Src, uint32(from), maxChunks, func(pos int) bool { return opens[pos] })
		if len(starts) > 0 && starts[0] < int(c.EndByte()) {
			return append([]int{from}, starts...)
		}
	}
	return nil
}

// functionLines are the lines that open a function in column 0, by their
// offset; a here-document's lines are text and open none.
// shortcut: such a line inside a quoted string over several lines counts;
// track quotes if real scripts hold one next to an ERROR.
func functionLines(src []byte) map[int]bool {
	// Compiled on use: package start has an allocation budget.
	const name = `[^\s(){}<>|&;"'$\x60#=]+`
	function := regexp.MustCompile(`^(?:function[ \t]+` + name + `[ \t]*(?:\([ \t]*\)|[{\r\n])|` + name + `[ \t]*\([ \t]*\))`)
	heredoc := regexp.MustCompile(`(?:^|[^<])<<-?[ \t]*["'\\]?(\w+)`)
	out := map[int]bool{}
	for pos := 0; pos < len(src); {
		next := min(treesitter.LineEnd(src, pos)+1, len(src))
		text := src[pos:next]
		if function.Match(text) {
			out[pos] = true
		}
		if m := heredoc.FindSubmatch(text); m != nil {
			// Without its end line it was no here-document but a shift.
			end := regexp.MustCompile(`(?m)^\t*` + string(m[1]) + `\r?$`).FindIndex(src[next:])
			if end != nil {
				next += end[1]
			}
		}
		pos = next
	}
	return out
}
