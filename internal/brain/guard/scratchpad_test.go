package guard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestScratchpadOfAClaudeSessionIsOpen(t *testing.T) {
	temp := t.TempDir()
	tempDir = func() string { return temp }
	defer func() { tempDir = os.TempDir }()
	file := filepath.Join(temp, "claude", "C--project", "0b1c-session", "scratchpad", "notes.txt")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	bases := scratchpadRoots()
	resolved, err := ResolvePath(file)
	if err != nil {
		t.Fatal(err)
	}
	if !isScratchpad(resolved, bases) {
		t.Fatalf("%s not recognised below %v", resolved, bases)
	}
}

func TestOnlyTheScratchpadDirectoryIsOpen(t *testing.T) {
	temp := t.TempDir()
	tempDir = func() string { return temp }
	defer func() { tempDir = os.TempDir }()
	bases := scratchpadRoots()
	for _, rel := range []string{
		filepath.Join("claude", "C--project", "0b1c-session", "tasks", "x.output"),
		filepath.Join("claude", "C--project", "scratchpad", "x"),
		filepath.Join("claude", "C--project", "0b1c-session", "scratchpad"),
		filepath.Join("other", "C--project", "0b1c-session", "scratchpad", "x"),
	} {
		path := filepath.Join(temp, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		// An unresolved path is "", which no base encloses: the test would
		// pass whatever the path.
		resolved, err := ResolvePath(path)
		if err != nil {
			t.Fatal(err)
		}
		if isScratchpad(resolved, bases) {
			t.Fatalf("%s must stay closed", rel)
		}
	}
}

func TestScratchpadBaseIsEmptyWhenTempIsNotAbsolute(t *testing.T) {
	tempDir = func() string { return "relative" }
	defer func() { tempDir = os.TempDir }()
	if len(scratchpadRoots()) != 0 {
		t.Fatal("a relative temp directory must open nothing")
	}
}

func TestAnEmptyScratchpadBaseOpensNothing(t *testing.T) {
	// Where temp names no base, a path that looks like a scratchpad is still
	// no scratchpad: the empty base would otherwise be a prefix of every path.
	target := filepath.Join(strangeVolume(), "claude", "p", "s", "scratchpad", "x")
	if isScratchpad(target, nil) {
		t.Fatal("an empty base opened a scratchpad")
	}
}

func TestAScratchpadBaseThatCannotBeResolvedIsLeftOut(t *testing.T) {
	if filepath.Separator != '\\' {
		t.Skip("mklink is the unelevated way to build a link cycle")
	}
	temp := t.TempDir()
	tempDir = func() string { return temp }
	defer func() { tempDir = os.TempDir }()
	loop := filepath.Join(temp, "claude")
	made := exec.Command("cmd", "/c", "mklink", "/J", loop, loop)
	if out, err := made.CombinedOutput(); err != nil {
		t.Skipf("no junction on this machine: %v (%s)", err, out)
	}
	if bases := scratchpadRoots(); len(bases) != 0 {
		t.Fatalf("an unresolvable base was kept: %q", bases)
	}
}

// Claude Code names the session folder claude-<uid> on Linux; Windows has no
// uid, so only the plain name is a base there.
func TestScratchpadBasesFollowThePlatform(t *testing.T) {
	temp := t.TempDir()
	resolved, err := ResolvePath(temp)
	if err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(resolved, "claude")
	perUser := filepath.Join(resolved, "claude-1000")
	if got := scratchpadBases("linux", temp, 1000); len(got) != 2 || got[0] != plain || got[1] != perUser {
		t.Fatalf("linux: got %v, want [%s %s]", got, plain, perUser)
	}
	if got := scratchpadBases("windows", temp, 1000); len(got) != 1 || got[0] != plain {
		t.Fatalf("windows: got %v, want [%s]", got, plain)
	}
	if got := scratchpadBases("linux", "relative", 1000); len(got) != 0 {
		t.Fatalf("a relative temp directory opens nothing, got %v", got)
	}
}

// The folder of another user is not this session's scratchpad, and an agent
// of one user must not write into it.
func TestTheLinuxScratchpadIsThatOfTheOwnUserOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		return
	}
	tmp := t.TempDir()
	temp, _ := scratchpadAt(t)
	state := registryOf(t, tmp, filepath.Join(tmp, "vault", "demo"))
	own := filepath.Join(temp, fmt.Sprintf("claude-%d", os.Getuid()), "p", "s", "scratchpad", "x.md")
	other := filepath.Join(temp, fmt.Sprintf("claude-%d", os.Getuid()+1), "p", "s", "scratchpad", "x.md")
	allow(t, writeCall(own), state)
	deny(t, writeCall(other), state, "lies outside every writable tree")
}

// scratchpadAt points the temp directory at a fresh tree for one test and
// answers the scratchpad of one session inside it.
func scratchpadAt(t *testing.T) (temp, scratchpad string) {
	t.Helper()
	temp = t.TempDir()
	old := tempDir
	tempDir = func() string { return temp }
	t.Cleanup(func() { tempDir = old })
	session := filepath.Join(temp, "claude", "C--work-demo", "0b1c-session")
	return temp, filepath.Join(session, "scratchpad")
}

func TestDecideLetsTheSessionScratchpadThrough(t *testing.T) {
	tmp := t.TempDir()
	_, scratchpad := scratchpadAt(t)
	state := registryOf(t, tmp, filepath.Join(tmp, "vault", "demo"))
	allow(t, writeCall(filepath.Join(scratchpad, "notes.txt")), state)
	allow(t, writeCall(filepath.Join(scratchpad, "deeper", "x.md")), state)
	deny(t, writeCall(filepath.Join(filepath.Dir(scratchpad), "tasks", "x.output")),
		state, "lies outside every writable tree")
}

func TestTheScratchpadPassesWhenTheRegistryCannotBeRead(t *testing.T) {
	tmp := t.TempDir()
	_, scratchpad := scratchpadAt(t)
	state := filepath.Join(tmp, "state")
	write(t, filepath.Join(state, "registry.toml"), "[[area]\n")
	allow(t, writeCall(filepath.Join(scratchpad, "notes.txt")), state)
}

func TestAMixedCallIsJudgedForItsTargetOutsideTheScratchpad(t *testing.T) {
	tmp := t.TempDir()
	_, scratchpad := scratchpadAt(t)
	state := registryOf(t, tmp, filepath.Join(tmp, "vault", "demo"))
	payload := map[string]any{
		"tool_name": "NotebookEdit",
		"tool_input": map[string]any{
			"file_path":     filepath.Join(scratchpad, "a.md"),
			"notebook_path": filepath.Join(tmp, "repo", "a.py"),
		},
	}
	reason := deny(t, payload, state, "lies outside every writable tree")
	if strings.Contains(reason, filepath.Join("scratchpad", "a.md")) {
		t.Fatalf("the refusal names the scratchpad target: %q", reason)
	}
}

func TestAManifestInsideTheScratchpadIsStillRefused(t *testing.T) {
	tmp := t.TempDir()
	_, scratchpad := scratchpadAt(t)
	state := registryOf(t, tmp, filepath.Join(tmp, "vault", "demo"))
	deny(t, writeCall(filepath.Join(scratchpad, ".loomux", "config.toml")), state,
		"the manifest is where the barrier reads its own limits")
}

func TestARefusalNamesTheScratchpadTree(t *testing.T) {
	tmp := t.TempDir()
	scratchpadAt(t)
	state := registryOf(t, tmp, filepath.Join(tmp, "vault", "demo"))
	reason := deny(t, writeCall(filepath.Join(tmp, "repo", "a.py")), state,
		"lies outside every writable tree")
	want := ", plus the session scratchpad below: " +
		scratchpadTrees(scratchpadRoots())
	if !strings.Contains(reason, want) {
		t.Fatalf("the refusal does not name the scratchpad: %q", reason)
	}
}

func TestARefusalWithoutWritableTreesNamesTheScratchpadToo(t *testing.T) {
	tmp := t.TempDir()
	homeAt(t, filepath.Join(tmp, "home"), "")
	scratchpadAt(t)
	state := registryOf(t, tmp, "")
	reason := deny(t, writeCall(filepath.Join(tmp, "out.md")), state,
		"the registry declares no writable wiki path and no workspace")
	want := "nothing outside the agents' memory and the session scratchpad " +
		"below: " + scratchpadTrees(scratchpadRoots()) +
		" may be written"
	if !strings.Contains(reason, want) {
		t.Fatalf("the refusal does not name the scratchpad: %q", reason)
	}
}

func TestARefusalWithoutWritableTreesOrScratchpadNamesOnlyMemory(t *testing.T) {
	tmp := t.TempDir()
	homeAt(t, filepath.Join(tmp, "home"), "")
	tempDir = func() string { return "relative" }
	defer func() { tempDir = os.TempDir }()
	state := registryOf(t, tmp, "")
	deny(t, writeCall(filepath.Join(tmp, "out.md")), state,
		"so nothing outside the agents' memory may be written")
}

func TestARefusalWithoutWritableTreesOrMemoryNamesOnlyTheScratchpad(t *testing.T) {
	tmp := t.TempDir()
	noHome(t, "")
	scratchpadAt(t)
	state := registryOf(t, tmp, "")
	reason := deny(t, writeCall(filepath.Join(tmp, "out.md")), state,
		"the registry declares no writable wiki path and no workspace")
	if strings.Contains(reason, "agents' memory") {
		t.Fatalf("the refusal offers a memory that does not exist: %q", reason)
	}
	if !strings.Contains(reason, "nothing outside the session scratchpad below: ") {
		t.Fatalf("the refusal does not name the scratchpad alone: %q", reason)
	}
}

func TestARefusalWithNothingOpenSaysNothingMayBeWritten(t *testing.T) {
	tmp := t.TempDir()
	noHome(t, "")
	tempDir = func() string { return "relative" }
	defer func() { tempDir = os.TempDir }()
	state := registryOf(t, tmp, "")
	reason := deny(t, writeCall(filepath.Join(tmp, "out.md")), state,
		"so nothing may be written")
	if strings.Contains(reason, "agents' memory") {
		t.Fatalf("the refusal offers a memory that does not exist: %q", reason)
	}
}

// In a world-writable temp directory another user can create the name
// claude-<uid> first, as a symlink or as a directory of their own; a base is
// open only while it is absent or a real directory of this user.
func TestALinuxScratchpadBaseMustBeADirectoryOfTheOwnUser(t *testing.T) {
	const uid = 1000
	old := owner
	defer func() { owner = old }()
	ownedBy := func(u int) func(os.FileInfo) (int, bool) {
		return func(os.FileInfo) (int, bool) { return u, true }
	}
	temp := t.TempDir()
	resolved, err := ResolvePath(temp)
	if err != nil {
		t.Fatal(err)
	}
	perUser := filepath.Join(resolved, "claude-1000")
	has := func() bool {
		for _, b := range scratchpadBases("linux", temp, uid) {
			if b == perUser {
				return true
			}
		}
		return false
	}
	owner = ownedBy(uid)
	if !has() {
		t.Fatal("an absent base is a base a write creates")
	}
	if err := os.Mkdir(filepath.Join(temp, "claude-1000"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !has() {
		t.Error("a directory of the user is left out")
	}
	owner = ownedBy(uid + 1)
	if has() {
		t.Error("a directory of another user is open")
	}
	owner = func(os.FileInfo) (int, bool) { return 0, false }
	if has() {
		t.Error("a directory with no known owner is open")
	}
	// The windows arm asks nobody: the temp directory is the user's own.
	if got := scratchpadBases("windows", temp, uid); len(got) != 1 {
		t.Errorf("windows: %v", got)
	}
	owner = ownedBy(uid)
	if err := os.Remove(filepath.Join(temp, "claude-1000")); err != nil {
		t.Fatal(err)
	}
	// A file is no base, nor is a link to a directory of the user's own.
	if err := os.WriteFile(filepath.Join(temp, "claude-1000"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if has() {
		t.Error("a file is open")
	}
	if err := os.Remove(filepath.Join(temp, "claude-1000")); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(temp, "elsewhere")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(temp, "claude-1000")); err != nil {
		t.Skip("no symlinks here: " + err.Error())
	}
	if has() {
		t.Error("a symlink is open")
	}
	for _, b := range scratchpadBases("linux", temp, uid) {
		if b == filepath.Join(resolved, "elsewhere") {
			t.Error("the link's target stands in as a base")
		}
	}
}

func TestTheScratchpadBaseOfTheMachineIsAsTheProcessSeesIt(t *testing.T) {
	info, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if uid, ok := fileOwner(info); runtime.GOOS == "windows" && ok {
		t.Errorf("Windows knows an owner: %d", uid)
	} else if runtime.GOOS != "windows" && (!ok || uid != os.Getuid()) {
		t.Errorf("owner %d, %v; want the process's own %d", uid, ok, os.Getuid())
	}
}
