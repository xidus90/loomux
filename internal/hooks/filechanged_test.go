package hooks

import (
	"bytes"
	"strings"
	"testing"
)

// FileChanged watches the files the guard judges with: an external change to
// them is worth one line of stderr, and nothing else. Silent on ordinary
// project files, blind to a file_path that is not there, and never louder
// than once.
func TestFileChangedNamesGuardedStateOnce(t *testing.T) {
	cases := []struct {
		name  string
		stdin string
		want  int
		note  bool
	}{
		{"state file, capitals and all", `{"file_path":"C:/p/.LOOMUX/state/runs/0001.jsonl"}`, 0, true},
		{"no-verify marker", `{"file_path":"C:/p/.loomux/no-verify"}`, 0, true},
		{"identity register", `{"file_path":"C:/p/repo/_identities.tsv"}`, 0, true},
		{"ordinary project file", `{"file_path":"C:/p/src/main.go"}`, 0, false},
		{"file that mocks the field", `{"file_path":"C:/p/src/FILE_PATH"}`, 0, false},
		{"relative spelling of the state dir", `{"file_path":"x/../.loomux/state/x"}`, 0, true},
		{"bare file name, shorter than the marker", `{"file_path":"a.txt"}`, 0, false},
		{"no file_path", `{"session_id":"s1"}`, ExitInternal, false},
		{"file_path not a string", `{"file_path":true}`, ExitInternal, false},
		{"no json at all", `{not json`, ExitInternal, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			got := FileChanged(strings.NewReader(tc.stdin), &stderr, "C:/p", "dsh")
			if got != tc.want {
				t.Errorf("code = %d, want %d (stderr %q)", got, tc.want, stderr.String())
			}
			if n := strings.Count(stderr.String(), guardedStateNote); n != 0 && n != 1 {
				t.Errorf("note appears %d times in %q", n, stderr.String())
			}
			if tc.note && !strings.Contains(stderr.String(), guardedStateNote) {
				t.Errorf("stderr = %q, want the guarded-state note", stderr.String())
			}
			if !tc.note && strings.Contains(stderr.String(), guardedStateNote) {
				t.Errorf("stderr = %q, want silence on the note", stderr.String())
			}
		})
	}
}
