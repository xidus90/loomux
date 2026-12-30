package selfupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// fakeGH answers the calls an update makes: the release list, one release by tag (key "view"), the
// installed binary's --version (key "installed"), the download into --dir,
// and the downloaded binary's --version (key "--version").
type fakeGH struct {
	list      string
	view      string
	files     map[string]string
	installed string
	version   string
	fail      map[string]error
	calls     []string
	// mode is what the download leaves files at; gh leaves them without the
	// executable bit, which is the zero value here.
	mode os.FileMode
	// patterns are the --pattern arguments of the download.
	patterns []string
}

func (f *fakeGH) run(_ context.Context, name string, args ...string) ([]byte, error) {
	key := "--version"
	switch {
	case name == "gh":
		key = args[1]
	case filepath.Base(name) == "loomux.exe":
		key = "installed"
	}
	f.calls = append(f.calls, key)
	if err := f.fail[key]; err != nil {
		return nil, err
	}
	switch key {
	case "view":
		return []byte(f.view), nil
	case "list":
		return []byte(f.list), nil
	case "download":
		dir := args[len(args)-1]
		for i, a := range args {
			if a == "--pattern" {
				f.patterns = append(f.patterns, args[i+1])
			}
		}
		for n, body := range f.files {
			if err := os.WriteFile(filepath.Join(dir, n), []byte(body), f.mode); err != nil {
				return nil, err
			}
		}
		return nil, nil
	case "installed":
		return []byte(f.installed), nil
	}
	return []byte(f.version), nil
}

// release is a fake whose only release is a well-formed v<ver> beta.
func release(ver string) *fakeGH { return releaseFor(ver, "windows") }

// releaseFor is release with the asset of goos on amd64. Its download leaves
// the files at 0o644, as gh does.
func releaseFor(ver, goos string) *fakeGH {
	asset := AssetName(ver, goos, "amd64")
	body := "binary " + ver
	sum := sha256.Sum256([]byte(body))
	return &fakeGH{
		list:    fmt.Sprintf(`[{"tagName":"v%s","isPrerelease":true}]`, ver),
		files:   map[string]string{asset: body, "SHA256SUMS": hex.EncodeToString(sum[:]) + "  " + asset + "\n"},
		version: "loomux " + ver + " (beta)\n",
		fail:    map[string]error{},
		mode:    0o644,
	}
}
