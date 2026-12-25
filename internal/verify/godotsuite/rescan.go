package godotsuite

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xidus90/loomux/internal/child"
	"github.com/xidus90/loomux/internal/verify"
)

// RescanOptions is one `loomux godot rescan`.
type RescanOptions struct {
	Root, Godot string
	Start       func(child.Spec) child.Result
	Status      func(root string) (string, error) // git status --porcelain -- <root>
	// Window is how long a Godot 3 editor runs (rescanWindow when zero).
	Window time.Duration
}

const classCache = ".godot/global_script_class_cache.cfg"

// Rescan has the engine import the project, which refreshes the class cache,
// and puts project.godot back as it was: the import rewrites it. Other files
// the import touched are named, not reset.
func Rescan(o RescanOptions) (notes []string, err error) {
	project := filepath.Join(o.Root, "project.godot")
	before, err := os.ReadFile(project)
	if err != nil {
		return nil, err
	}
	start := o.Start
	if start == nil {
		start = child.Run
	}
	if _, godot3 := verify.ClassListMissing(o.Root); godot3 {
		return rescan3(o, start, before)
	}
	// The import loads the extension: it must be built before the engine
	// starts. A failing build leaves the project as it was.
	built, err := buildExtensions(start, o.Root)
	if err != nil {
		return nil, err
	}
	defer func() { notes = append(built, notes...) }()
	statusBefore, err := o.Status(o.Root)
	if err != nil {
		return nil, err
	}
	// Deferred so that a failing engine, which has rewritten the file all
	// the same, does not leave the rewrite behind.
	defer func() {
		after, readErr := os.ReadFile(project)
		if readErr != nil || string(after) == string(before) {
			return
		}
		if writeErr := os.WriteFile(project, before, 0o644); writeErr != nil {
			err = errors.Join(err, writeErr)
			return
		}
		notes = append([]string{"restored project.godot, which the engine rewrote"}, notes...)
	}()

	r := start(child.Spec{Dir: o.Root, Argv: append([]string{o.Godot}, importArgs(o.Root)...)})
	if r.Err != nil || r.Code != 0 {
		return nil, engineFailed(r)
	}
	if _, statErr := os.Stat(filepath.Join(o.Root, filepath.FromSlash(classCache))); statErr != nil {
		return nil, errors.New("the engine ran but wrote no " + classCache)
	}
	statusAfter, err := o.Status(o.Root)
	if err != nil {
		return nil, err
	}
	return changedBeside(statusBefore, statusAfter), nil
}

// importArgs is the import of a Godot 4 project. On its own --import quits right
// after the first scan, and an editor up to 4.8 that is still collecting the
// documentation of a GDExtension's classes then crashes
// (godotengine/godot#111645). --quit-after comes last, as --import sets it to 1,
// and cuts no import short: the engine still waits for the first scan.
// shortcut: 500 frames, about three seconds, are a margin and not a wait (200
// were too few on an overloaded core); drop them once 4.8 is unsupported.
func importArgs(root string) []string {
	return []string{"--path", root, "--headless", "--import", "--quit-after", "500"}
}

// engineFailed says how the engine ended as well: one that dies while it quits
// leaves the output of a good import.
func engineFailed(r child.Result) error {
	if r.Err != nil {
		return fmt.Errorf("the engine failed: %w", r.Err)
	}
	return fmt.Errorf("the engine failed (%s): %s", r.Ended, outputOf(r))
}

// changedBeside names the paths of after that before did not have, and says
// what the engine's own products among them are.
func changedBeside(before, after string) []string {
	had := map[string]bool{}
	for _, l := range strings.Split(before, "\n") {
		had[l] = true
	}
	var paths []string
	for _, l := range strings.Split(after, "\n") {
		if len(l) > 3 && !had[l] {
			paths = append(paths, l[3:])
		}
	}
	if len(paths) == 0 {
		return nil
	}
	slices.Sort(paths)
	notes := []string{"the engine also changed: " + strings.Join(paths, ", ")}
	if slices.ContainsFunc(paths, func(p string) bool { return strings.HasSuffix(p, ".uid") || strings.HasSuffix(p, ".import") }) {
		notes = append(notes, "*.uid and *.import files are products of the engine; they are reported, not reset")
	}
	return notes
}
