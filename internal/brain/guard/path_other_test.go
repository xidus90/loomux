//go:build !windows

package guard

import (
	"path/filepath"
	"testing"
)

// absentVolume stands in for a root no file system carries. There are no drive
// letters to be taken here, so a name below a fresh temporary directory does:
// that name and everything under it is absent, and no component of it is a
// symlink the way /proc/self is. The temporary directory itself exists, and a
// host that reaches it through a symlink (macOS /var) would resolve it.
func absentVolume(t *testing.T) string { return filepath.Join(t.TempDir(), "no-such-root") }

// A path that runs through a regular file fails with ENOTDIR, which is no
// unknown count: a write would create nothing there, and nothing is refused.
func TestHardLinkedIsSilentBelowARegularFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plain")
	write(t, file, "x")
	if reason := HardLinked(filepath.Join(file, "x.md")); reason != "" {
		t.Fatalf("HardLinked below a file = %q, want none", reason)
	}
}
