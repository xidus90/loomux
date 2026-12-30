# Loomux Configuration Reference

← [First-time setup](getting-started.md) · [Overview](README.md)

This document provides a comprehensive reference for `.loomux/config.toml`, the primary configuration file for Loomux projects.

## Contents

- **Protection**: [`[policy.paths]`](#policypaths-path-protection-rules), [`[policy.commands]`](#policycommands-command-execution-rules), [`[guard]`](#guard-how-hard-the-guard-reads)
- **Checks**: [`[verify]`](#verify-check-chains--quality-gates), [`[rules]`](#rules-the-layer-map), [`.loomux/armed.toml`](#lane-probation-loomuxarmedtoml)
- **Project**: [`[project]`](#project), [`[modules]`](#modules-what-runs-in-this-project), [`[commit]`](#commit-commit-message-validation), [`[worktree]`](#worktree-worktree-mirrors)
- **Areas and wiki**: [the area declaration](#the-area-declaration-area-layout-wiki-index-maintenance-model), [`[privacy]`](#privacy-data-protection--boundaries)
- **Flows**: [`[agent]`](#agent-models-for-flow-roles), [`[flow]`](#flow-which-flow-runs)
- **Where things live** and **the write barrier**: [Where Things Live](#4-where-things-live), [The Write Barrier and the Agents' Memory](#5-the-write-barrier-and-the-agents-memory)

## Your first day

`loomux init` keeps `.loomux/config.toml` short, because it writes only what departs from the defaults:

- the area declaration (`[area]`, `[layout]`, `[index]`, `[privacy]` and `[maintenance]`), when `init` registers the project as an area and no configuration stood there yet;
- `[modules]` entries set to `false` for the modules you declined, and `[commit] language` where it is not `en`;
- a policy rule where a detected stack brings one: a `uv` project gets a rule against `pip install`, a Django project one for applied migrations.

`[verify]` stays out: the lanes come from the built-in presets for each detected stack. `loomux check precommit --show` prints what runs (see [`[verify]`](#verify-check-chains--quality-gates)).

The first changes you are likely to make:

- **A path rule.** Add a rule to [`[policy.paths]`](#policypaths-path-protection-rules) for a file your agents must not write; `loomux config list` shows how many rules there are.
- **A key.** `loomux config set <key> <value>` shows the change as a diff and asks before it writes; `loomux config list` names every key and where its value comes from.

The guard refuses an agent's writes to the configuration, within the limits listed in [Hooks](hooks.md#7-the-decision-path-of-pre-tool-use): an agent proposes a change, and a human lists the open proposals and applies one.

```sh
loomux config set <key> <value> --propose
loomux config proposals
loomux config apply <id>
```

Every form of `loomux config` is in the [CLI reference](cli-reference.md#10-configuration-loomux-config).

### Letting the LLM edit the configuration (`llm_config`)

By default an agent only proposes. If you want your LLM to edit the configuration of **this project** itself, for example while setting up or debugging, you turn one switch per project: the field `llm_config = true` on the `[[area]]` entry of the registry. Without the field the switch is off.

```sh
loomux config llm          # shows the state
loomux config llm on       # a human only; also: loomux config llm --root <dir> on
loomux config llm off
```

Only a human runs `on` and `off`; the guard refuses them to an agent. Outside a registered area every form of `config llm`, the bare read included, exits 1 and names `loomux init`. The interactive `loomux init` asks last (default No): `let the LLM edit .loomux/config.toml of this project? (you can change this later with loomux config llm on|off)`. Non-interactively `init` sets nothing.

With the switch on, an agent may edit exactly this project's `.loomux/config.toml` with file tools and run `loomux config set|unset <key> [<value>] --yes` (without `--root`, `--global` and `--propose`, as a single plain line, from a shell standing at the project root; after a `cd` elsewhere the line stays refused). `loomux config list` then starts with `llm_config: on — agents may edit this file`. With the switch on the LLM can also loosen checks (`guard.mode`, `modules.*`, `[policy]` and others); you accept that when you turn it on. Everything else stays shut: every other manifest, `armed.toml`, `.loomux/state`, the registry, `open.toml`, the global configuration. What the guard opens in detail is under [Hooks](hooks.md#7-the-decision-path-of-pre-tool-use).

---

## 1. Principles of Configuration

1. **Human-Maintained & Agent-Guarded**:
   > [!IMPORTANT]
   > `.loomux/config.toml` is **not modified by an AI agent**, within the limits listed in [Hooks](hooks.md#7-the-decision-path-of-pre-tool-use): the write barrier refuses an agent's writes to it, and the guard refuses an agent the commands that write it (`loomux init`, a writing `loomux config`, `loomux area add`). Propose changes; a human writes and commits them, by hand or with `loomux config` (see the [CLI reference](cli-reference.md#10-configuration-loomux-config)).
2. **Deterministic & Strict**:
   All regular expressions and path globs are checked when the policy is read. A rule with a missing or empty `match`, a malformed glob, a missing or non-compiling `regex` or a missing `reason` is an error naming the file and the rule's number (`[[policy.commands.rules]] #2 needs a reason`), and the guard refuses the tool call instead of judging it.
3. **Separation of Config and State**:
   - `.loomux/config.toml`: Committed human-authored policies and check chains.
   - `.loomux/state/`: Ephemeral, machine-written state (session files, journal, caches). Always git-ignored.

---

## 2. Configuration Sections

### `[project]`
Top-level metadata describing the project.

```toml
[project]
name = "loomux"
version = "0.1.0"
agents = ["claude", "antigravity", "cursor"]
```

| Field | Type | Description |
|---|---|---|
| `name` | string | Not read by loomux; the scope comes from `[area] scope`. |
| `version` | string | Not read by loomux. |
| `agents` | array of strings | Not read by loomux. `loomux init` keeps the hosts it set up in `.loomux/state/answers.toml`, not here. |

---

### `[policy.paths]` (Path Protection Rules)
Defines path patterns that AI agents are forbidden from writing to or editing.

Built in, with no entry here: `.env`, `.env.*`, `*.pem`, `*.key`, `id_rsa*`, `*.p12`, `.npmrc`, `.pypirc`, `credentials.json` and `.aws/**` (secrets); `.loomux/no-verify` and `.loomux/state/hooks/**` (the stop gate's own controls); `uv.lock`, `poetry.lock`, `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, `Cargo.lock` and `go.sum` (lock files). A project's rules come on top of these and cannot remove them.

```toml
[policy.paths]
rules = [
  { match = [".env", ".env.*"], reason = "Secrets and environment files must not be written by agents" },
  { match = ["*.pem", "*.key", "id_rsa*"], reason = "Private keys and certificates are human-managed" },
  { match = [".loomux/config.toml"], reason = "The guard's own configuration is protected from agent edits" },
  { match = ["package-lock.json", "go.sum", "uv.lock"], reason = "Lockfiles are maintained by package tools, not by hand" }
]
```

| Field | Type | Description |
|---|---|---|
| `rules` | array of tables | List of path inspection rules. |
| `rules[].match` | string or array of strings | Globs relative to the project root, in `path.Match` syntax. A pattern without `/` is matched against the file name alone (`*.key`, `.env.*`); a pattern with `/` against the whole relative path, where `*` does not cross a `/`. `**` means any depth as the ending `/**` (`.aws/**`) and as a leading `**/`, which stands for any directory, the root included (`**/secrets/*.txt`); anywhere else it is a plain `*`. A rule holds for a writing tool's target and for every path a shell line writes or removes alike. |
| `rules[].reason` | string (**Required**) | Explanatory message displayed to the agent upon refusal. |

---

### `[policy.commands]` (Command Execution Rules)
Defines shell command patterns executed in `Bash` or `PowerShell` tools that must be blocked.

The command rules for `git push`, for loomux's own commands that are a human's (`init`, `config`, `gate arm`, a gate's `--answer`) and for an interpreter that reads its program from stdin are built in and need no entry here. `.loomux/config.toml` needs none either: it is a built-in path rule under any directory, and the path rules judge every path a shell line writes or removes as well as a writing tool's target — a redirect into it, `sed -i`/`perl -i`, `tee`, `Set-Content`/`Add-Content`/`Out-File`, `cp`/`mv`/`Copy-Item` onto it, removing it or a folder above it. Reading it (`cat`, `grep`, `Get-Content`) stays allowed. The guard reads the command's words: a variable the line sets itself is put in, but in the default mode a path held in a variable set elsewhere is not caught; strict mode refuses a write whose expansion may land on a protected path. The limits are listed in [Hooks](hooks.md#7-the-decision-path-of-pre-tool-use).

```toml
[policy.commands]
rules = [
  { regex = '(^|\s)git\s+push(\s|$)', reason = "Pushing commits to remote is an exclusive human decision" },
  { regex = '(^|\s)rm\s+-rf\s+/', reason = "Destructive root filesystem commands are prohibited" },
  { regex = '(^|\s)pip\s+install\s+-r', reason = "Dependencies must be managed via lockfiles and declared workflows" }
]
```

| Field | Type | Description |
|---|---|---|
| `rules` | array of tables | List of command inspection rules. |
| `rules[].regex` | string (**Required**) | Go RE2-compatible regular expression. |
| `rules[].reason` | string (**Required**) | Explanatory message displayed to the agent upon refusal. |

---

### `[guard]` (How Hard the Guard Reads)

```toml
[guard]
mode = "default"   # or "strict"
graph_hint = true  # default; false switches the hint below off
```

`default` holds against an agent that errs or takes a shortcut: the common
writing and removing commands, their wrappers, globs, brace expansion and the
folders above a kept path. `strict` also holds against one that means to get
round it: every target is resolved by the file system (trailing dots and
blanks, 8.3 short names, case, junctions), loomux's own commands are known by
their arguments rather than the program's name, a program the guard does not
know is refused on a protected path, and so is a write whose path holds an
expansion (`$X`, `$(…)`, a backtick, `%X%`) that may land on one. Without the
key the mode is `default`; any other value is an error, and the guard then
refuses every call as for a broken configuration. Strict mode refuses more
than a project may like: in this repository it refuses `go build -o
bin/loomux.exe`, because `bin/*` is a protected path and `go` is no verb the
guard knows. See [Hooks](hooks.md#7-the-decision-path-of-pre-tool-use).

`graph_hint` points an agent at the code graph. The first time a session (or
one of its subagents) greps code for a symbol — the Grep tool, or grep, rg,
git grep or Select-String in a shell — the guard refuses the call once with
`loomux graph callers <name>` and lets the same command through on the
repeat. It stays silent without a built graph where the shell stands, for a
search over docs, logs or configuration, and without a session. Without the
key the hint is on; `false` switches it off, and any value that is no boolean
is an error like a broken `mode`. Why this form and not another:
[the synthesis](../wiki/syntheses/graph-hinweis-im-waechter.md).

---

### `[verify]` (Check Chains & Quality Gates)
Says what `loomux check` and the post-edit hook run. **Without any `[verify]`
the built-in presets apply** to every stack detection finds; the section only
changes what differs. `loomux check <profile> --show` prints the table that is
in effect (see [CLI Reference](cli-reference.md#loomux-check-request---root-path---show--v---arm)).

```toml
[verify]
max_parallel = 8        # processes at once; default: the number of CPUs
timeout      = 600      # seconds per command; default 600, no upper limit

[verify.profiles]       # built in: edit = [lint, types, rules], precommit = all six, stop = all six
edit      = ["lint", "types", "rules"]
precommit = ["lint", "types", "test", "coverage", "graph", "rules"]
stop      = ["lint", "types", "test", "coverage", "graph", "rules"]   # what the stop gate runs at a turn end

[verify.go]             # per stack; stacks not named keep their preset
lint     = ["go vet ./...", "{loomux} check gofmt cmd internal"]
coverage = "{loomux} check gocover --profile {coverprofile} --floor 90"

[verify.typescript.lint]            # table form
commands = ["npx eslint ."]
on_file  = ["npx eslint --cache {file}"] # what post-edit runs; without it, commands
threaded = true

[verify.cpp]
types = false           # switch a lane off, also against a preset

[verify.project]        # project-wide, no stack, in the root
lint = "make lint"
```

| Key | Type | Description |
|---|---|---|
| `max_parallel` | positive integer | Cap on child processes running at once, across all lanes. Default: the number of CPUs. |
| `timeout` | positive integer | Seconds each command may run. Default 600; no upper limit. The post-edit hook and the stop gate also have a budget for the whole run (`--budget`, default 50 s and 270 s); `loomux check` has none. |
| `profiles.<name>` | list of kinds | A named set of kinds. `edit` (post-edit), `precommit` (the pre-commit gate) and `stop` (the stop gate at a turn end) are built in and can be overridden, but not removed. An empty list, an unknown kind or a reserved name is a load error. |
| `<stack>.<kind>` | string, list, `false` or table | How one kind runs for one stack; see below. |
| `gdscript.import_check` | boolean | Default `true`: a `test` or `coverage` lane the project configures for GDScript is `unready` until the Godot editor has imported the project (`.godot/global_script_class_cache.cfg`); the note names `loomux godot rescan`, which imports the project and keeps its `project.godot`. |
| `gdscript.godot` | string | The Godot binary `{godot}` names, relative to the root or absolute. Checked after `GODOT_BIN` and before `GODOT_BIN_DIR` and `PATH`, and held to the line the project wants: a binary of another line is refused, not passed over. |
| `python.tools`, `gdscript.tools`, `sql.tools` | table of tool to version | Pins the version of a tool the presets bring themselves: `ruff`, `mypy`, `pytest`, `coverage` for Python, `gdtoolkit` for GDScript, `sqlfluff` for SQL (`tools = { ruff = "0.6.*", mypy = ">=1.16,<2" }`). A version without an operator means `==`. Unset, a lane runs the newest version, as without the key. A tool the stack's presets do not bring, a version with a space or a quote, and `tools` under any other stack are load errors. The variants that run the project's own type checker (`uv run pyright`, `uv run mypy`) are not affected: the project pins that tool itself. |

Every other key is a load error that names the file and the key, on every
level: `[verify]`, `[verify.<stack>]` and `[verify.<stack>.<kind>]`. So is
the old top-level form `[verify].types = "…"`; the message points to
`[verify.<stack>].types`.
Commit message rules are not part of `[verify]`: `[verify.commit]` is refused
like any other unknown stack. Commit message policy is configured in the dedicated
top-level `[commit]` table (see below).

#### Kinds, profiles and reserved names

There are six kinds, in the order they are listed: `lint`, `types`, `test`,
`coverage`, `graph`, `rules`. A request to `loomux check` is a profile, `all` (always all six
kinds) or a comma list of kinds (`lint,types`). The names `gofmt`,
`commit-msg`, `gocover`, `linecov`, `godot-suite`, `gut-suite`, `graph-fresh`, `blast-audit`, `all`, `lint`, `types`, `test`, `coverage`, `graph` and `rules` are
reserved; a profile with one of them is a load error. `stop` is not reserved:
it is a built-in profile like `edit` and `precommit`, and a project whose suite
is too slow for every turn end narrows it (`stop = ["lint", "types"]`).

The built-in profiles carry `rules` (`edit = ["lint", "types", "rules"]`;
`precommit` and `stop` end in `"graph", "rules"`). **A project that sets its
own `profiles` adds `rules` to them itself**; a profile written without it
never runs the rules, whatever the project declares. Without a `[rules]` table
nothing changes: the lane is not planned and `--show` prints no row for it.

#### Stacks

`[verify.<stack>]` exists for `go`, `python`, `typescript`, `vue`, `svelte`,
`css`, `html`, `gdscript`, `csharp`, `cpp`, `java`, `php`, `shell`, `sql`, `rust`, plus `wiki` and
`project`. Any other name is a load error.

- **Where a stack runs.** Detection reads the root and one level below it
  (`go.mod`, `pyproject.toml`, `CMakeLists.txt`, `tsconfig.json` beside
  `package.json`, `package.json` above a JavaScript or TypeScript file that
  is neither tooling configuration at its side nor in a nested package,
  `package.json` that names `vue` or `nuxt` above a `.vue` file,
  `package.json` above a `.svelte` file, `svelte.config.js`,
  `project.godot`, `Cargo.toml`, `*.sh`, `*.sql`, …), and also every member a
  JavaScript workspace declares, at any depth: the patterns of `workspaces`
  in the root's `package.json` (also Yarn's `{"packages": […]}`) and of
  `packages` in `pnpm-workspace.yaml`, a leading `!` excluding, each
  directory with a `package.json` (`**` reads as `*`, one level). Such a
  declaration answers the question about the root's `package.json`. Each
  directory in which a stack was found is an **area**: `.` for the root,
  else the top-level directory or the member. Two areas give two lanes (`lint/typescript@admin`,
  `lint/typescript@web`), each run in its area. There is no override per area.
- **A configured stack counts as detected.** A `[verify.<stack>]` that gives
  at least one kind a command runs in the root, even where detection found
  nothing.
- `.js`, `.mjs`, `.cjs` and `.jsx` belong to `typescript`, as do `.ts`,
  `.mts`, `.cts` and `.tsx`; there is no `javascript`. That holds in a
  Vue or Svelte project too, for `.svelte.js` and `.svelte.ts` as well;
  `vue` has the `.vue` files and `svelte` the `.svelte` ones. Godot code is
  `gdscript`.
- `wiki` knows only `lint = false`, which switches off both wiki lanes that
  run in loomux's own process: the lint of the edited page in the post-edit
  hook, and `lint/wiki`, the lint over the whole bundle that `loomux check`
  and the stop gate add wherever `lint` is requested and the project has a
  wiki. `lint/wiki` checks the bundle's structure only and is reported after
  every other lane. The drift rule — code changed, documentation not — stays
  with `loomux wiki-gate`, a command of its own.
- `wiki-sources` knows only `lint = false`, which switches off
  `lint/wiki-sources`, the check of the wiki's source pins that
  `loomux check` adds after `lint/wiki` (not the stop gate), and nothing
  else; `[verify.wiki] lint = false` leaves it running. Its lane key of its
  own (`lint/wiki-sources@.`) lets it serve its probation apart from
  `lint/wiki`. It judges only the pins of the project's own scope against
  `_identities.tsv` at the root; see
  [`loomux wiki repin`](cli-reference.md#loomux-wiki-repin---root-path).
- `project` has no preset. Its lanes run in the root for `loomux check`; the
  post-edit hook runs them only with `on_file`, and only beside the lanes of
  an edited file whose stack is active.

#### The forms of a kind

A stack table knows the keys `lint`, `types`, `test`, `coverage`, `graph` (and
`import_check` and `godot` in `[verify.gdscript]`). Each kind is one of:

| Form | Example | Meaning |
|---|---|---|
| string | `lint = "make lint"` | one command; **replaces the whole lane** |
| list | `lint = ["go vet ./...", "{loomux} check gofmt ."]` | several commands; **replaces the whole lane** |
| `false` | `types = false` | switches the lane off, also against a preset |
| table | `[verify.go.test]` with `measuring = "…"` | **merges key by key** onto the preset |

The keys of the table form:

| Key | Type | Description |
|---|---|---|
| `commands` | list | What `loomux check` runs. |
| `on_file` | list | What the post-edit hook runs for one file; without it the hook runs `commands`. |
| `threaded` | boolean | Run the commands side by side instead of one after another. |
| `measuring` | string | `test`/`coverage` only. The one command `test` runs instead of `commands` when `coverage` is in the same run. |
| `measure` | string | `test`/`coverage` only. The one command `coverage` runs first when its predecessor is not in the run. |
| `after` | kind | `test`/`coverage` only. The kind of the same stack this lane waits for. Cycles are load errors that name the ring. |
| `needs` | list | Files, relative to the lane's directory and inside it, the lane's `commands` cannot mean anything without. A missing one makes the lane `unready`: skipped and named in an edit, red in a check. They do not guard `on_file`: an edit that runs a lane's form for one file runs it either way. |
| `when_found` | list | Patterns in the form of `tests_when`; each must be found under the lane's directory, or the lane is `unavailable` (`none found: <pattern>`). A pattern with a slash inside, without `:`, names one path below the lane's directory, also in a directory the test search skips (`vendor/bin/phpunit`). A path in `node_modules/` and a pattern `package.json:<text>` are also looked for in each directory above the lane's up to the root, as Node resolves them: a workspace hoists its members' tools into the root's `node_modules`; for `package.json:<text>` only the `package.json` of each of those directories counts. A missing path drops only the commands that name it where others remain; where it is named by all of them or by none, the lane is `unavailable`. Checked before `needs` and `{godot}`. |
| `skip_when_only` | list | Globs, relative to the repository root and in the syntax of `[policy.paths]`, of paths the lane does not care about. At a commit (inside the pre-commit hook, where git hands in `GIT_INDEX_FILE`) and at a turn end (against the last green tree, or against the base's tree when there is none; where a commit inside the turn moved HEAD and the turn end runs the graph lane, the paths that commit took since the base's commit count too), a lane whose every changed path matches one of them is `not-applicable` with the note `only skip_when_only paths changed (…)`. A lane that reads its files (as Go's `coverage` reads the coverage file `test` writes) inherits that, so `[verify.go.test] skip_when_only` keeps `coverage` from measuring the suite itself; one that only orders after it (`after` alone) runs; a run that asks for `coverage` alone needs the key on `coverage`. With no changed path, by hand (`loomux check` without the hook) and in an edit every lane runs. Matching is case-sensitive; a path that differs only in case runs the lane. |
| `lock` | boolean | Take the lane's stack and area for itself in this checkout while its processes run, `measure` included: one locked lane binds every lane of its stack in that area, so a lint waits for a suite that rewrites the sources it reads; `lock = false` on one lane does not exempt it while another lane of the stack sets `lock = true`, and the root lanes (`graph`, `rules`) stay outside. A second run of such a lane for the same stack and area waits, holding no `max_parallel` slot, and prints `<lane>: waiting for the lock (held by loomux pid …, <caller>, since …s)`. Lanes of one stack and area in the same run take turns the same way, and say `held by another lane of this run`. At a turn end and in an edit the wait counts against the budget and ends as `budget`; in `loomux check` and the pre-commit gate it ends after `[verify].timeout` as `timed-out`. The lock is the operating system's, under `.loomux/state/locks/`, and a dead holder lets it go. For `csharp` it is one lock for every area of the repository: a test project builds the project it references into that project's `obj/` and `bin/`. For tools that rewrite sources while they measure. |

- **Replace or merge.** A string or a list stands for the lane as written:
  `measuring`, `measure`, `on_file`, `needs`, `when_found`, `skip_when_only` and `lock` of
  the preset no longer apply; only `after` stays. A table changes only the
  keys it names: `[verify.go.test] measuring = "…"` keeps the preset's
  `commands`.
- A key is either a value or a table in TOML: `test = "…"` and
  `test.measuring = "…"` in the same table are invalid. Use the table form with
  `commands`.
- `true`, an empty list, an empty command and an unclosed quote are load
  errors.
- **Commands are argv, not shell.** Each command is split by shell word rules
  and started directly; there is no `cmd /c` and no `sh -c`. Pipes, `&&` and
  globbing by a shell do not exist.
- Before any command starts, its tool must be on the `PATH` (also for
  configured commands); otherwise the lane is `missing-tool`. Without
  `shellcheck`, `bats` or the `uvx` that fetches sqlfluff, none of which a
  project's package manager brings along, a check's lane is `unavailable`
  instead; an edit still names the tool.

#### Placeholders

Only these names are replaced, each inside one argument (the php, html, css and shell ones may stand for several); every other brace
stays literal (`-run 'Test{A,B}'`).

| Placeholder | Value |
|---|---|
| `{file}` | The edited file, relative to the lane's area, with forward slashes. **Only in `on_file`**; anywhere else a load error. |
| `{area}` | The absolute directory of the lane's area. |
| `{coverprofile}` | `.loomux/state/cover/<run-id>-<stack>-<area>.out`, one per run and lane. |
| `{coverdata}` | The same with `.data`. Python lanes also get `COVERAGE_FILE={coverdata}` in their environment. |
| `{loomux}` | The running binary. The Go preset finds `gocover` this way even where loomux is not on the `PATH`. |
| `{tool:NAME}` | A whole argument: the requirement `NAME` runs from, `NAME==<version>` (or `NAME<specifier>`) where `[verify.<stack>].tools` pins it, else `NAME`. The Python and GDScript presets name their tools this way (`uv run --with {tool:mypy} mypy …`, `uvx --from {tool:gdtoolkit} gdlint .`). |
| `{from:NAME}` | A whole argument: `--from=NAME==<version>` where `tools` pins `NAME`, else no argument at all, for `uvx` (`uvx {from:ruff} ruff check .`). |
| `{gradle}` | A whole argument: the area's Gradle wrapper by its absolute path (`gradlew.bat` on Windows, `gradlew` elsewhere), else `gradle` from the `PATH` (`{gradle} test`). |
| `{solution}` | A whole argument: the one `.sln` or `.slnx` file in the area, else no argument at all, so dotnet picks the folder's project itself (`dotnet build {solution}`). A solution in the root also makes the root the only `csharp` area: it builds the projects below it. |
| `{phpcs-standard}`, `{phpcs-files}` | Filled in the lanes of the `php` stack only, whichever command names them; elsewhere they stay literal. Standing alone, where the area or a directory above it holds `.phpcs.xml`, `phpcs.xml`, `.phpcs.xml.dist` or `phpcs.xml.dist`, no argument at all, so PHP_CodeSniffer reads that configuration; else `--standard=PSR12`, and `--extensions=php`, `--ignore=*/vendor/*` and `.` as three arguments. |
| `{phpstan-defaults}` | Filled in the lanes of the `php` stack only, whichever command names them; elsewhere they stay literal. Standing alone, where the area holds `phpstan.neon`, `phpstan.neon.dist` or `phpstan.dist.neon`, no argument at all; else `--level=max` and the paths the `autoload` of the area's `composer.json` names (`psr-4`, `psr-0`, `classmap`; not `autoload-dev`, not the area itself), those that exist, else `src` where it exists, each as an argument of its own. With none of them the lane is `unavailable` (`none found: phpstan.neon, composer.json autoload or src`). |
| `{html-validate}`, `{htmlhint}`, `{stylelint}` | Filled in the lanes of the `html` and `css` stacks only, whichever command names them; elsewhere they stay literal. `npx` and the tool where `node_modules/.bin` of the area or of a directory above it up to the root holds it (in a workspace the root's), so the project's own version runs with its configuration; else the pinned version through `npx --yes`: `html-validate@11.21.1`, `htmlhint@1.9.2`, and `-p stylelint@18.0.0 -p stylelint-config-standard-scss@18.0.0 stylelint`. An installed stylelint counts only beside the project's stylelint configuration, since the default configuration needs the shared one npx installs beside the pinned version. A pinned tool that npx cannot download (no network, an unreachable registry) leaves the lane `unavailable`, not `failed`. |
| `{stylelint-config}` | `css` only, as above. No argument at all where the project has a stylelint configuration: from the area upwards, for an edit from the file's directory upwards, one of `.stylelintrc` and `.stylelintrc.{json,yaml,yml,js,ts,cjs,mjs}`, the same names in `.config/` without the leading dot, `stylelint.config.{js,ts,cjs,mjs}`, or a `package.json` with a `stylelint` key. Else `--config` and loomux's default configuration, `verify/stylelint.config.mjs` in the [state directory](#machine-wide-settings-configtoml-in-the-state-directory), which extends stylelint-config-standard-scss; `loomux check` and the hooks write it there before the lanes start, never into the work tree. A configuration only in a subdirectory of the area is not found for the area's whole check, nor is a global one (`~/.config/stylelint/…`): there the default is passed too. An edit of a `.less` or `.sass` file without the project's configuration is `unavailable` (`no stylelint configuration for .less`): the default reads SCSS. |
| `{css-files}` | `css` only, as above: no list of files but `--allow-empty-input`, one `--ignore-pattern **/<dir>/**` for each directory the code graph's walk prunes (`node_modules`, `dist`, `build`, `coverage`, `htmlcov`, `vendor` and the others), `--ignore-pattern **/*.min.css` and the glob `**/*.{css,scss}`; stylelint's glob passes dot directories by itself. |
| `{html-files}` | `html` only, as above, standing alone and once per command: the area's `.html` and `.htm` files, relative and sorted, outside dot directories and the directories the code graph's walk prunes, each an argument of its own. html-validate has no switch to leave a directory out. A long list is split over several commands of the lane, each below 8000 characters, on every system: on Windows `npx` is `npx.cmd`, which cmd.exe runs, and cmd.exe takes at most 8191. With no page the lane is `unavailable` (`none found: *.html, *.htm`). |
| `{shell-files}`, `{bats-files}` | `shell` only, standing alone and once per command: the area's `.sh`, `.bash` and `.bats` files, or its `.bats` files alone, listed and split as `{html-files}` is. Like there, a nested repository (a directory with a `.git` of its own, such as a submodule with Bats' helper libraries) is left out. With no file the lane is `unavailable` (`none found: *.bats`). |
| `{godot}` | `gdscript` only, anywhere else a load error. The line comes from the area's `project.godot`: `config/features` names major and minor, and where it is absent — a Godot 3 project from 3.1 on — `config_version=4` stands for the whole 3 line, of which only the major version is compared. A `config_version` that names no line of its own, `5` without `config/features` included, leaves the lane `unready`. A binary named in `GODOT_BIN` or `[verify.gdscript] godot` is held to that line: one of another line is refused, not passed over, since naming it was deliberate. Where neither names one, the engines of `GODOT_BIN_DIR` (its files whose name begins with `godot`, in name order) and then `godot`/`godot4` on the `PATH` are asked in turn, and the first that fits the line wins. On Windows the `_console.exe` beside a found `.exe` is taken, since the window build writes nothing to stdout. A mono build is required where the project has a `[dotnet]` section. No candidate fitting is `unready`, naming the version found and the line wanted; no candidate at all is `missing-tool`, saying what was looked at. Each distinct binary is asked once per run, for at most 30 s; at a turn end and in an edit the wait counts against the budget, and a lane whose binary could not be asked in time ends as `budget`, never as a mismatch. |

Go lanes run with the go tool's work directory and build cache under the
user's home: `GOTMPDIR=~/.loomux/tmp` and `GOCACHE=~/.loomux/go-cache`, each
only where the environment does not already set it. A sandbox that lets a hook
write only granted folders refuses `%TEMP%` and the default cache, and every go
command then fails before it reads a source; one fixed folder per user is
granted once and holds for every repository. It lies outside every repository,
so the tests' temporary directories find no repository above them. Where the
folder cannot be made or written, the lane is `unready` and names the path to
grant. On Windows, when loomux itself runs at Low integrity — typically because
its binary lies in a folder that carries a Low label, which some agent
sandboxes set on a repository — the note says so instead: a Low process may
write only where the folder is Low as well, so the cure is to run a copy from
outside that folder, as a loomux checkout's hooks do.

- A `coverage` lane that reads `{coverprofile}` while neither `test`,
  `test.measuring` nor `coverage.measure` of the same stack writes it is a
  load error.
- A coverage file that is missing when the lane starts makes it `failed`:
  `<path> is missing: the measuring run did not write it`.
- **Cleaning up.** `loomux check` and the post-edit hook both create
  `.loomux/state/cover/` before any lane starts and clean it the same way
  afterwards. A green run deletes its own coverage files at the end; a red
  one leaves them for inspection. Files of other runs are deleted once they are
  24 hours old, so two runs side by side never delete each other's profiles.
  A path outside `.loomux/state/cover/` is never touched. Beside the
  directory they write stylelint's default configuration into the state
  directory when a lane of the run names it, where it is missing or differs,
  through a temporary file renamed into place (see `{stylelint-config}`).

#### Presets

The presets are embedded in the binary (`internal/verify/presets.toml`) and
use the schema above, so a preset can say nothing a project could not. The
layers are: preset, then the first **variant** whose signal detection found,
then `[verify.<stack>]`. Each area chooses its variant from the signals found
in it or in the root; a signal in another area has no say there. A later
variant found too applies where it shapes no kind an earlier one won
(`biome` for `lint` beside `jest` for `test` and `coverage`); a variant that
shapes no kind, such as `maven`, wins them all.

| Stack | `lint` | `types` | `test` | `coverage` |
|---|---|---|---|---|
| go | `go vet ./...`, `{loomux} check gofmt .` (threaded) | — | `go test ./... -count=1` | `{loomux} check gocover --profile {coverprofile}` |
| python | `uvx ruff check . --output-format=concise` | `uv run --with mypy mypy --no-error-summary --no-pretty --exclude-gitignore .`; with `pyright`: `uv run pyright`; with `mypy`: `uv run mypy --no-error-summary --no-pretty` | `uv run --with pytest pytest -q --tb=short --no-header` | `uv run --with coverage coverage report --skip-covered --skip-empty -m` |
| typescript | `npx eslint .`; with `biome`: `npx biome check .` | `npx tsc --noEmit`; with `vue-tsc`: `npx vue-tsc --noEmit` | `npx vitest run`; with `jest`: `npx jest --ci` | `{loomux} check linecov --report coverage/lcov.info`, measured by `npx vitest run --coverage --coverage.reporter=lcov`; with `jest`: by `npx jest --ci --coverage --coverageReporters=lcov` |
| vue | as typescript | `npx vue-tsc --noEmit`; with `tsconfig-app`: `npx vue-tsc --build` | as typescript | as typescript |
| svelte | as typescript | `npx svelte-check`; with `tsconfig-app`: `npx svelte-check --tsconfig ./tsconfig.app.json` | as typescript | as typescript |
| css | `{stylelint} {stylelint-config} {css-files}` | — | — | — |
| html | `{html-validate} --preset standard {html-files}` (html-validate takes the preset only where it finds no configuration of the project); with `htmlhint`: `{htmlhint} {html-files}` | — | — | — |
| gdscript | `uvx --python <3.15 --with setuptools<81 --from gdtoolkit gdlint .`, `uvx --python <3.15 --with setuptools<81 --from gdtoolkit gdformat --check .` | — | `{loomux} check godot-suite --godot {godot}` (with `gdUnit4`), `{loomux} check gut-suite --godot {godot}` (with GUT) | `{loomux} check linecov --report {coverdata}` (with `gdUnit4` and `NanoCoverage`) |
| csharp | `dotnet format {solution} --verify-no-changes` | `dotnet build {solution} --nologo --no-incremental -warnaserror` | `dotnet test {solution} --nologo` (where a `.csproj` names `Microsoft.NET.Test.Sdk` or `xunit.v3`) | `{loomux} check linecov --report {coverdata}/*/coverage.cobertura.xml`, measured by `dotnet test` with `--collect "XPlat Code Coverage" --results-directory {coverdata}`; with `mtp`: `{loomux} check linecov --report {coverdata}/*.cobertura.xml`, measured by `dotnet test` with `--results-directory {coverdata} -- --coverage --coverage-output-format cobertura` (where a `.csproj` names `Microsoft.Testing.Extensions.CodeCoverage`) |
| cpp | `run-clang-tidy -p build -quiet` | `cmake --build build --parallel` | `ctest --test-dir build --output-on-failure` | `gcovr --root . --object-directory build --fail-under-line 100 --txt` |
| java | `mvn -B -q checkstyle:check` (where `pom.xml` names `maven-checkstyle-plugin`); with `gradle`: `{gradle} checkstyleMain checkstyleTest` (where a `build.gradle*` names `checkstyle`) | `mvn -B -q -DskipTests compile test-compile`; with `gradle`: `{gradle} compileJava compileTestJava` | `mvn -B -q test`; with `gradle`: `{gradle} test` | `{loomux} check linecov --report target/site/jacoco/jacoco.xml --report */target/site/jacoco/jacoco.xml`, measured by `mvn` with `org.jacoco:jacoco-maven-plugin:0.8.16:prepare-agent` and `:report`; with `gradle`: `{gradle} jacocoTestReport` and `check linecov` on `build/reports/jacoco/test/jacocoTestReport.xml` (where a `build.gradle*` names `jacoco`) |
| php | `php vendor/bin/phpcs {phpcs-standard} {phpcs-files}`; for an edit also `php -l {file}` | `php vendor/bin/phpstan analyse --no-progress {phpstan-defaults}` | `php vendor/bin/phpunit` | `{loomux} check linecov --report {coverdata}`, measured by `php -d xdebug.mode=coverage vendor/bin/phpunit --coverage-cobertura {coverdata}` |
| shell | `shellcheck -x -P SCRIPTDIR {shell-files}` | — | `bats {bats-files}` (where a `.bats` file exists) | — |
| sql | `uvx sqlfluff lint .` (where a sqlfluff configuration names a `dialect`) | — | — | — |
| rust | `cargo clippy --workspace --all-targets --config 'build.warnings="deny"'`, `cargo fmt --all --check` | `cargo check --workspace --all-targets` | `cargo test --workspace` (where a `.rs` file holds `#[test]` or a directory `tests/` exists) | `{loomux} check linecov --report {coverprofile}`, measured by `cargo-llvm-cov llvm-cov --workspace --lcov --output-path {coverprofile}` |

- The Python lanes bring their tools with `uv run --with`: a project that
  does not declare mypy, pytest or coverage as dependencies still runs them,
  inside its own environment, and one that pins them keeps its pins. Without
  mypy configuration mypy checks the root; it skips dot directories such as
  `.venv` and whatever `.gitignore` names. The flag for that,
  `--exclude-gitignore`, exists from mypy 1.16 on: a project that pins an
  older mypy sets `[verify.python.types]` itself, or configures mypy and gets
  the variant. The `mypy` variant applies where
  `[tool.mypy]` in `pyproject.toml`, `mypy.ini`, `.mypy.ini` or `[mypy]` in
  `setup.cfg` exists: it names no target, so that configuration has to set
  `files`. With both `pyright` and `mypy`, pyright checks.
- The gdscript `lint` takes `gdlint` and `gdformat` from the package
  `gdtoolkit`, which is where they ship; the registry has no package `gdlint`.
  `--python <3.15` and `--with setuptools<81` keep gdtoolkit 3 alive: its
  parser imports `sre_parse`, which Python 3.15 dropped, and it imports
  `pkg_resources`, which setuptools 81 dropped.
  loomux has no lint area of its own for them: a project that keeps a
  directory out of the check (an addon, a harness) lists it as
  `excluded_directories` in `.gdlintrc` (gdtoolkit 3.2.8 and later) and in
  `.gdformatrc` (4.3.0 and later). Both files are YAML; a directory is matched
  by name at any depth, and only `.git` is excluded by default.
- sqlfluff refuses to run without a dialect, and which one a project speaks
  loomux cannot know. The sql `lint` therefore runs only where a `dialect` is
  set in `.sqlfluff`, `setup.cfg`, `tox.ini`, `pep8.ini` (section
  `[sqlfluff]`) or `pyproject.toml` (section `[tool.sqlfluff.core]`), in the
  area or above it, for an edit in the file's directory or above it;
  elsewhere it is `unavailable`, as it is without a network to fetch sqlfluff
  over. sqlfluff merges a nested configuration into the one above, so one
  repository may hold several dialects. `uvx` runs sqlfluff alone: a project
  that uses its dbt templater, or any plugin, writes its own `lint` under
  `[verify.sql]`, which runs as written.
- Go, Python, GDScript, C#, C++, Java, PHP, TypeScript, Vue, Svelte, CSS, HTML, Rust, shell and SQL carry a `rules` lane, the same in each:
  `{loomux} check rules --cached` (the commit and the turn end read the index)
  and, for an edit, `{loomux} check rules` (the working tree). See
  [`[rules]`](#rules-the-layer-map).
- The gdscript `test` and `coverage` presets run `loomux check godot-suite`
  (gdUnit4 headless, in shards; it decides by the gdUnit4 report, never by
  its exit code) and need no configuration where the project ships the
  addons. `when_found` detects them: `test` needs a `plugin.cfg` that names
  `gdUnit4`, `coverage` one that also names `NanoCoverage`. Without them the
  lane is `unavailable` (`none found: plugin.cfg:NanoCoverage`) and the
  project runs on without it. With both lanes in one run, `test` measures
  through its `measuring` form and `coverage` reads the data it wrote into
  `{coverdata}`; `coverage` alone runs the suite in its `measure` step. Only
  that step and `test` name `{godot}`, so a commit that `test` skips through
  `skip_when_only` needs no Godot binary for `coverage` either. Both lanes
  take `lock`, since two runs share `.godot/loomux/` even without
  instrumentation, and neither has an `on_file` form: an edit runs no suite.
  `import_check` applies to both.

  To switch them off, set `test = false` (and `coverage = false`) in
  `[verify.gdscript]`; `lock = false` on both keeps them and drops the lock.
  While either sets it, `lint` takes it too: gdlint and gdformat would read
  the instrumented sources and hold one open against Nano Coverage's rename.
  A project that runs its own suite (GUT, say) writes the string form,
  `test = "…"`, which replaces the preset's lane. In the table form,
  `commands` alone drops the preset's `when_found` (it guards the preset's
  commands, not the project's) and keeps the rest of the lane, so set
  `measuring` too, or a coverage run still uses the preset's measuring form.
  `{godot}` finds the binary and checks it against the project (see the
  placeholder table); where a project writes the path into the command
  instead, write it with forward slashes, in
  single quotes when it holds a space: a backslash is literal in single
  quotes, and in double quotes unless it comes before `$`, a backtick, `"`
  or `\`, where it escapes the character. Before a newline in double quotes
  it also drops out, but the newline stays in the word (a shell would drop
  both). Outside quotes every backslash is an escape character. A tool named here has to be on the `PATH` or given by
  its path, else the lane is `missing-tool`: red for `loomux check` and the
  stop hook.
- The `on_file` forms: go `go vet ./...` and `{loomux} check gofmt {file}`
  (an edit formats only its own file), gdscript
  `uvx --python <3.15 --with setuptools<81 --from gdtoolkit gdlint {file}`, cpp
  `clang-format --dry-run --Werror {file}` (checks, never rewrites),
  typescript, vue and svelte `npx eslint --cache {file}` (biome: `npx biome check {file}`),
  css `{stylelint} {stylelint-config} {file}`, html
  `{html-validate} --preset standard {file}` (htmlhint: `{htmlhint} {file}`), shell
  `shellcheck -x -P SCRIPTDIR {file}`, sql `uvx sqlfluff lint {file}`, rust `cargo fmt --check -- {file}`
  (cargo checks the crate or workspace; `{file}` does not narrow it).
- The cpp `lint`, `types`, `test` and `coverage` carry `needs =
  ["build/CMakeCache.txt"]`: until the build tree is configured they are
  `unready` with `build/CMakeCache.txt is missing: configure the build first`.
  An edit still runs the lint's `clang-format` on the file, which needs no
  build tree. A `CMakeLists.txt`, `CMakePresets.json` or `meson.build` in the
  root makes the root the only `cpp` area: it builds what lies below, and a
  subdirectory checked on its own would find no build tree.
  Configuring is the project's decision (generator, options, toolchain), so
  loomux does not guess a configure step. The lint goes through
  `run-clang-tidy`, since `clang-tidy` lints only the files it is named and
  the compile commands name them all; `test` runs `after = "types"`, since
  ctest runs what the build built.
- The rust lanes run Cargo. `lint` turns the lints of the local crates into
  errors with `--config 'build.warnings="deny"'` (a Cargo setting, respected
  from Cargo 1.97 on) instead of `-- -D warnings`, which discards Cargo's
  build cache; the quotes are part of the value, which Cargo reads as TOML.
  No lane takes a `lock`: Cargo locks `target/` itself. `clippy`, `check`,
  `test` and the measuring run take `--workspace`, and `cargo fmt` takes
  `--all`, so a root package with members checks its members too. The test
  lane measures through `cargo-llvm-cov llvm-cov` (the form `cargo llvm-cov`
  expands to), which runs the suite itself and needs the `cargo-llvm-cov` tool
  and rustup's `llvm-tools-preview`; the binary is looked up by its own name,
  so without it the lane is `missing-tool` and `coverage` behind it `blocked`.
  A `Cargo.toml` in the root makes the root the only `rust` area: its
  workspace builds its members, which checked on their own would build them a
  second time. Tests are found by `#[test]`, by an attribute path ending in
  `::test` (`#[tokio::test]`, also `#[async_std::test]` and `#[sqlx::test]`)
  and by a `tests/` directory; a plain call `foo::test(x)` counts too, which
  is harmless since `cargo test` then runs zero tests, and `#[rstest]` alone
  is not matched.
- The java lanes run Maven; the `gradle` variant (a `build.gradle`,
  `settings.gradle`, or their `.kts` forms where a `.java` file lies below)
  runs Gradle through `{gradle}`. With `pom.xml` and a Gradle build side by
  side in one area the `maven` variant comes first and wins; `loomux check
  --show` marks each lane it decided with `# preset, variant maven over
  gradle`. Maven in `a/` and Gradle in `b/` each check their own area, and a
  Maven sample below a root Gradle build leaves the root to Gradle; `--show`
  prints an area whose build differs from the first area's as a commented
  `# java in <area>:` block. A root
  `pom.xml` or Gradle build makes the root the only `java` area: it builds its
  modules, which checked on their own would compile beside it. `types` takes
  `lock`, which binds every lane of the area, since all of them write
  `target/` or `build/`; `test` runs `after = "types"`, since it compiles
  first and a compile error would turn it red a second time. The Maven `lint` runs only where a `pom.xml`
  configures `maven-checkstyle-plugin`: no Checkstyle reads every Java
  version, so the project chooses it. `mvn checkstyle:check` from the command
  line runs the plugin's `default-cli` execution, which does not read a
  `<configuration>` inside an `<execution>`: there Checkstyle checks against
  its default `sun_checks.xml`. Put the configuration at the plugin level, or
  write `[verify.java] lint` yourself. The Gradle `lint` runs `checkstyleMain
  checkstyleTest` where a `build.gradle*` in the area, subprojects included,
  names `checkstyle`; Checkstyle applied only through a convention plugin
  (`buildSrc`, `build-logic`) gets no lint lane, which removes the lane and
  turns nothing red. Gradle's checkstyle tasks compile first, since their
  classpath holds the classes, so a compile error shows in `lint` as well as
  in `types`. An Android plugin (`com.android` in a `build.gradle*` or in
  `gradle/libs.versions.toml`; below a root Gradle build also one level down,
  where the module applying it usually is) selects the `android` variant: an
  Android build has no `compileJava` and its tasks depend on the build
  variant, so `lint`, `types`, `test` and `coverage` are off there, and the
  project writes them in `[verify.java]` if it wants them; the graph and the
  rules stay. Maven measures through JaCoCo's full
  coordinates and needs no JaCoCo in the `pom.xml`; the Gradle `coverage`
  needs the `jacoco` plugin in the build, and its `test` lane does not
  measure, since a build without the plugin has no `jacocoTestReport`. The
  reports are read in the area and in the modules one level below it.
- The csharp `test` lane measures through coverlet's VSTest collector, which
  `dotnet test` refuses from the .NET 10 SDK on once the project runs on
  Microsoft.Testing.Platform (MTP; xunit.v3 does from 4.0 on). A `global.json`
  whose `test.runner` is `Microsoft.Testing.Platform` selects the `mtp`
  variant: it is what switches `dotnet test` into its MTP mode, while the
  properties and packages of a project do not; `DOTNET_TEST_RUNNER`, which
  .NET 11 reads instead, is no file and selects nothing. On MTP the `test`
  lane does not measure, since a test application without
  `Microsoft.Testing.Extensions.CodeCoverage` rejects `--coverage`; `coverage`
  runs the suite itself through that extension, where a `.csproj` names it,
  and reads the Cobertura report it writes under a GUID name into
  `{coverdata}`. The extension honours `[ExcludeFromCodeCoverage]` by default,
  the marker `check linecov` knows.
- The php lanes run the project's own tools from `vendor/bin`, through `php`,
  since Composer's proxies are PHP scripts. Each lane names its tool in
  `when_found`: before `composer install` it is `unavailable`, not red, and
  the graph and the rules still run. Without a configuration of its own,
  PHP_CodeSniffer checks PSR-12 over the area, `vendor/` aside, and PHPStan
  the level `max` on the autoload paths of `composer.json` or `src`; with one,
  each reads it (see the placeholders).
  An edit also has `php -l` parse the file, before `composer install` too.
  Coverage needs Xdebug: `-d
  xdebug.mode=coverage` switches it on for the measuring run alone, and
  PHPUnit writes Cobertura, which `check linecov` reads; the scope comes from
  the `<source>` of `phpunit.xml`. A root `composer.json` makes the root the
  only `php` area: its `vendor/` serves the packages below it.
- The typescript lanes, JavaScript's too, wait for the project's tools in a
  `node_modules` of the area or of a directory above it up to the root,
  where `npx` finds them too (a workspace hoists its members' tools to the
  root, which then run in the root's version): each names its tool under
  `node_modules/.bin/` in `when_found` (the `biome` variant names `biome`),
  since without a terminal `npx` answers its own install prompt and fetches
  the newest version, unpinned. Before `npm install` they are
  `unavailable`, not red, and the graph and the rules still run. Yarn Plug'n'Play has no `node_modules`, so
  there they stay `unavailable` for good. `types` also needs a `tsconfig.json` in the area itself
  (`./tsconfig.json`: tsc looks for it upwards from there), and
  `coverage` `@vitest/coverage-v8`; without it, `test` runs unmeasured.
  Coverage is vitest's lcov report through `check linecov`; vitest keeps its
  settings in code, so files absent from the report are not checked.
- The `jest` variant (`"jest"` in a `package.json` or a `jest.config.*`,
  in the area or in the root) replaces vitest in `test` and
  `coverage`, as `gradle` replaces Maven: `npx jest --ci` (a missing snapshot
  fails instead of being written), measured with `--coverage
  --coverageReporters=lcov`, and both wait for `node_modules/.bin/jest`.
  `check linecov` reads `coverage/lcov.info`; Jest's default provider honours
  `istanbul ignore`, which the `nyc` profile reads. With vitest and Jest side
  by side, Jest wins. Mocha and `node --test` get no test lane.
- The vue and svelte lanes run and wait for the same tools. Where an area is a
  typescript stack too, which a Vue or Svelte project with `.js` or `.ts`
  files is, a check runs each of them once: the component stack carries it
  (`vue` before `svelte`), and the other is `not-applicable` ("lint covered by
  lint/vue"). Of `types` only typescript's stands aside, and only where the
  component stack's checker, vue-tsc or svelte-check, is installed: it reads
  the `.ts` files too. A table decides otherwise: a lane it shapes always runs, and the
  stack whose table names `lint`, or `test` or `coverage`, carries that lane
  for both, so `[verify.typescript] lint = "…"` or `lint = false` holds for
  the components too; an armed key has to name the lane that runs. An edit checks its file with the lanes of its own
  stack; a `.ts` file with vue-tsc where a `package.json` names `vue-tsc`
  (variant `vue-tsc`), since tsc cannot read a component it imports.
- ESLint reads a `.svelte` file only where the project's configuration has
  `eslint-plugin-svelte` in it; biome reads its script, and the whole
  component where `html.experimentalFullSupportEnabled` is on. svelte-check
  fails on an error, not on a warning (a project that wants both sets
  `npx svelte-check --fail-on-warnings` itself).
- The `tsconfig-app` variant (a `tsconfig.app.json` beside a
  `tsconfig.json`, in the area or in the root) checks with `vue-tsc --build`:
  the `tsconfig.json` create-vue writes only references the others, and
  `--noEmit` would check no file and pass. svelte-check follows no
  `references`, so there the variant names `tsconfig.app.json`, which
  create-vite writes; what only `tsconfig.node.json` holds is then not
  checked.
- **Measuring.** `test` measures only when `coverage` is in the same run and
  what the `when_found` of `coverage` names is found
  (go: `-covermode=set -coverprofile={coverprofile}`, python:
  `uv run --with coverage --with pytest coverage run -m pytest …`); on its own it stays the fast path.
  `coverage` runs `after = "test"`, but waits for `test` only when the test
  lane, as planned for this run, writes a file `coverage` reads: it runs its
  `measuring` form, or its command names the `{coverprofile}` or `{coverdata}`
  `coverage` reads. A Python `coverage` that reports with coverage.py
  (`coverage report`, `xml`, `json`, `html` or `lcov`) reads `{coverdata}`
  through `COVERAGE_FILE` even when its command does not name it; since every
  Python lane gets that variable, the environment says nothing about who
  writes. A `coverage` that reads no such file waits for `test` in any case.
  Otherwise, and when asked for on its own,
  `coverage` measures itself with `measure`; so `[verify.go] test = "go test
  ./..."`, which drops the preset's `measuring`, still gets its profile. A
  `coverage` without `measure` that reads a coverage file nobody in the run
  writes is red: "`test` did not run and there is no measure step", or
  "`test` does not write what this lane reads and there is no measure step".
  One that reads no coverage file just runs.
- **Thresholds live in the gate:** `--floor` for `gocover`, `fail_under` in
  `pyproject.toml` for Python, `--fail-under-line` for gcovr. Only Go checks
  per function (100 % unless `//coverage:exempt <reason>` stands above `func`).
- The Go preset measures without `-coverpkg`, because it does not know the
  module path; it under-reports tests that cross packages. A project names
  `-coverpkg` in its `test.measuring` and `coverage.measure`, as loomux does.
- GDScript has a coverage preset only where Nano Coverage ships beside gdUnit4; `check linecov` then holds the lines it reports.

#### The `graph` kind

The fifth kind checks what a commit's change reaches in the code graph. Go,
Python, GDScript, C#, C++, Java, PHP, TypeScript, Vue, Svelte, CSS, HTML, Rust, shell and SQL have a preset for it, with the same commands:

```toml
[stack.go.graph]
commands = ["{loomux} check graph-fresh", "{loomux} check blast-audit --cached --threshold 5"]

[stack.python.graph]
commands = ["{loomux} check graph-fresh", "{loomux} check blast-audit --cached --threshold 5"]

[stack.gdscript.graph]
commands = ["{loomux} check graph-fresh", "{loomux} check blast-audit --cached --threshold 5"]

[stack.csharp.graph]
commands = ["{loomux} check graph-fresh", "{loomux} check blast-audit --cached --threshold 5"]

[stack.cpp.graph]
commands = ["{loomux} check graph-fresh", "{loomux} check blast-audit --cached --threshold 5"]

[stack.java.graph]
commands = ["{loomux} check graph-fresh", "{loomux} check blast-audit --cached --threshold 5"]
```

`graph-fresh` rebuilds a drifted graph; `blast-audit --cached` is red when a
staged area has a seed with at least five callers (callers in tests count
too) and no changed test reaches it (see
[CLI Reference](cli-reference.md#loomux-check-blast-audit---root-path---cached----base-ref---threshold-n---skip-test-callers)).
The commands run one after the other, and `blast-audit` runs even after a red
`graph-fresh`, against the graph on disk; the lane is red then anyway.

- **One lane per run, in the root.** The graph belongs to the project root,
  not to a stack. A stack with several areas still gets one `graph/go`, not
  one rebuild per area, and of several stacks with a graph command only the
  highest-ranked runs it: in a repository with Go and Python, `graph/go`
  runs and `graph/python` is `not-applicable` ("graph covered by graph/go"),
  which leaves the verdict green. The rank is `go`, then `python`, `gdscript`, `csharp`, `cpp`, `java`, `php`, `typescript`, `css`, `html`, `rust`, `vue`, `svelte`, `shell` and `sql`; a stack outside that list follows them in byte order. In a
  repository with a Godot project beside Go or Python, their lane carries
  and `graph/gdscript` is `not-applicable` ("graph covered by graph/go" or "graph/python");
  `graph/gdscript` carries in a project with neither. The lanes stay listed
  in byte order, whichever carries. A stack without a graph lane
  (`project`, say) carries nothing: its lane says "no command", and the next stack with
  one runs.
- **Only in a check.** The edit scope plans no `graph` lane at all, as for a
  kind without a command: an `edit` profile that names `graph` never rebuilds
  on an edit.
- **A probe decides before the lane starts.** `loomux check` asks, in this
  order, whether `.loomux/state/graph/wiring.json` exists, whether there is a
  `HEAD` (`git rev-parse --git-path MERGE_HEAD HEAD`), whether no merge is in
  progress, and whether anything is staged (`git diff --cached --quiet`). The
  first "no" makes the lane `not-applicable` with that reason, which leaves
  the verdict green. So the lane is local by nature: it is `not-applicable`
  in CI and in every fresh clone (`.loomux/state/` is not committed), in a
  manual `loomux check precommit` with nothing staged, in a `commit --amend`
  without new changes, during a merge and at the root commit. It runs only
  where someone built the graph.
- **At the stop gate the lane judges the turn against HEAD.** `stop`
  includes `graph` by default. At a turn end the index is usually empty, so
  the stop hook writes the work through a copy of the index
  (`loomux-stop-index-<pid>` in the git directory, with `add -A`, untracked
  files included, `.loomux/state` left out) and hands only the graph lane
  that copy as `GIT_INDEX_FILE`; `blast-audit --cached` then compares
  everything git does not ignore against `HEAD`. The copy is removed after
  the chain, whatever its verdict; one left by a process killed during the
  chain is removed at the next turn end. Its probe asks whether the graph
  exists, whether there is a `HEAD`, whether no merge, rebase, cherry-pick
  or revert is in progress, and whether the work differs from `HEAD`
  ("nothing changed against HEAD"). A red lane holds the turn (exit 2) like
  any other, unless it is in probation (see [Lane
  probation](#lane-probation-loomuxarmedtoml)). Without a graph no copy is kept and the lane is
  `not-applicable`. Because the lane judges against `HEAD`, a tree found
  green before counts as green again only under the same `HEAD`: after a
  commit inside the turn the chain runs again.
  The finding is headed `blast audit: index against HEAD`, and "index" is
  the copy: the printed command, run by hand against the real index, which
  is usually empty, finds nothing. `loomux check stop` builds the same copy
  and runs the same lanes; the gate around them — the marker
  `.loomux/no-verify`, a tree already found green, the subagents' findings,
  the block counter — is the hook's alone. A project that defines `stop` in
  `[verify.profiles]` itself gets the lane only once it lists `graph`.
  **Limit:** judging against `HEAD` presumes the pre-commit gate audited
  every commit. A commit made past it inside the turn (`git commit
  --no-verify`, a cherry-pick or merge, a clone without armed hooks) is part
  of `HEAD` by the turn end and is never audited.
- **Changing the threshold** means replacing `commands` in the table of the
  stack that carries the lane, the highest-ranked (`go`, then `python`, `gdscript`, `csharp`,
  `cpp`, `java`, `php`, `typescript`, `css`, `html`, `rust`, `vue`, `svelte`, `shell` and `sql`): `[verify.go.graph]` in a Go repository, even one with a Godot
  project, `[verify.python.graph]` in a Python one without Go, and
  `[verify.gdscript.graph]` only in a Godot project with neither (and so on down the rank). An
  override under a stack that stands aside is never read. Replace
  **both** entries; a lane that names
  only `blast-audit` loses the rebuild:

  ```toml
  [verify.go.graph]
  commands = ["{loomux} check graph-fresh", "{loomux} check blast-audit --cached --threshold 10"]
  ```

- **Switching the lane off** takes `graph = false` under any one stack. The
  graph belongs to the root, so the switch is the project's: in a repository
  with Go and Python, `graph = false` under `[verify.go]` (or under
  `[verify.python]`) makes every graph lane `not-applicable` with "graph
  switched off under [verify.go]", naming the first such stack in byte
  order, and no other stack carries the graph in its place. Where no stack
  is left with a graph command, as in a Go repository with `graph = false`
  under `[verify.go]`, the lanes say "no command", as they always did. A
  switch under a stack the project does not have changes nothing. Leaving
  `graph` out of a profile (`precommit = ["lint", "types", "test",
  "coverage"]`) keeps it out of that profile only: `loomux check all` and
  `loomux check graph` still plan it.

#### Test detection

`test` and `coverage` run only where tests exist. The search runs through each
area recursively and skips every directory whose name starts with a dot
(`.git`, `.loomux`, `.venv`, `.tox`, …) as well as `vendor`, `node_modules`,
`third_party`, `venv`, `build`, `target` and `dist`: the tests of installed
packages do not make a project tested. It runs only when `test` or `coverage` is requested, so the `edit`
profile never walks the tree.

| Stack | Signal |
|---|---|
| go | a file `*_test.go` |
| python | a directory `tests/`, a file `test_*.py`, or `[tool.pytest` in `pyproject.toml` |
| cpp | `enable_testing(` in `CMakeLists.txt` |
| java | a file `*Test.java`, `*Tests.java`, `Test*.java` or `*TestCase.java` |
| php | a file `*Test.php` |
| rust | a file `*.rs` holding `#[test]` or an attribute path ending in `::test` (`#[tokio::test]`, with or without arguments), or a directory `tests/` |
| typescript | a file `*.test.*` or `*.spec.*`, or a directory `__tests__/` (what vitest and Jest find by default; a runner with no test to run fails). Which runner runs is the lane guard's matter: vitest needs `vitest` in a `package.json` of the area or of a directory above it up to the root (the root of a workspace declares its members' dependencies), Jest its variant |
| vue, svelte | as typescript |
| shell | a file `*.bats` |

- No tests: `test` and `coverage` are `unavailable`.
- A `[verify.<stack>].test` that writes the command skips the search: the
  string or list form, or a table with `commands`. Whoever writes the command
  has tests. `test = false` and a table that only changes `measuring`,
  `threaded` or another key keep the search.
- A stack without a signal (`gdscript`, `project`) runs its lane as soon as it
  is defined.

#### States and verdict

| State | When | `loomux check` | post-edit |
|---|---|---|---|
| `ok` | every command exited 0 | green | green |
| `failed` | exit ≠ 0, start error, output abandoned, coverage file missing | red | red, exit 2 |
| `timed-out` | its own `timeout` | red | red, exit 2 |
| `budget` | the run's budget was spent | — | skipped, named |
| `blocked` | the lane it waits for (`after`) is red; behind a lane in probation it is in probation itself | red, or in probation | red, exit 2, or in probation |
| `missing-tool` | a tool is not on the `PATH`, or `{godot}` finds no Godot binary | red | skipped, named |
| `unready` | Godot has not imported the project, a file in `needs` is missing, or for `{godot}` the binary found does not match the project (version, mono build) or the area has no readable `project.godot` | red | skipped, named |
| `unavailable` | the kind is defined but cannot run (no tests found) | neutral, counts as "nothing ran" | not shown |
| `not-applicable` | the kind is not defined for the stack, or `false`; for `graph`, the probe said no; or every changed path matched `skip_when_only` | neutral, shown | not shown |

- **What a lane inherits.** When the lane it waits for could not run, a lane
  takes over that state (`unavailable`, `not-applicable`, and in the edit scope
  also `budget`, `missing-tool`, `unready`) instead of turning `blocked`. In a
  check it takes over `budget` too when it reads the files that lane writes
  (a coverage file by name, or Python's data file): a lane stopped by the
  budget wrote nothing to read. A lane that only waits runs.
  A `test` that is switched off counts as not requested: `coverage` then
  measures itself with `measure`.
- **Verdict of `loomux check`, per requested kind:** if no lane of a kind ran
  and the kind is `not-applicable` nowhere, the check prints
  ``nothing to check for `<kind>` `` and exits 1 when the request named the
  kind -- a list of kinds, or a profile the project sets in
  `[verify.profiles]`, a built-in one it replaces included. A kind of `all` or
  of a built-in profile is left out instead, with
  ``no lane for `<kind>` here, left out``: a project without code has no test
  to run. That holds only while a lane of another requested kind ran; when
  none did, every such kind is ``nothing to check`` and exits 1, since a gate
  that checks nothing is not green. Otherwise exit 0 when no lane is red, 1 when one is. A load error
  exits 1, a malformed call 2. A red lane in probation fails nothing and
  counts as not red here.
- **Verdict of the post-edit hook:** an armed red lane exits 2 with its
  output on `stderr`; a red lane in probation exits 0 and its finding goes
  into the host's context with `(probation)`. A lane it skipped blocks nothing and is named on `stderr` as well,
  and at exit 0 in the host's context on `stdout`, for Claude Code
  `hookSpecificOutput.additionalContext`; under `--host antigravity` that
  `stdout` is not passed on, since whether agy reads a PostToolUse's context
  is unmeasured. A file whose ending no active stack claims gets no lanes and
  exits 0; under `--host codex` the call ends with 1 as soon as the payload
  names a file, since the Codex seam has no adapter.
- **Verdict of the stop gate:** the profile `stop` in the check scope, so the
  states read as in the `loomux check` column. An armed red lane exits 2 and
  holds the turn, with only the red lanes on `stderr`; a chain red only in
  lanes in probation lets the turn end with 0; a lane the budget did not reach,
  or a requested kind with nothing that ran, exits 1 — the gate could not
  judge, and the turn ends. See [Hooks](hooks.md#stop).
- **The marker `.loomux/no-verify`.** While it exists, the stop gate lets
  every turn end without running the chain. Findings of subagents are still
  delivered, and still hold the turn. A human creates and removes it; the policy refuses the path to
  an agent.

### Lane probation: `.loomux/armed.toml`

A lane that has never been green in a project warns instead of failing.
`.loomux/armed.toml` names the lanes that are armed: a red run of one of them
fails the gate. It is versioned, so every contributor and the CI read the same
lanes.

```toml
# Lanes that are armed: a red run of one of them fails the gate.
# Written by the pre-commit gate; a human edits it through `loomux gate`.
armed = [
  "lint/go@.",
  "test/go@.",
]
```

| The file | What it means |
|---|---|
| none | every lane is armed; every output reads as it did before the feature |
| there | every lane it does not name is in probation, a lane that comes later included |
| unreadable (no TOML, conflict markers, empty, an unknown key, the wrong type) | every lane is armed, and every run says so on `stderr` |

- **The key** is `<kind>/<stack>@<area>`, the area with forward slashes and
  `.` for the root. It always carries the area, unlike the name in a report:
  `lint/go` turns into `lint/go@.` in the report as soon as a second area
  joins, and the key stays `lint/go@.`. The project-wide lanes are
  `lint/wiki@.`, `lint/wiki-sources@.` and `<kind>/project@.`. On the command line the same keys
  are written with `/` (`lint/go@sub/dir`).
- **In probation** means the lane runs and shows its findings, and fails
  nothing. Only a red state carries `(probation)` (`lint/go: failed
  (probation)`); a green or skipped one reads as before. `loomux check` and
  the pre-commit gate end every run with a lane in probation with
  `probation: <keys> (warn only until a green commit arms them)`. The stop
  hook ends its report with that line only when a lane in probation is red;
  the post-edit hook writes no such line and marks each red lane in
  probation with `(probation)` instead. A lane that is `blocked` behind a
  lane in probation is in probation itself and not red; behind an armed lane
  it is red. Lanes with nothing to check (`not-applicable`, `unavailable`)
  stand neither in that line nor in `loomux gate status`; `missing-tool` and
  `unready` do. The probation holds alike for `loomux check`, the pre-commit
  gate, the stop hook, the post-edit hook and the CI.
- **A lane becomes armed** only through `loomux check precommit --arm`, and
  only when the run as a whole ends green. The command writes the file and
  puts it into the index of the commit itself; the hook `init` writes calls
  it. A commit with `--no-verify`, a hook of your own without the call and
  the CI arm nothing. By hand: `loomux gate arm`.
- **A commit of paths arms nothing.** On `git commit <path>` and
  `git commit --only <path>` the run neither arms, nor writes, and says
  `not armed: this commit takes only some paths; the next whole commit arms
  the lanes`. Git hands the hook an index there that does not become the real
  one after the commit. A file staged into it would go into the commit, but
  stand in the real index as a staged revert. `git commit`, `git commit -a`,
  `--include` and `--amend` arm.
- **Who creates the file.** `init` does, when before the run there was
  neither `.loomux/config.toml`, nor `.loomux/armed.toml`, nor a pre-commit
  hook of loomux (and the part `config` is chosen). **A project in which loomux is set up
  already, one with a configuration or the pre-commit hook of loomux, gets
  the probation only through `loomux gate disarm --all`, run by a human.**
  `init` creates nothing there, not even when it renews the hook.
- **A merge conflict.** One key a line, sorted; keep both sides. While
  conflict markers stand, the file counts as unreadable, so every lane is
  armed. `merge=union` is not set, since it would bring back a line removed
  with `gate disarm`.
- **Two warnings.** The file must not be ignored (`init` ignores only
  `/.loomux/state/`): if the project ignores `.loomux/` or the file, it never
  reaches a commit and holds on this machine only; `loomux gate status` and
  `loomux status` warn of it. The guard refuses an agent a write to the file,
  and an agent arms a lane only through a green
  `loomux check precommit --arm`, within the limits listed in
  [Hooks](hooks.md#7-the-decision-path-of-pre-tool-use).

---

### `[rules]` (The Layer Map)
Says which part of the code may use which. `loomux check rules` (the `rules`
lane of [`[verify]`](#verify-check-chains--quality-gates)) reads this table
and reports what breaks it; the findings are listed in the
[CLI reference](cli-reference.md#loomux-check-rules---root-path---cached).
**Without a `[rules]` table the lane is not planned and `--show` prints no row
for it**: a project that does not use it notices nothing.

```toml
[rules.layers.core]
paths   = ["godot/core/**", "godot/model/**"]
may_use = ["core", "data"]
bases   = ["RefCounted", "Resource", "Object"]
tests   = true

[rules.layers.game_state]               # an exception is a layer of its own
paths   = ["godot/model/game_state.gd"]
may_use = ["core", "data", "procgen"]
tests   = true

[rules.layers.ui]
paths   = ["godot/ui/**"]
may_use = ["core", "data", "services", "persistence", "autoload"]

[rules.layers.harness]
paths   = ["godot/harness/**"]
checked = false
```

A layer is a table under `[rules.layers]`; its name follows the rules for keys
in `config.toml`.

| Key | Type | Description |
|---|---|---|
| `paths` | list of globs | Required. The files the layer owns, relative to the repository root, in the glob dialect of [`[[policy.paths.rules]]`](#policypaths-path-protection-rules): a leading `**/` matches at any depth, a trailing `/**` matches everything below, a pattern without a slash matches the base name at any depth, everything else is `path.Match` (`*` stays inside one segment); a `**` in the middle of a pattern is not special. Separators are `/`; a glob with a backslash is refused, because `godot\core\**` would silently match nothing. |
| `may_use` | list of layer names | The layers an edge from this layer may point to. An edge into the layer's own files is always allowed. Unset, every edge is allowed (for a layer such as `test` that knows everything); `[]` allows only the layer itself. |
| `bases` | list of names | Base classes that resolve nowhere in the project (the engine's or the language's) which a file of the layer may extend. Unset, any is allowed. A base the project does resolve is an edge and falls under `may_use`. |
| `tests` | boolean | Default `false`. Every source of the layer needs its test module. |
| `checked` | boolean | Default `true`. `false` makes the layer known without any rule checking its files: no edges from it, no pairing, no "in no layer". Edges **into** it are still judged by the `may_use` of their source, so a layer that may use `harness` lists it. `checked = false` together with `may_use`, `bases` or `tests` is a map error. |

**Which layer owns a file.** A file belongs to at most one layer. When
several globs match it, the most specific wins, in this order (the same as
`internal/verify/rules/layers.go`):

1. A glob anchored at the root beats one that matches at any depth, that is,
   one with a leading `**/` or without a slash (which matches the base name).
2. Then a glob without a placeholder (`*`, `?`, `[`) beats one with.
3. Then more fixed segments before the first segment with a placeholder win.

Two globs of different layers that are equal in all three on the same file are
a map error (`<file> matches layers A and B equally`). That is how an exception
is written: `game_state` above owns one file inside the `godot/model/**` of
`core`, because its glob has no placeholder.

**Map errors** end `check rules` with exit `2` and are reported all at once: an
unknown key, a key under `[rules]` or in a layer that is not known, a layer
without `paths`, an empty list or an empty glob, a backslash in a glob, a layer
in `may_use` that is not under `[rules.layers]`, a glob that matches no file, a
tie as above, `checked = false` with another rule key, and a layer with
`tests = true` whose sources no installed test profile covers (Python has
none).

**There is no exception in the code.** No marker lets a line allow an edge. A
permission goes through the map, and so through a human: an agent proposes it
with

```sh
loomux config set rules.layers.ui.may_use core,data,services --propose
```

(a list is typed as items apart at commas; the value replaces the whole list)

and a human reviews it with `loomux config proposals` and applies it with
`loomux config apply`; the finding names the command.

#### The `rules` lane

`rules` is the sixth kind (see [Kinds](#kinds-profiles-and-reserved-names)).
Like `graph` it belongs to the repository root: at most one job per run,
carried by the highest-ranked active stack with a `rules` command, in the
rank of `graph` (`go`, then `python`, `gdscript`, `csharp`, `cpp`, `java`,
`php`, `typescript`, `css`, `html`, `rust`, `vue`, `svelte`, `shell` and `sql`). The presets of those stacks are the same:

```toml
[stack.go.rules]
commands = ["{loomux} check rules --cached"]
on_file  = ["{loomux} check rules"]
```

- The lane has no "nothing staged" probe: with nothing staged the index
  still holds every tracked file, so `check rules --cached` checks the tree as
  committed, in CI too.
- The commit and the turn end read the index (`--cached`; at a turn end the
  copy of the index that also holds the untracked files, as for `graph`); an
  edit reads the working tree. After an edit the lane warns and blocks nothing,
  armed or not (`rules/<stack>: failed (warn only)` and its findings); at the
  commit it blocks.
- An edit plans the lane once, at the root, for a source (`.go`, `.py`,
  `.gd`) or for `.loomux/config.toml`, whatever stack the file has; any other
  file plans nothing.
- The default profiles `edit`, `precommit` and `stop` carry `rules`. A project
  with its own `[verify.profiles]` adds `rules` to them itself.
- The instrumentation check of Nano Coverage (a source whose first line the
  tool wrote and a killed run left, in a Godot project at the root or in any
  directory below it) belongs to the lane and needs only a
  `[rules]` table, not a layer; it runs only at the commit.

### `[modules]` (What Runs in This Project)

Switches the three modules of loomux on or off for one project. A missing
table or a missing key means **on**; an unknown key or a value other than
`true`/`false` makes the file count as broken, so a misspelt `graf = false`
cannot look configured and not be.

```toml
[modules]
hooks = true   # post-edit, stop, session-start, subagent-start/-stop
brain = true   # the wiki lanes, the brain_* MCP tools, convert and fetch
graph = false  # the graph_* MCP tools
```

| Key | Type | Default | Off means |
|---|---|---|---|
| `hooks` | boolean | `true` | `loomux hook post-tool-use`, `stop`, `session-start`, `subagent-start` and `subagent-stop` exit 0 at once and do nothing. |
| `brain` | boolean | `true` | The lane `lint/wiki` is off everywhere — edit lane, `loomux check` and the stop gate — exactly as `[verify.wiki] lint = false` would turn it off, and so is `lint/wiki-sources`, as `[verify.wiki-sources] lint = false` would; `loomux mcp` offers no `brain_*` tool; `loomux convert` and `loomux fetch`, run in this project, refuse with exit 1. |
| `graph` | boolean | `true` | `loomux mcp` offers no `graph_*` tool. |

- **The guard always runs.** `hook pre-tool-use` does not read `[modules]`:
  the write barrier is global and protects other repositories' read-only
  areas, so no project can switch it off.
- **The bridge reads it at start.** `loomux mcp` takes the project from
  `--root`, else from the first `.loomux/config.toml` above the directory the
  host started it in; outside any project it offers every tool. A host caches
  `tools/list`, so a change takes effect when the bridge restarts.
- **The commands stay.** `loomux brain …` and `loomux graph …` on the command
  line are not modules; `[modules]` decides what runs by itself and what an
  agent is offered.
- `loomux config set modules.graph false` writes the key; `true` removes it
  again, since a default is never written.

---

### `[commit]` (Commit Message Validation)

Configures the validation rules enforced by `loomux check commit-msg` and the `.githooks/commit-msg` hook.
If `[commit]` is omitted from `.loomux/config.toml`, standard defaults apply: `language = "en"`, `threshold = 2`, `conventional = true`.

```toml
[commit]
language     = "en"       # "en" (default) or "de"
threshold    = 2          # hits in one line that refuse it (default: 2)
conventional = true       # require Conventional Commits subject line (default: true)

# A line one of these matches is skipped whole
[[commit.allow]]
regex  = '(Müller|Zürich|Löwis)'
reason = "Proper names with umlauts: two of them in one line would refuse it"
```

| Key | Type | Default | Description |
|---|---|---|---|
| `language` | string | `"en"` | Target language for the commit message: `"en"` (English) or `"de"` (German). |
| `threshold` | integer | `2` | A line carrying this many hits or more is refused. Must be `> 0`. |
| `conventional` | boolean | `true` | When `true`, validates that the first line matches the Conventional Commits format `<type>[(<scope>)][!]: <description>`. |
| `allow` | list of tables | `[]` | Exception rules. Each entry must specify `regex` (valid RE2 pattern) and `reason` (non-empty string). A line the pattern matches is skipped whole, hits and all. |

### `[worktree]` (Worktree Mirrors)
Names gitignored directories of the main checkout that `loomux worktree link` makes available in a linked git worktree through a Windows junction. Always read from the main checkout's `.loomux/config.toml`. Junctions exist only on Windows; there are no symlinks on other systems. The mechanism is described in [Hooks](hooks.md#9-worktree-mirroring).

```toml
[worktree]
mirror = [
  "node_modules",
  ".cache",
  "vendor",
  "testdata/large-fixtures"
]
```

| Field | Type | Description |
|---|---|---|
| `mirror` | array of strings | Paths relative to the project root, mirrored so that a worktree does not have to rebuild or re-download them. An entry that is empty, absolute or leaves the project with `..` makes the file count as broken (exit 1). No table, no key or an empty list means nothing to mirror. |

---

### `[graph]` — there is none

An earlier draft of this manual specified a `[graph]` section with `extensions`,
`exclude` and `freshness_check` fields. None of it exists in the code, and none
is planned. The question keeps coming back, so the answer is here rather than
left to be rediscovered:

- **The languages a build parses follow from the extractors, not from a list a
  repository declares.** `internal/code/extract/golang` reads `.go` files and
  `internal/code/extract/python` reads `.py` files and
  `internal/code/extract/gdscript` a Godot project's `.gd`, `.tscn`, `.tres`
  and `.godot` files, because that is what each knows how to read; a fixed list in `internal/code/extract/all` holds them,
  and the extension alone picks the one that runs on a file. A further
  language joins that list in code, and no config key decides which extractor
  runs on a given file.
- **Narrowing a single build to a subset of the tree is a flag on the
  command, not a repository setting.** `loomux graph build` and `loomux graph
  check` already take `--root`; a future narrowing flag on one invocation is
  the right shape for "index only this subtree today", because that choice
  belongs to whoever runs the command, not to the tree being indexed.
- **`freshness_check` never had a decision to make.** `internal/code/freshness`
  always compares size and mtime first and falls back to a content hash only
  when those disagree — a fixed rule, not a strategy a project could turn off.
  There is nothing left to configure.

What narrows or shapes one build belongs to the invocation that runs it, not to
the configuration of the repository being indexed. If this section returns, it
is because a real requirement forced a section-level knob to exist, not because
the manual once sketched one.
A `[grep]` table with `max_filesize` (default `67108864`) sets the search
corpus limit of the project: `graph build` and `graph grep` use it when no
`--max-filesize` flag is given, and a changed value rebuilds the index on the
next search. `0` means unlimited; the flag wins for one run.

---

### The Area Declaration: `[area]`, `[layout]`, `[wiki]`, `[index]`, `[maintenance]`, `[model]`

These tables, with `[privacy]` below, declare a knowledge area; the brain
module reads them. A file without `[area]` declares no area. A value of the
wrong type is an error that names the table and the key.

```toml
[area]
scope = "project/loomux"

[layout]
wiki = "wiki"

[wiki]
untouched_days = 180

[maintenance]
on_merge = true
branch = "master"

[model]
enabled = true
roles = { describe = true, place = false, propose = true }
```

| Key | Type | Default | Description |
|---|---|---|---|
| `area.scope` | string (**Required**) | — | The scope this project is registered under, e.g. `project/loomux`. |
| `layout.wiki` | string | — | Where the wiki bundle lives, relative to the root. |
| `layout.hub` | string | — | Where the hub pages live. |
| `layout.review` | string | — | Where review cases are filed. |
| `layout.inbox` | string | — | Where files wait to be converted; an absolute path is refused. |
| `wiki.types` | array of strings | — | Page types this area declares beyond the known ones. |
| `wiki.untouched_days` | integer ≥ 1 | `180` | After how many days a page counts as untouched. |
| `index.include` | array of strings | — | Globs of the files the index reads. |
| `index.exclude` | array of strings | — | Globs the index skips. |
| `index.unsearched` | array of strings | — | Globs that are registered but never given to qmd. |
| `maintenance.on_merge` | boolean | `false` | Record merges for reconciliation. |
| `maintenance.branch` | string | `"main"` | The branch whose merges count. |
| `model.enabled` | boolean | — | `false` switches the local model off for this area. |
| `model.roles` | table of booleans | — | Which of `describe`, `place` and `propose` the model takes here; an unknown role is an error. |

`[model]` in an area can only narrow the machine-wide settings (see
[below](#machine-wide-settings-configtoml-in-the-state-directory)): `enabled`
switches the model off, never on, and `roles` keeps only the roles both
files switch on.

---

### `[privacy]` (Data Protection & Boundaries)
`[privacy]` decides what loomux's own channels hand out: `loomux brain` search and read, and the MCP tools. The `loomux graph` commands on the command line are the exception: they take no channel and filter no `never` path — except `loomux graph grep --channel cloud`, which reads that declaration; without the flag `graph grep` prints lines of such a file and `graph ask --source` its text. `[privacy]` does not stop an agent from reading a file with its host's own tools. A `never` path read with the host's `Read` tool, or with `cat` in a shell, reaches the agent and so its model: the guard judges what an agent writes and runs, not what it reads, `never` is no rule of it, and `Read` is not among the tools `loomux init` hooks. To keep a file from an agent's model, do not leave it where the agent can read it.

```toml
[privacy]
mode = "manual_cloud"
never = [
  "**/.env*",
  "**/credentials.json",
  "**/*.pem",
  "**/*.key"
]
```

| Field | Type | Description |
|---|---|---|
| `mode` | string | `"local_only"`, `"manual_cloud"` (default) or `"automatic_cloud"`; any other value is refused. A `local_only` area does not exist on the cloud channel, and nesting does not lift that: a path inside its wiki or source tree stays hidden there even when another area's tree holds it. |
| `never` | array of strings | Glob patterns of paths that none of loomux's channels, local or cloud, hands out. The `loomux graph` commands take no channel and filter none; `graph grep --channel cloud` reads the declaration and hides those paths. |

loomux itself syncs nothing to a cloud and has no telemetry. What an agent reads, through a channel, with `loomux graph` or with its host's tools, goes to its host's model; `mode` and `never` bound only what a channel hands out.

---

### `[agent]` (Models for Flow Roles)

Binds the roles a [flow](flows.md#3-roles-and-models) names to models. A flow
never names a model itself, so a bundled flow loads in every project; the
project decides who answers each role. Every `loomux flow` command that
loads a flow reads the table first.

```toml
[agent]
default     = "sonnet"     # the model of every role without a binding
mcp_servers = ["loomux"]   # what the mcp tool profile may use

[agent.models.sonnet]
provider = "claude"
model    = "sonnet"

[agent.models.gemini]
provider = "agy"           # no model: the provider CLI's own default

[agent.roles]
reviewer = "gemini"
writer   = "sonnet"
```

| Key | Type | Meaning |
|---|---|---|
| `[agent] default` | string | The model name every role without a binding runs on, and an agent node without a role. Must be a name under `[agent.models]`. |
| `[agent] mcp_servers` | array of strings | The servers a node with the tool profile `mcp` may use, one `mcp__<server>` each; every entry a non-empty string. Default `[]`. |
| `[agent] timeout` | string | How long one CLI run of an agent node may take, a duration such as `"30m"`; `"0"` switches it off. Default `"30m"`. |
| `[agent.models.<name>] provider` | string, **required** | Who answers for this model name: `claude`, `agy` or `qoder`. |
| `[agent.models.<name>] model` | string | The provider's model. Absent, the provider's CLI picks its own default; present, it may not be empty. |
| `[agent.models.<name>] agent` | string | The provider's own agent, passed to its CLI. A node's `agent` overrides it. Non-empty when present. |
| `[agent.models.<name>] effort` | string | The effort level. A node's `effort` overrides it. Non-empty when present. |
| `[agent.models.<name>] base_url` | string | Only with `provider = "claude"`: set as `ANTHROPIC_BASE_URL` in the child's environment, e.g. for Strata. Non-empty when present. |
| `[agent.roles] <role>` | string | The model name the role runs on. Must be a name under `[agent.models]`. |

- **Names** of models and roles follow `[A-Za-z_][A-Za-z0-9_]*`.
- **Every finding at once.** An unknown key under `[agent]` or
  `[agent.models.<name>]` is refused with the known ones, and so is a default
  or a binding that names no model: `[agent.roles] reviewer names "gemini",
  which is not under [agent.models]; known: none`. A flow therefore never
  learns at its first paid node that a role runs nowhere. Other findings:
  `[agent.models.x] provider "foo" is unknown; known: agy, claude, qoder`,
  `[agent.models.x] base_url only works with provider claude`, and
  `[agent] timeout "soon" is not a duration such as "30m", or "0" to switch it
  off`.
- **Resolution** of a node's model — node role, flow role, binding,
  `[agent] default`, the claude CLI's own default — is in
  [Flows](flows.md#3-roles-and-models); `loomux flow show <flow>` prints it
  per node.
- **With `loomux config`** the named keys are `agent.roles.<role>`,
  `agent.models.<name>.provider` and `agent.models.<name>.model`; `config
  list` shows one row per name the file holds, and `agent.roles.*` (or
  `agent.models.*.provider`, `…model`) as an unset row while it holds none. The
  model comes first: `loomux config set agent.roles.reviewer gemini` succeeds
  only once `agent.models.gemini.provider` is set, because the reader refuses
  a binding to an unknown model (exit `1`, the file unchanged). An agent
  proposes a binding with `loomux config set agent.roles.reviewer gemini
  --propose`.

**`[agent]` is not `[model]`.** `[model]` is the brain's local Ollama model,
set in the machine-wide `config.toml` (an area only switches it off or narrows
it), with its own roles `describe`, `place` and `propose` (see
[`loomux config --global`](cli-reference.md#10-configuration-loomux-config)).
`[agent]` binds the roles of a flow to the models of a provider's CLI.

---

### `[flow]` (Which Flow Runs)

```toml
[flow]
default   = "example"      # what `loomux flow run` starts without a name
overrides = ["example"]    # bundled flows a project flow of the same name may hide or overlay
```

| Key | Type | Meaning |
|---|---|---|
| `default` | string | The flow `loomux flow run` starts without a name; a flow name (`[a-z][a-z0-9-]*`). Unset, `run` without a name refuses and names the flows it knows. |
| `overrides` | array of strings | The bundled flows that `.loomux/flows/<name>/` may hide (a `flow.toml` of its own) or overlay (single `instructions/` and `questions/` files); each a flow name, none twice. Default `[]`. |

- **An unknown key** is refused with the known ones.
- **Whether a name is a flow** is not asked here: this reader reads no flows.
  A `default` that names no flow fails `loomux flow list` and a `loomux flow
  run` without a name; `list` warns about a name in `overrides` the catalog
  does not ship.
- **Only a human grants an override.** Without `overrides`, a project folder
  named like a bundled flow is ignored with a warning and the bundled flow
  runs; the guard refuses an agent every write into the folder of a bundled
  flow or of a name in `overrides`, within the limits listed in
  [Hooks](hooks.md#7-the-decision-path-of-pre-tool-use) (see
  [Flows](flows.md#6-gates-are-a-humans)). An agent proposes one with
  `loomux config set flow.overrides example --propose`.

---

## 3. Complete Annotated Example (`config.toml`)

```toml
# ==============================================================================
# Loomux Project Configuration: .loomux/config.toml
# ==============================================================================

[project]
name = "loomux"
version = "1.0.0"
agents = ["claude", "antigravity", "cursor"]

# --- Path Protection Rules (Exit Code 2 on Violation) -------------------------
[policy.paths]
rules = [
  { match = [".env*", "*.pem", "*.key", "id_rsa*"], reason = "Secrets must not be written by agents" },
  { match = [".loomux/config.toml"], reason = "Guard policy is human-managed and write-protected" },
  { match = [".loomux/no-verify"], reason = "Verification controls cannot be bypassed by agents" },
  { match = ["go.sum", "package-lock.json", "uv.lock"], reason = "Lock files are written by package tools, not by hand" }
]

# --- Command Execution Rules (Exit Code 2 on Violation) ----------------------
[policy.commands]
rules = [
  { regex = '(^|\s)git\s+push(\s|$)', reason = "Whether commits reach the remote is a human decision" },
  { regex = '(^|\s)rm\s+-rf\s+/', reason = "Root filesystem removal is prohibited" }
]

# --- Guard Mode: default, or strict against an agent that means to get round it
# [guard]
# mode = "default"
# graph_hint = true   # point a session's first grep over code at the code graph, once

# --- Check Chain: loomux check and post-edit; everything else is preset ------
[verify.go.lint]
commands = ["{loomux} check gofmt cmd internal", "go vet ./..."]

[verify.go.test]
measuring = "go test ./... -count=1 -covermode=set -coverpkg=example.com/project/... -coverprofile={coverprofile}"

[verify.go.coverage]
measure = "go test ./... -count=1 -covermode=set -coverpkg=example.com/project/... -coverprofile={coverprofile}"

# --- Modules: a missing key is on; the guard always runs ---------------------
[modules]
graph = false

# --- Worktree Isolation Mirrors ----------------------------------------------
[worktree]
mirror = [
  "node_modules",
  ".cache",
  "bin"
]

# --- Privacy Boundaries ------------------------------------------------------
[privacy]
mode = "manual_cloud"
never = [".env*", "*.key", "credentials.json"]

# --- Flows: the models of their roles, and which flow runs ------------------
[agent]
default = "sonnet"

[agent.models.sonnet]
provider = "claude"
model = "sonnet"

[agent.roles]
reviewer = "sonnet"

[flow]
default = "example"
```

---

## 4. Where Things Live

| | Location |
|---|---|
| State directory | on Windows `%LOCALAPPDATA%\loomux`, else `~\AppData\Local\loomux`; elsewhere `$XDG_STATE_HOME/loomux`, else `~/.local/state/loomux` |
| Area registry (`[[area]]` entries: `scope` and `path` required, `wiki` optional, and the booleans `readonly`, `signpost`, `shared`, `workspace`, `llm_config`; see [First-time setup](getting-started.md#5-registering-an-area-by-hand)) | `<state directory>\registry.toml` |
| Machine-wide settings (local model) | `<state directory>\config.toml` |
| Single files the write barrier keeps open | `<state directory>\open.toml` |
| Manifest of a writable area | `<area path>\.loomux\config.toml` |
| Manifest of a read-only area, as the write barrier reads it | `<state directory>\areas\<scope>\.loomux\config.toml` |
| Artefacts of a read-only area (`index.md`, `graph.json`, `_identities.tsv`) and its manifest, as `loomux brain` reads them | `<state directory>\areas\<scope>\` |
| Artefacts of a writable area | its `path` |
| Last reconcile stamp | `<state directory>\maintenance\last-run.txt` |
| The armed lanes (versioned; written by the pre-commit gate and by `loomux gate`) | `<project>\.loomux\armed.toml` |
| Session state of the hooks (`base`, `blocks`, `green`, `seen`) | `<project>\.loomux\state\hooks\<session_id>.json` |
| Snapshots and findings of subagents | `<project>\.loomux\state\hooks\<session_id>\agents\<agent_id>.json` |
| The marker that switches the stop gate off | `<project>\.loomux\no-verify` |
| A project's own flows and overlays | `<project>\.loomux\flows\<name>\` |
| Flow runs: journal and marker | `<project>\.loomux\state\runs\<id>.jsonl`, `<id>.flow` |
| Graph of an area (`wiring.json`) | `<project>\.loomux\state\graph\wiring.json` |
| Freshness record and ask sidecar of a graph | `<project>\.loomux\state\graph\cache\fingerprint.json`, `ask-index.json` |
| Search corpus record of `graph grep` | `<project>\.loomux\state\graph\cache\corpus.json` |
| Binary mirrors of the two records, taken only while the size and mtime of the JSON still match | `<project>\.loomux\state\graph\cache\corpus.json.bin`, `fingerprint.json.bin` |
| Trigram index of `graph grep` | `<project>\.loomux\state\graph\cache\trigram.idx` |
| Symbol spans of `graph grep` per file, bound to the corpus digest | `<project>\.loomux\state\graph\cache\grepspans.idx` |

`LOOMUX_STATE_DIR` overrides the state directory; there is no command-line
flag for it.

### Machine-wide settings: `config.toml` in the state directory

`<state directory>\config.toml` holds the local model's settings for every
project on the machine. A human writes it.

```toml
[model]
enabled = true
roles = { describe = true, place = true, propose = false }
```

| Key | Type | Default | Description |
|---|---|---|---|
| `model.enabled` | boolean | `false` | Let the local model be asked at all; an area can only switch it off. |
| `model.endpoint` | string | `"http://127.0.0.1:11434"` | Where Ollama listens; it must stay on the loopback. |
| `model.name` | string | `"hf.co/unsloth/gemma-4-E4B-it-qat-GGUF:UD-Q4_K_XL"` | The Ollama model that is asked. |
| `model.roles` | table of booleans | `{ describe = true, place = true, propose = true }` | Which roles the model takes; once set, an unnamed role is off. |
| `model.temperature` | float | `0.0` | The sampling temperature, between 0 and 2. |

The endpoint must stay on the loopback (`127.0.0.1`, `localhost`, `::1`); no
proxy is taken from the environment and no redirect is followed.

An area's `[model]` may only narrow `enabled` and `roles`.

#### Rules for every project: `[policy]`

The same file takes the two rule lists of a project's `[policy.paths]` and
`[policy.commands]`, in the same form:

```toml
[[policy.paths.rules]]
match  = ["secrets/**"]
reason = "Secrets are written by a human"

[[policy.commands.rules]]
regex  = '(^|\s)pip\s+install'
reason = "uv, never pip"
```

They apply on top of the built-in rules and of the project's own, in every
project on the machine, and no project can lift one: the guard reads the
global rules first, then the project's. They bind where the hook runs, that is
in a project that ran `loomux init` and for an agent of a host that calls it;
a shell outside it is not held. They refuse writing, not reading. The checks
are those of the project's rules: a malformed glob, a missing `reason` or a
regex that does not compile is an error naming this file, and the guard
refuses every tool call until it is fixed (a graph search still runs). A
`[guard]` table is the project's setting and is an error here. Like every
rule list, these are edited by hand or in the rules form of the web
interface, and the file is a human's to write.

`<scope>` is the scope flattened into one directory name: every run of
characters other than `A-Z a-z 0-9 _ . -` becomes one `-`, and dashes at both
ends come off, so `project/loomux` becomes `project-loomux`.

**The knowledge is in none of these places.** It lies wherever an area's
`path` and `wiki` point — a repository, or an ordinary Obsidian vault under
git. loomux keeps no copy of it.

---

## 5. The Write Barrier and the Agents' Memory

The write barrier (`loomux hook pre-tool-use`) lets tools write where the
registry declares an area: in its wiki unless it is read-only, and in its
`path` when it has `workspace = true`. It decides only about the host's writing
tools, a shell line or the file tool of an MCP server not being checked against
it, and within the limits listed in
[Hooks](hooks.md#7-the-decision-path-of-pre-tool-use). A workspace (`workspace = true`) without
`wiki` opens only its `path`; `loomux init --brain=none` registers a project so. The index skips
such an area as long as the project declares no `[area]`; with one, every
`**/*.md` under `path` becomes its collection. Without `[area]` the brain
readers (`brain status`, `catalog`, `search`, `read`, `neighbors` and their MCP
tools) leave such a workspace out silently, as if it were not registered. A linked git worktree of an area registered with
`workspace = true` belongs to it and needs no entry of its own: it is the same
repository checked out a second time, and the barrier recognises it from git's
own worktree files. Beyond that, three places are always open, for every
user and without a registry entry:

| Where | Open below |
|---|---|
| Claude Code memory | `$CLAUDE_CONFIG_DIR/projects/<project>/memory/`, else `~/.claude/projects/<project>/memory/` |
| Claude Code session scratchpad | `<temp>/claude/<project>/<session>/scratchpad/`, and on Linux also `<temp>/claude-<uid>/<project>/<session>/scratchpad/` for the user running the guard, never another user's folder; a base that is a link, or a folder of another user, is none (the temp directory is writable by everyone) |
| Antigravity memory | `~/.gemini/{antigravity,antigravity-cli,antigravity-ide}/knowledge/` and `…/brain/<conversation-id>/` |

- A call that writes only there passes even when the registry cannot be read.
- `.loomux/config.toml` stays locked there too; the manifest is decided before
  anything else.
- Every path is resolved before it is compared, so a symbolic link or junction
  from memory into a closed tree is judged at its target. In a call that also writes elsewhere, a
  memory target inside a read-only zone is still refused.
- The rest of `~/.claude` and `~/.gemini` stays shut, `antigravity-backup`
  included: `settings.json`, hooks and plugins steer the agent itself, and an
  agent that rewrites them switches off its own barriers.
- Claude Code loads `MEMORY.md` into later sessions of the same project, so
  what an agent writes there acts like an instruction to future sessions;
  whether Antigravity loads `knowledge/` the same way has not been measured.
  That was accepted knowingly with the decision of 2026-09-13.

### Single files: `open.toml`

A file a user's own conventions put outside every tree — a global `CLAUDE.md`
that has agents keep `~/.claude/AGENT_LEARNINGS.md`, say — is opened in
`<state directory>\open.toml`, which a human writes:

```toml
files = ["C:/Users/me/.claude/AGENT_LEARNINGS.md"]
```

- Each listed file is open on the terms memory is, above: also when the
  registry cannot be read, never for the manifest.
- Only single files open. An entry must be an absolute path, may not name a
  directory and may not lie in the state directory, where `registry.toml` and
  `open.toml` keep the barrier's own limits. There are no globs.
- `files` is the only key. The file is read whole or not at all: one entry the
  barrier cannot use, an unknown key or invalid TOML, and nothing in it opens.
  Every refusal then ends with `open.toml is ignored:` and the reason.
- A file of its own rather than a table in `registry.toml`, because
  `loomux area add` rewrites the registry from its `[[area]]` entries and
  would drop the table.
- The barrier refuses the host's file tools a write to it, within the limits
  listed in [Hooks](hooks.md#7-the-decision-path-of-pre-tool-use): the state
  directory lies outside every tree the barrier opens, unless a registered tree
  encloses it. The barrier decides only about writing tools, so a shell line or
  the file tool of an MCP server is not checked against it.
- What an agent writes into such a file acts like an instruction wherever it
  is loaded; for `AGENT_LEARNINGS.md` behind a global `CLAUDE.md` that is every
  session in every project. The list is the user's to decide.

A refusal that reads `lies outside every writable tree` lists where writing is
allowed: the permitted trees, then the session scratchpad, the files
`open.toml` opens and the memory trees, wherever they can be named. When
there is no registry at all, the refusal says that it cannot read it and ends
with `register this checkout with "loomux area add"`.

← [First-time setup](getting-started.md) · [Overview](README.md)
