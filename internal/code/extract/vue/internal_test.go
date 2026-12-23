package vue

import (
	"errors"
	"strings"
	"testing"

	vuegrammar "github.com/odvcencio/gotreesitter/grammars/vue"

	"github.com/xidus90/loomux/internal/code/extract"
	"github.com/xidus90/loomux/internal/code/extract/embed"
)

func TestFileReportsAParseFailure(t *testing.T) {
	// The grammar builds a tree from any input; only a missing grammar makes
	// the parse itself fail.
	_, err := file(nil, "p.vue", "<template></template>\n", embed.Read)
	if err == nil || !strings.Contains(err.Error(), "parse p.vue") {
		t.Errorf("file(nil grammar) = %v, want an error naming the file", err)
	}
}

func TestFileReportsAFailingPart(t *testing.T) {
	// The extractors of the parts read with a fixed grammar and never fail;
	// a reader that does fails the component.
	failing := func(string, string, string) (extract.Result, error) { return extract.Result{}, errors.New("broken") }
	_, err := file(vuegrammar.Language(), "p.vue", "<script>x</script>\n", failing)
	if err == nil || err.Error() != "broken" {
		t.Errorf("file = %v, want the part's error", err)
	}
}
