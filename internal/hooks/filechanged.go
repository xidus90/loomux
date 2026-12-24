package hooks

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// guardedStateNote is the one line an observed guarded-state change says.
const guardedStateNote = "the guard's own state changed outside the tools that judge it"

// FileChanged watches the files the guard judges with. A change to them
// outside the tools that judge is not a refusal -- the change already
// happened, and an observation event that shouted would train nobody -- but
// it is worth one line of stderr: whoever moved the guard's own state should
// know the guard saw it.
//
// Only 0 and ExitInternal: exit 2 means blocked in the payload protocol
// (payload.py:13-15), and there is nothing here to hold a turn over.
func FileChanged(stdin io.Reader, stderr io.Writer, root, host string) int {
	var in struct {
		FilePath string `json:"file_path"`
	}
	if err := json.NewDecoder(stdin).Decode(&in); err != nil || in.FilePath == "" {
		fmt.Fprintf(stderr, "loomux hook file-changed: no usable file_path in the payload\n")
		return ExitInternal
	}
	if guardedStatePath(in.FilePath) {
		fmt.Fprintf(stderr, "%s\n", guardedStateNote)
	}
	return 0
}

// guardedStatePath says whether path names one of the files the guard judges
// with: a file under a `.loomux/state` directory at any depth, the stop
// gate's own no-verify marker, or the identity register of any area. The
// comparison is case-insensitive, because every host spells these paths the
// way its own filesystem happens to name them.
func guardedStatePath(path string) bool {
	elements := strings.Split(filepath.ToSlash(filepath.Clean(path)), "/")
	for i, e := range elements {
		if strings.EqualFold(e, ".loomux") && i+1 < len(elements) && strings.EqualFold(elements[i+1], "state") {
			return true
		}
	}
	last := elements[len(elements)-1]
	if strings.EqualFold(last, "_identities.tsv") {
		return true
	}
	marker := strings.Split(filepath.ToSlash(NoVerifyMarker), "/")
	if len(elements) >= len(marker) {
		tail := elements[len(elements)-len(marker):]
		match := true
		for i := range marker {
			if !strings.EqualFold(tail[i], marker[i]) {
				match = false
				break
			}
		}
		return match
	}
	return false
}
