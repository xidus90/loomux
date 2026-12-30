package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// The scratchpad of a Claude Code session is the third place outside the
// registered trees the barrier leaves open (loomux spec, parity list of stage
// 1a). Claude Code hands every session a directory
// <temp>/claude/<project>/<session>/scratchpad for its throwaway files, on
// Linux <temp>/claude-<uid>/...; the barrier refused it on 2026-09-14 and the
// session had nowhere else to put them.

var tempDir = os.TempDir

// scratchpadRoots is scratchpadBases for this process: the platform it runs
// on, its temp directory and its user.
func scratchpadRoots() []string {
	return scratchpadBases(runtime.GOOS, tempDir(), os.Getuid())
}

// owner is fileOwner, a variable so that a test can name the owner of a
// folder it made itself.
var owner = fileOwner

// scratchpadBases resolves <temp>/claude and, off Windows, <temp>/claude-<uid>
// of the user running the barrier -- never another user's folder. A base that
// does not resolve is left out, and a temp that is not absolute yields none.
// Off Windows a base that exists must be a real directory of that user: the
// temp directory is writable by everyone, and another user could have made the
// name first, as a link to a tree of theirs or as a folder of their own.
// Like the memory bases they may only ever open.
func scratchpadBases(goos, temp string, uid int) []string {
	if !filepath.IsAbs(temp) {
		return nil
	}
	names := []string{"claude"}
	if goos != "windows" {
		names = append(names, "claude-"+strconv.Itoa(uid))
	}
	var bases []string
	for _, name := range names {
		path := filepath.Join(temp, name)
		if goos != "windows" && !ownDirectoryOrAbsent(path, uid) {
			continue
		}
		if resolved, err := ResolvePath(path); err == nil {
			bases = append(bases, resolved)
		}
	}
	return bases
}

// ownDirectoryOrAbsent says whether path is not there yet, which a write
// creates as the user, or is a directory of uid itself, not a link to one.
func ownDirectoryOrAbsent(path string, uid int) bool {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	if err != nil || !info.IsDir() {
		return false
	}
	got, known := owner(info)
	return known && got == uid
}

// scratchpadTrees spells the bases as the trees a refusal names.
func scratchpadTrees(bases []string) string {
	trees := make([]string, len(bases))
	for i, base := range bases {
		trees[i] = filepath.Join(base, "*", "*", "scratchpad")
	}
	return strings.Join(trees, ", ")
}

// isScratchpad reports whether a resolved target lies below
// <base>/<project>/<session>/scratchpad/ of any base, counted in components.
func isScratchpad(resolved string, bases []string) bool {
	for _, base := range bases {
		rest, ok := below(spelled(resolved), base)
		if ok && len(rest) >= 4 && rest[2] == "scratchpad" {
			return true
		}
	}
	return false
}
