package hooks

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/xidus90/loomux/internal/config"
	"github.com/xidus90/loomux/internal/detect"
	"github.com/xidus90/loomux/internal/shellwords"
	"github.com/xidus90/loomux/internal/swap"
	"github.com/xidus90/loomux/internal/verify"
)

// installedEvents reads .claude/settings.json and answers with the loomux hook
// events it installs, by the subcommand the command line names, each with the
// command line that wires it. An entry of another tool is not looked at; when
// several wire the same event, the first in the order of the settings' event
// keys is the one that is kept.
func installedEvents(root string) map[string]string {
	settingsPath := filepath.Join(root, ".claude", "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return nil
	}

	var parsed struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	// hookEvent is the subcommand after `hook`; a word boundary on both sides,
	// so `hook stop` is not found inside `hook subagent-stop`. Compiled here
	// and not at load: this runs once per report.
	hookEvent := regexp.MustCompile(`\bhook\s+([a-z-]+)`)
	installed := map[string]string{}
	for _, key := range slices.Sorted(maps.Keys(parsed.Hooks)) {
		for _, entry := range parsed.Hooks[key] {
			for _, h := range entry.Hooks {
				if match := hookEvent.FindStringSubmatch(h.Command); match != nil && strings.Contains(h.Command, "loomux") {
					if _, seen := installed[match[1]]; !seen {
						installed[match[1]] = h.Command
					}
				}
			}
		}
	}

	return installed
}

// legacyProgram is how an entry from before the state directory was resolved
// in the shell starts: ${LOCALAPPDATA} alone, empty away from Windows.
const legacyProgram = "${LOCALAPPDATA}/loomux/"

// entryBinary is the program a hook command runs and what keeps it from
// running on this machine, "" when nothing does. The program is the first
// word of the command: under the state expression it is the file setup places
// there, the checkout copy for an entry under dev/, the canonical one
// otherwise; in the old ${LOCALAPPDATA} form it is that file on Windows and
// nothing anywhere else. Any other program -- `loomux` on the PATH, a path of
// the project's own -- names no file to look at and gets "".
func entryBinary(goos, root, command string) (path, problem string) {
	word := shellwords.Program(command)
	switch {
	case strings.Contains(word, config.HostStateExpr):
	case strings.HasPrefix(word, legacyProgram) && goos != "windows":
		return word, "Windows-only and reaches nothing here"
	case strings.HasPrefix(word, legacyProgram):
	default:
		return "", ""
	}
	path = swap.Binary(root, strings.Contains(word, "/loomux/dev/"))
	return path, binaryProblem(goos, path)
}

// binaryProblem says why the hook shell could not run path, "" when it can.
// Windows has no execute bit, so there the file only has to exist.
func binaryProblem(goos, path string) string {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "missing"
	}
	if goos != "windows" && info.Mode().Perm()&0o111 == 0 {
		return "not executable"
	}
	return ""
}

//coverage:exempt filepath.Abs fails only when os.Getwd does, which no test on the platforms this runs on can provoke
func Status(stdout io.Writer, stderr io.Writer, root string) int {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		absRoot = root
	}

	facts := detect.Detect(os.DirFS(root))
	facts.Stacks = stacksWithWiki(facts.Stacks, root)
	// The same precedence the hook uses: the manifest's [layout] wiki first,
	// then detection, then wiki/. Reading detection first named a directory the
	// manifest does not mean.
	wikiDir := wikiDirFor(root)

	hasStack := func(s string) bool {
		for _, stack := range facts.Stacks {
			if stack == s {
				return true
			}
		}
		return false
	}

	fmt.Fprintln(stdout, "================================================================================")
	fmt.Fprintln(stdout, " loomux Hook Inspection")
	fmt.Fprintln(stdout, "================================================================================")
	fmt.Fprintf(stdout, "Project Root:    %s\n", absRoot)
	fmt.Fprintf(stdout, "Detected Stacks: %v\n", facts.Stacks)

	// From the stacks list, which is what decides the lane below: reading
	// facts.WikiMode instead let this report list the stack `wiki`, print the
	// wiki lane, and call the wiki disabled in between -- detection does not
	// read the one key a loomux project declares its bundle with. The mode is
	// gone with it; it was "brain" wherever it was set at all and empty for
	// every wiki the manifest declares, so it distinguished nothing.
	if hasStack("wiki") {
		fmt.Fprintf(stdout, "Wiki: Active (Bundle Directory: '%s')\n", wikiDir)
	} else {
		fmt.Fprintln(stdout, "Wiki: Inactive / Disabled (default)")
	}

	fmt.Fprintln(stdout, "\n--------------------------------------------------------------------------------")
	fmt.Fprintln(stdout, " Configured Lifecycle Hooks & Concurrent Tools")
	fmt.Fprintln(stdout, "--------------------------------------------------------------------------------")

	fmt.Fprintln(stdout, "[PreToolUse] (Matcher: Write|Edit|NotebookEdit|Bash|PowerShell)")
	fmt.Fprintln(stdout, "  -> loomux hook pre-tool-use (policy and write barrier)")

	fmt.Fprintln(stdout, "\n[PostToolUse] (Matcher: Write|Edit|NotebookEdit)")
	// The lanes as post-edit plans them, from [verify] and the presets: a
	// second list here drifted from what ran.
	eff, lanesErr := editLoad(root, facts)
	writeEditLanes(stdout, eff, lanesErr)
	if hasStack("wiki") && eff.Config.Stacks["wiki"]["lint"].Lane.Off {
		fmt.Fprintf(stdout, "     * *.md (in %s): off [config]\n", wikiDir)
	} else if hasStack("wiki") {
		fmt.Fprintf(stdout, "     * *.md (in %s): loomux lint <target-file>\n", wikiDir)
		fmt.Fprintln(stdout, "     * *.md (outside): [SKIPPED] Instant 0ms exit")
	} else {
		fmt.Fprintln(stdout, "     * *.md:           [SKIPPED] Instant 0ms exit (Wiki disabled)")
	}
	writeIgnored(stdout, eff.Ignored)

	// The gate runs whether or not there is a wiki: the bundle check is one of
	// its lanes, not the reason it exists.
	fmt.Fprintln(stdout, "\n[Stop] (Session End Gate)")
	fmt.Fprintln(stdout, "  -> loomux hook stop --host claude --root \"${CLAUDE_PROJECT_DIR}\" (profile `stop`, the wiki gate as lint/wiki)")

	fmt.Fprintln(stdout, "\n--------------------------------------------------------------------------------")
	fmt.Fprintln(stdout, " Hook Audit (.claude/settings.json)")
	fmt.Fprintln(stdout, "--------------------------------------------------------------------------------")

	installed := installedEvents(root)
	// One line per event this binary serves, in the order a session meets
	// them, so an event that is wired nowhere is visible by its absence.
	for _, h := range []struct{ event, name string }{
		{"PreToolUse", "pre-tool-use"}, {"PostToolUse", "post-tool-use"}, {"SessionStart", "session-start"},
		{"Stop", "stop"}, {"SubagentStart", "subagent-start"}, {"SubagentStop", "subagent-stop"},
	} {
		if command, ok := installed[h.name]; ok {
			if path, problem := entryBinary(runtime.GOOS, root, command); problem != "" {
				fmt.Fprintf(stdout, " [!!] %s: the entry calls %s, which is %s; run loomux init\n", h.event, path, problem)
				continue
			}
			fmt.Fprintf(stdout, " [OK] %s: 'loomux hook %s' installed\n", h.event, h.name)
		} else {
			fmt.Fprintf(stdout, " [INFO] %s: 'loomux hook %s' not found in .claude/settings.json\n", h.event, h.name)
		}
	}

	renderLaneTools(stdout, unavailableLanes(eff, exec.LookPath))
	renderProbation(stdout, root)

	fmt.Fprintln(stdout, "================================================================================")

	return ExitOK
}

// unavailableLanes names every tool a configured lane would start that this
// machine does not have.
//
// Built from the lanes [verify] and the presets lay out -- what the hook and
// `loomux check` run -- and not from the lane list printed above it. A second
// list drifts, and this one has to be about the lanes that actually run.
//
// This report is the standing answer to the same question the hook answers
// per edit: a lane whose tool is missing is dropped there and named as it
// goes; here the whole set is listed at once, before an edit rather than
// after one. Without lanes -- a config they cannot be read from -- it lists
// nothing; the report names that error above.
func unavailableLanes(eff verify.Effective, look func(string) (string, error)) []string {
	seen := map[string]bool{}
	var missing []string
	for _, stack := range eff.Active {
		for _, kind := range verify.Kinds() {
			var commands []string
			for _, area := range eff.Areas[stack] {
				lane := eff.Lanes(stack, area)[kind].Lane
				commands = slices.Concat(commands, lane.Commands, lane.OnFile, []string{lane.Measuring, lane.Measure})
			}
			for _, command := range commands {
				fields := strings.Fields(command)
				// {loomux} is this binary, which is running; the wiki lane
				// runs in this process and has no command at all.
				if len(fields) == 0 || fields[0] == "{loomux}" || seen[fields[0]] {
					continue
				}
				seen[fields[0]] = true
				if _, err := look(fields[0]); err != nil {
					missing = append(missing, fields[0])
				}
			}
		}
	}
	sort.Strings(missing)
	return missing
}

// writeEditLanes lists the lanes of the `edit` profile for every active
// stack: the on-file form where a lane has one, since that is what an edit
// runs, and the layer that shaped it. A lane that is not defined runs nothing
// and is left out; one switched off says so.
func writeEditLanes(w io.Writer, eff verify.Effective, err error) {
	if err != nil {
		fmt.Fprintf(w, "  -> loomux hook post-tool-use:\n     [ERROR] the lanes cannot be read: %v\n", err)
		return
	}
	// The defaults hold an edit profile and a config can only replace it.
	kinds, _ := verify.ExpandProfile(eff.Config, "edit")
	fmt.Fprintf(w, "  -> loomux hook post-tool-use (profile `edit`: %s):\n", strings.Join(kinds, ", "))
	for _, stack := range eff.Active {
		globs := []string{}
		for _, ext := range slices.Sorted(maps.Keys(eff.Extensions)) {
			if eff.Extensions[ext] == stack {
				globs = append(globs, "*"+ext)
			}
		}
		for _, kind := range kinds {
			r := eff.Stacks[stack][kind]
			head := fmt.Sprintf("     * %s (%s) %s:", stack, strings.Join(globs, ", "), kind)
			if r.Lane.Off {
				fmt.Fprintf(w, "%s off [%s]\n", head, r.Origin)
				continue
			}
			cmds := r.Lane.OnFile
			if len(cmds) == 0 && stack != "project" {
				cmds = r.Lane.Commands
			}
			if !r.Defined || len(cmds) == 0 {
				continue
			}
			tags := r.Origin
			if r.Lane.Threaded {
				tags += ", parallel"
			}
			shown := make([]string, len(cmds))
			for i, c := range cmds {
				shown[i] = verify.ShowTools(c, eff.Config.Tools[stack])
			}
			fmt.Fprintf(w, "%s %s [%s]\n", head, strings.Join(shown, " ; "), tags)
		}
	}
}

// writeIgnored names the extensions post-edit leaves alone.
func writeIgnored(w io.Writer, ignored []string) {
	if len(ignored) == 0 {
		return
	}
	fmt.Fprintf(w, "     * ignored (%s): [SKIPPED] no lane runs\n", strings.Join(ignored, ", "))
}

func renderLaneTools(stdout io.Writer, missing []string) {
	fmt.Fprintln(stdout, "\n--------------------------------------------------------------------------------")
	fmt.Fprintln(stdout, " Lane Tools On This Machine")
	fmt.Fprintln(stdout, "--------------------------------------------------------------------------------")
	if len(missing) == 0 {
		fmt.Fprintln(stdout, " [OK] Every configured lane's tool is on PATH.")
		return
	}
	for _, tool := range missing {
		fmt.Fprintf(stdout, " [WARN] %s is not on PATH: its lane is configured and skipped on every edit.\n", tool)
	}
}
