package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/gitenv"
)

// An unpacked archive brings its .git/config along, and reading it must not
// run what that file names.
func TestReadingARepositoryRunsNoneOfItsPrograms(t *testing.T) {
	root := committedRun(t, false)
	marks := filepath.Join(t.TempDir(), "marks")
	script := filepath.ToSlash(filepath.Join(filepath.Dir(marks), "mark.sh"))
	files := map[string]string{
		script:                                "#!/bin/sh\necho \"$1\" >> '" + filepath.ToSlash(marks) + "'\ncat\n",
		filepath.Join(root, ".gitattributes"): "*.go filter=f diff=f\n",
		filepath.Join(root, ".git", "hooks", "post-index-change"): "#!/bin/sh\nsh '" + script + "' hook </dev/null\n",
		filepath.Join(root, "docs", "wiki", "index.md"):           "# Index\n",
		filepath.Join(root, ".loomux", "config.toml"):             "[area]\nscope = \"project/x\"\nwiki = true\n[layout]\nwiki = \"docs/wiki\"\n",
	}
	for path, body := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, root, "add", "lib")
	for key, mark := range map[string]string{
		"core.fsmonitor": "fsmonitor", "filter.f.clean": "clean", "diff.external": "external", "diff.f.textconv": "textconv",
	} {
		gitIn(t, root, "config", key, "sh '"+script+"' "+mark)
	}
	// A signed commit, so that git log has something to verify.
	object, err := runGit(root, "cat-file", "commit", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head, message, _ := strings.Cut(object, "\n\n")
	signed := filepath.Join(filepath.Dir(marks), "signed")
	for path, body := range map[string]string{
		signed: head + "\ngpgsig -----BEGIN PGP SIGNATURE-----\n \n iQ==\n -----END PGP SIGNATURE-----\n\n" + message,
		filepath.Join(filepath.Dir(marks), "gpg.sh"): "#!/bin/sh\nsh '" + script + "' gpg </dev/null\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sha, err := runGit(root, "hash-object", "-t", "commit", "-w", signed)
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "update-ref", "HEAD", strings.TrimSpace(sha))
	gitIn(t, root, "config", "log.showSignature", "true")
	gitIn(t, root, "config", "gpg.program", filepath.ToSlash(filepath.Join(filepath.Dir(marks), "gpg.sh")))
	started := func() string {
		data, _ := os.ReadFile(marks)
		os.Remove(marks)
		return strings.Join(strings.Fields(string(data)), " ")
	}
	lib := filepath.Join(root, "lib", "lib.go")
	body, err := os.ReadFile(lib)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lib, append(body, "\nfunc More() {}\n"...), 0o644); err != nil {
		t.Fatal(err)
	}

	started()
	payload := `{"session_id":"s","cwd":"` + filepath.ToSlash(root) + `"}`
	for _, args := range [][]string{
		{"graph", "blast", "--root", root},
		{"graph", "blast", "--root", root, "--cached"},
		{"graph", "map", "--root", root},
		{"graph", "skeleton", "--root", root, "lib/lib.go"},
		{"graph", "check", "--root", root},
		{"check", "blast-audit", "--root", root},
		{"check", "blast-audit", "--root", root, "--cached"},
		{"check", "rules", "--root", root},
		{"check", "commit-msg", "--calibrate", "1", "--root", root},
		{"wiki-gate", root},
		{"lint", filepath.Join(root, "docs", "wiki")},
		{"hook", "session-start", "--host", "claude", "--root", root},
	} {
		code, out, errOut := runWith(payload, args...)
		if code == 2 {
			t.Errorf("loomux %v is no reading: %s%s", args, out, errOut)
		}
		if got := started(); got != "" {
			t.Errorf("loomux %v started %s", args, got)
		}
	}

	// The fixture works: git itself starts them all.
	for _, args := range [][]string{{"status"}, {"diff"}, {"log"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = gitenv.Clean(os.Environ())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	got := started()
	for _, mark := range []string{"fsmonitor", "clean", "external", "hook", "gpg"} {
		if !strings.Contains(got, mark) {
			t.Errorf("git started %q, want %s in it", got, mark)
		}
	}
}
