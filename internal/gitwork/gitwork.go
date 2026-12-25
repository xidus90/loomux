// Package gitwork answers what git knows about a working tree.
//
// Its own package because more than one hook asks: session-start records the
// commit a session begins on, the stop gate measures the content tree against
// it, and the subagent hooks compare the local branches, the remote's refs and
// the log of what was added.
package gitwork

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/xidus90/loomux/internal/child"
	"github.com/xidus90/loomux/internal/gitenv"
)

// ErrIgnoredRoot marks the refusal of a root git ignores. Such a directory is
// inside a repository, so rev-parse answers about it readily -- with the
// surrounding repository's HEAD, which is the wrong tree to measure against.
var ErrIgnoredRoot = errors.New("git ignores this root, so it can never report a change there")

// InProgress are the files and directories git keeps in a worktree's own git
// directory while an operation that fills the index with another commit's
// changes waits for the user, each with the note the graph probes give. A
// rebase comes before a cherry-pick: it replays commits by picking them.
var InProgress = []struct{ Path, Note string }{
	{"MERGE_HEAD", "a merge is in progress"},
	{"rebase-merge", "a rebase is in progress"},
	{"rebase-apply", "a rebase is in progress"},
	{"CHERRY_PICK_HEAD", "a cherry-pick is in progress"},
	{"REVERT_HEAD", "a revert is in progress"},
}

// HeadCommit is worktree.py's `head_commit`: the commit a run starts on, as
// git spells it.
//
// `rev-parse HEAD` and not `--short`: the answer travels in a run marker and
// is read back rounds later, and an abbreviated SHA is only unique for as long
// as the repository stays the size it was.
//
// Three ways of having no answer, all of them errors: no repository, a
// repository without a commit -- `git init` leaves HEAD naming a branch that
// does not exist yet -- and a root git ignores. The last one is why the ignore
// check is asked here at all: such a directory *is* inside a repository, so
// rev-parse answers readily with the surrounding repository's HEAD, and
// measuring against that is worse than not measuring, because every file of
// the parked copy then reads as somebody's change.
func HeadCommit(root string) (string, error) {
	if ignored(root) {
		return "", fmt.Errorf("%s: %w -- run loomux in a working tree of its own", root, ErrIgnoredRoot)
	}
	out, err := git(root, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// TopLevel is the top directory of the working tree dir lies in, as git
// spells it: forward slashes on every platform.
func TopLevel(dir string) (string, error) {
	out, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Prefix is where dir lies below TopLevel, as git spells it: forward
// slashes, a trailing one, and "" at the top. git names it by the real
// directory, so a path reached through a junction or a link is no detour.
func Prefix(dir string) (string, error) {
	out, err := git(dir, "rev-parse", "--show-prefix")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// ignored is worktree.py's `_refuse_if_ignored`, and it reads the outcome of
// the call itself rather than going through `git` below: `check-ignore` exits 1
// for a path it does not ignore, which is the ordinary case and no failure at
// all.
//
// So only exit 0 means "ignored", and everything else -- exit 1, git's exit
// 128 outside a repository, and a spawn that never reached an exit code
// because the directory is not there -- is read as "not ignored" on purpose.
// The call that follows refuses a directory git cannot answer about anyway,
// and turning any of those into a second way of failing here would only make
// that refusal less clear. Python arrives at the same three answers by two
// routes: `_run` raises for the failed spawn, and `_refuse_if_ignored` then
// compares the return code against 0.
func ignored(root string) bool {
	command := exec.Command("git", "check-ignore", "-q", ".")
	command.Dir = root
	command.Env = gitenv.Environ()
	return command.Run() == nil
}

// IgnoredPath says whether git ignores rel in root. Only exit 0 of
// check-ignore means ignored, as for ignored above: exit 1 is a path git does
// not ignore -- a file it already holds among them, whatever .gitignore says
// -- and everything else (no repository, no git) is no answer, read as not
// ignored. The caller warns about a file that reaches no commit, and a wrong
// warning is worse than none.
func IgnoredPath(root, rel string) bool {
	command := exec.Command("git", "check-ignore", "-q", "--", rel)
	command.Dir = root
	command.Env = gitenv.Environ()
	return command.Run() == nil
}

// HooksDir is the directory git runs root's hooks from, absolute:
// core.hooksPath where it is set, expanded as git expands it, and git's own
// hook directory otherwise.
func HooksDir(root string) (string, error) {
	out, err := git(root, "rev-parse", "--path-format=absolute", "--git-path", "hooks")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func git(root string, arguments ...string) (string, error) {
	return gitWith(root, nil, arguments...)
}

// gitWith is git with extra KEY=VALUE entries appended behind the strip. The
// order is the point: a later entry wins in exec, and GIT_INDEX_FILE stands in
// gitenv.Location, so a caller that set it in its own environment would have
// it taken away again. Handing it in as a parameter is the only way to point
// git at an index of our choosing.
func gitWith(root string, extra []string, arguments ...string) (string, error) {
	command := exec.Command("git", arguments...)
	command.Dir = root
	// See gitenv: GIT_DIR and its relatives outrank command.Dir, so without
	// the strip this would answer about whatever GIT_DIR names instead of the
	// tree the caller asked about.
	command.Env = append(gitenv.Environ(), extra...)
	// The two streams kept apart, as worktree.py's `_run` keeps them: the
	// answer is stdout alone, because git writes a warning -- an ambiguous
	// refname, a safe.directory note -- to stderr on a call that succeeds, and
	// folded into the answer such a line would travel on as part of the SHA.
	var stderr bytes.Buffer
	command.Stderr = &stderr
	out, err := command.Output()
	if err != nil {
		// Two kinds of failure end up here and they do not carry the same
		// information. git ran and refused: its own words are on stderr, and
		// they are the only account of why -- "not a git repository",
		// "ambiguous argument 'HEAD'". git never ran: the spawn itself failed,
		// stderr is empty, and everything there is to say arrives through
		// `err` -- the OS's chdir error for a directory that is not there,
		// which the suite pins in TestHeadCommitOfADirectoryThatIsNotThere.
		//
		// So stderr is appended only when there is stderr. Unconditionally the
		// message would end in a dangling ": " for every spawn failure, which
		// reads as a truncated error rather than as a complete one.
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			detail = ": " + detail
		}
		return "", fmt.Errorf("cannot inspect the working tree in %s: git %s: %v%s",
			root, strings.Join(arguments, " "), err, detail)
	}
	return string(out), nil
}

// EmptyTree is the tree of a commit that holds nothing; git knows it by this
// name in every repository, with or without a commit.
const EmptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// ErrNotRepository marks a root no working tree of git covers.
var ErrNotRepository = errors.New("not a git working tree")

// Head is the commit HEAD names, and "" without an error only when the
// repository has no commit yet: that is a state to measure from, the empty
// tree, and not a failure. A HEAD that names no commit the repository holds
// (a missing object, a blob, a branch ref git cannot read) is an error, so
// the empty tree never stands in for a state that has a history.
func Head(root string) (string, error) {
	if ignored(root) {
		return "", fmt.Errorf("%s: %w", root, ErrIgnoredRoot)
	}
	if _, err := git(root, "rev-parse", "--is-inside-work-tree"); err != nil {
		return "", fmt.Errorf("%s: %w", root, ErrNotRepository)
	}
	// --verify -q exits 1 without a word for a HEAD that names no commit,
	// whether it is unborn or broken, so the failure is told apart: without
	// the peel HEAD still resolves when it names an object that is no
	// commit, and symbolic-ref succeeds for a branch that does not exist yet
	// and fails for one whose ref git cannot read.
	out, err := git(root, "rev-parse", "-q", "--verify", "HEAD^{commit}")
	if err == nil {
		return strings.TrimSpace(out), nil
	}
	if named, err := git(root, "rev-parse", "-q", "--verify", "HEAD"); err == nil {
		return "", fmt.Errorf("%s: HEAD names %s, which is no commit this repository holds", root, strings.TrimSpace(named))
	}
	if _, err := git(root, "symbolic-ref", "-q", "HEAD"); err != nil {
		return "", err
	}
	return "", nil
}

// TreeOf is the tree a commit holds.
func TreeOf(root, commit string) (string, error) {
	out, err := git(root, "rev-parse", commit+"^{tree}")
	return strings.TrimSpace(out), err
}

// ContentTree is the tree the working tree would be if everything git does
// not ignore were committed now, loomux's own state left out.
//
// Written through a copy of the index, so the real one never changes: a
// copy and not an empty index, because git only re-hashes a file whose stat
// changed against the index it is given. Measured on 2026-09-19 on 7,322
// files from a shell, each step its own process: 224-245 ms (the design
// spec's cost table). BenchmarkContentTree measures the same four steps
// in-process and reads 107-115 ms over 7,341 files, the shell sequence
// repeated on 2026-09-20 reads 137-150 ms; the rest of the gap is
// unaccounted for. The same content is the same SHA whatever HEAD and the
// base are, which is what lets the stop gate remember a green tree.
func ContentTree(root, scratch string) (string, error) {
	out, err := git(root, "rev-parse", "--git-path", "index")
	if err != nil {
		return "", err
	}
	real := strings.TrimSpace(out)
	if !filepath.IsAbs(real) {
		real = filepath.Join(root, real)
	}
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		return "", err
	}
	// A directory of the call's own, not a name from the process ID: two
	// calls in one process, or a copy a killed one left, would share it, and
	// git's lock beside the copy would turn one of them away. Git also
	// refuses an index file that exists but is empty, so the copy itself is
	// made inside the directory, never handed over as a created file.
	dir, err := mkdirTemp(scratch, "loomux-tree-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	return writeContentTree(root, real, filepath.Join(dir, "index"))
}

// mkdirTemp is the seam a test uses to make the private directory fail.
var mkdirTemp = os.MkdirTemp

// KeptIndexPrefix begins the name of every kept copy of the index; the
// process that made one follows it.
const KeptIndexPrefix = "loomux-stop-index-"

// KeptContentTree is ContentTree with its copy of the index kept inside the
// git directory, the only place a graph lane accepts an inherited index
// from. The caller removes index. The real index is the git directory's own:
// git strips the GIT_INDEX_FILE that could name another.
func KeptContentTree(root string) (tree, index string, err error) {
	out, err := git(root, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", "", err
	}
	dir := strings.TrimSpace(out)
	dropGoneCopies(dir)
	index = filepath.Join(dir, KeptIndexPrefix+strconv.Itoa(os.Getpid()))
	tree, err = writeContentTree(root, filepath.Join(dir, "index"), index)
	if err != nil {
		os.Remove(index)
		return "", "", err
	}
	return tree, index, nil
}

// dropGoneCopies removes the copies in dir whose process is gone: one killed
// during its chain runs no defer, and its copy would stay for good. A copy
// whose name carries no number is not one of ours to judge. Read, not
// globbed: a bracket in the repository's path would make it a pattern.
func dropGoneCopies(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		pid, err := strconv.Atoi(strings.TrimPrefix(e.Name(), KeptIndexPrefix))
		if strings.HasPrefix(e.Name(), KeptIndexPrefix) && err == nil && !child.Alive(pid) {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// writeContentTree copies the index at real to index and writes the content
// tree through that copy. Removing the copy is the caller's.
func writeContentTree(root, real, index string) (string, error) {
	data, err := os.ReadFile(real)
	switch {
	case err == nil:
		if err := os.WriteFile(index, data, 0o644); err != nil {
			return "", err
		}
		// The copy keeps the real index's mtime: git hashes a racy entry --
		// a file whose stat matches but which changed within the index's
		// own timestamp -- only when the index is no newer than the file.
		// A copy stamped now would call a same-size edit unchanged.
		keepMtime(real, index)
	case errors.Is(err, fs.ErrNotExist):
		// A repository without a commit may have no index yet; git makes one
		// where GIT_INDEX_FILE points.
	default:
		return "", err
	}
	// The filters stay on: these calls write objects.
	env := append(gitenv.WithoutHooks(), "GIT_INDEX_FILE="+index)
	// Two calls, one arm: everything the working tree holds goes in, and
	// loomux's own state comes back out. --ignore-unmatch, because a
	// repository that has never carried that directory is the ordinary case.
	for _, stage := range [][]string{
		{"add", "-A"},
		{"rm", "-r", "-q", "--cached", "--ignore-unmatch", "--", ".loomux/state"},
	} {
		if _, err := gitWith(root, env, stage...); err != nil {
			return "", err
		}
	}
	tree, err := gitWith(root, env, "write-tree")
	return strings.TrimSpace(tree), err
}

// LocalBranches maps every local branch, by its full ref, to its commit, and
// names, sorted, the branches checked out in a worktree other than root's.
//
// Local branches are shared by every worktree of a repository, so a session
// working in another one moves branches root sees as well. Which worktree a
// branch is checked out in is git's word (`%(worktreepath)`), compared against
// git's word for root's worktree (`rev-parse --show-toplevel`) rather than
// against root as the caller spelled it.
func LocalBranches(root string) (heads map[string]string, elsewhere []string, err error) {
	out, err := git(root, "for-each-ref", "--format=%(objectname)%09%(refname)%09%(worktreepath)", "refs/heads")
	if err != nil {
		return nil, nil, err
	}
	// A bare repository has branches and no worktree to call its own.
	top, err := git(root, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, nil, err
	}
	top = strings.TrimSpace(top)
	heads = map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		// SplitN and not Fields: a branch checked out nowhere has an empty
		// third field, and a path may hold spaces.
		fields := strings.SplitN(strings.TrimRight(line, "\r"), "\t", 3)
		if len(fields) != 3 {
			continue
		}
		heads[fields[1]] = fields[0]
		if fields[2] != "" && !samePath(runtime.GOOS, fields[2], top) {
			elsewhere = append(elsewhere, fields[1])
		}
	}
	slices.Sort(elsewhere)
	return heads, elsewhere, nil
}

// samePath compares two paths git spelled, as the file system of goos does:
// Windows paths differ in slashes and in case without naming another
// directory. filepath.Clean folds the separators the running system's way;
// goos decides only the case.
func samePath(goos, a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if goos == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// LogOneline is `git log --oneline from..to`, one line per commit.
func LogOneline(root, from, to string) ([]string, error) {
	out, err := git(root, "log", "--oneline", from+".."+to)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimRight(line, "\r"); line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

// parseRefs reads `<sha>\t<ref>` lines, the form of ls-remote and of the
// for-each-ref format above.
func parseRefs(out string) map[string]string {
	refs := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		sha, ref, ok := strings.Cut(strings.TrimRight(line, "\r"), "\t")
		if ok {
			refs[ref] = sha
		}
	}
	return refs
}

// keepMtime gives dst the modification time src has. A failure is not
// reported: the copy then carries the time it was written, which is what it
// had before -- blind to a racy edit, and to nothing else.
//
//coverage:exempt src was read a moment ago and dst was just written; neither the stat nor the chtimes can be made to fail from outside
func keepMtime(src, dst string) {
	if info, err := os.Stat(src); err == nil {
		_ = os.Chtimes(dst, info.ModTime(), info.ModTime())
	}
}

// ChangedFiles is worktree.py's changed_files: every path git reports as
// changed, added or untracked below root, spelled relative to root with
// forward slashes, as git spells them on every platform.
//
// `status` and not `diff`, because an untracked file is invisible to diff.
// `-z`, because a non-ASCII path comes back quoted otherwise, and `-uall`,
// because the default collapses an untracked directory into one entry that is
// no file's path. git answers relative to the repository root whatever the
// working directory, so root's prefix is cut off and anything outside root is
// dropped: it is not this project's change.
//
// The prefix is asked before the status, unlike worktree.py, which spares that
// process when nothing changed. The order gives every failure a test: outside a
// repository the prefix fails, with a damaged index only the status does.
func ChangedFiles(root string) ([]string, error) {
	if ignored(root) {
		return nil, fmt.Errorf("%s: %w -- run loomux in a working tree of its own", root, ErrIgnoredRoot)
	}
	prefix, err := git(root, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, err
	}
	env, _, err := gitenv.ForCompare(root)
	if err != nil {
		return nil, err
	}
	status, err := gitWith(root, env, "status", "--porcelain", "-z", "-uall")
	if err != nil {
		return nil, err
	}
	// Only the line ending is cut: a directory whose name begins with a space
	// keeps that space in git's prefix, and a prefix trimmed of it matches no
	// path.
	prefix = strings.TrimRight(prefix, "\r\n")
	var paths []string
	for _, path := range parseStatus(status) {
		if relative, below := strings.CutPrefix(path, prefix); below {
			paths = append(paths, relative)
		}
	}
	return paths, nil
}

// parseStatus reads the paths out of a `--porcelain -z` answer, field by field.
//
// Most fields are "XY path". A rename or a copy is two fields, and only the
// first carries the three-character prefix; cutting it off the second too
// would turn "tests/test_cli.py" into "ts/test_cli.py", and a path shorter than
// three bytes would not survive the cut at all.
//
// Either status column can mark one. X speaks for the index, where a staged
// rename reads "R  new". Y speaks for the worktree, where a new path that is
// only intent-to-add (`git add -N`) beside its vanished original reads " R new"
// -- measured on 2026-09-11 with git 2.54. worktree.py asks X alone.
func parseStatus(output string) []string {
	var fields []string
	for _, field := range strings.Split(output, "\x00") {
		if field != "" {
			fields = append(fields, field)
		}
	}
	var paths []string
	for index := 0; index < len(fields); index++ {
		field := fields[index]
		paths = append(paths, field[3:])
		if strings.ContainsAny(field[:2], "RC") && index+1 < len(fields) {
			index++
			paths = append(paths, fields[index])
		}
	}
	return paths
}
