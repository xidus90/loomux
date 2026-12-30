package pytext

import "testing"

func TestFirstBytesCutsAtACharacterBoundary(t *testing.T) {
	for _, c := range []struct {
		s    string
		n    int
		want string
	}{
		{"äöü", 4, "äö"},
		{"äöü", 3, "ä"},
		{"äöü", 1, ""},
		{"äöü", 6, "äöü"},
		{"ab", 5, "ab"},
		{"ab", 1, "a"},
		{"\x80\x80", 1, ""},
	} {
		if got := FirstBytes(c.s, c.n); got != c.want {
			t.Errorf("FirstBytes(%q, %d) = %q, want %q", c.s, c.n, got, c.want)
		}
	}
}
