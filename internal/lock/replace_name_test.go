package lock_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/lock"
)

// A name of the longest length a file system takes still has a temporary
// beside it: the temporary's own name must fit as well.
func TestReplaceTextTakesTheLongestFileName(t *testing.T) {
	path := filepath.Join(t.TempDir(), strings.Repeat("a", 255))
	if err := lock.ReplaceText(path, "text"); err != nil {
		t.Fatalf("ReplaceText: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "text" {
		t.Fatalf("%q, %v", got, err)
	}
}
