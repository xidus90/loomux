# Installing loomux

[Overview](README.md) · [First-time setup](getting-started.md) →

loomux is one Go binary with no Python or Node runtime. Windows and Linux are the tested platforms, and a team on both shares the same checked-in host files; release binaries exist for macOS as well, untested, and a few parts work only on Windows. This page covers what you need, how to install and verify a release binary, how it updates itself, what is different on Linux and macOS, how to build from source, and how to check the version. Once loomux is installed, [First-time setup](getting-started.md) takes it into your project.

## Requirements

- **Windows (x64)** and **Linux (amd64)** are the tested platforms; arm64 is built but not tested. See [Linux and macOS](#linux-and-macos) for what differs and for macOS.
- **[GitHub CLI](https://cli.github.com/)** (`gh`), logged in with `gh auth login`. It does the download and, later, the self-update.
- **Git** 2.31 or newer.
- **Go** 1.26 or newer, only for building from source (the module's toolchain is go1.27.4).

## Windows quickstart

Run this in PowerShell. It downloads the newest stable release with `gh`, checks it against `SHA256SUMS` and installs it as `loomux.exe`:

```powershell
$bin = "$env:LOCALAPPDATA\loomux\bin"
New-Item -ItemType Directory -Force $bin | Out-Null
gh release download --repo xidus90/loomux --pattern 'loomux_*_windows_amd64.exe' --pattern SHA256SUMS --dir $bin --clobber
$exe = Get-ChildItem $bin -Filter 'loomux_*_windows_amd64.exe' | Select-Object -First 1
if (-not $exe) { throw 'download failed: see the gh error above' }
$want = ((Select-String -Path "$bin\SHA256SUMS" -Pattern $exe.Name -SimpleMatch).Line -split '\s+')[0]
if ((Get-FileHash $exe.FullName -Algorithm SHA256).Hash -eq $want) { Move-Item -Force $exe.FullName "$bin\loomux.exe"; Remove-Item "$bin\SHA256SUMS" } else { throw "checksum mismatch: $($exe.Name)" }
```

Without a tag, `gh release download` takes the newest stable release. The comparison with `-eq` ignores case, because `Get-FileHash` prints upper case and `SHA256SUMS` holds lower case.

Then run this in any session, in your own project (`cd <project>`):

```powershell
& "$env:LOCALAPPDATA\loomux\bin\loomux.exe" init
& "$env:LOCALAPPDATA\loomux\bin\loomux.exe" status
```

If the binary already stands there, `init` does not download a second one. The full paths are needed because nothing puts the folder on your `PATH`. If you want that, add it to your user `PATH` once:

```powershell
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ";$env:LOCALAPPDATA\loomux\bin", 'User')
```

This takes effect in a new session. The one-liner writes the user `Path` as a plain string (REG_SZ) and so expands any `%VAR%` entries in it; if you want to keep such entries, add the folder through "Edit environment variables" instead. Next comes [First-time setup](getting-started.md).

## Linux quickstart

Run this in a POSIX shell. It downloads the newest stable release for your architecture with `gh`, checks it against `SHA256SUMS` and installs it as `loomux.exe` (the binary has that name on every platform) in the state directory, `$XDG_STATE_HOME/loomux/bin`, else `~/.local/state/loomux/bin`:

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

Then run this in your own project (`cd <project>`):

```sh
"${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" init
"${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" status
```

If you want `loomux` on your `PATH`, link it from a folder that is there, for instance `ln -s "${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" ~/.local/bin/loomux`. The hook entries never depend on it. [Linux and macOS](#linux-and-macos) says what else differs. Next comes [First-time setup](getting-started.md).

## Verifying a download

Download a binary from the [Releases page](https://github.com/xidus90/loomux/releases): `loomux_<version>_<os>_<arch>` for `windows/amd64` (`.exe`), `linux/amd64`, `linux/arm64`, `darwin/amd64` and `darwin/arm64`. Verify it against `SHA256SUMS` from the same release (both quickstarts do this for you). On Linux, macOS or in Git Bash:

```sh
sha256sum --check --ignore-missing SHA256SUMS
```

Beside them every release carries `NOTICE.md`, listed in `SHA256SUMS` as well: the licence of every third-party part the binary carries — Go's standard library, each linked module, each tree-sitter grammar it links, and the German word-frequency table under CC BY-SA 4.0 with its sources.

## The machine-wide binary

The MCP bridge and `loomux serve` run from one binary per machine, `%LOCALAPPDATA%\loomux\bin\loomux.exe` on Windows and `$XDG_STATE_HOME/loomux/bin/loomux.exe` (else `~/.local/state/loomux/bin/loomux.exe`) on Linux, taken from a release and never from a checkout. The quickstarts above install it; point the MCP entry at it:

```powershell
claude mcp add loomux -s user -- "$env:LOCALAPPDATA\loomux\bin\loomux.exe" mcp --channel local
```

```sh
claude mcp add loomux -s user -- "${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" mcp --channel local
```

`loomux init` takes over the first steps: its part `binary` puts the newest release at the same place when none stands there, and its part `mcp-json` writes the project's `.mcp.json` when the user scope has no server `loomux` (see the [CLI reference](cli-reference.md#11-project-setup-loomux-init)).

## Updates and channels

From then on `serve` keeps the binary current: a minute after it starts and daily after that it takes the highest release of the binary's own channel through `gh`, checks it against `SHA256SUMS` and its `--version`, and swaps the file. The next bridge replaces the running service. `loomux upgrade` does the same by hand, on Linux too (release asset `loomux_<version>_linux_<arch>`); that `serve` runs as a background service is promised on Windows only. What the last pass found is in `update.json` in the state directory; session start warns when `serve` runs from anywhere else or the pass failed.

A machine follows the beta channel while the file `channel` in its state directory holds `beta`: it takes every newer release, beta or stable. Without the marker it takes only stable releases. `loomux upgrade --beta` takes the newest release including betas and sets the marker; `--stable` takes the newest stable release, even if it is older than the running beta, and clears it; `--version <x.y.z>` installs exactly that tag, a beta or a downgrade included. A downgrade does not hold: `serve` lifts it within 24 hours. A binary of the version count before 1.0.0 without the marker takes the releases of that count and the stable ones, never a new beta, and ranks below every later release.

## Linux and macOS

Release binaries exist for `linux/amd64`, `linux/arm64`, `darwin/amd64` and `darwin/arm64`, and they are built from the same code. Linux (amd64) is tested, arm64 is built only: the CI job `gate-linux` runs `go vet`, the whole test suite, a build and the smoke test on every pull request; the 100% coverage rule runs at the Windows gate only. macOS is not tested and not promised; the shell expressions below very likely work there. Download the binary for your system from the [Releases page](https://github.com/xidus90/loomux/releases) and verify it as described above, or use the [Linux quickstart](#linux-quickstart).

**One set of files for both.** A team whose developers use different systems checks in the same `.claude/settings.json`, `.loomux/dsh/hooks.json`, `.mcp.json` and `.githooks/post-merge`, and every developer runs the one `loomux init`.

- The state directory is `%LOCALAPPDATA%\loomux` on Windows and `$XDG_STATE_HOME/loomux`, else `~/.local/state/loomux`, on Linux. The binary is `loomux.exe` on every platform, `<state>/bin/loomux.exe`; the own build of a loomux checkout lies in `<state>/dev/<folder>/`.
- Every hook entry calls `"${LOCALAPPDATA:-${XDG_STATE_HOME:-$HOME/.local/state}}/loomux/bin/loomux.exe" hook …`. Windows always sets `LOCALAPPDATA` and Linux never does, so the shell takes the XDG state directory there. The entries ignore `LOOMUX_STATE_DIR`, since a checked-in file cannot name a directory only one machine has; `init` therefore refuses to install the binary while `LOOMUX_STATE_DIR` points elsewhere.
- `.mcp.json` starts the MCP server through `git` with an inline alias that resolves the same directory. Claude Code starts an MCP server without a shell and does not nest `${…}` (measured with 2.1.332), so the lookup runs in the `sh` that `git` brings, on Windows too.
- `loomux init` rewrites the forms earlier versions wrote (`"${LOCALAPPDATA}/loomux/…"` in the hook entries, the `.mcp.json` command, the pre-commit and commit-msg hooks and the post-merge hook) to these.
- A fresh clone without the binary does not block: the hook exits with 127, and Claude Code stops a tool call only on 2. `loomux doctor` (alias of `loomux status`) reports `[!!]` for an entry whose binary is missing or not executable, or still in the older `${LOCALAPPDATA}` form away from Windows, and still exits 0.

Only on Windows:

- Antigravity: `agy` runs its hooks through `cmd.exe` with `%LOCALAPPDATA%`. Off Windows `init` writes no Antigravity entries;
- `loomux serve` as a background service;
- the worktree mirrors (junctions).

What else differs: the write barrier also opens `<temp>/claude-<uid>/<project>/<session>/scratchpad/` on Linux, beside `<temp>/claude/…`; without a registry the guard's refusal names `loomux area add`.

## Building from source

```sh
git clone https://github.com/xidus90/loomux.git
cd loomux
```

For work on loomux itself, on Windows and Linux alike:

```sh
go run ./cmd/loomux init --yes   # builds bin/loomux.exe and arms the git hooks
```

It also places a copy of the build in `<state>/dev/<folder>/`, which the hook entries of the checkout call (see [Linux and macOS](#linux-and-macos) for the state directory). For a plain binary:

```sh
go build -o loomux ./cmd/loomux
```

`go install github.com/xidus90/loomux/cmd/loomux@latest` does not work, because `go.mod` has a `replace` directive.

## Checking the version

```sh
loomux --version
# Output: loomux 1.0.0 (a stable release), loomux 1.1.0-beta.1 (a beta)
# or loomux 0.0.0-dev (built from source)
```

If the folder is not on your `PATH`, call the binary by its full path: `& "$env:LOCALAPPDATA\loomux\bin\loomux.exe" --version` on Windows, `"${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" --version` on Linux.

[Overview](README.md) · [First-time setup](getting-started.md) →
