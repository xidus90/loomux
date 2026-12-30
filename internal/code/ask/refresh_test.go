package ask_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xidus90/loomux/internal/code/ask"
	"github.com/xidus90/loomux/internal/code/freshness"
	"github.com/xidus90/loomux/internal/code/lexicon"
	"github.com/xidus90/loomux/internal/code/model"
	"github.com/xidus90/loomux/internal/code/sourceset"
	"github.com/xidus90/loomux/internal/testlock"
)

// hashOf is the hash a build would have recorded for this file.
func hashOf(t *testing.T, abs string) string {
	t.Helper()
	b, err := os.ReadFile(abs)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestEnsureFreshRebuildsWhenThereIsNoRecord(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	built := 0

	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, nil)
	// "No record" means unknown, never clean. A fresh clone has no state at
	// all, and the first question must not answer from nothing.
	if built != 1 {
		t.Fatalf("built %d times, want 1", built)
	}
}

func TestEnsureFreshDoesNothingOnACleanTree(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stat, err := sourceset.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	hashes := map[string]string{}
	for _, f := range stat {
		hashes[f.Rel] = hashOf(t, f.Abs)
	}
	if err := freshness.Write(root, "go/1", stat, hashes); err != nil {
		t.Fatal(err)
	}
	// Clean means the whole of what a question reads, sidecar included.
	if err := lexicon.Write(root, lexicon.Build(&model.Graph{})); err != nil {
		t.Fatal(err)
	}
	built := 0

	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, nil)
	if built != 0 {
		t.Fatalf("built %d times, want none: the probe is the whole point", built)
	}
}

func TestEnsureFreshRebuildsWhenTheSidecarIsGone(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stat, err := sourceset.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	hashes := map[string]string{}
	for _, f := range stat {
		hashes[f.Rel] = hashOf(t, f.Abs)
	}
	if err := freshness.Write(root, "go/1", stat, hashes); err != nil {
		t.Fatal(err)
	}
	built := 0
	var notices []string

	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, func(s string) { notices = append(notices, s) })

	// The record is clean and knows nothing about the sidecar. Deciding on it
	// alone would leave every later question ranking without the body text,
	// until a source file happened to move.
	if built != 1 {
		t.Fatalf("built %d times, want 1: a missing sidecar is drift", built)
	}
	if len(notices) == 0 || !strings.Contains(notices[0], "no ask index") {
		t.Fatalf("notices %v want 'no ask index'", notices)
	}
}

func TestEnsureFreshRebuildsWhenFilesMoved(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "a.go")
	if err := os.WriteFile(file, []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stat, err := sourceset.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	hashes := map[string]string{stat[0].Rel: hashOf(t, stat[0].Abs)}
	if err := freshness.Write(root, "go/1", stat, hashes); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("package a // edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	built := 0
	var notices []string
	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, func(s string) { notices = append(notices, s) })
	if built != 1 {
		t.Fatalf("built %d times, want 1", built)
	}
	if len(notices) == 0 || !strings.Contains(notices[0], "files moved") {
		t.Fatalf("notice %v want 'files moved'", notices)
	}
}

func TestEnsureFreshSurvivesAFailedProbe(t *testing.T) {
	root := filepath.Join(t.TempDir(), "does-not-exist")
	var notices []string
	ask.EnsureFresh(root, "go/1", func() error { return nil }, func(s string) { notices = append(notices, s) })
	if len(notices) == 0 || !strings.Contains(notices[0], "freshness probe failed") {
		t.Fatalf("notices %v must carry probe failure", notices)
	}
}

func TestEnsureFreshSurvivesAFailedRebuild(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var notices []string

	ask.EnsureFresh(root, "go/1",
		func() error { return errors.New("disk full") },
		func(s string) { notices = append(notices, s) })

	// Never fatal: a failed rebuild answers from the graph on disk. A question
	// that works today must not start failing because a rebuild could not run.
	if len(notices) == 0 || !strings.Contains(strings.Join(notices, " "), "disk full") {
		t.Fatalf("notices %v must carry the reason", notices)
	}
}

func TestEnsureFreshSkipsWhenAnotherRunHoldsTheLock(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ask.LockPath(root)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ask.LockPath(root), []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		t.Fatal(err)
	}
	built := 0

	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, nil)
	// No stampede: concurrent questions must not pile rebuilds on each other.
	// The loser answers from what is on disk.
	if built != 0 {
		t.Fatalf("built %d times while the lock was held", built)
	}
}

func TestEnsureFreshReleasesTheLock(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ask.EnsureFresh(root, "go/1", func() error { return nil }, nil)
	if _, err := os.Stat(ask.LockPath(root)); !os.IsNotExist(err) {
		t.Fatal("the lock must be gone once the rebuild finished")
	}
}

func TestEnsureFreshBreaksAStaleLock(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ask.LockPath(root)), 0o755); err != nil {
		t.Fatal(err)
	}
	// A live holder: only the age may break this lock.
	if err := os.WriteFile(ask.LockPath(root), []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(ask.LockPath(root), old, old); err != nil {
		t.Fatal(err)
	}
	built := 0

	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, nil)
	// A run killed mid-rebuild leaves its lock behind. Without a staleness
	// rule, the graph would never refresh again on that checkout.
	if built != 1 {
		t.Fatalf("built %d times, want 1: a stale lock must not be forever", built)
	}
}

// A run killed mid-rebuild leaves a young lock with its number in it. Once
// that process is gone the lock guards nothing, whatever its age: waiting out
// the hour would hold every gate that refreshes the graph until then.
func TestEnsureFreshBreaksALockWhoseHolderIsGone(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	holdLockFor(t, root, time.Now(), goneProcess(t))
	built := 0

	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, nil)
	if built != 1 {
		t.Fatalf("built %d times, want 1: the lock's process is gone", built)
	}
}

// A live holder keeps its lock however young, and a lock whose content names
// no process falls back to its age.
func TestEnsureFreshKeepsALockWithoutAGoneHolder(t *testing.T) {
	for name, content := range map[string]string{
		"live":      strconv.Itoa(os.Getpid()),
		"no number": "",
		"garbage":   "other",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			holdLockFor(t, root, time.Now(), content)
			built := 0
			ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, nil)
			if built != 0 {
				t.Fatalf("built %d times while the lock was held", built)
			}
		})
	}
}

// The takeover asks its claim the same question: a claim that names a gone
// process is stale however young.
func TestTakeOverBreaksALockWhoseHolderIsGone(t *testing.T) {
	root := t.TempDir()
	path := ask.LockPath(root)
	holdLockFor(t, root, time.Now(), goneProcess(t))
	if !ask.TakeOver(path) {
		t.Fatal("left a lock whose process is gone")
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the lock is still there: %v", err)
	}
}

func TestEnsureFreshFailsWhenStateDirectoryCannotBeCreated(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".loomux"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	built := 0
	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, nil)
	if built != 0 {
		t.Fatal("must not build when lock directory cannot be created")
	}
}

func TestEnsureFreshCannotBreakLockedStaleFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ask.LockPath(root)), 0o755); err != nil {
		t.Fatal(err)
	}
	lockFile := ask.LockPath(root)
	if err := os.WriteFile(lockFile, []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(lockFile, old, old); err != nil {
		t.Fatal(err)
	}
	testlock.Lock(t, lockFile)
	if runtime.GOOS != "windows" {
		// POSIX keeps a file from being deleted by the directory, not the file.
		testlock.LockLink(t, lockFile)
	}
	built := 0
	ask.EnsureFresh(root, "go/1", func() error { built++; return nil }, nil)
	if built != 0 {
		t.Fatal("must not build when stale lock cannot be removed")
	}
}

func TestTakeOverLeavesALiveLock(t *testing.T) {
	root := t.TempDir()
	path := ask.LockPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	// This run saw the lock stale, but another run broke it first and created
	// its own, fresh one at the same path.
	if err := os.WriteFile(path, []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}

	if ask.TakeOver(path) {
		t.Fatal("took over a live lock")
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "other" {
		t.Fatalf("the other run's lock is gone: %q, %v", b, err)
	}
}

func TestTakeOverLeavesALiveLockWithoutHardLinks(t *testing.T) {
	root := t.TempDir()
	path := ask.LockPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A network share, an exFAT volume, a container bind mount: the link fails
	// and the restore has to happen anyway. Removing the claim regardless, as
	// this used to, deleted the live lock and let both runs rebuild.
	defer ask.SwapLinkFile(func(string, string) error {
		return &os.LinkError{Op: "link", Err: errors.New("not supported")}
	})()

	if ask.TakeOver(path) {
		t.Fatal("took over a live lock")
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "other" {
		t.Fatalf("the other run's lock is gone: %q, %v", b, err)
	}
	if _, err := os.Stat(path + "." + strconv.Itoa(os.Getpid()) + ".stale"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the claim was left behind: %v", err)
	}
}

func TestTakeOverDropsItsClaimWhenTheLockIsBackAlready(t *testing.T) {
	root := t.TempDir()
	path := ask.LockPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A third run created its own lock between the rename and the restore.
	// Its lock is the live one; this run has nothing left but its copy, and a
	// restore that overwrote the target would take that run's lock away.
	defer ask.SwapLinkFile(func(_, newname string) error {
		if err := os.WriteFile(newname, []byte("third"), 0o644); err != nil {
			t.Fatal(err)
		}
		return &os.LinkError{Op: "link", Err: fs.ErrExist}
	})()

	if ask.TakeOver(path) {
		t.Fatal("took over a live lock")
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "third" {
		t.Fatalf("the third run's lock is gone: %q, %v", b, err)
	}
}

func TestTakeOverFailsWhenTheLockVanished(t *testing.T) {
	// Another run broke the stale lock first and has not created its own yet.
	if ask.TakeOver(ask.LockPath(t.TempDir())) {
		t.Fatal("took over a lock that no longer exists")
	}
}

// cleanTree writes a one-file tree whose record and sidecar match it.
func cleanTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stat, err := sourceset.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	hashes := map[string]string{}
	for _, f := range stat {
		hashes[f.Rel] = hashOf(t, f.Abs)
	}
	if err := freshness.Write(root, "go/1", stat, hashes); err != nil {
		t.Fatal(err)
	}
	if err := lexicon.Write(root, lexicon.Build(&model.Graph{})); err != nil {
		t.Fatal(err)
	}
	return root
}

// goneProcess is the number of a process that ran and was reaped: the test
// binary itself, told to run no test.
func goneProcess(t *testing.T) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return strconv.Itoa(cmd.Process.Pid)
}

// holdLockFor puts a lock at root with content in it, modified at mtime.
func holdLockFor(t *testing.T, root string, mtime time.Time, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ask.LockPath(root)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ask.LockPath(root), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(ask.LockPath(root), mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

// holdLock puts a lock at root that another run holds, modified at mtime: one
// that names a live process, this one.
func holdLock(t *testing.T, root string, mtime time.Time) {
	t.Helper()
	holdLockFor(t, root, mtime, strconv.Itoa(os.Getpid()))
}

func TestRefreshIsCleanOnACleanTree(t *testing.T) {
	root := cleanTree(t)
	built := 0
	status, err := ask.Refresh(root, "go/1", func() error { built++; return nil }, ask.RefreshOptions{})
	if err != nil || status != ask.StatusClean || built != 0 {
		t.Fatalf("status %v, err %v, built %d; want clean, nil, 0", status, err, built)
	}
}

func TestRefreshRebuildsWhenFilesMoved(t *testing.T) {
	root := cleanTree(t)
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a // edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var notices []string
	status, err := ask.Refresh(root, "go/1", func() error { return nil },
		ask.RefreshOptions{Notice: func(s string) { notices = append(notices, s) }})
	if err != nil || status != ask.StatusRebuilt {
		t.Fatalf("status %v, err %v; want rebuilt", status, err)
	}
	if len(notices) != 1 || notices[0] != "1 files moved, rebuilding the graph" {
		t.Fatalf("notices %q", notices)
	}
}

func TestRefreshRebuildsACleanTreeWhenForced(t *testing.T) {
	root := cleanTree(t)
	built := 0
	var notices []string
	status, err := ask.Refresh(root, "go/1", func() error { built++; return nil },
		ask.RefreshOptions{Force: "x", Notice: func(s string) { notices = append(notices, s) }})
	if err != nil || status != ask.StatusRebuilt || built != 1 {
		t.Fatalf("status %v, err %v, built %d; want rebuilt once", status, err, built)
	}
	if len(notices) != 1 || notices[0] != "x" {
		t.Fatalf("notices %q, want the force reason", notices)
	}
}

func TestRefreshReportsAFailedProbe(t *testing.T) {
	root := filepath.Join(t.TempDir(), "does-not-exist")
	built := 0
	status, err := ask.Refresh(root, "go/1", func() error { built++; return nil }, ask.RefreshOptions{})
	var probe *ask.ProbeError
	if !errors.As(err, &probe) || status != ask.StatusClean || built != 0 {
		t.Fatalf("status %v, err %v, built %d; want a probe error and no build", status, err, built)
	}
	if !strings.HasPrefix(err.Error(), "freshness probe failed: ") || errors.Unwrap(err) != probe.Err {
		t.Fatalf("error %q does not name and wrap the cause", err)
	}
}

func TestRefreshReportsAFailedRebuildAndReleasesTheLock(t *testing.T) {
	root := cleanTree(t)
	cause := errors.New("disk full")
	status, err := ask.Refresh(root, "go/1", func() error { return cause }, ask.RefreshOptions{Force: "x"})
	var failed *ask.RebuildError
	if !errors.As(err, &failed) || status != ask.StatusClean {
		t.Fatalf("status %v, err %v; want a rebuild error", status, err)
	}
	if err.Error() != "rebuild failed: disk full" || !errors.Is(err, cause) {
		t.Fatalf("error %q does not name and wrap the cause", err)
	}
	if _, err := os.Stat(ask.LockPath(root)); !os.IsNotExist(err) {
		t.Fatal("the lock must be gone after a failed rebuild")
	}
}

func TestRefreshReportsAHeldLockWithoutWaiting(t *testing.T) {
	root := cleanTree(t)
	holdLock(t, root, time.Now().Add(-5*time.Minute))
	built := 0
	status, err := ask.Refresh(root, "go/1", func() error { built++; return nil }, ask.RefreshOptions{Force: "x"})
	var locked *ask.LockedError
	if !errors.As(err, &locked) || status != ask.StatusClean || built != 0 {
		t.Fatalf("status %v, err %v, built %d; want a lock error and no build", status, err, built)
	}
	if locked.Path != ask.LockPath(root) {
		t.Fatalf("path %q, want %q", locked.Path, ask.LockPath(root))
	}
	// The age tells a human whether the other run is working or dead.
	if locked.Age < 5*time.Minute || locked.Age > 6*time.Minute {
		t.Fatalf("age %v, want about five minutes", locked.Age)
	}
	want := "another run holds the rebuild lock " + ask.LockPath(root) + " (" + locked.Age.String() + " old)"
	if err.Error() != want {
		t.Fatalf("error %q, want %q", err, want)
	}
}

func TestRefreshWaitsForAReleasedLock(t *testing.T) {
	root := cleanTree(t)
	holdLock(t, root, time.Now())
	// The holder releases the way a real run does: the waiter reads the lock
	// while it polls, and on Windows a bare remove in that moment fails.
	released := make(chan error, 1)
	go func() {
		time.Sleep(100 * time.Millisecond)
		ask.Unlock(root)
		_, err := os.Stat(ask.LockPath(root))
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		released <- err
	}()
	built := 0
	// The wait is generous on purpose: Refresh returns as soon as the lock is
	// free, so the margin costs nothing on a fast machine and keeps a slow one
	// from failing.
	status, err := ask.Refresh(root, "go/1", func() error { built++; return nil },
		ask.RefreshOptions{Force: "x", Wait: 10 * time.Second})
	if rmErr := <-released; rmErr != nil {
		t.Fatal(rmErr)
	}
	if err != nil || status != ask.StatusRebuilt || built != 1 {
		t.Fatalf("status %v, err %v, built %d; want rebuilt once after the wait", status, err, built)
	}
}

// A remove that a reader blocks for a moment is tried again, and the lock is
// gone once the reader lets go.
func TestUnlockRetriesARemoveAReaderBlocks(t *testing.T) {
	root := cleanTree(t)
	holdLock(t, root, time.Now())
	calls := 0
	defer ask.SwapRemoveLock(func(name string) error {
		calls++
		if calls < 3 {
			return &fs.PathError{Op: "remove", Path: name, Err: errors.New("used by another process")}
		}
		return os.Remove(name)
	})()
	ask.Unlock(root)
	if _, err := os.Stat(ask.LockPath(root)); !errors.Is(err, fs.ErrNotExist) || calls != 3 {
		t.Fatalf("lock still there (%v) after %d removes, want gone after 3", err, calls)
	}
}

// A lock that is already gone, or one that stays blocked, ends the release
// without waiting longer: the next run finds a leftover stale.
func TestUnlockStopsOnAGoneLockAndAfterItsTries(t *testing.T) {
	root := cleanTree(t)
	calls := 0
	defer ask.SwapRemoveLock(func(name string) error {
		calls++
		return os.Remove(name)
	})()
	ask.Unlock(root)
	if calls != 1 {
		t.Fatalf("a missing lock took %d removes, want 1", calls)
	}
	calls = 0
	defer ask.SwapRemoveLock(func(string) error {
		calls++
		return errors.New("used by another process")
	})()
	start := time.Now()
	ask.Unlock(root)
	if calls < 2 || time.Since(start) > 5*time.Second {
		t.Fatalf("a blocked lock took %d removes in %v, want a few and a bounded wait", calls, time.Since(start))
	}
}

func TestRefreshGivesUpOnALockHeldPastTheWait(t *testing.T) {
	root := cleanTree(t)
	holdLock(t, root, time.Now())
	start := time.Now()
	_, err := ask.Refresh(root, "go/1", func() error { return nil },
		ask.RefreshOptions{Force: "x", Wait: 150 * time.Millisecond})
	var locked *ask.LockedError
	if !errors.As(err, &locked) {
		t.Fatalf("err %v, want a lock error", err)
	}
	if elapsed := time.Since(start); elapsed < 150*time.Millisecond {
		t.Fatalf("gave up after %v, before the wait was over", elapsed)
	}
}

func TestEnsureFreshSaysWhyItAnswersFromDisk(t *testing.T) {
	cases := map[string]struct {
		root    func(t *testing.T) string
		rebuild ask.Rebuild
		want    string
	}{
		"probe": {
			root:    func(t *testing.T) string { return filepath.Join(t.TempDir(), "gone") },
			rebuild: func() error { return nil },
			want:    "freshness probe failed, answering from the graph on disk: ",
		},
		"lock": {
			root: func(t *testing.T) string {
				root := cleanTree(t)
				if err := os.Remove(filepath.Join(root, "a.go")); err != nil {
					t.Fatal(err)
				}
				holdLock(t, root, time.Now())
				return root
			},
			rebuild: func() error { return nil },
			want:    "another run is rebuilding, answering from the graph on disk",
		},
		"rebuild": {
			root: func(t *testing.T) string {
				root := cleanTree(t)
				if err := os.Remove(filepath.Join(root, "a.go")); err != nil {
					t.Fatal(err)
				}
				return root
			},
			rebuild: func() error { return errors.New("disk full") },
			want:    "rebuild failed, answering from the graph on disk: disk full",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var notices []string
			ask.EnsureFresh(c.root(t), "go/1", c.rebuild, func(s string) { notices = append(notices, s) })
			last := ""
			if len(notices) > 0 {
				last = notices[len(notices)-1]
			}
			if !strings.HasPrefix(last, c.want) {
				t.Fatalf("notices %q, want the last to start with %q", notices, c.want)
			}
		})
	}
}
