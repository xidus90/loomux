//go:build !windows

package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// The half of the resolver that stands where `golang.org/x/sys/windows`
// cannot build. The barrier is written for Windows -- the registration it
// reads, the spellings it closes and the two holes this file's Windows
// twin exists to shut are all Windows ones -- but a build that fails on a
// runner is a barrier nobody can ship, so the package compiles here too.
//
// The tests of this file (path_other_test.go and the guard tests that reach
// it) run on Linux in the CI gate. Coverage is measured on Windows only,
// where this file is not compiled, so the 100 % rule never sees it; the
// Windows arms it stands in for have no 8.3 alias or junction to test here.

// finalName is `_getfinalpathname`'s posix counterpart. `EvalSymlinks`
// answers exactly what is wanted here: an existing path with every
// symlink on it followed, and an error where the path is not there --
// which is the signal `finalPath` reads to shorten and ask again.
func finalName(path string) (string, error) {
	return filepath.EvalSymlinks(path)
}

// stopsResolving lets the walk shorten the path on any failure at all,
// which is the reading the Windows side reaches through a list of error
// numbers. There is no equivalent list here: `EvalSymlinks` folds every
// cause into one error, and the case the list exists to keep apart -- a
// cycle -- is caught by `readlinkDeep` on this platform as on the other.
func stopsResolving(error) bool { return true }

// linkCount is `st_nlink` of the file at path, and one for anything that is
// no regular file: every directory here has a link per subdirectory.
func linkCount(path string) (uint32, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() {
		return 1, nil
	}
	return uint32(stat.Nlink), nil
}

// cannotCount says whether a failed linkCount is a reason to refuse. Only a
// path that is not there yet, or runs through a file, is none: a write
// creates it. Any other failure -- a name the system rejects, a denied
// directory -- leaves the count unknown, and an unknown count is refused
// here as on Windows (stopsResolving lets the walk shorten on those too,
// which a count cannot).
func cannotCount(err error) bool {
	return !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR)
}

// fileOwner is the user id that owns a file, and whether the system said.
func fileOwner(info os.FileInfo) (int, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(stat.Uid), true
}
