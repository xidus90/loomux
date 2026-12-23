package resolve_test

import (
	"sort"
	"testing"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/sql"
	"github.com/xidus90/loomux/internal/code/model"
	"github.com/xidus90/loomux/internal/code/resolve"
)

// sqlGraph extracts a tree of SQL files, path to source, with the real
// extractor, and resolves them. The files are handed over in reverse byte
// order: which file the resolver picks must not depend on it.
func sqlGraph(t *testing.T, tree map[string]string) *model.Graph {
	t.Helper()
	paths := make([]string, 0, len(tree))
	for p := range tree {
		paths = append(paths, p)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(paths)))
	var files []extract.Result
	for _, p := range paths {
		r, err := sql.File(p, tree[p])
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, r)
	}
	g, un := resolve.GraphWith(files, nil, stamp)
	if len(un) != 0 {
		t.Errorf("unresolved = %+v, want none", un)
	}
	return validated(t, g)
}

// A temporary table ends with its session: only its own file means it.
func TestSQLTemporaryTables(t *testing.T) {
	g := sqlGraph(t, map[string]string{
		"a.sql": "CREATE TEMP TABLE scratch (i int);\nCREATE OR REPLACE TEMP VIEW seen AS SELECT 1 FROM scratch;\nSELECT 1 FROM kept;\n",
		"b.sql": "SELECT 1 FROM scratch;\nSELECT 1 FROM seen;\nCREATE TABLE kept (i int);\n",
		"c.sql": "CREATE GLOBAL TEMPORARY TABLE kept (i int);\n",
	})
	wantEdges(t, g,
		"a.sql -references-> b.sql#kept extracted",
		"a.sql#seen -references-> a.sql#scratch extracted",
	)
}

func TestSQLNamesAcrossFiles(t *testing.T) {
	g := sqlGraph(t, map[string]string{
		"schema.sql": `CREATE TABLE Users (id int);
CREATE TABLE "Mixed" (id int);
CREATE TABLE "low" (id int);
CREATE VIEW active AS SELECT * FROM USERS;
CREATE FUNCTION touch() RETURNS int LANGUAGE sql AS $$ SELECT 1 FROM active $$;
CREATE PROCEDURE sweep() LANGUAGE sql AS $$ SELECT touch() $$;
`,
		"orders.sql": `CREATE TABLE orders (u int REFERENCES users, l int REFERENCES LOW);
CREATE INDEX o ON orders (u);
CREATE TRIGGER tr AFTER INSERT ON orders FOR EACH ROW EXECUTE FUNCTION touch();
CALL sweep();
SELECT * FROM mixed;
SELECT * FROM "Mixed";
SELECT * FROM touch;
SELECT orders(1) FROM missing;
SELECT * FROM o;
`,
	})
	wantEdges(t, g,
		"schema.sql#active -references-> schema.sql#Users extracted",
		"schema.sql#touch -references-> schema.sql#active extracted",
		"schema.sql#sweep -calls-> schema.sql#touch extracted",
		"orders.sql#orders -references-> schema.sql#Users extracted",
		"orders.sql#orders -references-> schema.sql#low extracted",
		"orders.sql#o -references-> orders.sql#orders extracted",
		"orders.sql#tr -references-> orders.sql#orders extracted",
		"orders.sql#tr -calls-> schema.sql#touch extracted",
		"orders.sql -calls-> schema.sql#sweep extracted",
		"orders.sql -references-> schema.sql#Mixed extracted",
	)
}

// The file's own definition wins; without one, a name several files define,
// as a chain of migrations does, gives no edge, and neither does one the file
// itself defines twice.
func TestSQLRepeatedDefinitions(t *testing.T) {
	g := sqlGraph(t, map[string]string{
		"1/up.sql": "CREATE TABLE a (i int);\nCREATE TABLE b (i int REFERENCES a);\n",
		"2/up.sql": "CREATE TABLE a (i int);\nCREATE VIEW v AS SELECT * FROM a;\n",
		"3/up.sql": "CREATE VIEW w AS SELECT * FROM a JOIN b ON true;\n",
		"4/up.sql": "CREATE TABLE b (i int);\nCREATE TABLE b (i int);\nCREATE VIEW x AS SELECT * FROM b;\n",
	})
	wantEdges(t, g,
		"1/up.sql#b -references-> 1/up.sql#a extracted",
		"2/up.sql#v -references-> 2/up.sql#a extracted",
	)
}

// Two schemas that differ keep two tables apart; a side without one leaves
// the schema open.
func TestSQLSchemas(t *testing.T) {
	g := sqlGraph(t, map[string]string{
		"defs.sql": "CREATE TABLE public.users (i int);\nCREATE TABLE audit.users (i int);\nCREATE TABLE plain (i int);\nCREATE TABLE [dbo].[only] (i int);\n",
		"use.sql": `CREATE VIEW a AS SELECT * FROM public.users;
CREATE VIEW b AS SELECT * FROM "audit".users;
CREATE VIEW c AS SELECT * FROM users;
CREATE VIEW d AS SELECT * FROM other.users;
CREATE VIEW e AS SELECT * FROM public.plain;
CREATE VIEW f AS SELECT * FROM only_;
CREATE VIEW g AS SELECT * FROM "only";
`,
	})
	wantEdges(t, g,
		"use.sql#a -references-> defs.sql#users extracted",
		"use.sql#b -references-> defs.sql#users~2 extracted",
		"use.sql#e -references-> defs.sql#plain extracted",
		"use.sql#g -references-> defs.sql#only extracted",
	)
}
