# loomux

One Go binary for the hook path, the check chain and the knowledge system of
a project. Design: the fusion design among the working papers of the archive
release `archive/parity-recordings`.

## Where things live

- `cmd/loomux` is the entry point and nothing else; every command lives under `internal/`.
- Specs, plans and parity lists live under `docs/.superpowers/`.
- The replay cases of every stage live under `testdata/cases/`; the recordings
  they came from are in the archive release `archive/parity-recordings`.
- `flows/catalog/<name>/` is the catalog of flows loomux ships. A
  contribution is data only: `flow.toml`, `instructions/`, `questions/`, a
  `README.md` and `_test/` with `script.toml` and the golden
  `journal.jsonl` that `go test ./flows` replays. A flow that needs a block
  the runtime lacks is a separate pull request with Go code.
- `third_party/toml` is `github.com/BurntSushi/toml` v1.6.0, pruned to what
  builds, with the local time zone resolved on first use instead of at start
  (see `internal/tz.go` there), and a `\U` escape bounded to `utf8.MaxRune`
  before its conversion to a rune (`asciiEscapeToUnicode` in `parse.go`).
  `go.mod` replaces the module with it; it is
  not held to the coverage rule, and the gate neither formats nor vets it.
  Moving to a newer upstream means redoing both patches; verify the first by copying
  upstream's `*_test.go` files and `internal/tag` into a scratch copy, calling
  the zone accessors there, and running `go test ./...` inside it.
- `internal/web/assets/vendor/force-graph.min.js` is force-graph 1.52.0,
  SHA-256 `f59db59ba92ff5a76ed93d7a4d77a703b176260e5d9cd29f4f8eb4f6c369a629`,
  from `https://cdn.jsdelivr.net/npm/force-graph@1.52.0/dist/force-graph.min.js`.
  It is a UMD bundle, so `vendor/LICENSES.md` quotes the license of force-graph
  and of every package inside it, and the two rules it injects as `<style>`
  (the CSP refuses that) are copied into `style.css`. Updating is by hand: fetch
  the new file, repin `forceGraphSHA256` in `internal/web/vendor_test.go`,
  redo `LICENSES.md` and the CSS from the new bundle, run `loomux dev notices`.
- `internal/release` holds the release rules (next version, pull request
  body, changelog, cross build) behind `loomux dev release`. `ci/` holds the
  gate and the smoke test every forge runs. `.github/` holds only what is
  GitHub's: triggers, permissions, tokens and API calls. A second forge gets
  its own directory and calls the same scripts and subcommands.
- `dsh-loomux/` is the npm package that serves `loomux graph grep` as the
  `grep` tool of a DeepSeek Harness profile. `sh ci/dsh-loomux.sh` runs its
  tests and fails below 100% line and function coverage, the counterpart of
  the Go rule; branch coverage is not held. The gate does not run it; its
  workflow does, on every pull request that touches it. A tag
  `dsh-loomux-v<version>` publishes it.
- `dsh-loomux-hooks/` is the npm package that runs a project's loomux hooks
  natively in every DeepSeek Harness session, with the hook file at
  `.loomux/dsh/hooks.json` written by `loomux init --hosts=dsh`.
  `sh ci/dsh-loomux-hooks.sh` runs its tests under the same 100% line and
  function gate as `dsh-loomux`; a tag `dsh-loomux-hooks-v<version>`
  publishes it. The guide lives in `docs/en/dsh-hooks.md` and its twin.

## Languages

Everything that instructs an LLM, and everything that is not prose, is
English: this file, `.claude/**`, code, comments, error
messages, commit messages. Documentation is multilingual: the project root maintains `README.md` (English, standard)
and `README.de.md` (German). Deep documentation under `docs/` is organized into
language subdirectories (`docs/en/`, `docs/de/`, etc.) with identical filenames across
languages to preserve clean link parity. Working papers under `docs/.superpowers/`
are German and never translated.

## Rules

- `.loomux/config.toml` is never written by an agent. It declares the areas a
  write barrier trusts and the policy that guards edits. An agent proposes a
  change with `loomux config set|unset … --propose`; a human reviews it with
  `loomux config proposals`, which shows each proposal's diff against the
  current file, and applies it with `loomux config apply`.
- When `lint/wiki-sources` reports `register-stale` or `pin-stale`, an agent
  reads every page citing a changed file against the file, fixes what no
  longer holds, and only then runs `loomux wiki repin`. The human reviews
  the pins in the pull request's diff.
- Coverage is 100% per function. A function may stay below only with
  `//coverage:exempt <reason>` on the line directly above `func`.
- No `init()` and no package-level variable parses embedded data; load on first use.
- Nobody works on `master`. Every change starts on a branch and reaches
  `master` only as a merged pull request. `.githooks/pre-commit` refuses a
  commit on `master` and `.githooks/pre-push` a push to it. On GitHub the
  rulesets in `.github/rulesets/` hold regardless.
- Before a pull request is opened, and again before it is merged, its commits
  are grouped by theme: one commit per change. A later correction of something
  the same branch introduced (review fix, typo, follow-up) is folded into the
  commit that introduced it. Only the fix of a bug that already existed on
  `master` before the branch keeps a commit of its own. With an LLM the
  `release-pr` skill does this and the label below; without one, follow
  "Opening a pull request" in `docs/en/releases.md`.
- Commit messages follow Conventional Commits:
  `<type>[(<scope>)][!]: <description>`, optional body, optional footers.
  Types: `feat`, `fix`, `build`, `chore`, `ci`, `docs`, `style`, `refactor`,
  `perf`, `test`, `revert`. A breaking change carries `!` before the colon or
  a `BREAKING CHANGE:` footer. `.githooks/commit-msg` checks the header.
- A commit message says what changed and why in the terms of the code. It
  names no working paper: no plan, stage, task or parity file, neither as a
  scope (`docs(3a)`) nor in the text ("Task 18", "per the stage 3 plan"). A
  reader of `git log` does not have those papers at hand. A scope names an
  area of the code (`cli`, `index`, `config`); the pull request title is the
  header of its main commit and follows the same rule.
- The label of a pull request is never lower than its commits: a breaking
  change needs `release:major`, a `feat` at least `release:minor`, a `fix` at
  least `release:patch`. The label may be higher. `pr-label` checks it.
- Every pull request to `master` carries exactly one label `release:major`
  (breaking change to a command, flag, hook protocol, config format or exit
  code), `release:minor` (new feature, compatible), `release:patch` (bug fix
  or dependency update, compatible) or `release:none` (docs, CI or tests
  only). Whoever opens the pull request reads the diff, picks the label (the
  higher one when in doubt), sets it with `gh pr create --label`, and writes
  into the body a line `Release: <level> — <one-sentence reason>` (a
  convention; `parse-body` does not check it) and, unless
  `release:none`, a `## Changelog` block in Keep a Changelog form, English,
  from the user's point of view, headings only `Added`, `Changed`,
  `Deprecated`, `Removed`, `Fixed`, `Security`. Every non-blank line in that
  block is a `### ` heading or a `- ` entry; anything else is rejected. When
  the pull request changes, label and block follow. `loomux dev release
  parse-body` is the check.
- The one exception to the rules on commit authors and pushes: `chore(release): v*`
  commits and `v*` tags made by `.github/workflows/release.yml` through the
  `loomux-release` GitHub App. The beta path of that workflow tags a ref and
  publishes a pre-release without any commit. No agent uses that app.
- Commits carry the user as author and committer and credit no model or agent
  (see the release exception above).
- Nobody but a human pushes (see the release exception above). The loomux
  guard refuses a push by an agent; an agent names the exact command and
  waits.
- Every language the code graph reads is supported in every version its
  upstream still maintains, not only the newest. The current pre-releases
  (alpha, beta, release candidate) of the next one are probed ahead by the
  compatibility scout: a failing probe opens an issue and blocks nothing,
  and the release follows once the version is stable. Which versions those
  are is researched at the source (release pages, the upstream's support
  policy), never taken from memory. Each version in the compatibility list
  is pinned down by a test with syntax that version introduced; a
  version leaves the list only when its upstream ends support for it, and
  then it does leave. The pull request that drops it names, in its
  `## Changelog` under `Removed`, the last loomux release that still
  supports that version.
- Performance measurements go chronologically into `docs/en/benchmarks.md` and
  `docs/de/benchmarks.md`: date and time, what was measured, baseline against
  change, cold and warm.
- Maintain the project READMEs (`README.md` and `README.de.md`) alongside
  implementation changes to reflect the actual state and capabilities.
- The roadmap is the section `Roadmap` in `README.md` and `README.de.md`: open
  work (follow-up projects, the open code-graph stages, optional features),
  split into "Coming" and "Maybe", each row with its dependencies and
  priority where it has them. Every pull request that starts, finishes,
  adds or drops such work updates both in the same pull request; a finished
  row leaves the roadmap and its capability goes into the documentation it
  now belongs to. The roadmap sets the priorities itself; changing one is
  the user's decision, made in the pull request that enters it.

## Commands

A fresh clone arms itself with one command, run by a human. Until it has
run, every hook in `.claude/settings.json` calls a binary that is not there
and does nothing:

```sh
go run ./cmd/loomux init --yes
```

It sets `core.hooksPath` to `.githooks` and builds `bin/loomux.exe` with a
copy under `<state>/dev/<folder>/`, and leaves `git status` empty. `<state>`
is the host state directory: `%LOCALAPPDATA%\loomux` on Windows,
`$XDG_STATE_HOME/loomux` else `~/.local/state/loomux` on Linux. Its two steps by hand, where `init` cannot run:

```sh
git config core.hooksPath .githooks
go build -o bin/loomux.new.exe ./cmd/loomux && go run ./cmd/loomux dev swap-binary --dir bin
```

After pulling a change, run `init` or commit once before relying on the
hooks: until then the copy under `<state>` may be missing, and a hook that
cannot start blocks nothing.

- Gate: `sh ci/gate.sh` (a CGo-free build, then `check precommit`);
  `.githooks/pre-commit` refuses a commit whose gate inputs differ from the
  index, runs the gate, then rebuilds the pilot binary.
- The gate is `go run ./cmd/loomux check precommit`: the `[verify]` lanes of
  `.loomux/config.toml` over the presets. `check lint`, `check test` or
  `check coverage` run one kind; `check precommit --show` prints what runs.

## Claude Code

Claude Code reads this file itself since 2.1.277, when the project has no
`CLAUDE.md`; there is none, so do not add one. What only concerns Claude Code
stands here:

- Subagents never push; after a subagent run read `git log -1 --format='%an <%ae>'`.
- The hooks in `.claude/settings.json` call the copy of `bin/loomux.exe`
  under `<state>/dev/<folder of CLAUDE_PROJECT_DIR>/` (the host state
  directory above, resolved by the shell on both systems), which
  the pre-commit gate rebuilds through `dev swap-binary`; a worktree session
  gets the main checkout as `CLAUDE_PROJECT_DIR` and so runs the main
  checkout's copy. If session-start warns that the binary is older
  than a Go source under `cmd/` or `internal/`, a file under `flows/` whose
  path has no element starting with `_` or `.` (its tests included), or
  `go.mod`/`go.sum`, rebuild before trusting a refusal.
- Use the `release-pr` skill for every pull request against `master`, opening
  or updating, and before every push of a branch: it groups the commits,
  checks label, body and commits with `parse-body`, and names the push
  command for the human.
