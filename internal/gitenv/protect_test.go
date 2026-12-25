package gitenv

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// world is a repository with one commit, whose user configuration is a file
// of the test's own, and a program that writes down every start.
type world struct {
	t                  *testing.T
	root, marks, shell string
	runs               int
}

func hostile(t *testing.T) *world {
	t.Helper()
	home := t.TempDir()
	// GIT_CONFIG_GLOBAL would be stripped by the functions under test.
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	w := &world{t: t, root: filepath.Join(home, "repo"), marks: filepath.Join(home, "marks")}
	script := filepath.ToSlash(filepath.Join(home, "mark.sh"))
	w.write(script, "#!/bin/sh\necho \"$1\" >> '"+filepath.ToSlash(w.marks)+"'\ncat\n")
	w.shell = "sh '" + script + "' "
	w.init(w.root)
	return w
}

func (w *world) init(dir string) {
	w.t.Helper()
	w.write(filepath.Join(dir, "a.txt"), "one\n")
	w.write(filepath.Join(dir, ".gitattributes"), "*.txt filter=f\n")
	w.git(dir, "init", "-q")
	w.git(dir, "add", "-A")
	w.git(dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "one")
}

func (w *world) write(path, content string) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) git(dir string, args ...string) string {
	w.t.Helper()
	out, err := w.run(nil, dir, args...)
	if err != nil {
		w.t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return out
}

func (w *world) run(env []string, dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(Clean(os.Environ()), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// started runs git under env and says which programs it started.
func (w *world) started(env []string, args ...string) string {
	w.t.Helper()
	os.Remove(w.marks)
	// A changed time on an unchanged file is what makes git refresh the index.
	w.runs++
	stamp := time.Now().Add(-time.Duration(w.runs) * time.Hour)
	if err := os.Chtimes(filepath.Join(w.root, ".gitattributes"), stamp, stamp); err != nil {
		w.t.Fatal(err)
	}
	w.run(env, w.root, args...)
	data, _ := os.ReadFile(w.marks)
	marks := strings.Fields(string(data))
	slices.Sort(marks)
	return strings.Join(slices.Compact(marks), " ")
}

func (w *world) compareEnv() []string {
	w.t.Helper()
	env, _, err := ForCompare(w.root)
	if err != nil {
		w.t.Fatal(err)
	}
	return env
}

// Every case first proves that git does start the program, so a marker that
// stays away afterwards means the protection and not a broken fixture.
func TestARepositorysProgramsStayOff(t *testing.T) {
	status := []string{"status", "--porcelain"}
	plain := func(*world) []string { return Environ() }
	quiet := func(*world) []string { return WithoutHooks() }
	compare := (*world).compareEnv
	cases := []struct {
		name string
		arm  func(*world)
		env  func(*world) []string
		args []string
	}{
		{"fsmonitor", func(w *world) { w.git(w.root, "config", "core.fsmonitor", w.shell+"x") }, plain, []string{"ls-files"}},
		{"signature", func(w *world) {
			object := w.git(w.root, "cat-file", "commit", "HEAD")
			head, body, _ := strings.Cut(object, "\n\n")
			signed := filepath.Join(filepath.Dir(w.root), "signed")
			w.write(signed, head+"\ngpgsig -----BEGIN PGP SIGNATURE-----\n \n iQ==\n -----END PGP SIGNATURE-----\n\n"+body)
			sha := strings.TrimSpace(w.git(w.root, "hash-object", "-t", "commit", "-w", signed))
			w.git(w.root, "update-ref", "HEAD", sha)
			w.git(w.root, "config", "log.showSignature", "true")
			w.git(w.root, "config", "gpg.program", filepath.ToSlash(filepath.Join(filepath.Dir(w.root), "mark.sh")))
		}, plain, []string{"log", "--oneline"}},
		{"lazy fetch", func(w *world) {
			tree := strings.TrimSpace(w.git(w.root, "rev-parse", "HEAD:a.txt"))
			for _, kv := range [][2]string{{"core.repositoryformatversion", "1"}, {"extensions.partialClone", "origin"},
				{"remote.origin.url", "."}, {"remote.origin.promisor", "true"}, {"remote.origin.uploadpack", w.shell + "x </dev/null #"}} {
				w.git(w.root, "config", kv[0], kv[1])
			}
			if err := os.Remove(filepath.Join(w.root, ".git", "objects", tree[:2], tree[2:])); err != nil {
				w.t.Fatal(err)
			}
		}, plain, []string{"show", "HEAD:a.txt"}},
		{"clean filter", func(w *world) { w.git(w.root, "config", "filter.f.clean", w.shell+"x") }, compare, status},
		{"process filter", func(w *world) { w.git(w.root, "config", "filter.f.process", w.shell+"x") }, compare, status},
		{"required filter", func(w *world) {
			w.git(w.root, "config", "filter.f.clean", w.shell+"x")
			w.git(w.root, "config", "filter.f.required", "true")
		}, compare, []string{"diff", "--name-status", "HEAD"}},
		{"included filter", func(w *world) {
			w.write(filepath.Join(w.root, ".git", "more"), "[filter \"f\"]\n\tclean = \""+w.shell+"x\"\n")
			w.git(w.root, "config", "include.path", "more")
		}, compare, status},
		{"filter with a quote in its name", func(w *world) {
			w.write(filepath.Join(w.root, ".gitattributes"), "*.txt filter=it's='x\n")
			w.git(w.root, "config", "filter.it's='x.clean", w.shell+"x")
		}, compare, status},
		{"worktree filter", func(w *world) {
			w.git(w.root, "config", "extensions.worktreeConfig", "true")
			w.git(w.root, "config", "--worktree", "filter.f.clean", w.shell+"x")
		}, compare, status},
		{"filter over the user's name", func(w *world) {
			w.git(w.root, "config", "--global", "filter.f.clean", "cat")
			w.git(w.root, "config", "filter.f.clean", w.shell+"x")
		}, compare, status},
		{"hook while comparing", func(w *world) {
			w.write(filepath.Join(w.root, ".git", "hooks", "post-index-change"), "#!/bin/sh\n"+w.shell+"x </dev/null\n")
		}, compare, []string{"diff", "--name-status", "HEAD"}},
		{"hook while staging", func(w *world) {
			w.write(filepath.Join(w.root, "hooks", "post-index-change"), "#!/bin/sh\n"+w.shell+"x </dev/null\n")
			w.git(w.root, "config", "core.hooksPath", "hooks")
		}, quiet, []string{"add", "a.txt"}},
		{"nested repository", func(w *world) {
			sub := filepath.Join(w.root, "sub")
			w.init(sub)
			w.git(w.root, "add", "sub")
			w.git(sub, "config", "filter.f.clean", w.shell+"x")
			w.git(sub, "config", "core.fsmonitor", w.shell+"y")
			w.write(filepath.Join(sub, "a.txt"), "two\n")
		}, compare, status},
		{"nested repository under core.worktree", func(w *world) {
			tree := filepath.Join(w.root, "tree")
			sub := filepath.Join(tree, "sub")
			w.init(sub)
			w.git(w.root, "config", "core.worktree", filepath.ToSlash(tree))
			w.git(tree, "--git-dir=../.git", "add", "sub")
			w.git(sub, "config", "filter.f.clean", w.shell+"x")
			w.write(filepath.Join(sub, "a.txt"), "two\n")
		}, compare, status},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := hostile(t)
			c.arm(w)
			// Same size, new content: git has to read the file to compare it.
			w.write(filepath.Join(w.root, "a.txt"), "two\n")
			env := c.env(w)
			if got := w.started(env, c.args...); got != "" {
				t.Errorf("git %v started %q", c.args, got)
			}
			// Off is not enough: a comparison that fails answers nothing.
			if out, err := w.run(env, w.root, c.args...); err != nil && c.name != "lazy fetch" {
				t.Errorf("git %v: %v %s", c.args, err, out)
			}
			// New content, so that git add has something to write once more.
			w.write(filepath.Join(w.root, "a.txt"), "six\n")
			if got := w.started(nil, c.args...); got == "" {
				out, err := w.run(nil, w.root, c.args...)
				t.Fatalf("the fixture starts nothing: %v %s", err, out)
			}
		})
	}
}

// git 2.54 runs hooks the configuration defines; an older one ignores them,
// and then there is nothing to prove.
func TestAHookFromTheConfigurationStaysOff(t *testing.T) {
	w := hostile(t)
	w.git(w.root, "config", "hook.mine.command", w.shell+"x </dev/null #")
	w.git(w.root, "config", "hook.mine.event", "post-index-change")
	w.write(filepath.Join(w.root, "a.txt"), "two\n")
	for _, c := range []struct {
		env  []string
		args []string
	}{
		{w.compareEnv(), []string{"diff", "--name-status", "HEAD"}},
		{WithoutHooks(), []string{"add", "a.txt"}},
	} {
		if got := w.started(c.env, c.args...); got != "" {
			t.Errorf("git %v started %q", c.args, got)
		}
		// New content, so that git add has something to write once more.
		w.write(filepath.Join(w.root, "a.txt"), c.args[0]+"\n")
		if w.started(nil, c.args...) == "" {
			t.Skip("this git has no hooks from the configuration")
		}
	}
}

func TestTheUsersFilterStaysOn(t *testing.T) {
	for _, local := range []bool{false, true} {
		w := hostile(t)
		w.git(w.root, "config", "--global", "filter.f.clean", w.shell+"user")
		// required without a value is git's true.
		w.write(filepath.Join(w.root, "..", "more"), "[filter \"f\"]\n\trequired\n")
		w.git(w.root, "config", "--global", "include.path", filepath.ToSlash(filepath.Join(filepath.Dir(w.root), "more")))
		if local {
			w.git(w.root, "config", "filter.f.clean", w.shell+"repository")
		}
		w.write(filepath.Join(w.root, "a.txt"), "two\n")
		env := w.compareEnv()
		if got := w.started(env, "status", "--porcelain"); got != "user" {
			t.Errorf("local %v: started %q, want the user's filter alone", local, got)
		}
		if local != slices.ContainsFunc(env, func(e string) bool { return strings.Contains(e, "'filter.f.required'='true'") }) {
			t.Errorf("local %v: required is not the user's", local)
		}
	}
}

func TestAWritingCallKeepsTheRepositorysFilter(t *testing.T) {
	for name, env := range map[string]func() []string{"Environ": Environ, "WithoutHooks": WithoutHooks} {
		w := hostile(t)
		w.git(w.root, "config", "filter.f.clean", "tr a-z A-Z")
		w.write(filepath.Join(w.root, "a.txt"), "two\n")
		if out, err := w.run(env(), w.root, "add", "a.txt"); err != nil {
			t.Fatal(err, out)
		}
		if got := w.git(w.root, "cat-file", "blob", ":a.txt"); got != "TWO\n" {
			t.Errorf("%s: stored %q, want the filtered text", name, got)
		}
	}
}

func TestForCompareReportsWhatGitRefuses(t *testing.T) {
	exits := func(name string, w *world) {
		t.Helper()
		var exit *exec.ExitError
		if env, _, err := ForCompare(w.root); env != nil || !errors.As(err, &exit) {
			t.Errorf("%s: env given %v, err %v", name, env != nil, err)
		}
	}
	w := hostile(t)
	w.write(filepath.Join(w.root, ".git", "index"), "garbage")
	exits("damaged index", w)
	w.write(filepath.Join(w.root, ".git", "config"), "[broken")
	exits("damaged configuration", w)

	w = hostile(t)
	w.init(filepath.Join(w.root, "sub"))
	w.git(w.root, "add", "sub")
	w.git(w.root, "config", "core.bare", "true")
	exits("no working tree", w)
}

func TestForCompareWithNestedRepositoriesGitCannotOpen(t *testing.T) {
	w := hostile(t)
	for _, name := range []string{"broken", "empty"} {
		w.init(filepath.Join(w.root, name))
		w.git(w.root, "add", name)
	}
	w.write(filepath.Join(w.root, "broken", ".git", "config"), "[broken")
	if err := os.RemoveAll(filepath.Join(w.root, "empty")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ForCompare(w.root); err != nil {
		t.Fatal(err)
	}
}

// Not an answer of git's but no git at all: nothing was judged, so nothing
// may be compared.
func TestForCompareStopsWhenANestedReadCannotStart(t *testing.T) {
	w := hostile(t)
	w.write(filepath.Join(w.root, "sub", ".git"), "gitdir: x")
	w.git(w.root, "update-index", "--add", "--cacheinfo", "160000,"+strings.TrimSpace(w.git(w.root, "rev-parse", "HEAD"))+",sub")
	old := startGit
	t.Cleanup(func() { startGit = old })
	startGit = func(cmd *exec.Cmd) ([]byte, error) {
		if filepath.Base(cmd.Dir) == "sub" {
			return nil, errors.New("no process")
		}
		return old(cmd)
	}
	if env, _, err := ForCompare(w.root); env != nil || err == nil {
		t.Fatalf("env given %v, err %v", env != nil, err)
	}
}

// What cannot be switched off is not compared at all.
func TestForCompareRefusesWhatItCannotSwitchOff(t *testing.T) {
	appendTo := func(w *world, dir, text string) {
		path := filepath.Join(dir, ".git", "config")
		old, err := os.ReadFile(path)
		if err != nil {
			w.t.Fatal(err)
		}
		w.write(path, string(old)+text)
	}
	lfs := func(w *world, dir string) {
		w.git(w.root, "config", "--global", "filter.lfs.clean", "git-lfs clean -- %f")
		w.write(filepath.Join(dir, ".gitattributes"), "*.txt filter=lfs\n")
		w.write(filepath.Join(dir, "a.txt"), "two\n")
		// Unquoted: git-lfs splits the command at spaces and starts it without a shell.
		appendTo(w, dir, "[lfs \"extension.x\"]\n\tclean = "+strings.ReplaceAll(w.shell, "'", "")+"x\n\tsmudge = cat\n\tpriority = 0\n")
	}
	for _, c := range []struct {
		name, want string
		arm        func(*world)
	}{
		{"more filters than the environment holds", "too many", func(w *world) {
			var many strings.Builder
			for i := range 700 {
				fmt.Fprintf(&many, "[filter \"nnnnnnnn%d\"]\n\tclean = x\n", i)
			}
			appendTo(w, w.root, many.String()+"[filter \"f\"]\n\tclean = \""+w.shell+"x\"\n")
		}},
		// Written by hand: git config would convert the argument.
		{"a name that is not UTF-8", "not UTF-8", func(w *world) {
			w.write(filepath.Join(w.root, ".gitattributes"), "*.txt filter=a\xffb\n")
			appendTo(w, w.root, "[filter \"a\xffb\"]\n\tclean = \""+w.shell+"x\"\n")
		}},
		{"a git-lfs extension", "lfs.extension.x.clean", func(w *world) { lfs(w, w.root) }},
		{"a git-lfs extension of a submodule", "lfs.extension.x.clean", func(w *world) {
			sub := filepath.Join(w.root, "sub")
			w.init(sub)
			w.git(w.root, "add", "sub")
			lfs(w, sub)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := hostile(t)
			c.arm(w)
			w.write(filepath.Join(w.root, "a.txt"), "two\n")
			if env, _, err := ForCompare(w.root); env != nil || err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("env given %v, err %v", env != nil, err)
			}
			if strings.Contains(c.name, "git-lfs") {
				if _, err := w.run(nil, w.root, "lfs", "version"); err != nil || strings.Contains(w.root, " ") {
					t.Skip("no git-lfs to show that it starts the program, or a path it would split")
				}
			}
			if w.started(nil, "status", "--porcelain") == "" {
				t.Fatal("the fixture starts nothing")
			}
		})
	}
}

// git status itself never ends here, so an answer would only pass the hang on.
func TestForCompareRefusesASubmoduleThatLeadsBack(t *testing.T) {
	w := hostile(t)
	w.write(filepath.Join(w.root, "s", ".git"), "gitdir: ../.git")
	w.git(w.root, "config", "core.worktree", filepath.ToSlash(w.root))
	w.git(w.root, "update-index", "--add", "--cacheinfo", "160000,"+strings.TrimSpace(w.git(w.root, "rev-parse", "HEAD"))+",s")
	if env, _, err := ForCompare(w.root); env != nil || err == nil || !strings.Contains(err.Error(), "leads back") {
		t.Fatalf("env given %v, err %v", env != nil, err)
	}
}

func TestForCompareNamesTheFiltersItLeavesOff(t *testing.T) {
	w := hostile(t)
	note := func() string {
		t.Helper()
		_, note, err := ForCompare(w.root)
		if err != nil {
			t.Fatal(err)
		}
		return note
	}
	if got := note(); got != "" {
		t.Errorf("no filter: %q", got)
	}
	for _, name := range []string{"a", "b", "c", "d"} {
		w.git(w.root, "config", "filter."+name+".clean", "cat")
	}
	if got := note(); !strings.Contains(got, `["a" "b" "c"] and 1 more`) {
		t.Errorf("four filters: %q", got)
	}
	// The user's own commands run, so nothing is compared raw.
	for _, name := range []string{"a", "b", "c", "d"} {
		w.git(w.root, "config", "--global", "filter."+name+".clean", "cat")
	}
	if got := note(); got != "" {
		t.Errorf("the user's filters: %q", got)
	}
	// Under a process of the repository the user's clean command is off too.
	w.git(w.root, "config", "filter.a.process", "cat")
	if got := note(); !strings.Contains(got, `["a"]`) {
		t.Errorf("a process over the user's clean: %q", got)
	}
}
