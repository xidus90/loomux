package sql

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestFileReportsAParseFailure(t *testing.T) {
	// The grammar builds a tree from any input; only a missing one makes the
	// parse itself fail.
	_, err := file(nil, "m.sql", "SELECT 1 FROM a;\n")
	if err == nil || !strings.Contains(err.Error(), "parse m.sql") {
		t.Errorf("file(nil grammar) = %v, want an error naming the file", err)
	}
}

// A dump near the 1 MB a source file may have never reaches the grammar,
// which file(nil) would report, and takes the scanner far below the bound: it
// stands for "not quadratic", with room for a loaded machine.
func TestADumpOfOneMegabyteIsBounded(t *testing.T) {
	const size, bound = 980_000, 10 * time.Second
	for name, c := range map[string]struct{ head, row, tail string }{
		"copy":     {"COPY a (i, s) FROM stdin;\n", "%d\tSELECT 'x FROM b (\n", "\\.\n"},
		"insert":   {"INSERT INTO a VALUES\n", "(%d, 'it''s FROM b;', NULL),\n", "(0, '', NULL);\n"},
		"one each": {"", "INSERT INTO a (i, s) VALUES (%d, 'x');\n", ""},
	} {
		var b strings.Builder
		b.WriteString("CREATE TABLE a (i int, s text);\n" + c.head)
		for i := 0; b.Len() < size; i++ {
			fmt.Fprintf(&b, c.row, i)
		}
		b.WriteString(c.tail)
		start := time.Now()
		r, err := file(nil, "dump.sql", b.String())
		if took := time.Since(start); err != nil || took > bound || len(r.Nodes) != 2 {
			t.Errorf("%s: %v, %s, %d nodes", name, err, took, len(r.Nodes))
		} else {
			t.Logf("%s: %d bytes in %s", name, b.Len(), took)
		}
	}
	// Each query in the nesting reaches to the end of the file, and none is
	// small enough for the grammar until the last 100 kB.
	start := time.Now()
	if _, err := File("nest.sql", strings.Repeat("SELECT 1 FROM t WHERE i IN (", size/28)); err != nil || time.Since(start) > 3*bound {
		t.Errorf("nested: %v, %s", err, time.Since(start))
	}
	t.Logf("nested: %s", time.Since(start))
	if got := parseBudget(size); got > 500_000 {
		t.Errorf("a file of %d bytes may hand the grammar %d", size, got)
	}
}
