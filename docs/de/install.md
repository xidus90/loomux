# loomux installieren

[Übersicht](README.md) · [Ersteinrichtung](getting-started.md) →

loomux ist ein einziges Go-Binary ohne Python- oder Node-Laufzeit. Windows und Linux sind die getesteten Plattformen, und ein Team auf beiden teilt dieselben eingecheckten Host-Dateien; Release-Binaries gibt es auch für macOS, ungetestet, und einige Teile laufen nur unter Windows. Diese Seite behandelt, was du brauchst, wie du ein Release-Binary installierst und prüfst, wie es sich selbst aktualisiert, was unter Linux und macOS anders ist, wie du aus dem Quellcode baust und wie du die Version prüfst. Ist loomux installiert, führt dich die [Ersteinrichtung](getting-started.md) durch dein Projekt.

## Voraussetzungen

- **Windows (x64)** und **Linux (amd64)** sind die getesteten Plattformen; arm64 wird gebaut, aber nicht getestet. Was anders ist, und macOS, steht unter [Linux und macOS](#linux-und-macos).
- **[GitHub CLI](https://cli.github.com/)** (`gh`), angemeldet per `gh auth login`. Sie übernimmt den Download und später die Selbstaktualisierung.
- **Git** 2.31 oder neuer.
- **Go** 1.26 oder neuer, nur zum Bauen aus dem Quellcode (die Toolchain des Moduls ist go1.27.4).

## Schnellstart unter Windows

Führe das in PowerShell aus. Es lädt das neueste stabile Release mit `gh`, prüft es gegen `SHA256SUMS` und installiert es als `loomux.exe`:

```powershell
$bin = "$env:LOCALAPPDATA\loomux\bin"
New-Item -ItemType Directory -Force $bin | Out-Null
gh release download --repo xidus90/loomux --pattern 'loomux_*_windows_amd64.exe' --pattern SHA256SUMS --dir $bin --clobber
$exe = Get-ChildItem $bin -Filter 'loomux_*_windows_amd64.exe' | Select-Object -First 1
if (-not $exe) { throw 'download failed: see the gh error above' }
$want = ((Select-String -Path "$bin\SHA256SUMS" -Pattern $exe.Name -SimpleMatch).Line -split '\s+')[0]
if ((Get-FileHash $exe.FullName -Algorithm SHA256).Hash -eq $want) { Move-Item -Force $exe.FullName "$bin\loomux.exe"; Remove-Item "$bin\SHA256SUMS" } else { throw "checksum mismatch: $($exe.Name)" }
```

Ohne Tag lädt `gh release download` das neueste stabile Release. Der Vergleich mit `-eq` ignoriert die Groß- und Kleinschreibung, denn `Get-FileHash` liefert Großbuchstaben und `SHA256SUMS` Kleinbuchstaben.

Danach führst du das in einer beliebigen Sitzung in deinem eigenen Projekt aus (`cd <projekt>`):

```powershell
& "$env:LOCALAPPDATA\loomux\bin\loomux.exe" init
& "$env:LOCALAPPDATA\loomux\bin\loomux.exe" status
```

Liegt das Binary dort schon, lädt `init` kein zweites. Die vollen Pfade sind nötig, weil nichts den Ordner auf deinen `PATH` setzt. Willst du das, nimm ihn einmal in den Benutzer-`PATH` auf:

```powershell
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ";$env:LOCALAPPDATA\loomux\bin", 'User')
```

Das wirkt erst in einer neuen Sitzung. Der Einzeiler schreibt den Benutzer-`Path` als einfachen String (REG_SZ) und löst dabei `%VAR%`-Einträge auf; wer solche Einträge behalten will, ergänzt den Ordner lieber über „Umgebungsvariablen bearbeiten“. Weiter geht es mit der [Ersteinrichtung](getting-started.md).

## Schnellstart unter Linux

Führe das in einer POSIX-Shell aus. Es lädt das neueste stabile Release für deine Architektur mit `gh`, prüft es gegen `SHA256SUMS` und installiert es als `loomux.exe` (das Binary heißt auf jedem System so) im Zustandsverzeichnis, `$XDG_STATE_HOME/loomux/bin`, sonst `~/.local/state/loomux/bin`:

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

Danach führst du das in deinem eigenen Projekt aus (`cd <projekt>`):

```sh
"${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" init
"${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" status
```

Willst du `loomux` auf dem `PATH`, verlinke es aus einem Ordner, der dort liegt, etwa `ln -s "${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" ~/.local/bin/loomux`. Die Hook-Einträge hängen nie davon ab. Was sonst anders ist, steht unter [Linux und macOS](#linux-und-macos). Weiter geht es mit der [Ersteinrichtung](getting-started.md).

## Einen Download prüfen

Binaries gibt es auf der [Releases-Seite](https://github.com/xidus90/loomux/releases): `loomux_<version>_<os>_<arch>` für `windows/amd64` (`.exe`), `linux/amd64`, `linux/arm64`, `darwin/amd64` und `darwin/arm64`. Geprüft wird gegen `SHA256SUMS` aus demselben Release (beide Schnellstarts tun das für dich). Unter Linux, macOS oder in Git Bash:

```sh
sha256sum --check --ignore-missing SHA256SUMS
```

Neben ihnen trägt jedes Release `NOTICE.md`, ebenfalls in `SHA256SUMS` geführt: die Lizenz jedes fremden Teils im Binary — die Standardbibliothek von Go, jedes gelinkte Modul, jede gelinkte Grammatik von tree-sitter und die deutsche Worthäufigkeitstabelle unter CC BY-SA 4.0 samt ihren Quellen.

## Das maschinenweite Binary

MCP-Brücke und `loomux serve` laufen aus einem Binary je Rechner, unter Windows `%LOCALAPPDATA%\loomux\bin\loomux.exe`, unter Linux `$XDG_STATE_HOME/loomux/bin/loomux.exe` (sonst `~/.local/state/loomux/bin/loomux.exe`), das aus einem Release stammt und nie aus einem Checkout. Die Schnellstarts oben installieren es; lass den MCP-Eintrag darauf zeigen:

```powershell
claude mcp add loomux -s user -- "$env:LOCALAPPDATA\loomux\bin\loomux.exe" mcp --channel local
```

```sh
claude mcp add loomux -s user -- "${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" mcp --channel local
```

`loomux init` nimmt die ersten Schritte ab: Sein Teil `binary` holt das neueste Release an denselben Ort, wenn dort keines liegt, und sein Teil `mcp-json` schreibt die `.mcp.json` des Projekts, wenn der Nutzerbereich keinen Server `loomux` kennt (siehe die [CLI-Referenz](cli-reference.md#11-projekt-einrichten-loomux-init)).

## Updates und Kanäle

Danach hält `serve` das Binary aktuell: eine Minute nach dem Start und danach täglich holt es über `gh` das höchste Release des eigenen Kanals, prüft es gegen `SHA256SUMS` und seine `--version` und tauscht die Datei. Die nächste Brücke ersetzt den laufenden Dienst. `loomux upgrade` tut dasselbe von Hand, auch unter Linux (Release-Asset `loomux_<version>_linux_<arch>`); dass `serve` als Hintergrunddienst läuft, ist nur unter Windows zugesagt. Was der letzte Durchlauf fand, steht in `update.json` im Zustandsverzeichnis; der Sitzungsstart warnt, wenn `serve` woanders läuft oder der Durchlauf gescheitert ist.

Eine Maschine folgt dem Beta-Kanal, solange die Datei `channel` in ihrem Zustandsverzeichnis `beta` enthält: Sie nimmt jedes neuere Release, Beta oder stabil. Ohne die Markierung nimmt sie nur stabile Releases. `loomux upgrade --beta` nimmt das neueste Release samt Betas und setzt die Markierung; `--stable` nimmt das neueste stabile Release, auch wenn es älter ist als die laufende Beta, und löscht sie; `--version <x.y.z>` installiert genau diesen Tag, auch eine Beta oder einen Rückschritt. Ein Rückschritt hält nicht: `serve` hebt ihn innerhalb von 24 Stunden wieder auf. Ein Binary der Versionszählung vor 1.0.0 nimmt ohne die Markierung die Releases dieser Zählung und die stabilen, nie eine neue Beta, und steht unter jedem späteren Release.

## Linux und macOS

Release-Binaries gibt es für `linux/amd64`, `linux/arm64`, `darwin/amd64` und `darwin/arm64`, und sie entstehen aus demselben Code. Linux (amd64) wird getestet, arm64 nur gebaut: Der CI-Job `gate-linux` führt bei jedem Pull Request `go vet`, die gesamte Testsuite, einen Build und den Smoke-Test aus; die 100-%-Abdeckungsregel läuft nur am Windows-Tor. macOS wird weder getestet noch zugesagt; die Shell-Ausdrücke unten funktionieren dort sehr wahrscheinlich. Lade das Binary für dein System von der [Releases-Seite](https://github.com/xidus90/loomux/releases) und prüfe es wie oben beschrieben, oder nimm den [Schnellstart unter Linux](#schnellstart-unter-linux).

**Ein Satz Dateien für beide.** Ein Team, dessen Entwickler verschiedene Systeme nutzen, checkt dieselben `.claude/settings.json`, `.loomux/dsh/hooks.json`, `.mcp.json` und `.githooks/post-merge` ein, und jeder führt das eine `loomux init` aus.

- Das Zustandsverzeichnis ist unter Windows `%LOCALAPPDATA%\loomux`, unter Linux `$XDG_STATE_HOME/loomux`, sonst `~/.local/state/loomux`. Das Binary heißt auf jedem System `loomux.exe`, `<zustand>/bin/loomux.exe`; der eigene Build eines loomux-Checkouts liegt in `<zustand>/dev/<ordner>/`.
- Jeder Hook-Eintrag ruft `"${LOCALAPPDATA:-${XDG_STATE_HOME:-$HOME/.local/state}}/loomux/bin/loomux.exe" hook …`. Windows setzt `LOCALAPPDATA` immer, Linux nie; die Shell nimmt dort also das XDG-Zustandsverzeichnis. Die Einträge ignorieren `LOOMUX_STATE_DIR`, denn eine eingecheckte Datei kann kein Verzeichnis nennen, das nur eine Maschine hat; `init` lehnt es deshalb ab, das Binary zu installieren, solange `LOOMUX_STATE_DIR` woandershin zeigt.
- `.mcp.json` startet den MCP-Server über `git` mit einem Inline-Alias, der dasselbe Verzeichnis auflöst. Claude Code startet einen MCP-Server ohne Shell und verschachtelt `${…}` nicht (gemessen mit 2.1.332), also läuft die Suche in dem `sh`, das `git` mitbringt, auch unter Windows.
- `loomux init` schreibt die Formen, die frühere Versionen schrieben (`"${LOCALAPPDATA}/loomux/…"` in den Hook-Einträgen, der Befehl der `.mcp.json`, die pre-commit- und commit-msg-Hooks und der post-merge-Hook), auf diese um.
- Ein frischer Klon ohne das Binary blockiert nicht: Der Hook endet mit 127, und Claude Code sperrt einen Werkzeugaufruf nur bei 2. `loomux doctor` (Alias von `loomux status`) meldet `[!!]` für einen Eintrag, dessen Binary fehlt, nicht ausführbar ist oder außerhalb von Windows noch die ältere `${LOCALAPPDATA}`-Form hat, und endet trotzdem mit 0.

Nur unter Windows gibt es:

- Antigravity: `agy` startet seine Hooks über `cmd.exe` mit `%LOCALAPPDATA%`. Außerhalb von Windows schreibt `init` keine Antigravity-Einträge;
- `loomux serve` als Hintergrunddienst;
- die Worktree-Spiegel (Junctions).

Was sonst anders ist: Die Schreibschranke öffnet unter Linux neben `<temp>/claude/…` auch `<temp>/claude-<uid>/<projekt>/<sitzung>/scratchpad/`; ohne Registry nennt die Ablehnung des Wächters `loomux area add`.

## Aus dem Quellcode bauen

```sh
git clone https://github.com/xidus90/loomux.git
cd loomux
```

Für die Arbeit an loomux selbst, unter Windows und Linux gleich:

```sh
go run ./cmd/loomux init --yes   # baut bin/loomux.exe und schaltet die Git-Hooks scharf
```

Es legt außerdem eine Kopie des Builds in `<zustand>/dev/<ordner>/` ab, die die Hook-Einträge des Checkouts aufrufen (das Zustandsverzeichnis steht unter [Linux und macOS](#linux-und-macos)). Für ein einfaches Binary:

```sh
go build -o loomux ./cmd/loomux
```

`go install github.com/xidus90/loomux/cmd/loomux@latest` geht nicht, weil `go.mod` eine `replace`-Direktive hat.

## Die Version prüfen

```sh
loomux --version
# Ausgabe: loomux 1.0.0 (ein stabiles Release), loomux 1.1.0-beta.1 (eine Beta)
# oder loomux 0.0.0-dev (aus dem Quellcode gebaut)
```

Liegt der Ordner nicht auf deinem `PATH`, rufe das Binary mit vollem Pfad auf: `& "$env:LOCALAPPDATA\loomux\bin\loomux.exe" --version` unter Windows, `"${XDG_STATE_HOME:-$HOME/.local/state}/loomux/bin/loomux.exe" --version` unter Linux.

[Übersicht](README.md) · [Ersteinrichtung](getting-started.md) →
