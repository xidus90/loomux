#!/bin/sh
# Smoke test of a built loomux binary: the three answers every build must
# give, whatever platform or forge runs it; off Windows, also that the hook
# entry init writes protects a checkout there.
set -u
bin=${1:?usage: ci/smoke.sh <binary>}
fail=0
out=$("$bin" version) || { echo "smoke: version exited $?" >&2; fail=1; }
case $out in
"loomux "*) ;;
*) echo "smoke: version answered '$out'" >&2; fail=1 ;;
esac
"$bin" help >/dev/null || { echo "smoke: help exited $?" >&2; fail=1; }
"$bin" gibtesnicht >/dev/null 2>&1
rc=$?
[ "$rc" -eq 2 ] || { echo "smoke: unknown command exited $rc, want 2" >&2; fail=1; }

case $(uname -s) in
MINGW* | MSYS* | CYGWIN*) exit $fail ;;
esac

# A throwaway checkout and state directory, with no LOCALAPPDATA, so the
# entry resolves its binary through XDG_STATE_HOME as it does on a Linux
# machine. The binary is placed where the entry looks, so init finds it and
# downloads nothing.
abs=$(cd "$(dirname "$bin")" && pwd)/$(basename "$bin")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
unset LOCALAPPDATA LOOMUX_STATE_DIR
HOME=$tmp/home XDG_STATE_HOME=$tmp/state
export HOME XDG_STATE_HOME
repo=$tmp/repo
mkdir -p "$HOME" "$XDG_STATE_HOME/loomux/bin" "$repo" "$tmp/outside"
cp "$abs" "$XDG_STATE_HOME/loomux/bin/loomux.exe"
git -C "$repo" init -q
"$abs" init --yes --brain none --graph none --root "$repo" >"$tmp/init.log" 2>&1 || {
	echo "smoke: init exited $?: $(cat "$tmp/init.log")" >&2
	exit 1
}

# The command of the PreToolUse entry, as the host reads it out of the JSON.
cmd=$(sed -n '/hook pre-tool-use/{s/^ *"command": *"//;s/",\{0,1\}$//;s/\\"/"/g;p;q;}' "$repo/.claude/settings.json")
[ -n "$cmd" ] || { echo "smoke: no PreToolUse entry in .claude/settings.json" >&2; exit 1; }

# pre_write <state dir> <file> runs the entry the way the host does, with a
# Write call on stdin; the exit code lands in $rc and the output in $out.
pre_write() {
	envelope="{\"tool_name\":\"Write\",\"cwd\":\"$repo\",\"session_id\":\"s1\",\"tool_input\":{\"file_path\":\"$2\"}}"
	out=$(printf '%s' "$envelope" | CLAUDE_PROJECT_DIR=$repo LOOMUX_STATE_DIR=$1 sh -c "$cmd" 2>&1)
	rc=$?
}

# A write outside every area is refused by the binary the entry found, not
# by a shell that could not (127 would be that). The wording is required too:
# a command sh cannot parse also exits 2.
pre_write "$XDG_STATE_HOME/loomux" "$tmp/outside/x.md"
[ "$rc" -eq 2 ] || { echo "smoke: write outside the area exited $rc, want 2: $out" >&2; fail=1; }
case $out in
*'lies outside every writable tree'*) ;;
*) echo "smoke: write outside the area was not refused by loomux: $out" >&2; fail=1 ;;
esac

# Without a registry the refusal names the command that creates one.
pre_write "$tmp/fresh-state" "$tmp/outside/x.md"
case $out in
*'loomux area add'*) ;;
*) echo "smoke: refusal without a registry does not name 'loomux area add': $out" >&2; fail=1 ;;
esac

# The session scratchpad of a Linux host is open, registry or not.
pre_write "$tmp/fresh-state" "${TMPDIR:-/tmp}/claude-$(id -u)/p/s/scratchpad/x.md"
[ "$rc" -eq 0 ] || { echo "smoke: write to the scratchpad exited $rc, want 0: $out" >&2; fail=1; }

# A project set up on Windows by an older loomux carries git hooks that call
# ${LOCALAPPDATA} alone, which is empty here and would end every commit with
# 127. init renews them, and the commit goes through them.
old=$tmp/old
mkdir -p "$old/.githooks"
git -C "$old" init -q
git -C "$old" config user.email smoke@example.com
git -C "$old" config user.name smoke
# shellcheck disable=SC2016
printf '%s\n' '#!/bin/sh' '# loomux pre-commit hook: the check chain of .loomux/config.toml.' \
	'exec "${LOCALAPPDATA}/loomux/bin/loomux.exe" check precommit --arm' >"$old/.githooks/pre-commit"
# shellcheck disable=SC2016
printf '%s\n' '#!/bin/sh' '# loomux commit-msg hook: the commit rules of [commit].' \
	'exec "${LOCALAPPDATA}/loomux/bin/loomux.exe" check commit-msg "$1"' >"$old/.githooks/commit-msg"
chmod +x "$old/.githooks/pre-commit" "$old/.githooks/commit-msg"
"$abs" init --yes --brain none --graph none --root "$old" >"$tmp/init-old.log" 2>&1 || {
	echo "smoke: init in the older project exited $?: $(cat "$tmp/init-old.log")" >&2
	exit 1
}
echo x >"$old/x"
git -C "$old" add x
# The gate may refuse the commit, since the project has no stack to check; a
# hook that reaches no binary says "not found" instead.
out=$(git -C "$old" commit -q -m 'chore: smoke' 2>&1)
case $out in
*'not found'*) echo "smoke: the renewed pre-commit hook reaches no binary: $out" >&2; fail=1 ;;
esac
printf 'chore: smoke\n' >"$tmp/msg"
out=$(cd "$old" && sh .githooks/commit-msg "$tmp/msg" 2>&1) ||
	{ echo "smoke: the renewed commit-msg hook failed: $out" >&2; fail=1; }

# A missing binary is a warning of doctor, not a pass; with the binary there
# it must stay quiet, or the warning below proves nothing.
"$abs" doctor --root "$repo" 2>&1 | grep -q '\[!!\]' &&
	{ echo "smoke: doctor warns although the binary is there" >&2; fail=1; }
rm "$XDG_STATE_HOME/loomux/bin/loomux.exe"
"$abs" doctor --root "$repo" 2>&1 | grep -q '\[!!\].*missing' ||
	{ echo "smoke: doctor does not report the missing binary" >&2; fail=1; }
exit $fail
