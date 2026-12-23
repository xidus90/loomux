// Package embed reads the scripts and styles inside another file, a page or
// a component, as parts of it (extract.Result.Embedded): each by its own
// language's extractor, from a copy of the file with everything else
// blanked, so offsets and lines stay those of the file.
package embed

import (
	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/ecmascript"
	"github.com/xidus90/loomux/internal/code/extract/stylesheet"
	"github.com/xidus90/loomux/internal/code/model"
)

// Part is one embedded language of a file: the byte spans of its bodies
// and the byte Mask writes after each.
type Part struct {
	Lang  string
	Spans [][2]int
	Sep   byte
}

// Read reads one part in language lang, javascript, typescript, css or
// scss, with that language's extractor.
func Read(lang, rel, source string) (extract.Result, error) {
	switch lang {
	case "typescript":
		return ecmascript.Part(rel, source, true)
	case "css", "scss":
		return stylesheet.Part(rel, source, lang == "scss")
	}
	return ecmascript.Part(rel, source, false)
}

// Parts reads each part with bodies from its mask of source with read, in
// order, minting its ids in minted after those already there.
func Parts(rel, source string, parts []Part, minted map[string]bool, read func(lang, rel, source string) (extract.Result, error)) ([]extract.Result, error) {
	var out []extract.Result
	for _, p := range parts {
		if len(p.Spans) == 0 {
			continue
		}
		r, err := read(p.Lang, rel, Mask(source, p.Spans, p.Sep))
		if err != nil {
			return nil, err
		}
		remint(&r, minted)
		out = append(out, r)
	}
	return out, nil
}

// Covered are the 1-based lines the definitions of parts span: those keep
// their bodies on their own nodes and out of the file node's
// (extract.FileNode).
func Covered(parts []extract.Result) map[int]bool {
	covered := map[int]bool{}
	for _, p := range parts {
		for _, n := range p.Nodes {
			from, to, _ := n.Span.Lines()
			for i := from; i <= to; i++ {
				covered[i] = true
			}
		}
	}
	return covered
}

// remint gives every node of part an id not yet in minted, and points its
// edges and offers at the new ids.
func remint(part *extract.Result, minted map[string]bool) {
	ids := map[model.NodeID]model.NodeID{}
	for i, n := range part.Nodes {
		ids[n.ID] = model.NodeID(extract.MintID(string(n.ID), minted))
		part.Nodes[i].ID = ids[n.ID]
	}
	to := func(id model.NodeID) model.NodeID {
		if n, ok := ids[id]; ok {
			return n
		}
		return id
	}
	for i := range part.Edges {
		part.Edges[i].Source, part.Edges[i].TargetID = to(part.Edges[i].Source), to(part.Edges[i].TargetID)
	}
	for i := range part.Exports {
		part.Exports[i].Target = to(part.Exports[i].Target)
	}
}

// Mask is src with every byte outside spans blanked to a space, line
// breaks kept: the copy a part's extractor reads, at the file's offsets
// and lines. A sep other than 0 is written on the first byte after each
// span, the < of </script>, so that a statement left open in one script
// ends there and does not run on into the next.
func Mask(src string, spans [][2]int, sep byte) string {
	out := []byte(src)
	for i, c := range out {
		if c != '\n' && c != '\r' {
			out[i] = ' '
		}
	}
	for _, s := range spans {
		copy(out[s[0]:s[1]], src[s[0]:s[1]])
		if sep != 0 && s[1] < len(out) {
			out[s[1]] = sep
		}
	}
	return string(out)
}
