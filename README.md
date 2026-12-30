# loomux

🌐 **[English](README.md)** | **[Deutsch](README.de.md)** · 📖 **[Docs (EN)](docs/en/)** | **[Handbuch (DE)](docs/de/)**

**One Go binary that guards AI coding agents: hooks and a write barrier, a check chain, a code graph and a project wiki.**

Claude Code and Antigravity work with loomux through hooks: every write through the host's file tools is checked against the project's rules and a write barrier, and every shell command against the project's rules, before it runs, and the check chain runs after each edit and at the end of each turn. Cursor works with loomux only as an MCP client, and Codex is not wired yet. Through the MCP service an agent asks the code graph and the project wiki instead of reading the repository again.

- **One binary.** loomux itself needs no Python or Node runtime; the tools it calls, such as qmd for the wiki search and the linters of the check lanes, may need one of their own.
- **Fast guard.** The guard decides within a budget of 35 ms.
- **Tested per function.** 100 % test coverage per function; an exemption needs a reason in the code.
- **No telemetry.** loomux itself goes online only for updates through `gh`, for the `git ls-remote origin` of the subagent hooks, and on explicit commands. The check tools its lanes run (`uvx`, `npx`, `uv run --with`) may download packages on their own.
- **Windows and Linux.** The checked-in host files (`.claude/settings.json`, `.mcp.json`, `.githooks/post-merge`) resolve the binary on both, so a team on mixed systems shares them. `loomux init` (its binary step included) and `loomux upgrade` work on both; the guard, the hooks and the test suite are tested on Windows and Linux, the coverage rule at the Windows gate. Antigravity, worktree mirrors and `loomux serve` as a background service stay Windows only. Binaries for macOS exist, untested.

> **What’s in a name?**  
> **Loomux** brings together the **Loom** (the loom that weaves together agent loops, execution threads, code graphs, and team knowledge into a single coherent fabric) and **-ux** (inspired by the Unix philosophy of small, robust, composable OS tooling and a frictionless Developer/Agent Experience).

---

## Quickstart (Windows)

You need the [GitHub CLI](https://cli.github.com/), logged in with `gh auth login`; it does the download and, later, the self-update.

1. Download the newest stable release, check it against `SHA256SUMS` and install it as `loomux.exe`. Run this in PowerShell:

   ```powershell
   $bin = "$env:LOCALAPPDATA\loomux\bin"
   New-Item -ItemType Directory -Force $bin | Out-Null
   gh release download --repo xidus90/loomux --pattern 'loomux_*_windows_amd64.exe' --pattern SHA256SUMS --dir $bin --clobber
   $exe = Get-ChildItem $bin -Filter 'loomux_*_windows_amd64.exe' | Select-Object -First 1
   if (-not $exe) { throw 'download failed: see the gh error above' }
   $want = ((Select-String -Path "$bin\SHA256SUMS" -Pattern $exe.Name -SimpleMatch).Line -split '\s+')[0]
   if ((Get-FileHash $exe.FullName -Algorithm SHA256).Hash -eq $want) { Move-Item -Force $exe.FullName "$bin\loomux.exe"; Remove-Item "$bin\SHA256SUMS" } else { throw "checksum mismatch: $($exe.Name)" }
   ```

2. In any session, in your own project (`cd <project>`), set it up. `init` shows every change as a diff and writes only what you confirm with `y`:

   ```powershell
   & "$env:LOCALAPPDATA\loomux\bin\loomux.exe" init
   ```

3. Check the setup:

   ```powershell
   & "$env:LOCALAPPDATA\loomux\bin\loomux.exe" status
   ```

The full paths are needed because nothing puts the folder on your `PATH`. Everything else about installing is in [Installing loomux](docs/en/install.md), the next step is [First-time setup](docs/en/getting-started.md).

## Quickstart (Linux)

You need the [GitHub CLI](https://cli.github.com/), logged in with `gh auth login`, and `git`. The binary is called `loomux.exe` on every platform; it lives in `$XDG_STATE_HOME/loomux/bin/`, else `~/.local/state/loomux/bin/`, and the hook entries in `.claude/settings.json` resolve that folder in the shell, so the same files work on Windows.

1. Download the newest stable release for your architecture, check it against `SHA256SUMS` and install it:

   ```sh
   (
     set -e
     bin="${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin"
     mkdir -p "$bin" && cd "$bin"
     case "$(uname -m)" in x86_64) arch=amd64 ;; aarch64 | arm64) arch=arm64 ;; *) echo "no release binary for $(uname -m)" >&2; exit 1 ;; esac
     gh release download --repo xidus90/loomux --pattern "loomux_*_linux_$arch" --pattern SHA256SUMS --clobber
     f=$(ls loomux_*_linux_"$arch" | head -n 1)
     grep -F "$f" SHA256SUMS | sha256sum --check -
     chmod +x "$f" && mv -f "$f" loomux.exe && rm SHA256SUMS
   )
   ```

2. In your own project (`cd <project>`), set it up. `init` shows every change as a diff and writes only what you confirm with `y`:

   ```sh
   "${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" init
   ```

3. Check the setup with the same path and `status`. `loomux doctor` is its alias and reports `[!!]` for a hook entry whose binary is missing or not executable.

The next step is [First-time setup](docs/en/getting-started.md); [Linux and macOS](docs/en/install.md#linux-and-macos) says what differs there.

---

## How it fits together

```mermaid
flowchart TD
    subgraph Core["loomux (single Go binary)"]
        P1["1. Hooks & Guard<br/><b>Policy, write barrier, check chain</b>"]
        P2["2. Skills & Review<br/><b>Best-practice suites, graph-aware review</b>"]
        P3["3. Code Graph & Loop<br/><b>AST, PageRank, blast radius</b>"]
        P4["4. Second Brain<br/><b>Wiki, review centre, qmd search</b>"]
        P5["5. LLM OS & UI<br/><b>Local web interface</b>"]
        Serve["loomux serve<br/><b>MCP gateway</b>"]
    end

    Agents["Coding agents<br/>(Claude Code / Antigravity)"]
    Human["Developer / team"]

    Agents <--> |"hooks: stdin, exit code"| P1
    Agents <--> |"MCP via loomux mcp"| Serve
    Serve --> P3
    Serve --> P4
    Agents <-.-> |"MCP prompts, skill files"| P2
    Human --> |".githooks: check precommit"| P1
    Human --> |"CLI: graph ask, callers, blast"| P3
    Human --> |"CLI: brain, reindex, cases, approve"| P4
    Human <--> |"browser, localhost: loomux ui"| P5
```

*A dashed line is specified and not built; what comes next is on the [roadmap](#roadmap).*

---

## Features

| Feature | What it does | Docs |
|---|---|---|
| **Guard and write barrier** | Hooks check every write through the host's file tools and every shell command against the project's paths, commands and write rules before it runs and refuse with the rule named. `.loomux/config.toml` is write-protected from agents unless a human turns on `llm_config` for that project with `loomux config llm on`; all of it holds within the limits listed in [Hooks](docs/en/hooks.md#7-the-decision-path-of-pre-tool-use). | [Hooks](docs/en/hooks.md) |
| **Check chain and gate** | By default the lint and type lanes run on the edited file after each edit; at the end of a turn and in the git hook the lanes for lint, types, test, coverage, graph and rules run over the turn's new content and over the commit. In a project with `.loomux/armed.toml`, a lane the file does not name is in probation: it runs and reports, but fails nothing until it is armed. `loomux check linecov` holds every executable line to one rule, in any language whose coverage tool writes LCOV, Cobertura, JaCoCo XML or a Go profile: it ran, or it carries an exemption with a reason; scope and markers come from the tool's own settings. `loomux check godot-suite` runs a Godot project's gdUnit4 suite headless in shards, optionally with Nano Coverage, and `loomux godot rescan` refreshes its class cache; the `gdscript` `test` and `coverage` lanes use them where the project ships the addons. `loomux check rules` holds a project to its own layer map (`[rules.layers]`): no edge from a layer to one it may not use, a test module for every source of a layer that asks for one, no source outside every layer, and no coverage instrumentation left in a commit; a project without `[rules]` gets no rules lane; gdscript projects now also run `gdformat --check` in lint. | [Configuration](docs/en/configuration.md#verify-check-chains--quality-gates), [layer map](docs/en/configuration.md#rules-the-layer-map), [CLI reference](docs/en/cli-reference.md#loomux-check-rules---root-path---cached) |
| **Code graph** | A local, deterministic graph of Go, Python, GDScript, C#, C++, Java, PHP, Rust, JavaScript, TypeScript, Vue, Svelte, HTML, CSS, SCSS, shell and SQL code that git does not ignore, JSX and TSX included, with JavaScript, TypeScript, Vue and Svelte resolving into each other and through the path aliases of `tsconfig.json`; Vue and Svelte components with their scripts and styles, whose templates reach the components they render, the functions their events run and the style rules of their classes; HTML pages with their inline scripts and styles, which reach their stylesheets and scripts, their classes the style rules and their `onclick` handlers the script functions, while a script reaches the elements of the pages that load it; SCSS mixins, functions and `@extend` across `@use`; shell scripts with the files they source or run and the functions they call there; SQL tables, views and routines with the foreign keys, queries and calls between them, verified with PostgreSQL, MySQL, SQLite and T-SQL; GDScript of Godot 3 and Godot 4 alike, with scenes, their signal connections and `uid://` paths, and C# and C++ code that scenes and GDScript reach over the bridges (C# methods, `[Signal]` delegates and `[GlobalClass]` classes; GDExtension classes, their bound methods and signals, and the node types and connections of a scene). `graph ask` ranks symbols by lexical relevance and Personalized PageRank, `callers`, `skeleton`, `grep` and `map` navigate it, and `blast` shows what a git diff reaches. `graph grep` searches every text file git does not ignore, not only the graph's files, through a trigram index beside the graph, and scans the same corpus when the index cannot narrow the pattern. | [CLI reference §6](docs/en/cli-reference.md#6-code-graph-engine-loomux-graph) |
| **Wiki and second brain** | Markdown wikis registered as areas of a repository, read page by page and searched through qmd (`brain search`), which you install separately. `reindex` rebuilds the catalogs, the link graph, which also holds the places in the repository that a page names in backticks or links, and the identity register, `reconcile` opens a review case for each wiki page whose source changed, and a human decides what a case changes (`cases`, `approve`). | [CLI reference §7](docs/en/cli-reference.md#7-second-brain--wiki-loomux-brain), [code references](docs/en/cli-reference.md#loomux-reindex---registry-path) |
| **MCP service** | `loomux serve` offers the `brain_*` and `graph_*` tools on the loopback, one token per channel (local or cloud). `loomux mcp` is the stdio bridge a host starts; it offers only the tools of the modules the project leaves on. | [CLI reference §8](docs/en/cli-reference.md#8-mcp-service--stdio-bridge-loomux-serve--loomux-mcp) |
| **Web interface** | `loomux ui` serves a local web interface on `127.0.0.1` behind a one-time login; a human starts it and the guard refuses it to an agent. A dashboard of tiles (projects, config proposals, waiting flow runs, review cases, index state, version) that the user arranges; a settings page per project and one for the machine that show every key with its value and origin and write a change only after its diff has been shown, including rules, agent proposals and the `llm_config` switch; a wizard that sets a project up in the stages of `loomux init`; a graph page per project that draws the code graph folded into directories beside the documents of its wiki area, with an edge from a document to the code it names, a search and filters by relation and confidence. The machine-wide `config.toml` also takes `[policy]` rules that apply in every project, and no project can lift them. | [CLI reference](docs/en/cli-reference.md#loomux-ui---no-browser), [Getting started](docs/en/getting-started.md#the-second-way-the-browser), [Configuration](docs/en/configuration.md#rules-for-every-project-policy) |
| **DeepSeek Harness plugins** | The profile bundle `dsh-loomux` serves `loomux graph grep` as the harness's `grep` tool, and `dsh-loomux-hooks` runs the project's loomux hooks natively in every DSH session: live write-barrier refusals, blocked tool results, turn-end steering, session context and watches on named files — the same rules as with Claude Code, with no bridge between. | [DSH hooks](docs/en/dsh-hooks.md) |
| **Flows** | Flows as data: a graph of nodes in TOML, run, paused at a gate for a human's answer, resumed and replayed from a journal (`flow run\|resume\|replay\|show\|list`). Gate and exit nodes run today; agent nodes are on the [roadmap](#roadmap). | [Flows](docs/en/flows.md) |
| **Compatibility matrix** | `loomux dev compat matrix\|run\|scout` runs every supported combination of Godot, Python, Go, .NET, C++, Java, PHP, Rust, Node (TypeScript, Vue, Svelte, HTML and CSS), Bash and SQL (sqlfluff) with its frameworks and tools for real on Linux and Windows (C++ and Bash on Linux only); a `release:major` pull request and any change to the list wait for it, and a weekly job opens an issue for each new upstream version the list lacks, probes alpha, beta and RC versions ahead without blocking anything, and reports listed versions past end of support. | [Supported versions](docs/en/support.md#verified-combinations) |
| **Worktree mirrors** (Windows only) | `worktree link\|unlink\|remove` put the directories a project names into its linked git worktrees as junctions and take them out again. | [CLI reference §5](docs/en/cli-reference.md#5-worktree-mirroring-loomux-worktree) |
| **Releases and self-update** | `loomux upgrade` takes the newest release of the binary's channel (stable or beta) through `gh`, checks it against `SHA256SUMS`, swaps the binary and switches the channel; `serve` does the same daily (a background service only on Windows), and `init` installs the first binary the same way. | [Installing loomux](docs/en/install.md#updates-and-channels) |

---

## Documentation

Guides and technical manuals are organized under [`docs/en/`](docs/en/):

| Guide | Description |
|---|---|
| 📦 **[Installing loomux](docs/en/install.md)** | Requirements, the Windows and Linux quickstarts, verifying a download, the machine-wide binary, updates and channels, Linux and macOS, and building from source. |
| 🚀 **[Getting Started](docs/en/getting-started.md)** | First-time setup: `loomux init`, checking the configuration and the setup, and wiring your agent harness (hooks for Claude Code and Antigravity, MCP for Cursor). |
| 🧭 **[Supported Languages and Versions](docs/en/support.md)** | Which languages loomux checks, what it runs for each (lint, types, test, coverage, code graph, layer map) and which versions that has been verified against, down to each verified combination of runtime, framework and tool. |
| ⚙️ **[Configuration Reference](docs/en/configuration.md)** | Complete reference for `.loomux/config.toml` (`[verify]`, `[policy]`, `[modules]`, `[commit]`, `[worktree]`, `[privacy]`, `[model]`, `[agent]`, `[flow]`). |
| 📖 **[CLI Reference Manual](docs/en/cli-reference.md)** | Comprehensive UNIX-style manual for all commands, flags, stdin JSON payloads, and exit codes. |
| 🪝 **[Hook Lifecycle & Integration](docs/en/hooks.md)** | Technical specification of the 4-phase hook lifecycle, host payload formats, and decoupled SSE event streaming. |
| 🧩 **[Native DSH Hooks](docs/en/dsh-hooks.md)** | Setup in a DeepSeek Harness profile, hook-file resolution, the seam table, and the failure behaviour of loomux hooks run natively in the harness. |
| 🏛️ **[Architecture & Concepts](docs/en/architecture.md)** | Deep dive into Andrej Karpathy's LLM OS, Google Knowledge Items (KI), AST GraphRank, and the Write Barrier Kernel. |
| 🔀 **[Flows](docs/en/flows.md)** | Flows as data: the folder format, roles and models, the catalog and overrides, contributing a flow, and why a gate is a human's. |
| 🏷️ **[Releases and Pull Requests](docs/en/releases.md)** | How a merged pull request becomes a release, beta releases, opening a pull request, and the maintainers' release setup. |
| ⏱️ **[Performance Benchmarks](docs/en/benchmarks.md)** | Chronological performance measurements with date, baseline and change, cold and warm. |
| 📊 **[Benchmark Matrix](docs/en/benchmarks/matrix.md)** | Open-source matrix across top languages with detailed reports per language and repository. |

---

## Roadmap

What loomux will gain next. *Priority* orders the rows (1 first); the roadmap sets it, and changing it is the user's decision.

### Coming

| Feature | What it brings | Depends on | Priority |
|---|---|---|---|
| **Fusion of tgrep and the code graph** | `graph grep` searches the whole search corpus through a trigram index (index states, counters, privacy channel). The DSH plugin `dsh-loomux` ships it as the `grep` tool: no fallback, and a failure never becomes an empty list. The first benchmark against tgrep found loomux 3–13 times slower on literal, alternation and `-i`; the cause was not loading the wiring file and the index but two serial walks per call and a full rebuild after any change. Now one parallel walk serves both freshness checks, a change to up to 200 files is answered from the index plus a read of those files (no rebuild), `loomux serve` rebuilds drifted graphs in the background, and `--trust-index` skips the walk. Measured on a tree of about 8500 files (Windows, median): literal 74 ms against 490 before, alternation 103–113 ms, `-i` 71–83 ms, a change to 20 files about 100 ms against 4 s, and with `--trust-index` literal and alternation as fast as tgrep (24 and 64–70 ms against 27 and 66–72 ms) and `-i` three times faster. The first call after a commit takes 65–91 ms, under the 108 ms target. Open: retire tgrep and `dsh-tgrep` (the human decides after the benchmark acceptance) | Search corpus with trigram index ✅ | — |
| **Syntax per version for Python and Godot** | The code graph gets a syntax test per maintained Python and Godot version, as Go already has one, and reads what each version adds to the language. Python comes first | Version breadth for Go ✅ | — |
| **Read barrier** | The guard also refuses reading a locked path, through `Read` and through shell commands that read; today its rules refuse writing only, the machine-wide ones included | — | 3 |
| **Flow runtime** | Flows as data: a graph of nodes in TOML, run, paused at a gate for a human's answer, resumed and replayed from a journal. Built: the folder format with its load check, the catalog, roles bound to models in `[agent]`, overlays, `[flow] default` and `overrides`, the guard rules for gate answers, run files and bundled flows, `loomux flow run\|resume\|replay\|show\|list` and the session-start notice of waiting runs ([Flows](docs/en/flows.md)). Gate, exit and agent nodes run; agent nodes go through the CLIs of Claude Code, Antigravity (`agy`) and qoder, and Strata through `claude` ([decision](docs/wiki/syntheses/modelladapter-ueber-die-cli.md)). Still open: `verify-until-green` as a data flow for the building blocks it still needs; it will also take a diagnosis run without a model (`run --no-model`) | Flow core without models ✅ | 4 |
| **API model adapters** | Agent nodes reach Claude and Gemini through their APIs as well: runs without an installed CLI, exact cost accounting, structured replies without a parser. loomux then runs the tool loop itself and has to hold the write barrier and the guard there, and to keep the keys somewhere | Flow runtime | — |
| **Parallel agent nodes** | Fan-out and join as a node kind: several agent nodes of one flow run at the same time. The number of agents at once is limited, with a default, configurable and switchable off | Flow runtime | — |
| **Flows over MCP** | `flow_list`, `flow_show`, `flow_run` (a run in a child process `serve` detaches, answering at once with the run number) and `flow_status` on the local channel, with a status file per run so that a cut-off run is seen and carried on; no tool answers a gate | Flow core without models ✅ | 4 |
| **Development cycle as the default flow** | From planning to the pull request: clarification, spec and plan, each checked by a fan of reviewer lenses, then per task research, test first, build, check chain, code review and rework, then docs, final review and commit. A human answers at fixed gates and whenever a model is stuck, and pushes | Flow runtime | 4 |
| **Community flows** | The development cycle is only the default. Built: the catalog under `flows/catalog/` with its contribution test (`go test ./flows` against a golden journal), `[flow] default` to pick the flow, overlays of single instructions and questions, and roles a project binds to its own models. Real runs of contributed flows with agent nodes use the CLI model adapters | Flow core without models ✅ | 4 |
| **Brain web app** | The second brain in the browser: markdown editor, ADR catalog, knowledge graph, the cross-area edges (`edges-cross.json`) and in the browser a page reader, full-text search and the review centre | Web interface ✅ | 5 |
| **Graph visualizer** | A 3D view and blast overlays: the graph page in 3D, the same view drawn by 3d-force-graph, which has the interface of the library the 2D page uses | Web interface ✅, Graph navigation ✅ | 5 |
| **Wiki pages for code over MCP** | A tool on the local channel answers which wiki pages describe a file or symbol, read from `code_refs` in `graph.json`, and a hint when a page cites code that a change touched | Graph page ✅ | — |
| **Skill suites and review** | Embedded best-practice rules per language (Go, Python, TypeScript, Rust); graph-aware review that reads `graph_blast` and checks ADR conformance; distributed through `.loomux/config.toml`, host folders, MCP prompts and the web UI | Blast radius of a diff ✅ | 5 |
| **Flow editor and Kanban** | Flows drawn, replayed and debugged as a graph in the web interface, in the same format as the flow files; a Kanban board that tracks agent loops, check lanes and subagents live | Web interface ✅, Flow runtime | 5 |
| **Dashboard with drag and drop** | The tiles of the dashboard move by drag and drop instead of the Up and Down buttons of the arrangement page; it needs JavaScript, which only the graph page has today | Web interface ✅ | 5 |
| **Batch save and folder browser in the web interface** | A settings page saves several changed keys with one diff and one write instead of one key at a time, and the setup wizard lets one pick a folder instead of typing its absolute path | Web interface ✅ | — |
| **Python source roots from a project file** | The Python resolver guesses where absolute imports start (the repository root, the directory above each top-level package, every `manage.py` directory); where a project file states the roots, it should be read instead. Whether `pyproject.toml` does is open: it states them only in tool-specific forms, if at all | — | — |
| **`verify.profiles` through `config set`** | `loomux config set verify.profiles… --propose` refuses the key as unknown, so the proposal path of this repository does not reach it | — | — |
| **A repository root as the wiki** | `[layout] wiki` refuses the root of a repository, so a wiki repository such as a pure wiki project has no wiki lane | — | — |
| **`dev bench cases` without a hook** | `dev bench cases` refuses a `settings.json` without hooks instead of writing only the extra cases | — | — |
| **Register revisions only from review** | The index run writes only births and renames into `_identities.tsv` and no longer raises the revision on every hash change, so two machines with the same history write the same rows into a versioned register; reconcile moves the hash of a register row that no page cites forward without raising its revision | — | — |
| **Register ids that are never removed** | `_identities.tsv` keeps every `doc_id`: aliases for a path, a tombstone for a file that is gone, `merge=union` for two branches; today a duplicate path is overwritten silently and a deleted file loses its row | — | — |
| **`reindex` from a linked worktree** | `reindex` resolves the area of a linked worktree through the common git directory and writes only that branch's register; today it always indexes the registered path | Register ids that are never removed | — |
| **The write barrier guards the register** | The barrier refuses every write to `_identities.tsv` in a registered area, through Write/Edit and through the shell; today an agent may edit it | — | — |
| **What a project needs at session start** | `hook session-start` warns when `core.hooksPath` does not point at the versioned hooks or the repository is not a work tree, and a project can hang its own steps into it; today a project such as `space` keeps its own session-start script beside loomux for those warnings, a recent-log excerpt and a per-worktree Godot `user://` | — | — |

### Maybe

| Feature | What it brings | Why only maybe |
|---|---|---|
| **Claude Mods adapter** | Seats the write barrier in a `tool.check` function hook ([claude-code#91870](https://github.com/anthropics/claude-code/issues/91870)) talking to a long-lived loomux over `$.mcp.call`: no spawn per call, an `ask` verdict and a rendered reason | Claude Code only; the exec hook stays the portable path |
| **Artefacts in the state directory** | A writable area keeps only its root catalog in its tree; `graph.json` and the catalogs per directory move to the state directory, and one step of the move clears the old ones from every area | Nothing asks for it yet, and the catalogs per directory are navigation inside the tree |
| **`reindex` commits the register** | `reindex` commits a change to the register through `internal/brain/vcs`, as `approve` does | No case asks for it yet; `reindex` writes without committing |

A pull request that starts, finishes, adds or drops roadmap work updates this
section and its German twin in [`README.de.md`](README.de.md#roadmap).

---

## Credits

The code graph, its ranking and the blast radius are inspired by [trailhq/Graft](https://github.com/trailhq/Graft); the ported parts and their MIT license are listed in [NOTICE.md](internal/notices/NOTICE.md).

---

## Licence

PolyForm Noncommercial License 1.0 (`LICENSE.md`).
