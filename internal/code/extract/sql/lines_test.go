package sql_test

import (
	"testing"

	"github.com/xidus90/loomux/internal/code/model"
)

// An edge carries the line of the name it was read from, at any depth.
func TestEdgeLines(t *testing.T) {
	r := extractSrc(t, "CREATE TABLE a (\n  b_id int REFERENCES b\n);\nCREATE FUNCTION f() RETURNS int LANGUAGE sql AS $$\n  SELECT g(1)\n  FROM\n    c\n$$;\nUPDATE\n  d SET i = 1;\n")
	want := map[string]int{"b": 2, "g": 5, "c": 7, "d": 10}
	for _, e := range r.Edges {
		if e.Relation == model.RelationContains {
			if e.Line != 0 {
				t.Errorf("containment has line %d", e.Line)
			}
			continue
		}
		if e.Line != want[e.Name] {
			t.Errorf("%s: line %d, want %d", e.Name, e.Line, want[e.Name])
		}
		delete(want, e.Name)
	}
	if len(want) != 0 {
		t.Errorf("no edge to %v", want)
	}
}
