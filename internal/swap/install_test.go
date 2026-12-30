package swap

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDevDirFollowsHostStateDir(t *testing.T) {
	state := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("LOCALAPPDATA", state)
	} else {
		t.Setenv("LOCALAPPDATA", "")
		t.Setenv("XDG_STATE_HOME", state)
	}
	root := filepath.Join(t.TempDir(), "compat-version-breadth")
	want := filepath.Join(state, "loomux", "dev", "compat-version-breadth")
	if got := DevDir(root); got != want {
		t.Fatalf("DevDir = %q; want %q", got, want)
	}
}

func TestInstallReportsACopyItCannotWrite(t *testing.T) {
	old := create
	t.Cleanup(func() { create = old })
	readOnly := filepath.Join(t.TempDir(), "ro")
	write(t, readOnly, "")
	create = func(string) (*os.File, error) { return os.Open(readOnly) }
	src := filepath.Join(t.TempDir(), "loomux.exe")
	write(t, src, "x")
	if err := Install(src, t.TempDir()); err == nil {
		t.Fatal("a copy that cannot be written must fail")
	}
}

func TestInstallCopiesAndKeepsTheSource(t *testing.T) {
	src := filepath.Join(t.TempDir(), "loomux.exe")
	write(t, src, "build")
	dir := filepath.Join(t.TempDir(), "dev", "loomux")
	if err := Install(src, dir); err != nil {
		t.Fatal(err)
	}
	if read(t, src) != "build" || read(t, filepath.Join(dir, "loomux.exe")) != "build" {
		t.Fatal("the source must stay and the copy must be in place")
	}
}

// The checkout's hooks run the copy, so it has to carry an executable bit
// wherever the file system has one.
func TestInstallLeavesAnExecutableCopy(t *testing.T) {
	src := filepath.Join(t.TempDir(), "loomux.exe")
	write(t, src, "build")
	dir := t.TempDir()
	if err := Install(src, dir); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(filepath.Join(dir, "loomux.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("the copy is %v, not executable", info.Mode())
	}
}

func TestInstallRotatesThePreviousBinary(t *testing.T) {
	src := filepath.Join(t.TempDir(), "loomux.exe")
	write(t, src, "new")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "loomux.exe"), "old")
	if err := Install(src, dir); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(dir, "loomux.exe")) != "new" || read(t, filepath.Join(dir, "loomux.old.exe")) != "old" {
		t.Fatal("the previous binary must be kept aside")
	}
}

func TestInstallReportsAMissingSource(t *testing.T) {
	src := filepath.Join(t.TempDir(), "missing.exe")
	if err := Install(src, t.TempDir()); err == nil || !strings.Contains(err.Error(), src) {
		t.Fatalf("err %v must name %s", err, src)
	}
}

func TestInstallReportsADirItCannotMake(t *testing.T) {
	src := filepath.Join(t.TempDir(), "loomux.exe")
	write(t, src, "x")
	blocker := filepath.Join(t.TempDir(), "file")
	write(t, blocker, "")
	if err := Install(src, filepath.Join(blocker, "dev")); err == nil {
		t.Fatal("a dir under a file cannot be made")
	}
}

func TestInstallReportsACopyItCannotCreate(t *testing.T) {
	old := create
	t.Cleanup(func() { create = old })
	create = func(string) (*os.File, error) { return nil, errors.New("refused") }
	src := filepath.Join(t.TempDir(), "loomux.exe")
	write(t, src, "x")
	dir := t.TempDir()
	if err := Install(src, dir); err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("err %v must name %s", err, dir)
	}
}

func TestBinaryNamesTheCanonicalAndTheCheckoutCopy(t *testing.T) {
	state := t.TempDir()
	t.Setenv("LOCALAPPDATA", state)
	t.Setenv("XDG_STATE_HOME", state)
	root := filepath.Join(t.TempDir(), "demo")
	if got, want := Binary(root, false), filepath.Join(state, "loomux", "bin", "loomux.exe"); got != want {
		t.Fatalf("canonical = %q; want %q", got, want)
	}
	if got, want := Binary(root, true), filepath.Join(DevDir(root), "loomux.exe"); got != want {
		t.Fatalf("checkout = %q; want %q", got, want)
	}
}
