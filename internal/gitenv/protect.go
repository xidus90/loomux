package gitenv

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// A repository's own configuration names programs git starts while it only
// reads, and an unpacked archive brings that file along. always is what every
// git call of ours turns off, as key and value in turn.
//
// core.fsmonitor is empty and not "false": git before 2.36 takes any value for
// a program's name. git's built-in daemon goes with it, because telling the
// two apart would cost a git call before every git call.
var always = []string{
	"core.fsmonitor", "",
	// Every git log would start gpg.program.
	"log.showSignature", "false",
}

// noHooks turns the repository's hooks off, those of core.hooksPath and
// .git/hooks and, since git 2.54, those the configuration defines. Not in
// always: it also changes what rev-parse --git-path hooks answers.
var noHooks = []string{
	"core.hooksPath", os.DevNull,
	"hook.post-index-change.enabled", "false",
}

// Environ is the environment of a git call: Clean over this process's own
// environment, and the programs of always off.
func Environ() []string { return protected(always) }

// WithoutHooks is Environ for a call that writes an index nobody else reads,
// so the repository's hooks have no part in it. Content filters stay on.
func WithoutHooks() []string { return protected(slices.Concat(always, noHooks)) }

func protected(pairs []string) []string {
	// No transport at all: a missing object of a partial clone would be
	// fetched through a program the repository names. GIT_NO_LAZY_FETCH says
	// the same, but git 2.31 does not know it.
	env := append(Clean(os.Environ()), "GIT_ALLOW_PROTOCOL=")
	// What git -c exports, and not GIT_CONFIG_COUNT: git 2.31 takes that one
	// away from the git it starts in a submodule.
	var parameters []string
	for i := 0; i < len(pairs); i += 2 {
		parameters = append(parameters, quote(pairs[i])+"="+quote(pairs[i+1]))
	}
	return append(env, "GIT_CONFIG_PARAMETERS="+strings.Join(parameters, " "))
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// maxParameters bounds GIT_CONFIG_PARAMETERS. Git for Windows reads a value of
// more than 32767 UTF-16 units as no value at all, without a word, and every
// override with it; the rest is room for what git -c adds.
const maxParameters = 30000

// ForCompare is Environ for a git call that compares the working tree in dir
// with the index or a commit, as status and diff do. Such a call runs the
// content filters and the post-index-change hook, so the hooks are off and so
// is every filter the repository defines; one the user defines globally keeps
// the user's commands, save a clean command whose name the repository gives a
// process, which git offers no way to unset. What cannot be switched off is an
// error, and then nothing may be compared. Never for a call that writes
// objects or the working tree: without its filter git-crypt would store plain
// text.
//
// note is for the reader of the comparison and empty unless a filter is off:
// git then compares the raw file, so one it has to read again shows as changed.
func ForCompare(dir string) (env []string, note string, err error) {
	f := filters{own: map[string]bool{}, user: map[string]string{}, seen: map[string]bool{}}
	if err := f.read(dir); err != nil {
		return nil, "", err
	}
	pairs := slices.Concat(always, noHooks)
	var raw []string
	for _, name := range slices.Sorted(maps.Keys(f.own)) {
		if f.user["filter."+name+".process"] == "" && (f.own[name] || f.user["filter."+name+".clean"] == "") {
			raw = append(raw, name)
		}
		// required goes too: git fails on a required filter without a command.
		for _, off := range [][2]string{{"clean", ""}, {"process", ""}, {"required", "false"}} {
			key := "filter." + name + "." + off[0]
			value, ok := f.user[key]
			if !ok && off[0] == "process" && !f.own[name] {
				continue // even an empty process keeps git from a clean command
			}
			if !ok {
				value = off[1]
			}
			pairs = append(pairs, key, value)
		}
	}
	env = protected(pairs)
	switch parameters := env[len(env)-1]; {
	case len(parameters) > maxParameters:
		return nil, "", fmt.Errorf("the repository at %s defines too many filters to switch off (%d)", dir, len(f.own))
	case !utf8.ValidString(parameters):
		// Windows hands the environment on as UTF-16, where the name would
		// become another one and the filter stay on.
		return nil, "", fmt.Errorf("the filter settings for the repository at %s are not UTF-8, so its filters cannot be switched off", dir)
	}
	// Keeps status, though not diff, from writing the index it refreshed.
	return append(env, "GIT_OPTIONAL_LOCKS=0"), offNote(raw), nil
}

func offNote(names []string) string {
	if len(names) == 0 {
		return ""
	}
	const shown = 3
	more := ""
	if len(names) > shown {
		more = fmt.Sprintf(" and %d more", len(names)-shown)
		names = names[:shown]
	}
	return fmt.Sprintf("the content filters %q%s come from the repository's own configuration and stayed off, so a file they cover can show as changed when it is not; "+
		"if you trust the repository, run git status once or define them in your ~/.gitconfig", names, more)
}

// filters are the filters a repository defines itself, each with whether it
// sets a process, the filter settings the user has, and the directories read.
type filters struct {
	own  map[string]bool
	user map[string]string
	seen map[string]bool
}

// read collects the filters of the repository at dir and of the repositories
// nested in it: git asks a submodule for its state with a git of its own,
// which reads that repository's configuration and inherits our overrides.
func (f filters) read(dir string, env ...string) error {
	if f.seen[dir] {
		return fmt.Errorf("the submodule at %s leads back to a repository around it, and git would follow it without end", dir)
	}
	f.seen[dir] = true
	list, err := output(dir, env, "config", "--list", "--show-scope", "-z")
	if err != nil {
		return err
	}
	fields := strings.Split(list, "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		key, value, given := strings.Cut(fields[i+1], "\n")
		if !given {
			value = "true" // a key alone is git's true
		}
		// git-lfs, which the user or the system does define, reads this file
		// too and starts these. Left empty, they make it fail instead.
		if user := fields[i] == "system" || fields[i] == "global"; !user && strings.HasPrefix(strings.ToLower(key), "lfs.extension.") {
			return fmt.Errorf("the repository at %s sets %s, a program git-lfs would start and loomux cannot switch off", dir, key)
		}
		rest, isFilter := strings.CutPrefix(key, "filter.")
		dot := strings.LastIndex(rest, ".")
		if !isFilter || dot < 0 {
			continue
		}
		if scope := fields[i]; scope == "system" || scope == "global" {
			f.user[key] = value
		} else {
			name := rest[:dot]
			f.own[name] = f.own[name] || rest[dot+1:] == "process"
		}
	}
	nested, err := gitlinks(dir, env)
	for _, sub := range nested {
		// GIT_DIR as git sets it for its own call there. What git refuses to
		// open here it refuses there, and then no filter of it runs.
		var exit *exec.ExitError
		if err := f.read(sub, "GIT_DIR=.git"); err != nil && !errors.As(err, &exit) {
			return err
		}
	}
	return err
}

// gitlinks are the checked-out submodules in the index of the repository at
// dir, whether .gitmodules names them or not.
func gitlinks(dir string, env []string) ([]string, error) {
	index, err := output(dir, env, "ls-files", "-z", "--stage", "--full-name", "--", ":/")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range strings.Split(index, "\x00") {
		if meta, path, _ := strings.Cut(entry, "\t"); strings.HasPrefix(meta, "160000 ") {
			paths = append(paths, path)
		}
	}
	if len(paths) == 0 {
		return nil, nil
	}
	// core.worktree can put the working tree somewhere other than dir.
	top, err := output(dir, env, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, path := range paths {
		sub := filepath.Join(strings.TrimRight(top, "\r\n"), filepath.FromSlash(path))
		if _, err := os.Stat(filepath.Join(sub, ".git")); err == nil {
			dirs = append(dirs, sub)
		}
	}
	return dirs, nil
}

var startGit = (*exec.Cmd).Output // seam: only a system out of processes fails to start git

func output(dir string, env []string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(Environ(), env...)
	out, err := startGit(cmd)
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		err = fmt.Errorf("git %s in %s: %w: %s", args[0], dir, err, strings.TrimSpace(string(exit.Stderr)))
	}
	return string(out), err
}
