package setup

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/brain/maintenance"
	"github.com/xidus90/loomux/internal/config"
	"github.com/xidus90/loomux/internal/hosts"
	"github.com/xidus90/loomux/internal/selfupdate"
	"github.com/xidus90/loomux/internal/setup/gitfiles"
	"github.com/xidus90/loomux/internal/setup/hostfile"
	"github.com/xidus90/loomux/internal/verify"
)

func TestSelfUseChangesNothing(t *testing.T) {
	files := fixture(t)
	files["go.mod"] = checkoutGoMod
	files[".git/"] = ""
	root := world(t, files)
	f := gather(t, root, ".githooks")
	if !f.Checkout || f.Binary != hostfile.Checkout {
		t.Fatalf("facts = %+v, want a checkout calling its own binary", f)
	}
	p := plan(t, f)
	for _, c := range p.Changes {
		if c.Path == ".claude/settings.json" || c.Path == configPath || strings.HasPrefix(c.Path, ".githooks/") {
			t.Errorf("self-use changes %s:\n%s", c.Path, c.After)
		}
	}
	if got := actions(p); !slices.Equal(got, []string{"binary-build"}) {
		t.Errorf("actions = %v, want only binary-build", got)
	}
	if !hasNote(p, ".githooks/pre-commit: kept; it runs a gate already") {
		t.Errorf("notes = %v", p.Notes)
	}

	// A fresh clone has no core.hooksPath yet: the checked-in hooks stay and
	// only the setting is planned.
	p = plan(t, gather(t, root, ""))
	if len(p.Changes) != 0 || !slices.Equal(actions(p), []string{"binary-build", "hooks-path"}) {
		t.Errorf("fresh clone: changes = %v, actions = %v", paths(p), actions(p))
	}
	for _, name := range []string{"commit-msg", "pre-commit", "pre-push"} {
		if !hasNote(p, ".githooks/"+name+": kept") {
			t.Errorf("fresh clone: %s not named in %v", name, p.Notes)
		}
	}
}

// A post-merge hook of ours with the text of an earlier release calls the
// binary where only Windows finds it; init plans the install again so the
// hook is rewritten, and leaves the current text alone.
func TestAStalePostMergeHookIsPlannedAgain(t *testing.T) {
	stale := strings.Replace(maintenance.HookText(), hostfile.Canonical, `"${LOCALAPPDATA}/loomux/bin/loomux.exe"`, 1)
	if stale == maintenance.HookText() {
		t.Fatal("the stale text does not differ")
	}
	root := world(t, map[string]string{
		"go.mod": goMod, ".git/": "",
		".githooks/post-merge": stale,
	})
	writeFile(t, os.Getenv("LOCALAPPDATA"), "loomux/bin/loomux.exe", "binary")
	// In git's own directory (Gather), and in .githooks once the plan sets
	// core.hooksPath there.
	for _, hooksPath := range []string{".githooks", ""} {
		f := gather(t, root, hooksPath)
		if f.MergeHook || !slices.Contains(actions(plan(t, f)), "merge-hook") {
			t.Errorf("hooksPath %q: stale hook counts as there (MergeHook %v)", hooksPath, f.MergeHook)
		}
	}
	writeFile(t, root, ".githooks/post-merge", maintenance.HookText())
	if f := gather(t, root, ".githooks"); !f.MergeHook || slices.Contains(actions(plan(t, f)), "merge-hook") {
		t.Errorf("current hook is planned again (MergeHook %v)", f.MergeHook)
	}
}

func TestNoActionIsPlannedWhoseResultIsThere(t *testing.T) {
	ours := maintenance.HookText()
	root := world(t, map[string]string{
		"go.mod": goMod, ".git/": "",
		".loomux/state/graph/wiring.json": "{}",
		".githooks/post-merge":            ours,
	})
	writeFile(t, os.Getenv("LOCALAPPDATA"), "loomux/bin/loomux.exe", "binary")
	// core.hooksPath already points at .githooks, where our hook stands.
	f := gather(t, root, ".githooks")
	if !f.BinaryThere || !f.MergeHook || !f.Graph {
		t.Fatalf("facts = %+v", f)
	}
	if got := actions(plan(t, f)); !slices.Equal(got, []string{"area-add"}) {
		t.Errorf("actions = %v, want only area-add", got)
	}
	// An absolute core.hooksPath is read as it stands.
	if f := gather(t, root, filepath.ToSlash(filepath.Join(root, ".githooks"))); !f.MergeHook {
		t.Error("absolute core.hooksPath: hook not found")
	}
	// Without core.hooksPath the plan sets it to .githooks, so our hook
	// there counts and one in git's own directory would not.
	f = gather(t, root, "")
	if f.MergeHook {
		t.Error("git's own directory has no hook")
	}
	if slices.Contains(actions(plan(t, f)), "merge-hook") {
		t.Error("merge-hook planned though .githooks has ours")
	}
	writeFile(t, root, ".githooks/post-merge", "#!/bin/sh\necho mine\n")
	if !slices.Contains(actions(plan(t, gather(t, root, ""))), "merge-hook") {
		t.Error("a foreign post-merge counts as ours")
	}
}

// The installed binary lies under the host state directory, which the
// platform names even where LOCALAPPDATA is not set.
func TestBinaryPathOfTheInstalledBinaryIsUnderTheHostStateDir(t *testing.T) {
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("XDG_STATE_HOME", "")
	want := filepath.Join(config.HostStateDir(), "bin", "loomux.exe")
	if got := BinaryPath("root", hostfile.Canonical); got != want || got == "" {
		t.Errorf("canonical = %q, want %q", got, want)
	}
	if got := BinaryPath("root", hostfile.Checkout); got == "" {
		t.Error("the checkout copy has a path whatever the environment")
	}
}

func TestBinaryPathOfTheCheckoutIsTheDevFolder(t *testing.T) {
	state := t.TempDir()
	t.Setenv("LOCALAPPDATA", state)
	t.Setenv("XDG_STATE_HOME", state)
	root := filepath.Join(t.TempDir(), "loomux")
	if got, want := BinaryPath(root, hostfile.Checkout), filepath.Join(state, "loomux", "dev", "loomux", "loomux.exe"); got != want {
		t.Errorf("checkout = %q, want %q", got, want)
	}
}

func TestAFreshRepositoryGetsEveryPart(t *testing.T) {
	root := world(t, map[string]string{"go.mod": goMod, ".git/": ""})
	f := gather(t, root, "")
	if f.Checkout || f.Binary != hostfile.Canonical || !slices.Equal(f.Hosts, []hosts.Host{hosts.HostClaude}) {
		t.Fatalf("facts = %+v", f)
	}
	p := plan(t, f)
	want := []string{
		".loomux/armed.toml",
		".gitignore", "AGENTS.md", ".mcp.json", ".claude/settings.json",
		".githooks/commit-msg", ".githooks/pre-commit", ".githooks/pre-push",
		".claude/skills/verify-until-green/SKILL.md",
		".claude/skills/brain-ingest/SKILL.md", ".claude/skills/brain-land/SKILL.md",
		".claude/skills/brain-research/SKILL.md", ".claude/skills/brain-review/SKILL.md",
		".claude/skills/brain-wiki-plan/SKILL.md",
	}
	if got := paths(p); !slices.Equal(got, want) {
		t.Errorf("changes = %v\nwant      %v", got, want)
	}
	wantActions := []string{"binary-install", "hooks-path", "area-add", "merge-hook", "graph-build"}
	if got := actions(p); !slices.Equal(got, wantActions) {
		t.Errorf("actions = %v, want %v", got, wantActions)
	}
	// The install action names the file where the platform puts it, not a
	// Windows variable.
	if want := "install loomux to " + BinaryPath(root, hostfile.Canonical); p.Actions[0].Describe != want {
		t.Errorf("binary-install describes %q, want %q", p.Actions[0].Describe, want)
	}
	settings, _ := changeOf(p, ".claude/settings.json")
	if n := strings.Count(settings.After, hostfile.Canonical[1:len(hostfile.Canonical)-1]); n != 6 {
		t.Errorf("settings.json calls the canonical binary %d times, want 6:\n%s", n, settings.After)
	}
	mcp, _ := changeOf(p, ".mcp.json")
	wantMCP := "{\n  \"mcpServers\": {\n    \"loomux\": " + string(hostfile.EncodeJSON(ourServer(), "    ", "  ")) + "\n  }\n}\n"
	if mcp.After != wantMCP || mcp.Exists {
		t.Errorf(".mcp.json =\n%s", mcp.After)
	}
	hook, _ := changeOf(p, ".githooks/pre-commit")
	if !strings.Contains(hook.After, `exec "`+hostfile.Canonical[1:len(hostfile.Canonical)-1]+`" check precommit --arm`) {
		t.Errorf("pre-commit =\n%s", hook.After)
	}
	if len(p.Notes) != 0 {
		t.Errorf("notes = %v", p.Notes)
	}
}

func TestABrokenSettingsFileStopsThePlan(t *testing.T) {
	root := world(t, map[string]string{".claude/settings.json": "{not json"})
	_, err := Build(gather(t, root, ""), DefaultChoice(gather(t, root, ""), Answers{}), reader(root))
	if err == nil || !strings.Contains(err.Error(), ".claude/settings.json") {
		t.Fatalf("err = %v", err)
	}
}

func TestAForeignHostEntryIsKeptAndNamed(t *testing.T) {
	settings := `{"hooks": {"SessionStart": [{"hooks": [{"type": "command", "command": "other-guard start"}]}]}}`
	root := world(t, map[string]string{".claude/settings.json": settings})
	p := plan(t, gather(t, root, ""))
	c, ok := changeOf(p, ".claude/settings.json")
	if !ok || !strings.Contains(c.After, "other-guard start") || !hasNote(p, ".claude/settings.json: SessionStart/ keeps a hook of the project") {
		t.Errorf("settings =\n%s\nnotes = %v", c.After, p.Notes)
	}
}

func TestAnExistingHookIsKeptAndNamed(t *testing.T) {
	root := world(t, map[string]string{
		".git/":                "",
		".githooks/pre-commit": "#!/bin/sh\nother-guard check\n",
		".githooks/pre-push":   "#!/bin/sh\necho mine\n",
	})
	p := plan(t, gather(t, root, ""))
	for _, path := range []string{".githooks/pre-commit", ".githooks/pre-push"} {
		if _, ok := changeOf(p, path); ok {
			t.Errorf("%s is rewritten", path)
		}
	}
	if !hasNote(p, ".githooks/pre-commit: kept; a hook of the project is already there") ||
		!hasNote(p, ".githooks/pre-push: kept; a hook of the project is already there") {
		t.Errorf("notes = %v", p.Notes)
	}
	if _, ok := changeOf(p, ".githooks/commit-msg"); !ok {
		t.Errorf("the missing commit-msg is not planned")
	}
}

func TestALiveHookInDotGitHooksKeepsItsDirectory(t *testing.T) {
	root := world(t, map[string]string{
		".git/hooks/pre-commit":        "#!/bin/sh\nsh ci/gate.sh\n",
		".git/hooks/pre-push.sample":   "#!/bin/sh\n",
		".git/hooks/commit-msg.sample": "#!/bin/sh\n",
	})
	p := plan(t, gather(t, root, ""))
	if slices.Contains(actions(p), "hooks-path") {
		t.Errorf("hooks-path would switch off .git/hooks/pre-commit: %v", actions(p))
	}
	if _, ok := changeOf(p, ".git/hooks/pre-commit"); ok || !hasNote(p, ".git/hooks/pre-commit: kept; it runs a gate already") {
		t.Errorf("changes = %v, notes = %v", paths(p), p.Notes)
	}
	for _, name := range []string{"commit-msg", "pre-push"} {
		if _, ok := changeOf(p, ".git/hooks/"+name); !ok {
			t.Errorf("%s is not planned under .git/hooks: %v", name, paths(p))
		}
	}
	if strings.Contains(strings.Join(paths(p), " "), ".githooks/") {
		t.Errorf("changes = %v", paths(p))
	}
}

func TestOnlySampleHooksChangeNothing(t *testing.T) {
	root := world(t, map[string]string{
		".git/hooks/pre-commit.sample": "#!/bin/sh\n",
		".git/hooks/pre-push.sample":   "#!/bin/sh\n",
	})
	p := plan(t, gather(t, root, ""))
	if !slices.Contains(actions(p), "hooks-path") {
		t.Errorf("actions = %v, want hooks-path", actions(p))
	}
	if _, ok := changeOf(p, ".githooks/pre-commit"); !ok {
		t.Errorf("changes = %v", paths(p))
	}
}

// linkedWorktree makes a repository with one commit and a linked worktree
// of it, and returns the worktree's root; hook, when not empty, becomes the
// main repository's .git/hooks/pre-commit.
func linkedWorktree(t *testing.T, hook string) (main, wt string) {
	t.Helper()
	world(t, map[string]string{})
	// Resolved to the long spelling git answers with: where TEMP is an 8.3
	// short path (C:\Users\RUNNER~1 on a GitHub runner), t.TempDir() hands
	// out the short form.
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	main, wt = filepath.Join(base, "main"), filepath.Join(base, "wt")
	if err := os.Mkdir(main, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, main, "init", "-q")
	run(t, main, "commit", "-q", "--allow-empty", "-m", "init")
	run(t, main, "worktree", "add", "-q", wt)
	if hook != "" {
		writeFile(t, main, ".git/hooks/pre-commit", hook)
	}
	return main, wt
}

func TestAWorktreeLeavesTheSharedHooksAlone(t *testing.T) {
	main, wt := linkedWorktree(t, "#!/bin/sh\nsh ci/gate.sh\n")
	f, err := Gather(wt, t.TempDir(), tested, realGit)
	if err != nil {
		t.Fatal(err)
	}
	if !f.GitHooksLive || !samePath(f.GitHooksDir, filepath.Join(main, ".git", "hooks")) {
		t.Fatalf("hook dir = %q, live = %v", f.GitHooksDir, f.GitHooksLive)
	}
	p := plan(t, f)
	if slices.Contains(actions(p), "hooks-path") {
		t.Errorf("hooks-path would write the shared config: %v", actions(p))
	}
	for _, path := range paths(p) {
		if strings.Contains(path, "hooks/") {
			t.Errorf("a hook is written: %s", path)
		}
	}
	if !hasNote(p, "git hooks live in "+filepath.ToSlash(f.GitHooksDir)+", shared with other checkouts; init leaves them") {
		t.Errorf("notes = %v", p.Notes)
	}
}

// link makes link point at target: a symlink where the system allows one,
// a junction on Windows otherwise; the test is skipped when neither works.
func link(t *testing.T, target, link string) {
	t.Helper()
	if os.Symlink(target, link) == nil {
		return
	}
	if runtime.GOOS == "windows" && exec.Command("cmd", "/c", "mklink", "/J", link, target).Run() == nil {
		return
	}
	t.Skip("neither a symlink nor a junction can be made here")
}

func TestARootReachedThroughALinkKeepsItsHooksInside(t *testing.T) {
	real := world(t, map[string]string{".git/": "", ".git/hooks/pre-commit": "#!/bin/sh\nsh ci/gate.sh\n"})
	real, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "via")
	link(t, real, root)
	// git answers with the resolved spelling, not the one init was given.
	answer := func(_ string, argv ...string) (string, error) {
		if slices.Contains(argv, "rev-parse") {
			return filepath.ToSlash(filepath.Join(real, ".git", "hooks")), nil
		}
		return "", nil
	}
	f, err := Gather(root, t.TempDir(), tested, answer)
	if err != nil {
		t.Fatal(err)
	}
	p := plan(t, f)
	if hasNote(p, "shared with other checkouts") || slices.Contains(actions(p), "hooks-path") {
		t.Errorf("a linked root reads as elsewhere: actions = %v, notes = %v", actions(p), p.Notes)
	}
	if _, ok := changeOf(p, ".git/hooks/pre-push"); !ok || !hasNote(p, ".git/hooks/pre-commit: kept") {
		t.Errorf("changes = %v, notes = %v", paths(p), p.Notes)
	}
}

func TestWithinComparesAMissingRootBySpelling(t *testing.T) {
	root := filepath.Join(t.TempDir(), "gone")
	for path, want := range map[string]string{
		"hooks":                                  "hooks",
		filepath.Join(root, "a", "b"):            "a/b",
		filepath.Join(filepath.Dir(root), "out"): "",
	} {
		if got, inside := within(root, path); got != want || inside != (want != "") {
			t.Errorf("%s: %q, %v, want %q", path, got, inside, want)
		}
	}
	existing := t.TempDir()
	if got, inside := within(existing, existing); got != "." || !inside {
		t.Errorf("root itself: %q, %v", got, inside)
	}
}

func TestAWorktreeWithoutLiveHooksIsAsBefore(t *testing.T) {
	_, wt := linkedWorktree(t, "")
	f, err := Gather(wt, t.TempDir(), tested, realGit)
	if err != nil {
		t.Fatal(err)
	}
	p := plan(t, f)
	if f.GitHooksLive || !slices.Contains(actions(p), "hooks-path") {
		t.Errorf("live = %v, actions = %v", f.GitHooksLive, actions(p))
	}
	if _, ok := changeOf(p, ".githooks/pre-commit"); !ok {
		t.Errorf("changes = %v", paths(p))
	}
}

func TestTheHookDirectoryFollowsCoreHooksPath(t *testing.T) {
	root := world(t, map[string]string{".git/": ""})
	f := gather(t, root, "tools/hooks")
	p := plan(t, f)
	if _, ok := changeOf(p, "tools/hooks/pre-commit"); !ok || slices.Contains(actions(p), "hooks-path") {
		t.Errorf("changes = %v, actions = %v", paths(p), actions(p))
	}
	f.HooksPath = root + "/abs"
	if _, ok := changeOf(plan(t, f), "abs/pre-commit"); !ok {
		t.Errorf("an absolute hooks path inside the root is not followed")
	}
	f.HooksPath = "../elsewhere"
	p = plan(t, f)
	if !hasNote(p, "lies outside the project") || strings.Contains(strings.Join(paths(p), " "), "pre-commit") {
		t.Errorf("changes = %v, notes = %v", paths(p), p.Notes)
	}
}

func TestACheckoutWithoutHooksCallsItsBinaryFromTheTree(t *testing.T) {
	root := world(t, map[string]string{".git/": "", "go.mod": checkoutGoMod})
	f := gather(t, root, "")
	c := DefaultChoice(f, Answers{})
	p, _ := Build(f, c, reader(root))
	hook, _ := changeOf(p, ".githooks/pre-commit")
	if !strings.Contains(hook.After, `exec "./bin/loomux.exe" check precommit --arm`) {
		t.Errorf("pre-commit =\n%s", hook.After)
	}
}

func TestAnExistingAgentsMDIsKept(t *testing.T) {
	root := world(t, map[string]string{"AGENTS.md": "# mine\n", ".claude/skills/brain-land/SKILL.md": "mine"})
	p := plan(t, gather(t, root, ""))
	if _, ok := changeOf(p, "AGENTS.md"); ok || !hasNote(p, "AGENTS.md: kept") {
		t.Errorf("changes = %v, notes = %v", paths(p), p.Notes)
	}
	if _, ok := changeOf(p, ".claude/skills/brain-land/SKILL.md"); ok {
		t.Errorf("an existing skill is rewritten")
	}
}

func TestNoRepositoryMeansNoGitParts(t *testing.T) {
	root := world(t, map[string]string{})
	f := gather(t, root, "")
	c := DefaultChoice(f, Answers{})
	if c.Parts["git-hooks"] || c.Parts["merge-hook"] {
		t.Errorf("git parts chosen without a repository: %v", c.Parts)
	}
	c.Parts["git-hooks"], c.Parts["merge-hook"] = true, true
	p, _ := Build(f, c, reader(root))
	if slices.Contains(actions(p), "merge-hook") || slices.Contains(actions(p), "hooks-path") ||
		!hasNote(p, "git-hooks: skipped") || !hasNote(p, "merge-hook: skipped") {
		t.Errorf("actions = %v, notes = %v", actions(p), p.Notes)
	}
}

func TestAHostWithoutAHookFileGetsANote(t *testing.T) {
	root := world(t, map[string]string{".agents/skills/": ""})
	f := gather(t, root, "")
	if !slices.Equal(f.Hosts, []hosts.Host{hosts.HostAntigravity}) {
		t.Fatalf("hosts = %v", f.Hosts)
	}
	c := DefaultChoice(f, Answers{Hosts: []string{"codex", "nobody"}})
	if !slices.Equal(c.Hosts, []hosts.Host{hosts.HostCodex}) {
		t.Fatalf("hosts = %v", c.Hosts)
	}
	p, err := Build(f, c, reader(root))
	if err != nil || !hasNote(p, "codex: init writes nothing") {
		t.Errorf("err = %v, notes = %v", err, p.Notes)
	}
	for _, path := range paths(p) {
		if strings.HasPrefix(path, ".agents/") || strings.HasPrefix(path, ".claude/") {
			t.Errorf("codex gets %s", path)
		}
	}
}

// The dsh host gets its hook file at .loomux/dsh/hooks.json, in Claude's
// shape: the container "hooks", the six events in lifecycle order with
// Claude's timeouts, `.*` matchers for the tool events (DSH's tools answer
// to write, edit and pwsh), and commands calling the chosen binary with
// --host dsh through ${CLAUDE_PROJECT_DIR}. DSH has no skill location, so
// nothing else is planned under .loomux/dsh/.
func TestDshGetsItsHookFile(t *testing.T) {
	root := world(t, map[string]string{".claude/": "", ".git/": "", "go.mod": goMod})
	installBinary(t)
	f := gather(t, root, "")
	c := DefaultChoice(f, Answers{})
	// The effect of `init --hosts=claude,dsh`: the flag replaces the hosts.
	c.Hosts = []hosts.Host{hosts.HostClaude, hosts.HostDsh}
	p, err := Build(f, c, reader(root))
	if err != nil {
		t.Fatal(err)
	}
	ch, ok := changeOf(p, ".loomux/dsh/hooks.json")
	if !ok || ch.Part != "host-entries" {
		t.Fatalf("changes = %v, want a host-entries change for .loomux/dsh/hooks.json", paths(p))
	}
	if !strings.HasPrefix(ch.After, "{\n  \"hooks\": {\n") {
		t.Errorf("not the claude shape:\n%s", ch.After)
	}
	if n := strings.Count(ch.After, `--host dsh --root \"${CLAUDE_PROJECT_DIR}\"`); n != 7 {
		t.Errorf("dsh commands = %d, want 7:\n%s", n, ch.After)
	}
	if n := strings.Count(ch.After, `"matcher": ".*"`); n != 2 {
		t.Errorf("`.*` matchers = %d, want 2:\n%s", n, ch.After)
	}
	for _, want := range []string{
		`hook session-start --host dsh`, "\"timeout\": 20\n",
		`hook pre-tool-use --host dsh`, "\"timeout\": 15\n",
		`hook post-tool-use --host dsh`, "\"timeout\": 60\n",
		`hook stop --host dsh --root \"${CLAUDE_PROJECT_DIR}\" --budget 270s`, "\"timeout\": 300\n",
		`hook subagent-start --host dsh`,
		`hook subagent-stop --host dsh`,
		`hook file-changed --host dsh`, "\"timeout\": 10\n",
	} {
		if !strings.Contains(ch.After, want) {
			t.Errorf("hooks.json lacks %q:\n%s", want, ch.After)
		}
	}
	if n := strings.Count(ch.After, "\"timeout\": 30\n"); n != 2 {
		t.Errorf("subagent timeouts = %d, want 2:\n%s", n, ch.After)
	}
	prev := -1
	for _, event := range []string{"SessionStart", "PreToolUse", "PostToolUse", "SubagentStart", "SubagentStop", "Stop"} {
		i := strings.Index(ch.After, `"`+event+`": [`)
		if i <= prev {
			t.Errorf("%s out of lifecycle order:\n%s", event, ch.After)
		}
		prev = i
	}
	for _, path := range paths(p) {
		if strings.HasPrefix(path, ".loomux/dsh/") && path != ".loomux/dsh/hooks.json" {
			t.Errorf("dsh gets %s", path)
		}
	}
	// A hook file that does not read stops the plan, named.
	writeFile(t, root, ".loomux/dsh/hooks.json", "{not json")
	if _, err := Build(f, c, reader(root)); err == nil || !strings.Contains(err.Error(), ".loomux/dsh/hooks.json") {
		t.Errorf("err = %v", err)
	}
}

const agyTrust = "antigravity: .agents/hooks.json loads only in a folder agy trusts (trustedWorkspaces)"

// Antigravity gets its two entries, in the form cmd.exe expands, and the
// skills under .agents/skills -- in a checkout too, where Claude's entries
// call the checkout's binary.
func TestAntigravityGetsItsEntriesAndSkills(t *testing.T) {
	antigravityEntriesAreWindowsOnly(t)
	root := world(t, map[string]string{".agents/skills/": "", ".claude/": "", ".git/": "", "go.mod": checkoutGoMod})
	installBinary(t)
	f := gather(t, root, "")
	c := DefaultChoice(f, Answers{})
	if !slices.Equal(c.Hosts, []hosts.Host{hosts.HostClaude, hosts.HostAntigravity}) {
		t.Fatalf("hosts = %v", c.Hosts)
	}
	// A checkout has its skills checked in; here they are asked for.
	c.Parts["verify-skill"], c.Parts["brain-skills"] = true, true
	p, err := Build(f, c, reader(root))
	if err != nil {
		t.Fatal(err)
	}
	ch, ok := changeOf(p, ".agents/hooks.json")
	if !ok || ch.Part != "host-entries" ||
		!strings.Contains(ch.After, `"command": "%LOCALAPPDATA%/loomux/bin/loomux.exe hook session-start --host antigravity --root .."`) ||
		!strings.Contains(ch.After, `"command": "%LOCALAPPDATA%/loomux/bin/loomux.exe hook pre-tool-use --host antigravity --root .."`) ||
		!strings.Contains(ch.After, `"command": "%LOCALAPPDATA%/loomux/bin/loomux.exe hook post-tool-use --host antigravity --root .."`) ||
		!strings.Contains(ch.After, `"command": "%LOCALAPPDATA%/loomux/bin/loomux.exe hook stop --host antigravity --root .. --budget 270s"`) {
		t.Fatalf(".agents/hooks.json = %+v", ch)
	}
	if claude, _ := changeOf(p, ".claude/settings.json"); !strings.Contains(claude.After, `loomux/dev/$(basename \"${CLAUDE_PROJECT_DIR}\")/loomux.exe`) {
		t.Errorf("claude's entries do not call the checkout:\n%s", claude.After)
	}
	for _, rel := range []string{".agents/skills/verify-until-green/SKILL.md", ".agents/skills/brain-land/SKILL.md"} {
		if _, ok := changeOf(p, rel); !ok {
			t.Errorf("no %s in %v", rel, paths(p))
		}
	}
	if !hasNote(p, agyTrust) || hasNote(p, "no entries or skills yet") {
		t.Errorf("notes = %v", p.Notes)
	}
	// A hook file that does not read stops the plan, named.
	writeFile(t, root, ".agents/hooks.json", "{not json")
	if _, err := Build(f, c, reader(root)); err == nil || !strings.Contains(err.Error(), ".agents/hooks.json") {
		t.Errorf("err = %v", err)
	}
}

// Antigravity's entries call the installed binary even in a checkout, so
// they are planned only where it stands or binary-install runs.
func TestAntigravityEntriesWaitForTheInstalledBinary(t *testing.T) {
	antigravityEntriesAreWindowsOnly(t)
	root := world(t, map[string]string{".agents/skills/": "", ".git/": "", "go.mod": checkoutGoMod})
	f := gather(t, root, "")
	c := DefaultChoice(f, Answers{})
	c.Parts["verify-skill"] = true
	p, err := Build(f, c, reader(root))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := changeOf(p, ".agents/hooks.json"); ok || f.CanonicalThere {
		t.Error("entries planned without the installed binary")
	}
	want := "antigravity: no entries; they call %LOCALAPPDATA%/loomux/bin/loomux.exe, which is not installed; run loomux upgrade"
	if !slices.Contains(p.Notes, want) || !hasNote(p, agyTrust) {
		t.Errorf("notes = %v", p.Notes)
	}
	if _, ok := changeOf(p, ".agents/skills/verify-until-green/SKILL.md"); !ok {
		t.Errorf("no skill in %v", paths(p))
	}
	installBinary(t)
	f = gather(t, root, "")
	if p, err = Build(f, c, reader(root)); err != nil {
		t.Fatal(err)
	}
	if _, ok := changeOf(p, ".agents/hooks.json"); !ok || hasNote(p, "which is not installed") {
		t.Errorf("paths = %v, notes = %v", paths(p), p.Notes)
	}
}

// An installed binary older than this init does not know Antigravity's hooks,
// and agy aborts on one that fails; so the entries wait for one at least as
// new. A development build has nothing to compare, and a binary-install in
// the same run brings the newest release, at least a released init.
func TestAntigravityEntriesWaitForAnInstalledBinaryAsNewAsInit(t *testing.T) {
	antigravityEntriesAreWindowsOnly(t)
	root := world(t, map[string]string{".agents/skills/": "", "go.mod": goMod})
	const older = "antigravity: no entries; the installed loomux 2.11.1 is older than this init 2.13.0; run loomux upgrade"
	const unnamed = "antigravity: no entries; the installed loomux names no version; run loomux upgrade"
	const dev = "antigravity: no entries; this init is the development build 0.0.0-dev, and no installed loomux can be compared with it; run a released loomux init"
	for _, c := range []struct {
		name, init, installed string
		there                 bool
		note                  string
	}{
		{"older", "2.13.0", "2.11.1", true, older},
		{"names none", "2.13.0", "", true, unnamed},
		{"as new", "2.13.0", "2.13.0", true, ""},
		{"newer", "2.13.0", "2.14.0", true, ""},
		{"old count before the restart", "1.0.0", "7.2.0 (beta)", true,
			"antigravity: no entries; the installed loomux 7.2.0 (beta) is older than this init 1.0.0; run loomux upgrade"},
		{"restart after the old count", "7.2.0 (beta)", "1.0.0", true, ""},
		{"development build", selfupdate.DevVersion, "2.13.0", true, dev},
		{"installed in this run", "2.13.0", "", false, ""},
		{"development build installing", selfupdate.DevVersion, "", false, dev},
	} {
		t.Run(c.name, func(t *testing.T) {
			local := localAppData(t)
			t.Setenv("LOCALAPPDATA", local)
			if c.there {
				installBinary(t)
			}
			asked := 0
			running := Running{Version: c.init, VersionOf: func(path string) string {
				asked++
				if path != filepath.Join(local, "loomux", "bin", "loomux.exe") {
					t.Errorf("asked %s", path)
				}
				return c.installed
			}}
			f, err := Gather(root, t.TempDir(), running, git(""))
			if err != nil {
				t.Fatal(err)
			}
			if f.Version != c.init || f.Installed != c.installed || asked != map[bool]int{true: 1}[c.there] {
				t.Fatalf("version %q, installed %q, asked %d", f.Version, f.Installed, asked)
			}
			p := plan(t, f)
			_, planned := changeOf(p, ".agents/hooks.json")
			if planned != (c.note == "") || (c.note != "" && !slices.Contains(p.Notes, c.note)) {
				t.Errorf("planned %v, notes = %v", planned, p.Notes)
			}
			if !slices.Contains(actions(p), "binary-install") && !c.there {
				t.Errorf("actions = %v", actions(p))
			}
		})
	}
}

// With whitespace in LOCALAPPDATA cmd.exe would split the unquoted path, so
// Antigravity gets no entries, and its hook file is not read; the skills
// still come.
func TestASpacedLocalAppDataWritesNoAntigravityEntries(t *testing.T) {
	root := world(t, map[string]string{".agents/hooks.json": "{not json"})
	f := gather(t, root, "")
	f.LocalAppDataSpaced, f.GOOS = true, "windows"
	p, err := Build(f, DefaultChoice(f, Answers{}), reader(root))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := changeOf(p, ".agents/hooks.json"); ok {
		t.Error("entries planned under a spaced LOCALAPPDATA")
	}
	want := "antigravity: no entries; %LOCALAPPDATA% contains a space or a character cmd.exe reads as a space or as syntax, and cmd.exe would split the unquoted path"
	if !slices.Contains(p.Notes, want) || !hasNote(p, agyTrust) {
		t.Errorf("notes = %v", p.Notes)
	}
	if _, ok := changeOf(p, ".agents/skills/verify-until-green/SKILL.md"); !ok {
		t.Errorf("no skill in %v", paths(p))
	}
}

// A group of the project that runs our command already is named in the plan.
func TestAnotherAntigravityGroupRunningOurCommandIsNamed(t *testing.T) {
	antigravityEntriesAreWindowsOnly(t)
	pre := hostfile.Entries(hosts.HostAntigravity, hostfile.Canonical, "windows")[0].Command
	root := world(t, map[string]string{".agents/hooks.json": `{"mine":{"PreToolUse":[{"hooks":[{"type":"command","command":` +
		strconv.Quote(pre) + `}]}]}}`})
	p := plan(t, gather(t, root, ""))
	if !slices.Contains(p.Notes, ".agents/hooks.json: the group mine already runs loomux hook session-start; it now fires twice") {
		t.Errorf("notes = %v", p.Notes)
	}
}

func TestAFileThatDoesNotReadStopsThePlan(t *testing.T) {
	root := world(t, map[string]string{})
	f := gather(t, root, "")
	read := func(rel string) ([]byte, bool, error) {
		if rel == ".gitignore" {
			return nil, false, errors.New("denied")
		}
		return reader(root)(rel)
	}
	_, err := Build(f, DefaultChoice(f, Answers{}), read)
	if err == nil || err.Error() != ".gitignore: denied" {
		t.Fatalf("err = %v", err)
	}
}

func TestAnEmptyChangeIsEmpty(t *testing.T) {
	if !(Change{Before: "a", After: "a"}).Empty() || (Change{After: "a"}).Empty() {
		t.Error("Empty compares the texts")
	}
}

func TestTheMergeHookWaitsForConsent(t *testing.T) {
	const declared = "[area]\nscope = \"project/demo\"\n"
	root := world(t, map[string]string{".git/": "", configPath: declared})
	f := gather(t, root, "")
	if f.OnMerge {
		t.Fatal("consent read from a declaration without on_merge")
	}
	p := plan(t, f)
	if slices.Contains(actions(p), "merge-hook") || !hasNote(p, "merge-hook: skipped; no declaration here consents") {
		t.Errorf("actions = %v, notes = %v", actions(p), p.Notes)
	}
	// A clone brings the consent along, but no area of this machine.
	writeFile(t, root, configPath, declared+"\n[maintenance]\non_merge = true\n")
	f = gather(t, root, "")
	p = plan(t, f)
	if !f.OnMerge || slices.Contains(actions(p), "merge-hook") || !hasNote(p, "the registry of this machine has no area here") {
		t.Errorf("consent: %v, actions = %v, notes = %v", f.OnMerge, actions(p), p.Notes)
	}
	writeFile(t, os.Getenv("LOOMUX_STATE_DIR"), "registry.toml",
		"[[area]]\nscope = \"project/demo\"\npath = \""+filepath.ToSlash(root)+"\"\n")
	if f := gather(t, root, ""); !f.HookWanted() || !slices.Contains(actions(plan(t, f)), "merge-hook") {
		t.Errorf("registered with consent: actions = %v", actions(plan(t, f)))
	}
}

func TestSameDirComparesByIdentity(t *testing.T) {
	root := t.TempDir()
	if !SameDir(root, strings.ToUpper(root[:1])+root[1:]) || !SameDir(root, filepath.ToSlash(root)+"/") {
		t.Error("another spelling of the root is not the root")
	}
	if SameDir(root, filepath.Join(root, "sub")) || SameDir(root, filepath.Dir(root)) {
		t.Error("a directory below or above counts as the root")
	}
}

func TestTheAreaActionNamesTheWikiAreaAddWillUse(t *testing.T) {
	for files, want := range map[string]string{"": "(wiki wiki)", "docs/": "(wiki docs/wiki)"} {
		layout := map[string]string{}
		if files != "" {
			layout[files] = ""
		}
		root := world(t, layout)
		var describe string
		for _, a := range plan(t, gather(t, root, "")).Actions {
			if a.ID == "area-add" {
				describe = a.Describe
			}
		}
		if !strings.HasSuffix(describe, want) {
			t.Errorf("%q: area-add = %q, want %s", files, describe, want)
		}
	}
}

func TestAreaAddOverAnExistingConfigurationBringsNoMergeHook(t *testing.T) {
	// area add keeps a configuration that stands whole, so it writes no
	// consent into one without [area].
	root := world(t, map[string]string{".git/": "", configPath: "[commit]\nlanguage = \"de\"\n"})
	f := gather(t, root, "")
	c := DefaultChoice(f, Answers{})
	c.CommitLanguage = "en"
	p, err := Build(f, c, reader(root))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(actions(p), "area-add") || slices.Contains(actions(p), "merge-hook") ||
		!hasNote(p, "merge-hook: skipped; no declaration here consents") || hasNote(p, "area-add writes [area]") {
		t.Errorf("actions = %v, notes = %v", actions(p), p.Notes)
	}
}

func TestThePartAreaNamesTheWikiAreaAddWillUse(t *testing.T) {
	root := world(t, map[string]string{"docs/": ""})
	for _, p := range Parts(gather(t, root, "")) {
		if p.ID == "area" && !strings.HasSuffix(p.Label, "default wiki, docs/wiki") {
			t.Errorf("label = %q", p.Label)
		}
	}
}

func TestAnOwnEntryUnderAnOldMatcherGetsABlockForTheToolItLacks(t *testing.T) {
	settings := `{"hooks": {"PreToolUse": [{"matcher": "Write|Edit|NotebookEdit|Bash|PowerShell", "hooks": ` +
		`[{"type": "command", "command": "loomux hook pre-tool-use --host claude"}]}]}}`
	root := world(t, map[string]string{".claude/settings.json": settings})
	p := plan(t, gather(t, root, ""))
	c, _ := changeOf(p, ".claude/settings.json")
	if strings.Count(c.After, "hook pre-tool-use") != 2 || !strings.Contains(c.After, `"matcher": "MultiEdit|Grep|mcp__loomux__graph_find_code|mcp__loomux__graph_file_api|mcp__loomux__graph_trace_calls|mcp__loomux__graph_find_all|mcp__loomux__graph_repo_map|mcp__loomux__graph_blast"`) ||
		!hasNote(p, ".claude/settings.json: PreToolUse: kept an own entry under matcher Write|Edit|NotebookEdit|Bash|PowerShell; added one for MultiEdit|Grep|mcp__loomux__graph_find_code|mcp__loomux__graph_file_api|mcp__loomux__graph_trace_calls|mcp__loomux__graph_find_all|mcp__loomux__graph_repo_map|mcp__loomux__graph_blast") {
		t.Errorf("settings =\n%s\nnotes = %v", c.After, p.Notes)
	}
}

func TestAChangeNamesTheBinaryItsFileCalls(t *testing.T) {
	root := world(t, map[string]string{"go.mod": goMod, ".git/": ""})
	f := gather(t, root, "")
	p := plan(t, f)
	for path, want := range map[string]string{
		mcpPath:                 hostfile.Canonical,
		".claude/settings.json": f.Binary,
		".githooks/pre-commit":  f.Binary,
		"AGENTS.md":             "",
		".gitignore":            "",
	} {
		ch, ok := changeOf(p, path)
		if !ok {
			t.Errorf("%s not planned", path)
			continue
		}
		if ch.Binary != want {
			t.Errorf("%s: Binary = %q, want %q", path, ch.Binary, want)
		}
	}
}

const oldPreCommit = "#!/bin/sh\n# loomux pre-commit hook: the check chain of .loomux/config.toml.\nexec \"${LOCALAPPDATA}/loomux/bin/loomux.exe\" check precommit\n"

// withoutArea is the default choice with the area part off: a run that
// writes no configuration at all into a plain Go project.
func withoutArea(t *testing.T, root string) Plan {
	t.Helper()
	f := gather(t, root, "")
	c := DefaultChoice(f, Answers{})
	c.Parts["area"] = false
	p, err := Build(f, c, reader(root))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A project that had neither a configuration, nor the file, nor a pre-commit
// hook of loomux before the run starts in probation -- whether or not the
// run writes a configuration. In a plain Go project init writes none
// itself; area add does, or nobody.
func TestAProjectWithoutAConfigurationStartsInProbation(t *testing.T) {
	empty := verify.ArmedSet{Exists: true}.Text()
	// area add writes the configuration.
	root := world(t, map[string]string{"go.mod": goMod, ".git/": ""})
	p := plan(t, gather(t, root, ""))
	if _, ok := changeOf(p, configPath); ok || !slices.Contains(actions(p), "area-add") {
		t.Fatalf("the world must leave the configuration to area add: %v %v", paths(p), actions(p))
	}
	if ch, ok := changeOf(p, armedPath); !ok || ch.After != empty || ch.Exists || ch.Part != "config" {
		t.Fatalf("beside area add: %+v %v", ch, ok)
	}
	// Nobody writes one: the file is planned all the same.
	p = withoutArea(t, root)
	if _, ok := changeOf(p, configPath); ok || slices.Contains(actions(p), "area-add") {
		t.Fatalf("the world must write no configuration: %v %v", paths(p), actions(p))
	}
	if ch, ok := changeOf(p, armedPath); !ok || ch.After != empty {
		t.Fatalf("without any configuration: %+v %v", ch, ok)
	}
	// init writes one itself: a uv project gets a rule.
	root = world(t, map[string]string{"uv.lock": "", ".git/": ""})
	p = plan(t, gather(t, root, ""))
	if _, ok := changeOf(p, configPath); !ok {
		t.Fatalf("the world must plan a configuration: %v", paths(p))
	}
	if ch, ok := changeOf(p, armedPath); !ok || ch.After != empty {
		t.Fatalf("beside init's own configuration: %+v %v", ch, ok)
	}
}

// A pre-commit hook of loomux says the project was set up before: a Go
// project that has run loomux for months without a configuration keeps its
// armed gate when init renews its hook. The old one-liner counts, the new
// form counts, and so does a hook a human added a line to; a foreign hook
// does not, and neither does a loomux hook where git does not look. The
// hook directory is the one init reads and writes: core.hooksPath where it
// is set, git's own where hooks live there, .githooks otherwise.
func TestALoomuxHookMeansTheProjectWasSetUp(t *testing.T) {
	newForm := gitfiles.Hooks("/opt/loomux")["pre-commit"]
	for name, c := range map[string]struct {
		files     map[string]string
		hooksPath string
		starts    bool
	}{
		"nothing":                            {map[string]string{}, "", true},
		"the old loomux hook":                {map[string]string{".githooks/pre-commit": oldPreCommit}, ".githooks", false},
		"the new loomux hook":                {map[string]string{".githooks/pre-commit": newForm}, ".githooks", false},
		"a loomux hook with a line more":     {map[string]string{".githooks/pre-commit": oldPreCommit + "echo done\n"}, ".githooks", false},
		"a fresh clone, no hooksPath yet":    {map[string]string{".githooks/pre-commit": oldPreCommit}, "", false},
		"a loomux hook under core.hooksPath": {map[string]string{"tools/hooks/pre-commit": oldPreCommit}, "tools/hooks", false},
		"a loomux hook in git's own":         {map[string]string{".git/hooks/pre-commit": oldPreCommit}, "", false},
		"a foreign hook":                     {map[string]string{".githooks/pre-commit": "#!/bin/sh\nsh ci/gate.sh\n"}, ".githooks", true},
		"a loomux hook git does not run":     {map[string]string{"old-hooks/pre-commit": oldPreCommit}, ".githooks", true},
		"git's own beside core.hooksPath":    {map[string]string{".git/hooks/pre-commit": oldPreCommit}, ".githooks", true},
	} {
		files := map[string]string{"go.mod": goMod, ".git/": ""}
		for path, text := range c.files {
			files[path] = text
		}
		root := world(t, files)
		if _, ok := changeOf(plan(t, gather(t, root, c.hooksPath)), armedPath); ok != c.starts {
			t.Errorf("%s: armed.toml planned %v, want %v", name, ok, c.starts)
		}
	}
	// A hook directory outside the project -- an absolute core.hooksPath, or
	// the common .git/hooks of a linked worktree -- is read where it lies:
	// init writes no hook there, but git runs the one it finds. A loomux hook
	// there says the project was set up; a foreign one does not, nor does a
	// file of that name at the root, where no hook directory is.
	outside := t.TempDir()
	writeFile(t, outside, "pre-commit", oldPreCommit)
	root := world(t, map[string]string{"go.mod": goMod, ".git/": "", "pre-commit": "#!/bin/sh\nsh ci/gate.sh\n"})
	if _, ok := changeOf(plan(t, gather(t, root, outside)), armedPath); ok {
		t.Error("a loomux hook in a hook directory outside the project put it into probation")
	}
	writeFile(t, outside, "pre-commit", "#!/bin/sh\nsh ci/gate.sh\n")
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", "pre-commit": oldPreCommit})
	if _, ok := changeOf(plan(t, gather(t, root, outside)), armedPath); !ok {
		t.Error("a foreign hook outside the project kept the project out of probation")
	}
	// git's own hook directory outside the project, as in a linked worktree:
	// the facts carry its pre-commit hook, which the plan cannot read itself.
	f := gather(t, root, "")
	f.GitHooksDir, f.GitHooksLive, f.HookPreCommit = outside, true, oldPreCommit
	if _, ok := changeOf(plan(t, f), armedPath); ok {
		t.Error("a loomux hook in the common hook directory put a linked worktree into probation")
	}
	f.HookPreCommit = "#!/bin/sh\nsh ci/gate.sh\n"
	if _, ok := changeOf(plan(t, f), armedPath); !ok {
		t.Error("a foreign hook in the common hook directory kept a linked worktree out of probation")
	}
}

// A project that has a configuration is not put into probation behind its
// back, a file that stands is left as it is, and the file goes with the
// config part.
func TestAProjectThatIsSetUpGetsNoProbation(t *testing.T) {
	root := world(t, map[string]string{"go.mod": goMod, ".git/": "", configPath: "[commit]\nlanguage = \"de\"\n"})
	if _, ok := changeOf(plan(t, gather(t, root, "")), armedPath); ok {
		t.Fatal("armed.toml planned over a standing configuration")
	}
	// The file without a configuration: a human's `gate disarm --all`, or a
	// run of init before area add was chosen. It is not written over.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", armedPath: "armed = [\"lint/go@.\"]\n"})
	for name, p := range map[string]Plan{"with area add": plan(t, gather(t, root, "")), "without": withoutArea(t, root)} {
		if _, ok := changeOf(p, armedPath); ok {
			t.Errorf("%s: a standing armed.toml is planned over: %v", name, paths(p))
		}
	}
	// The config part deselected: nothing of it is written, the file included.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": ""})
	f := gather(t, root, "")
	c := DefaultChoice(f, Answers{})
	c.Parts["config"] = false
	p, err := Build(f, c, reader(root))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := changeOf(p, armedPath); ok {
		t.Fatalf("armed.toml planned without the config part: %v", paths(p))
	}
}

func TestOurOwnOlderPreCommitHookIsReplaced(t *testing.T) {
	root := world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": oldPreCommit})
	p := plan(t, gather(t, root, ".githooks"))
	ch, ok := changeOf(p, ".githooks/pre-commit")
	if !ok || !ch.Exists || ch.Before != oldPreCommit || !verify.HookArms(ch.After) || ch.Binary != "" {
		t.Fatalf("%+v %v", ch, ok)
	}
	if hasNote(p, ".githooks/pre-commit: kept") || hasNote(p, "does not arm lanes") {
		t.Fatalf("notes %v", p.Notes)
	}
	// Renewing the hook starts no probation: the hook says loomux was here.
	if _, ok := changeOf(p, armedPath); ok {
		t.Fatalf("armed.toml planned beside the renewed hook: %v", paths(p))
	}
	// The hook keeps the binary it called, not the one this run would call.
	moved := strings.Replace(oldPreCommit, "${LOCALAPPDATA}/loomux/bin/loomux.exe", "./bin/loomux.exe", 1)
	other := world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": moved})
	if mc, ok := changeOf(plan(t, gather(t, other, ".githooks")), ".githooks/pre-commit"); !ok || mc.After != gitfiles.Hooks("./bin/loomux.exe")["pre-commit"] {
		t.Fatalf("another binary: %q %v", mc.After, ok)
	}
	// Replaced once: the new form plans nothing and is named as kept.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": ch.After, configPath: "[commit]\nlanguage = \"de\"\n"})
	p = plan(t, gather(t, root, ".githooks"))
	if _, ok := changeOf(p, ".githooks/pre-commit"); ok || !hasNote(p, ".githooks/pre-commit: kept; it runs a gate already") || hasNote(p, "does not arm lanes") {
		t.Fatalf("%v %v", paths(p), p.Notes)
	}
	// Only the pre-commit hook is replaced: the same text under another name
	// is a hook of the project.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/commit-msg": oldPreCommit})
	p = plan(t, gather(t, root, ".githooks"))
	if _, ok := changeOf(p, ".githooks/commit-msg"); ok || !hasNote(p, ".githooks/commit-msg: kept") {
		t.Fatalf("another hook: %v %v", paths(p), p.Notes)
	}
}

// A hook init did not write stays, and where the project has or gets the
// file, the plan says that this hook arms nothing.
func TestAForeignPreCommitHookIsKeptAndNamed(t *testing.T) {
	const foreign = "#!/bin/sh\nsh ci/gate.sh\n"
	const note = ".githooks/pre-commit: does not arm lanes; call `loomux check precommit --arm` there, or arm by hand with `loomux gate arm`"
	// The hint is the one the session start and the status report give.
	if !strings.HasSuffix(note, ": does not arm lanes; "+verify.HowToArm) {
		t.Fatalf("the hint differs from verify.HowToArm %q", verify.HowToArm)
	}
	root := world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": foreign})
	p := plan(t, gather(t, root, ".githooks"))
	if _, ok := changeOf(p, ".githooks/pre-commit"); ok || !hasNote(p, ".githooks/pre-commit: kept; it runs a gate already") || !hasNote(p, note) {
		t.Fatalf("a new project: %v %v", paths(p), p.Notes)
	}
	// Without the file, now or after this run, there is nothing to arm.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": foreign, configPath: "[commit]\nlanguage = \"de\"\n"})
	if p = plan(t, gather(t, root, ".githooks")); hasNote(p, "does not arm lanes") {
		t.Fatalf("no file: %v", p.Notes)
	}
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": foreign, configPath: "[commit]\nlanguage = \"de\"\n", armedPath: "armed = []\n"})
	if p = plan(t, gather(t, root, ".githooks")); !hasNote(p, note) {
		t.Fatalf("a project in probation: %v", p.Notes)
	}
	// A foreign hook that arms is not named.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": "#!/bin/sh\nloomux check precommit --arm\n", armedPath: "armed = []\n", configPath: "[commit]\nlanguage = \"de\"\n"})
	if p = plan(t, gather(t, root, ".githooks")); hasNote(p, "does not arm lanes") {
		t.Fatalf("a hook that arms: %v", p.Notes)
	}
	// A hook that runs no gate at all is named as well.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": "#!/bin/sh\nnpm test\n", armedPath: "armed = []\n", configPath: "[commit]\nlanguage = \"de\"\n"})
	if p = plan(t, gather(t, root, ".githooks")); !hasNote(p, note) || !hasNote(p, ".githooks/pre-commit: kept; a hook of the project is already there") {
		t.Fatalf("a hook without a gate: %v", p.Notes)
	}
	// Only a pre-commit hook arms: a kept hook of another name is not named.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-push": foreign, armedPath: "armed = []\n", configPath: "[commit]\nlanguage = \"de\"\n"})
	if p = plan(t, gather(t, root, ".githooks")); hasNote(p, "does not arm lanes") || !hasNote(p, ".githooks/pre-push: kept") {
		t.Fatalf("another hook: %v", p.Notes)
	}
}

func TestProjectReaderReportsAMissingFileAsAbsent(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a", "b.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	read := ProjectReader(root)
	if data, ok, err := read("a/b.txt"); string(data) != "x" || !ok || err != nil {
		t.Errorf("present file: %q %v %v", data, ok, err)
	}
	if data, ok, err := read("a/none.txt"); data != nil || ok || err != nil {
		t.Errorf("missing file: %q %v %v", data, ok, err)
	}
	if _, ok, err := read("a"); ok || err == nil {
		t.Errorf("a directory is an error, not absent: %v %v", ok, err)
	}
}

// A checked-in hook of ours that still calls ${LOCALAPPDATA} alone blocks
// every commit away from Windows (exit 127); init moves its program path to
// the state expression and leaves a hook of the project alone.
func TestOurOwnLegacyGitHooksAreMigrated(t *testing.T) {
	const legacyArm = "#!/bin/sh\n# loomux pre-commit hook: the check chain of .loomux/config.toml.\nexec \"${LOCALAPPDATA}/loomux/bin/loomux.exe\" check precommit --arm\n"
	const legacyMsg = "#!/bin/sh\n# loomux commit-msg hook: the commit rules of [commit].\nexec \"${LOCALAPPDATA}/loomux/bin/loomux.exe\" check commit-msg \"$1\"\n"
	const foreign = "#!/bin/sh\nexec \"${LOCALAPPDATA}/loomux/bin/loomux.exe\" check commit-msg \"$1\"\n"
	root := world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": legacyArm, ".githooks/commit-msg": legacyMsg})
	p := plan(t, gather(t, root, ".githooks"))
	for name, text := range map[string]string{"pre-commit": legacyArm, "commit-msg": legacyMsg} {
		ch, ok := changeOf(p, ".githooks/"+name)
		if !ok || !ch.Exists || ch.Before != text || ch.After != gitfiles.Hooks(hostfile.Canonical)[name] {
			t.Errorf("%s: %+v %v", name, ch, ok)
		}
		if hasNote(p, ".githooks/"+name+": kept") {
			t.Errorf("%s named as kept: %v", name, p.Notes)
		}
	}
	// The old three-line pre-commit hook is both renewed and migrated.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/pre-commit": oldPreCommit})
	if ch, ok := changeOf(plan(t, gather(t, root, ".githooks")), ".githooks/pre-commit"); !ok || ch.After != gitfiles.Hooks(hostfile.Canonical)["pre-commit"] {
		t.Errorf("the oldest form: %+v %v", ch, ok)
	}
	// Nothing without our marker line is rewritten.
	root = world(t, map[string]string{"go.mod": goMod, ".git/": "", ".githooks/commit-msg": foreign})
	p = plan(t, gather(t, root, ".githooks"))
	if _, ok := changeOf(p, ".githooks/commit-msg"); ok || !hasNote(p, ".githooks/commit-msg: kept") {
		t.Errorf("a foreign hook: %v %v", paths(p), p.Notes)
	}
}

// agy runs its hooks through cmd.exe, so away from Windows init plans no
// entries for it and says so once; the trust note and the advice to run
// loomux upgrade lead nowhere there and are left out.
func TestAntigravityIsSkippedAwayFromWindows(t *testing.T) {
	root := world(t, map[string]string{".agents/skills/": "", ".git/": "", "go.mod": checkoutGoMod})
	f := gather(t, root, "")
	f.GOOS = "linux"
	c := DefaultChoice(f, Answers{})
	if !slices.Contains(c.Hosts, hosts.HostAntigravity) {
		t.Fatalf("hosts = %v", c.Hosts)
	}
	p, err := Build(f, c, reader(root))
	if err != nil {
		t.Fatal(err)
	}
	const want = "antigravity: no entries; agy runs hooks through cmd.exe, which exists on Windows only"
	if n := strings.Count(strings.Join(p.Notes, "\n"), want); n != 1 {
		t.Errorf("%d notes of %q in %v", n, want, p.Notes)
	}
	if hasNote(p, agyTrust) || hasNote(p, "run loomux upgrade") || hasNote(p, "development build") {
		t.Errorf("notes = %v", p.Notes)
	}
	if _, ok := changeOf(p, ".agents/hooks.json"); ok {
		t.Errorf("entries planned for agy: %v", paths(p))
	}
	// The same project on Windows keeps its notes.
	f.GOOS = "windows"
	if p, err = Build(f, c, reader(root)); err != nil || !hasNote(p, agyTrust) || hasNote(p, want) {
		t.Errorf("windows: %v, notes = %v", err, p.Notes)
	}
}
