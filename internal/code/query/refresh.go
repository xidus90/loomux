package query

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/xidus90/loomux/internal/code/ask"
	"github.com/xidus90/loomux/internal/code/corpus"
	"github.com/xidus90/loomux/internal/code/extract/all"
	"github.com/xidus90/loomux/internal/code/model"
	"github.com/xidus90/loomux/internal/code/store"
	"github.com/xidus90/loomux/internal/gitwork"
)

// RefreshGraph drives the graph at root to fresh for a gate: drift, a missing
// record, an outdated schema and a foreign extractor all rebuild. Only a
// missing graph, a failed probe or rebuild and a lock held past wait fail.
func RefreshGraph(root string, wait time.Duration, notice func(string)) (ask.Status, error) {
	if _, err := os.Stat(store.WiringPath(root)); errors.Is(err, os.ErrNotExist) {
		return ask.StatusClean, ErrNoGraph
	}
	force := ""
	g, err := store.Read(root)
	switch {
	case errors.Is(err, model.ErrSchemaVersion):
		force = "graph schema is outdated, rebuilding"
	case err != nil:
		force = fmt.Sprintf("graph is unreadable (%v), rebuilding", err)
	case g.Meta.Extractor != all.Version():
		force = fmt.Sprintf("graph was built by extractor %q, rebuilding", g.Meta.Extractor)
	}
	return ask.Refresh(root, all.Version(),
		func() error { _, _, err := Build(root, notice); return err },
		ask.RefreshOptions{Force: force, Wait: wait, Notice: notice})
}

// RefreshIfDrifted is grep's drift check for the background watcher: the same
// walk, and a rebuild under the rebuild lock whenever grep would not answer
// from a current index, the overlay's small drift included. The rebuild keeps
// the record's size limit, or takes the default without a record. A held lock
// fails at once with *ask.LockedError.
func RefreshIfDrifted(root string, notice func(string)) (rebuilt bool, err error) {
	limit := corpus.DefaultMaxFilesize
	if rec, ok := readRecord(root); ok {
		limit = rec.MaxFilesize
	}
	s, err := probeGrep(root, limit, false)
	if err != nil {
		return false, err
	}
	reason := needsRebuild(s, root)
	if reason == "" {
		return false, nil
	}
	_, err = ask.Refresh(root, all.Version(), func() error {
		_, _, err := buildWith(root, BuildOptions{MaxFilesize: &limit}, notice)
		return err
	}, ask.RefreshOptions{Force: reason, Notice: notice})
	return err == nil, err
}

// GraphPrereq says whether the graph lane can run at root at all: a graph to
// read, a HEAD to diff against, and no merge, rebase, cherry-pick or revert in
// progress. It leaves the index alone, so a probe after the commit can use it.
func GraphPrereq(root string) (bool, string) {
	if _, err := os.Stat(store.WiringPath(root)); err != nil {
		return false, "no graph at .loomux/state/graph/wiring.json"
	}
	// One git call: --git-path for each marker, since .git is a file in a
	// linked worktree, and HEAD last. Git prints one line per argument.
	args := []string{"rev-parse"}
	for _, m := range gitwork.InProgress {
		args = append(args, "--git-path", m.Path)
	}
	out, err := gitOutput(nil, root, append(args, "HEAD")...)
	if err != nil {
		return false, "no HEAD to compare with: " + err.Error()
	}
	// Meanwhile the index holds another commit's changes as if they were
	// this commit's.
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for i, p := range lines[:min(len(lines), len(gitwork.InProgress))] {
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		if _, err := os.Stat(p); err == nil {
			return false, gitwork.InProgress[i].Note
		}
	}
	return true, ""
}

// GraphReady is the plan-time probe of the graph lane: GraphPrereq, and
// something staged for the lane to diff.
func GraphReady(root string) (bool, string) {
	if ok, note := GraphPrereq(root); !ok {
		return false, note
	}
	_, err := gitOutput(nil, root, "diff", "--cached", "--quiet", "--no-ext-diff", "--no-textconv")
	var exit *exec.ExitError
	switch {
	case err == nil:
		return false, "nothing staged"
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return true, ""
	}
	return false, err.Error()
}
