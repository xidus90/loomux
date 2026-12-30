package hooks

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/xidus90/loomux/internal/detect"
	"github.com/xidus90/loomux/internal/setup/hostfile"
	"github.com/xidus90/loomux/internal/swap"
	"github.com/xidus90/loomux/internal/verify"
)

func TestRunStatus(t *testing.T) {
	tmp := t.TempDir()

	// 1. Create a dummy python + wiki project
	if err := os.WriteFile(filepath.Join(tmp, "pyproject.toml"), []byte("[project]\nname=\"test\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "uv.lock"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmp, ".loomux"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".loomux", "config.toml"), []byte("[area]\nscope=\"test\"\nwiki=true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmp, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	settingsJSON := `{
		"hooks": {
			"PreToolUse": [{"hooks": [{"command": "loomux hook pre-tool-use"}]}],
			"PostToolUse": [{"hooks": [{"command": "loomux hook post-tool-use"}, {"command": "python format_on_edit.py"}]}]
		}
	}`
	if err := os.WriteFile(filepath.Join(tmp, ".claude", "settings.json"), []byte(settingsJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Status(&stdout, &stderr, tmp)
	if code != ExitOK {
		t.Fatalf("expected ExitOK (0), got %d", code)
	}

	out := stdout.String()
	if !strings.Contains(out, "loomux Hook Inspection") {
		t.Fatalf("expected header, got %s", out)
	}
	// The lanes are the edit profile as the presets lay it out, not a list of
	// their own.
	for _, want := range []string{
		"     * python (*.py) lint: uvx ruff check . --output-format=concise [preset]\n",
		"     * python (*.py) types: uv run --with mypy mypy --no-error-summary --no-pretty --exclude-gitignore . [preset]\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output, got %s", want, out)
		}
	}
	// The lane is named by the command this binary carries.
	if !strings.Contains(out, "loomux lint") {
		t.Fatalf("expected the wiki lane to name 'loomux lint', got %s", out)
	}
	if strings.Contains(out, "brain lint") || strings.Contains(out, "brain wiki-gate") {
		t.Fatalf("no line may name a retired binary as what loomux runs, got %s", out)
	}
	// An entry of another tool is left alone, not reported.
	if strings.Contains(out, "format_on_edit.py") {
		t.Fatalf("an entry of another tool is not reported, got %s", out)
	}
}

func TestRunStatusAllStacks(t *testing.T) {
	tmp := t.TempDir()

	// Add files for all stacks
	files := map[string]string{
		"project.godot":      "",
		"CMakeLists.txt":     "cmake_minimum_required(VERSION 3.20)",
		"tsconfig.json":      "{}",
		"package.json":       `{"devDependencies": {"vue": "3"}}`,
		"App.vue":            "<template></template>",
		"App.svelte":         "<script></script>",
		"style.css":          "body {}",
		"index.html":         "<html></html>",
		"script.sh":          "#!/bin/sh",
		".sqlfluff":          "[sqlfluff]\ndialect = ansi\n",
		"query.sql":          "SELECT 1;",
		"Cargo.toml":         "[package]\nname=\"sample\"\nversion=\"0.1.0\"\n",
		"go.mod":             "module sample\ngo 1.24\n",
		".golangci.yml":      "",
		"pyrightconfig.json": "{}",
		"requirements.txt":   "pytest",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(tmp, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Settings with no hooks wired
	if err := os.MkdirAll(filepath.Join(tmp, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".claude", "settings.json"), []byte(`{"hooks":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Status(&stdout, &stderr, tmp)
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d", code)
	}

	out := stdout.String()
	// Each lane in the form post-edit runs it: the on-file command where the
	// preset has one.
	for _, expected := range []string{
		"gdscript (*.gd) lint: uvx --python <3.15 --with setuptools<81 --from gdtoolkit gdlint {file} ; uvx --python <3.15 --with setuptools<81 --from gdtoolkit gdformat --check {file} [preset]",
		"cpp (*.c, *.cc, *.cpp, *.cxx, *.h, *.hpp) lint: clang-format --dry-run --Werror {file} [preset]",
		"cpp (*.c, *.cc, *.cpp, *.cxx, *.h, *.hpp) types: cmake --build build --parallel [preset]",
		"typescript (*.cjs, *.cts, *.js, *.jsx, *.mjs, *.mts, *.ts, *.tsx) lint: npx eslint --cache {file} [preset]",
		"vue (*.vue) types: npx vue-tsc --noEmit [preset]",
		"svelte (*.svelte) types: npx svelte-check [preset]",
		"css (*.css, *.less, *.sass, *.scss) lint: {stylelint} {stylelint-config} {file} [preset]",
		"html (*.htm, *.html) lint: {html-validate} --preset standard {file} [preset]",
		"shell (*.bash, *.bats, *.sh, *.zsh) lint: shellcheck -x -P SCRIPTDIR {file} [preset]",
		"sql (*.sql) lint: uvx sqlfluff lint {file} [preset]",
		"rust (*.rs) lint: cargo fmt --check -- {file} [preset]",
		"rust (*.rs) types: cargo check --workspace --all-targets [preset]",
		"go (*.go) lint: go vet ./... ; {loomux} check gofmt {file} [preset, parallel]",
		"python (*.py) types: uv run pyright [",
		"\nWiki: Inactive / Disabled",
	} {
		if !strings.Contains(out, expected) {
			t.Fatalf("expected output to contain %q, but got:\n%s", expected, out)
		}
	}
	// No preset runs these; the old list printed them anyway. golangci-lint
	// itself stays in the detected signals above.
	for _, gone := range []string{"golangci-lint run", "clang-format -i", "dmypy"} {
		if strings.Contains(out, gone) {
			t.Fatalf("no lane runs %q, but the report names it:\n%s", gone, out)
		}
	}
}

// The wiki line and the lane list answer from the same place.
//
// A loomux project declares its bundle as `[layout] wiki`, which detection
// does not read: the report listed the stack `wiki`, printed the wiki lane --
// and called the wiki disabled three lines above. It also read the bundle
// directory from detection, so the lane line named a directory nobody created.
func TestStatusReportsTheDeclaredWikiAsActive(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, ".loomux"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".loomux", "config.toml"),
		[]byte("[area]\nscope = \"project/x\"\n[layout]\nwiki = \"notes\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmp, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := Status(&stdout, &stderr, tmp); code != ExitOK {
		t.Fatalf("code %d", code)
	}
	out := stdout.String()
	if strings.Contains(out, "Wiki: Inactive") {
		t.Fatalf("the report lists the wiki stack and calls the wiki disabled:\n%s", out)
	}
	// At the start of a line: nothing precedes the word.
	for _, want := range []string{"\nWiki: Active", "'notes'", "*.md (in notes)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in:\n%s", want, out)
		}
	}
}

// The audit names the loomux hooks the settings wire and nothing else: an
// entry of another tool is neither listed nor judged.
func TestStatusReportsOnlyTheLoomuxHooks(t *testing.T) {
	tmp := t.TempDir()
	claudeDir := filepath.Join(tmp, ".claude")
	_ = os.MkdirAll(claudeDir, 0o755)
	_ = os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(`{
		"hooks": {
			"PreToolUse": [{"hooks": [{"command": "loomux hook pre-tool-use --host claude"}]}],
			"Stop": [{"hooks": [{"command": "loomux hook stop --host claude"}, {"command": "other-tool hook stop"}]}]
		}
	}`), 0o644)

	var stdout, stderr bytes.Buffer
	if code := Status(&stdout, &stderr, tmp); code != ExitOK {
		t.Fatalf("code %d", code)
	}
	out := stdout.String()
	for _, want := range []string{
		" [OK] PreToolUse: 'loomux hook pre-tool-use' installed",
		" [OK] Stop: 'loomux hook stop' installed",
		" Hook Audit (.claude/settings.json)",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in:\n%s", want, out)
		}
	}
	for _, gone := range []string{"legacy", "superseded", "other-tool", "Redundan", "obsolete"} {
		if strings.Contains(out, gone) {
			t.Fatalf("the report names %q:\n%s", gone, out)
		}
	}
}

func TestInstalledEventsEdgeCases(t *testing.T) {
	tmp := t.TempDir()

	// 1. Missing settings file
	installed := installedEvents(tmp)
	if len(installed) != 0 {
		t.Fatalf("expected empty for missing settings, got installed=%v", installed)
	}

	// 2. Invalid JSON in settings file
	claudeDir := filepath.Join(tmp, ".claude")
	_ = os.MkdirAll(claudeDir, 0o755)
	_ = os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte("invalid json"), 0o644)
	installed = installedEvents(tmp)
	if len(installed) != 0 {
		t.Fatalf("expected empty for invalid json, got installed=%v", installed)
	}

	// 3. Entries of other tools install nothing, `hook stop` in their command
	// line included.
	otherToolJSON := `{
		"hooks": {
			"PreToolUse": [
				{"hooks": [{"command": "python guard_paths.py"}]}
			],
			"Stop": [
				{"hooks": [{"command": "other-tool hook stop"}]}
			]
		}
	}`
	_ = os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(otherToolJSON), 0o644)
	installed = installedEvents(tmp)
	if len(installed) != 0 {
		t.Fatalf("expected no loomux hook installed, got %v", installed)
	}

	// 4. Five of the events this binary serves, each named once: every one is
	// reported and an event nobody wired is not. What this fixture cannot show
	// is which entry `stop` came from -- fixture 5 pins that.
	allLoomuxJSON := `{
		"hooks": {
			"PreToolUse": [{"hooks": [{"command": "loomux hook pre-tool-use --host claude"}]}],
			"PostToolUse": [{"hooks": [{"command": "loomux hook post-tool-use --host claude"}]}],
			"SessionStart": [{"hooks": [{"command": "loomux hook session-start --host claude"}]}],
			"Stop": [{"hooks": [{"command": "loomux hook stop --host claude"}]}],
			"SubagentStop": [{"hooks": [{"command": "loomux hook subagent-stop --host claude"}]}]
		}
	}`
	_ = os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(allLoomuxJSON), 0o644)
	installed = installedEvents(tmp)
	for _, event := range []string{"pre-tool-use", "post-tool-use", "session-start", "stop", "subagent-stop"} {
		if installed[event] == "" {
			t.Fatalf("%s not seen in %v", event, installed)
		}
	}
	if installed["subagent-start"] != "" {
		t.Fatalf("subagent-start is not wired here, got %v", installed)
	}

	// 5. The word after `hook` is read whole. Only the subagent hook is wired
	// here, so a matcher that looked for the bare event name -- `stop`
	// anywhere in the command, or behind a word boundary that `-` satisfies
	// -- would report a stop gate this project does not have, and the report
	// would call the turn end guarded when nothing guards it. The literal
	// `hook stop` as a substring is not what this catches: `hook subagent-stop`
	// does not contain it.
	_ = os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(
		`{"hooks":{"SubagentStop":[{"hooks":[{"command":"loomux hook subagent-stop --host claude"}]}]}}`), 0o644)
	installed = installedEvents(tmp)
	if installed["subagent-stop"] == "" {
		t.Fatalf("subagent-stop not seen in %v", installed)
	}
	if installed["stop"] != "" {
		t.Fatalf("`hook stop` was found inside `hook subagent-stop`: %v", installed)
	}
}

func TestRunStatusPlainPythonAndGo(t *testing.T) {
	tmp := t.TempDir()

	// Only requirements.txt (plain python) and go.mod (plain go)
	_ = os.WriteFile(filepath.Join(tmp, "requirements.txt"), []byte("requests"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module sample\ngo 1.24\n"), 0o644)

	// Settings with only PreToolUse
	claudeDir := filepath.Join(tmp, ".claude")
	_ = os.MkdirAll(claudeDir, 0o755)
	_ = os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(`{"hooks":{"PreToolUse":[{"hooks":[{"command":"loomux hook pre-tool-use"}]}]}}`), 0o644)

	var stdout, stderr bytes.Buffer
	code := Status(&stdout, &stderr, tmp)
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d", code)
	}

	out := stdout.String()
	for _, want := range []string{
		"python (*.py) types: uv run --with mypy mypy --no-error-summary --no-pretty --exclude-gitignore . [preset]",
		"go (*.go) lint: go vet ./... ; {loomux} check gofmt {file} [preset, parallel]",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q, got:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "[OK] PreToolUse: 'loomux hook pre-tool-use' installed") {
		t.Fatalf("expected pre installed, got:\n%s", out)
	}
	// Every event this binary serves gets a line, installed or not.
	for _, want := range []string{
		"[INFO] PostToolUse: 'loomux hook post-tool-use' not found in .claude/settings.json",
		"[INFO] SessionStart: 'loomux hook session-start' not found in .claude/settings.json",
		"[INFO] Stop: 'loomux hook stop' not found in .claude/settings.json",
		"[INFO] SubagentStart: 'loomux hook subagent-start' not found in .claude/settings.json",
		"[INFO] SubagentStop: 'loomux hook subagent-stop' not found in .claude/settings.json",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q, got:\n%s", want, out)
		}
	}
	// The gate is the Stop hook now, wiki or no wiki: this project has none.
	if !strings.Contains(out, "  -> loomux hook stop --host claude --root \"${CLAUDE_PROJECT_DIR}\" (profile `stop`, the wiki gate as lint/wiki)") {
		t.Fatalf("expected the stop gate named, got:\n%s", out)
	}
}

// Every hook the settings wire is reported as installed, each by the
// subcommand its command line names.
func TestStatusReportsEveryInstalledHook(t *testing.T) {
	tmp := t.TempDir()
	claudeDir := filepath.Join(tmp, ".claude")
	_ = os.MkdirAll(claudeDir, 0o755)
	_ = os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(`{
		"hooks": {
			"PreToolUse": [{"hooks": [{"command": "loomux hook pre-tool-use --host claude"}]}],
			"PostToolUse": [{"hooks": [{"command": "loomux hook post-tool-use --host claude"}]}],
			"SessionStart": [{"hooks": [{"command": "loomux hook session-start --host claude"}]}],
			"Stop": [{"hooks": [{"command": "loomux hook stop --host claude"}]}],
			"SubagentStart": [{"hooks": [{"command": "loomux hook subagent-start --host claude"}]}],
			"SubagentStop": [{"hooks": [{"command": "loomux hook subagent-stop --host claude"}]}]
		}
	}`), 0o644)

	var stdout, stderr bytes.Buffer
	if code := Status(&stdout, &stderr, tmp); code != ExitOK {
		t.Fatalf("code %d", code)
	}
	out := stdout.String()
	for _, h := range [][2]string{
		{"PreToolUse", "pre-tool-use"}, {"PostToolUse", "post-tool-use"}, {"SessionStart", "session-start"},
		{"Stop", "stop"}, {"SubagentStart", "subagent-start"}, {"SubagentStop", "subagent-stop"},
	} {
		want := " [OK] " + h[0] + ": 'loomux hook " + h[1] + "' installed"
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q, got:\n%s", want, out)
		}
	}
}

// stateWithEntry points the host state directory at a fresh folder for the
// test and writes a settings file whose only entry runs the canonical binary
// there, the way a host file of this project spells it.
func stateWithEntry(t *testing.T) (root, binary string) {
	t.Helper()
	state := t.TempDir()
	t.Setenv("LOCALAPPDATA", state)
	t.Setenv("XDG_STATE_HOME", state)
	root = t.TempDir()
	claudeDir := filepath.Join(root, ".claude")
	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	settings := `{"hooks":{"Stop":[{"hooks":[{"command":"\"${LOCALAPPDATA:-${XDG_STATE_HOME:-$HOME/.local/state}}/loomux/bin/loomux.exe\" hook stop --host claude"}]}]}}`
	if err := os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, filepath.Join(state, "loomux", "bin", "loomux.exe")
}

func statusOutput(t *testing.T, root string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := Status(&stdout, &stderr, root); code != ExitOK {
		t.Fatalf("code %d", code)
	}
	return stdout.String()
}

// An entry whose binary is not there is named with the path it would run, so
// the person reading the report sees where to look.
func TestStatusFlagsAnEntryWhoseBinaryIsMissing(t *testing.T) {
	root, binary := stateWithEntry(t)
	out := statusOutput(t, root)
	want := " [!!] Stop: the entry calls " + binary + ", which is missing; run loomux init"
	if !strings.Contains(out, want) {
		t.Fatalf("expected %q in:\n%s", want, out)
	}
	if strings.Contains(out, " [OK] Stop") {
		t.Fatalf("a missing binary is reported as installed:\n%s", out)
	}
}

func TestStatusAcceptsAnEntryWhoseBinaryIsThere(t *testing.T) {
	root, binary := stateWithEntry(t)
	if err := os.MkdirAll(filepath.Dir(binary), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	out := statusOutput(t, root)
	if !strings.Contains(out, " [OK] Stop: 'loomux hook stop' installed") || strings.Contains(out, "[!!]") {
		t.Fatalf("expected a clean Stop line in:\n%s", out)
	}
}

// A copy without the execute bit is a hook that dies with 126; only a
// platform with modes can show it.
func TestStatusFlagsAnEntryWhoseBinaryIsNotExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		return
	}
	root, binary := stateWithEntry(t)
	if err := os.MkdirAll(filepath.Dir(binary), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := statusOutput(t, root)
	want := " [!!] Stop: the entry calls " + binary + ", which is not executable; run loomux init"
	if !strings.Contains(out, want) {
		t.Fatalf("expected %q in:\n%s", want, out)
	}
}

// A checkout entry is judged by the copy under dev/<folder>, not the
// canonical one.
func TestStatusResolvesTheCheckoutCopyForADevEntry(t *testing.T) {
	root, canonical := stateWithEntry(t)
	settings := `{"hooks":{"Stop":[{"hooks":[{"command":"\"${LOCALAPPDATA:-${XDG_STATE_HOME:-$HOME/.local/state}}/loomux/dev/$(basename \"${CLAUDE_PROJECT_DIR}\")/loomux.exe\" hook stop"}]}]}}`
	if err := os.WriteFile(filepath.Join(root, ".claude", "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(filepath.Dir(canonical)), "dev", filepath.Base(root), "loomux.exe")
	if out := statusOutput(t, root); !strings.Contains(out, "the entry calls "+want+", which is missing") {
		t.Fatalf("expected the checkout copy %q in:\n%s", want, out)
	}
}

func TestBinaryProblem(t *testing.T) {
	dir := t.TempDir()
	if got := binaryProblem("linux", dir); got != "missing" {
		t.Fatalf("a directory is no binary, got %q", got)
	}
	if got := binaryProblem("linux", filepath.Join(dir, "gone")); got != "missing" {
		t.Fatalf("got %q", got)
	}
	plain := filepath.Join(dir, "plain")
	if err := os.WriteFile(plain, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := binaryProblem("linux", plain); got != "not executable" {
		t.Fatalf("got %q", got)
	}
	if got := binaryProblem("windows", plain); got != "" {
		t.Fatalf("Windows has no execute bit, got %q", got)
	}
}

func TestRunStatusPyrightWithUV(t *testing.T) {
	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "pyproject.toml"), []byte("[project]\nname=\"p\"\n[tool.pyright]\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "uv.lock"), []byte(""), 0o644)

	var stdout, stderr bytes.Buffer
	code := Status(&stdout, &stderr, tmp)
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d", code)
	}
	out := stdout.String()
	if !strings.Contains(out, "python (*.py) types: uv run pyright [") {
		t.Fatalf("expected uv run pyright in status output, got:\n%s", out)
	}
}

// The report reads [verify] as the hook does: an override shows with its
// origin, a lane switched off says so, and a config the lanes cannot be read
// from is named instead of a list.
func TestStatusShowsTheLanesAsVerifyShapesThem(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "go.mod"), []byte("module sample\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "requirements.txt"), []byte("requests"), 0o644)
	_ = os.MkdirAll(filepath.Join(root, "notes"), 0o755)
	writeManifest(t, root, "[area]\nscope = \"project/x\"\n[layout]\nwiki = \"notes\"\n[verify.go]\nlint = \"golangci-lint run\"\n[verify.python]\ntypes = false\n[verify.wiki]\nlint = false\n")
	var stdout, stderr bytes.Buffer
	Status(&stdout, &stderr, root)
	out := stdout.String()
	for _, want := range []string{
		"  -> loomux hook post-tool-use (profile `edit`: lint, types):\n",
		"     * go (*.go) lint: golangci-lint run [config]\n",
		"     * python (*.py) types: off [config]\n",
		"     * *.md (in notes): off [config]\n",
		"     * ignored (.txt, .json, .yaml, .yml, .toml, .svg, .png, .jpg, .jpeg, .import, .lock): [SKIPPED] no lane runs\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in:\n%s", want, out)
		}
	}

	writeManifest(t, root, "[verify\n")
	stdout.Reset()
	Status(&stdout, &stderr, root)
	if !strings.Contains(stdout.String(), "     [ERROR] the lanes cannot be read: ") {
		t.Fatalf("a broken config is named, got:\n%s", stdout.String())
	}
}

// The missing-tool report is computed from the lanes [verify] and the presets
// lay out, which the hook runs, and not from the lane list printed above it.
// Two lists drift, and this one has to be about the lanes that actually run.
func TestUnavailableLanes(t *testing.T) {
	nothing := func(string) (string, error) { return "", errors.New("not found") }
	everything := func(string) (string, error) { return "/usr/bin/x", nil }
	lanes := func(stacks ...string) verify.Effective {
		eff, err := editLoad(t.TempDir(), detect.Facts{Stacks: stacks})
		if err != nil {
			t.Fatal(err)
		}
		return eff
	}

	// {loomux} is this binary and names nothing to install.
	missing := unavailableLanes(lanes("shell", "go"), nothing)
	if !slices.Equal(missing, []string{"bats", "go", "shellcheck"}) {
		t.Fatalf("expected [bats go shellcheck] sorted, got %v", missing)
	}

	if got := unavailableLanes(lanes("shell", "go"), everything); len(got) != 0 {
		t.Fatalf("expected nothing missing, got %v", got)
	}

	// A tool named by two lanes is reported once: the answer is about tools to
	// install, not about lanes that mention them.
	onlyGo := func(name string) (string, error) {
		if name == "go" {
			return "/usr/bin/go", nil
		}
		return "", errors.New("not found")
	}
	if got := unavailableLanes(lanes("typescript", "vue"), onlyGo); len(got) != 1 || got[0] != "npx" {
		t.Fatalf("expected [npx] once, got %v", got)
	}

	// An area that runs another build than the first names its tool too.
	mixed, err := editLoad(t.TempDir(), detect.Facts{
		Stacks: []string{"gradle", "java", "maven"},
		Areas:  map[string][]string{"java": {"a", "b"}, "maven": {"a"}, "gradle": {"b"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := unavailableLanes(mixed, nothing); !slices.Equal(got, []string{"mvn", "{gradle}"}) {
		t.Fatalf("expected both builds, got %v", got)
	}

	// No lanes, nothing to install: what Status hands on when the config
	// cannot be read.
	if got := unavailableLanes(verify.Effective{}, nothing); len(got) != 0 {
		t.Fatalf("expected nothing without lanes, got %v", got)
	}
}

func TestRenderLaneTools(t *testing.T) {
	var green bytes.Buffer
	renderLaneTools(&green, nil)
	if !strings.Contains(green.String(), "[OK]") {
		t.Errorf("a machine with every tool says so: %q", green.String())
	}

	var red bytes.Buffer
	renderLaneTools(&red, []string{"shellcheck"})
	if !strings.Contains(red.String(), "shellcheck") || !strings.Contains(red.String(), "[WARN]") {
		t.Errorf("a missing tool is named and marked: %q", red.String())
	}
}

// An entry is judged by the program it runs: the state expression is
// resolved to the file setup places; ${LOCALAPPDATA} alone reaches nothing
// away from Windows, whatever sits under the state directory; any other
// program names no file.
func TestEntryBinaryJudgesTheProgramPathNotTheSubstring(t *testing.T) {
	state := t.TempDir()
	t.Setenv("LOCALAPPDATA", state)
	t.Setenv("XDG_STATE_HOME", state)
	root := t.TempDir()
	canonical := filepath.Join(state, "loomux", "bin", "loomux.exe")
	if err := os.MkdirAll(filepath.Dir(canonical), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(canonical, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	const args = " hook stop --host claude"
	legacy := `"${LOCALAPPDATA}/loomux/bin/loomux.exe"` + args
	for name, c := range map[string]struct {
		goos, command, path, problem string
	}{
		"canonical":            {runtime.GOOS, hostfile.Canonical + args, canonical, ""},
		"canonical, Windows":   {"windows", hostfile.Canonical + args, canonical, ""},
		"checkout":             {runtime.GOOS, hostfile.Checkout + args, swap.Binary(root, true), "missing"},
		"old form, Linux":      {"linux", legacy, "${LOCALAPPDATA}/loomux/bin/loomux.exe", "Windows-only and reaches nothing here"},
		"old form, Windows":    {"windows", legacy, canonical, ""},
		"old checkout form":    {"linux", `"${LOCALAPPDATA}/loomux/dev/x/loomux.exe"` + args, "${LOCALAPPDATA}/loomux/dev/x/loomux.exe", "Windows-only and reaches nothing here"},
		"on the PATH":          {"linux", "loomux" + args, "", ""},
		"another path":         {"linux", `"/opt/loomux/loomux.exe"` + args, "", ""},
		"a word mentioning it": {"linux", `echo "${LOCALAPPDATA:-x}/loomux/bin/loomux.exe"`, "", ""},
		"no command":           {"linux", "", "", ""},
	} {
		path, problem := entryBinary(c.goos, root, c.command)
		if path != c.path || problem != c.problem {
			t.Errorf("%s: (%q, %q), want (%q, %q)", name, path, problem, c.path, c.problem)
		}
	}
}

// doctor says [!!] for an entry still in the old form off Windows, even when
// the binary sits where the new form looks.
func TestStatusFlagsAnEntryInTheOldFormOffWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the old form works on Windows")
	}
	root, binary := stateWithEntry(t)
	if err := os.MkdirAll(filepath.Dir(binary), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	settings := `{"hooks":{"Stop":[{"hooks":[{"command":"\"${LOCALAPPDATA}/loomux/bin/loomux.exe\" hook stop --host claude"}]}]}}`
	if err := os.WriteFile(filepath.Join(root, ".claude", "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	want := " [!!] Stop: the entry calls ${LOCALAPPDATA}/loomux/bin/loomux.exe, which is Windows-only and reaches nothing here; run loomux init"
	if out := statusOutput(t, root); !strings.Contains(out, want) || strings.Contains(out, " [OK] Stop") {
		t.Fatalf("expected %q in:\n%s", want, out)
	}
}
