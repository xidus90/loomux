package svelte

import (
	"errors"
	"strings"
	"testing"

	sveltegrammar "github.com/odvcencio/gotreesitter/grammars/svelte"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/embed"
)

func TestFileReportsAParseFailure(t *testing.T) {
	// The grammar builds a tree from any input; only a missing grammar makes
	// the parse itself fail.
	_, err := file(nil, "C.svelte", "<p></p>\n", embed.Read)
	if err == nil || !strings.Contains(err.Error(), "parse C.svelte") {
		t.Errorf("file(nil grammar) = %v, want an error naming the file", err)
	}
}

// The extractors of the parts read with a fixed grammar and never fail; a
// reader that does fails the component, in a part as in the template.
func TestFileReportsAFailingReader(t *testing.T) {
	failing := func(string, string, string) (extract.Result, error) { return extract.Result{}, errors.New("broken") }
	for _, src := range []string{"<script>x</script>\n", "<p>{x}</p>\n"} {
		_, err := file(sveltegrammar.Language(), "C.svelte", src, failing)
		if err == nil || err.Error() != "broken" {
			t.Errorf("file(%q) = %v, want the reader's error", src, err)
		}
	}
}
