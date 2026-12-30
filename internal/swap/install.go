package swap

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/xidus90/loomux/internal/config"
)

// create makes the file the copy is written to, executable where the file
// system has the bit. It is a variable so that a test can refuse the copy the
// way a Low-integrity process is refused outside its folder.
var create = func(name string) (*os.File, error) {
	return os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o755)
}

// Binary is the file a host entry runs: the checkout's copy under DevDir, or
// the installed one under the host state directory. It lives here, and not in
// setup, so that the per-edit path can name the file without the installer.
func Binary(root string, checkout bool) string {
	if checkout {
		return filepath.Join(DevDir(root), "loomux.exe")
	}
	return filepath.Join(config.HostStateDir(), "bin", "loomux.exe")
}

// DevDir is where the hooks of the checkout at root find its pilot binary:
// one folder per checkout under the host state directory, named after the
// checkout's folder.
func DevDir(root string) string {
	abs, _ := filepath.Abs(root)
	return filepath.Join(config.HostStateDir(), "dev", filepath.Base(abs))
}

// Install copies src into dir as a new file and swaps it in there. A copy and
// not a rename: a moved file keeps the integrity label of the folder it came
// from, a created one takes that of dir.
func Install(src, dir string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("reading %s: %w", src, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	next := filepath.Join(dir, "loomux.new.exe")
	f, err := create(next)
	if err != nil {
		return fmt.Errorf("copying to %s: %w", dir, err)
	}
	_, werr := f.Write(data)
	if err := errors.Join(werr, f.Close()); err != nil {
		return fmt.Errorf("copying to %s: %w", dir, err)
	}
	return Swap(dir)
}
