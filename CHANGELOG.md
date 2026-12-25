# Changelog

All notable changes to loomux are listed here, newest first. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions
follow [Semantic Versioning](https://semver.org/).

Entries marked `-beta` belong to the pre-release count before 1.0.0; their
tags were deleted when 1.0.0 was released, the pull requests they link stay.

## [1.33.1] - 2026-12-25

<https://github.com/xidus90/loomux/pull/242>

### Security
- Reading commands and session hooks no longer start programs that a repository names in its own git settings: file system monitors, content filters, hooks, diff and signature programs, and the fetch of missing objects. The stop hook still runs the repository's content filters, and the subagent hooks still follow its connection settings for `git ls-remote`.

### Changed
- `graph blast`, `check blast-audit` and `wiki-gate` leave content filters off that only the repository defines, and say so. A file such a filter covers can show as changed until `git status` has run once or the filter is defined in `~/.gitconfig`.
- These commands stop with an error when a repository brings settings that cannot be switched off: its own `lfs.extension.*`, filter names that are not UTF-8, too many filters, or a submodule that leads back to its parent.
- In a partial clone, `graph blast` no longer fetches missing objects by itself and names the command that does.

## [1.33.0] - 2026-12-24

<https://github.com/xidus90/loomux/pull/241>

### Added
- Godot 4.6 and 4.8 are verified combinations: the code graph, gdlint, and gdUnit4 with NanoCoverage on both, GUT and Rust GDExtensions also on 4.8.

### Removed
- Godot 4.5 is no longer supported; v1.32.2 is the last release that supports it.

## [1.32.2] - 2026-12-24

<https://github.com/xidus90/loomux/pull/240>

### Fixed
- `loomux godot rescan` no longer fails after a complete import of a project with a GDExtension, where the editor of Godot 4.5 to 4.8 crashed while quitting. An import takes about three seconds longer.

## [1.32.1] - 2026-12-24

<https://github.com/xidus90/loomux/pull/238>

### Fixed
- `loomux godot rescan` says how a failing engine ended (exit status or signal), not only what it printed.

## [1.32.0] - 2026-12-24

<https://github.com/xidus90/loomux/pull/237>

### Added
- DeepSeek Harness sessions run hooks for `SessionEnd`, `PostToolUseFailure`, `PreCompact`, `PostCompact`, `CwdChanged`, `TeammateIdle`, `InstructionsLoaded`, `FileChanged` and `DirectoryAdded`.
- `loomux hook file-changed` leaves a line on stderr when the identity register, the no-verify marker or the state directory changed outside the tools that judge it, and the dsh hook file runs it for the register and the marker.

### Fixed
- DeepSeek Harness loads a session again after a hook gave it context or steered it; until now such a session was reported as corrupt.

## [1.31.0] - 2026-12-24

<https://github.com/xidus90/loomux/pull/236>

### Added
- Code graph for Vue and Svelte components: imports in both directions with JavaScript and TypeScript, component tags, event handlers, and classes to style rules.
- Code graph for shell scripts (`.sh`, `.bash`): functions, sourced and run scripts, and calls across them.
- Code graph for SQL (`.sql`): tables, views, routines, triggers, indexes and types, with foreign keys, queries and calls.
- Layer rules (`check rules`) for Vue, Svelte, shell and SQL.
- Vue and Svelte checks: eslint or biome, vue-tsc or svelte-check, vitest or Jest, and coverage.
- A bats test lane for shell, and `[verify.sql.tools]` to pin sqlfluff.
- Compatibility entries for Vue 3.5 and Svelte 5 on Node 22, 24 and 26, Bash 5.3 on Linux, and sqlfluff 4.6.
- Path aliases of a `tsconfig.app.json` beside a `tsconfig.json` that has none.
### Changed
- The shell lint lane runs shellcheck over every script of the area, not only the edited file, so findings in untouched scripts now show; without shellcheck the lane of a check is unavailable, not red.
- sqlfluff runs through `uvx` and only where a configuration names a dialect; a sqlfluff on the PATH is no longer used, and without uv the lane is unavailable.
- Where Vue or Svelte shares an area with TypeScript, eslint, the test runner and coverage run once, under the Vue or Svelte stack (under `typescript` where its own table configures the lane), and vue-tsc or svelte-check replaces tsc once it is installed. With a `.loomux/armed.toml`, the renamed lanes are in probation and only warn until the next green commit arms them.
- A Vue or Svelte project is detected by its `package.json`, no longer by the directory of a single component.

## [1.30.4] - 2026-12-23

<https://github.com/xidus90/loomux/pull/235>

### Fixed
- `check linecov` no longer fails when a directory below the root disappears while it reads the tree, for example because another build or test runs at the same time.

## [1.30.3] - 2026-12-23

<https://github.com/xidus90/loomux/pull/214>

### Changed
- Updated golang.org/x/sys, golang.org/x/term and golang.org/x/text to their latest releases.

## [1.30.2] - 2026-12-22

<https://github.com/xidus90/loomux/pull/206>

### Changed
- Update indirect Go dependencies (`golang-jwt/jwt` v5.4.0, `x/mod` v0.43.0, `x/tools` v0.53.0) to their latest releases.

## [1.30.1] - 2026-12-18

<https://github.com/xidus90/loomux/pull/205>

### Changed
- Update the MCP Go SDK to v1.9.0.

## [1.30.0] - 2026-12-17

<https://github.com/xidus90/loomux/pull/182>

### Added
- Native loomux hooks for DeepSeek Harness sessions: the write barrier, post-edit checks and the stop gate steer the agent through the harness's own seams, with a per-session hook file and audit records in the session log.
- The dsh host entry of the project installer writes `.loomux/dsh/hooks.json` with the project's hook commands.
- `dsh-loomux-hooks`, an npm package that resolves hook definitions along configPath, `.loomux/dsh/hooks.json` and `.claude/settings.json`, maps hook exits and JSON onto harness decisions, and guards the dsh host's lower-case tool names.

## [1.29.4] - 2026-11-19

<https://github.com/xidus90/loomux/pull/181>

### Fixed
- On Windows, brain and graph requests no longer flash console windows for every qmd or git call the background service makes.

## [1.29.3] - 2026-11-18

<https://github.com/xidus90/loomux/pull/180>

### Fixed
- GDScript engine callbacks such as `_ready` are now reached through `T.new()` and through scenes that attach the script, so blast-audit no longer reports them as untested when a changed test instantiates the class.

## [1.29.2] - 2026-11-18

<https://github.com/xidus90/loomux/pull/179>

### Fixed
- GDScript calls on receivers of a statically known class now resolve to that class's method, so blast-audit no longer reports tested GDScript changes as untested.

## [1.29.1] - 2026-11-17

<https://github.com/xidus90/loomux/pull/178>

### Fixed
- `graph build` leaves out files that `.gitignore` excludes, as `graph grep` does.
- `graph build` parses Godot resource files whose keys contain `.` or `-`, such as `project.godot`.
- `graph build` parses GDScript with comment-only lines indented apart from the code and with `else: if` on one line.

## [1.29.0] - 2026-11-16

<https://github.com/xidus90/loomux/pull/165>

### Added
- Rust in the code graph (`.rs`), with Cargo workspaces, module and `use` resolution, trait relations and test marking.
- godot-rust bridge: GDScript `extends`, `X.new()`, scene node types and `[connection]`s reach Rust classes, `#[func]` and `#[signal]`.
- `rust` check stack: `cargo clippy`, `cargo fmt --check`, `cargo check`, `cargo test` and `cargo-llvm-cov`, with coverage exclusions by `LCOV_EXCL_START: <reason>` blocks.
- The Godot suite and the rescan build a godot-rust GDExtension's debug or editor library with cargo before Godot loads it.
- Compatibility entries for Rust 1.100 (Cargo workspace, editions 2021 and 2024, godot-rust) and a gdUnit4 run against a Rust extension on Godot 4.7; the scout reports new Rust releases and `godot` crate versions.

## [1.28.0] - 2026-11-15

<https://github.com/xidus90/loomux/pull/166>

### Added
- `loomux ui`: a graph page per project shows the code graph and the wiki together, with edges from wiki pages to the code they name, search, filters and drill-down by double-click.
- `loomux reindex`: `graph.json` lists in `code_refs` the code paths each document names in backticks or Markdown links, when the path exists in the repository.
- The binary embeds force-graph 1.52.0 for the graph page; its licenses and those of its bundled packages are in the notices.

## [1.27.1] - 2026-11-15

<https://github.com/xidus90/loomux/pull/164>

### Fixed
- `loomux ui`: the plan step of "Add project" no longer reports a file it could not read as a mistake in the form.
- `loomux ui`: the report of "Add project" now says when host entries and git hooks were left out because no loomux binary stands where they call it.

## [1.27.0] - 2026-11-14

<https://github.com/xidus90/loomux/pull/163>

### Added
- `loomux ui` (with `--no-browser`, `stop`): a local web interface for settings, rules, agent proposals, project setup and a dashboard, behind a one-time login on the loopback.
- Machine-wide `policy.paths.rules` and `policy.commands.rules` in the global configuration, applied in every project.
- The guard reads more shell writes: archivers and compressors, links (`ln`, `mklink`, `fsutil hardlink`, `subst`, `New-PSDrive`), `git -C`/`--work-tree`/`--output`/`config --file`, PowerShell export cmdlets and downloads, and Bash `$'...'` quoting.
### Security
- Agents can no longer write, remove or replace the machine-wide configuration, the UI settings or the UI's state file, through the file tools or the shell.

## [1.26.2] - 2026-11-14

<https://github.com/xidus90/loomux/pull/162>

### Fixed
- `[grep] max_filesize` in the configuration is read: `graph build` and `graph grep` take the project's limit when no flag is given, instead of always the 64 MiB default.

## [1.26.1] - 2026-11-13

<https://github.com/xidus90/loomux/pull/161>

### Changed
- `loomux dev compat matrix` prints one job matrix per stack, `{"go":{"include":[…]},…}`, instead of a single one.

## [1.26.0] - 2026-11-12

<https://github.com/xidus90/loomux/pull/158>

### Added
- The MCP graph tools default their scope to the project the session runs in, or to the only visible area, so `scope` may be left out.

## [1.25.0] - 2026-11-12

<https://github.com/xidus90/loomux/pull/156>

### Added
- The guard points a session's first grep over code at `loomux graph callers` once; `[guard] graph_hint = false` switches it off.
- `graph callers` and `graph_trace_calls` name the other symbols of the same name.

## [1.24.2] - 2026-11-12

<https://github.com/xidus90/loomux/pull/157>

### Fixed
- MCP graph and brain tools and `loomux brain` accept a scope's short name, such as `loomux` for `project/loomux`, when it names exactly one visible scope.

## [1.24.1] - 2026-11-12

<https://github.com/xidus90/loomux/pull/155>

### Fixed
- `graph callers` and `graph_trace_calls` prefer a symbol in the query's exact case and outside test files, so `Build` no longer resolves to a test helper `build`.

## [1.24.0] - 2026-11-11

<https://github.com/xidus90/loomux/pull/154>

### Added
- The Go code graph records functions used as values as `references` edges and resolves calls on a call's result, so `graph callers`, `graph blast` and their MCP tools find callers wired through struct fields, variables and constructors.
### Fixed
- The Go code graph no longer guesses a call through a local function variable onto a same-named function of another package.
- `graph callers` quotes the call site its edge stands on, not the first line naming the callee, which could be a comment.

## [1.23.2] - 2026-11-11

<https://github.com/xidus90/loomux/pull/152>

### Changed
- The bundled golang.org/x modules are updated (x/sys v0.50.0, x/term v0.48.0, x/text v0.44.0).

## [1.23.1] - 2026-11-11

<https://github.com/xidus90/loomux/pull/151>

### Security
- Builds use Go 1.27.4, which fixes a crash of the net/http HTTP/1 server in the standard library.

## [1.23.0] - 2026-11-11

<https://github.com/xidus90/loomux/pull/150>

### Added
- `loomux graph grep --trust-index` answers from the index without checking the tree for drift.
- `loomux graph grep` answers small content drift from an overlay instead of rebuilding the graph.
- `loomux serve` rebuilds drifted graphs of registered areas in the background.
- The DSH grep plugin trusts the index when `trustIndex` is configured.

### Changed
- `loomux graph grep` starts several times faster: the walk runs in parallel, the records and symbol spans are read from mapped binary files, candidates are scanned in parallel, and the tracked paths come from the git index instead of a git process.

### Fixed
- A rebuild during `graph grep` keeps the record's file size limit.
- The trigram index is written before the record, and a mismatched pair is rebuilt.
- `loomux graph build` takes the rebuild lock, so it no longer races a grep that rebuilds the same graph.

## [1.22.0] - 2026-11-10

<https://github.com/xidus90/loomux/pull/149>

### Added
- The code graph resolves Godot class, method and signal names across languages within the same Godot project; GDScript hands over the `extends`, `.new()` and scene-connection targets it cannot bind, ready for C# and C++ scripts.
### Changed
- The bundled tree-sitter runtime is gotreesitter v0.57.0; every code graph is rebuilt once.

## [1.21.0] - 2026-11-10

<https://github.com/xidus90/loomux/pull/148>

### Added
- Graph caller and blast-radius reports mark hits reached only through guessed (inferred) call edges with `inferred`, in text, JSON, MCP and the post-edit hint.

## [1.20.0] - 2026-11-10

<https://github.com/xidus90/loomux/pull/137>

### Added

- `dsh-loomux`, a DeepSeek Harness plugin that serves the `grep` tool from `loomux graph grep`: one search corpus, the trigram index when a literal allows it, no fallback to another search tool, and a failure that never becomes an empty list.
- A release workflow that publishes `dsh-loomux` to npm on a `dsh-loomux-v<version>` tag, after the package's own tests, with provenance.

## [1.19.0] - 2026-11-10

<https://github.com/xidus90/loomux/pull/140>

### Added
- The compatibility scout probes pre-releases of Go, Python and Godot and files an issue for each, closing it once a newer pre-release or the stable release supersedes it.
- The compatibility scout files an issue when a listed runtime version reaches its end of support.
- `loomux dev compat scout --resolved <title> --findings <file>` also reports a pre-release issue as resolved when the current findings supersede it.
- `loomux dev compat run --describe` prints the version to install in the installer's spelling.
- Syntax entries for Go 1.26 and 1.27 in the compatibility list.

## [1.18.1] - 2026-11-08

<https://github.com/xidus90/loomux/pull/138>

### Fixed
- Go lanes no longer fail in a sandbox that refuses `%TEMP%`: they use `~/.loomux/tmp` and `~/.loomux/go-cache` unless `GOTMPDIR` or `GOCACHE` is set, and report `unready` with the path to grant when that folder is not writable.
- A checkout with the installer's `post-merge` hook no longer blocks every commit at the pre-commit gate.

## [1.18.0] - 2026-11-06

<https://github.com/xidus90/loomux/pull/136>

### Added
- `graph grep` searches every text file that git does not ignore, through a trigram index that `graph build` writes.
- `--channel cloud`, `--glob`, `--max-filesize` and `--no-max-filesize` for `graph grep`; `--max-filesize` and `--no-max-filesize` for `graph build`.
- `grep.max_filesize` in the configuration, default 64 MiB.

### Changed
- `graph grep` answers carry the index state and counters: `index`, `files_in_scope`, `candidates`, `ignored`, `skipped_binary` and `skipped_size`.

## [1.17.3] - 2026-11-06

<https://github.com/xidus90/loomux/pull/134>

### Changed
- The verified Python 3.15 combinations use pytest 9.2 and coverage 7.17.
- The bundled tree-sitter runtime is gotreesitter v0.56.0; every code graph is rebuilt once.

## [1.17.2] - 2026-11-06

<https://github.com/xidus90/loomux/pull/135>

### Security
- Two integer conversions are guarded in a form code scanning recognises; behaviour is unchanged.

## [1.17.1] - 2026-11-06

<https://github.com/xidus90/loomux/pull/133>

### Security
- Builds use Go 1.27.3, which fixes vulnerabilities in net/http (HTTP/2), crypto/tls, crypto/x509, net/textproto and os of the standard library.
### Fixed
- The write guard refuses a brace range whose ends lie so far apart that it used to unfold to no path at all, which left the command unchecked.
- A flow input given as a JSON number too large for an int is refused instead of wrapping around.

## [1.17.0] - 2026-10-26

<https://github.com/xidus90/loomux/pull/128>

### Added
- Agent nodes run through the `claude`, `agy` and `qoder` CLIs.
- `agent`, `effort` and `base_url` keys for `[agent.models.<name>]`, and `agent` on agent nodes.
- `[agent] timeout` bounds each agent node, 30 minutes by default.
- `loomux flow run` and `resume` warn before the run when a provider cannot enforce a node's tool profile.
### Changed
- `[agent.models.<name>] provider` accepts only `claude`, `agy` and `qoder`.

## [1.16.1] - 2026-10-24

<https://github.com/xidus90/loomux/pull/127>

### Security
- Under Antigravity 1.4 the write barrier now refuses `write_file` and `edit_file` calls outside every writable tree; rerun `loomux init --host antigravity` to add them to `.agents/hooks.json`.

## [1.16.0] - 2026-10-24

<https://github.com/xidus90/loomux/pull/126>

### Changed
- Agents may run `loomux wiki repin`; the hint of `lint/wiki-sources` tells them to check and fix the citing pages first.

## [1.15.0] - 2026-10-21

<https://github.com/xidus90/loomux/pull/125>

### Added
- A pull request that changes the code checking a combination (the gdUnit4 or GUT suites, the preset and framework tables, the compat scripts) now runs the compatibility entries it affects, set by `[[watch]]` rules in the compatibility list.

## [1.14.0] - 2026-10-20

<https://github.com/xidus90/loomux/pull/124>

### Added
- `loomux dev compat matrix|run|scout` and the compat workflows: every supported combination of Godot, Python and Go with its frameworks runs for real on Linux and Windows before a major release and when the list changes; a weekly job reports new upstream versions as issues.
### Fixed
- The gdscript lint lane works with gdtoolkit 3 again; it died on a missing `pkg_resources` since setuptools 81, and on a missing `sre_parse` under Python 3.15.
- A gdUnit4 run no longer fails the project's `gdformat --check` with loomux's own glue scripts.
- The GUT lane runs on Godot 3's headless and server builds; it passed them `--no-window`, which GUT refused.
- gdUnit4 suites run on Linux: the report no longer lands inside the project, and a NanoCoverage extension that fails to load ends the run with a message instead of a timeout.

## [1.13.0] - 2026-10-19

<https://github.com/xidus90/loomux/pull/123>

### Added
- `loomux check gut-suite` and a GUT test lane for Godot 3 (GUT 7) and Godot 4 (GUT 9).
### Fixed
- A Godot 3 project with a test or coverage lane is no longer unready for a class cache only Godot 4 writes, and `loomux godot rescan` writes Godot 3's class list instead of running Godot 4's import.

## [1.12.0] - 2026-10-19

<https://github.com/xidus90/loomux/pull/122>

### Added
- `[verify.<stack>].tools` pins the version of ruff, mypy, pytest, coverage (Python) or gdtoolkit (GDScript) that the presets run; unset, the newest runs as before.

## [1.11.1] - 2026-10-19

<https://github.com/xidus90/loomux/pull/120>

### Fixed
- Scenes and resources with a quoted property key (such as `"nodes/Animation 2/node"`) keep their external resources, nodes and signal connections in the code graph.
- On Windows, a rebuild lock released while another run waited for it no longer stays behind and blocks graph rebuilds.

## [1.11.0] - 2026-10-19

<https://github.com/xidus90/loomux/pull/119>

### Added
- The code graph reads GDScript of Godot 3 beside Godot 4: `.f()`, `setget`, `yield`, `funcref` and `connect("s", self, "m")` give the same edges as their Godot 4 forms.
- Signals and methods named by a string literal or passed as values (`connect`, `call_deferred`, `rpc`, `Callable`, `s.connect(m)`) are references or calls in the code graph.
- Scene `[connection]` sections reference their handler and signal, in Godot 3 and Godot 4 scene formats.
- `uid://` paths in scripts, scenes, autoloads and the main scene resolve through `.uid` files and the uids in scene and resource headers.
### Changed
- An autoload that is a scene binds the script at the scene's root instead of the scene file.
### Fixed
- Abstract GDScript functions (`@abstract func f()`) get a node in the code graph.

## [1.10.2] - 2026-10-18

<https://github.com/xidus90/loomux/pull/118>

### Fixed
- `loomux wiki repin` edits sources entries written as flow mappings instead of refusing the page with "no sources entry with doc_id".

## [1.10.1] - 2026-10-18

<https://github.com/xidus90/loomux/pull/117>

### Fixed
- With `llm_config` on, an agent working in a linked git worktree may edit that worktree's `.loomux/config.toml`; the guard no longer refuses it when the hook root is the main checkout.

## [1.10.0] - 2026-10-18

<https://github.com/xidus90/loomux/pull/116>

### Added
- A table of the frameworks loomux drives per stack, with a page in English and German that lists them, what each carries and where the claim comes from. A framework nobody has run against a real installation is marked as unproven, and the page says what is missing to prove it.

### Changed
- The `gdscript` test and coverage lanes recognise gdUnit4 and NanoCoverage by the assignment their `plugin.cfg` writes (`name="gdUnit4"`) instead of by the bare name. An addon whose file only mentions the name elsewhere is no longer mistaken for it; a file edited by hand into a spaced form is no longer found, and the lane names the pattern it looked for.

## [1.9.1] - 2026-10-17

<https://github.com/xidus90/loomux/pull/113>

### Security
- `check godot-suite` no longer writes, reads or deletes outside the project when restoring instrumented sources through a symlink or junction inside it.

## [1.9.0] - 2026-10-17

<https://github.com/xidus90/loomux/pull/107>

### Added
- `GODOT_BIN_DIR` names a directory of Godot engines. Where neither `GODOT_BIN` nor `[verify.gdscript] godot` names a binary, its engines are asked in name order and the first whose version fits the project's line is taken.

### Changed
- `{godot}` reads the line a project wants from `config_version` where `config/features` is absent, which is every Godot 3 project from 3.1 on. Such a project resolved to no version at all before, so its `test` and `coverage` lanes failed instead of running. A line named without a minor version compares only its major version; `config_version=5` without `config/features` keeps its error, since it spans 4.0 to 4.8.
- A binary of the wrong line that a human named is refused with a message naming `GODOT_BIN_DIR`, and a binary that could not be asked before the budget ended leaves its lane `budget` rather than reading as a mismatch.

## [1.8.4] - 2026-10-17

<https://github.com/xidus90/loomux/pull/111>

### Fixed
- `check rules --cached` reports a staged source still holding coverage instrumentation when its Godot project lies in a subdirectory of the repository.
- A red `rules` lane no longer blocks an edit; the post-edit hook reports it as `(warn only)` and the commit still blocks.

## [1.8.3] - 2026-10-17

<https://github.com/xidus90/loomux/pull/110>

### Fixed
- A lint lane no longer runs while a Godot suite under coverage has the sources instrumented: one lane with `lock = true` now locks every lane of its stack and area.

## [1.8.2] - 2026-10-17

<https://github.com/xidus90/loomux/pull/109>

### Fixed
- A coverage run that was killed by its timeout or by the turn-end budget left every source of the Godot project instrumented, and the lint lane then reported findings that were artefacts of the inserted lines. A leftover is now put back by the next run without starting an engine, and `check godot-suite --restore` does the same on its own, without `--godot`.
- A manifest left behind after someone restored the sources by hand could make a later run write the addon's backups over files that had been edited in the meantime. A source without the addon's marker is no longer overwritten.

## [1.8.1] - 2026-10-17

<https://github.com/xidus90/loomux/pull/108>

### Fixed
- The guard refuses a write to a file with more than one hard link, so `ln` or `mklink /H` onto a protected file no longer opens it to `Write`, `Edit` or a shell redirect.

## [1.8.0] - 2026-10-17

<https://github.com/xidus90/loomux/pull/106>

### Added
- `loomux config llm [on|off]` shows and turns a per-project switch that lets agents edit that project's `.loomux/config.toml` and run `loomux config set|unset … --yes` there.
- `loomux init` asks at the end whether the LLM may edit the project's config (default no).
- `loomux config list` shows when the switch is on, and every guard refusal in such a project names it.

## [1.7.0] - 2026-10-16

<https://github.com/xidus90/loomux/pull/104>

### Added
- `loomux check rules [--root <path>] [--cached]`: checks the layer map under `[rules.layers.*]` for edges a layer may not use, base classes outside its `bases`, sources outside every layer, missing test modules and leftover coverage instrumentation.
- The `[rules.layers.<name>]` table with `paths`, `may_use`, `bases`, `tests` and `checked`; `loomux config set rules.layers.<name>.may_use … --propose` proposes a change.
- A `rules` lane, part of the default `edit`, `precommit` and `stop` profiles, planned only in a project with `[rules]`.
### Changed
- The gdscript `lint` preset runs `gdformat --check` beside `gdlint`; exclude vendored code with `excluded_directories` in `.gdformatrc`.
- The code graph stores the line of each edge (schema 3); an existing graph is rebuilt once on the next refresh.

## [1.6.0] - 2026-10-16

<https://github.com/xidus90/loomux/pull/102>

### Added
- `loomux check godot-suite` runs gdUnit4 suites headless in parallel shards, optionally with Nano Coverage, and reports every failing test case by name.
- `loomux godot rescan` refreshes a Godot project's class cache and keeps `project.godot` as it was.
- The `gdscript` stack has `test` and `coverage` presets for projects with gdUnit4 and Nano Coverage.
- The lane key `when_found` makes a lane unavailable until the files it names are present.
### Changed
- The `import_check` note names `loomux godot rescan` instead of asking for an editor run.
### Fixed
- `check linecov` no longer expects scripts under Godot's `.godot` directory to appear in a coverage report.

## [1.5.0] - 2026-10-15

<https://github.com/xidus90/loomux/pull/101>

### Added
- `loomux check linecov`: a line coverage gate for every language that reads LCOV, Cobertura, JaCoCo/Kover and Go coverage reports and takes scope and exclusion markers from the coverage tools' own settings files.

## [1.4.1] - 2026-10-13

<https://github.com/xidus90/loomux/pull/99>

### Added
- Install guide (`docs/en/install.md`, `docs/de/install.md`) with a checksum-verified quickstart per platform, and a release guide for pull requests.
### Changed
- The README and the docs index guide a first-time user from install to configuration; the hooks guide lists the guard's limits in one place.
### Fixed
- `loomux config list` counts policy rules written as an inline array instead of showing 0 entries.
- `loomux init` adds its rules into an inline rules array instead of failing with invalid TOML.
- `loomux config set` and `unset` place a key beside a sibling inline table such as `[model] roles = { ... }`.
- `loomux worktree remove` takes every junction out before git deletes the tree, so Git for Windows 2.31–2.53 can no longer delete through it into the main checkout; a locked worktree is refused before any link is touched.
- A path rule like `services/*/secrets/**` protects every level below `secrets`, not only the first.
- A path rule with several leading `**/` is matched as fast as one with a single `**/`, so the guard answers within the hook timeout.
- The CLI reference names the arguments `graph_file_api`, `graph_trace_calls` and `graph_find_all` actually take.

## [1.4.0] - 2026-10-10

<https://github.com/xidus90/loomux/pull/98>

### Added
- `lint/wiki-sources` in `loomux check`: the wiki's source pins of the project's own scope against `_identities.tsv` at the root, and that register against the files they cite. Own switch `[verify.wiki-sources] lint = false`; in probation until its first green run where `.loomux/armed.toml` exists; not in the stop gate.
- `loomux wiki repin`: moves the register rows of changed cited files and the pins of the citing pages to the files as they are, in the tree it is given. The guard refuses it to agents.

## [1.3.0] - 2026-10-08

<https://github.com/xidus90/loomux/pull/96>

### Added
- `skip_when_only` in a lane table: a lane whose every changed path matches one of its globs sits out the commit (inside the pre-commit hook) or the turn end (against the last green tree, and the commits the turn made); lanes that read its files inherit `not-applicable`.
- `lock = true` in a lane table: one run at a time per stack and area in a checkout, with a `waiting for the lock (held by …)` line while a second run waits; the wait counts against the budget, or ends at `[verify].timeout`.
- `{godot}` for `gdscript` lanes and `[verify.gdscript] godot`: the Godot binary is found and its version and .NET build are checked against `config/features` and `[dotnet]` in `project.godot`; a mismatch makes the lane `unready` with what was found and what the project wants.
### Fixed
- At a turn end, a lane that reads the report of a lane the budget stopped now ends as `budget` instead of `failed`, so the turn is no longer held over a spent budget.

## [1.2.0] - 2026-10-08

<https://github.com/xidus90/loomux/pull/97>

### Added
- `loomux graph build` reads Godot projects: GDScript (`.gd`), scenes (`.tscn`), resources (`.tres`) and `project.godot`, with classes, functions, signals and their extends, imports, calls and references edges.
- Godot paths resolve from the nearest `project.godot`, and its autoloads bind global names; a path that names a file of another language extracted in the same build lands on that file.
- A graph lane for GDScript projects that runs `check graph-fresh` and `check blast-audit`, and blast counts gdUnit4 suites (`*_test.gd`) and scripts, scenes and resources under `test/` or `tests/` as tests.
### Changed
- Every existing code graph is rebuilt once on the first build, because the extractor set and the tree-sitter runtime (v0.55.1) changed.
- When several stacks have a graph command, the graph lane is carried by Go, then Python, then GDScript, and only after them by any other stack in byte order; before, the first stack in byte order carried it.

## [1.1.0] - 2026-10-06

<https://github.com/xidus90/loomux/pull/95>

### Added
- The guard refuses an interpreter that would read its program from stdin with nothing piped in (`python -`, a bare `python` or `node`, `uv run -`, a heredoc or here-string into one), in both hosts and both guard modes; the refusal says to write the script to a file and run it.

## [1.0.2] - 2026-10-06

<https://github.com/xidus90/loomux/pull/92>

### Fixed
- `no-sources` and `house/source-incomplete` no longer report a web source (`http://`, `https://`) for missing `doc_id`, `content_hash` and `revision`.

## [1.0.1] - 2026-10-06

<https://github.com/xidus90/loomux/pull/88>

### Fixed
- `loomux approve` and `loomux approve --reject` no longer commit a tree that deletes the rest of the vault when two decisions run at the same time.
- Merge cases list changed paths with non-ASCII names as they are, not as git's quoted escapes, and list both sides of a rename.
- `loomux brain status` tells an area path that cannot be inspected from one that does not exist.
- `loomux brain neighbors` and `loomux brain status` report a `graph.json` that cannot be inspected instead of calling the area never indexed.
- An identity register that cannot be inspected is an error in `loomux brain status`, `loomux brain search` and `loomux reconcile` instead of an empty register.
- A `local_only` workspace whose `.loomux/config.toml` cannot be inspected is no longer served on the cloud channel through an enclosing area; such a declaration is reported instead of read as missing.
- `loomux approve` stops on a register, source, page or proposal it cannot inspect instead of taking it for absent, so a source that changed after the case was formed can no longer be approved unnoticed.
### Changed
- A writable area whose `.loomux/config.toml` cannot be inspected now stops `loomux reconcile`, `loomux approve`, the catch-up before `loomux reindex`, the merge hook and `loomux lint` instead of being skipped.

## [1.0.0] - 2026-10-06

<https://github.com/xidus90/loomux/pull/86>

### Changed
- The version count restarts at 1.0.0, the first stable release. Earlier releases are listed as `-beta` entries; their tags and releases no longer exist.
- `loomux init` run from a beta installs the newest beta and keeps the machine on betas; on the stable channel, updates consider only stable releases.
### Added
- Betas `X.Y.Z-beta.N` cut from any branch with the release workflow's `mode=beta`; install them with `loomux upgrade --beta` or `--version`.
### Removed
- `loomux dev release build --channel`; a release is a pre-release exactly when its version carries a suffix.

## [10.1.0-beta] - 2026-10-06

<https://github.com/xidus90/loomux/pull/84>

### Added
- `NOTICE.md` lists the code loomux ported from another project, with that project's MIT license, under "Ported sources".
### Removed
- The migration plan (`docs/en/migration.md`, `docs/de/migration.md`); open work is on the roadmap in the README.

## [10.0.0-beta] - 2026-10-06

<https://github.com/xidus90/loomux/pull/85>

### Changed
- `loomux reindex` exits 1 when an area's path exists but cannot be inspected (denied access, an unreachable share), with the line `skipping <scope>: <path> cannot be inspected: <error>`; the other areas are still indexed. An area whose path is missing is still skipped with exit 0.
- `loomux wiki-gate` reports a failing `git status` in a directory with a `.git` entry as the violation `wiki-git` and exits 1, instead of passing with "no drift detected"; a wiki beside the project that is not a git repository no longer reports drift forever.
- `loomux serve stop --force` returns once `serve.lock` is free, and exits 1 naming the PID and the lock when it stays held.
- `loomux area add` names the merge branch the way git does: an unborn branch by its name (`git init -b main` gives `main`), a path without a repository by `init.defaultBranch`, else `master`.
- `loomux area add` no longer writes a `[layout] sources` key, which no reader ever read.
### Fixed
- A check command in `[verify]` keeps a backslash inside double quotes before an ordinary character: `gofmt -l "src\main.go"` no longer runs on `srcmain.go`.
- The guard no longer refuses commands whose quoted arguments merely contain a literal backslash, such as `loomux "con\fig" set a b`.
- `loomux lint` and `wiki-gate` read a page named like `..draft.md` as inside the wiki: no false outside-area warning or orphan, and a dead link to a missing one is an error again; the graph keeps links to such pages.
- `reindex` sees a nested area whose directory starts with two dots and no longer indexes its files into the parent area.
- Session start warns about a stale binary under a directory whose name starts with two dots.
- `reindex` no longer refuses its own collections for good after the ownership record could not be written once.
- Dropping a collection keeps the one-time backup of qmd's `index.yml`, as adding one already did.
- Searches no longer answer "no matches" when another service listens on the search engine's port; the engine is started and a search that cannot be answered is an error.
- The daily upkeep in `loomux serve` reports a `registry.toml` it cannot inspect as a failed pass instead of skipping it silently.
- After an aborted `approve` or `reject`, a file changed outside the vault is listed under its own hint, and a case directory that was already gone is no longer listed as deleted.
- The stop gate treats a repository whose HEAD names no commit it holds as unmeasurable instead of measuring from the empty tree.
- The worktree sweep no longer aborts when a candidate path disappears while it is read.
- `loomux dev release changelog-insert` finds an entry on the first line of a changelog without a header: a duplicate version is refused and a new entry goes on top.
- `loomux dev release parse-body` ends the changelog block at an indented second-level heading, as at one in the first column.
- The guard's refusal no longer offers the agents' memory where no memory directory exists, and names a relative target it cannot place as unresolvable.
### Security
- The write guard refuses `sh -c "\"bin\loomux.exe\" init"` and the same with `bash -c` and `pwsh -Command`, which it let through before.
- A policy rule naming a directory that starts with two dots, such as `..secrets/**`, now matches inside the project.
- A rooted `[layout] review` value (`/x`, `\x`, `C:x`) no longer opens `proposal.md` below the area's own tree for writing.
- An `open.toml` entry whose kind cannot be read makes the guard ignore the whole file and say why, instead of exempting the entry unchecked.
- A hand-written catalog line linking `/../<hidden path>` no longer reaches the cloud channel when the target lies in a `local_only` tree.

## [9.0.0-beta] - 2026-10-05

<https://github.com/xidus90/loomux/pull/83>

### Removed
- `loomux dev import-cases`, `loomux dev record-case` and `loomux dev record-mcp-case`; the recorded cases they made and translated are in the archive release `archive/parity-recordings`.

## [8.0.0-beta] - 2026-10-05

<https://github.com/xidus90/loomux/pull/82>

### Removed
- `loomux area check`. Run it with loomux 7.x before upgrading if an area still carries an old manifest: loomux no longer reads that file at all, its privacy mode included.
- `loomux dev switchover render` and `prune-hooks`, together with the guard rule for `prune-hooks`. Hook entries and pre-commit hooks of other tools stay where they are; remove them by hand.
- `loomux status` no longer lists superseded hook entries of other tools: the `[OK] No obsolete or redundant legacy hooks found.` line is gone and the section heading reads `Hook Audit (.claude/settings.json)`.
### Changed
- A directory with only one of the old area manifests that loomux 7.x still refused with a hint now answers like a directory without a manifest: an area stops with "no manifest found", and a workspace entry is left out of brain reads without a word. Carry the declaration over into `.loomux/config.toml` first.
- The index no longer excludes the old manifest names in every area. The first `reindex` after the upgrade rewrites every collection's entry in qmd's `index.yml` once.
- `loomux init` takes only a `loomux` or `ci/gate.sh` call in an existing pre-commit hook as a gate; any other hook is still kept and named.
- `loomux status` prints `Wiki:` for the wiki line.
- The `brain-review` skill template uses a neutral case id.

## [7.2.0-beta] - 2026-10-05

<https://github.com/xidus90/loomux/pull/80>

### Added
- `loomux upgrade --beta`, `--stable` and `--version <x.y.z>` choose the newest beta, the newest stable release or one release by hand; `--beta` and a pinned beta keep the machine on betas, `--stable` and a pinned stable release take it off.
- `loomux dev release next-beta --bump <major|minor|patch>` prints the next `X.Y.Z-beta.N`.
### Changed
- The self-update ranks a coming release 1.0.0 and its betas above every release so far and takes a beta only on a machine whose `<state dir>/channel` holds `beta`.
- Session start warns when an update pass kept the binary but could not read or write the channel file.

## [7.1.0-beta] - 2026-10-05

<https://github.com/xidus90/loomux/pull/78>

### Changed
- `loomux check` and the stop hook leave out a kind of `all` or of a built-in profile that the project has no lane for, with the note `no lane for <kind> here, left out`, instead of failing; a kind named on the command line or in a profile the project sets still fails with `nothing to check for <kind>`, and so does a run in which no lane ran at all.

## [7.0.2-beta] - 2026-10-05

<https://github.com/xidus90/loomux/pull/77>

### Fixed
- `loomux convert` no longer suggests filing a note into a workspace that declares no `[area]`.
- `loomux fetch --scope` and `loomux lint --scope` name a workspace that declares no `[area]` as such, instead of advising an inbox or a wiki path; `loomux lint` over all areas passes it over, and the signpost is not asked to link its wiki.

## [7.0.1-beta] - 2026-10-04

<https://github.com/xidus90/loomux/pull/69>

### Fixed
- `loomux dev import-cases` no longer leaves a half-translated world (untranslated `.brain.toml`, missing `.loomux/config.toml`) when a file is briefly locked on Windows; the previous world is kept instead.

## [7.0.0-beta] - 2026-10-03

<https://github.com/xidus90/loomux/pull/68>

### Removed
- Area declarations are read from `.loomux/config.toml` alone; `.brain.toml` and `.ultra-brain/config.toml` are no longer read. An area that still carries only an old manifest is refused with a pointer to `loomux area check`, which shows what to carry over.
- Indexes, stamps and other artefacts are read from loomux's state directory alone; the old state directory is no longer read as a fallback, and `LOOMUX_LEGACY_BRAIN_DIR` is gone.
- The unread `[check] lanes` table of an area manifest is no longer decoded.
### Fixed
- `brain status` and the graph reader name loomux's own commands (`loomux reindex`, `loomux reconcile`, `loomux embed`) in their advice instead of the old `brain …` commands.
### Added
- `loomux dev import-cases` rewrites a recorded MCP result by `[[result]]` rules on import.

## [6.2.1-beta] - 2026-10-03

<https://github.com/xidus90/loomux/pull/67>

### Fixed
- Brain commands and the MCP brain tools no longer fail with "no manifest found" when the registry holds a workspace without an `[area]` declaration, such as one written by `loomux init --brain=none`.

## [6.2.0-beta] - 2026-10-03

<https://github.com/xidus90/loomux/pull/66>

### Fixed
- `loomux init --brain=none` registers the project as a workspace without a wiki, so agents can write in it; before, the write barrier refused every write there.
### Added
- The init part `workspace`, which registers a project without the Brain module and is named in the plan and the interview.

## [6.1.0-beta] - 2026-10-01

<https://github.com/xidus90/loomux/pull/64>

### Added
- `.loomux/armed.toml`: lanes that have never been green warn instead of failing until a green commit arms them; a project without the file keeps every lane armed.
- `loomux check precommit --arm`, which arms the lanes of a green whole commit and stages the file into it.
- `loomux gate status`, `loomux gate arm` and `loomux gate disarm` to show and change the armed lanes by hand; `gate disarm --all` puts a set-up project on probation.
- Session start and `loomux status` name the lanes on probation, the last findings of the stop hook and a pre-commit hook that does not arm.
- The guard refuses agents writes to `.loomux/armed.toml` and `loomux gate arm|disarm`.
### Changed
- The pre-commit hook `init` writes calls `loomux check precommit --arm`; `init` replaces its own older hook and keeps a backup.
- `init` and `dev switchover` start a project without a configuration on probation with an empty `.loomux/armed.toml`.
- A file `init` replaces keeps its permissions; a hook gains its exec bit.
- With `.loomux/armed.toml`, a post-edit run red only in lanes on probation ends with 0 (1 on a host without a context channel, such as Codex) instead of 2, and a turn end red only on probation ends with 0 and resets the block counter.

## [6.0.2-beta] - 2026-10-01

<https://github.com/xidus90/loomux/pull/63>

### Security
- The guard refuses loomux's configuration commands and flow gate answers inside a string a shell runs (`sh -c`, `pwsh -c`, `-EncodedCommand`, `iex`, `Invoke-Expression`, `eval`, `env -S`) or reads from a pipe or here-string, and no `--dry-run` or `--propose` exempts there.
- The guard refuses a copy or move into `.loomux/` by the name the file lands under, and a copy of a tree that would overwrite protected files.
- The guard refuses `patch`, `git apply` and `git am` when their patch changes a protected file, and a patch it cannot read.
- The guard reads a variable or alias set on the same line, 8.3 short names and trailing dots in the default mode as well.
- Strict mode refuses a variable in front of a protected path tail and a protected path inside the code an unknown program gets.

## [6.0.1-beta] - 2026-10-01

<https://github.com/xidus90/loomux/pull/62>

### Fixed
- The guard now recognises loomux commands and protected-path writes behind `winpty`, `stdbuf`, `ionice`, `setsid`, `chronic` and `unbuffer` (each also as `<name>.exe`) and behind any program it does not know, reads every wrapper's value flags the way getopt does (bundles, abbreviated long options, redirections, `env -`, `exec -a`, GNU `time -o`), no longer lets a `cd`/`env -C`/`sudo -D` behind a wrapper mislead the folder it judges, treats a file named like a shell word as a program, and reads `cmd`'s glued command and caret escape, PowerShell's dot-source `.`, `go.exe run` and a piped removal behind `xargs -I{}`.

## [6.0.0-beta] - 2026-10-01

<https://github.com/xidus90/loomux/pull/61>

### Added
- `loomux area check <path>`: a read-only report on an old area manifest, per key what the readers accept, read elsewhere or ignore, and which file they refuse.
- `loomux dev bench cases`: builds the case file and the payloads of a project's hooks from its `.claude/settings.json`, with `${NAME}` in a command replaced from the environment.
- `loomux dev bench compare`: compares two hook benchmark runs of the same cases and names what got faster, slower, new or dropped.
- `loomux dev switchover render`: writes the `apply.sh` that switches one project over, from a parameter file; it refuses parameters the script could act on wrongly.
- `loomux dev switchover prune-hooks`: removes the hook groups of the old tools from a `.claude/settings.json` and keeps every other byte of the file. A human runs it; the guard refuses it to an agent, as it refuses `merge-hook install` and `remove`.
- Hook benchmark reports carry the mean of the warm runs beside the median.
- The detection of a project names `mypy` when the project configures it.

### Changed
- The Python presets bring their tools with `uv run --with`; without mypy configuration the types lane checks the project root and needs mypy 1.16 or newer.

### Removed
- The GDScript `test` preset (`godot --headless --quit`). `loomux check test`, `check all` and the stop hook no longer fail on a GDScript project where `godot` is not on PATH; the lane is `not-applicable` until the project names a command in `[verify.gdscript.test]`.

### Fixed
- The Python types lane no longer fails with "Missing target module" on a project without mypy configuration, and the test and coverage lanes no longer fail with "Failed to spawn" where pytest or coverage are not dependencies of the project.
- The GDScript lint lane runs `gdlint` from the package `gdtoolkit`; `uvx gdlint` named a package that does not exist.

## [5.3.1-beta] - 2026-09-29

<https://github.com/xidus90/loomux/pull/60>

### Fixed
- The local model is loaded and warmed up before the first question; a cold model no longer leaves the first case without a proposal.
- `loomux dev mutants` no longer counts a mutant as killed when the test suite merely ran longer than a fixed 60 s; the bound follows the suite's own duration and timeouts are reported separately.
- `loomux dev bench search` refuses a corpus whose question expects a file outside `notes/` instead of missing it on every run.
- `loomux dev bench repos` no longer panics on a matrix line that starts with `|` and mentions a link but has no repository column.
### Security
- A `local_only` area whose wiki lies inside another area's wiki is no longer readable on the cloud channel through the enclosing area.

## [5.3.0-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/59>

### Added
- `[guard] mode = "strict"`: every write target is also resolved by the file system (8.3 short names, trailing dots and blanks, junctions), loomux's commands are recognised under any program name, a program the guard does not know is refused on a protected path, and so is a write whose path holds an expansion before a protected prefix.
### Changed
- `[policy] paths` rules now also hold for shell lines; in this repository `rm coverage.out`, `mv bin/…`, `rm -rf .loomux/state/…` and `git clean -fdx` are refused.
- The manifest `.loomux/config.toml` is refused with one reason on both roads, a writing tool and a shell line.
- loomux's own files (the manifest, the run files, the stop gate's state) are protected under any directory for Write and Edit too, so a sibling worktree's `.loomux` is kept like this project's.
- `find . -delete` and `find … -exec rm` without a name filter, and a removal of `.loomux` or a folder above it, are refused.
### Fixed
- Shell spellings that passed the guard before are refused: `ln`, `tar`, `unzip`, `Expand-Archive`, `New-Item`, `touch`, `robocopy`, `xcopy`, `rsync`, `find -delete` with a protected name, `curl`/`wget` downloads, globs and braces in fixed path segments, wrapper flags with a value, `$(…)` before a protected path, `eval`, `Join-Path`, removals fed by a pipe, verbs inside `sh -c` / `pwsh -Command` / `cmd /c` strings, and NTFS stream suffixes.

## [5.2.1-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/57>

### Fixed
- Under Antigravity, the post-edit hook's notices (callers the blast monitor found, lanes it skipped) now reach the model after an edit instead of being dropped.

## [5.2.0-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/58>

### Added
- The stop gate runs the `graph` lane by default: at a turn end the blast audit checks the whole working tree against `HEAD` and holds the turn when a widely called function changed without a changed test.
- `loomux check stop` judges the `graph` lane the way the stop gate does.
### Fixed
- A graph rebuild lock left by a process that is no longer running is broken at once instead of blocking graph refreshes for up to an hour.
- `loomux config get` and `loomux config list` show `graph` in the default `precommit` profile.

## [5.1.0-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/55>

### Added
- `loomux convert` converts the PDFs (through Poppler's `pdftotext`) and transcripts in every writable area's inbox, or one named file, into Markdown with a provenance head, and reports what it skipped.
- `loomux convert` asks the local model, when it is enabled, for one sentence for the head and for a suggested target area.
- `loomux fetch <url>` puts a video's subtitles into an area's inbox through `yt-dlp`, and refuses a URL that names only a playlist.
- Releases ship `NOTICE.md` with the licenses of every third-party piece in the binary; `loomux dev notices` writes it.
- `loomux dev record-poppler` records Poppler's output for the test PDFs.
- The guard refuses `loomux convert` and `loomux fetch` to an agent, and `[modules] brain = false` refuses both commands.

## [5.0.0-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/56>

### Changed
- `loomux self-update` is renamed to `loomux upgrade`; the old name is gone.
- The session-start warning about a failed update of the machine-wide binary now says "updating loomux failed at …" and names `loomux upgrade` to retry.

## [4.2.3-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/54>

### Fixed
- `loomux dev bench search` without `--scope` measures the areas its question set points at instead of only `knowledge`, and refuses an expected page that lies in no registered area.

## [4.2.2-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/53>

### Security
- Antigravity: `loomux hook pre-tool-use` judges every argument name of a command tool regardless of case, judges a line a `manage_task` call carries whatever its `Action` says, and refuses a value under such a name that is no string.
- Antigravity: what an agent types into a task with `manage_task` or `send_command_input` passes only as whole lines without control characters, and a line ending in a backslash or a backtick, which bash and PowerShell continue on the next line, is refused, so a command split across calls or lines, edited with a backspace or completed at a tab no longer slips past the command rules. A single keystroke without Enter, Ctrl-C and arrow keys can no longer be sent to a task; `kill` still ends one.
- `loomux init` appends a block for the tools an own hook entry under an older matcher lacks, `manage_task` for Antigravity and `MultiEdit` for a Claude Code entry of ours under ulinit's matcher, so an upgrade guards them without a hand edit.
- `loomux hook pre-tool-use` refuses a call that names no tool instead of letting it pass.
### Fixed
- `loomux hook post-tool-use` names every lane it skipped, and every file of a call the shared budget did not reach, on stderr as well, so the model hears them when the edit is blocked. This corrects the v2.14.2 entry: the notices of an edit naming several files reached no host until now, because Antigravity does not read post-tool-use's stdout and Claude Code's edits name one file; they now arrive on stderr.
- `loomux hook post-tool-use` writes nothing to stdout unless it exits 0, so the callers of a green file no longer follow a red file of the same call, and with `--host claude` its context keeps `<`, `>` and `&` as they are. With `--host codex` it ends with exit 1 once the call names a file, as the Codex seam does elsewhere, instead of answering in Claude Code's shape.
- Antigravity: `loomux hook session-start` treats only the first model call of a conversation as its start. agy counts `invocationNum` from 0, so the second call was taken for a first one and repeated the binary and update warnings; and a session is revived only at the first call, so a marker it cannot remove is no longer repeated before every later one.
- Antigravity: `invocationNum` is also read as a decimal string, protojson's spelling of a 64-bit integer.

## [4.2.1-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/52>

### Fixed
- A `fast` search across several areas returned the best hit of each area in the order the areas were named, whatever its similarity; it now ranks all areas together.

## [4.2.0-beta] - 2026-09-28

<https://github.com/xidus90/loomux/pull/50>

### Added
- `loomux flow run`, `resume`, `replay`, `show` and `list` start a flow, answer a paused run's gate, replay a finished run, show a run or a flow's graph, and list every flow a project can name.
- A catalog of flows shipped with the binary, with an `example` flow; a project can overlay a bundled flow's instructions and questions when `[flow] overrides` names it.
- `[agent]` configuration keys bind a flow's roles to models (`agent.roles.<role>`, `agent.models.<name>.provider|model`, `agent.default`), and `[flow]` keys set the default flow and the overrides; `loomux config get|set|unset` and the interactive form reach them.
- Session start names every flow run waiting at a gate, with the command a human answers it with.
- The guard refuses an agent's answer to a flow gate and its writes to run files and to bundled flow folders.

### Fixed
- The guard's built-in path rules match a path in any case, so `.ENV`, `GO.SUM` or `.LOOMUX/No-Verify` are protected on Windows and macOS too.

## [4.1.0-beta] - 2026-09-27

<https://github.com/xidus90/loomux/pull/48>

### Added
- `loomux config set --global search.backbone cuda|vulkan|cpu` chooses the compute backbone qmd runs on, for the search daemon and the qmd command line; `QMD_LLAMA_GPU` and `QMD_FORCE_CPU` still take precedence.
### Changed
- `dev bench search` reports now name the qmd backbone for everyday runs that started the search daemon.

## [4.0.0-beta] - 2026-09-27

<https://github.com/xidus90/loomux/pull/47>

### Added
- `loomux dev bench search` measures the rank of search hits and the search chain's latency over a question set or the checked-in corpus `v1`.
- `dev bench hooks` and `dev bench repos` write a markdown and a JSON report into a directory with `--out <dir>`.
### Changed
- **Breaking:** `loomux dev bench-hooks` is now `loomux dev bench hooks` and `loomux dev bench` is now `loomux dev bench repos`; `loomux dev bench` alone prints the group's help.
- **Breaking:** `dev bench repos` takes `--out <dir>` instead of `--out <file>` and `--json-out <file>`, and its JSON report and `docs/benchmarks.json` carry milliseconds instead of nanoseconds.
### Fixed
- `dev bench repos --timeout` now limits the time spent on each repository; it was ignored.

## [3.3.0-beta] - 2026-09-26

<https://github.com/xidus90/loomux/pull/44>

### Added
- The code graph reads Python: modules, classes, functions and methods, with their imports, base classes, calls through self and cls and the base classes, and constructor calls; graph ask, callers, blast and the graph MCP tools answer for Python code.
- `graph build --no-reuse` parses every file; without it, graph build reuses the extraction of unchanged files from `.loomux/state/graph/cache/extract.json`.
- graph build reports files, reused files and parse errors per language and counts extends edges; a Python file with syntax errors keeps its file node instead of failing the build.
- graph blast and check blast-audit treat Python test files as tests: test_*.py, *_test.py, tests.py, conftest.py and files under tests/ or test/.
- A graph lane for Python projects in [verify].
### Changed
- A project with several stacks runs one graph lane instead of one per stack; graph = false under any active stack switches it off.
- A graph built by an earlier loomux is rebuilt once on the next query, because the extractor stamp now names every language.
- The binary is about 12 MB larger and its start about 1–2 ms slower, the cost of the tree-sitter runtime.

## [3.2.0-beta] - 2026-09-26

<https://github.com/xidus90/loomux/pull/45>

### Added
- `loomux init` can pull the local model into Ollama when it is missing (part `model` of the brain module, on by default for `local_only` projects or with `[model] enabled = true`), showing its progress; Ctrl+C ends only the download.

## [3.1.0-beta] - 2026-09-26

<https://github.com/xidus90/loomux/pull/43>

### Added
- `loomux reconcile` asks a local Ollama model, on the loopback only, for a proposal on cases of `local_only` areas and keeps it only when every claim passes the evidence check; without a usable answer the case stays manual.
- `loomux config --global` lists and edits the local model's settings (`[model]`: `enabled`, `endpoint`, `name`, `temperature`, `roles`) and refuses an endpoint off the loopback; an area's `[model]` can switch the model off or narrow its roles.
- `loomux dev fake-ollama` serves a fixed answer to Ollama requests, for recording and replaying cases.
### Fixed
- `loomux approve --reject` advances the page's sources and the identity register, so the next `reconcile` no longer reopens the rejected case; it halts, like an approval, when a source changed again since the case was opened.
- `loomux reindex` and `loomux approve` share a lock per area, so a register advanced by an approval is no longer lost to a reindex running at the same time.

## [3.0.0-beta] - 2026-09-25

<https://github.com/xidus90/loomux/pull/42>

### Added
- `loomux config set` and the interactive form take a list item in double quotes, as a TOML string: `"a,b", c` is two items and `""` an empty one.
### Changed
- `loomux config` refuses a flag its subcommand does not take with exit code 2, where it used to ignore it: `--yes` on `get`, `list`, `proposals` and `reject`, `--json` outside `list` and `proposals`, `--propose` outside `set` and `unset`, `--all` outside `apply` and `reject`.
- `loomux config` takes `--root` and `--global` before the subcommand as well as after it.
- `loomux config list` cuts a value longer than 60 characters and ends it with `…`; `get` and `--json` still give it whole.
- `loomux merge-hook status` adds `: another hook` to the path when someone else's post-merge hook stands where loomux's would go.
### Fixed
- `loomux config set`, `unset` and `apply` take `yes` as a confirmation, not only `y`.
- A stray comma in a typed list no longer adds an empty item.
- `loomux config unset` no longer leaves a section's comments behind under the section above when it removes the section's last key.
- `loomux init` no longer keeps a module on when a human takes the offered `none`; a module that runs without a part set up now is offered as `each`.
- `loomux init --yes` no longer registers an area under a scope with blanks from the directory name; blanks become `-`.
- `loomux init --yes` in a directory whose name leaves nothing (blanks alone, a volume root) uses the scope `project/root` instead of an empty segment.
- Full-screen lists no longer wrap lines of wide characters, and their columns stay aligned.
- `loomux merge-hook` tells two repositories apart on Linux whose paths differ only in case.
- `loomux init` on Linux no longer takes a state directory that differs from `$LOCALAPPDATA/loomux` only in case for the place of the installed binary.
- The guard lets an agent run `loomux config --root <dir> list` and other reads or `--propose` calls that name `--root` or `--global` before the subcommand; writes stay refused.

## [2.14.2-beta] - 2026-09-25

<https://github.com/xidus90/loomux/pull/41>

### Security
- On Antigravity, input sent to a running command with `manage_task` is now judged by the guard's command rules; before, such a line reached an open shell unchecked. `.agents/hooks.json` written by an earlier init keeps its matcher and is named in a note: add `|manage_task` to its `PreToolUse` matcher by hand.
### Fixed
- `loomux init` plans no Antigravity entries when `LOCALAPPDATA` contains `,`, `;` or `=`; `cmd.exe` split the unquoted path there and every Antigravity hook, the guard included, failed.
- On Antigravity, a later model call now tells the session when it could not be counted again for worktree unlink; before, only the first call could say so.
- `loomux hook post-tool-use` writes a single JSON document for an edit naming several files, so the host no longer reports a hook error, and a file the shared budget did not reach is named there.
- `loomux init` recognises its entry inside a hook block that holds both a `command` and a `hooks` list, instead of adding a second entry that made the hook fire twice.

## [2.14.1-beta] - 2026-09-25

<https://github.com/xidus90/loomux/pull/40>

### Fixed
- `loomux self-update` and serve's update pass replace a development build (`0.0.0-dev`) at `%LOCALAPPDATA%\loomux\bin\loomux.exe` with the newest release instead of skipping it on every pass.

## [2.14.0-beta] - 2026-09-25

<https://github.com/xidus90/loomux/pull/39>

### Added
- `loomux init` sets up Antigravity: hook entries in `.agents/hooks.json` and skills in `.agents/skills/`, only where the installed loomux can serve them.
- loomux's hooks answer Antigravity's PreToolUse, PostToolUse, Stop and PreInvocation in the form agy reads, and the guard judges `run_command` and `send_command_input`.
### Changed
- `loomux init` refuses a hook file whose root is `null` instead of reading it as empty.

## [2.13.2-beta] - 2026-09-25

<https://github.com/xidus90/loomux/pull/37>

### Fixed
- The guard no longer refuses `loomux init --dry-run` and similar exempt calls when another part of the line holds a `#` inside double quotes, such as a path.
- `loomux init` refuses to write over a file changed after the plan was made, lists a failed write under failures, and records no `installed.toml` after a failed step.
- `loomux init` no longer writes `.mcp.json` when the installed binary it calls is missing.
- `loomux init` refuses a hook file whose content is `null` instead of writing over it.
- `loomux init` makes a git hook executable wherever it writes it, including a custom `core.hooksPath` and `.git/hooks`.
- `loomux init` names an own hook entry that runs an outdated command instead of reporting it as kept.
- `loomux config set`, `unset`, `apply` and the interactive form refuse to write over a file changed after it was read.
- `loomux config` keeps every key and each line's ending in a file with mixed line endings, including a CRLF file without a final line break.
- `loomux merge-hook install` keeps the records of the hooks it wrote before a failure.
- `loomux merge-hook status` reports a hook git no longer runs after `core.hooksPath` changed as `moved`.

## [2.13.1-beta] - 2026-09-25

<https://github.com/xidus90/loomux/pull/38>

### Fixed
- A session resumed in a linked worktree with `[worktree] mirror` keeps its stop-gate base, so the next turn end still checks every commit since the last green run instead of none.
- A session resumed more than a day after its last turn end counts again for `worktree unlink`, so another session ending in the same worktree no longer removes its junctions.

## [2.13.0-beta] - 2026-09-25

<https://github.com/xidus90/loomux/pull/36>

### Added
- `loomux init`: set up a project interactively or with `--yes`, preview with `--dry-run`, inspect with `--detect-only`; choose modules and parts with `--hooks`, `--brain`, `--graph` and hosts with `--hosts`.
- `loomux merge-hook install|status|remove|record`: record merges on an area's branch for `reconcile`, through a post-merge hook that works in every clone; `install` and `remove` are for humans, the guard refuses them to agents.
- A multi-select in the full-screen terminal forms.
### Fixed
- A `core.hooksPath` starting with `~` is now read the way git expands it.

## [2.12.1-beta] - 2026-09-24

<https://github.com/xidus90/loomux/pull/28>

### Fixed
- `loomux approve` writes its line in `log.md` newest first, under one `## YYYY-MM-DD` heading per day as OKF §9 requires, instead of appending it at the end of the file.

## [2.12.0-beta] - 2026-09-24

<https://github.com/xidus90/loomux/pull/27>

### Added
- `loomux config` with `list`, `get`, `set`, `unset` and an interactive full-screen form, plus `--global` for the machine-wide file.
- `[modules]` in `.loomux/config.toml`: `hooks`, `brain` and `graph` switch the session hooks, the wiki lane and the matching MCP tools off per project; a missing key means on.
- `loomux mcp --root <dir>`; without it the bridge looks for the project upwards from where the host starts it.
- Configuration proposals for agents: `loomux config set|unset … --propose`, `loomux config proposals`, `loomux config apply` and `loomux config reject`.

### Changed
- The guard refuses an agent `loomux init`, `loomux config set`, `loomux config unset`, `loomux config apply`, `loomux config reject`, the interactive `loomux config` and `loomux area add`; `loomux config list`, `get`, `proposals` and a direct `set|unset … --propose` stay allowed.
- `loomux mcp` offers only the tools of the modules a project leaves on; a broken `[modules]` table makes it exit 1.

## [2.11.1-beta] - 2026-09-24

<https://github.com/xidus90/loomux/pull/25>

### Fixed
- `graph blast`, `graph_blast` and `check blast-audit` no longer mix up the hunks of two files when git's `diff.interHunkContext` is set.
- The blast radius no longer counts unchanged symbols between two nearby changes as changed.
- `graph_blast` reports `changed` instead of `stale` when a test file hidden by a `never` rule changed together with the code it covers.

## [2.11.0-beta] - 2026-09-24

<https://github.com/xidus90/loomux/pull/21>

### Added
- The write barrier reads `open.toml` in the state directory (`files = ["C:/Users/me/.claude/AGENT_LEARNINGS.md"]`) and keeps each single file listed there open to every agent, like the agents' memory. An unusable `open.toml` opens nothing, and the refusal names the reason.

## [2.10.0-beta] - 2026-09-24

<https://github.com/xidus90/loomux/pull/24>

### Added
- `loomux graph blast [--cached|--base X] [-d N|all] [--json]`: the blast radius of a git diff with a test signal per changed file.
- MCP tool `graph_blast` (scope, base, depth), with refused paths counted and never quoted on the cloud channel.
- `loomux check graph-fresh`: rebuilds a drifted, foreign or outdated graph for a gate and waits up to 30 s for another rebuild.
- `loomux check blast-audit [--threshold N] [--skip-test-callers]`: fails when a changed, well-connected symbol has no changed test reaching it.
- Verify kind `graph` in the default precommit profile, with a Go lane at threshold 5 that is not-applicable where it cannot mean anything.
- post-tool-use names the callers an edit to a Go symbol may break, and notes a changed type the graph cannot follow yet.

### Fixed
- `graph_trace_calls` treated a depth like 0.5 as zero and returned no callers; it now floors to at least one.

## [2.9.1-beta] - 2026-09-24

<https://github.com/xidus90/loomux/pull/23>

### Fixed
- On Windows a `*` in a `[policy]` path glob no longer matches across `/`; use `/**` to guard a whole tree. A glob ending in a lone backslash is now refused when the config loads.
- `graph grep` no longer rejects valid patterns such as `\\1` (a literal backslash before a digit) or `\(?=` as unsupported.
- On Windows, git variables such as `git_dir` spelled in lower or mixed case are no longer passed to loomux's git child processes.

## [2.9.0-beta] - 2026-09-24

<https://github.com/xidus90/loomux/pull/22>

### Added
- `loomux self-update` replaces the machine-wide binary with the newest release of its channel.
- `loomux serve` checks for a newer release a minute after it starts and daily after that, and installs it (Windows only; needs the GitHub CLI, logged in).
- Session start warns when `serve` runs from another binary than `%LOCALAPPDATA%\loomux\bin\loomux.exe`, or when its last self-update failed.
### Fixed
- `loomux dev swap-binary` puts the previous binary back when the new one cannot take its place, instead of leaving no `loomux.exe` behind.

## [2.8.0-beta] - 2026-09-23

<https://github.com/xidus90/loomux/pull/20>

### Added
- `loomux brain check file|bundle|all [--notes]` checks pages, bundles and the federation against the Open Knowledge Format and the house rules.
- `loomux lint --scope all|<scope>` lints every registered bundle, or one, by the rules of the reference lint.
- `loomux wiki init`, `loomux wiki types` and `loomux wiki retype` lay out a bundle, count page types across every area, and rename a page type.
- `loomux serve` catches up on the daily reconciliation before its first answer when the last pass is more than a day old, and reports open cases and failures of the pass with its answers.

### Changed
- `loomux lint` without a file no longer stops with a usage error; it lints every registered bundle.

## [2.7.0-beta] - 2026-09-23

<https://github.com/xidus90/loomux/pull/19>

### Added
- `loomux cases` lists the review cases waiting for a decision.
- `loomux case <id> [--package]` shows a case with its package and proposal; local-only material is withheld unless `--package` is given.
- `loomux approve <id>` applies a proposal whose every claim quotes its evidence, and commits the change; `--amend PATH` approves a corrected proposal, `--reject` rejects it, `--defer` leaves the case waiting.

## [2.6.0-beta] - 2026-09-23

<https://github.com/xidus90/loomux/pull/18>

### Added
- Code graph navigation commands: `loomux graph callers`, `loomux graph skeleton`, `loomux graph grep`, `loomux graph map`, and `loomux graph stats`
- Four new MCP tools: `graph_file_api`, `graph_trace_calls`, `graph_find_all`, and `graph_repo_map` with fail-closed privacy redaction on cloud channel
- Query orchestration and pure algorithmic packages for AST symbol spans, blast resolution/walks, skeleton extraction, symbol-coupled grep, and token-budgeted repo orientation maps

## [2.5.0-beta] - 2026-09-22

<https://github.com/xidus90/loomux/pull/16>

### Added
- `loomux reindex [--registry P]` rebuilds the identity register, directory catalogs, link graph and qmd collections of every registered area, running a reconcile pass first so no knowledge change slips past the review gate; open cases are listed and the run goes on.
- `loomux embed [--registry P]` generates the vectors qmd has pending and names the install command when qmd is not on PATH.
- `loomux reconcile` checks every registered source against its identity register and opens a case with a diff package in the review centre for each changed source and each landed merge; open cases are not a failure, an unreadable case file is.
- `loomux area add` registers a repository as an area, writes its `.loomux/config.toml` when there is none, adds the routing rule to `AGENTS.md`, scaffolds the wiki bundle and indexes it (skip with `--no-reindex`).
### Changed
- `loomux brain` commands and `loomux serve` read the artefacts of read-only areas and the reconcile stamp from loomux's state directory first and fall back to ultra-brain's directory while nothing lies there.

## [2.4.0-beta] - 2026-09-22

<https://github.com/xidus90/loomux/pull/15>

### Added
- Antigravity host adapter in internal/hosts reading conversationId payloads
- Normalized hook payload fixtures for Antigravity stop, pre-invocation, pre-tool, and post-tool events

## [2.3.0-beta] - 2026-09-22

<https://github.com/xidus90/loomux/pull/14>

### Added
- `loomux hook stop`: a stop gate that runs the `stop` profile at every turn end and holds the turn while a lane is red.
- `loomux hook subagent-start` and `loomux hook subagent-stop`: report pushes, branch moves and new commits a subagent made to the main agent.
- A `stop` profile in `[verify.profiles]`, defaulting to lint, types, test and coverage.
- The lane `lint/wiki` in `loomux check` and in the stop gate, checking the wiki bundle's structure.
### Changed
- The no-verify marker is `.loomux/no-verify` instead of `.claude/.no-verify`.
- `loomux hook session-start` keeps an existing session base on resume and compact instead of moving it to HEAD.
- `loomux hook status` reports each hook event loomux serves and flags the `ultraloom hook stop` and subagent hooks as superseded.

## [2.2.0-beta] - 2026-09-20

<https://github.com/xidus90/loomux/pull/13>

### Added
- `[commit]` in `.loomux/config.toml`: `language` (`en` or `de`), `threshold`, `conventional`, and `[[commit.allow]]` rules of `regex` and `reason` that skip a line.
- `loomux check commit-msg --calibrate N` prints, for the thresholds 1 to 4, how many of the last N commits each would have refused and which ones.
- `loomux check commit-msg --language en|de` picks the language to calibrate against; it is refused when a message file is checked.

### Changed
- `loomux check commit-msg` reads every line of a message instead of the subject alone, and a line is refused at two hits instead of one. Code spans, quotes, paths, git trailers, the scissors line and `[[commit.allow]]` matches are exempt.
- A refusal now names each refused line with its line number and the words that count against it, and exits 1 as before.

## [2.1.0-beta] - 2026-09-19

<https://github.com/xidus90/loomux/pull/10>

### Added
- `loomux check <profile|kinds|all>` with `--root`, `-v` and `--show`, and the profiles `edit`, `precommit` and `all`.
- `[verify]` configuration per stack: presets for twelve languages, overrides as a string, a list, a table or `false`, test detection, and one lane per project area.
- `loomux check gocover --profile <file>` with `--floor N` and `--dir D`.
- `loomux hook post-tool-use --budget <duration>` (default 50 s).
- A lane can name files it `needs`; the C++ lanes that read the build tree need `build/CMakeCache.txt` and are skipped on an edit (and reported as not ready by `check`) until the build is configured.
### Changed
- post-edit takes its lanes from `[verify]` and the presets instead of a fixed list; a Go edit checks the formatting of the edited file only, a C++ edit checks formatting without rewriting the file, and TypeScript lanes call the tools through `npx`.
- `loomux status` lists the lanes post-edit actually runs.
- A post-edit lane stopped by the edit budget is reported and skipped instead of holding the edit until the hook times out.
### Removed
- `loomux dev covergate`; use `loomux check gocover`.

## [2.0.1-beta] - 2026-09-19

<https://github.com/xidus90/loomux/pull/9>

### Fixed
- The pre-tool-use guard refuses shell commands (Bash and PowerShell) that write, move or delete `.loomux/config.toml`, as it already refused writing tools; reading it stays allowed.

## [2.0.0-beta] - 2026-09-19

<https://github.com/xidus90/loomux/pull/8>

### Added
- `graph_find_code` and `graph_check_freshness` tools in `loomux serve` and the `loomux mcp` bridge, on the local and the cloud channel.
- Paths under an area's `[privacy] never` globs are kept out of code-graph answers and drift reports.
### Changed
- `loomux graph ask` no longer builds a graph that was never built: without one it exits 1 and points at `loomux graph build`.

## [1.3.0-beta] - 2026-09-19

<https://github.com/xidus90/loomux/pull/7>

### Added
- `loomux serve` answers MCP over Streamable HTTP in stateless mode, one listener per channel, each guarded by its own bearer token. `loomux serve status` and `loomux serve stop` inspect and end it.
- `loomux mcp` bridges one stdio host to that service, starting it on demand and reconnecting when it restarts.
- `loomux dev record-mcp-case` records a call of the reference's MCP front, and the corpus under `testdata/cases/1b-2-*` replays those calls against this one.

### Fixed
- `loomux dev swap-binary` keeps up to sixteen numbered `loomux.old.<n>.exe` slots and sweeps the ones whose process has ended, so a swap no longer fails when a process started from an earlier swap still holds the old name.

## [1.2.1-beta] - 2026-09-19

<https://github.com/xidus90/loomux/pull/5>

### Fixed
- `graph ask` rebuilds the graph when the ask index is missing or was written by a binary with another index version. Before, the freshness record stayed clean, no rebuild was triggered, and every later question ranked on names and paths only — until some source file happened to change.
- `graph build` reports a freshness record it could not write and exits 0, instead of exiting 1 for a build whose graph and sidecar are on disk and correct.
- `graph ask` restores the rebuild lock by hard link and falls back to a rename, instead of deleting its claim unconditionally. On a network share, exFAT or a container bind mount the live lock was removed and two runs rebuilt at the same time.

## [1.2.0-beta] - 2026-09-18

<https://github.com/xidus90/loomux/pull/6>

### Added
- `loomux dev bench` measures pre-tool-use, post-tool-use and graph build latency on a repository or on the open-source corpus (`--corpus`, `--languages`, `--tier`), compares them with the project's own Claude hooks, reports uncovered native tools, and saves reports with `--save`.

### Fixed
- post-tool-use skips the `cmake --build build` lane with a notice when `build/CMakeCache.txt` is missing, instead of blocking the edit.

## [1.1.0-beta] - 2026-09-18

<https://github.com/xidus90/loomux/pull/3>

### Added
- `loomux graph ask "<question>"` answers from the code graph with ranked definitions and their locations; `--in`, `--limit`, `--source`, `--full`, `--json` and `--no-refresh` shape the answer.
- `loomux graph build` writes an ask index next to the graph, so a question can match words in function bodies.

## [1.0.1-beta] - 2026-09-18

<https://github.com/xidus90/loomux/pull/4>

### Fixed
- The `pr-label` check refuses a pull request containing a commit whose header is not a Conventional Commit.

## [1.0.0-beta] - 2026-09-18

<https://github.com/xidus90/loomux/pull/1>

### Added
- `loomux version` names the release channel of a pre-release build, e.g. `loomux 1.0.0 (beta)`.
- `loomux dev release` computes the next version, checks a pull request's label, changelog and commits, writes the changelog entry and cross-builds the release binaries.
- `loomux check commit-msg` requires Conventional Commits headers.
- Releases with checksums for windows/amd64, linux/amd64, linux/arm64, darwin/amd64 and darwin/arm64.
