package setup

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/xidus90/loomux/internal/setup/hostfile"
)

// mcpPath is the project-scope MCP file of Claude Code.
const mcpPath = ".mcp.json"

// mcpServer is the entry init adds; a struct so command stands before args.
type mcpServer struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// mcpAlias is a git alias that runs the installed binary, resolving the
// state directory the way the host entries do (hostfile.StateExpr).
// Claude Code starts an MCP server without a shell and does not nest ${...}
// (measured with 2.1.332), so the lookup runs in git's sh, and the alias
// holds no `${` for Claude Code to expand first.
//
// git runs a `!` alias at the top of the work tree and hands it where it came
// from in GIT_PREFIX, so the function steps back into that directory (the
// server finds its project from there) and drops git's own variables before
// the binary, and what it starts, inherits them. exec hands the server's
// stdin and stdout over unchanged, and "$@" its arguments.
const mcpAlias = `alias.loomux-run=!f(){ cd "./$GIT_PREFIX" || exit; unset GIT_DIR GIT_PREFIX GIT_CONFIG_PARAMETERS; d=$LOCALAPPDATA; [ -n "$d" ] || d=$XDG_STATE_HOME; [ -n "$d" ] || d=$HOME/.local/state; exec "$d/loomux/bin/loomux.exe" "$@"; }; f`

// oldMCPCommand is the command earlier versions wrote, a path only Windows
// resolves.
const oldMCPCommand = "${LOCALAPPDATA}/loomux/bin/loomux.exe"

// ourServer reaches the binary the host entries call through git, the one
// program a checked-in file can count on to bring a shell on every platform;
// where git is missing the server does not start, and nothing else blocks.
func ourServer() mcpServer {
	return mcpServer{Command: "git", Args: []string{"-c", mcpAlias, "loomux-run", "mcp", "--channel", "local"}}
}

// isOldServer says whether raw is the server entry earlier versions wrote.
func isOldServer(raw json.RawMessage) bool {
	var s mcpServer
	return json.Unmarshal(raw, &s) == nil && s.Command == oldMCPCommand
}

// member is one key of a JSON object with its value as written.
type member struct {
	key string
	raw json.RawMessage
}

// withMCPServer is existing with the server loomux under mcpServers, or
// existing itself when that key is already there. Every other key and
// every other server keeps its place and its text; only the indentation is
// made uniform. A file that is no object, or whose mcpServers is none, is
// refused rather than repaired.
func withMCPServer(existing []byte) ([]byte, error) {
	var top []member
	var err error
	if len(bytes.TrimSpace(existing)) > 0 {
		if top, err = members(existing); err != nil {
			return nil, fmt.Errorf("%s is not a JSON object: %w", mcpPath, err)
		}
	}
	var servers []member
	at := -1
	for i, m := range top {
		if m.key != "mcpServers" {
			continue
		}
		if servers, err = members(m.raw); err != nil {
			return nil, fmt.Errorf("%s: mcpServers is not an object", mcpPath)
		}
		at = i
	}
	// A struct of strings always encodes.
	ours := hostfile.EncodeJSON(ourServer(), "", "")
	found := false
	for i, s := range servers {
		if s.key != "loomux" {
			continue
		}
		if !isOldServer(s.raw) {
			return existing, nil
		}
		servers[i].raw = ours
		found = true
	}
	if !found {
		servers = append(servers, member{"loomux", ours})
	}
	block := object(servers)
	if at < 0 {
		top = append(top, member{"mcpServers", block})
	} else {
		top[at].raw = block
	}
	// object's output is valid JSON, so neither Compact nor Indent can fail
	// on it; Compact first, because Indent keeps the line breaks it finds.
	var compact, out bytes.Buffer
	_ = json.Compact(&compact, object(top))
	_ = json.Indent(&out, compact.Bytes(), "", "  ")
	out.WriteString("\n")
	return out.Bytes(), nil
}

// members reads the keys of the JSON object data in file order.
func members(data []byte) ([]member, error) {
	if !json.Valid(data) {
		return nil, fmt.Errorf("invalid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, _ := dec.Token(); tok != json.Delim('{') {
		return nil, fmt.Errorf("not an object")
	}
	var out []member
	for dec.More() {
		// The whole document is valid, so a key and its value follow.
		tok, _ := dec.Token()
		var raw json.RawMessage
		_ = dec.Decode(&raw)
		out = append(out, member{tok.(string), raw})
	}
	return out, nil
}

// object writes members as one compact JSON object.
func object(ms []member) json.RawMessage {
	var b bytes.Buffer
	b.WriteString("{")
	for i, m := range ms {
		if i > 0 {
			b.WriteString(",")
		}
		key := hostfile.EncodeJSON(m.key, "", "")
		b.Write(key)
		b.WriteString(":")
		b.Write(m.raw)
	}
	b.WriteString("}")
	return b.Bytes()
}
