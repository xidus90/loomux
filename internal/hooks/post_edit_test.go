package hooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xidus90/loomux/internal/child"
	"github.com/xidus90/loomux/internal/code/model"
	"github.com/xidus90/loomux/internal/detect"
	"github.com/xidus90/loomux/internal/hosts"
	"github.com/xidus90/loomux/internal/verify"
)

func editEnv(t *testing.T, answer func(child.Spec) child.Result, seen *[]string) EditEnv {
	t.Helper()
	var mu sync.Mutex
	return EditEnv{
		Host: hosts.HostClaude,
		Start: func(s child.Spec) child.Result {
			mu.Lock()
			*seen = append(*seen, s.Dir+"|"+strings.Join(s.Argv, " "))
			mu.Unlock()
			return answer(s)
		},
		Look:   func(s string) (string, error) { return s, nil },
		Loomux: "loomux",
		Budget: DefaultBudget,
		Now:    time.Now,
	}
}

func passing(child.Spec) child.Result { return child.Result{} }

// goProject is a root detection calls a Go module.
func goProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module m\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// postEdit runs one payload against root and answers every tool with answer.
func postEdit(t *testing.T, root, payload string, answer func(child.Spec) child.Result) (int, string, string, []string) {
	t.Helper()
	seen := []string{}
	var so, se bytes.Buffer
	code := RunPostEdit(strings.NewReader(payload), &so, &se, root, editEnv(t, answer, &seen))
	return code, so.String(), se.String(), seen
}

func filePayload(t *testing.T, path string) string {
	t.Helper()
	return `{"tool_name":"Edit","tool_input":{"file_path":` + asJSON(t, path) + `}}`
}

func TestPostEditRunsTheEditProfileOfTheFilesStack(t *testing.T) {
	root := goProject(t)
	code, _, se, seen := postEdit(t, root, filePayload(t, filepath.Join(root, "a.go")), passing)
	if code != ExitOK {
		t.Fatalf("%d %q", code, se)
	}
	got := strings.Join(seen, "\n")
	if !strings.Contains(got, root+"|go vet ./...") || !strings.Contains(got, "loomux check gofmt a.go") || strings.Contains(got, "go test") {
		t.Fatalf("edit runs lint and types only, at the root: %v", seen)
	}
}

func TestPostEditBlocksOnARedLane(t *testing.T) {
	root := goProject(t)
	code, _, se, _ := postEdit(t, root, `{"tool_input":{"file_path":"a.go"}}`, func(child.Spec) child.Result {
		return child.Result{Code: 1, Stdout: "vet: bad\n"}
	})
	if code != ExitDenied || !strings.Contains(se, "vet: bad") || !strings.Contains(se, "lint/go: failed") {
		t.Fatalf("%d %q", code, se)
	}
}

// A lane whose tool is missing blocks no edit, but it is named where the
// harness reads a hook that exited 0: hookSpecificOutput.additionalContext.
func TestPostEditSkipsAMissingToolOutLoud(t *testing.T) {
	root := goProject(t)
	seen := []string{}
	env := editEnv(t, passing, &seen)
	env.Look = func(string) (string, error) { return "", errors.New("not found") }
	var so, se bytes.Buffer
	code := RunPostEdit(strings.NewReader(`{"tool_input":{"file_path":"a.go"}}`), &so, &se, root, env)
	if code != ExitOK || !strings.Contains(so.String(), "lane skipped") {
		t.Fatalf("%d %q", code, so.String())
	}
	// Walked by key, not decoded into the struct the code wrote, which would
	// pass whatever field the code chose.
	var said map[string]any
	if err := json.Unmarshal(so.Bytes(), &said); err != nil {
		t.Fatalf("stdout has to be one JSON document, got %q: %v", so.String(), err)
	}
	specific, _ := said["hookSpecificOutput"].(map[string]any)
	context, _ := specific["additionalContext"].(string)
	if specific["hookEventName"] != "PostToolUse" || !strings.Contains(context, `"go" is not on PATH`) {
		t.Fatalf("the notice is not where the harness reads it: %q", so.String())
	}
	if len(seen) != 0 {
		t.Fatalf("no tool may start when it is missing: %v", seen)
	}
}

// A payload that names no file, or a file nothing checks, starts nothing and
// blocks nothing.
func TestPostEditLeavesAlonePayloadsAndFilesItHasNoLaneFor(t *testing.T) {
	root := goProject(t)
	outside := filepath.Join(t.TempDir(), "b.go")
	for name, payload := range map[string]string{
		"not json":          `not json`,
		"no tool input":     `{"tool_name":"Edit"}`,
		"empty file_path":   `{"tool_input":{"file_path":""}}`,
		"empty both":        `{"tool_input":{"file_path":"","notebook_path":""}}`,
		"ignored extension": `{"tool_input":{"file_path":"data.json"}}`,
		"ignored upper":     `{"tool_input":{"file_path":"DATA.JSON"}}`,
		"unknown extension": `{"tool_input":{"file_path":"a.xyz"}}`,
		"no extension":      `{"tool_input":{"file_path":"Makefile"}}`,
		"relative outside":  `{"tool_input":{"file_path":"../elsewhere/a.go"}}`,
		"absolute outside":  filePayload(t, outside),
		"inactive stack":    `{"tool_input":{"file_path":"a.py"}}`,
	} {
		code, so, se, seen := postEdit(t, root, payload, passing)
		if code != ExitOK || so != "" || se != "" || len(seen) != 0 {
			t.Errorf("%s: %d %q %q %v", name, code, so, se, seen)
		}
	}
}

// A notebook edit names its file under notebook_path; it is checked like any
// other file of its stack.
func TestPostEditReadsTheNotebookPath(t *testing.T) {
	root := goProject(t)
	code, _, se, seen := postEdit(t, root, `{"tool_input":{"notebook_path":"a.go"}}`, passing)
	if code != ExitOK || len(seen) == 0 {
		t.Fatalf("%d %q %v", code, se, seen)
	}
}

// A broken config blocks no edit, but it says why: exit 1 shows the message
// without refusing the change.
func TestPostEditReportsAConfigItCannotRead(t *testing.T) {
	for name, body := range map[string]string{
		"toml":     "[verify\n",
		"schema":   "[verify]\nlint = \"x\"\n",
		"resolved": "[verify.go.test]\nafter = \"coverage\"\n",
	} {
		root := goProject(t)
		writeManifest(t, root, body)
		code, _, se, seen := postEdit(t, root, `{"tool_input":{"file_path":"data.json"}}`, passing)
		if code != ExitInternal || !strings.HasPrefix(se, "loomux hook post-tool-use: ") || len(seen) != 0 {
			t.Errorf("%s: %d %q", name, code, se)
		}
	}
}

// Presets that fail to load and a plan that fails cannot be provoked from a
// project; they stand in through their seams and end like a broken config.
func TestPostEditReportsPresetsAndPlansThatFail(t *testing.T) {
	boom := errors.New("boom")
	loadPresets, plan := editPresets, editPlan
	t.Cleanup(func() { editPresets, editPlan = loadPresets, plan })

	editPresets = func() (*verify.Presets, error) { return nil, boom }
	if code, _, se, _ := postEdit(t, goProject(t), `{"tool_input":{"file_path":"a.go"}}`, passing); code != ExitInternal || se != "loomux hook post-tool-use: boom\n" {
		t.Fatalf("presets: %d %q", code, se)
	}
	editPresets = loadPresets

	editPlan = func(verify.Effective, verify.Request, verify.PlanEnv) ([]verify.Job, error) { return nil, boom }
	if code, _, se, _ := postEdit(t, goProject(t), `{"tool_input":{"file_path":"a.go"}}`, passing); code != ExitInternal || se != "loomux hook post-tool-use: boom\n" {
		t.Fatalf("plan: %d %q", code, se)
	}
}

// measuringEdit stands in for go test: it writes the profile it is told to,
// and like go test it fails when the directory for it is not there.
func measuringEdit(s child.Spec) child.Result {
	for _, a := range s.Argv {
		if p, ok := strings.CutPrefix(a, "-coverprofile="); ok {
			if err := os.WriteFile(p, []byte("mode: set\n"), 0o644); err != nil {
				return child.Result{Code: 1, Stderr: err.Error()}
			}
		}
	}
	return child.Result{}
}

// An edit profile that measures coverage needs the cover directory, which
// the agent cannot make: the policy refuses writes under .loomux/state. The
// hook makes it, and a green run leaves nothing of its own behind.
func TestPostEditMakesTheCoverDirectoryForAMeasuringProfile(t *testing.T) {
	root := goProject(t)
	os.WriteFile(filepath.Join(root, "a_test.go"), []byte("package m\n"), 0o644)
	writeManifest(t, root, "[verify.profiles]\nedit = [\"lint\", \"test\", \"coverage\"]\n")
	code, so, se, seen := postEdit(t, root, `{"tool_input":{"file_path":"a.go"}}`, measuringEdit)
	if code != ExitOK {
		t.Fatalf("%d %q %q %v", code, so, se, seen)
	}
	if !strings.Contains(strings.Join(seen, "\n"), "-coverprofile=") {
		t.Fatalf("test must measure: %v", seen)
	}
	entries, err := os.ReadDir(filepath.Join(root, ".loomux", "state", "cover"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("a green edit cleans its own profile: %v %v", entries, err)
	}
}

// A cover directory that cannot be made ends the hook like a broken config,
// before any tool starts.
func TestPostEditReportsACoverDirectoryItCannotMake(t *testing.T) {
	root := goProject(t)
	os.MkdirAll(filepath.Join(root, ".loomux"), 0o755)
	os.WriteFile(filepath.Join(root, ".loomux", "state"), nil, 0o644)
	code, _, se, seen := postEdit(t, root, `{"tool_input":{"file_path":"a.go"}}`, passing)
	if code != ExitInternal || !strings.HasPrefix(se, "loomux hook post-tool-use: ") || len(seen) != 0 {
		t.Fatalf("%d %q %v", code, se, seen)
	}
}

// keepUndeletable makes the content of dir impossible to delete for the rest
// of the test: an open file on Windows, a read-only directory elsewhere.
func keepUndeletable(t *testing.T, dir, file string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		f, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o755) })
}

// Files left behind cost disk, not correctness: the edit passes and the
// hook says what it could not remove.
func TestPostEditWarnsWhenItCannotCleanTheCoverDirectory(t *testing.T) {
	root := goProject(t)
	stale := filepath.Join(root, ".loomux", "state", "cover", "old")
	os.MkdirAll(stale, 0o755)
	inner := filepath.Join(stale, "x")
	os.WriteFile(inner, nil, 0o644)
	keepUndeletable(t, stale, inner)
	past := time.Now().Add(-48 * time.Hour)
	os.Chtimes(stale, past, past)
	code, _, se, _ := postEdit(t, root, `{"tool_input":{"file_path":"a.go"}}`, passing)
	if code != ExitOK || !strings.HasPrefix(se, "loomux hook post-tool-use: cleaning coverage files: ") {
		t.Fatalf("%d %q", code, se)
	}
}

// A lane runs in the area holding the file, and {file} names it from there.
func TestPostEditRunsATypeScriptLaneInItsArea(t *testing.T) {
	root := t.TempDir()
	web := filepath.Join(root, "web")
	for _, dir := range []string{"src", "node_modules/.bin"} {
		if err := os.MkdirAll(filepath.Join(web, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"package.json", "tsconfig.json", "node_modules/.bin/eslint", "node_modules/.bin/tsc"} {
		if err := os.WriteFile(filepath.Join(web, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	code, _, se, seen := postEdit(t, root, filePayload(t, filepath.Join(web, "src", "a.ts")), passing)
	if code != ExitOK {
		t.Fatalf("%d %q", code, se)
	}
	got := strings.Join(seen, "\n")
	if !strings.Contains(got, web+"|npx eslint --cache src/a.ts") || !strings.Contains(got, web+"|npx tsc --noEmit") {
		t.Fatalf("the lanes run in web/ on src/a.ts: %v", seen)
	}
}

// A spent budget drops the lanes it did not reach and says so; an edit is
// never refused for want of time.
func TestPostEditPassesALaneTheBudgetDidNotReach(t *testing.T) {
	root := goProject(t)
	seen := []string{}
	env := editEnv(t, passing, &seen)
	var calls atomic.Int64
	start := time.Now()
	// Every reading of the clock lies 30s after the one before, so whatever
	// reads it after the deadline was taken finds the 10s budget spent.
	env.Now = func() time.Time { return start.Add(time.Duration(calls.Add(1)) * 30 * time.Second) }
	env.Budget = 10 * time.Second
	var so, se bytes.Buffer
	code := RunPostEdit(strings.NewReader(`{"tool_input":{"file_path":"a.go"}}`), &so, &se, root, env)
	if code != ExitOK || !strings.Contains(so.String(), "the edit budget ran out: lint/go") || len(seen) != 0 {
		t.Fatalf("%d %q %q %v", code, so.String(), se.String(), seen)
	}
}

// wikiProject declares docs/wiki and holds one page in it.
func wikiProject(t *testing.T, manifest, body string) (string, string) {
	t.Helper()
	root := t.TempDir()
	writeManifest(t, root, "[area]\nscope = \"project/x\"\n[layout]\nwiki = \"docs/wiki\"\n"+manifest)
	return root, writeWikiPage(t, root, "page.md", body)
}

const cleanPage = "---\ntitle: Sample Concept\ntype: concept\ndescription: A valid OKF test document\n---\n\n# Sample Concept\nThis is a test concept.\n"

// A wiki page is linted in this process: no tool starts for it, and a page
// the lint refuses blocks the edit, whether the path comes relative or
// absolute.
func TestPostEditLintsAWikiPageInProcess(t *testing.T) {
	root, page := wikiProject(t, "", "no frontmatter at all\n")
	for _, payload := range []string{`{"tool_input":{"file_path":"docs/wiki/page.md"}}`, filePayload(t, page)} {
		code, _, se, seen := postEdit(t, root, payload, passing)
		if code != ExitDenied || !strings.Contains(se, "lint/wiki: failed") || !strings.Contains(se, "page.md") || len(seen) != 0 {
			t.Fatalf("%d %q %v", code, se, seen)
		}
	}
}

func TestPostEditLetsACleanWikiPageThrough(t *testing.T) {
	root, _ := wikiProject(t, "", cleanPage)
	code, so, se, _ := postEdit(t, root, `{"tool_input":{"file_path":"docs/wiki/page.md"}}`, passing)
	if code != ExitOK || so != "" || se != "" {
		t.Fatalf("%d %q %q", code, so, se)
	}
}

// Markdown outside the wiki, a wiki nobody declared, and a wiki lane switched
// off check nothing.
func TestPostEditLeavesMarkdownAloneWhereNoWikiLaneRuns(t *testing.T) {
	root, _ := wikiProject(t, "", "no frontmatter at all\n")
	if code, _, se, _ := postEdit(t, root, `{"tool_input":{"file_path":"README.md"}}`, passing); code != ExitOK || se != "" {
		t.Errorf("outside the wiki: %d %q", code, se)
	}
	off, _ := wikiProject(t, "[verify.wiki]\nlint = false\n", "no frontmatter at all\n")
	if code, _, se, _ := postEdit(t, off, `{"tool_input":{"file_path":"docs/wiki/page.md"}}`, passing); code != ExitOK || se != "" {
		t.Errorf("lint = false: %d %q", code, se)
	}
	bare := t.TempDir()
	writeWikiPage(t, bare, "page.md", "no frontmatter at all\n")
	if code, _, se, _ := postEdit(t, bare, `{"tool_input":{"file_path":"docs/wiki/page.md"}}`, passing); code != ExitOK || se != "" {
		t.Errorf("no wiki declared: %d %q", code, se)
	}
}

// The production door, through real tools: go vet on a module that compiles.
// The lint lane is overridden so {loomux} does not name the test binary, which
// would run this suite again.
func TestPostToolUseRunsTheGoLaneThroughRealTools(t *testing.T) {
	root := goProject(t)
	writeManifest(t, root, "[verify.go]\nlint = \"go vet ./...\"\n")
	if err := os.WriteFile(filepath.Join(root, "sample.go"), []byte("package sample\n\nfunc Sample() int { return 1 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var so, se bytes.Buffer
	if code := PostToolUse(strings.NewReader(`{"tool_name":"Edit","tool_input":{"file_path":"sample.go"}}`), &so, &se, root, "claude", DefaultBudget); code != ExitOK {
		t.Fatalf("exit = %d, want 0 (stderr: %s)", code, se.String())
	}
	// A skipped lane says so on stdout, so silence tells a lane that ran and
	// passed from one that never started.
	if so.Len() != 0 {
		t.Fatalf("the lane did not run: %s", so.String())
	}
}

// Without its own path the binary still names itself for {loomux}.
func TestPostToolUseFallsBackToTheCommandName(t *testing.T) {
	executable := editExecutable
	t.Cleanup(func() { editExecutable = executable })
	editExecutable = func() (string, error) { return "", errors.New("no path") }
	var so, se bytes.Buffer
	if code := PostToolUse(strings.NewReader(`{"tool_input":{"file_path":"data.json"}}`), &so, &se, t.TempDir(), "claude", DefaultBudget); code != ExitOK {
		t.Fatalf("%d %q", code, se.String())
	}
}

func TestIsWikiPath(t *testing.T) {
	tests := []struct {
		rawPath  string
		root     string
		wikiDir  string
		expected bool
	}{
		{"wiki/index.md", "", "wiki/", true},
		{"docs/wiki/page.md", "", "docs/wiki", true},
		{"mybundle/page.md", "", "mybundle", true},
		{"sub/mybundle/page.md", "", "mybundle", true},
		{"README.md", "", "wiki/", false},
		{"docs/README.md", "", "wiki/", false},
		{"wiki", "", "", true},
		{"/root/docs/wiki/page.md", "/root", "docs/wiki", true},
		{"/root/other/page.md", "/root", "docs/wiki", false},
	}

	for _, tt := range tests {
		got := isWikiPath(tt.rawPath, tt.root, tt.wikiDir)
		if got != tt.expected {
			t.Errorf("isWikiPath(%q, %q, %q) = %v, want %v", tt.rawPath, tt.root, tt.wikiDir, got, tt.expected)
		}
	}
}

// The wiki directory itself, named absolutely: the path carries no separator
// after the directory's name, so only the form relative to the root answers.
func TestIsWikiPathMatchesTheWikiDirectoryItself(t *testing.T) {
	root := t.TempDir()
	if !isWikiPath(filepath.Join(root, "notes"), root, "notes") {
		t.Fatal("the wiki directory itself is a wiki path")
	}
}

func writeWikiPage(t *testing.T, root, name, body string) string {
	t.Helper()
	dir := filepath.Join(root, "docs", "wiki")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(dir, name)
	if err := os.WriteFile(page, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return page
}

// asJSON quotes a path the way a hook payload carries it, backslashes and all.
func asJSON(t *testing.T, value string) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func writeManifest(t *testing.T, root, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, ".loomux"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".loomux", "config.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The manifest is the one place a loomux project names its wiki.
func TestTheWikiDirectoryComesFromTheManifest(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "[area]\nscope = \"project/x\"\n[layout]\nwiki = \"notes\"\n")
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got := wikiDirFor(root); got != "notes" {
		t.Fatalf("got %q", got)
	}
}

// Nothing declared and nothing on disk: the default stands.
func TestTheWikiDirectoryFallsBackToTheDefault(t *testing.T) {
	if got := wikiDirFor(t.TempDir()); got != "wiki/" {
		t.Fatalf("got %q", got)
	}
}

// A declared wiki with no directory behind it: wiki.Root answers nothing, and
// detection has the say.
func TestTheWikiDirectoryFallsBackToTheDetectedWiki(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "[wiki]\n")

	if got := wikiDirFor(root); got != "wiki/" {
		t.Fatalf("got %q, want the detected wiki", got)
	}
}

// A neighbour wiki lies beside the project, so the answer leaves the root --
// which is the place wiki.Root found and the one the lane has to read.
func TestTheWikiDirectoryCanNameANeighbour(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "iam_backend")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(parent, "iam_wiki"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got := wikiDirFor(root); got != "../iam_wiki" {
		t.Fatalf("got %q", got)
	}
}

// A loomux project declares its wiki as `[layout] wiki`, and detection does
// not read that key: it knows `[wiki]`, `wiki = true` and `okf_version` only.
// Without this the lane never fired in the pilot's own repository.
func TestTheLayoutWikiAddsTheWikiStack(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "[area]\nscope = \"project/x\"\n[layout]\nwiki = \"notes\"\n")
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(root, "notes", "page.md")
	if err := os.WriteFile(page, []byte("no frontmatter at all\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	input := `{"tool_name":"Edit","tool_input":{"file_path":` + asJSON(t, page) + `}}`
	if code := PostToolUse(strings.NewReader(input), &stdout, &stderr, root, "claude", DefaultBudget); code != ExitDenied {
		t.Fatalf("code %d, err %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "page.md") {
		t.Fatalf("err %q", stderr.String())
	}
}

// The precedence wikiDirFor documents has to be the one the caller uses.
//
// A manifest carrying both a `[wiki]` table and a `[layout] wiki` elsewhere
// made detection answer first -- `wiki/`, which nobody created -- and the lane
// then judged the edited page against a directory the manifest does not mean.
// The page lies in the declared bundle and is broken, so the lane has to
// refuse.
func TestTheDeclaredWikiOutranksTheDetectedOne(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "[area]\nscope = \"project/x\"\n[wiki]\n[layout]\nwiki = \"notes\"\n")
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(root, "notes", "page.md")
	if err := os.WriteFile(page, []byte("no frontmatter at all\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	input := `{"tool_name":"Edit","tool_input":{"file_path":` + asJSON(t, page) + `}}`
	if code := PostToolUse(strings.NewReader(input), &stdout, &stderr, root, "claude", DefaultBudget); code != ExitDenied {
		t.Fatalf("code %d, err %q: the lane read the detected wiki, not the declared one", code, stderr.String())
	}
}

// A manifest without that key, and a directory without a manifest, declare
// nothing.
func TestAProjectWithoutALayoutWikiDeclaresNothing(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "[area]\nscope = \"project/x\"\n")

	if declaresWikiLayout(root) {
		t.Fatal("a manifest without [layout] wiki declares no wiki")
	}
	if declaresWikiLayout(filepath.Join(root, "nowhere")) {
		t.Fatal("a directory without a manifest declares no wiki")
	}
}

// A declared layout that names no directory is no declaration either: wiki.Root
// passes it by, and the lane would read a place the manifest does not mean.
func TestALayoutWikiWithoutADirectoryDeclaresNothing(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "[area]\nscope = \"project/x\"\n[layout]\nwiki = \"notes\"\n")

	if declaresWikiLayout(root) {
		t.Fatal("a layout nobody created declares no wiki")
	}
}

// A layout that leaves the repository is refused by WikiLayout, and the
// refusal arrives here as "nothing declared".
func TestAnInvalidLayoutWikiDeclaresNothing(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "[area]\nscope = \"project/x\"\n[layout]\nwiki = \"../elsewhere\"\n")

	if declaresWikiLayout(root) {
		t.Fatal("a layout outside the repository declares no wiki")
	}
}

// The bench corpus asks which stack an ending belongs to and which commands
// post-edit runs; both answers come from the presets, and presets that fail
// to load leave neither an answer.
func TestPresetAnswersForTheBenchCorpus(t *testing.T) {
	got := EditLaneCommands(detect.Facts{Stacks: []string{"python", "go", "nothing"}})
	want := []string{
		"go vet ./...",
		"loomux check gofmt {file}",
		"uvx ruff check . --output-format=concise",
		"uv run --with mypy mypy --no-error-summary --no-pretty --exclude-gitignore .",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("EditLaneCommands = %q, want %q", got, want)
	}

	loadPresets := editPresets
	t.Cleanup(func() { editPresets = loadPresets })
	editPresets = func() (*verify.Presets, error) { return nil, errors.New("boom") }
	if stack, ok := StackForExtension(".go"); ok || stack != "" {
		t.Errorf("StackForExtension without presets = %q, %v", stack, ok)
	}
	if got := EditLaneCommands(detect.Facts{Stacks: []string{"go"}}); got != nil {
		t.Errorf("EditLaneCommands without presets = %q", got)
	}
}

// The audit names what an edit runs: a lane's form for one file where it has
// one, the variant a detected signal selects, and nothing for a lane that has
// no command at all.
func TestEditLaneCommandsFollowWhatAnEditRuns(t *testing.T) {
	cases := []struct {
		stacks []string
		want   []string
	}{
		{[]string{"cpp", "cmake"}, []string{"clang-format --dry-run --Werror {file}", "cmake --build build --parallel"}},
		{[]string{"shell", "shellcheck"}, []string{"shellcheck -x -P SCRIPTDIR {file}"}},
		{[]string{"python", "pyright"}, []string{"uvx ruff check . --output-format=concise", "uv run pyright"}},
		{[]string{"biome", "typescript"}, []string{"npx biome check {file}", "npx tsc --noEmit"}},
	}
	for _, c := range cases {
		if got := EditLaneCommands(detect.Facts{Stacks: c.stacks}); !slices.Equal(got, c.want) {
			t.Errorf("EditLaneCommands(%v) = %q, want %q", c.stacks, got, c.want)
		}
	}
}

// A C++ checkout nobody configured has no build tree, and cmake would fail on
// it for every edit: a precondition the edit cannot fix. The lane is skipped
// out loud, naming the file it waits for, and runs once the tree exists.
func TestPostEditSkipsTheBuildLaneOfAnUnconfiguredCppCheckout(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "CMakeLists.txt"), []byte("project(p)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	payload := `{"tool_input":{"file_path":"a.cpp"}}`
	code, so, se, seen := postEdit(t, root, payload, passing)
	if code != ExitOK || !strings.Contains(so, "lane skipped") || !strings.Contains(so, "build/CMakeCache.txt") {
		t.Fatalf("%d %q %q", code, so, se)
	}
	if got := strings.Join(seen, "\n"); strings.Contains(got, "cmake") || !strings.Contains(got, "clang-format") {
		t.Fatalf("only the lint may run: %v", seen)
	}

	if err := os.MkdirAll(filepath.Join(root, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "build", "CMakeCache.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	code, so, _, seen = postEdit(t, root, payload, passing)
	if code != ExitOK || strings.Contains(so, "build/CMakeCache.txt") || !strings.Contains(strings.Join(seen, "\n"), "cmake --build build --parallel") {
		t.Fatalf("configured: %d %q %v", code, so, seen)
	}
}

// A green edit to a Go file whose symbols the graph knows names their
// callers in the one JSON document the harness reads.
func TestPostEditNamesTheCallersOfAChangedSymbol(t *testing.T) {
	root := graphRepo(t)
	writeRepoFile(t, root, "calc/calc.go", calcHead+strings.Replace(addSource, "a + b", "b + a", 1)+"\n"+subSource)
	payload := filePayload(t, filepath.Join(root, "calc", "calc.go"))
	code, so, se, _ := postEdit(t, root, payload, passing)
	if code != ExitOK {
		t.Fatalf("%d %q", code, se)
	}
	context := editContextOf(t, so)
	if !strings.HasPrefix(context, "[graph] calc/calc.go: changed Add; callers in other files:") || !strings.Contains(context, "main (main.go)") {
		t.Fatalf("%q", so)
	}
	code, so, _, _ = postEdit(t, root, payload, func(child.Spec) child.Result { return child.Result{Code: 1, Stdout: "vet: bad\n"} })
	if code != ExitDenied || so != "" {
		t.Fatalf("a red lane drops the aside: %d %q", code, so)
	}
}

// Only a Go edit inside the root asks the graph.
func TestPostEditAsksTheGraphOnlyForAGoFileInTheRoot(t *testing.T) {
	root := graphRepo(t)
	writeRepoFile(t, root, "calc/calc.py", "x = 1\n")
	outside := t.TempDir()
	writeRepoFile(t, outside, "calc/calc.go", calcHead+subSource)
	for name, payload := range map[string]string{
		"python file":  filePayload(t, filepath.Join(root, "calc", "calc.py")),
		"outside root": filePayload(t, filepath.Join(outside, "calc", "calc.go")),
	} {
		code, so, se, _ := postEdit(t, root, payload, passing)
		if code != ExitOK || strings.Contains(so, "[graph]") {
			t.Errorf("%s: %d %q %q", name, code, so, se)
		}
	}
}

// The graph is read only for a green Go edit: a file of another stack and a
// red lane never pay for reading it. A green Go edit reads it once, which
// shows the count sees the reads it is there to rule out.
func TestPostEditReadsTheGraphOnlyForAGreenGoEdit(t *testing.T) {
	root := graphRepo(t)
	writeRepoFile(t, root, "calc/calc.py", "x = 1\n")
	reads := 0
	saved := monitorRead
	monitorRead = func(root string) (*model.Graph, error) {
		reads++
		return saved(root)
	}
	t.Cleanup(func() { monitorRead = saved })
	red := func(child.Spec) child.Result { return child.Result{Code: 1, Stdout: "vet: bad\n"} }
	goFile := filePayload(t, filepath.Join(root, "calc", "calc.go"))
	for _, c := range []struct {
		name    string
		payload string
		answer  func(child.Spec) child.Result
		want    int
	}{
		{"python file", filePayload(t, filepath.Join(root, "calc", "calc.py")), passing, 0},
		{"red lane", goFile, red, 0},
		{"green go file", goFile, passing, 1},
	} {
		reads = 0
		postEdit(t, root, c.payload, c.answer)
		if reads != c.want {
			t.Errorf("%s: %d reads of the graph, want %d", c.name, reads, c.want)
		}
	}
}

// / agyCall writes the files and answers the PostToolUse payload agy sends for
// one write_to_file naming them, as measured with agy 1.2.11.
func agyCall(t *testing.T, root string, names ...string) string {
	t.Helper()
	args := map[string]any{}
	keys := []string{"TargetFile", "target_file"}
	for i, name := range names {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("package m\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		args[keys[i]] = filepath.ToSlash(path)
	}
	data, _ := json.Marshal(args)
	return `{"conversationId":"c1","stepIdx":3,"toolCall":{"name":"write_to_file","args":` + string(data) + `}}`
}

// agy's PostToolUse carries the call: post-edit checks every file it names,
// and the worst code wins.
func TestPostEditChecksTheFilesAntigravitysCallNames(t *testing.T) {
	root := goProject(t)
	red := func(s child.Spec) child.Result {
		if strings.Contains(strings.Join(s.Argv, " "), "gofmt a.go") {
			return child.Result{Code: 1, Stdout: "a.go\n"}
		}
		return child.Result{}
	}
	code, _, _, seen := postEdit(t, root, agyCall(t, root, "a.go", "b.go"), red)
	got := strings.Join(seen, "\n")
	if code != ExitDenied || !strings.Contains(got, "gofmt a.go") || !strings.Contains(got, "gofmt b.go") {
		t.Fatalf("code %d, seen %v", code, seen)
	}
}

// A call that failed, one naming no file and a payload that is no JSON check
// nothing.
func TestPostEditChecksNothingForACallItCannotUse(t *testing.T) {
	root := goProject(t)
	failed := strings.Replace(agyCall(t, root, "a.go"), `"stepIdx":3`, `"stepIdx":3,"error":"exit status 1"`, 1)
	for _, payload := range []string{failed, `{"conversationId":"c1","stepIdx":3}`, `not json`} {
		if code, _, _, seen := postEdit(t, root, payload, passing); code != ExitOK || len(seen) != 0 {
			t.Fatalf("%s: code %d, seen %v", payload, code, seen)
		}
	}
}

// Several files share one budget: once it is spent, the rest are named as
// skipped rather than each given the whole budget again. A budget of 0 is
// none, for every file.
func TestPostEditSharesOneBudgetAcrossTheFiles(t *testing.T) {
	root := goProject(t)
	payload := agyCall(t, root, "a.go", "b.go")
	run := func(budget time.Duration) ([]string, string, string) {
		// The lanes of a file start in goroutines of their own, so the clock
		// and the list they share are held under one lock.
		var mu sync.Mutex
		now := time.Now()
		var seen []string
		env := EditEnv{
			Host: hosts.HostClaude,
			Start: func(s child.Spec) child.Result {
				mu.Lock()
				defer mu.Unlock()
				seen = append(seen, strings.Join(s.Argv, " "))
				now = now.Add(DefaultBudget)
				return child.Result{}
			},
			Look:   func(s string) (string, error) { return s, nil },
			Loomux: "loomux",
			Budget: budget,
			Now: func() time.Time {
				mu.Lock()
				defer mu.Unlock()
				return now
			},
		}
		var so, se bytes.Buffer
		RunPostEdit(strings.NewReader(payload), &so, &se, root, env)
		return seen, so.String(), se.String()
	}
	// Named for the model on stdout, and on stderr, which a host reads at
	// exit 2 and agy logs.
	seen, stdout, stderr := run(DefaultBudget)
	skipped := verify.BudgetSkipped(filepath.ToSlash(filepath.Join(root, "b.go")))
	if strings.Contains(strings.Join(seen, "\n"), "b.go") || !strings.Contains(editContextOf(t, stdout), skipped) || !strings.Contains(stderr, skipped) {
		t.Fatalf("seen %v, stdout %q, stderr %q", seen, stdout, stderr)
	}
	if seen, _, _ := run(0); !strings.Contains(strings.Join(seen, "\n"), "b.go") {
		t.Fatalf("no budget skipped b.go: %v", seen)
	}
}

// A red lane blocks the edit, and a host then reads only stderr: a lane the
// edit skipped beside it is named there too.
func TestPostEditNamesSkippedLanesWhenRed(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "pyproject.toml"), []byte("[project]\nname = \"x\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	seen := []string{}
	env := editEnv(t, func(s child.Spec) child.Result {
		if strings.Contains(strings.Join(s.Argv, " "), "ruff check") {
			return child.Result{Code: 1, Stdout: "a.py:1:1: F401 unused\n"}
		}
		return child.Result{}
	}, &seen)
	// ruff comes through uvx, mypy through uv: only uv is missing.
	env.Look = func(name string) (string, error) {
		if name == "uv" {
			return "", errors.New("not found")
		}
		return name, nil
	}
	var so, se bytes.Buffer
	code := RunPostEdit(strings.NewReader(`{"tool_input":{"file_path":"a.py"}}`), &so, &se, root, env)
	if code != ExitDenied || !strings.Contains(se.String(), "F401 unused") || !strings.Contains(se.String(), `lane skipped, "uv" is not on PATH`) {
		t.Fatalf("%d %q", code, se.String())
	}
}

// Notices reach stdout through the host's adapter, Claude's encoder, which
// names the event first and leaves markup as it is. The second file is out of
// budget and never read, so its name may hold what no file name on Windows may.
func TestPostEditWritesTheContextThroughTheHostAdapter(t *testing.T) {
	root := goProject(t)
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package m\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	odd := filepath.ToSlash(filepath.Join(root, "<b>.go"))
	args, _ := json.Marshal(map[string]string{"TargetFile": filepath.ToSlash(filepath.Join(root, "a.go")), "target_file": odd})
	payload := `{"conversationId":"c1","toolCall":{"name":"write_to_file","args":` + string(args) + `}}`
	now := time.Now()
	env := editEnv(t, func(child.Spec) child.Result {
		now = now.Add(DefaultBudget)
		return child.Result{}
	}, &[]string{})
	env.Now = func() time.Time { return now }
	var so, se bytes.Buffer
	if code := RunPostEdit(strings.NewReader(payload), &so, &se, root, env); code != ExitOK {
		t.Fatalf("%d %q", code, se.String())
	}
	if !strings.HasPrefix(so.String(), `{"hookSpecificOutput":{"hookEventName":"PostToolUse","additionalContext":`) || !strings.Contains(so.String(), "<b>.go") {
		t.Fatalf("%q", so.String())
	}
	if got := editContextOf(t, so.String()); !strings.HasSuffix(got, verify.BudgetSkipped(odd)) {
		t.Fatalf("%q", got)
	}
}

// A host reads stdout only at exit 0. A red call writes nothing there; the
// file the budget did not reach is named on stderr beside the finding.
func TestPostEditWritesNoStdoutWhenRed(t *testing.T) {
	root := goProject(t)
	now := time.Now()
	env := editEnv(t, func(child.Spec) child.Result {
		now = now.Add(DefaultBudget)
		return child.Result{Code: 1, Stdout: "vet: bad\n"}
	}, &[]string{})
	env.Now = func() time.Time { return now }
	var so, se bytes.Buffer
	code := RunPostEdit(strings.NewReader(agyCall(t, root, "a.go", "b.go")), &so, &se, root, env)
	if code != ExitDenied || so.Len() != 0 {
		t.Fatalf("%d %q", code, so.String())
	}
	if !strings.Contains(se.String(), "vet: bad") || !strings.Contains(se.String(), verify.BudgetSkipped(filepath.ToSlash(filepath.Join(root, "b.go")))) {
		t.Fatalf("%q", se.String())
	}
}

// The aside of a green file goes when another file of the same call is red:
// the call's finding matters more than who calls the green one.
func TestPostEditDropsEveryAsideWhenAnyFileIsRed(t *testing.T) {
	root := graphRepo(t)
	writeRepoFile(t, root, "calc/calc.go", calcHead+strings.Replace(addSource, "a + b", "b + a", 1)+"\n"+subSource)
	args, _ := json.Marshal(map[string]string{
		"TargetFile":  filepath.ToSlash(filepath.Join(root, "calc", "calc.go")),
		"target_file": filepath.ToSlash(filepath.Join(root, "main.go")),
	})
	payload := `{"conversationId":"c1","toolCall":{"name":"write_to_file","args":` + string(args) + `}}`
	code, so, se, _ := postEdit(t, root, payload, func(s child.Spec) child.Result {
		if strings.Contains(strings.Join(s.Argv, " "), "gofmt main.go") {
			return child.Result{Code: 1, Stdout: "main.go\n"}
		}
		return child.Result{}
	})
	if code != ExitDenied || so != "" {
		t.Fatalf("%d %q %q", code, so, se)
	}
}

// Codex has no adapter yet: a call that checked a file ends with the seam's
// refusal instead of an answer in another host's shape, and a call naming no
// file ends before anything is written, as it does for every host.
func TestPostEditAnswersCodexWithItsMissingAdapter(t *testing.T) {
	root := goProject(t)
	env := editEnv(t, passing, &[]string{})
	env.Host = hosts.HostCodex
	var so, se bytes.Buffer
	if code := RunPostEdit(strings.NewReader(`{"tool_input":{"file_path":"a.go"}}`), &so, &se, root, env); code != ExitInternal || so.Len() != 0 || !strings.Contains(se.String(), "no adapter for this host") {
		t.Fatalf("%d %q %q", code, so.String(), se.String())
	}
	so.Reset()
	se.Reset()
	// A file whose ending the presets ignore is named all the same.
	if code := RunPostEdit(strings.NewReader(`{"tool_input":{"file_path":"data.json"}}`), &so, &se, root, env); code != ExitInternal || so.Len() != 0 {
		t.Fatalf("%d %q %q", code, so.String(), se.String())
	}
	so.Reset()
	se.Reset()
	if code := RunPostEdit(strings.NewReader(`{"conversationId":"c1"}`), &so, &se, root, env); code != ExitOK || so.Len() != 0 || se.Len() != 0 {
		t.Fatalf("%d %q %q", code, so.String(), se.String())
	}
}

// A host nobody knows is refused before any lane runs: stderr carries that
// refusal alone, and answering in the wrong shape is worse than not answering.
func TestPostToolUseRefusesAnUnknownHost(t *testing.T) {
	var so, se bytes.Buffer
	if code := PostToolUse(strings.NewReader(`{"tool_input":{"file_path":"data.json"}}`), &so, &se, t.TempDir(), "vim", DefaultBudget); code != ExitInternal || so.Len() != 0 || se.String() != "loomux hook post-tool-use: unknown host \"vim\": expected claude, dsh, antigravity or codex\n" {
		t.Fatalf("%d %q %q", code, so.String(), se.String())
	}
}

// Every file of one call may have lanes to skip; they are said in one JSON
// document, since a host reads stdout as one.
func TestPostEditSaysTheSkipsOfEveryFileInOneDocument(t *testing.T) {
	root := goProject(t)
	seen := []string{}
	env := editEnv(t, passing, &seen)
	env.Look = func(string) (string, error) { return "", errors.New("not found") }
	var so, se bytes.Buffer
	if code := RunPostEdit(strings.NewReader(agyCall(t, root, "a.go", "b.go")), &so, &se, root, env); code != ExitOK {
		t.Fatalf("%d %q", code, se.String())
	}
	// One skipped lane per file.
	said := editContextOf(t, so.String())
	if strings.Count(said, "lane skipped, ") != 2 {
		t.Fatalf("%q", said)
	}
}

// editContextOf is the additionalContext of the one JSON document stdout
// holds, walked by the exact keys a host reads: a struct decoding would match
// them regardless of case and pass an envelope no host reads.
func editContextOf(t testing.TB, stdout string) string {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(stdout))
	var said map[string]any
	if err := decoder.Decode(&said); err != nil {
		t.Fatalf("stdout has to be one JSON document, got %q: %v", stdout, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		t.Fatalf("stdout has to be one JSON document, got more: %q", stdout)
	}
	specific, ok := said["hookSpecificOutput"].(map[string]any)
	if !ok {
		t.Fatalf("stdout has no hookSpecificOutput object: %q", stdout)
	}
	context, ok := specific["additionalContext"].(string)
	if !ok {
		t.Fatalf("stdout has no hookSpecificOutput.additionalContext string: %q", stdout)
	}
	return context
}

// failRecorder is a testing.TB whose Fatalf records the failure and ends its
// goroutine, as the real one does, so that a helper's refusal can be tested.
type failRecorder struct {
	testing.TB
	failed bool
}

func (r *failRecorder) Helper() {}

func (r *failRecorder) Fatalf(string, ...any) {
	r.failed = true
	runtime.Goexit()
}

// refuses says whether editContextOf fails the test on stdout.
func refuses(stdout string) bool {
	r := &failRecorder{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		editContextOf(r, stdout)
	}()
	<-done
	return r.failed
}

// The helper reads the context as a host does, by its exact keys and from
// one document; a key in another case, a missing key and a second document
// all fail the test that uses it.
func TestEditContextOfReadsOnlyTheKeysAHostReads(t *testing.T) {
	for _, stdout := range []string{
		`{"HookSpecificOutput":{"AdditionalContext":"x"}}`,
		`{"hookSpecificOutput":{}}`,
		`{"hookSpecificOutput":{"additionalContext":"x"}}` + "\n" + `{"hookSpecificOutput":{"additionalContext":"y"}}`,
		``,
	} {
		if !refuses(stdout) {
			t.Errorf("the helper passed %q", stdout)
		}
	}
	if got := editContextOf(t, `{"hookSpecificOutput":{"hookEventName":"PostToolUse","additionalContext":"x"}}`+"\n"); got != "x" {
		t.Fatalf("%q", got)
	}
}

// Each file of one call measures into coverage files of its own.
func TestPostEditGivesEachFileItsOwnRunID(t *testing.T) {
	root := goProject(t)
	os.WriteFile(filepath.Join(root, "a_test.go"), []byte("package m\n"), 0o644)
	writeManifest(t, root, "[verify.profiles]\nedit = [\"test\", \"coverage\"]\n")
	_, _, _, seen := postEdit(t, root, agyCall(t, root, "a.go", "b.go"), measuringEdit)
	profiles := map[string]bool{}
	for _, line := range seen {
		for _, arg := range strings.Fields(line) {
			if p, ok := strings.CutPrefix(arg, "-coverprofile="); ok {
				profiles[p] = true
			}
		}
	}
	if len(profiles) != 2 {
		t.Fatalf("profiles %v", profiles)
	}
}

// redTool answers every tool with a finding.
func redTool(child.Spec) child.Result { return child.Result{Code: 1, Stdout: "a.go:1: bad\n"} }

func editedGoFile(t *testing.T, armed string) (root, payload string) {
	t.Helper()
	root = goProject(t)
	writeWorldFile(t, root, "a.go", "package m\n")
	if armed != "" {
		writeWorldFile(t, root, ".loomux/armed.toml", armed)
	}
	return root, filePayload(t, filepath.Join(root, "a.go"))
}

// The key an edit's lane has is the key the check's lane has: what a green
// commit armed holds for the edit of a file in that area too.
func TestAnEditIsHeldOnlyByAnArmedLane(t *testing.T) {
	root, payload := editedGoFile(t, "")
	if code, _, se, _ := postEdit(t, root, payload, redTool); code != ExitDenied || strings.Contains(se, "probation") {
		t.Fatalf("no file: %d %q", code, se)
	}

	root, payload = editedGoFile(t, "armed = []\n")
	code, so, se, _ := postEdit(t, root, payload, redTool)
	if code != ExitOK || !strings.Contains(se, "lint/go: failed (probation)\n") || !strings.Contains(se, "a.go:1: bad") {
		t.Fatalf("probation: %d %q", code, se)
	}
	if said := editContextOf(t, so); !strings.Contains(said, "lint/go: failed (probation)") || !strings.Contains(said, "a.go:1: bad") {
		t.Fatalf("the model is told nothing: %q", said)
	}

	root, payload = editedGoFile(t, "armed = [\"lint/go@.\"]\n")
	code, so, se, _ = postEdit(t, root, payload, redTool)
	if code != ExitDenied || !strings.Contains(se, "lint/go: failed\n") || so != "" {
		t.Fatalf("armed: %d %q %q", code, so, se)
	}
}

func TestPostEditSaysAnUnreadableArmedFileAndHolds(t *testing.T) {
	root, payload := editedGoFile(t, "armed = 1\n")
	code, _, se, _ := postEdit(t, root, payload, redTool)
	if code != ExitDenied || !strings.Contains(se, "loomux hook post-tool-use: .loomux/armed.toml") || !strings.Contains(se, "every lane is armed") {
		t.Fatalf("%d %q", code, se)
	}
}

// Antigravity reads a hook's stdout at exit 0 as injectSteps: the warning is
// in the message it shows the model, and the adapter hands it on as it is.
func TestAntigravityHearsALaneInProbation(t *testing.T) {
	root := goProject(t)
	writeWorldFile(t, root, ".loomux/armed.toml", "armed = []\n")
	seen := []string{}
	env := editEnv(t, redTool, &seen)
	env.Host = hosts.HostAntigravity
	var so, se bytes.Buffer
	code := RunPostEdit(strings.NewReader(agyCall(t, root, "a.go")), &so, &se, root, env)
	if code != ExitOK {
		t.Fatalf("%d %q", code, se.String())
	}
	var said struct {
		InjectSteps []struct {
			EphemeralMessage string `json:"ephemeralMessage"`
		} `json:"injectSteps"`
	}
	if err := json.Unmarshal(so.Bytes(), &said); err != nil || len(said.InjectSteps) != 1 {
		t.Fatalf("stdout is no injectSteps document: %q %v", so.String(), err)
	}
	if msg := said.InjectSteps[0].EphemeralMessage; !strings.Contains(msg, "lint/go: failed (probation)") || !strings.Contains(msg, "a.go:1: bad") {
		t.Fatalf("the warning is not in the message: %q", msg)
	}
	// What `loomux hook` does with it: exit 0, stdout untouched.
	var out bytes.Buffer
	if got := hosts.Answer(hosts.HostAntigravity, "post-tool-use", &out, code, so.Bytes(), se.String()); got != 0 || out.String() != so.String() {
		t.Fatalf("the adapter changed the answer: %d %q", got, out.String())
	}
}
