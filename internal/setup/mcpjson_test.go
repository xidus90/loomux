package setup

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/gitenv"
	"github.com/xidus90/loomux/internal/setup/hostfile"
)

func TestABrokenMCPFileStopsThePlan(t *testing.T) {
	for _, text := range []string{"{not json", "[]", `{"mcpServers": []}`} {
		root := world(t, map[string]string{".mcp.json": text})
		_, err := Build(gather(t, root, ""), DefaultChoice(gather(t, root, ""), Answers{}), reader(root))
		if err == nil || !strings.Contains(err.Error(), ".mcp.json") {
			t.Errorf("%s: err = %v", text, err)
		}
	}
}

func TestAnExistingMCPFileKeepsItsServers(t *testing.T) {
	text := "{\"other\": 1, \"mcpServers\": {\"z\": {\"b\": 1, \"a\": 2}}}"
	root := world(t, map[string]string{".mcp.json": text})
	mcp, _ := changeOf(plan(t, gather(t, root, "")), ".mcp.json")
	want := "{\n  \"other\": 1,\n  \"mcpServers\": {\n    \"z\": {\n      \"b\": 1,\n      \"a\": 2\n    },\n    \"loomux\": {"
	if !mcp.Exists || !strings.HasPrefix(mcp.After, want) {
		t.Errorf(".mcp.json =\n%s", mcp.After)
	}
	// A server loomux of the project stays as it is.
	root = world(t, map[string]string{".mcp.json": `{"mcpServers": {"loomux": {"command": "x"}}}`})
	if _, ok := changeOf(plan(t, gather(t, root, "")), ".mcp.json"); ok {
		t.Errorf("an existing loomux server is rewritten")
	}
	// An object without mcpServers gains it.
	root = world(t, map[string]string{".mcp.json": `{"a": true}`})
	mcp, _ = changeOf(plan(t, gather(t, root, "")), ".mcp.json")
	if !strings.HasPrefix(mcp.After, "{\n  \"a\": true,\n  \"mcpServers\": {") {
		t.Errorf(".mcp.json =\n%s", mcp.After)
	}
}

func TestAUserScopeServerLeavesMCPJsonAlone(t *testing.T) {
	root := world(t, map[string]string{})
	f := gather(t, root, "")
	f.UserMCP = true
	p := plan(t, f)
	if _, ok := changeOf(p, ".mcp.json"); ok || !hasNote(p, "user scope") {
		t.Errorf("changes = %v, notes = %v", paths(p), p.Notes)
	}
}

func TestAnMCPFileKeepsForeignCommandsUnescaped(t *testing.T) {
	text := `{"mcpServers": {"a<b>": {"command": "a && b", "args": ["<x>"]}}}`
	root := world(t, map[string]string{".mcp.json": text})
	mcp, _ := changeOf(plan(t, gather(t, root, "")), ".mcp.json")
	for _, want := range []string{`"a<b>"`, `"a && b"`, `"<x>"`} {
		if !strings.Contains(mcp.After, want) {
			t.Errorf("no %s in\n%s", want, mcp.After)
		}
	}
}

func TestTheMCPAliasHoldsNoBraceExpansion(t *testing.T) {
	if strings.Contains(mcpAlias, "${") {
		t.Errorf("Claude Code would expand %q", mcpAlias)
	}
}

func TestTheMCPAliasRunsTheInstalledBinary(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git on PATH")
	}
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	bin := filepath.Join(state, "loomux", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "loomux.exe"), self, 0o755); err != nil {
		t.Fatal(err)
	}
	// The server starts where Claude Code started it: below the top of the
	// repository, in a directory that is a project of its own.
	top := t.TempDir()
	sub := filepath.Join(top, "app", "api")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(git, "init", "-q", top).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	server := ourServer()
	if server.Command != "git" {
		t.Fatalf("command = %q, want git", server.Command)
	}
	// LOCALAPPDATA empty off Windows, so the lookup takes the variable the
	// test sets on every platform and not one of the machine.
	stateVar, other := "XDG_STATE_HOME", "LOCALAPPDATA="
	if runtime.GOOS == "windows" {
		stateVar, other = "LOCALAPPDATA", "XDG_STATE_HOME="
	}
	for name, dir := range map[string]string{"top of the repository": top, "a subdirectory": sub} {
		cmd := exec.Command(git, append(slices.Clone(server.Args), "--x")...)
		cmd.Dir = dir
		cmd.Env = append(gitenv.Environ(), "LOOMUX_FAKE_MCP=1", stateVar+"="+state, other)
		out, err := cmd.CombinedOutput()
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if err != nil || len(lines) != 3 {
			t.Fatalf("%s: output %q, err %v", name, out, err)
		}
		if lines[0] != "fake mcp --channel local --x" {
			t.Errorf("%s: arguments %q", name, lines[0])
		}
		// The working directory is the one the server was started in.
		got, _ := os.Stat(strings.TrimPrefix(lines[1], "cwd "))
		want, _ := os.Stat(dir)
		if got == nil || !os.SameFile(got, want) {
			t.Errorf("%s: %q, want %q", name, lines[1], "cwd "+dir)
		}
		// Git's location of the repository does not reach the server.
		if lines[2] != "leaked" {
			t.Errorf("%s: %q", name, lines[2])
		}
	}
}

func TestMCPReplacesTheOldEntryAndKeepsForeignServers(t *testing.T) {
	other := "    \"other\": {\n      \"command\": \"x  y\",\n      \"args\": [\n        \"${A}\"\n      ]\n    }"
	old := "{\n  \"mcpServers\": {\n    \"loomux\": {\n      \"command\": \"${LOCALAPPDATA}/loomux/bin/loomux.exe\",\n" +
		"      \"args\": [\n        \"mcp\",\n        \"--channel\",\n        \"local\"\n      ]\n    },\n" + other + "\n  }\n}\n"
	got, err := withMCPServer([]byte(old))
	if err != nil {
		t.Fatal(err)
	}
	ours := string(hostfile.EncodeJSON(ourServer(), "    ", "  "))
	want := "{\n  \"mcpServers\": {\n    \"loomux\": " + ours + ",\n" + other + "\n  }\n}\n"
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// The new form is final: a second run changes nothing.
	again, err := withMCPServer(got)
	if err != nil || !bytes.Equal(again, got) {
		t.Errorf("second run: %v\n%s", err, again)
	}
}
