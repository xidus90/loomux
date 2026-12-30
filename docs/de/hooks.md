# Loomux Hook-Lebenszyklus & Host-Integration

Dieses Dokument beschreibt den Lebenszyklus der Hook-Ausführung, die Nutzlast-Spezifikationen für verschiedene Agenten-Harnesses und die entkoppelte Ereignisstrom-Architektur.

---

## 1. Der Hook-Lebenszyklus

Loomux fängt Agenten-Interaktionen vor einem Werkzeug, danach und am Rundenende ab (Sitzungs- und Subagenten-Hooks: Abschnitt 8):

```mermaid
sequenceDiagram
    autonumber
    actor Dev as Entwickler / Prompt
    participant Host as Agenten-Harness (Claude / Antigravity)
    participant Pre as loomux hook pre-tool-use
    participant Post as loomux hook post-tool-use
    participant Stop as loomux hook stop
    participant Journal as events.jsonl (geplant, W1)

    Dev->>Host: Prompt übergeben
    Host->>Host: Plant Werkzeug-Aufruf

    rect rgb(240, 248, 255)
    Note over Host,Pre: Phase 1: Pre-Tool Prüfung (<35ms)
    Host->>Pre: Tool-Payload übergeben (stdin)
    Pre->>Pre: Prüft Policy & globale Schreibschranke
    alt Verbotener Pfad oder Befehl
        Pre-->>Host: Exit 2 + Ablehnung (stderr Begründung)
    else Erlaubt
        Pre--)Journal: Geplant (W1): Ereignis anhängen
        Pre-->>Host: Exit 0 (Ausführung gestattet)
    end
    end

    Host->>Host: Führt Werkzeug aus (Datei-Edit / Befehl)

    rect rgb(255, 250, 240)
    Note over Host,Post: Phase 2: Post-Tool-Prüflanes (Abschnitt 5)
    Host->>Post: Ergebnis & geänderte Pfade (stdin)
    Post->>Post: Lanes des Profils edit über die geänderte Datei fahren (Budget 50 s)
    Post->>Post: Blast-Monitor: direkte Aufrufer geänderter Go-Symbole, nur wenn keine Lane rot ist (Abschnitt 5)
    Post--)Journal: Geplant (W1): Ereignis anhängen
    Post-->>Host: Exit 0, oder Exit 2, wenn eine scharfe Lane scheitert, eine Lane in Probe nie (Abschnitt 5)
    end

    rect rgb(245, 255, 245)
    Note over Host,Stop: Phase 3: Rundenende-Verifikation (Abschnitt 8)
    Host->>Stop: Runde beendet (stdin)
    Stop->>Stop: Befunde der Subagenten zustellen, dann das Profil stop über das Geänderte fahren
    alt Eine scharfe Lane rot, oder Befunde von Subagenten zugestellt
        Stop-->>Host: Exit 2 + rote Lanes und Befunde auf stderr (Runde anhalten)
    else Nichts Neues, alle Lanes grün, oder nur Lanes in Probe rot
        Stop-->>Host: Exit 0 (Runde endet)
    else Das Tor konnte nicht urteilen (Budget aufgebraucht, nichts geprüft, Ladefehler)
        Stop-->>Host: Exit 1 (Runde endet, Grund auf stderr)
    end
    end
```

---

## 2. Host-Nutzlastformate

Loomux normalisiert die Payloads der unterstützten Agenten-Hosts automatisch.

### A. Claude Code
Claude Code übergibt Standard-Tool-Call-Objekte auf `stdin`:

```json
{
  "tool_name": "Write",
  "tool_input": {
    "file_path": "C:/Projekte/loomux/.env"
  }
}
```

Für Shell-Befehle (`Bash`):
```json
{
  "tool_name": "Bash",
  "tool_input": {
    "command": "git push origin main"
  }
}
```

### B. Google Antigravity
Antigravity kapselt Werkzeugaufrufe in camelCase-Strukturen:

```json
{
  "toolCall": {
    "name": "write_to_file",
    "args": {
      "TargetFile": "C:/Projekte/loomux/.env",
      "CodeContent": "SECRET_KEY=12345"
    }
  }
}
```

Für Shell-Befehle (`run_command`):
```json
{
  "toolCall": {
    "name": "run_command",
    "args": {
      "CommandLine": "git push origin main"
    }
  }
}
```

Loomux verarbeitet beide Varianten nativ und überführt sie intern in eine einheitliche Repräsentation (`tool`, `input`).

---

## 3. Die entkoppelte Ereignisstrom-Architektur

Eine gefährliche Fehlerquelle in Agenten-Werkzeugen sind synchrone HTTP-Aufrufe oder IPC-Sockets von Hooks zu einem Hintergrunddienst. Dies erzeugt untragbare Latenzen (>10ms) und führt zum Komplettausfall, wenn der Hintergrunddienst abstürzt.

Loomux garantiert vollständige Entkopplung über ein **Append-Only Datei-Journal**:

> **Geplant (Stufe W1).** Noch schreibt kein Hook das Journal, und `loomux serve`
> liest nichts mit; die Entkopplung selbst gilt schon heute: `internal/hooks`
> verlinkt nichts aus `serve`, was ein Test über den Importgraphen festhält.
> Stand: [Roadmap](../../README.de.md#roadmap).

```
Hook-Prozess (loomux hook pre/post-tool-use)
   │
   └── Schreibt einzelne JSON-Zeile (O_APPEND, <0,2ms)
       │
       ▼
.loomux/state/journal/events.jsonl
       │
       ▲
       └── Hintergrund-Tailing-Routine (Inotify / Stat-Polling)
           │
   ┌───────┴────────────────────────┐
   ▼                                ▼
loomux serve                   Verbundene Browser
(Root Gateway)                 (SSE /api/events)
```

1. **Null-Overhead beim Schreiben**: Hooks hängen Ereignisse direkt über Filedeskriptoren in `<0,2ms` an.
2. **Crash-Resistenz**: Läuft `loomux serve` nicht, arbeiten die Hooks ohne jede Beeinträchtigung weiter.
3. **Live-Synchronisation**: Läuft `loomux serve`, liest es neue Zeilen aus `events.jsonl` fortlaufend aus und streamt sie per Server-Sent Events (SSE) live an das Web OS Dashboard und das Kanban-Board.

---

## 4. Ablehnungs-Umschläge & Diagnose

Wird eine Aktion durch `loomux hook pre-tool-use` abgewiesen, gibt Loomux Folgendes aus:

### 1. `stdout` JSON-Envelope (für den Agenten-Host)
```json
{
  "decision": "deny",
  "reason": "loomux policy refused this tool call:\n  - secrets are not written by an agent",
  "hookSpecificOutput": {
    "hookEventName": "PreToolUse",
    "permissionDecision": "deny",
    "permissionDecisionReason": "loomux policy refused this tool call:\n  - secrets are not written by an agent"
  }
}
```

Der Umschlag steht auf einer Zeile; `decision` und `reason` auf oberster Ebene
sind die ältere Hook-Schreibweise und bleiben neben `hookSpecificOutput`
stehen. Die Ablehnung trägt der Exit-Code, ob ein Host das eine oder das andere
liest oder nicht.

### 2. `stderr` Klartext (für Terminal & Logs)
```text
loomux policy refused this tool call:
  - secrets are not written by an agent
```

### 3. Exit-Code: `2`
Exit-Code 2 signalisiert dem Agenten-Harness unmissverständlich, dass die Aktion verboten wurde und nicht mit denselben Parametern wiederholt werden darf.

---

## 5. Die post-edit-Lanes je Sprachstack

`loomux hook post-tool-use` liest den bearbeiteten Pfad aus der Nutzlast
(`file_path`, sonst `notebook_path`), bestimmt den Stack, zu dem die Endung
gehört, und fährt die Lanes des Profils `edit` (vorgegeben `lint` und `types`)
für diesen Stack — nur, wenn der Stack aktiv ist: im Projekt an seinen
Markerdateien erkannt (`go.mod`, `pyproject.toml`, `Cargo.toml`,
`project.godot`, `tsconfig.json` neben `package.json`, …) oder in
`[verify.<stack>]` mit einem Befehl versehen. Die Lanes kommen aus den Presets
und `[verify]`, wie die
[Konfiguration](configuration.md#verify-prüfketten--quality-gates) sie
beschreibt; hat eine Lane eine `on_file`-Form, läuft diese, sonst ihre
`commands`. Die Lanes laufen nebeneinander, jeder Befehl als argv ohne Shell.
Eine scheiternde Lane beendet den Hook mit Exit 2 und ihrer Ausgabe auf
stderr, es sei denn, die Lane ist in Probe (unten).

Mit einer `.loomux/armed.toml` (siehe
[Konfiguration](configuration.md#schonfrist-je-lane-loomuxarmedtoml)) hält
eine rote Lane in Probe die Bearbeitung nicht an: Der Hook endet mit Exit 0.
Ihr Befund, mit `(probation)` gekennzeichnet, geht über den Kontextkanal des
Wirts an den Agenten — bei Claude Code `hookSpecificOutput.additionalContext`,
bei Antigravity `injectSteps` —, weil bei Exit 0 niemand `stderr` liest. Eine
scharfe rote Lane blockiert wie bisher.

Die Presets, wie `loomux status` sie auflistet (`{file}` ist die bearbeitete
Datei, relativ zu ihrem Bereich):

| Stack | Endungen | `lint` | `types` |
|---|---|---|---|
| Go | `.go` | `go vet ./...`, `loomux check gofmt {file}` | — |
| Python | `.py` | `uvx ruff check . --output-format=concise` | `uv run --with mypy mypy --no-error-summary --no-pretty --exclude-gitignore .`; stattdessen `uv run pyright`, wo `pyrightconfig.json` oder `[tool.pyright]` steht, `uv run mypy --no-error-summary --no-pretty`, wo mypy konfiguriert ist |
| GDScript | `.gd` | `uvx --python <3.15 --with setuptools<81 --from gdtoolkit gdlint {file}` | — |
| C / C++ | `.c`, `.h`, `.cc`, `.cpp`, `.cxx`, `.hpp` | `clang-format --dry-run --Werror {file}` | `cmake --build build --parallel` |
| TypeScript / JavaScript | `.ts`, `.tsx`, `.js`, `.jsx` | `npx eslint --cache {file}`; stattdessen `npx biome check {file}`, wo `biome.json` liegt | `npx tsc --noEmit`; stattdessen `npx vue-tsc --noEmit`, wo `package.json` `vue-tsc` nennt |
| Vue | `.vue` | `npx eslint --cache {file}`; stattdessen `npx biome check {file}`, wo `biome.json` liegt | `npx vue-tsc --noEmit`; stattdessen `npx vue-tsc --build`, wo `tsconfig.app.json` liegt |
| Svelte | `.svelte` | `npx eslint --cache {file}`; stattdessen `npx biome check {file}`, wo `biome.json` liegt | `npx svelte-check`; mit `--tsconfig ./tsconfig.app.json`, wo diese Datei neben `tsconfig.json` liegt |
| CSS | `.css`, `.scss`, `.sass`, `.less` | stylelint auf `{file}`, das des Projekts oder 18.0.0 über `npx --yes`; ohne Konfiguration des Projekts mit der Vorgabe von loomux, stylelint-config-standard-scss, und für `.sass` und `.less` keines ([Konfiguration](configuration.md#platzhalter)) | — |
| HTML | `.html`, `.htm` | html-validate auf `{file}` mit `--preset standard`, das des Projekts oder 11.21.1 über `npx --yes`; stattdessen htmlhint (das des Projekts oder 1.9.2), wo `.htmlhintrc` liegt | — |
| Shell | `.sh`, `.bash`, `.zsh` | `shellcheck -x -P SCRIPTDIR {file}` | — |
| SQL | `.sql` | `uvx sqlfluff lint {file}`, wo eine sqlfluff-Konfiguration einen Dialekt nennt | — |
| Rust | `.rs` | `cargo fmt --check -- {file}` (prüft das ganze Crate oder den Workspace, nicht nur `{file}`) | `cargo check --workspace --all-targets` |
| Wiki | `.md` im Bündel | die Prüfung von `loomux lint <datei>`, im Prozess des Hooks selbst | — |
| — | `.md` außerhalb des Bündels; `.txt`, `.json`, `.yaml`, `.yml`, `.toml`, `.svg`, `.png`, `.jpg`, `.jpeg`, `.import`, `.lock` | keine; der Hook endet sofort mit 0 | |

- **Der Bereich.** Eine Lane läuft in dem Bereich, der die Datei enthält: Für
  `web/src/app.ts` in einem Projekt, in dem `web/` eigene `package.json` und
  `tsconfig.json` hat, laufen eslint und tsc in `web/` mit
  `{file}` = `src/app.ts`. Die Workspace-Skripte eines Projekts
  (`npm run typecheck`) werden nicht erraten; wer sie will, nennt sie in
  `[verify.typescript]`.
- **Jede andere Endung**, oder eine, deren Stack nicht aktiv ist, bekommt keine
  Lanes: Der Hook endet mit 0; unter `--host codex` endet der Aufruf mit 1,
  sobald die Nutzlast eine Datei nennt, denn die Codex-Naht hat keinen
  Adapter. Lanes aus `[verify.project]` laufen nur neben den Lanes eines
  aktiven Stacks und nur mit `on_file`.
- **Übersprungen, nicht rot**: eine Lane, deren Werkzeug nicht auf dem `PATH`
  liegt, ein noch nicht importiertes Godot-Projekt und eine Lane, die das
  Budget (`--budget`, Vorgabe 50 s) nicht mehr erreicht. Ein Skip blockiert
  nichts und steht auf `stderr`, das ein Host liest, wenn eine andere Lane
  rot ist und der Hook mit 2 endet, und, wenn der Hook mit 0 endet, im
  Kontext des Hosts: `hookSpecificOutput.additionalContext` für Claude Code;
  bei einer `.go`-Datei schreibt der Blast-Monitor unten in dasselbe Feld. Bei
  jedem anderen Exit-Code schreibt der Hook nichts auf `stdout`. Unter
  `--host antigravity` geht derselbe Kontext als `injectSteps` hinaus, die agy
  dem Modell nach dem Werkzeugaufruf zeigt (gemessen mit agy 1.2.12,
  2026-09-28).
- **Prüfungen schreiben nie um.** `clang-format` läuft mit
  `--dry-run --Werror`; eine Bearbeitung wird beurteilt, die Datei bleibt, wie
  der Agent sie schrieb.
- **`gofmt` prüft nur die bearbeitete Datei**: Eine unformatierte Datei
  anderswo muss nicht diese Bearbeitung beheben. Das Pre-Commit-Tor prüft
  alles.

### Der Blast-Monitor

Nach den Lanes eines Edits an einer `.go`-Datei, und nur wenn keine Lane des
Aufrufs rot ist, sagt der Hook dem Modell, wer aufruft, was der Edit gerade
geändert hat. Er liest den Graphen auf der Platte
(`.loomux/state/graph/wiring.json`), extrahiert die bearbeitete Datei neu und
vergleicht den Rumpf-Hash jedes Symbols mit den Knoten desselben Pfads im
Graphen:

- **Seeds** sind die Symbole, die der Graph hat und die Datei nicht mehr
  (entfernt, zuerst genannt: ihre Aufrufer brechen sicher), dann die, deren
  Rumpf-Hash abweicht (geändert). Ein neues Symbol seedet nichts; es hat im
  alten Graphen keine Aufrufer. Der Dateiknoten seedet nie: seine eingehenden
  Kanten sind Importe, und die kommen nur in einer Repräsentanten-Datei je
  Paket an; eine Änderung zwischen den Symbolen (ein Import, eine Konstante
  auf Paketebene) würde gemeldet oder nicht, je nachdem, welche Datei des
  Pakets bearbeitet wurde.
- **Er meldet** die direkten Aufrufer der Seeds in anderen Dateien,
  höchstens zehn Zeilen und einen Zähler für den Rest, im selben
  `hookSpecificOutput.additionalContext` wie die übersprungenen Lanes:

  ```text
  [graph] internal/code/blast/reach.go: changed Reach; callers in other files:
    EdgeWalk (internal/code/blast/edgewalk.go)
    Radius (internal/code/blast/radius.go)
    signal (internal/code/blast/radius.go)
  ```

- **Ein geänderter Typ bekommt einen Hinweis, mit oder ohne Aufrufer.** Der
  Go-Graph hat keine Kanten auf Typen; Schweigen hieße dort „nichts hängt
  daran“. Ist ein Seed `struct`, `interface` oder `type`, endet der Kontext mit
  `[graph] Modified struct/interface/type: type coupling not wired in graph v1 (check references via grep)`.
- **Er schweigt** ohne Graph, bei einem Graphen eines anderen Schemas oder
  einem, den kein Build mit dem Go-Extraktor dieses Binarys geschrieben hat,
  wenn die Datei sich nicht lesen oder nicht parsen lässt (ein halb fertiger Edit), wenn sich kein
  Symbol geändert hat (auch bei schon frischem Graphen) und wenn die einzigen
  Aufrufer in der bearbeiteten Datei selbst liegen. Er endet nie mit Exit 1
  und blockiert nie; weder die Frischeprobe noch `graph check` läuft im Hook.
- **Eine rote Lane geht vor.** Ist eine scharfe Lane des Aufrufs rot, in welcher
  seiner Dateien auch immer, endet der Hook mit Exit 2 und dem Befund auf
  `stderr` und schreibt nichts auf `stdout`, auch nicht den Blast-Kontext
  einer grünen Datei: der Befund ist wichtiger, und ein Host liest bei Exit 2
  nur `stderr`.
- **Er wiederholt sich bis zum Neubau.** Der Graph bleibt, wie er war, bis
  zum nächsten `graph build`, einer Abfrage, die ihn auffrischt, oder dem
  `graph-fresh` des Pre-Commit-Tors; jeder weitere Edit an derselben Datei
  nennt dieselben Seeds noch einmal. Ein Gedächtnis je Datei gibt es nicht.
- **Nur Go.** Ein Edit an einer `.py`-Datei bekommt keinen Blast-Kontext:
  jeder solche Edit zahlte das Laden einer Grammatik und das Parsen der
  Datei, gegen das Ziel von unter 100 ms Eigenzeit des Monitors, und eine
  einzelne große Datei kann allein über eine Sekunde zum Parsen brauchen. Der Graph
  bleibt veraltet, bis der nächste Build ihn erneuert. `internal/hooks`
  importiert die Tree-sitter-Laufzeit nicht, und
  `TestHooksNeverReachTreeSitter` hält das fest.
- **Kosten**: 24,7 ms auf dem 7,07-MiB-Graphen dieses Repositorys, etwa 4 ms
  mehr je MiB `wiring.json`
  ([Benchmarks, 2026-09-23 22:55](benchmarks.md#2026-09-23-2255--post-edit-auf-einer-go-datei-mit-dem-blast-monitor)).

---

## 6. CRLF ist keine Formatierungsfrage

`gofmt` schreibt ausschließlich LF und meldet jede mit CRLF ausgecheckte
Go-Datei als unformatiert. Das Pre-Commit-Tor (`.githooks/pre-commit`) führt
sie dann unter `gofmt: these files are not formatted:` — eine Meldung, die die
falsche Ursache nennt.

Dieses Repo nagelt die Zeilenenden in `.gitattributes` fest
(`* text=auto eol=lf`). **Die Regel wirkt aber erst beim nächsten Auschecken**;
bereits ausgecheckte Dateien fasst sie nicht an, und auf einer Maschine mit
`core.autocrlf = true` bleiben sie CRLF. Auch `git add --renormalize .` hilft
nicht: es schreibt den Index, der ohnehin schon LF führt, und lässt den
Arbeitsbaum, wie er ist.

Die beiden Fälle trennt `git ls-files --eol <pfad>`: `w/crlf` in der zweiten
Spalte ist ein Auscheckproblem, kein Formatierungsbefund. Ein `grep` nach einem
CR am Zeilenende ersetzt das nicht: das `grep` von Git für Windows findet einen
Wagenrücklauf vor dem Zeilenende nur mit `-U` und einem echten CR im Muster,
`grep -U $'\r$' <pfad>` in Bash (gemessen am 2026-09-17 mit GNU grep 3.0). Ohne
`-U` antwortet es gerade dort mit „kein CRLF", wo das Problem auftritt, und ein
in Hochkommas gesetztes `'\r$'` trifft Zeilen, die auf den Buchstaben `r`
enden.

Die gemeldeten Dateien einzeln heilen:

```sh
rm -f internal/verify/gofmt.go && git checkout -- internal/verify/gofmt.go
```

Die weite Fassung heilt einen ganzen Checkout auf einmal — **verwirft aber jede
nicht vorgemerkte Änderung an einer `.go`-Datei, und zwar wortlos**. Also erst
`git status` lesen, dann committen oder `git stash`, dann:

```sh
git ls-files -z -- '*.go' | xargs -0 rm -f && git checkout -- '*.go'
```

---

## 7. Der Entscheidungsweg von `pre-tool-use`

Ein Werkzeugaufruf, eine Antwort: der Host fragt, bevor das Werkzeug läuft, und
`loomux hook pre-tool-use --host <host> --root <projekt>` antwortet mit einem
Exit-Code. Zuerst entscheidet die Policy des Projekts, danach die globale
Schreibschranke.

```mermaid
flowchart TD
    call["loomux hook pre-tool-use"] --> flags{"--host angegeben<br/>und bekannt?"}
    flags -->|nein| deny["Exit 2 — abgelehnt"]
    flags -->|ja| stdin{"stdin lesbar?"}
    stdin -->|nein| deny
    stdin -->|ja| named{"JSON-Objekt<br/>mit Werkzeugnamen?"}
    named -->|"kein Objekt"| barrier
    named -->|"Objekt ohne Werkzeugnamen"| deny
    named -->|ja| config{".loomux/config.toml"}
    config -->|"kaputt"| deny
    config -->|"fehlt: nur eingebaute Regeln"| rules
    config -->|"lesbar: eingebaute Regeln, dann die des Projekts"| rules{"trifft eine Regel?"}
    rules -->|"ja, eine oder mehrere"| deny
    rules -->|nein| hint{"erstes grep über Code<br/>dieser Session, Graph vorhanden?"}
    hint -->|"ja: Hinweis auf loomux graph callers"| deny
    hint -->|nein| barrier{"Schreibschranke:<br/>Nutzlast unlesbar, oder ein Schreiben<br/>außerhalb jedes beschreibbaren Baums?"}
    barrier -->|ja| deny
    barrier -->|nein| allow["Exit 0 — erlaubt"]
```

**Nie Exit 1.** Ein Host liest 1 als nicht blockierenden Fehler und führt das
Werkzeug trotzdem aus. Darum lehnt jeder Weg, auf dem dieser Hook scheitern
kann, mit 2 ab — ein fehlendes oder unbekanntes `--host`, ein unlesbares stdin,
eine Nutzlast, die kein JSON-Objekt ist, ein Objekt ohne Werkzeugnamen, eine
kaputte `.loomux/config.toml`, eine Panik (`internal/cli/hook.go`,
`internal/hooks/pretool.go`). Eine Policy, die Aufrufe durchwinkt, sobald ihre
eigene Konfiguration unlesbar ist, wäre genau die Schranke, die man für
vorhanden hält und die es nicht ist. Einen Aufruf ohne Werkzeugnamen verweigert
die Policy, bevor sie die Konfiguration liest, weil keine Regel auf ihn passen
kann; eine Nutzlast, die kein Objekt ist, bleibt der Schreibschranke, die sie
mit ihrem eigenen Wortlaut ablehnt.

**Der Graph-Hinweis.** Lässt die Policy den Aufruf durch, fragt der Hook, ob
er die erste Code-Suche der Session ist: das Grep-Werkzeug oder grep, `rg`,
`git grep` oder `Select-String` in einer Shell, deren Muster ein Symbol nennt
(`func X`, `type X`, `X(`, ein bloßer Name in CamelCase) und deren Bereich
Code ist, nicht Doku, Logs oder Konfiguration. Liegt dort, wo die Shell
steht, oder darüber ein gebauter Graph, lehnt er diesen einen Aufruf mit
eigenem Wortlaut ab: Er nennt `loomux graph callers <Name>` und sagt, dass
derselbe Befehl beim zweiten Mal durchgeht. Die Markierung dafür liegt im
Session-Ordner unter `.loomux/state/hooks/`, je Subagent eine eigene; ohne
Session, ohne Graph oder wenn die Markierung nicht geschrieben werden kann,
geht der Aufruf durch. Fragt die Session den Graph schon selbst — eines der
MCP-Werkzeuge `graph_*` oder `loomux graph …` in einer Shell —, verbraucht
das die Markierung still, und der Hinweis kommt nicht mehr. Nennt das
Suchmuster ein Paket (`freshness\.Probe\(`), nennt der Hinweis es mit. Das
Grep-Werkzeug und die Graph-Werkzeuge erreichen den Hook nur für den
Hinweis: Eine kaputte `.loomux/config.toml` verweigert sie nicht, sie lässt
dann nur den Hinweis aus. Abschalten mit `[guard] graph_hint = false`
([Konfiguration](configuration.md#guard-wie-genau-der-wächter-liest)). Zwei
Greps in einer Nachricht können beide abgelehnt werden. Warum gerade diese
Form: [Synthese](../wiki/syntheses/graph-hinweis-im-waechter.md).

**Pfade und Befehlszeilen, kein Inhalt.** Ein schreibendes Werkzeug — `Write`,
`Edit`, `MultiEdit`, `NotebookEdit` und Antigravitys `write_to_file`,
`replace_file_content` und `multi_replace_file_content`, seit agy 1.4 auch
`write_file` und `edit_file` (gemessen mit agy 1.4.7, 2026-10-24) — liefert
jedes Ziel, das es unter `file_path`, `notebook_path`, `TargetFile`,
`target_file` oder `Path` nennt; geprüft werden alle, nicht das erste gefundene. `Bash` und `PowerShell`
liefern ihr `command`, Antigravitys `run_command` seine Befehlszeile unter
`CommandLine` (gemessen mit agy 1.2.11 und 1.4.7; `commandLine` und `command_line`, die
anderen Schreibweisen in agy.exe, werden mitgeprüft). In eine von
`run_command` offen gelassene Aufgabe tippt agy mit `manage_task`, dessen
Aktion `send_input` das Getippte unter `Input` liefert (gemessen mit agy
1.2.11); `send_command_input`, das ältere Werkzeug dafür, das agy.exe noch
trägt, liefert `Input`, ein ungemessener Name. Argumentnamen werden ohne
Rücksicht auf die Schreibung verglichen, und jeder gefundene Wert wird
geprüft, ein harmloses `Input` verdeckt also kein verbotenes `input`; ein
Wert darunter, der kein String ist, wird verweigert (bei `Bash` und
`PowerShell` übergangen, weil ihr Werkzeug immer einen String schickt), ein
leerer trägt keine Zeile. Was ein Agent in eine Aufgabe tippt, wird nur als
ganze Zeilen geprüft: Jeder Wert muss auf ein Zeilenende enden, darf außer
den Zeilenenden kein Steuerzeichen tragen und keine Zeile auf einen
Backslash oder einen Backtick enden lassen, mit denen bash und PowerShell in
der nächsten Zeile fortsetzen; er wird an jedem Zeilenende geteilt, und jede
Zeile wird für sich geprüft. Ein Bruchstück, eine einzelne Taste, Ctrl-C,
eine Pfeiltaste, ein Rückschritt, ein Tab oder eine Zeilenfortsetzung wird
verweigert, weil
das Terminal die Zeile vollenden, ändern oder ergänzen könnte, nachdem der
Wächter sie gelesen hat; `kill` beendet eine Aufgabe weiter. `list`, `status`
und `kill` von `manage_task` tragen keine Zeile und laufen durch, aber nur ein
Aufruf ohne Zeile: Eine Zeile wird geprüft, gleich welche Aktion der Aufruf
nennt, und still ist ein Aufruf nur, wenn jeder Schlüssel mit der Schreibung
`action` eine der drei nennt; jede andere Aktion und ein Aufruf ohne Aktion
wird geprüft. Ein `run_command`, `send_command_input` oder `manage_task` ohne
einen seiner Namen wird verweigert. Was ein Werkzeug in eine Datei schreibt,
wird nicht geprüft.

**Pfade werden relativ zur Wurzel verglichen.** Ein Muster ohne Schrägstrich
(`*.pem`, `go.sum`) trifft den Dateinamen, eines mit Schrägstrich (`.aws/**`)
trifft ab der Wurzel; ein führendes `**/` steht für jeden Ordner, die Wurzel
eingeschlossen. Ein Ziel außerhalb der Wurzel behält seinen absoluten Pfad,
darum erreichen es nur noch Muster ohne Schrägstrich und jede Regel unter
`**/` (die eingebauten darunter, die loomux' eigene Dateien unter jedem Ordner schützen,
die `.loomux/config.toml` eines Geschwister-Worktrees darunter); wohin ein
solches Schreiben fällt, beantwortet die Schreibschranke. Ohne `--root` sucht loomux
aufwärts nach einer `.loomux/config.toml`; findet es keine, gelten nur die
eingebauten Regeln.

**Ein älterer Matcher bekommt einen Block daneben.** `loomux init` schreibt
einen eigenen Hook-Eintrag nie um. Steht einer unserer Einträge unter einem
Matcher, den ihm ein früheres Release oder eine Handänderung gab — ein
loomux-Befehl unter einem älteren Matcher wie
`Write|Edit|NotebookEdit|Bash|PowerShell` in `.claude/settings.json`, oder eine Antigravity-Gruppe von vor
`manage_task` in `PreToolUse` —, lässt `init` ihn stehen, hängt für die
fehlenden Werkzeuge (`MultiEdit`, `manage_task`) einen zweiten Block mit
dem aktuellen loomux-Befehl an und sagt es in einer Notiz. Das geht nur, wo beide
Matcher schlichte Listen von Werkzeugnamen mit `|` dazwischen sind; ein
Eintrag unter einem regulären Ausdruck wie `.*` oder ohne Matcher bleibt
stehen und wird genannt, und was ihm fehlt, ergänzt man von Hand. Ein zweiter
Lauf zählt beide Blöcke und fügt nichts hinzu. Ein Eintrag eines anderen
Werkzeugs ist nicht unserer: `init` fügt den ganzen loomux-Block daneben ein
und überlässt den anderen Eintrag dir.

**Jeder Grund, nicht der erste.** Erst kommen die eingebauten Regeln, dann die
maschinenweiten aus `[policy]` in der `config.toml` des Zustandsverzeichnisses
(siehe [Konfiguration](configuration.md#regeln-für-jedes-projekt-policy)), dann
die des Projekts in der Reihenfolge der Datei, und jede treffende Regel fügt ihren
Grund hinzu; die Ablehnung nennt alle. Sonst räumte der Agent einen Grund weg,
liefe in den nächsten und bräuchte eine Runde je Regel. Ein Glob, der sich
nicht auswerten lässt, ist eine Ablehnung für sich.

**Die Konfiguration wird bei jedem Aufruf mit Werkzeugnamen gelesen**, bevor
eine Regel geprüft wird. Eine kaputte Datei lehnt darum jeden Aufruf ab, der
den Hook erreicht, nicht nur die, über die eine Regel geurteilt hätte.

**Kein Erlaubnismodus.** Die eingebauten Regeln gelten immer; ein Projekt kann
Regeln hinzufügen (`[policy.paths]`, `[policy.commands]`, siehe
[Konfiguration](configuration.md)), sie aber weder entfernen noch umkehren. Ein
Repo ohne `.loomux/config.toml` ist durch die eingebauten Regeln geschützt, ohne
dass jemand etwas eingerichtet hat.

Die eingebauten Regeln (`internal/hooks/guard.go`):

| Art | Trifft | Grund |
|---|---|---|
| Pfad | zehn Geheimnismuster, darunter `.env`, `.env.*`, `*.pem`, `*.key`, `id_rsa*`, `credentials.json` und `.aws/**` | secrets are not written by an agent |
| Pfad | `**/.loomux/config.toml` | .loomux/config.toml: the manifest is where the barrier reads its own limits, so no agent may write it |
| Pfad | `**/.loomux/armed.toml` | .loomux/armed.toml: which lanes fail the gate is a human's decision; an agent arms a lane only through a green `loomux check precommit --arm` |
| Pfad | `.loomux/no-verify`, `**/.loomux/state/hooks/**` | the stop gate's own controls are not written by the party it gates |
| Pfad | `**/.loomux/state/runs/**`, Journale und Marken der [Flow-Läufe](flows.md#2-einen-flow-fahren) | a flow's journal and marker are written by loomux, not by the party the gates ask |
| Pfad | `.loomux/flows/<name>/` unter jedem Ordner und alles darin, für jeden Flow im Katalog dieses Binarys und jeden Namen in `[flow] overrides`; jeder `.loomux/flows`-Ordner in einem Pfad zählt, auch ein verschachtelter; ein Flow unter eigenem Namen bleibt frei | a bundled flow's gates and instructions are a human's to change; give your flow a name of its own, or ask the user to hide or overlay `<name>` |
| Pfad | sieben Lockdateien, darunter `go.sum`, `package-lock.json` und `Cargo.lock` | lock files are written by their package manager, not by hand |
| Zustandsdateien | `config.toml`, `ui.toml`, `ui.json` und `registry.toml` unmittelbar im Zustandsverzeichnis (`LOOMUX_STATE_DIR`): ein Schreiben, ein Entfernen (auch ein Ordner darüber), ein Verschieben aus ihnen heraus, ein Link, der auf eine von ihnen gelegt wird; und für jedes Schreiben das Zustandsverzeichnis selbst | loomux's machine-wide files are a human's to write; an agent proposes a change with `loomux config set\|unset … --global --propose` |
| Befehl | `(^\|\s)git\s+push(\s\|$)` | Whether commits reach the remote is a human's decision. |
| Befehl | `loomux flow resume … --answer` in jeder Schreibweise, die die Regel für `loomux config` liest (ein Pfad zum Binary, Anführungszeichen, verkettete Befehle, `--answer text`, `--answer=text`), und jedes `Start-Process` von loomux, dessen Argumente der Wächter nicht sieht | a flow's gate asks a human; the answer is theirs. Ask the user to answer it with `flow resume <run> --answer "…"` themselves |
| Befehl | `loomux gate` mit jedem Unterbefehl außer `status`, in denselben Schreibweisen | loomux gate arm and disarm decide which lanes fail the gate; a human runs them, and an agent arms a lane only through a green `loomux check precommit --arm`. `loomux gate status` shows the lanes |
| Befehl | `loomux ui` in jeder Form außer einem alleinstehenden `--help` oder `-h` (`--no-browser`, `stop`, `--foreground`), in denselben Schreibweisen, auch bei eingeschaltetem `llm_config` | loomux init, config, ui and area add write the configuration the guard reads (ui serves the interface that writes it), merge-hook install and remove write executable hooks into repositories, convert and fetch write into an area's inbox, which the write barrier keeps from agents; a human runs them. An agent proposes a change with `loomux config set\|unset … --propose`, which a human applies |
| Befehl | ein Interpreter (`python`, `python3`, `python3.N`, `py`, `node`, `perl`, `ruby`, auch hinter `uv run` oder `uvx`, und `uv run -` selbst), der sein Programm von stdin nimmt, ohne dass dort echter Inhalt ankommt: ein einzelnes `-` oder kein Programm, ohne Pipe aus einem Befehl und ohne `<`-Datei; ein Heredoc oder Here-String hinein, auch über eine Pipe, zählt nie | loomux refuses an interpreter that reads its program from stdin (`python -`, a bare `python`, `uv run -`, a heredoc or here-string into one): with nothing piped in it waits until it is stopped, and a shell may rewrite the backslashes of inline program text. Write the script to a file in the scratchpad with the host's file tool (Write, write_to_file) and run that file. |

**Die Zustandsdateien** beurteilt der Wächter in jedem Modus, für die
Schreibwerkzeuge wie für Shell-Zeilen, wie geschrieben und wie das Dateisystem
sie auflöst (ein Link, ein Kurzname, eine Schreibung, die die Plattform
ignoriert). Eine Shell-Zeile erreicht sie in mehr Schreibweisen als einen Pfad im
Projekt, und der Wächter liest diese: einen relativen Namen vom `cwd`, den der
Host meldet (eine Shell im Zustandsverzeichnis schreibt `echo x > config.toml`),
den Home-Ordner und die Variablen, die die Umgebung des Hooks selbst hält
(`~/…`, `$HOME`, `${LOCALAPPDATA}`, `${HOME:-/tmp}` und die übrigen Operatoren
von Bashs `${…}`, PowerShells `$env:NAME`, `${env:NAME}` und `$($env:NAME)`,
cmds `%NAME%`), ein Glob, der in diesem `cwd` ebenso aufgelöst wird wie an der
Wurzel (`rm -rf *` im Zustandsverzeichnis), PowerShells Präfix `FileSystem::`,
und unter Windows Git Bashs `/c/…`, die administrative Freigabe
`//localhost/c$/…` und `\\?\C:\…` oder `\\?\UNC\localhost\c$\…`, die Punkte und
Leerzeichen, die Win32 vom Ende eines Elements streicht (`config.toml.`), und
das `::$DATA` eines Schreibwerkzeugs. Ein Link, der auf eine Zustandsdatei, auf
das Zustandsverzeichnis oder auf einen Ordner darüber gelegt wird (`ln`,
`mklink`, `New-Item -ItemType SymbolicLink -Target`; ein relatives Ziel zählt
vom Ordner des Links), wird verweigert, denn der Link besteht noch nicht, wenn
ein Schreiben durch ihn beurteilt wird; ebenso alles, was unter das
Zustandsverzeichnis schreibt, ohne eine Datei zu nennen, was nur der Ordner
verrät: `tar -C`, `unzip -d`, `7z -o`, `cpio -D`, `Expand-Archive` (sein Ziel
benannt oder positional), `cp` oder `mv` darauf, und jeder dieser Entpacker ohne
Ziel, solange die Shell im Zustandsverzeichnis steht (nach einem `cd` oder im
`cwd` des Hosts). `cp -s`, `cp -l` und ihre langen Formen legen einen Link an wie
`ln`. Ein Entpacker (`gzip -d`, `gunzip`, `bunzip2`, `xz -d`, `zstd -d`)
schreibt den Namen ohne Endung, ein Packer löscht seine Datei; die
`--output`-Datei von git und der Ordner von `-C` oder `--work-tree` zählen. Ein Ordner darunter (`logs/`, `config/proposals/`) bleibt frei. Was der
Wächter nicht liest: eine Variable, die die Zeile selbst setzt (`D=…; echo x >
$D/config.toml`), einen Pfad, den die Shell berechnet
(`"$(cygpath -u "$LOCALAPPDATA")/loomux/config.toml"`,
`($env:LOCALAPPDATA + '/loomux/config.toml')`) und den auch der strikte Modus
nicht verweigert, und im Standardmodus ein Programm, das die
Datei selbst öffnet (`python -c "open(…)"`); der strikte Modus verweigert ein
unbekanntes Programm, das eine Zustandsdatei oder das Zustandsverzeichnis nennt.

**Ausnahme: der Schalter `llm_config`.** Hat die Area des Projekts `llm_config = true`
(`loomux config llm on`, nur durch einen Menschen), entfällt die Manifest-Sperre für genau
die `.loomux/config.toml` direkt unter dem Pfad dieser Area; der Worktree eines Hauptcheckouts
folgt dessen Schalter. Die Ausnahme gilt an allen drei Stellen: der Pfadregel, der Erkennung
von Shell-Zeilen und Schritt 1 von `Decide`. Zusätzlich lässt der Wächter
`loomux config set|unset <schlüssel> [<wert>] --yes` als einzelne einfache Zeile ohne `--root`,
`--global` und `--propose` durch, und `loomux config llm` ohne Argument liest nur. Zu bleiben
jedes andere Manifest, `armed.toml`, `.loomux/state`, die Registry, `open.toml`, die globale
Konfiguration, `rm -rf .loomux` sowie `config llm on|off` und `config apply`. Ist `.loomux` oder
`config.toml` ein Symlink oder eine Junction aus dem Projekt hinaus oder hat `config.toml` einen
zweiten Namen (Hardlink), bleiben beide Ausnahmen zu;
eine unlesbare Registry, keine Area an der Wurzel oder ein Feld, das kein bool ist, zählt als aus.
Der Schalter gehört zu der Wurzel, für die der Hook installiert ist (`--root`): Der Schalter
einer anderen Area öffnet dort nichts, auch nicht über einen Link im Projekt. Ein schreibendes
Werkzeug erreicht das Manifest nur über einen vollen Pfad, der dorthin aufgelöst wird. Eine
Shell-Zeile -- der relative Pfad und `config set|unset` -- zählt nur, solange das
Arbeitsverzeichnis der Shell, das der Host als `cwd` schickt, genau auf diese Wurzel aufgelöst
wird: Nach einem `cd` in ein verschachteltes oder benachbartes Projekt landete dieselbe Zeile im
Manifest jenes Projekts, also bleibt sie dort zu, und ebenso in einem Aufruf ohne `cwd`
(Antigravity schickt keins).
Jede Ablehnung in einem Projekt, dessen Schalter das Manifest öffnet, endet mit: `llm_config is on for this project: agents may edit .loomux/config.toml (turn it off with loomux config llm off)`.
Das Restrisiko steht auf der Wiki-Seite zur Schreibschranke.

**Die scharfen Lanes haben benannte Lücken**, die sie mit dem Manifest teilen
und die nicht geschlossen sind: `git checkout <rev> -- .loomux`,
`git checkout <rev> -- .`, `git restore -s <rev> .`, `git stash`,
`git reset --hard` und `git switch` gehen durch und können Lanes entschärfen. Die Ablehnung von `rm -rf .loomux` nennt
wegen der Datei einen Grund mehr, auch in einem Projekt ohne sie.

**Interpreter, die von stdin lesen** (`internal/hooks/guardstdin.go`). Ein
Agent, der `python -` oder ein nacktes `node` ohne Inhalt auf stdin startet,
wartet, bis er gestoppt wird, und ein Programm, das in einem Heredoc in der
Zeile steht, erreicht den Interpreter, nachdem die Shell seine Backslashes
umgeschrieben haben kann. Die Regel liest die Flaggen jedes Interpreters:
eine Flagge, die das Programm trägt (`python -c`/`-m`, `node -e`/`-p`,
`perl -e`/`-E`, `ruby -e`), oder ein Wort, nach dem er kein Programm liest
(`python -V`, `perl --version`, `node --test`, `py --list`), lässt durch,
eine Flagge mit Wert überspringt ihn (`python -X utf8`, `perl -I lib`,
`ruby -E utf-8`), kurze Flaggen werden als Bündel gelesen (`-uc`, `-lne`),
und das erste andere Wort ist das Skript; `-` an dieser Stelle oder gar kein
Wort heißt stdin. `perl -c` und `python -E` tragen kein Programm.
`command -v python` nennt ein Programm und führt keines aus und geht darum
durch. Echtes stdin gibt es hinter
einer `<`-Umleitung oder einer Pipe, deren linke Seite keinen Heredoc
enthält, eine Subshell, eine Gruppe oder ein `$(…)` vor dem Strich
eingeschlossen (`echo 'print(1)' | python -`, `echo $(date) | python -`,
`Get-Content x.py | python -`, `python - < x.py`); ein Heredoc oder Here-String in den Interpreter, auch
über eine Pipe (`cat <<EOF | python -`, `@'…'@ | python -`), zählt nicht.
Anders als die Schreibregeln schneidet sie die Zeile nur außerhalb von
Anführungszeichen, `git commit -m "fix; python -"` geht also durch; einen
String, den eine Shell ausführt (`sh -c "python -"`), liest sie wie die
übrigen Befehlsregeln. Der Rumpf eines Heredocs und der Text eines
Here-Strings sind nur für diese Regel Daten: `cat <<'EOF' > notes.md` mit
`python -` im Rumpf lässt sie durch, die Schreibregeln lesen so einen Rumpf
weiter als Befehle. Sie sieht nicht `python -i script.py` (ein nacktes
`python -i` wird verweigert), eine Zeile, die auf ` @"` oder ` @'` endet,
ohne ein PowerShell-Here-String zu sein (`git commit -m "see @"`), und deren
Folgezeilen sie für dessen Text hält, einen Interpreter in einer Variablen,
die anderswo als in der Zeile gesetzt ist, Interpreter außerhalb
der Liste (`pypy`, `deno`, `bun`, `php`), eine Wertflagge von `node` oder
`uv`, die sie nicht kennt und deren Wert sie für das Skript hält, einen
Interpreter in einem Heredoc, den eine Shell ausführt (`cat <<'EOF' | sh`
mit `python -` im Rumpf), ein `python -` in einer Zeile nach einem
arithmetischen Shift (`$((1<<2))`, den sie als Heredoc liest), ein
Skriptargument in Anführungszeichen, das mit `<` beginnt (`python - "<x"`,
das sie als `<`-Datei liest), und eine Gruppe mit Heredoc, die in den
Interpreter führt (`{ cat <<'EOF'; } | python -`), wenn dieselbe Zeile auch
eine zitierte, einzeln stehende geschweifte Klammer trägt (`echo ' { '`),
die das Zählen der Klammern für die Zeile abschaltet. Sie verweigert mehr,
als eine Shell täte: eine
Pipe, die erst in der nächsten Zeile weitergeht, `|&`,
`echo 'python -' | sh`, ein `<<` in
Anführungszeichen vor der Pipe (`echo "<<" | python -`) und einen Heredoc,
den ein Agent Zeile für Zeile in einen Antigravity-Task tippt.

**Die eingebauten Pfadregeln treffen in jeder Schreibweise**: Windows und
macOS halten `.LOOMUX/State/Runs` und `.loomux/state/runs` als einen Ordner,
darum wird die Regel kleingeschrieben mit einem kleingeschriebenen Ziel
verglichen, und die Regel für Flow-Ordner vergleicht den Namen des Ordners
ebenso. Die eigenen `[policy]`-Regeln eines Projekts treffen so, wie das
Projekt sie schrieb. Die Regel für Flow-Ordner liest `[flow]` der
`.loomux/config.toml` einmal je Aufruf, und nur für ein Ziel unter einem
`.loomux/flows`-Ordner oder ein Löschen (im strikten Modus auch für einen Pfad
mit Expansion); ein `[flow]`, das sich nicht lesen
lässt, verweigert jedes Schreiben dort (`loomux cannot read [flow] of
.loomux/config.toml, so it refuses writes under .loomux/flows: …`). Warum die
Tore bewacht sind und was einem Agenten offen bleibt, steht in
[Flows](flows.md#6-tore-gehören-einem-menschen).

**Die Regeln zu loomux' eigenen Befehlen erkennen das Programm an seinem
Dateinamen**: `loomux` oder `loomux.exe` unter jedem Pfad, oder `go run` von
`cmd/loomux`, auch hinter einem Programm, das sie nicht kennen
(`taskset 0x1 loomux init`). Ein kopiertes oder umbenanntes Binary (`cp bin/loomux.exe x.exe`,
dann `x.exe flow resume … --answer yes`) kommt an jeder von ihnen vorbei; die
Pfadregeln oben gelten weiter. Im strikten Modus erkennen sie es stattdessen
an seinen Argumenten: jedes Programm, das weder in der Verbtabelle unten
steht noch ein bekanntes Werkzeug ist (`git`, `gh`, `go`, `npm`, `cargo`,
`uv`, `docker`, `terraform`, `make` und einige mehr, am bloßen Namen), zählt
als loomux, ebenso ein über einen Pfad gerufener Wrapper (`./nohup`), hinter
den die Regeln sonst schauen.

**Eine Prüfung für beide Wege.** Eine Shell-Zeile wird nach den Pfaden
gelesen, die sie schreibt oder löscht, und diese gehen durch dieselben
Pfadregeln wie das Ziel eines schreibenden Werkzeugs: die eingebauten, die
`[policy.paths]` des Projekts und die Flow-Ordner. Seit dieser Änderung
gelten die Pfadregeln eines Projekts auch für die Shell: in diesem Repo, dessen
`[policy.paths]` `coverage.out`, `bin/*` und `.loomux/state/**` schützt,
werden `rm coverage.out`, `mv bin/loomux.exe x.exe`, `rm -rf bin`, `rm -rf
.loomux/state/…` und `git clean -fdx` verweigert. Eine Ablehnung nennt jeden
Grund einmal je Aufruf, wie viele Ziele oder Regeln ihn auch brachten.

**Die Verben, die er liest** (`internal/hooks/shellwrites.go`), am Basisnamen
des Programms in jeder Schreibweise, ohne `.exe`:

- jede genannte Datei wird geschrieben: `tee`, `Tee-Object`, `Set-Content`,
  `Add-Content`, `Out-File`, `Clear-Content`, `truncate`, `touch`;
- jede genannte Datei und jeder genannte Ordner wird gelöscht: `rm`, `del`,
  `erase`, `Remove-Item`, `rd`, `rmdir`, `unlink`, `shred`;
- nur das Ziel wird geschrieben (`-Destination`, `-t`/`--target-directory`
  außer bei `rsync`, sonst das letzte Argument): `cp`, `copy`, `Copy-Item`, `install`, `rsync`,
  `ln`; ein Verschieben (`mv`, `move`, `Move-Item`, `git mv`) löscht dazu
  seine Quellen, ein Umbenennen (`Rename-Item`, `ren`, `rename`) löscht das
  Element und schreibt seinen neuen Namen daneben; ein Kopieren oder
  Verschieben in einen Ordner (ein Ziel, das auf einen Schrägstrich endet, aus
  `-t` stammt, mehrere Quellen nimmt oder auf der Platte ein Ordner ist)
  schreibt dazu jede Quelle unter ihrem Namen dort (`cp x/config.toml
  .loomux/`), und ein Kopieren eines Baums (`cp -r`/`-a`, `Copy-Item
  -Recurse`, `rsync`) zählt diesen Ort als gelöscht, bei einer Quelle auf
  `/.` und dem Schrägstrich am Ende bei rsync das Ziel selbst (`cp -r
  /tmp/x/.loomux .`);
- das Ziel, das ein Flag nennt: `dd of=`, `tar -C`/`--directory` und beim
  Erzeugen `-f`/`--file`; `unzip -d`, `Expand-Archive -DestinationPath` (oder
  sein zweites positionales Argument), `7z x -o`, `cpio -D`, `--output` von
  git, `archive -o` und `format-patch -o`, der Name eines Entpackers ohne
  Endung; ein Entpacken ohne Ziel nennt den Arbeitsordner selbst;
  `robocopy`/`xcopy` (der zweite Pfad, die Dateinamen von robocopy darunter,
  die Quelle von xcopy unter ihrem Namen in einem Ordner, und der zweite
  Pfad als gelöscht bei `/E`, `/S` oder `/MIR`), `New-Item -Path`/`-Name`; Downloads
  per `curl -o`/`--output`, `curl -O`, `--remote-name` oder
  `--remote-name-all` (der Name aus der URL unter `--output-dir`), `wget -O`,
  `wget` ohne (der Name aus der URL unter `-P`), `-OutFile`,
  `certutil -urlcache`/`-decode`/`-encode` (das letzte Wort), `bitsadmin
  /transfer` und `/addfile` (das letzte Wort), `fsutil file createnew`,
  `seteof` und `setzerodata`; ein `GIT_WORK_TREE=` vor einem git-Aufruf (auch
  hinter `env`) gilt als dessen `--work-tree`;
- `find` mit `-delete` oder mit `-exec`, `-execdir`, `-ok`, `-okdir` und
  einem löschenden Verb löscht seine Startpfade (ohne einen den
  Arbeitsordner), mit einem Namensfilter (`-name`, `-iname`, `-path`,
  `-ipath`) nur, was an oder unter ihnen auf der Platte liegt und ihn trifft;
- an Ort und Stelle: `sed -i`, `perl -i` (mit Suffix, in einem Bündel,
  `--in-place`), jede Datei außer dem Skript;
- git: `rm` und `mv` (ihre Pfade, wie die Verben oben), `checkout` und
  `restore` (die Pfade nach `--`, sonst jedes Argument, das auf der Platte
  existiert; `restore --staged` ohne `--worktree` schreibt nichts), `clean` (seine Pfade, ohne einen die Wurzel;
  `-n` und `--dry-run` listen nur);
- Patches: `patch` schreibt die Datei, die es nennt, und seine `-o`- und
  `-r`-Dateien; ohne genannte Datei, und bei `git apply` und `git am`, jede
  Datei, die die Kopfzeilen `diff --git`, `---`, `+++`, `rename` und `copy
  to` des Patches nennen, von der Platte gelesen (`-i`, die Wörter von `git
  apply`/`am`, eine Umleitung `<`) oder aus einem Heredoc in der Zeile, mit
  `-p` (bei git Vorgabe 1; `patch` ohne `-p` auf jeder Stufe) und
  `-d`/`--directory`; ein Patch, den der Wächter nicht lesen kann, wird
  verweigert;
- .NET: `[IO.File]::Write*`, `Append*`, `Create*`, `Copy*`, `Replace*`,
  `Delete`, `Move`, `[IO.Directory]::CreateDirectory`, `Delete`, `Move`;
- Umleitungen `>`, `>>`, `>|`, `2>`, `&>`, `*>`, auch an ein Wort geklebt
  (`echo x>f`); ein `>` in Anführungszeichen ist keine (`grep '=>'
  .loomux/config.toml` liest);
- ein löschendes Verb, das aus einer Pipe liest (`find … | xargs rm`,
  `gci … | ri`, und hinter `xargs` auch mit eigenem Pfad oder `-I{}`-Vorlage,
  `find … | xargs -I{} rm {}`), löscht die Pfade des Segments vor der
  Pipe, oder, wenn das `find` mit Namensfilter oder `Get-ChildItem` mit
  `-Include` oder `-Filter` ist, was der Filter auf der Platte behält.

Vor dem Programm überspringt er `VAR=x`, die reservierten Wörter der Shell und
die Wrapper `sudo`, `env`, `xargs`, `nice`, `ionice`, `stdbuf`, `timeout`,
`exec`, `time`, `unbuffer` (mit dem eigenen Wert ihrer Flags, die einen
nehmen, gelesen wie getopt ihn liest, auch als letztes Flag eines Bündels
oder als gekürzte Langoption: `sudo -Hu root`, `xargs -n 1`, `nice --adj 5`,
`ionice -c 3`, `stdbuf -o 0`, `timeout -s KILL 60`, `exec -a NAME`,
`time -o DATEI`, `unbuffer -ignore HUP`), `command`, `nohup`, `winpty`,
`setsid`, `chronic` und `cmd /c`, jeder externe auch als `<name>.exe`. Die
Zeichenkette nach
`sh`, `bash`, `zsh` oder `dash -c` (auch `-lc`, und hinter `-o`/`-O` mit
seinem Wert), `pwsh` oder `powershell -c` oder `-Command`, die entschlüsselte
Zeichenkette von `-EncodedCommand`, `cmd /c` oder `/k` (auch angeklebt, `cmd
/c"…"`) und `env -S` wird als eigene Zeile gelesen, ebenso die Wörter nach
`eval`, `iex` und `Invoke-Expression`. Eine Shell, die ihr Skript von stdin
liest (`sh`, `bash -s`, `pwsh -Command -`, `cmd` ohne `/c`, `iex` ohne
Argument), wird mit der Zeile gelesen, die das Segment vor ihrer Pipe
ausgibt (`echo`, `printf`, `Write-Output`, eine bloße Zeichenkette: `echo "…"
| sh`, `'…' | iex`), und mit einem Here-String (`bash <<< '…'`). Solche
Zeilen werden bis drei Shells tief gelesen; eine tiefere wird verweigert. Die
Regeln für loomux' eigene Befehle lesen sie ebenso, die Antwort auf ein
Flow-Tor eingeschlossen, und in einer solchen Zeile befreit kein `--dry-run`
und kein `--propose`. Die Befehlsregeln, die reguläre Ausdrücke sind, also die
aus `[policy.commands]` und die eingebaute für `git push`, treffen nur die
Zeile, wie sie geschrieben steht; ein Befehl in `bash -c "…"` kann sie also
passieren. Eine Variable oder ein Alias, den die Zeile
selbst setzt (`D=.loomux`, auch hinter `export`, `declare`, `local`,
`readonly`, `typeset` und cmds `set`; `$D = '…'`, `${D}=…`, `$env:D = …`,
`Set-Variable`, `alias`, `Set-Alias`), wird dort eingesetzt, wo die Zeile
ihn nutzt (`$D`, `${D}`, `$env:D`, `%D%`, ein Alias als Befehlswort), eine
Zeile je Wert, höchstens 16. Eine Ersetzung `$(…)` oder
`` `…` `` zählt außerdem als ein Wort unbekannten Inhalts, so behält ein Pfad,
der nach ihr weitergeht, seinen festen Rest (`$(pwd)/.loomux/config.toml`),
und ein PowerShell-`(Join-Path A B …)` wird als der Pfad `A/B/…` gelesen
(`$PWD` als Arbeitsordner). `cd`, `Set-Location` und `pushd` verschieben den Ort, ab dem
spätere relative Pfade zählen, `popd` kehrt zur Wurzel zurück; hinter einem
Wrapper, der sie als eigenes Programm startet (`nohup cd x`), verschieben sie
nichts, und `env -C` oder `sudo -D` lässt nur sein Programm in dem Ordner
laufen, den es nennt. Ein Segment,
dessen Anführungszeichen sich nicht schließen, wird Wort für Wort gelesen:
jedes Wort, das wie ein Pfad aussieht, gilt als geschrieben.

**Wie ein Pfad geschrieben wird.** Ein Ziel wird so gelesen, wie eine Shell es
expandiert (`internal/hooks/pathspell.go`): Braces falten sich auf (`{a,b}`,
`{1..3}`, `{01..03}`, `{a..c}`, verschachtelt), bis 64 Varianten; darüber wird
der Aufruf verweigert. Ein Glob in jedem Teil eines Pfads (`*`, `?`, `[`) wird
mit der Punkt-Regel von bash gegen die Platte abgeglichen, `*` trifft also
nicht `.loomux`; ein Glob ohne Treffer bleibt, wie er geschrieben ist. Ein
NTFS-Streamname wird nach dem Laufwerk abgeschnitten (`config.toml:backup`
schreibt `config.toml`, auch hinter `\\?\` und `\\.\`). Jedes Element wird
außerdem gelesen, wie Windows es öffnet, ohne das Dateisystem zu fragen und
darum auch im Standardmodus: ohne Punkte und Leerzeichen am Ende
(`.loomux/config.toml.`), und, wenn es ein 8.3-Alias eines festen Elements
eines geschützten Globs ist (`LOOMUX~1`, `CONFIG~1.TOM`, auch die Hash-Form
`LO1A2B~1`), als dieses Element. Ein Löschen oder die
Quelle eines Verschiebens eines Ordners über einem geschützten Pfad wird
verweigert (`rm -rf .loomux`, `rm -rf src/.loomux`); ein Kopieren in einen
solchen Ordner nicht. `git clean` ohne Pfad gilt als Löschen der Wurzel und
`find … -delete` als Löschen seiner Startpfade, wenn kein Namensfilter es
eingrenzt (oder einer, der jeden Namen trifft, `-regex`, eine Verneinung,
`-o`, ein Namenstest nach der Aktion, die find zuerst ausführt, oder ein
`-Filter` von `Get-ChildItem` mit dreibuchstabiger Endung oder einem `~`, der
auch 8.3-Kurznamen trifft, es wieder weitet). Ein Muster wird mit den
Escapes von find gelesen (`config\.toml` ist `config.toml`). Mit Namensfilter geht der Wächter die Startpfade
einmal je Aufruf durch und prüft jeden treffenden Eintrag als gelöscht, so
kommt `find . -name '*.orig' -delete` durch und `find . -name '*.jsonl'
-delete` wird verweigert, solange dort eine Lauf-Datei liegt; über 50000
Einträgen nimmt er die Startpfade ganz.

**Modi.** [`[guard] mode`](configuration.md#guard-wie-genau-der-wächter-liest)
ist `default` oder `strict`. Der strikte Modus löst zusätzlich jedes Ziel über
das Dateisystem auf (Punkte und Leerzeichen am Ende, 8.3-Kurznamen, Groß- und
Kleinschreibung, Junctions) und prüft es wie geschrieben und wie aufgelöst,
erkennt loomux' eigene Befehle an ihren Argumenten, verweigert ein Programm
außerhalb der Verbtabelle (die bekannten Werkzeuge eingeschlossen), wenn es einen geschützten Pfad oder einen Ordner darüber
nennt (``in strict mode loomux refuses `<program>` on <path>: it does not
know whether the program writes there``), seine relativen Pfade ab dem Ort
gezählt, an den ein `cd` ging, und verweigert ein Schreiben,
dessen Pfad eine Expansion trägt (`$X`, `$(…)`, Backtick, `%X%`), deren fester
Teil zu einem geschützten Pfad führen kann; Braces falten sich vorher auf, und
ein Brace- oder Glob-Zeichen vor der Expansion beendet den festen Teil
ebenfalls (`.loomux/c?n$X`). Er verweigert auch ein Schreiben, dessen Pfad
nach seiner letzten Expansion mit einem Schrägstrich weitergeht, wenn ein
vorderer Teil eines geschützten Pfads an der Stelle der Expansion ihn
geschützt macht (`$D/config.toml`, `$D/state/hooks/x`). Die Wörter eines
unbekannten Programms werden außerdem an Leerzeichen und Anführungszeichen
geschnitten, so zählt ein Pfad in den Zeichenkettenliteralen von Code
(`python -c "open('.loomux/config.toml','w')"`). Eine Shell, die eine Zeichenkette ausführt
(`bash -c`, `powershell -Command`, `eval`), ist kein unbekanntes Programm: die
Zeile darin wird geprüft, ihre Programme eingeschlossen, ebenso die Wörter
nach der Zeichenkette, die sie als `$0`, `$1`, … erreichen. Eine Form eines
Worts, die der Arbeitsordner selbst ist (`./...` unter Windows aufgelöst, der
`:` von `cut -d:`), gilt nicht als Löschen der Wurzel. Ein Mensch schaltet ihn mit
`loomux config set guard.mode strict --propose` ein, dann `loomux config
proposals` und `loomux config apply <id>`. Dieses Repo bleibt auf `default`:
der strikte Modus verweigerte `go build -o bin/loomux.exe ./cmd/loomux`.

**Die Grenzen in einer Liste.** Der Wächter und die Schreibschranke beurteilen
nur, was ein Aufruf des Hooks nennt. Was diese Dokumentation sie verweigern
lässt, gilt innerhalb der folgenden Grenzen, jede davon am 2026-10-12 gegen
`loomux hook pre-tool-use` gemessen:

- **Ein Werkzeug, das der Hook nicht beurteilt.** Das Dateiwerkzeug eines
  MCP-Servers (`mcp__…`) geht an der Policy und an der Schreibschranke
  vorbei: Es kann `.env` oder `.loomux/config.toml` schreiben.
- **Ein Programm, das die Datei selbst öffnet.** `python -c "open(…)"`,
  `node -e "…"`, ein Skript des Agenten, ein Build-Werkzeug. Der Standardmodus
  liest nicht in das Programm hinein. Der strikte Modus verweigert ein
  unbekanntes Programm, das einen geschützten Pfad in der Zeile nennt
  (`python -c "open('.loomux/flows/example/flow.toml','w')"`), aber ein Skript,
  das die Datei öffnet, ohne dass die Zeile sie nennt (`python tools/w.py`),
  kommt in jedem Modus durch. Die Dateien des Zustandsverzeichnisses sind keine
  Ausnahme: `python -c "open(r'<state>\config.toml','w')"` kommt im
  Standardmodus durch.
- **Eine Schreibweise, die der Wächter nicht erkennt.** Ein Verb unter anderem
  Namen oder eine Form, die die Verben oben nicht aufführen, gilt als kein
  Schreiben. Die Befehlsregeln, die aus `[policy.commands]` und die
  eingebaute für `git push`, passen in jedem Modus nur auf die Zeile, wie sie
  geschrieben steht: `git -C . push`, `git --no-pager push`, `(git push)` und
  `bash -c "git push"` kommen an ihnen vorbei.
- **Ein Link oder eine Junction auf einen geschützten Pfad.** Der
  Standardmodus beurteilt den Pfad, wie er geschrieben steht. Über eine
  Junction auf `.loomux/flows/example` oder auf `.loomux` kommen `Write`,
  `Edit` und `echo x >` auf eine Flow-Datei und auf `armed.toml` durch, und
  ebenso `echo x >` auf `.loomux/config.toml`; nur die Schreibschranke löst den
  Pfad auf, darum werden `Write` und `Edit` auf das Manifest verweigert. Auch
  das Anlegen des Links wird nicht beurteilt. Der strikte Modus löst einen
  Link oder eine Junction auf, bevor die Policy vergleicht, und verweigert all
  das.
- **Das Anlegen eines Hardlinks.** Ein Hardlink ist die Datei selbst, und
  keine Auflösung unterscheidet beide. Darum verweigern Policy und
  Schreibschranke in jedem Modus jedes bestehende Schreibziel mit mehr als
  einem Link: `Write`, `Edit` und `echo x >` auf einen Hardlink von
  `flow.toml`, `armed.toml` oder `config.toml` scheitern, aber auch auf jede
  andere Datei mit einem zweiten Namen, wo er auch liegt. Das Anlegen des
  Links (`ln`, `mklink /H`, `New-Item -ItemType HardLink`) beurteilt keine
  Stufe, ebenso wenig das Entfernen eines Namens. Ein Link, der zwischen
  Prüfung und Write entsteht, und ein Skript, das über einen Hardlink schreibt,
  ohne dass die Zeile ihn nennt, kommen durch.
- **Eine Shell-Zeile, die außerhalb jedes beschreibbaren Baums schreibt.** Die
  Schreibschranke entscheidet nur über die schreibenden Werkzeuge des Hosts,
  darum kommt eine Shell-Zeile an ihr vorbei, wohin sie auch schreibt:
  `echo x > open.toml` im Zustandsverzeichnis (dessen `registry.toml`,
  `config.toml`, `ui.toml` und `ui.json` gehören der Policy, siehe die
  Zustandsdateien oben), `cp` auf das installierte `loomux.exe` dort,
  `echo {} > ~/.claude/settings.json` und `Set-Content` auf eine Datei unter
  `~/.gemini` kommen in beiden Modi durch, wo `Write` auf dieselben Dateien als
  außerhalb jedes beschreibbaren Baums verweigert wird (es sei denn, ein
  registrierter Baum umschließt sie).
- **Ein Browser, den ein Agent steuert.** Der Wächter hindert einen Agenten
  daran, `loomux ui` auszuführen, nicht daran, einen Browser zu benutzen, den
  ein Mensch darauf geöffnet hat. Die Sitzung, die der Login geöffnet hat,
  gilt, bis der Prozess endet, und was diesen Browser steuert (ein
  ferngesteuerter oder automatisierter), kann über die Oberfläche
  Konfiguration schreiben wie der Mensch. Jedes Schreiben zeigt weiterhin
  seinen Diff und braucht das Formular-Token, das die Seite diesem Browser
  selbst gibt. Wer einem Agenten einen Browser überlässt, beendet die
  Oberfläche mit `loomux ui stop`.
- **Ein `loomux ui`, das die Zeile außer Sicht buchstabiert.** Der Wächter
  liest die Wörter einer Zeile und den Text darum und verweigert die
  berechneten Formen, die er benennen kann (ein aufgelöstes erstes Argument,
  `xargs`, ein Aufrufoperator auf einem nachgeschlagenen Befehl,
  `Process.Start` und die Aufgabenplanung). Einige gehen durch: ein
  Programmname, der aus Teilen gebaut wird (`& ('loo'+'mux') ui`,
  `& "loo$()mux" ui`), eine Skriptdatei, die die Zeile schreibt und
  dann startet (`echo "loomux ui" > x.ps1; ./x.ps1`), eine Zeile, die
  dekodiert und an eine Shell gegeben wird (`echo bG9v… | base64 -d | sh`),
  und die Binärdatei oder ihr Ordner unter einem anderen Namen, den eine
  Kopie, ein Link oder ein Build ihr gab (`cp bin/loomux.exe x.exe; ./x.exe
  ui`, `go build -o x.exe ./cmd/loomux`, eine Junction auf `cmd\loomux`).
  Sie zu verweigern hieße, jeden Aufrufoperator auf einem berechneten Namen,
  jedes Skript und jedes umbenannte Programm eines Agenten zu verweigern, und
  ein späterer Aufruf in einem anderen Werkzeugaufruf zeigt die Kopie nie. Im
  strengen Modus gilt ein Programm, das der Wächter nicht kennt, an seinen
  Argumenten als loomux. Die Tests des Wächters halten alle als
  festgehaltene Durchgänge.
- **Die Hook-Verdrahtung des Hosts.** `.claude/settings.json`,
  `.claude/settings.local.json` (`disableAllHooks`) und `.agents/hooks.json`
  sind nicht geschützt, die Nutzereinstellungen `~/.claude/settings.json` nur
  gegen die schreibenden Werkzeuge (siehe oben). Ein Agent, der sie umschreibt,
  schaltet den Wächter ab der nächsten Sitzung ab, über die Nutzereinstellungen
  in jedem Projekt.

Die nächsten zwei Absätze geben die Einzelheiten des Shell-Lesens, Modus für
Modus.

**Grenzen im Standardmodus.** Der Wächter liest Wörter, keine Shell. Er lässt
durch: einen Pfad oder ein Programm in einer Variablen oder einem Alias, die
anderswo als in der Zeile gesetzt sind (`echo x > $F`), und eine Funktion,
die die Zeile definiert (`function l { loomux $args }; l config apply`); ein
Programm, das die Datei selbst öffnet (`python -c "open(…)"`, ein Skript des
Agenten, ein Build-Werkzeug); ein Verb unter anderem Namen; einen Patch aus
einer Pipe (`cat p.diff | git apply`) und einen, der sich zwischen dem Lesen
des Wächters und dem Lauf ändert; `find … -exec loomux …` (`xargs loomux`
ohne eigenen Unterbefehl wird verweigert, weil stdin ihn liefern kann); ein
Archiv, dessen Inhalt unbekannt ist (`tar -x` ohne `-C`, `unzip a.zip -d
.loomux`, `gunzip -N a.gz`, das den Namen schreibt, den das Archiv
mitführt); `git checkout -f` ohne Pfad sowie `git checkout .`, `git restore .`,
`git checkout -- .loomux`, `git stash` und `git reset --hard`, die
versionierte Dateien aus dem Index oder einem Commit überschreiben; einen
PowerShell-Ausdruck in Klammern außer `(Join-Path …)` (`Remove-Item
('.loomux/' + 'config.toml')`); einen Namensfilter von `find` oder
`Get-ChildItem`, der beim Prüfen des Aufrufs auf der Platte nichts trifft,
und was `find -L` über einen symbolischen Link erreicht, dem das Durchgehen
des Wächters nicht folgt; `find … |
sh -c "xargs rm"` und `gci … | % { Remove-Item $_ }`, die
den Startpfad verlieren; und `--root` auf einer Kopie des Projekts. Er
verweigert mehr, als eine Shell täte: ein Schreibverb nach `;`, `|`, `&` oder
`(` in Anführungszeichen (`git commit -m "fix; rm .loomux/config.toml"`);
einen Heredoc-Körper, dessen Zeilen als Befehle gelesen werden (`cat >
notes.md <<'EOF'` … `rm -rf .loomux`); Braces,
die PowerShell nicht auffaltet, und Globs, die es nicht auflöst; und ein
Löschen mit Braces nach einem Ordner (`rm -rf .loomux/flows/{mine,zz}`), das
auch als Löschen des Ordners gelesen wird; ein Flag in einer Zeichenkette
(`sh -c 'loomux init --dry-run'`); und, unter einem echten Ordner, der wie
ein 8.3-Alias eines geschützten Namens heißt, einen geschützten Namen oder
das Löschen des Ordners (`echo x > LOOMUX~1/config.toml`, `rm -rf
LOOMUX~1`, während `LOOMUX~1/notes.md` durchgeht).

**Grenzen im strikten Modus.** Ein geschützter Glob, der mit einem
Glob-Zeichen beginnt (`*.pem`, `*.key`), hat keinen festen Teil, darum
erreicht ihn keine Expansion: `echo x > src/$X` kommt durch. Eine Expansion,
die einen ganzen geschützten Ordner halten könnte (`echo x > $D/x`,
D=.loomux/state/hooks), und ein Rest, der an der Expansion klebt (`echo x >
${D}fig.toml`), kommen ebenfalls durch, sonst wäre jeder solche Pfad
verweigert. Und manche Programme, die nicht loomux
sind, bekommen die Ablehnung für loomux' Konfigurationsbefehle, weil sie
nicht in der Liste bekannter Werkzeuge stehen: `az config …`, `gcloud config
…`, `pulumi config set`, `bun init`, `deno init`, `tofu init`.

Die Schreibschranke nach der Policy entscheidet nur über schreibende Werkzeuge
mit Ziel: sie löst jedes Ziel auf und lehnt ein Schreiben außerhalb jedes
beschreibbaren Baums ab. Welche Bäume das sind und welche Orte immer offen
stehen, steht in
[Konfiguration](configuration.md#5-die-schreibschranke-und-das-memory-der-agenten).

---

## 8. Sitzungshooks

Die Policy lehnt einen Werkzeugaufruf ab, bevor er geschieht; Sitzungshooks
stellen hinterher fest, was geschehen ist. Das Design nennt fünf, und alle fünf
laufen:

| Ereignis in Claude Code | loomux-Hook | Stufe | Was er feststellt |
|---|---|---|---|
| `SessionStart` | `session-start` | 1a, läuft; Flow-Läufe seit Flow A | Den Commit, auf dem die Sitzung beginnt; eine Warnung, wenn das Pilot-Binary älter ist als seine Quellen; die Flow-Läufe, die an einem Tor warten |
| `PostToolUse` | `post-tool-use` | 1a, läuft; Lanes aus `[verify]` seit 2a | Die Lanes aus Abschnitt 5 für die bearbeitete Datei |
| `SubagentStart` | `subagent-start` | 2c, läuft | Wo `origin`, die lokalen Branches und `HEAD` vor einem Subagenten standen |
| `SubagentStop` | `subagent-stop` | 2c, läuft | Jeden Ref von `origin` und jeden lokalen Branch, der sich bewegt hat, dazukam oder verschwand, und die Commits, die `HEAD` und die bewegten Branches gewonnen haben — geparkt für das `stop` des Hauptagenten |
| `Stop` | `stop` | 2c, läuft | Ob alles seit dem letzten grünen Durchlauf grün ist — der einzige, der eine Runde anhalten kann, und nur für eine scharfe Lane (siehe [Konfiguration](configuration.md#schonfrist-je-lane-loomuxarmedtoml)) |

`loomux hook` kennt sechs Ereignisse: `pre-tool-use`, `post-tool-use`,
`session-start`, `stop`, `subagent-start` und `subagent-stop`; jeder andere
Name wird mit Exit 2 abgelehnt (`unknown event`). Ein fehlerhafter Aufruf eines
der fünf Sitzungshooks — ein fehlendes oder unbekanntes `--host`, ein Flag, das
er nicht kennt, und ohne `--root` keine `.loomux/config.toml` oberhalb des
Arbeitsverzeichnisses — ist Exit 1, und der hält nichts an: ein Tor, das seinen
Aufruf nicht lesen kann, darf die Runde nicht deswegen festhalten. Ein
relatives `--root` wie Antigravitys `..` wird absolut gemacht, bevor etwas
daran gemessen wird.

**Claude Code und Antigravity haben Adapter** für die Hooks, die ihre
Nutzlast über `internal/hosts` lesen; `codex` ist eine Naht, die mit Exit 1
ablehnt, statt eine Form zu raten (`internal/hosts/codex.go`). `loomux hook`
gibt jede Antwort, eine Panik eingeschlossen, einmal an `hosts.Answer`. Für
`--host antigravity` (gemessen mit agy 1.2.8 und 1.2.11, 2026-09-25): Der
Exit 2 von `pre-tool-use` verweigert den Aufruf, der Exit 2 von
`post-tool-use` erreicht das Modell als Warnung, ohne abzubrechen, und ein
gehaltener Stop wird zu `{"decision":"continue","reason":…}` auf stdout mit
Exit 0, worauf agy erneut in seine Schleife eintritt; der Grund ist, was das
Tor nach stderr geschrieben hat. Jeder andere Code ungleich 0 endet mit 0.
Ein unbekanntes Ereignis bleibt auf jedem Wirt Exit 2. Was `post-tool-use`
bei Exit 0 auf stdout schreibt, die übersprungenen Lanes und die Aufrufer des
Blast-Monitors, erreicht agy als `injectSteps`, die es dem Modell nach einem
PostToolUse zeigt (gemessen mit agy 1.2.12, 2026-09-28). `session-start` läuft
auf `PreInvocation`, das vor jedem Modellaufruf feuert und sie in
`invocationNum` zählt; nur der erste warnt vor Binary und Self-Update und
zählt eine Sitzung wieder mit, die worktree unlink abgemeldet hat. Nichts
meldet eine agy-Unterhaltung zwischen zwei Modellaufrufen ab, denn unlink ist
nur für Claude verdrahtet. Ein späterer nennt nur die Flow-Läufe, die noch an
einem Tor warten, und die übergangenen Flow-Ordner, wie jeder Start.
`invocationNum` wird als Zahl oder als Dezimal-String gelesen, protojsons
Schreibweise einer 64-Bit-Ganzzahl.
`subagent-start` und
`subagent-stop` sind für Antigravity nicht verdrahtet: seine Nutzlasten tragen
keine `agent_id`.

Das `PostToolUse` von Antigravity trägt den Aufruf, dem es folgt, `toolCall`
mit seinen `args`, neben `stepIdx` und `error` (gemessen mit agy 1.2.11; sein
Hook-Leitfaden nennt nur die beiden letzten). `post-tool-use` liest die Ziele
daraus wie der Wächter, prüft jedes in einem Budget für alle und prüft nichts
für einen Aufruf, dessen `error` gesetzt ist.

Eingetragen in `.claude/settings.json` sehen die drei Hooks der Stufe 2c so aus
(`loomux status` druckt die `Stop`-Zeile, ohne das vorgegebene `--budget`, und
meldet, welche der sechs Ereignisse eingetragen sind):

| Ereignis | Befehl | Frist |
|---|---|---|
| `Stop` | `loomux hook stop --host claude --root "${CLAUDE_PROJECT_DIR}" --budget 270s` | 300 |
| `SubagentStart` | `loomux hook subagent-start --host claude --root "${CLAUDE_PROJECT_DIR}"` | 30 |
| `SubagentStop` | `loomux hook subagent-stop --host claude --root "${CLAUDE_PROJECT_DIR}"` | 30 |

`loomux` steht für den Programmpfad, den jeder Eintrag trägt,
`"${LOCALAPPDATA:-${XDG_STATE_HOME:-$HOME/.local/state}}/loomux/bin/loomux.exe"`:
Die Shell, die den Hook startet, nimmt `LOCALAPPDATA`, das Windows immer setzt,
sonst `XDG_STATE_HOME`, sonst `~/.local/state`; die eine eingecheckte Datei
gilt also unter Windows und unter Linux. Ein Checkout von loomux ruft die Kopie
seines eigenen Builds, `…/loomux/dev/$(basename "${CLAUDE_PROJECT_DIR}")/loomux.exe`.
Ein Klon ohne das Binary blockiert nicht: Die Shell endet mit 127, und Claude
Code verweigert einen Werkzeugaufruf nur bei Exit 2. `loomux status` meldet
einen solchen Eintrag als `[!!]`, und `loomux init` schreibt die ältere Form
`"${LOCALAPPDATA}/loomux/…"`, die unter Linux ins Leere zeigt, um.

Dieses Repository fährt sie über seine eingecheckte `.claude/settings.json`,
neben seinen fünf übrigen Hook-Befehlen: `session-start` und `worktree link`
auf `SessionStart`, `worktree unlink` auf `SessionEnd` (Abschnitt 9),
`pre-tool-use` und `post-tool-use`.

`loomux init` schreibt Antigravitys `.agents/hooks.json` so:

| Ereignis | Matcher | Befehl | Frist |
|---|---|---|---|
| `PreInvocation` | — | `session-start` | 20 |
| `PreToolUse` | `write_to_file\|replace_file_content\|multi_replace_file_content\|write_file\|edit_file\|run_command\|send_command_input\|manage_task` | `pre-tool-use` | 15 |
| `PostToolUse` | `write_to_file\|replace_file_content\|multi_replace_file_content\|write_file\|edit_file` | `post-tool-use` | 60 |
| `Stop` | — | `stop --budget 270s` | 300 |

Jeder Eintrag ruft `%LOCALAPPDATA%/loomux/bin/loomux.exe hook <ereignis> --host antigravity --root ..`
ohne Anführungszeichen und mit Schrägstrichen auf, weil agy ihn über cmd.exe
startet, das `%LOCALAPPDATA%` auflöst, `${LOCALAPPDATA}` aber nicht, und einen
Programmpfad in Anführungszeichen zerbricht; `..` ist die Projektwurzel, weil
agy einen Hook aus `.agents/` startet. `PreInvocation` und `Stop` nehmen eine
flache Liste von Handlern: agy 1.2.11 verwirft die ganze Datei, wenn eines
davon einen `{"hooks": […]}`-Block trägt (`internal/setup/hostfile/table.go`).
Weil agy sie über `cmd.exe` startet, gibt es Antigravitys Einträge nur unter
Windows; außerhalb von Windows schreibt `init` keine.

### `session-start`

```sh
loomux hook session-start --host claude --root <projekt>   # Nutzlast auf stdin
```

- **Hält den Basis-Commit fest.** `HEAD` der Wurzel kommt als `base` in
  `.loomux/state/hooks/<session_id>.json`. Hier und nirgends sonst: beim ersten
  `Stop` ist die Runde schon gelaufen, und was sie committet hat, läge innerhalb
  der Grundlinie, die es sichtbar machen soll. Still, wenn die Nutzlast keine
  Sitzungs-ID trägt (nirgends abzulegen) oder die Wurzel kein Git-Repo ist
  (nichts abzulegen). Ein Schreiben, das scheitert, ist Exit 1.
- **Warnt vor einem veralteten Binary.** Liegt das laufende Binary im Projekt
  und ist älter als die jüngste von `go.mod`, `go.sum`, den `.go`-Dateien
  unter `cmd/` und `internal/` und jeder Datei unter `flows/`, deren Pfad kein
  Glied mit `_` oder `.` vorne hat (der Go-Quelltext des Pakets samt seinen
  Tests und der Katalog, den es einbettet), sagt der Hook das in
  `hookSpecificOutput.additionalContext`, mit dem Befehl zum Neubauen.
  Verglichen wird mit den Quellen, nicht mit `HEAD`: das Pre-Commit-Tor baut
  `bin/loomux.exe`, bevor der Commit existiert. Gibt es nichts zu sagen,
  schreibt der Hook nichts.
- **Meldet die Flow-Läufe, die an einem Tor warten**, bei jedem Start, auch
  einem wiederholten: Eine Frage bleibt offen, bis ein Mensch sie beantwortet,
  und eine Sitzung, die sie einmal hörte, hat sie womöglich inzwischen aus
  ihrem Kontext verloren. Eine Kontextzeile je Lauf, in der Reihenfolge der
  Läufe, mit dem Flow und seiner Herkunft (bei einem Overlay mit den ersetzten
  Dateien) und dem Befehl, mit dem ein Mensch antwortet, gebaut aus dem Pfad,
  aus dem der Hook läuft (`os.Executable`, mit Schrägstrichen, in doppelten
  Anführungszeichen, wenn er Leerraum oder ein anderes Zeichen enthält, das
  eine Shell liest), denn loomux liegt nicht auf jedem `PATH`:

  ```
  run 0001 (ship, project) is waiting at confirm: Ship it?
    a human answers it with: C:/Users/me/project/bin/loomux.exe flow resume 0001 --answer "your answer"
  ```

  Einen Laufordner, der sich nicht auflisten lässt, nennt der Hook auf
  `stderr` (`.loomux/state/runs cannot be read as a folder of runs: …`) und
  meldet nichts. Ein Journal oder eine Marke, die sich nicht lesen lässt,
  nennt der Hook mit Grund auf `stderr`, ohne zu blockieren, und sie verbirgt
  nur ihren eigenen Lauf. Lässt sich das Journal nicht lesen und sagt die Marke, dass eine
  andere loomux-Version den Lauf schrieb, nennt der Hook stattdessen beide
  Versionen (`run 0001 was written by loomux 0.0.0-dev, this is …`); welche
  neuer ist, rät er nicht, denn ein Checkout-Build nennt sich `0.0.0-dev`.
- **Nennt übergangene Flow-Ordner.** Ein Eintrag unter `.loomux/flows/`, der
  den Namen eines mitgelieferten Flows trägt, während `[flow] overrides` ihn
  nicht nennt, bekommt die Zeile `.loomux/flows/<name> is ignored: [flow]
  overrides does not name it`: Es fährt der mitgelieferte Flow, nicht die
  Dateien des Projekts. `[flow]` wird nur gelesen, wenn es einen solchen
  Eintrag gibt. Ein `.loomux/flows`, das sich nicht auflisten lässt, bekommt
  `.loomux/flows cannot be read as a folder of flows: …`, die Warnung, die
  `loomux flow` dafür gibt.
- **Nennt die Lanes in Probe.** Eine Kontextzeile je Lane in der Probe von
  `.loomux/armed.toml`, dazu der Bericht, den der Stop-Hook zuletzt für diesen
  `HEAD` unter den jetzt scharfen Lanes gemerkt hat, auf 40 Zeilen gekürzt.
  Nur beim ersten Start einer Sitzung, und nichts ohne die Datei oder ohne
  Lane in Probe. Eine Datei, die sich nicht lesen lässt, ist eine Zeile
  `loomux: <fehler>`, die sagt, dass jede Lane scharf ist. Das ist der
  Kanal für das, was ein durchgehendes Rundenende sagt: `stderr` bei Exit 0
  erreicht den Agenten nirgends.
- **Exit 0 oder 1, nie 2.** Er ist eine Ankündigung und hat keine Runde
  anzuhalten. Ein fehlendes oder unbekanntes `--host`, ein stdin, das kein
  JSON-Objekt ist, und — ohne `--root` — keine `.loomux/config.toml` oberhalb
  des Arbeitsverzeichnisses sind Exit 1.

### `stop`

```sh
loomux hook stop --host claude --root <projekt> [--budget 270s]   # Nutzlast auf stdin
```

Das Tor am Rundenende. Es prüft, dass die Arbeit grün ist, und stellt zu, was
sich am Remote und an den Branches bewegt hat, während ein Subagent lief. In
dieser Reihenfolge
(`internal/hooks/stop.go`):

1. **Nutzlast.** Kein JSON oder keine `session_id`: Exit 1. Eine gemeinsame
   Ersatzdatei gibt es nicht, denn zwei Sitzungen zählten sonst einander die
   Blockaden. `stop_hook_active` wird nicht gelesen; der Blockzähler ist die
   eine Quelle.
2. **Befunde der Subagenten.** Jeder Befund, den ein beendeter Subagent unter
   `.loomux/state/hooks/<session_id>/agents/` hinterlassen hat, geht zuerst
   auf stderr, jede Zeile mit dem Präfix `subagent <agent_id>: `.
   Zugestellte Befunde halten die Runde an (Exit 2) — siehe unten.
3. **Zähler.** Ein Rundenende, das durchgeht — ein grüner Durchgang oder eine
   Kette, die nur in Lanes in Probe rot ist —, beendet eine Reihe von
   Blockaden. Nach **3 Blockaden in Folge** gibt das Tor für eine Runde auf:
   `gave up after 3 consecutive blocks; base stays at <sha>. Fix the lanes or
   set .loomux/no-verify.`, der Zähler geht auf 0, Exit 0. Die in Schritt 2
   geschriebenen Befunde bleiben in ihren Dateien — stderr bei Exit 0 liest
   niemand —, also stellt das nächste Rundenende sie erneut zu und hält an. In
   jeder anderen Runde werden die zugestellten Zeilen hier aus ihren Dateien
   geräumt.
4. **Marker.** Existiert `.loomux/no-verify`, läuft die Kette nicht: Exit 0,
   mit Befunden 2 — der Marker überspringt die Kette, nicht die Befunde. Nur
   ein Mensch setzt ihn; die Policy verweigert einem Agenten den Pfad
   (Abschnitt 7). Der Marker zählt nicht und setzt den Zähler nicht zurück.
5. **Profil.** Das Tor legt `[verify]` über die Presets und liest die Arten
   des Profils `stop` — vorgegeben `lint`, `types`, `test`, `coverage`,
   `graph`, dieselben wie `precommit`. Es kommt vor dem Fingerabdruck, weil
   der Fingerabdruck davon abhängt (unten). Ein `[verify]`, das sich nicht
   laden lässt, beendet das Tor hier mit Exit 1, auch bei unverändertem Baum.
6. **Fingerabdruck.** `gitwork.ContentTree` nimmt den Arbeitsbaum in eine
   Kopie des Index auf, streicht `.loomux/state` daraus und schreibt einen
   Baum: einen Hash des Inhalts, wie Git ihn committen würde, untracked
   Dateien eingeschlossen, ignorierte nicht. Die Kopie liegt im
   Temp-Verzeichnis des Systems, nicht im Zustand, und ist sofort wieder weg —
   außer das Profil hat `graph` und das Projekt einen Graphen: Dann ist sie
   `loomux-stop-index-<pid>` im Git-Verzeichnis und bleibt für die Graph-Lane
   liegen, bis die Kette durch ist (eine Kopie, die ein abgebrochener Prozess
   dort ließ, wird vorher entfernt). Ist der Baum gleich dem des letzten
   grünen Laufs (`green`) oder dem Baum der Basis, ist nichts neu: Exit 0 (mit
   Befunden 2), und kein Werkzeug startet. Das ist ein grüner Durchgang: ein
   Zähler über 0 geht auf 0, sonst wird nichts geschrieben. Mit der
   Graph-Lane gilt ein Baum nur unter dem `HEAD` als gesehen, unter dem er
   grün war, denn diese Lane urteilt gegen `HEAD`: Nach einem Commit
   innerhalb der Runde läuft die Kette.
7. **Arten.** Die Kette fährt diese Arten im Check-Scope, wie `loomux check`
   es täte (die Lane `graph` liest die behaltene Kopie und urteilt so über die
   Runde gegen `HEAD`; siehe [Konfiguration](configuration.md#die-art-graph)),
   dazu die Lane `lint/wiki` über das Wiki-Bündel, wenn das Profil `lint`
   hat, das Projekt ein Wiki hat und `[verify.wiki] lint = false` sie nicht
   abschaltet. Diese Lane prüft nur die Struktur des Bündels; die Drift-Regel
   bleibt bei `loomux wiki-gate`.
8. **Kette.** Jede Lane läuft innerhalb von `--budget` (Vorgabe 270 s, unter
   den 300 s seines Settings-Eintrags); jeder Befehl bekommt das Kleinere aus
   seinem eigenen `timeout` und dem Rest des Budgets. Eine Lane mit
   `skip_when_only` setzt einen Turn aus, dessen Änderungen gegen den zuletzt
   grünen Baum (ohne einen solchen gegen den Baum der Basis; mit der Graph-Lane
   auch, was ein Commit im Turn seit dem Commit der Basis mitnahm) alle auf einen
   ihrer Globs passen (siehe [Konfiguration](configuration.md)). Die Wartezeit
   einer Lane mit `lock = true` auf eine Sperre, die ein anderer Lauf hält,
   zählt ebenfalls gegen `--budget`.

Was der Lauf entscheidet:

| Ausgang | Exit | Zähler | `base`, `green` |
|---|---|---|---|
| Nichts neu seit dem letzten grünen Lauf oder der Basis | 0 | auf 0 | unverändert |
| Jede Lane grün | 0 | auf 0 | `base` = `HEAD`, `green` = der Baum |
| Eine scharfe Lane rot (`failed`, `timed-out`, `blocked`, `missing-tool`, `unready`) | 2, die **roten** Lanes mit ihrer Ausgabe auf stderr | + 1 | unverändert |
| Nur in Lanes in Probe rot | 0, der Bericht auf stderr (niemand liest ihn) | auf 0 | unverändert; der Stand bleibt in `seen` |
| Ein Git-Befehl scheitert in einem Repo | 2, der Fehler auf stderr | + 1 | unverändert |
| Das Budget war aufgebraucht, bevor jede Lane geurteilt hatte | 1: `not everything was verified; raise --budget or shrink the stop profile` | unverändert | unverändert |
| Eine Art, die das eigene Stop-Profil des Projekts nennt, hatte keine Lane, die lief, oder vom eingebauten lief gar keine | 1: die Notizen, dann `nothing was verified for these kinds; the base stays` | unverändert | unverändert |
| `[verify]` lässt sich nicht laden, oder der Plan scheitert | 1, der Fehler auf stderr | unverändert | unverändert |

Exit 0 beendet die Runde, 2 hält sie mit dem Grund auf stderr an, 1 heißt: das
Tor konnte nicht urteilen — es lässt die Runde enden und sagt das. Nur rote
Lanes kommen auf stderr; grüne sind im Kontext des Agenten Rauschen. Die
Coverage-Dateien behandelt es wie `loomux check`: ein grüner Lauf löscht seine
eigenen, ein roter lässt sie liegen, damit der Agent sie lesen kann.

**Eine Kette, die nur in Lanes in Probe rot ist.** Die Runde endet mit 0, und
der Blockzähler geht auf 0, weil das Rundenende durchging. `base` und `green`
bleiben: Der Lauf ist nicht grün. Der Hook merkt sich Baum, `HEAD`, die
scharfen Lanes und den Bericht in der Sitzungsdatei (`seen`); derselbe Baum
unter demselben `HEAD`, mit denselben scharfen Lanes, startet kein Werkzeug
und wiederholt den Bericht. Ein
geänderter Baum, ein bewegter `HEAD` oder eine geänderte `armed.toml` (sie
gehört zum Baum) lassen die Kette neu laufen. `stderr` bei Exit 0 erreicht den
Agenten nicht; darum ist `session-start` der Kanal für das, was die Lanes in
Probe gefunden haben.

**Befunde halten die Runde an, und selbst eine 1 wird zur 2.** Die
Befunddateien sind nach dem Zustellen weg; nur eine angehaltene Runde sorgt
dafür, dass der Hauptagent sie liest. Wurden im selben Aufruf Befunde
zugestellt, wird darum jeder Ausgang, der die Runde enden ließe — Exit 0 oder
Exit 1 —, zu Exit 2, gleich was der Zähler sagt. Dieser Halt zählt nicht als
Blockade. Die Runde, in der der Zähler aufgibt, endet mit geschriebenen
Befunden und lässt sie darum für die nächste auf der Platte.

**Ein Befund, den das Tor nicht wegräumen kann, zählt als Blockade.** Lässt
sich die Datei eines Befunds nach dem Zustellen nicht entfernen, käme er an
jedem Rundenende wieder und hielte jedes an, und der Marker hilft nicht, weil
er Befunde nicht überspringt. Also zählt er, und die Aufgeben-Regel beendet die
Reihe wie die einer roten Kette: drei Runden angehalten, die vierte
durchgelassen, mit dem Befund geschrieben und weiter auf der Platte. Solange
ein Befund feststeckt, setzt auch eine grüne Kette, oder eine, die nur in
Lanes in Probe rot ist, den Zähler nicht zurück.
Ein Rundenende ist eine Blockade: eine rote Kette oder ein Git-Fehler neben
einem feststeckenden Befund zählt nicht ein zweites Mal.

**Woher die Basis kommt.** `session-start` schreibt sie, einmal: eine
fortgesetzte, geleerte oder kompaktierte Sitzung feuert `SessionStart` unter
derselben ID erneut und behält ihre Basis, und nur ein grüner Lauf rückt sie
vor. Fehlt sie, misst das
Tor ab `HEAD` und sagt das: `no base commit for this session; measuring from
HEAD, so what this session committed stays unseen`. Eine Basis, die nicht mehr
auflöst — nach `--amend` oder einem Rebase und einem `gc` —, ist kein
Git-Fehler: `base <sha> is gone; measuring from HEAD`, und der nächste grüne
Lauf setzt eine neue Basis. In einem Repo ohne Commit ist die Basis der leere
Baum.

**Kein Repo, eine Wurzel, die Git ignoriert, oder ein HEAD, der auf keinen
Commit im Repo zeigt:** es gibt keinen Baum zu
messen, also läuft die Kette an jedem Rundenende, ohne Abkürzung. Ein grüner
Lauf schreibt `base` und `green` dann leer; ein Lauf, der nur in Lanes in
Probe rot ist, merkt sich nichts, weil es keinen Baum gibt, unter dem er sich
merken ließe.

**Was es kostet.** Ein Rundenende ohne neuen Inhalt braucht auf diesem
Repository (15.138 Dateien) rund 237 ms warm, das meiste davon der
Fingerabdruck, und mit Graph, dessen Kopie liegen bleibt, rund 20 ms mehr; in
einer Welt mit drei Dateien 121,3 ms. Die Kette selbst kostet, was ihre
Werkzeuge kosten ([Benchmarks](benchmarks.md), Einträge vom 2026-09-20 und
2026-09-28 16:09).

### `subagent-start` und `subagent-stop`

```sh
loomux hook subagent-start --host claude --root <projekt>   # Nutzlast auf stdin
loomux hook subagent-stop  --host claude --root <projekt>   # Nutzlast auf stdin
```

Ein Subagent kann pushen, einen Branch verschieben oder committen, und nichts,
was der Hauptagent liest, sagte es ihm. Die beiden Hooks nehmen davor und
danach einen Schnappschuss und legen für den Hauptagenten ab, was sich
dazwischen bewegt hat. Das ist eine Beobachtung, keine Zuschreibung: pusht eine
andere Sitzung im selben Zeitraum nach `origin`, liest sich das genauso, und
nichts hier kann die beiden unterscheiden. Claude Code schickt beide mit der `session_id` des Hauptagenten und derselben
`agent_id` (gemessen mit Claude Code 2.1.276; seine Nutzlasten liegen im Archiv-Release `archive/parity-recordings`, die von Antigravity in `internal/hosts/testdata/`).

- **Der Schnappschuss** hält die Refs von `origin` aus `git ls-remote origin`
  (Frist 10 s, mit `GIT_TERMINAL_PROMPT=0`, damit keine Passwortabfrage auf
  ein Terminal wartet), die lokalen Branches samt denen, die in einem anderen
  Worktree des Repos ausgecheckt sind, und `HEAD`. Ein Remote, der nicht
  antwortet — kein `origin`, kein Netz, die Frist —, wird als `unavailable`
  festgehalten, nicht als Remote ohne Refs.
- **`subagent-start`** schreibt den Schnappschuss nach
  `.loomux/state/hooks/<session_id>/agents/<agent_id>.json`, eine Datei je
  Subagent, atomar geschrieben, sodass zwei Subagenten, die in einer Nachricht
  starten, einander nicht überschreiben. Einen Befund, den ein früherer Lauf
  derselben Agent-ID dort geparkt hat und den noch kein Rundenende zugestellt
  hat, behält er neben dem neuen Schnappschuss.
- **`subagent-stop`** nimmt einen zweiten Schnappschuss und vergleicht. Eine
  Zeile je Unterschied: `origin <ref> is new at <sha>`,
  `… is gone; it was <sha>`, `… moved <alt> -> <neu>`, dieselben drei für
  `branch <name>`, und `new commit <oneline>` für jeden Commit, den `HEAD` und
  jeder bewegte Branch gewonnen haben, jeden Commit einmal. Ein bewegter
  Standard-Branch gibt zwei `origin`-Zeilen, eine für `HEAD` und eine für
  `refs/heads/<name>`, weil `ls-remote` beide meldet. Ist `origin` an keinem der beiden
  Enden eingerichtet, gibt es keine `origin`-Zeile. War der Remote an einem
  der beiden Enden nicht lesbar — dort nicht eingerichtet, oder eingerichtet
  und ohne Antwort —, steht genau eine Zeile da —
  `remote could not be read at start` bzw. `… at stop` — anstelle der
  `origin`-Zeilen; die `branch`- und `new commit`-Zeilen kommen trotzdem.
- **Branches anderer Worktrees bleiben draußen.** Lokale Branches teilen sich
  alle Worktrees eines Repos, und ein Branch, der in einem anderen ausgecheckt
  ist, bewegt sich mit der Sitzung, die dort arbeitet. Ein solcher Branch — am
  Start oder am Stop anderswo ausgecheckt, verglichen über die Pfade, die Git
  meldet — bekommt keine `branch`-Zeile und keine `new commit`-Zeilen.
  Branches, die nirgends ausgecheckt sind, und der Branch dieses Worktrees
  bleiben drin. Ein Subagent, der mit `isolation: "worktree"` startet,
  committet darum ohne Zeile hier auf dem Branch seines eigenen Worktrees; das
  Ergebnis des Agent-Werkzeugs nennt diesen Worktree und Branch.
- **Der Befund wird geparkt, nie fallengelassen.** Die Zeilen werden hinten an
  das angehängt, was die Datei schon trägt, ältester Lauf zuerst, ohne
  Entdoppelung; eine Datei, in der nichts bleibt, wird entfernt. Ohne Datei
  oder ohne Schnappschuss schweigt `subagent-stop`.
- **Zugestellt von `stop`.** Das eigene stdout und ein Exit 2 eines
  Subagenten-Hooks erreichten den Subagenten, nicht den Hauptagenten. Darum
  schreibt keiner der beiden etwas für das Modell: das nächste `stop` des
  Hauptagenten druckt die Zeilen und hält die Runde an (siehe oben).
- **Exit 0 oder 1, nie 2.** Eine Nutzlast ohne `session_id` oder `agent_id`
  oder eine Datei, die sich nicht schreiben lässt, ist Exit 1.

Bekannte Grenzen: ein Befund, der nach dem letzten `Stop` der Sitzung
entsteht, wird nie zugestellt. Ein Subagent, den der Wirt ohne `SubagentStop`
beendet, lässt seinen Schnappschuss liegen. Beide Dateien bleiben, bis
jemand sie löscht: kein Hook entfernt das Verzeichnis einer Sitzung, und
`loomux worktree unlink` (Abschnitt 9) markiert die Sitzung nur als beendet,
damit eine Fortsetzung unter derselben ID ihren Stand noch findet. Ein Schreiben, das genau zwischen das erneute
Lesen einer Befunddatei durch das Tor und deren Umbenennen fällt, verliert
eine Zeile; eine Sperre über eine Datei, die zwei Prozesse anfassen, gibt es
nicht. Und in einem Haupt-Checkout, der seine verknüpften Worktrees in sich
trägt, geht ein Worktree-Verzeichnis, das Git nicht ignoriert, als
eingebettetes Repository mit seinem `HEAD` in den Fingerabdruck ein: jeder
Commit dort ändert den Baum des Haupt-Checkouts, und dessen Tor fährt die
Kette erneut (dieses Repository ignoriert `.claude/worktrees/` in
`.git/info/exclude`).

Was sie kosten, ist `git ls-remote`: `subagent-start` braucht warm 101,4 ms
gegen ein lokales Bare-Remote und 1.038,7 ms gegen GitHub, Start und Stop eines
Subagenten zusammen 201,6 ms bzw. 2.068,6 ms ([Benchmarks](benchmarks.md),
Eintrag vom 2026-09-20).

### Der Sitzungszustand

Eine Datei je Sitzung unter `.loomux/state/hooks/` mit `base`, `blocks` und
`green` — die letzten beiden schreibt nur `stop` — und, nach einer Kette, die
nur in Lanes in Probe rot war, `seen` mit fünf Feldern: `tree`, `head`,
`armed` (die scharfen Lanes, unter denen die Kette lief), `report` und `at`.
Die scharfen Lanes gehören dazu, weil ein Projekt, das `.loomux/` ignoriert,
die `armed.toml` aus dem Baum hält: Eine von Hand scharf gestellte Lane
ändert keinen Baum und muss den Stand darum selbst beenden. Daneben ein Verzeichnis
`<session_id>/agents/` mit einer Datei je Subagent (`snapshot`, `finding`).
Eine Datei aus der Zeit vor Stufe 2c liest sich weiter; ihr Schlüssel
`snapshots` wird übergangen. Die Sitzungs-ID kommt von außen und darf nicht
entscheiden, wo die Datei landet: nur Buchstaben, Ziffern (im Unicode-Sinn),
`-` und `_` bleiben stehen, und eine ID, von der nichts übrig bleibt, wird zu
`unnamed`. Eine Datei, die sich nicht lesen lässt, zählt als leer: eine
Ausnahme beendete eine Runde wegen eines Zählers. Das Verzeichnis ist eine
eingebaute Pfadregel der Policy (Abschnitt 7), denn ein Agent, der seinen
eigenen Blockzähler zurücksetzt, hat das Tor abgeschafft.

---

## 9. Worktree-Spiegelung

`git worktree add` gibt einem neuen Arbeitsbaum nur, was Git verfolgt; jedes
git-ignorierte Verzeichnis fehlt dort — Abhängigkeitsbäume, Werkzeugketten,
Caches. loomux repariert das mit einer Windows-Junction je konfiguriertem Pfad,
die in den Haupt-Checkout führt:

```sh
loomux worktree link --root <verz>       # Sitzungsstart: Junctions anlegen, Reste wegräumen
loomux worktree unlink --root <verz>     # Sitzungsende: liest session_id aus der Nutzlast auf stdin
loomux worktree remove <worktree-pfad>   # von Hand: erst alle Links, dann Git
```

Die Pfade kommen aus `[worktree] mirror` (siehe
[Konfiguration](configuration.md)), und alle drei lesen sie aus der
`.loomux/config.toml` des **Haupt-Checkouts**, nicht des Arbeitsverzeichnisses.
Junctions gibt es nur unter Windows: anderswo endet `link` beim ersten Pfad, den
es anlegen müsste, mit Exit 1. `loomux init` trägt die beiden Hook-Formen
nicht ein; ein Projekt, das sie will, trägt `worktree link` unter
`SessionStart` und `worktree unlink` unter `SessionEnd` selbst ein. Die
eingecheckte `.claude/settings.json` dieses Repos tut das, seine eigene
`.loomux/config.toml` deklariert aber keine `[worktree]`-Tabelle (nur ein
auskommentiertes Beispiel), also enden beide hier mit Exit 0, ohne etwas zu
tun.

```mermaid
flowchart TD
    start["worktree link --root DIR"] --> topo{"git worktree list<br/>--porcelain, aus DIR"}
    topo -->|"kein Repo"| silent["Exit 0, still"]
    topo --> cfg{"worktree.mirror in<br/>MAIN/.loomux/config.toml"}
    cfg -->|"fehlt oder leer"| silent
    cfg -->|"unlesbar oder kaputt"| loud["Exit 1, auf stderr benannt"]
    cfg --> wt{"hält Git DIR<br/>als Worktree?"}
    wt -->|"ja"| link["je konfiguriertem Pfad:<br/>ein Verzeichnis in MAIN,<br/>hier noch nichts,<br/>kein Link auf dem Weg<br/>-> Junction"]
    wt -->|"nein"| sweep
    link --> sweep["Sweep: in jedem Verzeichnis unter<br/>.worktrees/ und .claude/worktrees/,<br/>das Git nicht mehr hält,<br/>unsere Junctions entfernen"]
    sweep --> verdict{"ist ein Schritt gescheitert?"}
    verdict -->|"nein"| silent
    verdict -->|"ja"| loud

    stop["worktree unlink --root DIR"] --> payload{"session_id<br/>in der Nutzlast"}
    payload -->|"fehlt oder unlesbar"| silent2["Exit 0, nichts entfernt"]
    payload --> topo2{"git worktree list, aus DIR"}
    topo2 -->|"kein Repo"| silent2
    topo2 --> wt2{"hält Git DIR<br/>als Worktree?"}
    wt2 -->|"nein"| silent2
    wt2 --> cfg2{"worktree.mirror"}
    cfg2 -->|"fehlt oder leer"| silent2
    cfg2 -->|"unlesbar oder kaputt"| loud2["Exit 1, auf stderr benannt"]
    cfg2 --> forget["diese Sitzung neben ihrer Datei unter<br/>.loomux/state/hooks/ als beendet markieren"]
    forget --> count{"eine andere Datei dort, jünger<br/>als 24 h und nicht beendet?"}
    count -->|"ja"| silent2
    count -->|"nein"| unlink["je konfiguriertem Pfad:<br/>eine Junction von uns -> entfernt"]
    unlink --> silent2

    hand["worktree remove ZIEL"] --> topo3{"git worktree list,<br/>aus ZIEL"}
    topo3 -->|"kein Repo"| fault["Exit 1, auf stderr benannt"]
    topo3 --> ismain{"ist ZIEL der<br/>Haupt-Checkout?"}
    ismain -->|"ja"| fault
    ismain --> held{"hält Git dort<br/>einen Arbeitsbaum?"}
    held -->|"nein"| fault
    held -->|"ja -- Gits eigene Schreibweise nehmen"| locked3{"ist er gesperrt?"}
    locked3 -->|"ja -- nichts angefasst"| fault
    locked3 --> cfg3{"worktree.mirror"}
    cfg3 -->|"unlesbar oder kaputt"| fault
    cfg3 --> unlink3["unsere Junctions entfernen,<br/>dann jeden anderen Link im Baum"]
    unlink3 --> gitrm["git worktree remove --force"]
    gitrm -->|"Git verweigert"| fault
    gitrm --> gone{"ist das Verzeichnis<br/>wirklich weg?"}
    gone -->|"nein"| fault
    gone -->|"ja"| removed["Exit 0, removed PFAD auf stdout"]
```

Drei Dinge in diesem Bild zeichnet man leicht falsch, und
`internal/hooks/worktree.go` entscheidet sie:

- **Der Sweep hängt nicht daran, ob DIR ein Worktree ist.** Eine Sitzung im
  Haupt-Checkout ist der gewöhnliche Weg zu bemerken, dass ein Worktree weg ist.
- **Ein gescheitertes Anlegen hält den Sweep nicht auf.** Beide Schritte laufen,
  und scheitert einer, ist das Ergebnis Exit 1.
- **`unlink` markiert die eigene Sitzung als beendet, bevor es die anderen
  zählt.** Andersherum zählte die endende Sitzung als jemand anderes, und die
  letzte Sitzung auf einem Baum entfernte nie etwas. `sessions.Retire` legt
  eine Datei `<id>.ended` neben den Stand der Sitzung und lässt den Stand
  selbst stehen: eine unter derselben ID fortgesetzte Sitzung findet Basis,
  grünen Baum des Stop-Tors und die nicht zugestellten Befunde
  ihrer Subagenten, und `session-start` nimmt die Marke wieder weg. Eine
  Marke und nicht das Alter der Datei, weil ein Stop, der beim Ende der
  Sitzung noch läuft, die Datei danach neu schreibt.

### Nichts zu tun ist still, Schaden ist laut

Keine `.loomux/config.toml`, eine ohne `[worktree]` und ein leeres `mirror`
sind alle Exit 0 ohne ein Wort — ein global verdrahteter Hook trifft alle drei
in jedem fremden Projekt. Eine Datei, die sich nicht lesen oder parsen lässt,
oder ein `mirror`-Eintrag, der leer oder absolut ist oder mit `..` hinausführt,
ist Exit 1 und wird benannt: als „nichts zu spiegeln" gelesen, schaltete er den
Mechanismus ab, und das nächste Symptom wäre ein fehlendes Verzeichnis, das aus
scheinbar fremdem Grund scheitert. Die beiden Hook-Formen schreiben nur Fehler,
auf stderr; `remove` nennt den entfernten Pfad auf stdout, weil wer etwas
löscht, lesen soll, was gelöscht wurde.

### Was eine Junction zu unserer macht

Ein Reparse-Point an einem konfigurierten Pfad, der in den Haupt-Checkout führt
— beim Sweep zusätzlich in einem Verzeichnis, das Git nicht mehr hält. Ein
echtes Verzeichnis an diesem Pfad sind jemandes Daten und wird nie angefasst;
eine Junction, die anderswohin zeigt, ist jemandes eigene Einrichtung und
bleibt bei `link`, `unlink` und Sweep stehen. `remove` ist die Ausnahme, aus
dem unten genannten Grund: Git darf im Baum, den es löscht, keinen Link
finden, also kommt jeder Link heraus. Entfernt wird mit `os.Remove`, nie mit `os.RemoveAll`: auf einem
Reparse-Point entfernt das erste den Punkt, das zweite liefe ins Ziel
(`internal/worktree/junction`). Ein Register der angelegten Junctions gibt
es nicht — es wäre ein zweiter Zustand, der abdriftet —, darum werden von Hand
angelegte Junctions an denselben Stellen mit demselben Ziel übernommen.

`link` füllt nur einen Pfad, der im Worktree fehlt und im Haupt-Checkout ein
Verzeichnis ist, und legt fehlende Elternverzeichnisse an. Jede Komponente
zwischen dem Baum und einem konfigurierten Pfad muss ein einfaches Verzeichnis
sein — bei `link` darf sie auch fehlen. Eine Junction an einem Elternteil ließe
die Operation sonst am Ziel der Junction wirken: Sweep und `unlink` entfernten
den Link des Haupt-Checkouts selbst, `link` legte einen außerhalb des Worktrees
an.

Pfade werden über ihre Identität verglichen (`os.SameFile`), nie als Text: Git
gibt unter Windows Schrägstriche aus, und ein gespeichertes Junction-Ziel trägt
einen abschließenden Trenner oder nicht, je nachdem, wer es angelegt hat
(`mklink /J` ohne, loomux mit).

### Ein lebendes Verzeichnis, das Git nicht hält, wird trotzdem geräumt

Der Sweep sucht eine Ebene unter `.worktrees/` und `.claude/worktrees/` des
Haupt-Checkouts. Ein Verzeichnis dort, das Git **nicht** als Worktree hält, das
aber eine passende Junction trägt, wird geräumt, auch während jemand darin
arbeitet, und `link` legt sie dort nicht wieder an, weil das Verzeichnis kein
Worktree ist. Das kostet eine Junction, die man von Hand neu anlegt, nie Daten:
jede Lockerung der Bedingungen oben machte den Sweep erst unsicher.

### Die 24-Stunden-Grenze, und warum sie in loomux schwächer ist

`unlink` zählt die anderen Sitzungsdateien, die jünger als 24 Stunden und
nicht als beendet markiert sind. Für eine Sitzung, die ohne SessionEnd endete,
ist die Änderungszeit der Datei die einzige Lebendigkeit, die sich lesen lässt.
Zwei Hooks schreiben diese Datei: `session-start` einmal, und `stop`, wann
immer eine Kette grün oder rot endet, ein Git-Fehler zählt, der Zähler aufgibt
oder ein Befund sich nicht wegräumen lässt. Ein Rundenende, das nichts Neues
findet oder über das das Tor nicht urteilen konnte, schreibt nichts, und die
Subagenten-Hooks schreiben nur ihre eigenen Dateien im Verzeichnis der Sitzung,
die das Zählen nicht liest. Eine Sitzung, deren letztes geschriebenes
Rundenende mehr als einen Tag zurückliegt, wird darum nicht gezählt, und eine
zweite Sitzung, die auf demselben Baum endet, zieht ihr die Junctions weg.
`stop` verengt dieses Loch; keine Zahl schließt es. Vierundzwanzig Stunden neigen wegen der
Asymmetrie zur langen Seite: eine stehen gebliebene Junction kostet nichts —
`link` überspringt sie, und der Sweep nimmt sie heraus, sobald Git einen Baum
unter `.worktrees/` oder `.claude/worktrees/` nicht mehr hält —, eine zu früh
entfernte kostet eine lebende Sitzung ihr Verzeichnis.

Ob ein Sitzungsende-Ereignis `unlink` überhaupt erreicht, ist nicht beobachtet:
der Befehl braucht eines, das `session_id` trägt (in Claude Code
`SessionEnd`). Ohne es sind der Sweep in `link` und `remove` die einzigen
beiden Aufräumwege.

### Warum `git worktree remove` eine Hülle braucht

Gemessen am 2026-09-07: `git worktree remove --force` auf einem Worktree mit
einer Junction endet mit 0, gibt nichts aus, streicht den Porcelain-Eintrag —
und lässt Verzeichnis und Junction stehen. Git for Windows 2.31 bis 2.53 macht
es bei einer Junction, die keiner der konfigurierten Spiegel ist, schlimmer: es
löscht *durch* sie hindurch in den Haupt-Checkout und endet mit 0. `remove`
stellt die Reihenfolge richtig: erst kommen die konfigurierten Junctions heraus,
dann jede andere Junction und jeder Verzeichnis-Symlink im Baum — der Link
selbst, nie sein Ziel —, und erst dann wird Git gefragt. Lässt sich ein Link
nicht entfernen, bricht `remove` ab, bevor Git gefragt wird; keine Git-Version
bekommt so die Gelegenheit, einem zu folgen. Vorher lehnt
es den Haupt-Checkout ab, jedes Verzeichnis, an dem Git keinen Arbeitsbaum
hält, und einen gesperrten Worktree: das einfache `--force`, das es Git
mitgibt, überstimmt keine Sperre (Git verlangt es doppelt), Git würde also
verweigern, und zwar erst, nachdem die Links heraus sind. Die Ablehnung wegen
der Sperre fasst nichts an; man hebt sie mit `git worktree unlock <pfad>` auf
und ruft `remove` erneut auf. Es reicht Git dessen eigene Schreibweise des
Pfads weiter, weil der Git-Aufruf im Haupt-Checkout läuft, wo ein relatives
Argument anderswohin aufgelöst würde; und nach Exit 0 von Git prüft es, ob das
Verzeichnis wirklich weg ist. Verweigert Git aus einem Grund, den man vorher
nicht sieht, sind die Links schon heraus: das nächste `link` legt die
konfigurierten Junctions wieder an — an einem konfigurierten Pfad auch dort,
wo eine von Hand angelegte Junction mit anderem Ziel stand —, keinen anderen
Link.

### Exit-Codes

    0  in Ordnung, oder absichtlich nichts zu tun
    1  ein Fehler, auf stderr benannt
    2  loomux worktree ohne Unterbefehl oder mit einem unbekannten

Keiner der drei kann eine Runde anhalten, und keiner soll es: eine Sitzung,
deren Spiegel nicht angelegt werden konnte, soll davon erfahren, nicht
angehalten werden.


---

## 10. Git-Repository-Hooks

Neben den Agenten-Harness-Hooks integriert loomux native Git-Hooks (konfiguriert über `git config core.hooksPath .githooks`):

### `.githooks/commit-msg`
Wird von Git beim Erstellen eines Commits aufgerufen. Führt aus der Repo-Wurzel aus:
```bash
bin/loomux.exe check commit-msg "$1"
```
oder `go run ./cmd/loomux check commit-msg "$1"`, solange das Pilot-Binary
nicht gebaut ist. Von Hand kennt die Prüfung auch `--language en|de` und
`--calibrate N`.

- **Prüfungen**:
  - **Sprache & Wortschatz**: Scannt alle Zeilen auf fremdsprachige Stopwörter (Variante B). Bei Zielsprache `en` zählt ein Wort mit Umlaut als Treffer; 82 deutsche Entwicklerwörter bilden eine vierte Wortquelle.
  - **Fremdschrift-Läufe**: Folgen von Nicht-Latein-Schriftzeichen (CJK, Kyrillisch etc.) werden als Fremdwort-Treffer gewertet.
  - **Spannen & Ausnahmen**: Kommentare (`#`), Text nach Scheren-Trennlinien (`# ------------------------ >8 ------------------------`), mehrzeilige Backtick-Codeblöcke, einzeilige Anführungszeichen, Pfad-Token, Namenspartikel (`van`, `von`) und Git-Trailers (`Signed-off-by:`, `Co-authored-by:`) werden nicht als Fremdwörter gewertet.
  - **Zulässige Ausnahmen**: Ausdrücke, die auf Muster in `[[commit.allow]]` passen, werden ignoriert.
  - **Conventional Commits**: Wenn `[commit].conventional = true` (Standard), wird das Format `<type>[(<scope>)][!]: <description>` der Betreffzeile geprüft.
- **Exit-Codes**: Beendet mit `0` bei Erfolg. Bei Verletzungen beendet der Hook mit Exit `1` und gibt Diagnoseinformationen samt Zeilennummern und Trefferwörtern auf `stderr` aus, wodurch der Commit abgebrochen wird.

### `.githooks/pre-commit`
Verweigert einen Commit auf `master`; verweigert, wenn eine Eingabe des Tors
(`*.go`, `*.toml`, `go.mod`, `go.sum`, `testdata`, `.githooks`, `ci`,
`.loomux`) vom Index abweicht oder unversioniert ist; fährt dann
`sh ci/gate.sh` und baut `bin/loomux.exe` über `loomux dev swap-binary` neu.

Der Hook, den `loomux init` in ein Wirtsprojekt schreibt, ist ein anderer,
kürzerer: `exec "<binary>" check precommit --arm`. Die scharfen Lanes zu
schreiben und die Datei zu stagen ist Sache des Befehls, nicht des Skripts,
und ein Teilcommit stellt nichts scharf (siehe
[Konfiguration](configuration.md#schonfrist-je-lane-loomuxarmedtoml)). Das
`.githooks/pre-commit` und `ci/gate.sh` von loomux selbst sind unverändert:
loomux hat keine `armed.toml`, also ist jede Lane seines Tors scharf.

### `.githooks/pre-push`
Verweigert jeden Push, dessen Ziel `refs/heads/master` ist. `--no-verify`
überspringt ihn; das Ruleset auf GitHub hält trotzdem.
