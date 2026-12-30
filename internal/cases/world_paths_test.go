package cases

import (
	"runtime"
	"testing"
)

func TestFoldWorldPathsPutsSlashesInPathsBelowTheWorldOffWindows(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"single", `notes: {{WORLD}}\sources\gone does not exist`, `notes: {{WORLD}}/sources/gone does not exist`},
		{"escaped", `{"path":"{{WORLD}}\\sources\\gone","x":"a\\b"}`, `{"path":"{{WORLD}}/sources/gone","x":"a\\b"}`},
		{"a space in a name", `{{WORLD}}\vault\00 Eingang\buch.pdf.md`, `{{WORLD}}/vault/00 Eingang/buch.pdf.md`},
		{"outside a path", "C:\\elsewhere and {{WORLD}}\\a\n\\b \"{{WORLD}}\\\\c\" \\d", "C:\\elsewhere and {{WORLD}}/a\n\\b \"{{WORLD}}/c\" \\d"},
		{"already slashed", `{{WORLD}}/a/b`, `{{WORLD}}/a/b`},
		{"no world", `a\b`, `a\b`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := string(foldWorldPaths([]byte(c.in), "linux")); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
			if got := string(foldWorldPaths([]byte(c.in), "windows")); got != c.in {
				t.Errorf("windows changed the text: %q", got)
			}
		})
	}
}

func TestSameTextFoldsTheRecordingAndNeverTheRun(t *testing.T) {
	recorded, slashed := []byte(`ok {{WORLD}}\vault\a.md`), []byte("ok {{WORLD}}/vault/a.md")
	if !sameText([]byte("a"), []byte("a")) || sameText([]byte("a"), []byte("b")) {
		t.Error("sameText misreads plain text")
	}
	// A recorded backslash path matches a run's slash path off Windows only.
	if got, want := sameText(slashed, recorded), runtime.GOOS != "windows"; got != want {
		t.Errorf("slash run against backslash recording: %v, want %v", got, want)
	}
	// A run that prints a Windows-style path is a mismatch against a slash
	// recording, wherever it runs.
	if sameText(recorded, slashed) {
		t.Error("a backslash path in the run was taken for the slash one")
	}
	// Off Windows it is a mismatch against its own spelling too: the run is
	// not folded, only the recording is.
	if got, want := sameText(recorded, recorded), runtime.GOOS == "windows"; got != want {
		t.Errorf("backslash run against backslash recording: %v, want %v", got, want)
	}
}
