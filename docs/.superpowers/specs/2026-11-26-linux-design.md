# Linux als Plattform: Hooks, MCP, Tests und CI

Stand 2026-11-26, Grundlage loomux v1.29.4.

## Warum

Ein Bericht aus einer Linux-Sandbox zeigte: Unter Linux greift loomux nicht.
Die Hook-Einträge rufen `${LOCALAPPDATA}/loomux/bin/loomux.exe`, unter Linux
wird daraus `/loomux/bin/loomux.exe`, der Hook endet mit 127, und Claude Code
sperrt nur bei 2. Policy und Schreibsperre sind still aus, `loomux doctor`
meldet trotzdem `[OK]`. Die CI baut Linux nur und testet es nicht; im
Container (golang:1.27.4, uid 1000) schlagen 30 Tests in 14 Paketen fehl.

Ziel: Ein Team, in dem Entwickler verschiedene Betriebssysteme nutzen, teilt
dieselben eingecheckten Dateien (`.claude/settings.json`, `.mcp.json`,
`.githooks/post-merge`), und loomux funktioniert bei jedem nach dem einen
`loomux init`, das er ohnehin ausführt, ohne weiteren Aufwand.

## Ziele

1. Die eingecheckten Einträge rufen auf Windows und Linux dasselbe Binary am
   Ort `config.StateDir()/bin/loomux.exe`.
2. `init`, `install`, `upgrade` laufen unter Linux.
3. `doctor` prüft, ob der Hook-Befehl wirklich ein ausführbares Binary trifft.
4. Der Guard nennt bei fehlender Registry `loomux area add`.
5. Der Scratchpad unter Linux (`<temp>/claude-<uid>/…`) ist offen.
6. Dateinamen werden auf 255 Bytes gekürzt, nicht auf Zeichen.
7. `go test ./...` ist unter Linux grün; die CI testet Linux, zuerst nicht
   blockierend, im selben PR scharf, sobald grün.
8. Der Smoke-Test deckt die Befunde 1–4 unter Linux ab.

## Nicht-Ziele

- Antigravity unter Linux: `agy` startet Hooks über `cmd.exe` mit
  `%LOCALAPPDATA%`. `init` lässt Antigravity unter Linux aus und sagt das.
- Der Dienst `loomux serve` als Hintergrunddienst unter Linux (heute
  Windows-only, bleibt so).
- macOS. Die Ausdrücke unten funktionieren dort vermutlich mit, geprüft und
  zugesagt wird es nicht.
- 100 % Coverage unter Linux: Die Coverage-Lane bleibt am Windows-Gate. Unter
  Linux laufen Build, Vet und Tests.

## Anti-Ziele

- Ein frischer Klon ohne `init` darf nicht blockieren (AGENTS.md: die Hooks
  tun dann nichts). Ein fehlendes Binary bleibt also Exit 127, nicht 2;
  sichtbar macht es `doctor` und `session-start`, soweit es läuft.
- Keine Datei, die je Betriebssystem unterschiedlich eingecheckt werden muss.

## Ansätze

Betrachtet (mit dem Nutzer):

1. **Portabler Shell-Ausdruck** in jedem Eintrag, der das Statusverzeichnis
   je Plattform auflöst. Gewählt.
2. Eingechecktes Startskript `.claude/loomux-hook.sh`: eine Datei und ein
   Shell-Start mehr je Werkzeugaufruf.
3. Hooks je Maschine in `settings.local.json`: bricht mit dem eingecheckten
   Modell.

Für `.mcp.json` trägt Ansatz 1 nicht: Claude Code startet den Server ohne
Shell und verschachtelt `${…}` nicht (gemessen mit 2.1.332:
`${NOPE_X:-${HOME}/zz}` wird zu `${NOPE_X}/zz}`). Verworfen wurden eine lokale
Überschreibung je Linux-Maschine (`claude mcp add --scope local`) und ein
Aufschub; der Nutzer verlangt eine Variante, die bei gemischten Teams ohne
Mehraufwand läuft. Gewählt: **ein `git`-Alias inline** (unten). `git` ist auf
jeder Entwicklermaschine, bringt unter Windows sein `sh` mit, und der Alias
schreibt `$VAR` ohne Klammern, die Claude Code nicht anfasst.

## Entwurf

### Auflösung des Statusverzeichnisses in der Shell

Dieselbe Reihenfolge wie `defaultStateDir`
(`internal/config/registry.go`): `LOCALAPPDATA`, sonst `XDG_STATE_HOME`,
sonst `$HOME/.local/state`; darunter `loomux/`. Unter Windows ist
`LOCALAPPDATA` immer gesetzt, unter Linux nie.

### Hook-Einträge (`internal/setup/hostfile/table.go`)

```
Canonical = "${LOCALAPPDATA:-${XDG_STATE_HOME:-$HOME/.local/state}}/loomux/bin/loomux.exe"
Checkout  = "${LOCALAPPDATA:-${XDG_STATE_HOME:-$HOME/.local/state}}/loomux/dev/$(basename "${CLAUDE_PROJECT_DIR}")/loomux.exe"
```

Das Binary heißt auch unter Linux `loomux.exe`, damit `Canonical`
(`selfupdate.Canonical`), `swap` und die Einträge einen Namen behalten.
`merge.go` erkennt die alte Form (`"${LOCALAPPDATA}/…"`) als eigene und ersetzt
sie beim nächsten `init`; `Owned` bleibt am Programmnamen.

### `.mcp.json` (`internal/setup/mcpjson.go`)

```json
{"command": "git",
 "args": ["-c", "alias.loomux-run=!f(){ d=$LOCALAPPDATA; [ -n \"$d\" ] || d=$XDG_STATE_HOME; [ -n \"$d\" ] || d=$HOME/.local/state; exec \"$d/loomux/bin/loomux.exe\" \"$@\"; }; f",
          "loomux-run", "mcp", "--channel", "local"]}
```

Unter Windows gemessen: der Alias liefert `loomux 1.29.4`, aus Git Bash und
aus PowerShell. Die bisherige Form (`command: "${LOCALAPPDATA}/…"`) erkennt
`init` als eigene und ersetzt sie. Ein MCP-Rundlauf über stdio wird unter
Windows und im Linux-Container nachgewiesen.

### Post-merge-Hook (`internal/brain/maintenance/mergehook.go`)

Die Zeile ruft denselben Ausdruck wie `Canonical`. Bestehende Hooks erkennt
die Marke `HookMarker`; `hook install` ersetzt den alten Text.

### Plattformsperren aufheben

- `selfupdate.Install` und `run` laufen unter Linux (Asset `loomux_<v>_linux_<arch>`
  gibt es schon; `swap` per Rename funktioniert unter Linux über ein laufendes
  Binary).
- `init`s `installStep` vergleicht `config.StateDir()` mit dem, was der
  Ausdruck oben ergibt (Go-Gegenstück der Shell-Auflösung), statt mit
  `LOCALAPPDATA`. `movedStateDir` nennt den Ausdruck.
- `setup/facts.go` und `setup/plan.go`: Pfade und Texte über
  `config.StateDir()`/den Ausdruck statt `LOCALAPPDATA`.
- Antigravity: unter Linux keine Einträge, eine Notiz im Plan.

### `doctor` (`internal/hooks/status.go`)

Zusätzlich zu „Eintrag vorhanden": Das Programm des Eintrags wird mit der
Go-Auflösung aufgelöst und muss eine ausführbare Datei sein. Sonst
`[!!] <event>: entry calls <pfad>, which does not exist; run loomux init`.

### Guard

- Registry fehlt (`os.ErrNotExist`): die Ablehnung hängt an
  `; register this checkout with "loomux area add"` an.
- Scratchpad (`internal/brain/guard/scratchpad.go`): Basen `<temp>/claude`
  und, außer unter Windows, `<temp>/claude-<uid>`.

### Dateinamen (`internal/brain/convert`)

Kürzung auf höchstens 255 Bytes einschließlich Endung, an einer
Rune-Grenze. Unter Windows ergibt das für ASCII dasselbe; der Test erwartet
plattformunabhängig die Byte-Grenze.

### Tests

Jeder der 30 fehlschlagenden Tests wird eingeordnet:

- **Windows-Semantik** (Laufwerksbuchstaben, `.cmd`-Shims, `0444` verbietet
  Ersetzen, `<` im Namen): `if runtime.GOOS != "windows" { t.Skip(<grund>) }`
  oder ein Linux-Gegenstück, wo das Verhalten dort eine eigene Zusage hat.
- **Testannahme** (Backslash in erwarteten Texten der aufgezeichneten Fälle,
  `{{WORLD}}`-Normalisierung, `/proc/self`): plattformneutral machen.
- **Echter Fehler**: im Code beheben (oben).

Die Einordnung je Test steht im Plan.

### CI (`.github/workflows/ci.yml`, `ci/`)

`build-linux` wird `gate-linux`: `go vet`, `go test ./...`, Build, Smoke.
Erst mit `continue-on-error: true`; sobald grün, im selben PR ohne. Die
Coverage-Lane bleibt am Windows-Gate. Der Kommentar über dem Job wird
angepasst.

### Smoke (`ci/smoke.sh`)

Ein Linux-Abschnitt in einem Wegwerf-Repo mit eigenem `XDG_STATE_HOME`:
`init --yes` (ohne Netz: Binary vorher an den kanonischen Ort gelegt), dann
- der Hook-Befehl aus `.claude/settings.json` per `sh -c` mit einem
  Write-Envelope außerhalb jeder Area endet mit 2 (Befund 1),
- `doctor` meldet nach Löschen des Binarys den Fehler (Befund 2),
- vor `area add` nennt die Ablehnung `loomux area add` (Befund 3),
- ein Write nach `<temp>/claude-<uid>/p/s/scratchpad/x` endet mit 0 (Befund 4).

### Dokumentation

README (en/de): Plattformen, Linux-Installation; Roadmap: Linux-Zeile, falls
vorhanden, raus; `docs/en|de` zu Hooks und Installation; AGENTS.md
(`Commands`-Abschnitt nennt `%LOCALAPPDATA%`); CI-Kommentar.

## Release

`release:major`: Die Hook-Befehle und `.mcp.json` ändern ihre Form
(Hook-Protokoll und Konfiguration der Hosts). Alte Einträge rufen weiter
das Windows-Binary; `init` migriert sie.

## Dem Bauenden überlassen

- Wo die Go-Auflösung des Shell-Ausdrucks lebt (`config` liegt nahe).
- Wie `init` ohne Netz im Smoke-Test zum Binary kommt.
- Genaue Texte der Meldungen.
