package resolve

import (
	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/model"
)

// sqlDef is one table, view, function or procedure a file defines.
type sqlDef struct {
	file, schema string
	temp         bool // seen by its own file alone
	id           model.NodeID
}

// resolveSQL binds a table or view name to a table or view, and a call to a
// function or procedure, by the name as SQL compares it.
//
// The file itself is asked first, then the project, and only one definition
// gives an edge. Migrations define the same table or function again and again,
// and which of them a statement meets depends on the order they run in, which
// no file says: several definitions therefore give none. A temporary table
// ends with its session, so only its own file can mean it.
//
// Schemas decide only where both sides name one. Which schema a bare name
// means is the search path's business, on either side, so public.users and
// users may be one table, but audit.users and public.users are two.
func resolveSQL(files []extract.Result) langOut {
	defs := map[[2]string][]sqlDef{} // relation, name -> definitions
	for _, f := range files {
		kind := map[model.NodeID]model.Kind{}
		for _, n := range f.Nodes {
			kind[n.ID] = n.Kind
		}
		for _, raw := range f.Edges {
			if raw.Relation != model.RelationContains {
				continue
			}
			var by model.Relation
			switch kind[raw.TargetID] {
			case "table", "view":
				by = model.RelationReferences
			case "function", "procedure":
				by = model.RelationCalls
			default:
				continue
			}
			k := [2]string{string(by), raw.Name}
			defs[k] = append(defs[k], sqlDef{file: f.Path, schema: raw.Receiver, temp: raw.Member == "temp", id: raw.TargetID})
		}
	}
	var es edgeList
	for _, f := range files {
		for _, raw := range f.Edges {
			if raw.Relation == model.RelationContains {
				es.add(raw.Source, raw.TargetID, raw.Relation, 0)
				continue
			}
			var here, all []model.NodeID
			for _, d := range defs[[2]string{string(raw.Relation), raw.Name}] {
				if raw.Receiver != "" && d.schema != "" && raw.Receiver != d.schema {
					continue
				}
				if !d.temp {
					all = append(all, d.id)
				}
				if d.file == f.Path {
					here = append(here, d.id)
				}
			}
			if len(here) > 0 {
				all = here
			}
			if len(all) == 1 {
				es.add(raw.Source, all[0], raw.Relation, raw.Line)
			}
		}
	}
	return langOut{edges: es.out}
}
