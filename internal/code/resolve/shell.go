package resolve

import (
	"path"
	"strings"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/model"
)

// resolveShell resolves the shell scripts: an import to the file it sources
// or runs, and a call to the function nearest it, breadth first over the
// sourced files, the script itself first. The first depth that holds the
// name decides, and only when it holds it once. A script that only runs
// defines no function in its caller, so a call never looks there.
func resolveShell(files []extract.Result, paths map[string]bool) langOut {
	links := map[string][]sheetLink{}
	functions := map[[2]string][]model.NodeID{} // file, name -> nodes
	for _, f := range files {
		for _, imp := range f.Imports {
			if p, ok := scriptFile(f.Path, imp.Path, paths); ok && imp.Kind == "source" {
				links[f.Path] = append(links[f.Path], sheetLink{file: p})
			}
		}
		for _, n := range f.Nodes {
			if n.Kind != model.KindFile {
				k := [2]string{f.Path, n.Name}
				functions[k] = append(functions[k], n.ID)
			}
		}
	}
	var es edgeList
	for _, f := range files {
		// Most calls name a program, so the walk over the sources is shared.
		layers := reach(f.Path, links, false)
		for _, raw := range f.Edges {
			switch raw.Relation {
			case model.RelationContains:
				es.add(raw.Source, raw.TargetID, raw.Relation, 0)
			case model.RelationImports:
				if p, ok := scriptFile(f.Path, raw.Specifier, paths); ok {
					es.add(raw.Source, model.NodeID(p), raw.Relation, raw.Line)
				}
			case model.RelationCalls:
				for _, layer := range layers {
					var hits []model.NodeID
					for _, p := range layer {
						hits = append(hits, functions[[2]string{p, raw.Name}]...)
					}
					if len(hits) == 1 {
						es.add(raw.Source, hits[0], raw.Relation, raw.Line)
					}
					if len(hits) > 0 {
						break
					}
				}
			}
		}
	}
	return langOut{edges: es.out}
}

// scriptFile is the file a path in the script from names, false for none in
// paths. A path from the script's own directory names one file. Any other
// relative path starts where the script was started, which the script does
// not say: the repository root and the script's directory are the two usual
// places, and the path counts when a file is at one of them alone.
func scriptFile(from, ref string, paths map[string]bool) (string, bool) {
	beside := path.Join(path.Dir(from), strings.TrimPrefix(ref, extract.ScriptDir))
	if strings.HasPrefix(ref, extract.ScriptDir) {
		return beside, paths[beside]
	}
	root := path.Clean(ref)
	switch {
	case path.IsAbs(ref) || paths[root] && paths[beside] && root != beside:
		return "", false
	case paths[root]:
		return root, true
	}
	return beside, paths[beside]
}
