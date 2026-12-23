package shell

import (
	"bytes"
	"regexp"
)

// mask is src with what the grammar cannot read put into forms it can, every
// byte at its offset: ${ cmd; } and ${| cmd; }, new in Bash 5.3, become
// $( cmd; ), and the coproc (with its name) before a group becomes spaces.
// No older Bash accepts a blank or "|" after "${", and text in quotes that
// happens to hold one parses alike either way, so nothing else changes
// meaning.
func mask(src []byte) []byte {
	out := bytes.Clone(src)
	for i := range len(src) - 2 {
		if src[i] != '$' || src[i+1] != '{' || !bytes.ContainsRune([]byte(" \t\n|"), rune(src[i+2])) {
			continue
		}
		if end := closing(src, i+2); end > 0 {
			out[i+1], out[end] = '(', ')'
			if src[i+2] == '|' {
				out[i+2] = ' '
			}
		}
	}
	if bytes.Contains(src, []byte("coproc")) {
		// Compiled on use: package start has an allocation budget.
		re := regexp.MustCompile(`(?m)(?:^|[;&|({])[ \t]*(coproc[ \t]+(?:\w+[ \t]+)?)[{(]`)
		for _, m := range re.FindAllSubmatchIndex(src, -1) {
			copy(out[m[2]:m[3]], bytes.Repeat([]byte(" "), m[3]-m[2]))
		}
	}
	return out
}

// closing is the offset of the brace that closes the one before from, -1
// without one. Braces in quotes and behind a backslash do not count.
// shortcut: a double quote nested in "$(…)" ends the outer one here, and an
// apostrophe in a comment opens a quote; read them if real scripts lose an
// end to it.
func closing(src []byte, from int) int {
	depth := 1
	for i := from; i < len(src); i++ {
		switch c := src[i]; c {
		case '\\':
			i++
		case '\'', '"':
			for i++; i < len(src) && src[i] != c; i++ {
				if c == '"' && src[i] == '\\' {
					i++
				}
			}
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}
