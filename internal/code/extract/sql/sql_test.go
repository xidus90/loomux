package sql_test

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/sql"
	"github.com/xidus90/loomux/internal/code/extract/treesitter"
	"github.com/xidus90/loomux/internal/code/model"
)

// tick writes the backtick a raw string cannot hold, given as ´.
func tick(s string) string { return strings.ReplaceAll(s, "´", "`") }

// extractSrc calls the package function and not Language{}.File: the code
// graph follows a package selector, and so sees these tests reach the
// extractor.
func extractSrc(t *testing.T, src string) extract.Result {
	t.Helper()
	r, err := sql.File("m.sql", tick(src))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// uses are the references and calls of a file, sorted and without repeats:
// "f -references> s.t", with an empty source for the file itself.
func uses(r extract.Result) []string {
	var out []string
	seen := map[string]bool{}
	for _, e := range r.Edges {
		if e.Relation == model.RelationContains {
			continue
		}
		name := e.Name
		if e.Receiver != "" {
			name = e.Receiver + "." + name
		}
		s := strings.TrimSpace(fmt.Sprintf("%s -%s> %s", strings.TrimPrefix(strings.TrimPrefix(string(e.Source), "m.sql"), "#"), e.Relation, name))
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func wantUses(t *testing.T, src string, want ...string) {
	t.Helper()
	sort.Strings(want)
	if got := uses(extractSrc(t, src)); !reflect.DeepEqual(got, want) {
		t.Errorf("%s\n got %q\nwant %q", src, got, want)
	}
}

func TestLanguage(t *testing.T) {
	l := sql.Language{}
	if l.Name() != "sql" || l.Version() != "sql/1@"+treesitter.Parser || !reflect.DeepEqual(l.Extensions(), []string{".sql"}) {
		t.Errorf("%s %s %v", l.Name(), l.Version(), l.Extensions())
	}
	r, err := l.File("db/a.sql", "CREATE TABLE a (i int);\n")
	if err != nil || r.Path != "db/a.sql" || r.Language != "sql" || len(r.Nodes) != 2 {
		t.Errorf("%+v, %v", r, err)
	}
}

func TestNodes(t *testing.T) {
	r := extractSrc(t, `-- the schema
CREATE TABLE IF NOT EXISTS public.users (
  id int
);
create or replace view "Active" as select 1;
CREATE MATERIALIZED VIEW mv AS SELECT 1;
CREATE FUNCTION add(a int, b numeric(3, 2)) RETURNS int LANGUAGE sql AS $$ SELECT 1 $$;
CREATE PROCEDURE p AS BEGIN SELECT 1; SELECT 2; END;
CREATE TRIGGER t BEFORE INSERT OR UPDATE OF id ON public.users FOR EACH ROW EXECUTE FUNCTION add(1, 2);
CREATE UNIQUE INDEX CONCURRENTLY i ON users (id);
CREATE INDEX ON users (id);
CREATE TYPE mood AS ENUM ('a');
CREATE DOMAIN posint AS int CHECK (value > 0);
CREATE TEMP TABLE users (id int);
CREATE TABLE #session (id int);
CREATE TABLE ´back tick´ (id int); CREATE PROC [dbo].[Do It] AS SELECT 1;
CREATE SEQUENCE s;
CREATE PUBLICATION pub FOR TABLE users;
CREATE ACCESS METHOD m TYPE INDEX HANDLER h;
CREATE TABLE
`)
	var got []string
	for _, n := range r.Nodes {
		got = append(got, fmt.Sprintf("%s %s %s %s", n.ID, n.Kind, n.Span, n.Signature))
	}
	want := []string{
		"m.sql file L1-L21 ",
		"m.sql#users table L2-L4 CREATE TABLE IF NOT EXISTS public.users",
		"m.sql#Active view L5-L5 create or replace view \"Active\"",
		"m.sql#mv view L6-L6 CREATE MATERIALIZED VIEW mv",
		"m.sql#add function L7-L7 CREATE FUNCTION add(a int, b numeric(3, 2))",
		"m.sql#p procedure L8-L8 CREATE PROCEDURE p",
		"m.sql#t trigger L9-L9 CREATE TRIGGER t BEFORE INSERT OR UPDATE OF id ON public.users",
		"m.sql#i index L10-L10 CREATE UNIQUE INDEX CONCURRENTLY i ON users",
		"m.sql#mood type L12-L12 CREATE TYPE mood",
		"m.sql#posint type L13-L13 CREATE DOMAIN posint",
		"m.sql#users~2 table L14-L14 CREATE TEMP TABLE users",
		tick("m.sql#back tick table L16-L16 CREATE TABLE ´back tick´"),
		"m.sql#Do It procedure L16-L16 CREATE PROC [dbo].[Do It]",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, n := range r.Nodes {
		if !n.Exported || n.BodyHash == "" {
			t.Errorf("%+v", n)
		}
	}
	// What a definition covers stays out of the file's own text.
	if body := r.Nodes[0].BodyText; !strings.Contains(body, "the schema") || strings.Contains(body, "Active") {
		t.Errorf("file text = %q", body)
	}
}

func TestForeignKeysAndTables(t *testing.T) {
	wantUses(t, `CREATE TABLE a (
  b_id int REFERENCES b,
  c_id int REFERENCES s.c (id) ON DELETE CASCADE ON UPDATE CASCADE,
  FOREIGN KEY (d_id) REFERENCES "D" (id)
);
ALTER TABLE ONLY a ADD FOREIGN KEY (e_id) REFERENCES e (id);
ALTER TABLE IF EXISTS elsewhere ADD FOREIGN KEY (f_id) REFERENCES f;
ALTER TABLE;
ALTER VIEW v RENAME TO w;
CREATE INDEX i ON ONLY a (b_id);
CREATE INDEX ON s.c (id);
CREATE INDEX;
CREATE INDEX NONCONCURRENTLY n ON a (lower(x), f(x)) WHERE g(x);
CREATE TABLE part PARTITION OF whole FOR VALUES IN (1);
ALTER TABLE whole ATTACH PARTITION s.other DEFAULT;
CREATE TABLE child (LIKE a INCLUDING ALL, i int DEFAULT f(1), x text CHECK (x LIKE y)) INHERITS (p, s.q);
CREATE TABLE copy LIKE a;
CREATE TABLE odd () INHERITS (;
COMMENT ON TABLE q IS 'x'; GRANT SELECT ON q TO r; REVOKE SELECT ON q FROM r; DROP TABLE q;`,
		"a -references> b", "a -references> s.c", "a -references> d", "a -references> e",
		"n -references> a", "n -calls> lower", "n -calls> f", "n -calls> g", "part -references> whole", "-references> whole", "-references> s.other",
		"child -references> a", "child -calls> f", "child -references> p", "child -references> s.q", "copy -references> a",
		"-references> a", "-references> elsewhere", "-references> f", "i -references> a", "-references> s.c",
	)
}

func TestQueries(t *testing.T) {
	for src, want := range map[string][]string{
		"SELECT * FROM a, s.b JOIN c ON a.i = c.i LEFT JOIN d USING (i)":                                                {"a", "s.b", "c", "d"},
		"SELECT * FROM a CROSS JOIN b NATURAL JOIN c, LATERAL (SELECT 1 FROM d) x":                                      {"a", "b", "c", "d"},
		"SELECT 1 FROM a UNION ALL SELECT 2 FROM b EXCEPT SELECT 3 FROM c":                                              {"a", "b", "c"},
		"SELECT 1 FROM a WHERE i IN (SELECT i FROM b WHERE EXISTS (SELECT 1 FROM c))":                                   {"a", "b", "c", "exists()"},
		"SELECT * FROM a x JOIN b AS y ON x.i = y.i WHERE x.n LIKE 'z' /* from q */ -- from r":                          {"a", "b"},
		"WITH RECURSIVE a (i) AS (SELECT 1 FROM b), c AS NOT MATERIALIZED (SELECT 1 FROM d) SELECT * FROM a, c, s.c, e": {"b", "d", "e", "s.c"},
		"INSERT INTO s.a (i) SELECT i FROM b ON CONFLICT (i) DO UPDATE SET i = 1":                                       {"s.a", "b"},
		"INSERT OR IGNORE INTO a VALUES (1, (SELECT 1 FROM b))":                                                         {"a", "b"},
		"INSERT INTO a DEFAULT VALUES":                                                                                  {"a"},
		"INSERT a VALUES (1)":                                                                                           {"a"},
		"REPLACE INTO a VALUES (1)":                                                                                     {"a"},
		"SELECT replace(x, 'a', 'b') FROM a":                                                                            {"a", "replace()"},
		"UPDATE ONLY s.a SET i = 1 FROM b WHERE a.i = b.i":                                                              {"s.a", "b"},
		"UPDATE u SET i = 1 FROM users u":                                                                               {"users"},
		"WITH c AS (SELECT 1) UPDATE c SET i = 1":                                                                       nil,
		"DELETE FROM a USING b WHERE a.i = b.i RETURNING a.i":                                                           {"a", "b"},
		"MERGE INTO a USING b ON a.i = b.i WHEN MATCHED THEN UPDATE SET i = 1":                                          {"a", "b"},
		"MERGE INTO a USING (SELECT 1 FROM b) x ON true":                                                                {"a", "b"},
		"SELECT /* x /* FROM b */ FROM c */ 1 FROM a":                                                                   {"a"},
		"SELECT /* x /* FROM b */ 1 FROM a /* FROM c */":                                                                {"a"},
		"SELECT ´x´ /* y /* */ FROM a /* z */":                                                                          {"a"},
		"SELECT EXTRACT(year FROM b), SUBSTRING(c FROM 2), TRIM(BOTH 'x' FROM d) FROM a":                                {"a", "extract()", "substring()", "trim()"},
		"SELECT 1 FROM a WHERE a.x IS DISTINCT FROM b AND a.y IS NOT DISTINCT FROM c":                                   {"a"},
		"SELECT 1 FROM a WHERE i IN (1) AND (x = g(2))":                                                                 {"a", "g()"},
		"SELECT * FROM a FOR UPDATE":                                                                                    {"a"},
		"SELECT * FROM f(1) JOIN ´B´ ON g(2) = 1 JOIN [C d] ON true":                                                    {"f()", "g()", "b", "c d"},
		"SELECT N'x', s.f(E'it\\'s'), _utf8'y' FROM a WHERE t = 'from b'":                                               {"a", "s.f()"},
		"SELECT * FROM \"A\", \"b\", \"C\", \"Mixed\"":                                                                  {"a", "b", "c", `"Mixed"`},
		"SELECT 'it''s from b' FROM a WHERE i = $1 AND j = $a":                                                          {"a"},
		"CALL s.p(1)": {"s.p()"},
		"EXEC p 1":    {"p()"},
		"CREATE POLICY x ON a FOR SELECT USING (i = f(i))": {"f()"},
		"INSERT INTO a (i) VALUES (s.f(1)), (g(2))":        {"a", "s.f()", "g()"},
		"REFRESH MATERIALIZED VIEW CONCURRENTLY s.a":       {"s.a"},
		"REFRESH MATERIALIZED VIEW a":                      {"a"},
		"GRANT CREATE TABLE TO r":                          nil,
		"SELECT * FROM a WHERE (i = 1":                     {"a"},
		"SELECT 1) FROM a":                                 nil,
		"COPY a FROM stdin":                                nil,
	} {
		var edges []string
		for _, w := range want {
			rel := "references"
			if f, ok := strings.CutSuffix(w, "()"); ok {
				rel, w = "calls", f
			}
			edges = append(edges, "-"+rel+"> "+w)
		}
		wantUses(t, src, edges...)
	}
}

// What a view, routine or trigger names belongs to it, in every form a body
// takes.
func TestBodies(t *testing.T) {
	wantUses(t, `
CREATE VIEW v AS SELECT f(i) FROM a;
CREATE TABLE copy AS SELECT * FROM a;
CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $body$
DECLARE n int;
BEGIN
  CREATE TEMP TABLE IF NOT EXISTS tmp (i int);
  INSERT INTO tmp SELECT i FROM a;
  FOR n IN SELECT i FROM b LOOP
    PERFORM g(n); PERFORM g(n);
  END LOOP;
  IF check_it(n) THEN DELETE FROM c; END IF;
  n := s.assigned(n);
  EXECUTE 'SELECT 1 FROM never';
  RETURN h(n);
END $body$;
CREATE FUNCTION old() RETURNS int AS 'SELECT 1 FROM a' LANGUAGE 'sql';
CREATE FUNCTION py() RETURNS int LANGUAGE plpython3u AS $$ from os import path $$;
CREATE FUNCTION std() RETURNS int BEGIN ATOMIC SELECT 1 FROM a; SELECT CASE WHEN true THEN 1 END FROM b; END;
CREATE TRIGGER t AFTER INSERT ON a FOR EACH ROW EXECUTE PROCEDURE s.f();
DO $$ BEGIN UPDATE c SET i = 1; END $$;
SELECT 1 FROM b;`,
		"v -calls> f", "v -references> a", "copy -references> a",
		"f -references> a", "f -references> b", "f -references> c", "f -calls> g", "f -calls> h", "f -calls> check_it", "f -calls> s.assigned",
		"old -references> a", "std -references> a", "std -references> b",
		"t -references> a", "t -calls> s.f", "-references> c", "-references> b",
	)
}

func TestMySQLClientScript(t *testing.T) {
	wantUses(t, `CREATE TABLE ´a´ (´n´ varchar(9) DEFAULT 'it\'s; ');
# a comment; SELECT 1 FROM never;
DELIMITER ;;
CREATE PROCEDURE p() BEGIN
  IF 1 THEN SELECT 1 FROM a; END IF;
  CASE 1 WHEN 1 THEN SELECT 1 FROM b; END CASE;
END ;;
DELIMITER ;
/*!50003 CREATE TRIGGER t BEFORE INSERT ON a FOR EACH ROW INSERT INTO c VALUES (1) */;
/*! SELECT 1 FROM d */;
SELECT 1 FROM e;`,
		"p -references> a", "p -references> b", "t -references> a", "t -references> c", "-references> d", "-references> e")
}

func TestTSQLScript(t *testing.T) {
	wantUses(t, `CREATE PROCEDURE dbo.p @i int AS
BEGIN
  BEGIN TRANSACTION;
  SELECT TOP 1 x FROM [dbo].[a] WHERE i = @i
  COMMIT;
END
GO
SELECT arr[i] FROM b
go
SELECT 1 FROM c
/
SELECT 1 FROM d
go
CREATE TABLE x (i int REFERENCES y)
CREATE TABLE z (i int REFERENCES x)
CREATE INDEX i ON z (i)`,
		"p -references> dbo.a", "-references> b", "-references> c", "-references> d", "x -references> y", "z -references> x", "i -references> z")
}

// The rows of a COPY and the commands of psql are no SQL.
func TestPsqlDump(t *testing.T) {
	r := extractSrc(t, "\\connect db\nCREATE TABLE a (i int);\nSELECT 1;\nCOPY public.a (i) FROM stdin;\n1\tCREATE TABLE no (i int);\n\\.\nSELECT 1 FROM b;\nCOPY a FROM 'f';\n;\nCOPY a TO x;\nCOPY a FROM stdin;\nCREATE TABLE never (i int);")
	if got := uses(r); !reflect.DeepEqual(got, []string{"-references> b"}) || len(r.Nodes) != 2 {
		t.Errorf("%q, %d nodes", got, len(r.Nodes))
	}
}

// No input stops the extractor: every prefix of a file, however it cuts a
// string, a name or a body, is read.
func TestAnyPrefixIsRead(t *testing.T) {
	src := "CREATE FUNCTION s.\"F\"(a int) RETURNS int AS $x$ SELECT E'a\\'b' FROM [a b] $x$;\n/* c */ CREATE INDEX i ON t(a);MERGE INTO a USING b;UPDATE ONLY ´t´ SET x=1;/*!5 CREATE TRIGGER t ON x */ WITH a(b) AS (SELECT 1) DELETE FROM a USING b"
	for i := range src {
		extractSrc(t, src[:i])
	}
}

// A dump of a megabyte is read in the time its text takes: the grammar never
// sees its rows. A query longer than any written by hand is skipped, and the
// queries nested in one another stop at the file's budget.
func TestLargeInputStaysOutOfTheGrammar(t *testing.T) {
	rows := strings.Repeat("(1, 'x', NULL),\n", 60_000)
	r := extractSrc(t, "CREATE TABLE a (i int);\nINSERT INTO a VALUES\n"+rows+"(2, 'y', NULL);\nSELECT 1 FROM b WHERE i IN ("+strings.Repeat("1, ", 40_000)+"1);\nSELECT 1 FROM c;\n")
	if got := uses(r); !reflect.DeepEqual(got, []string{"-references> a", "-references> c"}) || r.ParseErrors != 0 {
		t.Errorf("%q, %d errors", got, r.ParseErrors)
	}
	// Unclosed parentheses are matched once for the whole statement.
	extractSrc(t, "SELECT "+strings.Repeat("a,b(", 100_000))
	deep := strings.Repeat("SELECT 1 FROM t WHERE i IN (", 1500)
	if got := uses(extractSrc(t, deep)); !reflect.DeepEqual(got, []string{"-references> t"}) {
		t.Errorf("nested: %q", got)
	}
}
