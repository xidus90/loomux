# Loomux Konfigurations-Referenz

← [Ersteinrichtung](getting-started.md) · [Übersicht](README.md)

Dieses Dokument bietet eine vollständige Referenz für `.loomux/config.toml`, die zentrale Konfigurationsdatei für Loomux-Projekte.

## Inhalt

- **Schutz**: [`[policy.paths]`](#policypaths-pfad-schutzregeln), [`[policy.commands]`](#policycommands-befehlsausführungs-regeln), [`[guard]`](#guard-wie-genau-der-wächter-liest)
- **Prüfungen**: [`[verify]`](#verify-prüfketten--quality-gates), [`.loomux/armed.toml`](#schonfrist-je-lane-loomuxarmedtoml)
- **Projekt**: [`[project]`](#project), [`[modules]`](#modules-was-in-diesem-projekt-läuft), [`[commit]`](#commit-commit-nachrichten-validierung), [`[worktree]`](#worktree-worktree-spiegel)
- **Bereiche und Wiki**: [die Bereichsdeklaration](#die-bereichsdeklaration-area-layout-wiki-index-maintenance-model), [`[privacy]`](#privacy-datenschutz--geheimnisschutz)
- **Flows**: [`[agent]`](#agent-modelle-für-die-rollen-eines-flows), [`[flow]`](#flow-welcher-flow-läuft)
- **Ablage und Schreibschranke**: [Wo was liegt](#4-wo-was-liegt), [Die Schreibschranke und das Memory der Agenten](#5-die-schreibschranke-und-das-memory-der-agenten)

## Der erste Tag

`loomux init` hält `.loomux/config.toml` kurz, denn es schreibt nur, was von den Vorgaben abweicht:

- die Bereichsdeklaration (`[area]`, `[layout]`, `[index]`, `[privacy]` und `[maintenance]`), wenn `init` das Projekt als Bereich registriert und dort noch keine Konfiguration stand;
- `[modules]`-Einträge mit `false` für die Module, die du abgelehnt hast, und `[commit] language`, wo sie nicht `en` ist;
- eine Policy-Regel, wo ein erkannter Stack eine mitbringt: Ein `uv`-Projekt bekommt eine Regel gegen `pip install`, ein Django-Projekt eine für angewandte Migrationen.

`[verify]` wird nicht geschrieben: Die Lanes kommen aus den eingebauten Presets je erkanntem Stack. `loomux check precommit --show` zeigt, was läuft (siehe [`[verify]`](#verify-prüfketten--quality-gates)).

Die ersten Änderungen, die du wahrscheinlich machst:

- **Eine Pfadregel.** Ergänze in [`[policy.paths]`](#policypaths-pfad-schutzregeln) eine Regel für eine Datei, die deine Agenten nicht schreiben dürfen; `loomux config list` zeigt, wie viele Regeln es gibt.
- **Ein Schlüssel.** `loomux config set <schlüssel> <wert>` zeigt die Änderung als Diff und fragt, bevor es schreibt; `loomux config list` nennt jeden Schlüssel und woher sein Wert kommt.

Der Wächter verweigert einem Agenten das Schreiben der Konfiguration, innerhalb der Grenzen, die unter [Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use) aufgelistet sind: Ein Agent schlägt eine Änderung vor, und ein Mensch listet die offenen Vorschläge auf und wendet einen an.

```sh
loomux config set <schlüssel> <wert> --propose
loomux config proposals
loomux config apply <id>
```

Jede Form von `loomux config` steht in der [CLI-Referenz](cli-reference.md#10-konfiguration-loomux-config).

### Das LLM die Konfiguration bearbeiten lassen (`llm_config`)

Standardmäßig bleibt es beim Vorschlagen. Willst du, dass dein LLM die Konfiguration **dieses Projekts** selbst bearbeitet, etwa beim Einrichten oder zum Debuggen, legst du pro Projekt einen Schalter um: das Feld `llm_config = true` am `[[area]]`-Eintrag der Registry. Fehlt das Feld, ist der Schalter aus.

```sh
loomux config llm          # zeigt den Stand
loomux config llm on       # nur ein Mensch; auch: loomux config llm --root <dir> on
loomux config llm off
```

`on` und `off` führt nur ein Mensch aus; der Wächter verweigert sie einem Agenten. Außerhalb eines registrierten Bereichs bricht jede Form von `config llm`, auch das bloße Lesen, mit Exit 1 ab und nennt `loomux init`. Am Ende des interaktiven `loomux init` fragt loomux zuletzt (Vorgabe Nein): `let the LLM edit .loomux/config.toml of this project? (you can change this later with loomux config llm on|off)`. Nicht interaktiv setzt `init` nichts.

Ist der Schalter an, darf ein Agent genau die `.loomux/config.toml` dieses Projekts mit Datei-Werkzeugen bearbeiten und `loomux config set|unset <schlüssel> [<wert>] --yes` ausführen (ohne `--root`, `--global` und `--propose`, als einzelne einfache Zeile, aus einer Shell, die an der Projektwurzel steht; nach einem `cd` anderswohin bleibt die Zeile verweigert). `loomux config list` beginnt dann mit `llm_config: on — agents may edit this file`. Mit dem Schalter an kann das LLM auch Prüfungen lockern (`guard.mode`, `modules.*`, `[policy]` und andere); das übernimmst du mit dem Einschalten. Alles andere bleibt zu: jedes andere Manifest, `armed.toml`, `.loomux/state`, die Registry, `open.toml`, die globale Konfiguration. Was der Wächter im Einzelnen öffnet, steht unter [Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use).

---

## 1. Grundsätze der Konfiguration

1. **Vom Menschen gepflegt, vom Wächter geschützt**:
   > [!IMPORTANT]
   > `.loomux/config.toml` wird **nicht von einem KI-Agenten bearbeitet**, innerhalb der Grenzen, die unter [Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use) aufgelistet sind: Die Schreibschranke weist Schreibzugriffe eines Agenten darauf ab, und der Wächter verweigert einem Agenten die Befehle, die sie schreiben (`loomux init`, ein schreibendes `loomux config`, `loomux area add`). Änderungen werden vorgeschlagen; ein Mensch schreibt und committet sie, von Hand oder mit `loomux config` (siehe die [CLI-Referenz](cli-reference.md#10-konfiguration-loomux-config)).
2. **Deterministisch & Strikt**:
   Alle regulären Ausdrücke und Pfad-Globs werden beim Lesen der Policy geprüft. Eine Regel mit fehlendem oder leerem `match`, einem fehlerhaften Glob, fehlendem oder nicht kompilierbarem `regex` oder fehlender Begründung (`reason`) ist ein Fehler, der die Datei und die Nummer der Regel nennt (`[[policy.commands.rules]] #2 needs a reason`), und der Wächter verweigert dann den Werkzeugaufruf, statt ihn zu beurteilen.
3. **Trennung von Konfiguration und Zustand**:
   - `.loomux/config.toml`: Versionierte, von Menschen definierte Richtlinien und Prüfketten.
   - `.loomux/state/`: Flüchtiger, maschinengeschriebener Zustand (Sitzungsdaten, Journal, Caches). Stets in `.gitignore`.

---

## 2. Die Konfigurations-Sektionen

### `[project]`
Metadaten zur Beschreibung des Projekts.

```toml
[project]
name = "loomux"
version = "0.1.0"
agents = ["claude", "antigravity", "cursor"]
```

| Feld | Typ | Beschreibung |
|---|---|---|
| `name` | String | Von loomux nicht gelesen; der Namensraum kommt aus `[area] scope`. |
| `version` | String | Von loomux nicht gelesen. |
| `agents` | Array von Strings | Von loomux nicht gelesen. `loomux init` hält die eingerichteten Wirte in `.loomux/state/answers.toml`, nicht hier. |

---

### `[policy.paths]` (Pfad-Schutzregeln)
Definiert Pfadmuster, die Coding-Agenten weder erstellen noch bearbeiten dürfen.

Eingebaut, ohne Eintrag hier: `.env`, `.env.*`, `*.pem`, `*.key`, `id_rsa*`, `*.p12`, `.npmrc`, `.pypirc`, `credentials.json` und `.aws/**` (Geheimnisse); `.loomux/no-verify` und `.loomux/state/hooks/**` (die Steuerung des Stop-Tors); `uv.lock`, `poetry.lock`, `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, `Cargo.lock` und `go.sum` (Lockfiles). Die Regeln eines Projekts kommen hinzu und können diese nicht aufheben.

```toml
[policy.paths]
rules = [
  { match = [".env", ".env.*"], reason = "Secrets und Umgebungsdateien dürfen nicht von Agenten bearbeitet werden" },
  { match = ["*.pem", "*.key", "id_rsa*"], reason = "Private Schlüssel und Zertifikate werden vom Menschen verwaltet" },
  { match = [".loomux/config.toml"], reason = "Die Wächter-Konfiguration ist vor Agenten-Schreibzugriffen geschützt" },
  { match = ["package-lock.json", "go.sum", "uv.lock"], reason = "Lockfiles werden durch Paketmanager verwaltet, nicht manuell" }
]
```

| Feld | Typ | Beschreibung |
|---|---|---|
| `rules` | Array von Tabellen | Liste der Pfad-Inspektionsregeln. |
| `rules[].match` | String oder Array von Strings | Globs relativ zum Projektwurzelverzeichnis, in der Syntax von `path.Match`. Ein Muster ohne `/` wird nur mit dem Dateinamen verglichen (`*.key`, `.env.*`), eines mit `/` mit dem ganzen relativen Pfad, wobei `*` keinen `/` überspringt. `**` steht für beliebige Tiefe als Endung `/**` (`.aws/**`) und als führendes `**/`, das jeden Ordner meint, die Wurzel eingeschlossen (`**/secrets/*.txt`); an jeder anderen Stelle ist es ein einfaches `*`. Eine Regel gilt für das Ziel eines schreibenden Werkzeugs und für jeden Pfad, den eine Shell-Zeile schreibt oder löscht, gleichermaßen. |
| `rules[].reason` | String (**Pflichtfeld**) | Begründung, die dem Agenten bei einer Ablehnung angezeigt wird. |

---

### `[policy.commands]` (Befehlsausführungs-Regeln)
Definiert Muster für Shell-Befehle (`Bash`, `PowerShell`), die blockiert werden müssen.

Eingebaut sind die Befehlsregeln für `git push`, für loomux' eigene Befehle, die einem Menschen gehören (`init`, `config`, `gate arm`, das `--answer` eines Gates), und für einen Interpreter, der sein Programm von stdin liest; sie brauchen hier keinen Eintrag. Auch `.loomux/config.toml` braucht keinen: sie ist eine eingebaute Pfadregel unter jedem Ordner, und die Pfadregeln prüfen jeden Pfad, den eine Shell-Zeile schreibt oder löscht, ebenso wie das Ziel eines schreibenden Werkzeugs — eine Umleitung hinein, `sed -i`/`perl -i`, `tee`, `Set-Content`/`Add-Content`/`Out-File`, `cp`/`mv`/`Copy-Item` darauf, das Löschen der Datei oder eines Ordners darüber. Lesen (`cat`, `grep`, `Get-Content`) bleibt erlaubt. Der Wächter liest die Wörter des Befehls: eine Variable, die die Zeile selbst setzt, wird eingesetzt, aber im Standardmodus entgeht ihm ein Pfad in einer Variablen, die anderswo gesetzt ist; der strikte Modus verweigert ein Schreiben, dessen Expansion auf einem geschützten Pfad landen kann. Die Grenzen sind unter [Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use) aufgelistet.

```toml
[policy.commands]
rules = [
  { regex = '(^|\s)git\s+push(\s|$)', reason = "Commits zum Remote zu pushen erfordert eine menschliche Entscheidung" },
  { regex = '(^|\s)rm\s+-rf\s+/', reason = "Zerstörerische Wurzelverzeichnis-Löschbefehle sind verboten" },
  { regex = '(^|\s)pip\s+install\s+-r', reason = "Abhängigkeiten müssen über Lockfiles und Workflows verwaltet werden" }
]
```

| Feld | Typ | Beschreibung |
|---|---|---|
| `rules` | Array von Tabellen | Liste der Befehls-Inspektionsregeln. |
| `rules[].regex` | String (**Pflichtfeld**) | Go RE2-kompatibler regulärer Ausdruck. |
| `rules[].reason` | String (**Pflichtfeld**) | Begründung, die dem Agenten bei einer Ablehnung angezeigt wird. |

---

### `[guard]` (Wie genau der Wächter liest)

```toml
[guard]
mode = "default"   # oder "strict"
graph_hint = true  # Vorgabe; false schaltet den Hinweis unten ab
```

`default` hält gegen einen Agenten, der sich irrt oder bequem ist: die
gängigen Schreib- und Löschbefehle, ihre Wrapper, Globs, Brace-Expansion und
die Ordner über einem geschützten Pfad. `strict` hält zusätzlich gegen einen,
der gezielt umgehen will: jedes Ziel wird vom Dateisystem aufgelöst (Punkte
und Leerzeichen am Ende, 8.3-Kurznamen, Groß-/Kleinschreibung, Junctions),
loomux' eigene Befehle werden an ihren Argumenten erkannt statt am
Programmnamen, ein Programm, das der Wächter nicht kennt, wird auf einem
geschützten Pfad verweigert, ebenso eine Schreibung, deren Pfad eine Expansion
(`$X`, `$(…)`, Backtick, `%X%`) trägt, die dort landen kann. Ohne den
Schlüssel gilt `default`; jeder andere Wert ist ein Fehler, und der Wächter
verweigert dann jeden Aufruf wie bei kaputter Konfiguration. Der strikte Modus
verweigert mehr, als einem Projekt lieb sein mag: in diesem Repo verweigert er
`go build -o bin/loomux.exe`, weil `bin/*` geschützt ist und `go` kein Verb,
das der Wächter kennt. Siehe [Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use).

`graph_hint` lenkt einen Agenten auf den Code-Graph. Sucht eine Session (oder
einer ihrer Subagenten) zum ersten Mal mit grep nach einem Symbol im Code —
mit dem Grep-Werkzeug oder mit grep, rg, git grep oder Select-String in einer
Shell —, lehnt der Wächter den Aufruf einmal ab, nennt
`loomux graph callers <Name>` und lässt denselben Befehl bei der Wiederholung
durch. Er schweigt ohne gebauten Graph dort, wo die Shell steht, bei einer
Suche über Doku, Logs oder Konfiguration und ohne Session. Ohne den Schlüssel
ist der Hinweis an; `false` schaltet ihn ab, und jeder Wert, der kein
Wahrheitswert ist, ist ein Fehler wie ein kaputtes `mode`. Warum diese Form
und keine andere: [die Synthese](../wiki/syntheses/graph-hinweis-im-waechter.md).

---

### `[verify]` (Prüfketten & Quality-Gates)
Sagt, was `loomux check` und der post-edit-Hook fahren. **Ohne jedes
`[verify]` gelten die eingebauten Presets** für jeden Stack, den die Erkennung
findet; der Abschnitt ändert nur, was abweicht. `loomux check <profil> --show`
druckt die wirksame Tabelle (siehe
[CLI-Referenz](cli-reference.md#loomux-check-anfrage---root-pfad---show--v---arm)).

```toml
[verify]
max_parallel = 8        # Prozesse gleichzeitig; Vorgabe: Zahl der CPUs
timeout      = 600      # Sekunden je Befehl; Vorgabe 600, keine Obergrenze

[verify.profiles]       # eingebaut: edit = [lint, types], precommit = alle fünf, stop = alle fünf
edit      = ["lint", "types"]
precommit = ["lint", "types", "test", "coverage", "graph"]
stop      = ["lint", "types", "test", "coverage", "graph"]   # was das Stop-Tor am Rundenende fährt

[verify.go]             # je Stack; nicht genannte Stacks behalten ihr Preset
lint     = ["go vet ./...", "{loomux} check gofmt cmd internal"]
coverage = "{loomux} check gocover --profile {coverprofile} --floor 90"

[verify.typescript.lint]            # Tabellenform
commands = ["npx eslint ."]
on_file  = ["npx eslint --cache {file}"] # was post-edit fährt; fehlt es, gilt commands
threaded = true

[verify.cpp]
types = false           # Lane abschalten, auch gegen ein Preset

[verify.project]        # projektweit, ohne Stack, im Wurzelverzeichnis
lint = "make lint"
```

| Schlüssel | Typ | Beschreibung |
|---|---|---|
| `max_parallel` | positive Ganzzahl | Obergrenze gleichzeitig laufender Kindprozesse über alle Lanes. Vorgabe: Zahl der CPUs. |
| `timeout` | positive Ganzzahl | Sekunden, die jeder Befehl laufen darf. Vorgabe 600, keine Obergrenze. Der post-edit-Hook und das Stop-Tor haben zusätzlich ein Budget für den ganzen Lauf (`--budget`, Vorgabe 50 s bzw. 270 s); `loomux check` hat keins. |
| `profiles.<name>` | Liste von Arten | Eine benannte Menge von Arten. `edit` (post-edit), `precommit` (das Pre-Commit-Tor) und `stop` (das Stop-Tor am Rundenende) sind eingebaut und überschreibbar, aber nicht zu entfernen. Eine leere Liste, eine unbekannte Art oder ein reservierter Name ist ein Ladefehler. |
| `<stack>.<art>` | String, Liste, `false` oder Tabelle | Wie eine Art für einen Stack läuft; siehe unten. |
| `gdscript.import_check` | Boolean | Vorgabe `true`: Eine `test`- oder `coverage`-Lane, die das Projekt für GDScript konfiguriert, ist `unready`, bis der Godot-Editor das Projekt importiert hat (`.godot/global_script_class_cache.cfg`); der Hinweis nennt `loomux godot rescan`, das das Projekt importiert und dessen `project.godot` erhält. |
| `gdscript.godot` | String | Das Godot-Binary, das `{godot}` nennt, relativ zur Wurzel oder absolut. Wird nach `GODOT_BIN` und vor `GODOT_BIN_DIR` und dem `PATH` geprüft und an die Linie gehalten, die das Projekt verlangt: ein Binary einer anderen Linie wird abgelehnt, nicht übergangen. |
| `python.tools`, `gdscript.tools`, `sql.tools` | Tabelle Werkzeug → Version | Legt die Version eines Werkzeugs fest, das die Presets selbst mitbringen: `ruff`, `mypy`, `pytest`, `coverage` für Python, `gdtoolkit` für GDScript, `sqlfluff` für SQL (`tools = { ruff = "0.6.*", mypy = ">=1.16,<2" }`). Eine Version ohne Operator heißt `==`. Ohne Angabe läuft eine Lane mit der neuesten Version, wie ohne den Schlüssel. Ein Werkzeug, das die Presets des Stacks nicht mitbringen, eine Version mit Leerzeichen oder Anführungszeichen und `tools` unter jedem anderen Stack sind Ladefehler. Die Varianten, die den Typprüfer des Projekts ausführen (`uv run pyright`, `uv run mypy`), bleiben unberührt: Dieses Werkzeug pinnt das Projekt selbst. |

Jeder andere Schlüssel ist ein Ladefehler, der Datei und Schlüssel nennt, auf
jeder Ebene: `[verify]`, `[verify.<stack>]` und `[verify.<stack>.<art>]`.
Ebenso die alte Form auf oberster Ebene, `[verify].types = "…"`; die Meldung
verweist auf `[verify.<stack>].types`.
Regeln für Commit-Nachrichten gehören nicht zu `[verify]`: `[verify.commit]` wird
wie jeder unbekannte Stack abgewiesen. Die Commit-Policy wird in der
eigenen Top-Level-Tabelle `[commit]` konfiguriert (siehe unten).

#### Arten, Profile und reservierte Namen

Es gibt sechs Arten, in dieser Reihenfolge: `lint`, `types`, `test`,
`coverage`, `graph`, `rules`. Eine Anfrage an `loomux check` ist ein Profil, `all` (immer alle
sechs Arten) oder eine Komma-Liste von Arten (`lint,types`). Die Namen `gofmt`,
`commit-msg`, `gocover`, `linecov`, `godot-suite`, `gut-suite`, `graph-fresh`, `blast-audit`, `all`, `lint`, `types`, `test`, `coverage`, `graph` und `rules` sind
reserviert; ein Profil mit einem davon ist ein Ladefehler. `stop` ist nicht
reserviert: es ist ein eingebautes Profil wie `edit` und `precommit`, und ein
Projekt, dessen Suite für jedes Rundenende zu langsam ist, engt es ein
(`stop = ["lint", "types"]`).

#### Stacks

`[verify.<stack>]` gibt es für `go`, `python`, `typescript`, `vue`, `svelte`,
`css`, `html`, `gdscript`, `csharp`, `cpp`, `java`, `php`, `shell`, `sql`, `rust`, dazu `wiki` und
`project`. Jeder andere Name ist ein Ladefehler.

- **Wo ein Stack läuft.** Die Erkennung liest das Wurzelverzeichnis und eine
  Ebene darunter (`go.mod`, `pyproject.toml`, `CMakeLists.txt`,
  `tsconfig.json` neben `package.json`, `package.json` über einer
  JavaScript- oder TypeScript-Datei, die weder Werkzeugkonfiguration daneben
  ist noch in einem verschachtelten Paket liegt, `package.json`, die `vue`
  oder `nuxt` nennt, über einer `.vue`-Datei, `package.json` über einer
  `.svelte`-Datei, `svelte.config.js`, `project.godot`, `Cargo.toml`,
  `*.sh`, `*.sql`, …), dazu jedes Mitglied, das ein JavaScript-Workspace deklariert,
  in jeder Tiefe: die Muster von `workspaces` in der `package.json` der
  Wurzel (auch Yarns `{"packages": […]}`) und von `packages` in
  `pnpm-workspace.yaml`, ein führendes `!` schließt aus, je ein Verzeichnis
  mit `package.json` (`**` gilt als `*`, eine Ebene). Eine solche
  Deklaration beantwortet die Frage zur `package.json` der Wurzel. Jedes
  Verzeichnis, in dem ein Stack gefunden wurde, ist ein **Bereich**: `.` für
  die Wurzel, sonst das Verzeichnis der obersten Ebene oder das Mitglied.
  Zwei Bereiche ergeben zwei Lanes (`lint/typescript@admin`,
  `lint/typescript@web`), jede läuft in ihrem Bereich. Einen Override je
  Bereich gibt es nicht.
- **Ein konfigurierter Stack gilt als erkannt.** Ein `[verify.<stack>]`, das
  mindestens einer Art einen Befehl gibt, läuft im Wurzelverzeichnis, auch wo
  die Erkennung nichts fand.
- `.js`, `.mjs`, `.cjs` und `.jsx` gehören zu `typescript`, ebenso `.ts`,
  `.mts`, `.cts` und `.tsx`; `javascript` gibt es nicht. Das gilt auch in einem
  Vue- oder Svelte-Projekt, ebenso für `.svelte.js` und `.svelte.ts`; `vue`
  hat die `.vue`-Dateien und `svelte` die `.svelte`-Dateien. Godot-Code heißt
  `gdscript`.
- `wiki` kennt nur `lint = false`; das schaltet beide Wiki-Lanes ab, die im
  eigenen Prozess von loomux laufen: den Lint der bearbeiteten Seite im
  post-edit-Hook und `lint/wiki`, den Lint über das ganze Bündel, den
  `loomux check` und das Stop-Tor dort anhängen, wo `lint` angefragt ist und
  das Projekt ein Wiki hat. `lint/wiki` prüft nur die Struktur des Bündels und
  steht im Bericht hinter jeder anderen Lane. Die Drift-Regel — Code geändert,
  Doku nicht — bleibt bei `loomux wiki-gate`, einem eigenen Befehl.
- `wiki-sources` kennt nur `lint = false`; das schaltet `lint/wiki-sources`
  ab, die Prüfung der Quell-Pins des Wikis, die `loomux check` hinter
  `lint/wiki` anhängt (nicht das Stop-Tor), und sonst nichts;
  `[verify.wiki] lint = false` lässt sie laufen. Mit ihrem eigenen
  Lane-Schlüssel (`lint/wiki-sources@.`) hat sie ihre Probezeit getrennt von
  `lint/wiki`. Sie prüft nur die Pins des eigenen Scopes gegen
  `_identities.tsv` in der Wurzel; siehe
  [`loomux wiki repin`](cli-reference.md#loomux-wiki-repin---root-pfad).
- `project` hat kein Preset. Seine Lanes laufen für `loomux check` im
  Wurzelverzeichnis; der post-edit-Hook fährt sie nur mit `on_file` und nur
  neben den Lanes einer bearbeiteten Datei, deren Stack aktiv ist.

#### Die Formen einer Art

Eine Stack-Tabelle kennt die Schlüssel `lint`, `types`, `test`, `coverage`, `graph`
(und `import_check` und `godot` in `[verify.gdscript]`). Jede Art ist eins von:

| Form | Beispiel | Bedeutung |
|---|---|---|
| String | `lint = "make lint"` | ein Befehl; **ersetzt die ganze Lane** |
| Liste | `lint = ["go vet ./...", "{loomux} check gofmt ."]` | mehrere Befehle; **ersetzt die ganze Lane** |
| `false` | `types = false` | schaltet die Lane ab, auch gegen ein Preset |
| Tabelle | `[verify.go.test]` mit `measuring = "…"` | **führt Schlüssel für Schlüssel** mit dem Preset zusammen |

Die Schlüssel der Tabellenform:

| Schlüssel | Typ | Beschreibung |
|---|---|---|
| `commands` | Liste | Was `loomux check` fährt. |
| `on_file` | Liste | Was der post-edit-Hook für eine Datei fährt; fehlt es, fährt er `commands`. |
| `threaded` | Boolean | Die Befehle nebeneinander statt nacheinander fahren. |
| `measuring` | String | Nur `test`/`coverage`. Der eine Befehl, den `test` statt `commands` fährt, wenn `coverage` im selben Lauf steht. |
| `measure` | String | Nur `test`/`coverage`. Der eine Befehl, den `coverage` zuerst fährt, wenn sein Vorgänger nicht im Lauf steht. |
| `after` | Art | Nur `test`/`coverage`. Die Art desselben Stacks, auf die diese Lane wartet. Zyklen sind Ladefehler, die Meldung nennt den Ring. |
| `needs` | Liste | Dateien, relativ zum Verzeichnis der Lane und darin, ohne die ihre `commands` nichts bedeuten. Fehlt eine, ist die Lane `unready`: im Edit übersprungen und genannt, im Check rot. `on_file` bewachen sie nicht: ein Edit, der die Form einer Lane für eine Datei ausführt, führt sie in jedem Fall aus. |
| `when_found` | Liste | Muster in der Form von `tests_when`; jedes muss unter dem Verzeichnis der Lane gefunden werden, sonst ist die Lane `unavailable` (`none found: <Muster>`). Ein Muster mit einem Schrägstrich darin, ohne `:`, nennt einen Pfad unter dem Verzeichnis der Lane, auch in einem Verzeichnis, das die Testsuche überspringt (`vendor/bin/phpunit`). Ein Pfad in `node_modules/` und ein Muster `package.json:<Text>` werden zusätzlich in jedem Verzeichnis über dem der Lane bis zur Wurzel gesucht, so wie Node sie auflöst: Ein Workspace hebt die Werkzeuge seiner Mitglieder ins `node_modules` der Wurzel; für `package.json:<Text>` zählt dort nur die `package.json` des Verzeichnisses selbst. Ein fehlender Pfad streicht nur die Befehle, die ihn nennen, solange andere bleiben; nennen ihn alle oder keiner, ist die Lane `unavailable`. Wird vor `needs` und `{godot}` geprüft. |
| `skip_when_only` | Liste | Globs, relativ zur Repository-Wurzel und in der Syntax von `[policy.paths]`, von Pfaden, um die sich die Lane nicht kümmert. Bei einem Commit (im pre-commit-Hook, wo git `GIT_INDEX_FILE` mitgibt) und an einem Turn-Ende (gegen den zuletzt grünen Baum, ohne einen solchen gegen den Baum der Basis; hat ein Commit im Turn HEAD bewegt und läuft am Turn-Ende die Graph-Lane, zählen auch die Pfade, die dieser Commit seit dem Commit der Basis mitnahm) ist eine Lane, deren geänderte Pfade alle auf einen davon passen, `not-applicable` mit der Notiz `only skip_when_only paths changed (…)`. Eine Lane, die ihre Dateien liest (wie das `coverage` von Go die Coverage-Datei, die `test` schreibt), erbt das; so hält `[verify.go.test] skip_when_only` `coverage` davon ab, die Suite selbst zu messen; eine Lane, die nur danach geordnet ist (`after` allein), läuft. Ein Lauf, der nur `coverage` anfragt, braucht den Schlüssel an `coverage`. Ohne geänderten Pfad, von Hand (`loomux check` ohne den Hook) und in einem Edit läuft jede Lane. Der Abgleich unterscheidet Groß- und Kleinschreibung; ein Pfad, der sich nur darin unterscheidet, lässt die Lane laufen. |
| `lock` | Boolean | Nimmt Stack und Area der Lane in diesem Checkout für sich, solange ihre Prozesse laufen, `measure` eingeschlossen: ein zweiter Lauf einer Lane, die ebenfalls `lock = true` für denselben Stack und dieselbe Area setzt, wartet, belegt dabei keinen `max_parallel`-Platz und gibt `<lane>: waiting for the lock (held by loomux pid …, <caller>, since …s)` aus; eine Lane ohne `lock` sieht die Sperre nicht an. Lanes desselben Stacks und derselben Area im selben Lauf kommen ebenso nacheinander dran und sagen `held by another lane of this run`. An einem Turn-Ende und in einem Edit zählt die Wartezeit gegen das Budget und endet als `budget`; in `loomux check` und im pre-commit-Tor endet sie nach `[verify].timeout` als `timed-out`. Die Sperre ist die des Betriebssystems, unter `.loomux/state/locks/`, und ein toter Halter gibt sie frei. Bei `csharp` ist es eine Sperre für alle Areas des Repos: Ein Testprojekt baut das Projekt, auf das es verweist, in dessen `obj/` und `bin/`. Für Werkzeuge, die Quellen umschreiben, während sie messen. |

- **Ersetzen oder zusammenführen.** Ein String oder eine Liste steht für die
  Lane, wie sie dasteht: `measuring`, `measure`, `on_file`, `needs`, `when_found`,
  `skip_when_only` und `lock` des Presets gelten nicht mehr, nur `after`
  bleibt. Eine Tabelle ändert nur die Schlüssel, die sie nennt:
  `[verify.go.test] measuring = "…"` behält `commands` aus dem Preset.
- Ein Schlüssel ist in TOML entweder Wert oder Tabelle: `test = "…"` und
  `test.measuring = "…"` in derselben Tabelle sind ungültig. Dann die
  Tabellenform mit `commands` nehmen.
- `true`, eine leere Liste, ein leerer Befehl und eine offene Anführung sind
  Ladefehler.
- **Befehle sind argv, keine Shell.** Jeder Befehl wird nach Shell-Wortregeln
  zerlegt und direkt gestartet; es gibt kein `cmd /c` und kein `sh -c`. Pipes,
  `&&` und Globbing durch eine Shell gibt es nicht.
- Bevor ein Befehl startet, muss sein Werkzeug auf dem `PATH` liegen, auch bei
  konfigurierten Befehlen; sonst ist die Lane `missing-tool`. Ohne
  `shellcheck`, `bats` oder das `uvx`, das sqlfluff holt, die alle kein
  Paketmanager eines Projekts mitbringt, ist die Lane eines Checks stattdessen
  `unavailable`; ein Edit nennt das Werkzeug weiterhin.

#### Platzhalter

Ersetzt werden nur diese Namen, jeweils innerhalb eines Arguments (die Namen von php, html, css und shell dürfen für mehrere stehen); alle
anderen Klammern bleiben wörtlich (`-run 'Test{A,B}'`).

| Platzhalter | Wert |
|---|---|
| `{file}` | Die bearbeitete Datei, relativ zum Bereich der Lane, mit Schrägstrichen. **Nur in `on_file`**; anderswo ein Ladefehler. |
| `{area}` | Das absolute Verzeichnis des Bereichs der Lane. |
| `{coverprofile}` | `.loomux/state/cover/<lauf-id>-<stack>-<bereich>.out`, eine je Lauf und Lane. |
| `{coverdata}` | Dasselbe mit `.data`. Python-Lanes bekommen zusätzlich `COVERAGE_FILE={coverdata}` in ihre Umgebung. |
| `{loomux}` | Das laufende Binary. So findet das Go-Preset `gocover` auch dort, wo loomux nicht auf dem `PATH` liegt. |
| `{tool:NAME}` | Ein ganzes Argument: die Anforderung, aus der `NAME` läuft, also `NAME==<version>` (oder `NAME<bedingung>`), wo `[verify.<stack>].tools` es festlegt, sonst `NAME`. Die Presets für Python und GDScript nennen ihre Werkzeuge so (`uv run --with {tool:mypy} mypy …`, `uvx --from {tool:gdtoolkit} gdlint .`). |
| `{from:NAME}` | Ein ganzes Argument: `--from=NAME==<version>`, wo `tools` `NAME` festlegt, sonst gar kein Argument; für `uvx` (`uvx {from:ruff} ruff check .`). |
| `{gradle}` | Ein ganzes Argument: der Gradle-Wrapper des Bereichs mit absolutem Pfad (`gradlew.bat` unter Windows, sonst `gradlew`), sonst `gradle` aus dem `PATH` (`{gradle} test`). |
| `{solution}` | Ein ganzes Argument: die eine `.sln`- oder `.slnx`-Datei des Bereichs, sonst gar kein Argument; dotnet wählt dann das Projekt des Ordners selbst (`dotnet build {solution}`). Eine Projektmappe in der Wurzel macht die Wurzel außerdem zum einzigen `csharp`-Bereich: Sie baut die Projekte darunter. |
| `{phpcs-standard}`, `{phpcs-files}` | Nur in den Lanes des Stacks `php` gefüllt, gleich welcher Befehl sie nennt; anderswo bleiben sie wörtlich. Allein stehend, wo der Bereich oder ein Verzeichnis darüber `.phpcs.xml`, `phpcs.xml`, `.phpcs.xml.dist` oder `phpcs.xml.dist` enthält, gar kein Argument, damit PHP_CodeSniffer diese Konfiguration liest; sonst `--standard=PSR12`, und `--extensions=php`, `--ignore=*/vendor/*` und `.` als drei Argumente. |
| `{phpstan-defaults}` | Nur in den Lanes des Stacks `php` gefüllt, gleich welcher Befehl sie nennt; anderswo bleiben sie wörtlich. Allein stehend, wo der Bereich `phpstan.neon`, `phpstan.neon.dist` oder `phpstan.dist.neon` enthält, gar kein Argument; sonst `--level=max` und die Pfade, die `autoload` im `composer.json` des Bereichs nennt (`psr-4`, `psr-0`, `classmap`; nicht `autoload-dev`, nicht der Bereich selbst), soweit es sie gibt, sonst `src`, wo es das gibt, jeder als eigenes Argument. Ohne jedes davon ist die Lane `unavailable` (`none found: phpstan.neon, composer.json autoload or src`). |
| `{html-validate}`, `{htmlhint}`, `{stylelint}` | Nur in den Lanes der Stacks `html` und `css` gefüllt, gleich welcher Befehl sie nennt; anderswo bleiben sie wörtlich. `npx` und das Werkzeug, wo `node_modules/.bin` des Bereichs oder eines Verzeichnisses darüber bis zur Wurzel es enthält (in einem Workspace das der Wurzel), damit die Version des Projekts mit seiner Konfiguration läuft; sonst die gepinnte Version über `npx --yes`: `html-validate@11.21.1`, `htmlhint@1.9.2` und `-p stylelint@18.0.0 -p stylelint-config-standard-scss@18.0.0 stylelint`. Ein installiertes stylelint zählt nur neben einer stylelint-Konfiguration des Projekts, denn die Vorgabe-Konfiguration braucht die geteilte, die npx neben der gepinnten Version installiert. Ein gepinntes Werkzeug, das npx nicht laden kann (kein Netz, eine unerreichbare Registry), lässt die Lane `unavailable`, nicht `failed`. |
| `{stylelint-config}` | Nur `css`, wie oben. Gar kein Argument, wo das Projekt eine stylelint-Konfiguration hat: vom Bereich aufwärts, beim Bearbeiten vom Ordner der Datei aufwärts, eine von `.stylelintrc` und `.stylelintrc.{json,yaml,yml,js,ts,cjs,mjs}`, dieselben Namen in `.config/` ohne führenden Punkt, `stylelint.config.{js,ts,cjs,mjs}` oder eine `package.json` mit dem Schlüssel `stylelint`. Sonst `--config` und die Vorgabe-Konfiguration von loomux, `verify/stylelint.config.mjs` im [Zustandsverzeichnis](#maschinenweite-einstellungen-configtoml-im-zustandsverzeichnis), die stylelint-config-standard-scss erweitert; `loomux check` und die Hooks schreiben sie dorthin, bevor die Lanes starten, nie in den Arbeitsbaum. Eine Konfiguration nur in einem Unterordner des Bereichs findet die Prüfung des ganzen Bereichs nicht, ebenso wenig eine globale (`~/.config/stylelint/…`): Dort wird die Vorgabe trotzdem übergeben. Eine bearbeitete `.less`- oder `.sass`-Datei ohne Konfiguration des Projekts ist `unavailable` (`no stylelint configuration for .less`): Die Vorgabe liest SCSS. |
| `{css-files}` | Nur `css`, wie oben: keine Dateiliste, sondern `--allow-empty-input`, je Verzeichnis, das der Walk des Code-Graphen auslässt (`node_modules`, `dist`, `build`, `coverage`, `htmlcov`, `vendor` und die übrigen), ein `--ignore-pattern **/<dir>/**`, dazu `--ignore-pattern **/*.min.css` und der Glob `**/*.{css,scss}`; Punktordner lässt der Glob von stylelint von sich aus aus. |
| `{html-files}` | Nur `html`, wie oben, allein stehend und einmal je Befehl: die `.html`- und `.htm`-Dateien des Bereichs, relativ und sortiert, außerhalb von Punktordnern und der Verzeichnisse, die der Walk des Code-Graphen auslässt, jede ein eigenes Argument. html-validate hat keinen Schalter, der ein Verzeichnis auslässt. Eine lange Liste wird auf mehrere Befehle der Lane verteilt, jeder unter 8000 Zeichen, auf jedem System: Unter Windows ist `npx` die `npx.cmd`, die cmd.exe ausführt, und cmd.exe nimmt höchstens 8191. Ohne Seite ist die Lane `unavailable` (`none found: *.html, *.htm`). |
| `{shell-files}`, `{bats-files}` | Nur `shell`, allein stehend und einmal je Befehl: die `.sh`-, `.bash`- und `.bats`-Dateien des Bereichs oder nur seine `.bats`-Dateien, aufgelistet und verteilt wie `{html-files}`. Wie dort bleibt ein verschachteltes Repository außen vor (ein Verzeichnis mit eigenem `.git`, etwa ein Submodul mit den Hilfsbibliotheken von Bats). Ohne Datei ist die Lane `unavailable` (`none found: *.bats`). |
| `{godot}` | Nur `gdscript`, anderswo ein Ladefehler. Die Linie kommt aus der `project.godot` des Bereichs: `config/features` nennt Haupt- und Nebenversion, und wo es fehlt — in einem Godot-3-Projekt ab 3.1 — steht `config_version=4` für die ganze 3er-Linie, von der nur die Hauptversion verglichen wird. Ein `config_version`, das keine eigene Linie nennt, `5` ohne `config/features` eingeschlossen, lässt die Lane `unready`. Ein Binary aus `GODOT_BIN` oder `[verify.gdscript] godot` wird an diese Linie gehalten: eines einer anderen Linie wird abgelehnt, nicht übergangen, denn es zu nennen war Absicht. Nennt keines von beiden eines, werden die Engines aus `GODOT_BIN_DIR` (dessen Dateien, deren Name mit `godot` beginnt, in Namensreihenfolge) und danach `godot`/`godot4` vom `PATH` der Reihe nach gefragt, und das erste, das zur Linie passt, gewinnt. Unter Windows wird die `_console.exe` neben einer gefundenen `.exe` genommen, da die Fensterfassung nichts auf stdout schreibt. Ein Mono-Build ist nötig, wo das Projekt einen `[dotnet]`-Abschnitt hat. Passt kein Kandidat, ist die Lane `unready` und nennt gefundene Fassung und gewollte Linie; gibt es gar keinen, ist sie `missing-tool` und sagt, wo gesucht wurde. Jedes verschiedene Binary wird je Lauf einmal gefragt, höchstens 30 s lang; an einem Turn-Ende und in einem Edit zählt die Wartezeit gegen das Budget, und eine Lane, deren Binary nicht rechtzeitig gefragt werden konnte, endet als `budget`, nie als Abweichung. |

Go-Lanes laufen mit Arbeitsverzeichnis und Build-Cache des Go-Werkzeugs im
Home des Nutzers: `GOTMPDIR=~/.loomux/tmp` und `GOCACHE=~/.loomux/go-cache`,
jeweils nur, wo die Umgebung den Wert nicht schon setzt. Eine Sandbox, die
einen Hook nur in freigegebene Ordner schreiben lässt, verweigert `%TEMP%` und
den Standard-Cache, und dann scheitert jeder Go-Befehl, bevor er eine Quelle
liest; ein fester Ordner je Nutzer wird einmal freigegeben und gilt für jedes
Repository. Er liegt außerhalb jedes Repositorys, also finden die temporären
Verzeichnisse der Tests kein Repository über sich. Lässt sich der Ordner nicht
anlegen oder beschreiben, ist die Lane `unready` und nennt den freizugebenden
Pfad.

Unter Windows kann loomux selbst als Low-Prozess laufen. Meist liegt das
Binary dann in einem Ordner mit Low-Label; manche Agenten-Sandboxes setzen
ein solches Label auf ein Repository. In diesem Fall nennt die Lane das
Label als Ursache. Ein Low-Prozess darf nur dort schreiben, wo der Ordner
ebenfalls Low ist. Abhilfe schafft eine Kopie des Binarys, die außerhalb
dieses Ordners läuft. So machen es auch die Hooks eines loomux-Checkouts.

- Eine `coverage`-Lane, die `{coverprofile}` liest, während weder `test`,
  `test.measuring` noch `coverage.measure` desselben Stacks es schreibt, ist
  ein Ladefehler.
- Fehlt eine Coverage-Datei, wenn die Lane startet, ist sie `failed`:
  `<path> is missing: the measuring run did not write it`.
- **Aufräumen.** `loomux check` und der post-edit-Hook legen beide
  `.loomux/state/cover/` an, bevor eine Lane startet, und räumen danach gleich
  auf. Ein grüner Lauf löscht am Ende seine eigenen
  Coverage-Dateien; ein roter lässt sie zum Nachsehen liegen. Dateien anderer
  Läufe werden gelöscht, sobald sie 24 Stunden alt sind, damit zwei Läufe
  nebeneinander einander nie die Profile löschen. Einen Pfad außerhalb von
  `.loomux/state/cover/` berührt loomux nie. Neben dem Ordner schreiben sie
  die Vorgabe-Konfiguration von stylelint ins Zustandsverzeichnis, wo sie
  fehlt oder abweicht und eine Lane des Laufs sie nennt, über eine temporäre
  Datei, die an ihren Platz umbenannt wird (siehe `{stylelint-config}`).

#### Presets

Die Presets sind ins Binary eingebettet (`internal/verify/presets.toml`) und
benutzen das Schema oben; ein Preset kann also nichts sagen, was ein Projekt
nicht auch sagen könnte. Die Schichten sind: Preset, dann die erste
**Variante**, deren Signal die Erkennung fand, dann `[verify.<stack>]`. Jeder
Bereich wählt seine Variante aus den Signalen, die in ihm oder in der Wurzel
gefunden wurden; ein Signal in einem anderen Bereich redet dort nicht mit.
Eine später gefundene Variante gilt dort, wo sie keine Art formt, die eine
frühere gewonnen hat (`biome` für `lint` neben `jest` für `test` und
`coverage`); eine Variante, die keine Art formt, wie `maven`, gewinnt alle.

| Stack | `lint` | `types` | `test` | `coverage` |
|---|---|---|---|---|
| go | `go vet ./...`, `{loomux} check gofmt .` (parallel) | — | `go test ./... -count=1` | `{loomux} check gocover --profile {coverprofile}` |
| python | `uvx ruff check . --output-format=concise` | `uv run --with mypy mypy --no-error-summary --no-pretty --exclude-gitignore .`; mit `pyright`: `uv run pyright`; mit `mypy`: `uv run mypy --no-error-summary --no-pretty` | `uv run --with pytest pytest -q --tb=short --no-header` | `uv run --with coverage coverage report --skip-covered --skip-empty -m` |
| typescript | `npx eslint .`; mit `biome`: `npx biome check .` | `npx tsc --noEmit`; mit `vue-tsc`: `npx vue-tsc --noEmit` | `npx vitest run`; mit `jest`: `npx jest --ci` | `{loomux} check linecov --report coverage/lcov.info`, gemessen von `npx vitest run --coverage --coverage.reporter=lcov`; mit `jest`: von `npx jest --ci --coverage --coverageReporters=lcov` |
| vue | wie typescript | `npx vue-tsc --noEmit`; mit `tsconfig-app`: `npx vue-tsc --build` | wie typescript | wie typescript |
| svelte | wie typescript | `npx svelte-check`; mit `tsconfig-app`: `npx svelte-check --tsconfig ./tsconfig.app.json` | wie typescript | wie typescript |
| css | `{stylelint} {stylelint-config} {css-files}` | — | — | — |
| html | `{html-validate} --preset standard {html-files}` (html-validate nimmt das Preset nur, wo es keine Konfiguration des Projekts findet); mit `htmlhint`: `{htmlhint} {html-files}` | — | — | — |
| gdscript | `uvx --python <3.15 --with setuptools<81 --from gdtoolkit gdlint .` | — | `{loomux} check godot-suite --godot {godot}` (mit `gdUnit4`), `{loomux} check gut-suite --godot {godot}` (mit GUT) | `{loomux} check linecov --report {coverdata}` (mit `gdUnit4` und `NanoCoverage`) |
| csharp | `dotnet format {solution} --verify-no-changes` | `dotnet build {solution} --nologo --no-incremental -warnaserror` | `dotnet test {solution} --nologo` (wo ein `.csproj` `Microsoft.NET.Test.Sdk` oder `xunit.v3` nennt) | `{loomux} check linecov --report {coverdata}/*/coverage.cobertura.xml`, gemessen von `dotnet test` mit `--collect "XPlat Code Coverage" --results-directory {coverdata}`; mit `mtp`: `{loomux} check linecov --report {coverdata}/*.cobertura.xml`, gemessen von `dotnet test` mit `--results-directory {coverdata} -- --coverage --coverage-output-format cobertura` (wo ein `.csproj` `Microsoft.Testing.Extensions.CodeCoverage` nennt) |
| cpp | `run-clang-tidy -p build -quiet` | `cmake --build build --parallel` | `ctest --test-dir build --output-on-failure` | `gcovr --root . --object-directory build --fail-under-line 100 --txt` |
| java | `mvn -B -q checkstyle:check` (wo `pom.xml` `maven-checkstyle-plugin` nennt); mit `gradle`: `{gradle} checkstyleMain checkstyleTest` (wo ein `build.gradle*` `checkstyle` nennt) | `mvn -B -q -DskipTests compile test-compile`; mit `gradle`: `{gradle} compileJava compileTestJava` | `mvn -B -q test`; mit `gradle`: `{gradle} test` | `{loomux} check linecov --report target/site/jacoco/jacoco.xml --report */target/site/jacoco/jacoco.xml`, gemessen von `mvn` mit `org.jacoco:jacoco-maven-plugin:0.8.16:prepare-agent` und `:report`; mit `gradle`: `{gradle} jacocoTestReport` und `check linecov` auf `build/reports/jacoco/test/jacocoTestReport.xml` (wo ein `build.gradle*` `jacoco` nennt) |
| php | `php vendor/bin/phpcs {phpcs-standard} {phpcs-files}`; bei einem Edit auch `php -l {file}` | `php vendor/bin/phpstan analyse --no-progress {phpstan-defaults}` | `php vendor/bin/phpunit` | `{loomux} check linecov --report {coverdata}`, gemessen von `php -d xdebug.mode=coverage vendor/bin/phpunit --coverage-cobertura {coverdata}` |
| shell | `shellcheck -x -P SCRIPTDIR {shell-files}` | — | `bats {bats-files}` (wo es eine `.bats`-Datei gibt) | — |
| sql | `uvx sqlfluff lint .` (wo eine sqlfluff-Konfiguration einen `dialect` nennt) | — | — | — |
| rust | `cargo clippy --workspace --all-targets --config 'build.warnings="deny"'`, `cargo fmt --all --check` | `cargo check --workspace --all-targets` | `cargo test --workspace` (wo eine `.rs`-Datei `#[test]` enthält oder ein Verzeichnis `tests/` besteht) | `{loomux} check linecov --report {coverprofile}`, gemessen von `cargo-llvm-cov llvm-cov --workspace --lcov --output-path {coverprofile}` |

- Die Python-Lanes bringen ihre Werkzeuge mit `uv run --with` mit: Ein
  Projekt, das mypy, pytest oder coverage nicht als Abhängigkeit führt, fährt
  sie trotzdem, in seiner eigenen Umgebung, und eines, das sie pinnt, behält
  seine Pins. Ohne mypy-Konfiguration prüft mypy die Wurzel; Punktordner wie
  `.venv` und was `.gitignore` nennt, lässt es aus. Das Flag dafür,
  `--exclude-gitignore`, gibt es ab mypy 1.16: Ein Projekt, das ein älteres
  mypy pinnt, setzt `[verify.python.types]` selbst oder konfiguriert mypy und
  bekommt damit die Variante. Die Variante `mypy` greift,
  wo `[tool.mypy]` in `pyproject.toml`, `mypy.ini`, `.mypy.ini` oder `[mypy]`
  in `setup.cfg` steht: Sie nennt kein Ziel, also muss diese Konfiguration
  `files` setzen. Mit `pyright` und `mypy` zugleich prüft pyright.
- Das gdscript-`lint` holt `gdlint` aus dem Paket `gdtoolkit`, in dem es
  ausgeliefert wird; ein Paket `gdlint` kennt die Registry nicht.
  `--python <3.15` und `--with setuptools<81` halten gdtoolkit 3 lauffähig: sein
  Parser importiert `sre_parse`, das Python 3.15 entfernt hat, und es importiert
  `pkg_resources`, das setuptools 81 entfernt hat.
- Die gdscript-Presets `test` und `coverage` fahren `loomux check
  godot-suite` (gdUnit4 headless, in Scherben; es entscheidet nach dem
  gdUnit4-Bericht, nie nach dessen Exit-Code) und brauchen keine
  Konfiguration, wo das Projekt die Addons mitbringt. `when_found` erkennt
  sie: `test` braucht eine `plugin.cfg`, die `gdUnit4` nennt, `coverage`
  zusätzlich eine, die `NanoCoverage` nennt. Fehlen sie, ist die Lane
  `unavailable` (`none found: plugin.cfg:NanoCoverage`), und das Projekt läuft
  ohne sie weiter. Laufen beide Lanes in einem Lauf, misst `test` in seiner
  Form `measuring`, und `coverage` liest, was es nach `{coverdata}`
  geschrieben hat; `coverage` allein fährt die Suite im Schritt `measure`.
  Nur dieser Schritt und `test` nennen `{godot}`: Ein Commit, den `test` per
  `skip_when_only` überspringt, braucht auch für `coverage` kein Godot-Binary.
  Beide Lanes tragen `lock`, weil sich zwei Läufe `.godot/loomux/` auch ohne
  Instrumentierung teilen, und keine hat eine Form `on_file`: Ein Edit fährt
  keine Suite. `import_check` gilt für beide.

  Abschalten: `test = false` (und `coverage = false`) in `[verify.gdscript]`;
  `lock = false` an einer Lane behält sie und lässt das Sperren weg. Ein
  Projekt, das seine eigene Suite fährt (GUT etwa), schreibt die
  String-Form `test = "…"`, die die Lane des Presets ersetzt. In der
  Tabellenform verwirft `commands` allein das `when_found` des Presets (es
  schützt die Befehle des Presets, nicht die des Projekts) und behält den
  Rest der Lane; setzt darum auch `measuring`, sonst misst ein
  Coverage-Lauf weiter mit der Form des Presets.
  `{godot}` findet das Binary und prüft es gegen das Projekt (siehe die
  Platzhaltertabelle); schreibt ein Projekt den Pfad stattdessen selbst in den
  Befehl, steht er mit Vorwärtsschrägstrichen, in einfachen
  Anführungszeichen, wenn er ein Leerzeichen enthält: In einfachen
  Anführungszeichen ist ein Backslash literal, in doppelten nur, wenn nicht
  `$`, ein Backtick, `"` oder `\` folgt, denn dann schützt er dieses Zeichen.
  Vor einem Zeilenumbruch in doppelten Anführungszeichen fällt er ebenfalls
  weg, der Zeilenumbruch bleibt aber im Wort (eine Shell ließe beide weg).
  Außerhalb von Anführungszeichen ist jeder Backslash ein Escape-Zeichen. Ein
  hier genanntes Werkzeug muss auf dem `PATH` liegen oder mit seinem Pfad
  stehen, sonst ist die Lane `missing-tool`: rot für `loomux check` und den
  Stop-Hook.
- sqlfluff läuft nicht ohne Dialekt, und welchen ein Projekt spricht, kann
  loomux nicht wissen. Der sql-`lint` läuft darum nur, wo ein `dialect` in
  `.sqlfluff`, `setup.cfg`, `tox.ini`, `pep8.ini` (Abschnitt `[sqlfluff]`)
  oder `pyproject.toml` (Abschnitt `[tool.sqlfluff.core]`) steht, im Bereich
  oder darüber, bei einem Edit im Verzeichnis der Datei oder darüber; sonst
  ist er `unavailable`, ebenso ohne ein Netz, über das sqlfluff kommt.
  sqlfluff verbindet eine verschachtelte Konfiguration mit der darüber, ein
  Repository kann also mehrere Dialekte halten. `uvx` fährt sqlfluff allein:
  Ein Projekt, das dessen dbt-Templater oder ein anderes Plugin nutzt,
  schreibt unter `[verify.sql]` seinen eigenen `lint`, der läuft, wie er
  dasteht.
- Die `on_file`-Formen: go `go vet ./...` und `{loomux} check gofmt {file}`
  (ein Edit formatiert nur seine eigene Datei), gdscript
  `uvx --python <3.15 --with setuptools<81 --from gdtoolkit gdlint {file}`,
  cpp `clang-format --dry-run --Werror {file}` (prüft, schreibt nie um),
  typescript, vue und svelte `npx eslint --cache {file}` (biome: `npx biome check {file}`),
  css `{stylelint} {stylelint-config} {file}`, html
  `{html-validate} --preset standard {file}` (htmlhint: `{htmlhint} {file}`), shell
  `shellcheck -x -P SCRIPTDIR {file}`, sql `uvx sqlfluff lint {file}`, rust `cargo fmt --check -- {file}`
  (Cargo prüft das Crate oder den Workspace; `{file}` engt das nicht ein).
- `lint`, `types`, `test` und `coverage` von cpp tragen `needs =
  ["build/CMakeCache.txt"]`: solange der Build-Baum nicht konfiguriert ist,
  sind sie `unready` mit `build/CMakeCache.txt is missing: configure the build
  first`. Ein Edit führt das `clang-format` der Lint-Lane auf der Datei
  trotzdem aus; es braucht keinen Build-Baum. Eine `CMakeLists.txt`,
  `CMakePresets.json` oder `meson.build` in der Wurzel macht die Wurzel zum
  einzigen `cpp`-Bereich: Sie baut, was darunter liegt, und ein Unterordner,
  für sich geprüft, fände keinen Build-Baum. Konfigurieren ist Sache des Projekts (Generator, Optionen,
  Toolchain), loomux rät keinen Konfigurationsschritt. Der Lint läuft über
  `run-clang-tidy`, denn `clang-tidy` prüft nur die Dateien, die man ihm
  nennt, und die Compile-Kommandos nennen alle; `test` läuft
  `after = "types"`, denn ctest führt aus, was der Build gebaut hat.
- Die rust-Lanes führen Cargo aus. `lint` macht die Lints der lokalen Crates
  mit `--config 'build.warnings="deny"'` (eine Cargo-Einstellung, ab Cargo 1.97
  beachtet) zu Fehlern, statt mit `-- -D warnings`, das den Build-Cache von
  Cargo verwirft; die Anführungszeichen gehören zum Wert, den Cargo als TOML
  liest. Keine Lane nimmt ein `lock`: Cargo sperrt `target/` selbst. `clippy`,
  `check`, `test` und der messende Lauf nehmen `--workspace`, `cargo fmt`
  nimmt `--all`, damit ein Wurzelpaket mit Mitgliedern auch seine Mitglieder
  prüft. Die Test-Lane misst über `cargo-llvm-cov llvm-cov` (die Form, zu der
  `cargo llvm-cov` wird), das die Suite selbst ausführt und das Werkzeug
  `cargo-llvm-cov` sowie `llvm-tools-preview` von rustup braucht; die Datei
  wird unter ihrem eigenen Namen gesucht, fehlt sie, ist die Lane
  `missing-tool` und `coverage` dahinter `blocked`. Eine `Cargo.toml` in der
  Wurzel macht die Wurzel zum einzigen `rust`-Bereich: Ihr Workspace baut seine
  Mitglieder, die für sich geprüft ein zweites Mal gebaut würden. Tests findet
  man an `#[test]`, an einem Attributpfad auf `::test` (`#[tokio::test]`,
  auch `#[async_std::test]` und `#[sqlx::test]`) und an einem Verzeichnis
  `tests/`; auch ein bloßer Aufruf `foo::test(x)` zählt, was harmlos ist, denn
  `cargo test` führt dann null Tests aus, und `#[rstest]` allein trifft nicht.
- Die java-Lanes führen Maven aus; die Variante `gradle` (ein `build.gradle`,
  `settings.gradle` oder ihre `.kts`-Formen, wo darunter eine `.java`-Datei
  liegt) führt Gradle über `{gradle}` aus. Liegen `pom.xml` und ein
  Gradle-Build in einem Bereich nebeneinander, steht die Variante `maven` vorn
  und gewinnt; `loomux check --show` markiert jede Lane, die sie entschieden
  hat, mit `# preset, variant maven over gradle`. Maven in `a/` und Gradle in
  `b/` prüfen jeweils ihren eigenen Bereich, und ein Maven-Beispiel unter einem
  Gradle-Build in der Wurzel lässt die Wurzel Gradle; `--show` druckt einen
  Bereich, dessen Build von dem des ersten Bereichs abweicht, als
  auskommentierten Block `# java in <bereich>:`. Ein `pom.xml` oder Gradle-Build in
  der Wurzel macht die Wurzel zum einzigen `java`-Bereich: Er baut seine
  Module, die für sich geprüft daneben kompilieren würden. `types` trägt
  `lock`, das jede Lane des Bereichs bindet, denn alle schreiben `target/`
  oder `build/`; `test` läuft `after = "types"`, denn es kompiliert zuerst,
  und ein Kompilierfehler machte es ein zweites Mal rot. Der Maven-`lint` läuft nur, wo ein `pom.xml` das
  `maven-checkstyle-plugin` konfiguriert: Kein Checkstyle liest jede
  Java-Version, also wählt das Projekt. `mvn checkstyle:check` von der
  Kommandozeile führt die Ausführung `default-cli` des Plugins aus, die eine
  `<configuration>` innerhalb einer `<execution>` nicht liest: Dort prüft
  Checkstyle gegen sein vorgegebenes `sun_checks.xml`. Die Konfiguration
  gehört dann auf die Ebene des Plugins, oder das Projekt schreibt
  `[verify.java] lint` selbst. Der Gradle-`lint` führt `checkstyleMain
  checkstyleTest` aus, wo ein `build.gradle*` im Bereich, Unterprojekte
  eingeschlossen, `checkstyle` nennt; Checkstyle, das nur ein
  Konventions-Plugin anwendet (`buildSrc`, `build-logic`), bekommt keine
  Lint-Lane, was die Lane entfernt und nichts rot macht. Die
  Checkstyle-Tasks von Gradle kompilieren zuerst, denn ihr Klassenpfad hält
  die Klassen; ein Kompilierfehler zeigt sich darum in `lint` ebenso wie in
  `types`. Ein Android-Plugin (`com.android` in einem `build.gradle*` oder in
  `gradle/libs.versions.toml`; unter einem Gradle-Build in der Wurzel auch
  eine Ebene tiefer, wo das Modul, das es anwendet, meist liegt) wählt die
  Variante `android`: Ein Android-Build hat kein `compileJava`, und seine
  Tasks hängen von der Build-Variante ab, also sind `lint`, `types`, `test`
  und `coverage` dort aus, und das Projekt schreibt sie in `[verify.java]`,
  wenn es sie will; Graph und Regeln bleiben. Maven misst über die vollen
  Koordinaten von JaCoCo und braucht kein JaCoCo im `pom.xml`; das
  Gradle-`coverage` braucht das Plugin `jacoco` im Build, und seine
  `test`-Lane misst nicht, denn ohne das Plugin gibt es kein
  `jacocoTestReport`. Gelesen werden die Berichte im Bereich und in den
  Modulen eine Ebene darunter.
- Die csharp-Lane `test` misst über den VSTest-Collector von coverlet, den
  `dotnet test` ab dem .NET-10-SDK verweigert, sobald das Projekt auf
  Microsoft.Testing.Platform läuft (MTP; xunit.v3 tut das ab 4.0). Eine
  `global.json`, deren `test.runner` `Microsoft.Testing.Platform` ist, wählt
  die Variante `mtp`: Sie schaltet `dotnet test` in den MTP-Modus, die
  Eigenschaften und Pakete eines Projekts tun das nicht; `DOTNET_TEST_RUNNER`,
  das .NET 11 stattdessen liest, ist keine Datei und wählt nichts. Auf MTP
  misst die Lane `test` nicht, denn eine Testanwendung ohne
  `Microsoft.Testing.Extensions.CodeCoverage` weist `--coverage` ab;
  `coverage` fährt die Suite selbst über diese Erweiterung, wo ein `.csproj`
  sie nennt, und liest den Cobertura-Bericht, den sie unter einem GUID-Namen
  nach `{coverdata}` schreibt. Die Erweiterung beachtet
  `[ExcludeFromCodeCoverage]` von Haus aus, den Marker, den `check linecov`
  kennt.
- Die php-Lanes führen die Werkzeuge des Projekts aus `vendor/bin` aus, über
  `php`, denn die Proxys von Composer sind PHP-Skripte. Jede Lane nennt ihr
  Werkzeug in `when_found`: Vor `composer install` ist sie `unavailable`,
  nicht rot, und Graph und Regeln laufen trotzdem. Ohne eigene Konfiguration
  prüft PHP_CodeSniffer PSR-12 über den Bereich, `vendor/` ausgenommen, und
  PHPStan die Stufe `max` auf den Autoload-Pfaden von `composer.json` oder
  `src`; mit einer liest jedes Werkzeug sie (siehe
  die Platzhalter). Ein Edit lässt die Datei zusätzlich von `php -l` parsen,
  auch vor `composer install`.
  Coverage braucht Xdebug: `-d xdebug.mode=coverage` schaltet es nur für den
  messenden Lauf ein, und PHPUnit schreibt Cobertura, das `check linecov`
  liest; den Umfang gibt `<source>` in `phpunit.xml` vor. Ein `composer.json`
  in der Wurzel macht die Wurzel zum einzigen `php`-Bereich: Sein `vendor/`
  dient den Paketen darunter.
- Die typescript-Lanes, auch die für JavaScript, warten auf die Werkzeuge
  des Projekts in einem `node_modules` des Bereichs oder eines Verzeichnisses
  darüber bis zur Wurzel, wo auch `npx` sie findet (ein Workspace hebt die
  Werkzeuge seiner Mitglieder in die Wurzel, die dann in deren Version
  laufen): Jede nennt ihr Werkzeug unter
  `node_modules/.bin/` in `when_found` (die Variante `biome` nennt `biome`),
  denn ohne Terminal beantwortet `npx` seine Installationsfrage selbst und
  lädt die neueste Version ungepinnt nach. Vor `npm install` sind sie
  `unavailable`, nicht rot, und Graph und Regeln laufen trotzdem. Yarn
  Plug'n'Play hat kein `node_modules`, dort bleiben sie dauerhaft
  `unavailable`. `types` braucht
  zusätzlich eine `tsconfig.json` im Bereich selbst (`./tsconfig.json`: tsc
  sucht sie von dort aufwärts) und `coverage`
  `@vitest/coverage-v8`; ohne das Paket läuft `test` ungemessen. Coverage ist der
  lcov-Bericht von vitest über `check linecov`; vitest hält seine
  Einstellungen im Code, also werden Dateien, die im Bericht fehlen, nicht
  geprüft.
- Die Variante `jest` (`"jest"` in einer `package.json` oder eine
  `jest.config.*`, im Bereich oder in der Wurzel) ersetzt vitest in `test` und
  `coverage`, so wie `gradle` Maven ersetzt: `npx jest --ci` (ein fehlender
  Snapshot schlägt fehl, statt geschrieben zu werden), gemessen mit
  `--coverage --coverageReporters=lcov`, und beide warten auf
  `node_modules/.bin/jest`. `check linecov` liest `coverage/lcov.info`; der
  Standard-Provider von Jest beachtet `istanbul ignore`, das das Profil
  `nyc` liest. Stehen vitest und Jest nebeneinander, gewinnt Jest. Mocha und
  `node --test` bekommen keine Test-Lane.
- Die vue- und svelte-Lanes fahren dieselben Werkzeuge und warten auf sie. Wo
  ein Bereich auch typescript-Stack ist, also jedes Vue- oder Svelte-Projekt
  mit `.js`- oder `.ts`-Dateien, fährt eine Prüfung jedes davon einmal: Der
  Komponenten-Stack trägt es (`vue` vor `svelte`), und der andere ist
  `not-applicable` („lint covered by lint/vue“). Bei `types` tritt nur
  typescript zurück, und nur, wo der Prüfer des Komponenten-Stacks, vue-tsc
  oder svelte-check, installiert ist: Er liest auch die `.ts`-Dateien. Eine Tabelle entscheidet anders: Eine Lane, die
  sie formt, läuft immer, und der Stack, dessen Tabelle `lint` nennt, oder
  `test` oder `coverage`, trägt diese Lane für beide; `[verify.typescript]
  lint = "…"` oder `lint = false` gilt also auch für die Komponenten; ein scharfer
  Schlüssel muss die Lane nennen, die läuft. Eine
  Bearbeitung prüft ihre Datei mit den Lanes des eigenen Stacks, eine
  `.ts`-Datei mit vue-tsc, wo eine `package.json` `vue-tsc` nennt (Variante
  `vue-tsc`), denn tsc kann eine importierte Komponente nicht lesen.
- ESLint liest eine `.svelte`-Datei nur, wo die Konfiguration des Projekts
  `eslint-plugin-svelte` enthält; biome liest ihr Skript, und die ganze
  Komponente, wo `html.experimentalFullSupportEnabled` eingeschaltet ist.
  svelte-check schlägt bei einem Fehler fehl, nicht bei einer Warnung (ein
  Projekt, das beides will, setzt `npx svelte-check --fail-on-warnings`
  selbst).
- Die Variante `tsconfig-app` (eine `tsconfig.app.json` neben einer
  `tsconfig.json`, im Bereich oder in der Wurzel) prüft mit `vue-tsc
  --build`: Die `tsconfig.json`, die create-vue schreibt, referenziert nur
  die anderen, und `--noEmit` prüfte keine Datei und wäre grün. svelte-check
  folgt keinen `references`; dort nennt die Variante darum die
  `tsconfig.app.json`, die create-vite schreibt, und was allein
  `tsconfig.node.json` enthält, wird nicht geprüft.
- **Messen.** `test` misst nur, wenn `coverage` im selben Lauf steht und
  gefunden wird, was das `when_found` von `coverage` nennt (go:
  `-covermode=set -coverprofile={coverprofile}`, python:
  `uv run --with coverage --with pytest coverage run -m pytest …`); allein bleibt es der schnelle Weg.
  `coverage` läuft `after = "test"`, wartet aber nur dann auf `test`, wenn die
  Test-Lane, wie sie für diesen Lauf geplant ist, eine Datei schreibt, die
  `coverage` liest: Sie läuft in ihrer Form `measuring`, oder ihr Befehl nennt
  das `{coverprofile}` oder `{coverdata}`, das `coverage` liest. Ein
  Python-`coverage`, das mit coverage.py berichtet (`coverage report`, `xml`,
  `json`, `html` oder `lcov`), liest `{coverdata}` über `COVERAGE_FILE`, auch
  wenn sein Befehl es nicht nennt; da jede Python-Lane diese Variable
  bekommt, sagt die Umgebung nichts darüber, wer schreibt. Ein `coverage`,
  das keine solche Datei liest, wartet in jedem Fall auf `test`. Sonst, und
  allein angefragt, misst `coverage` selbst mit `measure`; so bekommt auch
  `[verify.go] test = "go test ./..."`, das `measuring` des Presets verwirft,
  sein Profil. Ein `coverage` ohne `measure`, das eine Coverage-Datei liest,
  die im Lauf niemand schreibt, ist rot: „`test` did not run and there is no
  measure step" oder „`test` does not write what this lane reads and there is
  no measure step". Eins, das keine Coverage-Datei liest, läuft einfach.
- **Die Schwelle steht im Tor:** `--floor` bei `gocover`, `fail_under` in
  `pyproject.toml` für Python, `--fail-under-line` bei gcovr. Nur Go prüft je
  Funktion (100 %, außer `//coverage:exempt <grund>` steht über `func`).
- Das Go-Preset misst ohne `-coverpkg`, weil es den Modulpfad nicht kennt; es
  untertreibt deshalb bei Tests über Paketgrenzen. Ein Projekt nennt
  `-coverpkg` in seinem `test.measuring` und `coverage.measure`, wie loomux
  selbst.
- GDScript hat ein Coverage-Preset nur dort, wo Nano Coverage neben gdUnit4 liegt; `check linecov` hält dann die Zeilen, die es meldet.

#### Die Art `graph`

Die fünfte Art prüft, was die Änderung eines Commits im Code-Graphen
erreicht. Ein Preset haben Go, Python, GDScript, C#, C++, Java, PHP, TypeScript, Vue, Svelte, CSS, HTML, Rust, Shell und SQL, mit denselben Befehlen:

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

`graph-fresh` baut einen gedrifteten Graphen neu; `blast-audit --cached` ist
rot, wenn ein gestagter Bereich einen Seed mit mindestens fünf Aufrufern hat
(Aufrufer in Tests zählen mit) und kein geänderter Test ihn erreicht (siehe
[CLI-Referenz](cli-reference.md#loomux-check-blast-audit---root-pfad---cached----base-ref---threshold-n---skip-test-callers)).
Die Befehle laufen nacheinander, und `blast-audit` läuft auch nach einem roten
`graph-fresh`, gegen den Graphen auf der Platte; die Lane ist dann ohnehin rot.

- **Eine Lane je Lauf, in der Wurzel.** Der Graph gehört der Projektwurzel,
  nicht einem Stack. Ein Stack mit mehreren Bereichen bekommt trotzdem ein
  `graph/go`, nicht einen Neubau je Bereich, und von mehreren Stacks mit
  Graph-Befehl führt ihn nur der ranghöchste aus: in einem
  Repository mit Go und Python läuft `graph/go`, und `graph/python` ist
  `not-applicable` („graph covered by graph/go“), das Urteil bleibt grün. Der
  Rang ist `go`, dann `python`, `gdscript`, `csharp`, `cpp`, `java`, `php`, `typescript`, `css`, `html`, `rust`, `vue`, `svelte`, `shell` und `sql`; ein Stack außerhalb dieser
  Liste folgt ihnen in Byte-Reihenfolge. In einem Repository mit einem
  Godot-Projekt neben Go oder Python trägt deren Lane, und `graph/gdscript`
  ist `not-applicable` („graph covered by graph/go“ oder „graph/python“); `graph/gdscript` trägt
  in einem Projekt mit keinem von beiden. Die Lanes bleiben in
  Byte-Reihenfolge aufgelistet, welche auch immer trägt. Ein
  Stack ohne Graph-Lane (etwa `project`) trägt nichts: seine Lane meldet „no
  command“, und der nächste Stack mit Befehl läuft.
- **Nur in einem Check.** Im Edit-Scope plant `graph` gar keine Lane, wie
  eine Art ohne Befehl: ein Profil `edit` mit `graph` baut bei einem Edit nie
  neu.
- **Eine Prüfung entscheidet, bevor die Lane startet.** `loomux check` fragt
  in dieser Reihenfolge, ob `.loomux/state/graph/wiring.json` existiert, ob es
  ein `HEAD` gibt (`git rev-parse --git-path MERGE_HEAD HEAD`), ob kein Merge
  läuft und ob etwas gestagt ist (`git diff --cached --quiet`). Das erste
  „nein“ macht die Lane `not-applicable` mit diesem Grund, und das Urteil
  bleibt grün. Die Lane ist darum lokal: `not-applicable` in CI und in jedem
  frischen Klon (`.loomux/state/` wird nicht eingecheckt), bei einem
  manuellen `loomux check precommit` ohne gestagte Änderungen, bei
  `commit --amend` ohne neue Änderungen, während eines Merges und beim
  Root-Commit. Sie läuft nur, wo jemand den Graphen gebaut hat.
- **Am Stop-Tor urteilt die Lane über die Runde gegen HEAD.** `stop`
  enthält `graph` als Vorgabe. Am Rundenende ist der Index meist leer; der
  Stop-Hook schreibt die Arbeit darum über eine Kopie des Index
  (`loomux-stop-index-<pid>` im Git-Verzeichnis, mit `add -A`, unversionierte
  Dateien eingeschlossen, `.loomux/state` ausgenommen) und gibt nur der
  Graph-Lane diese Kopie als `GIT_INDEX_FILE`; `blast-audit --cached`
  vergleicht dann alles, was git nicht ignoriert, mit `HEAD`. Die Kopie wird
  nach der Kette gelöscht, gleich mit welchem Urteil; eine, die ein während
  der Kette abgebrochener Prozess zurückließ, löscht das nächste Rundenende.
  Ihre Prüfung fragt, ob der Graph existiert, ob es ein `HEAD` gibt, ob kein
  Merge, Rebase, Cherry-Pick oder Revert läuft und ob sich die Arbeit von
  `HEAD` unterscheidet („nothing changed against HEAD“). Eine rote Lane hält
  die Runde (Exit 2) wie jede andere, es sei denn, sie ist in Probe (siehe
  [Schonfrist je Lane](#schonfrist-je-lane-loomuxarmedtoml)). Ohne Graph entsteht keine Kopie, und
  die Lane ist `not-applicable`. Weil die Lane gegen `HEAD` urteilt, gilt ein
  schon grün befundener Baum nur unter demselben `HEAD` wieder als grün:
  Nach einem Commit innerhalb der Runde läuft die Kette erneut.
  Der Befund trägt die Überschrift `blast audit: index against HEAD`, und
  „index“ ist die Kopie: Der gedruckte Befehl, von Hand gegen den echten,
  meist leeren Index gestartet, findet nichts. `loomux check stop` baut
  dieselbe Kopie und fährt dieselben Lanes; das Tor um sie herum — die Marke
  `.loomux/no-verify`, ein schon grün befundener Baum, die Befunde der
  Subagenten, der Blockadezähler — hat nur der Hook. Ein Projekt, das `stop`
  in `[verify.profiles]` selbst definiert, bekommt die Lane erst, wenn es
  `graph` einträgt. **Grenze:** Das Urteil gegen `HEAD` setzt voraus, dass
  das pre-commit-Tor jeden Commit geprüft hat. Ein Commit an ihm vorbei
  innerhalb der Runde (`git commit --no-verify`, ein Cherry-Pick oder Merge,
  ein Klon ohne scharfe Hooks) gehört am Rundenende zu `HEAD` und wird nie
  geprüft.
- **Den Schwellenwert ändern** heißt, `commands` in der Tabelle des Stacks
  zu ersetzen, der die Lane trägt, der ranghöchste (`go`, dann `python`, `gdscript`, `csharp`,
  `cpp`, `java`, `php`, `typescript`, `css`, `html`, `rust`, `vue`, `svelte`, `shell` und `sql`): `[verify.go.graph]` in einem Go-Repository, auch mit einem
  Godot-Projekt, `[verify.python.graph]` in einem Python-Repository ohne Go
  und `[verify.gdscript.graph]` nur in einem Godot-Projekt mit keinem von
  beiden (und so weiter die Rangfolge hinunter). Eine Überschreibung unter einem Stack, der zurücktritt, wird nie
  gelesen. Ersetze **beide** Einträge; eine Lane,
  die nur `blast-audit` nennt, verliert den Neubau:

  ```toml
  [verify.go.graph]
  commands = ["{loomux} check graph-fresh", "{loomux} check blast-audit --cached --threshold 10"]
  ```

- **Die Lane abschalten** heißt `graph = false` unter einem beliebigen Stack.
  Der Graph gehört der Wurzel, also gilt der Schalter für das Projekt: in
  einem Repository mit Go und Python macht `graph = false` unter
  `[verify.go]` (oder unter `[verify.python]`) jede Graph-Lane
  `not-applicable` mit „graph switched off under [verify.go]“, benannt nach
  dem ersten solchen Stack in Byte-Reihenfolge, und kein anderer Stack trägt
  den Graphen an seiner Stelle. Bleibt kein Stack mit Graph-Befehl übrig, wie
  in einem Go-Repository mit `graph = false` unter `[verify.go]`, melden die
  Lanes „no command“, wie schon immer. Ein Schalter unter einem Stack, den
  das Projekt nicht hat, ändert nichts. `graph` aus einem Profil wegzulassen
  (`precommit = ["lint", "types", "test", "coverage"]`) hält die Lane nur aus
  diesem Profil heraus: `loomux check all` und `loomux check graph` planen sie
  weiter.

#### Testerkennung

`test` und `coverage` laufen nur, wo es Tests gibt. Gesucht wird rekursiv in
jedem Bereich, ausgenommen jedes Verzeichnis, dessen Name mit einem Punkt
beginnt (`.git`, `.loomux`, `.venv`, `.tox`, …), sowie `vendor`,
`node_modules`, `third_party`, `venv`, `build`, `target` und `dist`: Die Tests
installierter Pakete machen ein Projekt nicht getestet. Gesucht wird nur, wenn `test` oder `coverage` angefragt ist, das
Profil `edit` läuft also nie durch den Baum.

| Stack | Signal |
|---|---|
| go | eine Datei `*_test.go` |
| python | ein Verzeichnis `tests/`, eine Datei `test_*.py` oder `[tool.pytest` in `pyproject.toml` |
| cpp | `enable_testing(` in `CMakeLists.txt` |
| java | eine Datei `*Test.java`, `*Tests.java`, `Test*.java` oder `*TestCase.java` |
| php | eine Datei `*Test.php` |
| rust | eine Datei `*.rs`, die `#[test]` oder einen Attributpfad auf `::test` enthält (`#[tokio::test]`, mit oder ohne Argumente), oder ein Verzeichnis `tests/` |
| typescript | eine Datei `*.test.*` oder `*.spec.*` oder ein Verzeichnis `__tests__/` (was vitest und Jest von sich aus finden; ein Runner ohne Test schlägt fehl). Welcher Runner läuft, entscheidet der Wächter der Lane: vitest braucht `vitest` in einer `package.json` des Bereichs oder eines Verzeichnisses darüber bis zur Wurzel (die Wurzel eines Workspaces deklariert die Abhängigkeiten ihrer Mitglieder), Jest seine Variante |
| vue, svelte | wie typescript |
| shell | eine Datei `*.bats` |

- Keine Tests: `test` und `coverage` sind `unavailable`.
- Ein `[verify.<stack>].test`, das den Befehl hinschreibt, übergeht die Suche:
  die String- oder Listenform oder eine Tabelle mit `commands`. Wer den Befehl
  hinschreibt, hat Tests. `test = false` und eine Tabelle, die nur
  `measuring`, `threaded` oder einen anderen Schlüssel ändert, behalten die
  Suche.
- Ein Stack ohne Signal (`gdscript`, `project`) fährt seine Lane, sobald sie
  definiert ist.

#### Zustände und Urteil

| Zustand | wann | `loomux check` | post-edit |
|---|---|---|---|
| `ok` | alle Befehle Exit 0 | grün | grün |
| `failed` | Exit ≠ 0, Startfehler, Ausgabe abgebrochen, Coverage-Datei fehlt | rot | rot, Exit 2 |
| `timed-out` | eigenes `timeout` | rot | rot, Exit 2 |
| `budget` | Laufbudget erschöpft | – | übersprungen, genannt |
| `blocked` | die Lane, auf die sie wartet (`after`), ist rot; hinter einer Lane in Probe ist sie selbst in Probe | rot, oder in Probe | rot, Exit 2, oder in Probe |
| `missing-tool` | ein Werkzeug liegt nicht auf dem `PATH`, oder `{godot}` findet kein Godot-Binary | rot | übersprungen, genannt |
| `unready` | Godot hat das Projekt nicht importiert, eine Datei aus `needs` fehlt, oder bei `{godot}` passt das gefundene Binary nicht zum Projekt (Version, Mono-Build) oder der Bereich hat keine lesbare `project.godot` | rot | übersprungen, genannt |
| `unavailable` | Art definiert, kann nicht laufen (keine Tests gefunden) | neutral, zählt als „nichts lief" | nicht angezeigt |
| `not-applicable` | Art im Stack nicht definiert oder `false`; bei `graph` sagte die Prüfung nein; oder jeder geänderte Pfad passte auf `skip_when_only` | neutral, angezeigt | nicht angezeigt |

- **Was eine Lane erbt.** Konnte die Lane, auf die sie wartet, nicht laufen,
  übernimmt eine Lane deren Zustand (`unavailable`, `not-applicable`, im
  Edit-Scope auch `budget`, `missing-tool`, `unready`), statt `blocked` zu
  werden. Im Check übernimmt sie auch `budget`, wenn sie die Dateien dieser
  Lane liest (eine Coverage-Datei per Name oder Pythons Datendatei): eine Lane,
  die das Budget gestoppt hat, hat nichts zu lesen hinterlassen. Eine Lane, die
  nur wartet, läuft. Ein abgeschaltetes `test` zählt als nicht angefragt:
  `coverage` misst dann selbst mit `measure`.
- **Urteil von `loomux check`, je angefragter Art:** Lief keine Lane einer Art
  und ist die Art nirgends `not-applicable`, druckt der Check
  ``nothing to check for `<art>` `` und endet mit Exit 1, wenn die Anfrage die
  Art nannte -- eine Liste von Arten oder ein Profil, das das Projekt in
  `[verify.profiles]` setzt, auch eines, das ein eingebautes ersetzt. Eine Art
  aus `all` oder einem eingebauten Profil wird stattdessen mit
  ``no lane for `<art>` here, left out`` ausgelassen: Ein Projekt ohne Code hat
  keinen Test. Das gilt nur, solange eine Lane einer anderen angefragten Art
  lief; lief keine, ist jede solche Art ``nothing to check`` und endet mit
  Exit 1, denn ein Tor, das nichts prüft, ist nicht grün. Sonst Exit 0, wenn keine Lane rot ist, und 1, wenn
  eine rot ist. Ein Ladefehler endet mit 1, ein fehlerhafter Aufruf mit 2.
  Eine rote Lane in Probe lässt nichts scheitern und zählt hier nicht als rot.
- **Urteil des post-edit-Hooks:** Eine scharfe rote Lane endet mit Exit 2 und
  ihrer Ausgabe auf `stderr`; eine rote Lane in Probe endet mit Exit 0, und
  ihr Befund geht mit `(probation)` in den Kontext des Hosts. Eine übersprungene Lane blockiert nichts und steht
  ebenfalls auf `stderr`, bei Exit 0 außerdem im Kontext des Hosts auf
  `stdout`, für Claude Code `hookSpecificOutput.additionalContext`; unter
  `--host antigravity` wird dieses `stdout` nicht weitergegeben, denn ob agy
  den Kontext eines PostToolUse liest, ist ungemessen. Eine Datei, deren
  Endung kein aktiver Stack beansprucht, bekommt keine Lanes und endet mit 0;
  unter `--host codex` endet der Aufruf mit 1, sobald die Nutzlast eine Datei
  nennt, denn die Codex-Naht hat keinen Adapter.
- **Urteil des Stop-Tors:** das Profil `stop` im Check-Scope, die Zustände
  gelten also wie in der Spalte `loomux check`. Eine scharfe rote Lane endet mit
  Exit 2 und hält die Runde an, nur die roten Lanes auf `stderr`; eine Kette,
  die nur in Lanes in Probe rot ist, lässt die Runde mit 0 enden; eine Lane, die das
  Budget nicht mehr erreichte, oder eine angefragte Art ohne etwas, das lief,
  endet mit Exit 1 — das Tor konnte nicht urteilen, und die Runde endet. Siehe
  [Hooks](hooks.md#stop).
- **Der Marker `.loomux/no-verify`.** Solange er existiert, lässt das Stop-Tor
  jede Runde enden, ohne die Kette zu fahren. Befunde von Subagenten werden
  trotzdem zugestellt und halten die Runde weiter an. Ein Mensch legt ihn an und entfernt ihn; die Policy
  verweigert einem Agenten den Pfad.

### Schonfrist je Lane: `.loomux/armed.toml`

Eine Lane, die in einem Projekt noch nie grün war, warnt, statt zu scheitern.
`.loomux/armed.toml` nennt die Lanes, die scharf sind: Ein roter Lauf einer
von ihnen lässt das Tor scheitern. Die Datei ist versioniert, damit jeder
Mitwirkende und das CI dieselben Lanes lesen.

```toml
# Lanes that are armed: a red run of one of them fails the gate.
# Written by the pre-commit gate; a human edits it through `loomux gate`.
armed = [
  "lint/go@.",
  "test/go@.",
]
```

| Die Datei | Was es heißt |
|---|---|
| keine | jede Lane ist scharf; jede Ausgabe liest sich wie vor der Funktion |
| vorhanden | jede Lane, die nicht darin steht, ist in Probe, auch eine, die später dazukommt |
| unlesbar (kein TOML, Konfliktmarken, leer, ein unbekannter Schlüssel, falscher Typ) | jede Lane ist scharf, und jeder Lauf sagt es auf `stderr` |

- **Der Schlüssel** lautet `<art>/<stack>@<bereich>`, der Bereich mit
  Vorwärtsschrägstrichen und `.` für die Wurzel. Er trägt den Bereich immer,
  anders als der Name im Bericht: `lint/go` wird im Bericht zu `lint/go@.`,
  sobald ein zweiter Bereich dazukommt, und der Schlüssel bleibt `lint/go@.`.
  Die projektweiten Lanes heißen `lint/wiki@.`, `lint/wiki-sources@.` und
  `<art>/project@.`. Auf der
  Befehlszeile werden dieselben Schlüssel mit `/` geschrieben
  (`lint/go@sub/dir`).
- **In Probe** heißt: Die Lane läuft und zeigt ihre Befunde und lässt nichts
  scheitern. Nur ein roter Zustand trägt `(probation)` (`lint/go: failed
  (probation)`); ein grüner oder übersprungener liest sich wie zuvor.
  `loomux check` und das pre-commit-Tor enden bei jedem Lauf mit einer Lane in
  Probe mit `probation: <schlüssel> (warn only until a green commit arms
  them)`. Der Stop-Hook schließt seinen Bericht nur dann mit dieser Zeile,
  wenn eine Lane in Probe rot ist; der Post-Edit-Hook schreibt keine solche
  Zeile und markiert stattdessen jede rote Lane in Probe mit `(probation)`.
  Eine Lane, die hinter einer Lane in Probe `blocked` ist, ist selbst in Probe
  und nicht rot; hinter einer scharfen ist sie rot. Lanes ohne etwas zu prüfen
  (`not-applicable`, `unavailable`) stehen weder in dieser Zeile noch in
  `loomux gate status`; `missing-tool` und `unready` stehen dort. Die
  Schonfrist gilt gleich für `loomux check`, das pre-commit-Tor, den
  Stop-Hook, den Post-Edit-Hook und das CI.
- **Scharf wird eine Lane** nur durch `loomux check precommit --arm`, und nur,
  wenn der Lauf insgesamt grün endet. Der Befehl schreibt die Datei und legt
  sie selbst in den Index des Commits; der Hook, den `init` schreibt, ruft ihn.
  Ein Commit mit `--no-verify`, ein eigener Hook ohne den Aufruf und das CI
  stellen nichts scharf. Von Hand: `loomux gate arm`.
- **Ein Teilcommit stellt nichts scharf.** Bei `git commit <pfad>` und
  `git commit --only <pfad>` stellt der Lauf nichts scharf, schreibt nichts
  und sagt `not armed: this commit takes only some paths; the next whole
  commit arms the lanes`. Git gibt dem Hook dort einen Index, der nach dem
  Commit nicht der echte wird. Eine dort gestagte Datei käme in den Commit,
  stünde im echten Index aber als gestagte Rücknahme. `git commit`,
  `git commit -a`, `--include` und `--amend` stellen scharf.
- **Wer die Datei anlegt.** `init`, wenn vor dem Lauf weder
  `.loomux/config.toml` noch `.loomux/armed.toml` noch ein pre-commit-Hook von
  loomux stand (und der Teil `config` gewählt ist). **Ein Projekt, in dem loomux schon
  eingerichtet ist, mit einer Konfiguration oder dem pre-commit-Hook von
  loomux, bekommt die Schonfrist nur durch `loomux gate disarm --all`, von
  einem Menschen ausgeführt.** `init` legt dort nichts an, auch nicht, wenn es
  den Hook erneuert.
- **Ein Merge-Konflikt.** Ein Schlüssel je Zeile, sortiert; beide Seiten
  behalten. Solange Konfliktmarken stehen, gilt die Datei als unlesbar, also
  ist alles scharf. `merge=union` wird nicht gesetzt, weil es eine mit `gate
  disarm` entfernte Zeile zurückholte.
- **Zwei Warnhinweise.** Die Datei darf nicht ignoriert sein (`init` ignoriert
  nur `/.loomux/state/`): Ignoriert das Projekt `.loomux/` oder die Datei,
  erreicht sie nie einen Commit und gilt nur auf diesem Rechner; `loomux gate
  status` und `loomux status` warnen davor. Der Wächter verweigert einem Agenten
  das Schreiben der Datei, und scharf stellt ein Agent eine Lane nur über ein
  grünes `loomux check precommit --arm`, innerhalb der Grenzen, die unter
  [Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use) aufgelistet sind.

---

### `[modules]` (Was in diesem Projekt läuft)

Schaltet die drei Module von loomux für ein Projekt ein oder aus. Fehlt die
Tabelle oder ein Schlüssel darin, ist das Modul **an**; ein unbekannter
Schlüssel oder ein Wert außer `true`/`false` lässt die Datei als kaputt
gelten, damit ein vertipptes `graf = false` nicht eingestellt aussieht, ohne
es zu sein.

```toml
[modules]
hooks = true   # post-edit, stop, session-start, subagent-start/-stop
brain = true   # die Wiki-Lanes, die MCP-Werkzeuge brain_*, convert und fetch
graph = false  # die MCP-Werkzeuge graph_*
```

| Schlüssel | Typ | Vorgabe | Aus heißt |
|---|---|---|---|
| `hooks` | Boolean | `true` | `loomux hook post-tool-use`, `stop`, `session-start`, `subagent-start` und `subagent-stop` enden sofort mit 0 und tun nichts. |
| `brain` | Boolean | `true` | Die Lane `lint/wiki` ist überall aus — Edit-Lane, `loomux check` und Stop-Gate —, genau so, wie `[verify.wiki] lint = false` sie abschaltet, und ebenso `lint/wiki-sources`, wie `[verify.wiki-sources] lint = false` sie abschaltet; `loomux mcp` bietet kein `brain_*`-Werkzeug an; `loomux convert` und `loomux fetch`, in diesem Projekt aufgerufen, verweigern mit Exit 1. |
| `graph` | Boolean | `true` | `loomux mcp` bietet kein `graph_*`-Werkzeug an. |

- **Der Wächter läuft immer.** `hook pre-tool-use` liest `[modules]` nicht:
  Die Schreibschranke ist global und schützt die schreibgeschützten Bereiche
  anderer Repositories; kein Projekt kann sie abschalten.
- **Die Brücke liest es beim Start.** `loomux mcp` nimmt das Projekt aus
  `--root`, sonst aus der ersten `.loomux/config.toml` oberhalb des
  Verzeichnisses, in dem der Wirt sie gestartet hat; außerhalb jedes
  Projekts bietet sie jedes Werkzeug an. Der Wirt hält `tools/list` im
  Cache; eine Änderung wirkt darum, wenn die Brücke neu startet.
- **Die Befehle bleiben.** `loomux brain …` und `loomux graph …` auf der
  Kommandozeile sind keine Module; `[modules]` entscheidet, was von selbst
  läuft und was einem Agenten angeboten wird.
- `loomux config set modules.graph false` schreibt den Schlüssel; `true`
  entfernt ihn wieder, weil eine Vorgabe nie geschrieben wird.

---

### `[commit]` (Commit-Nachrichten-Validierung)

Konfiguriert die Prüfregeln für `loomux check commit-msg` und den `.githooks/commit-msg`-Hook.
Fehlt `[commit]` in `.loomux/config.toml`, gelten die Standardwerte: `language = "en"`, `threshold = 2`, `conventional = true`.

```toml
[commit]
language     = "en"       # "en" (Standard) oder "de"
threshold    = 2          # Treffer in einer Zeile, ab denen sie abgelehnt wird (Standard: 2)
conventional = true       # Erzwingt Conventional-Commits-Format für Betreffzeile (Standard: true)

# Eine Zeile, auf die eines dieser Muster passt, wird ganz übersprungen
[[commit.allow]]
regex  = '(Müller|Zürich|Löwis)'
reason = "Eigennamen mit Umlaut: zwei davon in einer Zeile würden sie ablehnen"
```

| Schlüssel | Typ | Standard | Beschreibung |
|---|---|---|---|
| `language` | String | `"en"` | Zielsprache der Commit-Nachricht: `"en"` (Englisch) oder `"de"` (Deutsch). |
| `threshold` | Integer | `2` | Eine Zeile mit so vielen Treffern oder mehr wird abgelehnt. Muss `> 0` sein. |
| `conventional` | Boolean | `true` | Wenn `true`, muss die erste Zeile dem Conventional-Commits-Format `<type>[(<scope>)][!]: <description>` entsprechen. |
| `allow` | Liste von Tabellen | `[]` | Ausnahmeregeln. Jeder Eintrag muss `regex` (gültiges RE2-Muster) und `reason` (nicht-leerer String) enthalten. Eine Zeile, auf die das Muster passt, wird ganz übersprungen, samt ihrer Treffer. |

### `[worktree]` (Worktree-Spiegel)
Nennt git-ignorierte Verzeichnisse des Haupt-Checkouts, die `loomux worktree link` in einem verknüpften Git-Worktree über eine Windows-Junction bereitstellt. Gelesen wird immer die `.loomux/config.toml` des Haupt-Checkouts. Junctions gibt es nur unter Windows; Symlinks auf anderen Systemen gibt es nicht. Der Mechanismus steht unter [Hooks](hooks.md#9-worktree-spiegelung).

```toml
[worktree]
mirror = [
  "node_modules",
  ".cache",
  "vendor",
  "testdata/large-fixtures"
]
```

| Feld | Typ | Beschreibung |
|---|---|---|
| `mirror` | Array von Strings | Pfade relativ zur Projektwurzel, gespiegelt, damit ein Worktree sie nicht neu bauen oder herunterladen muss. Ein Eintrag, der leer oder absolut ist oder das Projekt mit `..` verlässt, macht die Datei kaputt (Exit 1). Keine Tabelle, kein Schlüssel oder eine leere Liste heißt: nichts zu spiegeln. |

---

### `[graph]` — den gibt es nicht

Ein früherer Entwurf dieses Handbuchs spezifizierte einen Abschnitt `[graph]`
mit den Feldern `extensions`, `exclude` und `freshness_check`. Nichts davon
existiert im Code, und nichts davon ist geplant. Die Frage kommt immer wieder,
deshalb steht die Antwort hier, statt neu entdeckt zu werden:

- **Welche Sprachen ein Bau parst, ergibt sich aus den Extraktoren, nicht aus
  einer Liste, die ein Repository erklärt.** `internal/code/extract/golang`
  liest `.go`-Dateien, `internal/code/extract/python` liest `.py`-Dateien und
  `internal/code/extract/gdscript` die `.gd`-, `.tscn`-, `.tres`- und
  `.godot`-Dateien eines Godot-Projekts, weil jeder nur die lesen kann; eine feste Liste in
  `internal/code/extract/all` hält sie, und allein die Endung wählt, welcher
  auf eine Datei angewandt wird. Eine weitere Sprache kommt im Code in diese
  Liste, und kein Konfigurationsschlüssel entscheidet, welcher Extraktor auf
  eine Datei angewandt wird.
- **Einen einzelnen Bau auf einen Teilbaum einzuschränken ist eine Flagge des
  Aufrufs, keine Repository-Einstellung.** `loomux graph build` und `loomux
  graph check` nehmen bereits `--root`; eine künftige Einschränkungs-Flagge
  auf einem Aufruf ist die richtige Form für „heute nur diesen Teilbaum
  indizieren", weil diese Wahl zu dem gehört, der den Befehl ausführt, nicht
  zu dem Baum, der indiziert wird.
- **`freshness_check` hatte nie etwas zu entscheiden.** `internal/code/freshness`
  vergleicht immer zuerst Größe und Änderungszeit und greift erst auf einen
  Inhaltshash zurück, wenn die beiden nicht übereinstimmen — eine feste Regel,
  keine Strategie, die ein Projekt abschalten könnte.
  Da bleibt nichts mehr zu konfigurieren.

Eine `[grep]`-Tabelle mit `max_filesize` (Standard `67108864`) setzt die Grenze
des Suchkorpus für das Projekt: `graph build` und `graph grep` nehmen sie, wenn
kein `--max-filesize`-Flag gesetzt ist, und ein geänderter Wert baut den Index
bei der nächsten Suche neu. `0` heißt unbegrenzt; das Flag gilt für einen
einzelnen Lauf.
Was einen Bau einschränkt oder formt, gehört zum Aufruf, der ihn ausführt,
nicht zur Konfiguration des Repositories, das indiziert wird. Kehrt dieser
Abschnitt zurück, dann weil eine reale Anforderung eine Einstellung auf
Abschnittsebene erzwungen hat — nicht weil das Handbuch einst eine skizziert
hatte.

---

### Die Bereichsdeklaration: `[area]`, `[layout]`, `[wiki]`, `[index]`, `[maintenance]`, `[model]`

Diese Tabellen erklären, zusammen mit `[privacy]` unten, einen
Wissensbereich; das Brain-Modul liest sie. Eine Datei ohne `[area]` erklärt
keinen Bereich. Ein Wert vom falschen Typ ist ein Fehler, der Tabelle und
Schlüssel nennt.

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

| Schlüssel | Typ | Vorgabe | Beschreibung |
|---|---|---|---|
| `area.scope` | String (**Pflichtfeld**) | — | Der Scope, unter dem das Projekt registriert ist, z. B. `project/loomux`. |
| `layout.wiki` | String | — | Wo das Wiki-Bündel liegt, relativ zur Wurzel. |
| `layout.hub` | String | — | Wo die Hub-Seiten liegen. |
| `layout.review` | String | — | Wo Review-Fälle abgelegt werden. |
| `layout.inbox` | String | — | Wo Dateien auf die Umwandlung warten; ein absoluter Pfad wird abgelehnt. |
| `wiki.types` | Array von Strings | — | Seitentypen, die der Bereich über die bekannten hinaus erklärt. |
| `wiki.untouched_days` | Ganzzahl ≥ 1 | `180` | Nach wie vielen Tagen eine Seite als unberührt gilt. |
| `index.include` | Array von Strings | — | Globs der Dateien, die der Index liest. |
| `index.exclude` | Array von Strings | — | Globs, die der Index überspringt. |
| `index.unsearched` | Array von Strings | — | Globs, die registriert, aber nie an qmd gegeben werden. |
| `maintenance.on_merge` | Boolean | `false` | Merges für den Abgleich festhalten. |
| `maintenance.branch` | String | `"main"` | Der Zweig, dessen Merges zählen. |
| `model.enabled` | Boolean | — | `false` schaltet das lokale Modell für diesen Bereich ab. |
| `model.roles` | Tabelle von Booleans | — | Welche von `describe`, `place` und `propose` das Modell hier übernimmt; eine unbekannte Rolle ist ein Fehler. |

`[model]` in einem Bereich kann die maschinenweiten Einstellungen nur
einengen (siehe [unten](#maschinenweite-einstellungen-configtoml-im-zustandsverzeichnis)):
`enabled` schaltet das Modell ab, nie an, und `roles` behält nur die Rollen,
die beide Dateien einschalten.

---

### `[privacy]` (Datenschutz & Geheimnisschutz)
`[privacy]` bestimmt, was die eigenen Kanäle von loomux herausgeben: Suche und Lesen von `loomux brain` und die MCP-Werkzeuge. Die `loomux graph`-Befehle auf der Kommandozeile sind die Ausnahme: Sie kennen keinen Kanal und filtern keinen `never`-Pfad — außer `loomux graph grep --channel cloud`, das diese Deklaration liest; ohne das Flag gibt `graph grep` Zeilen einer solchen Datei aus und `graph ask --source` ihren Text. `[privacy]` hindert einen Agenten nicht, eine Datei mit den eigenen Werkzeugen seines Hosts zu lesen. Ein `never`-Pfad, den das `Read`-Werkzeug des Hosts oder ein `cat` in einer Shell liest, erreicht den Agenten und damit sein Modell: Der Wächter beurteilt, was ein Agent schreibt und ausführt, nicht was er liest, `never` ist keine Regel von ihm, und `Read` gehört nicht zu den Werkzeugen, für die `loomux init` einen Hook einträgt. Soll eine Datei das Modell eines Agenten nicht erreichen, darf sie nicht dort liegen, wo der Agent lesen kann.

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

| Feld | Typ | Beschreibung |
|---|---|---|
| `mode` | String | `"local_only"`, `"manual_cloud"` (Vorgabe) oder `"automatic_cloud"`; jeder andere Wert wird abgelehnt. Ein `local_only`-Bereich existiert auf dem Cloud-Kanal nicht, und Verschachtelung hebt das nicht auf: Ein Pfad in seinem Wiki oder Quellbaum bleibt dort verborgen, auch wenn der Baum eines anderen Bereichs ihn enthält. |
| `never` | Array von Strings | Glob-Muster der Pfade, die keiner der Kanäle von loomux herausgibt, weder lokal noch Cloud. Die `loomux graph`-Befehle kennen keinen Kanal und filtern keinen; `graph grep --channel cloud` liest die Deklaration und verbirgt diese Pfade. |

loomux selbst synchronisiert nichts in eine Cloud und hat keine Telemetrie. Was ein Agent liest, über einen Kanal, mit `loomux graph` oder mit den Werkzeugen seines Hosts, geht an das Modell seines Hosts; `mode` und `never` begrenzen nur, was ein Kanal herausgibt.

---

### `[agent]` (Modelle für die Rollen eines Flows)

Bindet die Rollen, die ein [Flow](flows.md#3-rollen-und-modelle) nennt, an
Modelle. Ein Flow nennt selbst nie ein Modell, ein mitgelieferter Flow lädt
also in jedem Projekt; das Projekt entscheidet, wer jede Rolle beantwortet.
Jeder Befehl von `loomux flow`, der einen Flow lädt, liest die Tabelle
vorher.

```toml
[agent]
default     = "sonnet"     # das Modell jeder Rolle ohne Bindung
mcp_servers = ["loomux"]   # was das Werkzeugprofil mcp nutzen darf

[agent.models.sonnet]
provider = "claude"
model    = "sonnet"

[agent.models.gemini]
provider = "agy"           # ohne model: die Vorgabe der CLI des Anbieters

[agent.roles]
reviewer = "gemini"
writer   = "sonnet"
```

| Schlüssel | Typ | Bedeutung |
|---|---|---|
| `[agent] default` | String | Der Modellname, auf dem jede Rolle ohne Bindung läuft, und ein Agentenknoten ohne Rolle. Muss ein Name unter `[agent.models]` sein. |
| `[agent] mcp_servers` | Array von Strings | Die Server, die ein Knoten mit dem Werkzeugprofil `mcp` nutzen darf, je einer als `mcp__<server>`; jeder Eintrag ein nicht leerer String. Vorgabe `[]`. |
| `[agent] timeout` | String | Wie lange ein CLI-Lauf eines Agentenknotens dauern darf, eine Dauer wie `"30m"`; `"0"` schaltet es ab. Vorgabe `"30m"`. |
| `[agent.models.<name>] provider` | String, **Pflicht** | Wer für diesen Modellnamen antwortet: `claude`, `agy` oder `qoder`. |
| `[agent.models.<name>] model` | String | Das Modell des Anbieters. Fehlt es, wählt die CLI des Anbieters ihre Vorgabe; steht es da, darf es nicht leer sein. |
| `[agent.models.<name>] agent` | String | Der eigene Agent des Anbieters, an seine CLI durchgereicht. Das `agent` eines Knotens geht vor. Wenn gesetzt, nicht leer. |
| `[agent.models.<name>] effort` | String | Die Aufwandsstufe. Das `effort` eines Knotens geht vor. Wenn gesetzt, nicht leer. |
| `[agent.models.<name>] base_url` | String | Nur mit `provider = "claude"`: als `ANTHROPIC_BASE_URL` in der Umgebung des Kindprozesses gesetzt, etwa für Strata. Wenn gesetzt, nicht leer. |
| `[agent.roles] <rolle>` | String | Der Modellname, auf dem die Rolle läuft. Muss ein Name unter `[agent.models]` sein. |

- **Namen** von Modellen und Rollen folgen `[A-Za-z_][A-Za-z0-9_]*`.
- **Jeder Befund auf einmal.** Ein unbekannter Schlüssel unter `[agent]` oder
  `[agent.models.<name>]` wird mit den bekannten abgelehnt, ebenso ein
  Default oder eine Bindung, die kein Modell nennt: `[agent.roles] reviewer
  names "gemini", which is not under [agent.models]; known: none`. Ein Flow
  erfährt also nie erst am ersten bezahlten Knoten, dass eine Rolle nirgends
  läuft. Weitere Befunde: `[agent.models.x] provider "foo" is unknown; known:
  agy, claude, qoder`, `[agent.models.x] base_url only works with provider
  claude` und `[agent] timeout "soon" is not a duration such as "30m", or "0"
  to switch it off`.
- **Die Auflösung** des Modells eines Knotens — Rolle des Knotens, Rolle des
  Flows, Bindung, `[agent] default`, die Vorgabe der claude-CLI — steht in
  [Flows](flows.md#3-rollen-und-modelle); `loomux flow show <flow>` druckt sie
  je Knoten.
- **Mit `loomux config`** heißen die benannten Schlüssel
  `agent.roles.<rolle>`, `agent.models.<name>.provider` und
  `agent.models.<name>.model`; `config list` zeigt eine Zeile je Name, den die
  Datei hält, und `agent.roles.*` (oder `agent.models.*.provider`, `…model`)
  als ungesetzte Zeile, solange sie keinen hält. Das Modell kommt zuerst:
  `loomux config set agent.roles.reviewer gemini` gelingt erst, wenn
  `agent.models.gemini.provider` gesetzt ist, denn der Leser lehnt eine
  Bindung an ein unbekanntes Modell ab (Exit `1`, die Datei bleibt, wie sie
  war). Ein Agent schlägt eine Bindung mit `loomux config set
  agent.roles.reviewer gemini --propose` vor.

**`[agent]` ist nicht `[model]`.** `[model]` ist das lokale Ollama-Modell des
Brains, gesetzt in der maschinenweiten `config.toml` (ein Bereich schaltet es
nur ab oder engt es ein), mit seinen eigenen Rollen `describe`, `place` und
`propose` (siehe
[`loomux config --global`](cli-reference.md#10-konfiguration-loomux-config)).
`[agent]` bindet die Rollen eines Flows an die Modelle der CLI eines
Anbieters.

---

### `[flow]` (Welcher Flow läuft)

```toml
[flow]
default   = "example"      # was `loomux flow run` ohne Namen startet
overrides = ["example"]    # mitgelieferte Flows, die ein Projekt-Flow gleichen Namens verdecken oder überlagern darf
```

| Schlüssel | Typ | Bedeutung |
|---|---|---|
| `default` | String | Der Flow, den `loomux flow run` ohne Namen startet; ein Flow-Name (`[a-z][a-z0-9-]*`). Ohne ihn lehnt `run` ohne Namen ab und nennt die Flows, die es kennt. |
| `overrides` | Array von Strings | Die mitgelieferten Flows, die `.loomux/flows/<name>/` verdecken (mit eigener `flow.toml`) oder überlagern (einzelne Dateien unter `instructions/` und `questions/`) darf; jeder ein Flow-Name, keiner doppelt. Vorgabe `[]`. |

- **Ein unbekannter Schlüssel** wird mit den bekannten abgelehnt.
- **Ob ein Name ein Flow ist,** fragt dieser Leser nicht: Er liest keine
  Flows. Ein `default`, der keinen Flow nennt, lässt `loomux flow list` und
  ein `loomux flow run` ohne Namen scheitern; `list` warnt vor einem Namen in
  `overrides`, den der Katalog nicht ausliefert.
- **Die Freigabe schreibt nur ein Mensch.** Ohne `overrides` wird ein
  Projektordner mit dem Namen eines mitgelieferten Flows mit einer Warnung
  übergangen, und der mitgelieferte Flow fährt; der Wächter verweigert einem
  Agenten jedes Schreiben in den Ordner eines mitgelieferten Flows oder eines
  Namens aus `overrides`, innerhalb der Grenzen, die unter
  [Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use) aufgelistet sind
  (siehe [Flows](flows.md#6-tore-gehören-einem-menschen)). Ein Agent schlägt
  eine Freigabe mit
  `loomux config set flow.overrides example --propose` vor.

---

## 3. Vollständiges kommentiertes Muster (`config.toml`)

```toml
# ==============================================================================
# Loomux Projektkonfiguration: .loomux/config.toml
# ==============================================================================

[project]
name = "loomux"
version = "1.0.0"
agents = ["claude", "antigravity", "cursor"]

# --- Pfad-Schutzregeln (Exit-Code 2 bei Verstoß) -----------------------------
[policy.paths]
rules = [
  { match = [".env*", "*.pem", "*.key", "id_rsa*"], reason = "Secrets dürfen nicht von Agenten bearbeitet werden" },
  { match = [".loomux/config.toml"], reason = "Wächter-Regeln werden vom Menschen verwaltet und sind schreibgeschützt" },
  { match = [".loomux/no-verify"], reason = "Prüfschranken dürfen nicht durch Agenten umgangen werden" },
  { match = ["go.sum", "package-lock.json", "uv.lock"], reason = "Lockfiles werden durch Paketmanager verwaltet, nicht manuell" }
]

# --- Befehlsausführungs-Regeln (Exit-Code 2 bei Verstoß) --------------------
[policy.commands]
rules = [
  { regex = '(^|\s)git\s+push(\s|$)', reason = "Pushen zum Remote erfordert eine menschliche Entscheidung" },
  { regex = '(^|\s)rm\s+-rf\s+/', reason = "Löschung des System-Wurzelverzeichnisses ist verboten" }
]

# --- Wächtermodus: default, oder strict gegen einen, der gezielt umgehen will
# [guard]
# mode = "default"
# graph_hint = true   # erstes grep über Code je Session einmal auf den Code-Graph lenken

# --- Prüfkette: loomux check und post-edit; alles Übrige ist Preset ---------
[verify.go.lint]
commands = ["{loomux} check gofmt cmd internal", "go vet ./..."]

[verify.go.test]
measuring = "go test ./... -count=1 -covermode=set -coverpkg=example.com/project/... -coverprofile={coverprofile}"

[verify.go.coverage]
measure = "go test ./... -count=1 -covermode=set -coverpkg=example.com/project/... -coverprofile={coverprofile}"

# --- Module: ein fehlender Schlüssel ist an; der Wächter läuft immer ---------
[modules]
graph = false

# --- Worktree-Isolierungsspiegel ---------------------------------------------
[worktree]
mirror = [
  "node_modules",
  ".cache",
  "bin"
]

# --- Datenschutz-Schranken ---------------------------------------------------
[privacy]
mode = "manual_cloud"
never = [".env*", "*.key", "credentials.json"]

# --- Flows: die Modelle ihrer Rollen und welcher Flow läuft -----------------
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

## 4. Wo was liegt

| | Ort |
|---|---|
| Zustandsverzeichnis | unter Windows `%LOCALAPPDATA%\loomux`, sonst `~\AppData\Local\loomux`; auf anderen Systemen `$XDG_STATE_HOME/loomux`, sonst `~/.local/state/loomux` |
| Bereichsregistry (Einträge `[[area]]`: `scope` und `path` Pflicht, `wiki` optional, dazu die Wahrheitswerte `readonly`, `signpost`, `shared`, `workspace`, `llm_config`; siehe [Ersteinrichtung](getting-started.md#5-einen-bereich-von-hand-einrichten)) | `<Zustandsverzeichnis>\registry.toml` |
| Maschinenweite Einstellungen (lokales Modell) | `<Zustandsverzeichnis>\config.toml` |
| Einzelne Dateien, die die Schreibschranke offen hält | `<Zustandsverzeichnis>\open.toml` |
| Manifest eines beschreibbaren Bereichs | `<Bereichspfad>\.loomux\config.toml` |
| Manifest eines lesenden Bereichs, wie die Schreibschranke es liest | `<Zustandsverzeichnis>\areas\<scope>\.loomux\config.toml` |
| Artefakte eines lesenden Bereichs (`index.md`, `graph.json`, `_identities.tsv`) und sein Manifest, wie `loomux brain` sie liest | `<Zustandsverzeichnis>\areas\<scope>\` |
| Artefakte eines beschreibbaren Bereichs | sein `path` |
| Stempel des letzten Reconcile | `<Zustandsverzeichnis>\maintenance\last-run.txt` |
| Die scharfen Lanes (versioniert; vom pre-commit-Tor und von `loomux gate` geschrieben) | `<projekt>\.loomux\armed.toml` |
| Sitzungszustand der Hooks (`base`, `blocks`, `green`, `seen`) | `<projekt>\.loomux\state\hooks\<session_id>.json` |
| Schnappschüsse und Befunde der Subagenten | `<projekt>\.loomux\state\hooks\<session_id>\agents\<agent_id>.json` |
| Der Marker, der das Stop-Tor abschaltet | `<projekt>\.loomux\no-verify` |
| Eigene Flows und Overlays eines Projekts | `<projekt>\.loomux\flows\<name>\` |
| Flow-Läufe: Journal und Marke | `<projekt>\.loomux\state\runs\<id>.jsonl`, `<id>.flow` |
| Graph einer Area (`wiring.json`) | `<projekt>\.loomux\state\graph\wiring.json` |
| Frischeakte und Ask-Beiakte eines Graphen | `<projekt>\.loomux\state\graph\cache\fingerprint.json`, `ask-index.json` |
| Suchkorpus-Record von `graph grep` | `<projekt>\.loomux\state\graph\cache\corpus.json` |
| Binäre Spiegel der beiden Records, nur gelesen, solange Größe und mtime des JSON noch passen | `<projekt>\.loomux\state\graph\cache\corpus.json.bin`, `fingerprint.json.bin` |
| Trigramm-Index von `graph grep` | `<projekt>\.loomux\state\graph\cache\trigram.idx` |
| Symbol-Spans von `graph grep` je Datei, an den Korpus-Digest gebunden | `<projekt>\.loomux\state\graph\cache\grepspans.idx` |

`LOOMUX_STATE_DIR` überschreibt das Zustandsverzeichnis; einen
Kommandozeilenschalter dafür gibt es nicht.

### Maschinenweite Einstellungen: `config.toml` im Zustandsverzeichnis

`<Zustandsverzeichnis>\config.toml` hält die Einstellungen des lokalen Modells
für alle Projekte der Maschine. Die Datei schreibt ein Mensch.

```toml
[model]
enabled = true
roles = { describe = true, place = true, propose = false }
```

| Schlüssel | Typ | Vorgabe | Beschreibung |
|---|---|---|---|
| `model.enabled` | Boolean | `false` | Ob das lokale Modell überhaupt gefragt wird; ein Bereich kann es nur abschalten. |
| `model.endpoint` | String | `"http://127.0.0.1:11434"` | Wo Ollama lauscht; die Adresse muss auf dem Loopback bleiben. |
| `model.name` | String | `"hf.co/unsloth/gemma-4-E4B-it-qat-GGUF:UD-Q4_K_XL"` | Das Ollama-Modell, das gefragt wird. |
| `model.roles` | Tabelle von Booleans | `{ describe = true, place = true, propose = true }` | Welche Rollen das Modell übernimmt; ist die Tabelle gesetzt, ist eine nicht genannte Rolle aus. |
| `model.temperature` | Gleitkommazahl | `0.0` | Die Sampling-Temperatur, zwischen 0 und 2. |

Der Endpunkt muss auf dem Loopback bleiben (`127.0.0.1`, `localhost`, `::1`);
kein Proxy wird aus der Umgebung genommen, keiner Umleitung gefolgt.

Das `[model]` eines Bereichs darf `enabled` und `roles` nur einengen.

#### Regeln für jedes Projekt: `[policy]`

Dieselbe Datei nimmt die beiden Regellisten von `[policy.paths]` und
`[policy.commands]` eines Projekts auf, in derselben Form:

```toml
[[policy.paths.rules]]
match  = ["secrets/**"]
reason = "Secrets are written by a human"

[[policy.commands.rules]]
regex  = '(^|\s)pip\s+install'
reason = "uv, never pip"
```

Sie gelten zusätzlich zu den eingebauten Regeln und denen des Projekts, in
jedem Projekt der Maschine, und kein Projekt hebt eine auf: der Wächter liest
erst die globalen Regeln, dann die des Projekts. Sie binden dort, wo der Hook
läuft, also in einem Projekt, das `loomux init` durchlaufen hat, und für einen
Agenten eines Hosts, der ihn aufruft; eine Shell außerhalb davon wird nicht
gehalten. Sie sperren das Schreiben, nicht das Lesen. Die Prüfungen sind die der
Projektregeln: ein fehlerhafter Glob, ein fehlender `reason` oder ein Regex, der
nicht kompiliert, ist ein Fehler, der diese Datei nennt, und der Wächter
verweigert jeden Werkzeugaufruf, bis er behoben ist (eine Graph-Suche läuft
weiter). Eine `[guard]`-Tabelle ist Sache des Projekts und hier ein Fehler. Wie
jede Regelliste werden diese von Hand oder im Regelformular der
Weboberfläche bearbeitet, und die Datei schreibt ein Mensch.

`<scope>` ist der Scope, zu einem Verzeichnisnamen geplättet: jede Folge von
Zeichen außer `A-Z a-z 0-9 _ . -` wird zu einem `-`, und Striche an beiden Enden
fallen weg; aus `project/loomux` wird `project-loomux`.

**Das Wissen liegt an keinem dieser Orte.** Es liegt dort, wohin `path` und
`wiki` eines Bereichs zeigen — in einem Repo oder in einem gewöhnlichen
Obsidian-Vault unter Git. loomux hält keine Kopie davon.

---

## 5. Die Schreibschranke und das Memory der Agenten

Die Schreibschranke (`loomux hook pre-tool-use`) lässt Werkzeuge schreiben, wo
die Registry einen Bereich erklärt: in seinem Wiki, wenn er nicht
schreibgeschützt ist, und in seinem `path`, wenn er `workspace = true` hat. Sie
entscheidet nur über die schreibenden Werkzeuge des Hosts, wobei eine
Shell-Zeile oder das Dateiwerkzeug eines MCP-Servers nicht gegen sie geprüft
wird, und innerhalb der Grenzen, die unter
[Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use) aufgelistet sind. Ein
Workspace (`workspace = true`) ohne `wiki` öffnet nur `path`; `loomux init --brain=none` registriert
ein Projekt so. Der Index überspringt einen solchen Bereich, solange das
Projekt kein `[area]` erklärt; mit einer Erklärung wird jedes `**/*.md` unter
`path` seine Sammlung. Ohne `[area]` lassen die Brain-Leser (`brain status`,
`catalog`, `search`, `read`, `neighbors` und ihre MCP-Werkzeuge) einen solchen
Workspace still aus, als wäre er nicht registriert. Ein verknüpfter Git-Worktree eines Bereichs
mit `workspace = true` gehört dazu und braucht keinen eigenen Eintrag: Er ist
dasselbe Repo ein zweites Mal ausgecheckt, und die Schranke erkennt ihn an Gits
eigenen Worktree-Dateien. Darüber hinaus ist immer an drei Orten offen —
für jeden Nutzer, ohne Eintrag in der Registry:

| Wo | offen ist, unterhalb von |
|---|---|
| Memory von Claude Code | `$CLAUDE_CONFIG_DIR/projects/<projekt>/memory/`, sonst `~/.claude/projects/<projekt>/memory/` |
| Scratchpad einer Claude-Code-Sitzung | `<temp>/claude/<projekt>/<sitzung>/scratchpad/`, unter Linux auch `<temp>/claude-<uid>/<projekt>/<sitzung>/scratchpad/` des Nutzers, der den Wächter ausführt, nie der Ordner eines anderen Nutzers; ein Basisordner, der ein Link ist oder einem anderen Nutzer gehört, zählt nicht (das Temp-Verzeichnis ist für alle beschreibbar) |
| Memory von Antigravity | `~/.gemini/{antigravity,antigravity-cli,antigravity-ide}/knowledge/` und `…/brain/<gesprächs-id>/` |

- Ein Aufruf, der nur dorthin schreibt, geht auch durch, wenn die Registry
  nicht lesbar ist.
- `.loomux/config.toml` bleibt auch dort gesperrt; über das Manifest wird vor
  allem anderen entschieden.
- Jeder Pfad wird vor dem Vergleich aufgelöst; ein symbolischer Link oder eine
  Junction aus dem Memory in einen gesperrten Baum wird also am Ziel beurteilt. In einem Aufruf, der auch
  anderswohin schreibt, bleibt ein Memory-Ziel in einer Verbotszone gesperrt.
- Den Rest von `~/.claude` und `~/.gemini` öffnet die Ausnahme nicht,
  `antigravity-backup` eingeschlossen: `settings.json`, Hooks und Plugins
  steuern den Agenten selbst, und wer sie umschreibt, schaltet seine eigenen
  Schranken ab.
- Claude Code lädt `MEMORY.md` in spätere Sitzungen desselben Projekts — was
  ein Agent dort schreibt, wirkt also wie eine Anweisung an künftige Sitzungen;
  ob Antigravity `knowledge/` ebenso lädt, ist nicht gemessen. Das ist mit der
  Entscheidung vom 2026-09-13 bewusst in Kauf genommen.

### Einzelne Dateien: `open.toml`

Eine Datei, die die eigenen Konventionen eines Nutzers außerhalb jedes Baums
ablegen — etwa `~/.claude/AGENT_LEARNINGS.md`, die eine globale `CLAUDE.md` von
den Agenten pflegen lässt —, wird in `<Zustandsverzeichnis>\open.toml` geöffnet.
Die Datei schreibt ein Mensch:

```toml
files = ["C:/Users/ich/.claude/AGENT_LEARNINGS.md"]
```

- Jede genannte Datei ist zu denselben Bedingungen offen wie das Memory oben:
  auch dann, wenn die Registry nicht lesbar ist, und nie für das Manifest.
- Es öffnen nur einzelne Dateien. Ein Eintrag muss ein absoluter Pfad sein,
  darf kein Verzeichnis nennen und nicht im Zustandsverzeichnis liegen, wo
  `registry.toml` und `open.toml` die Grenzen der Schranke selbst halten. Globs
  gibt es nicht.
- `files` ist der einzige Schlüssel. Die Datei gilt ganz oder gar nicht: Ein
  Eintrag, den die Schranke nicht verwenden kann, ein unbekannter Schlüssel
  oder ungültiges TOML, und nichts darin öffnet. Jede Ablehnung endet dann mit
  `open.toml is ignored:` und dem Grund.
- Eine eigene Datei statt einer Tabelle in `registry.toml`, weil
  `loomux area add` die Registry aus ihren `[[area]]`-Einträgen neu schreibt
  und die Tabelle dabei verlöre.
- Die Schranke verweigert den Dateiwerkzeugen des Hosts das Schreiben, innerhalb
  der Grenzen, die unter
  [Hooks](hooks.md#7-der-entscheidungsweg-von-pre-tool-use) aufgelistet sind:
  Das Zustandsverzeichnis liegt außerhalb jedes Baums, den die Schranke öffnet,
  es sei denn, ein registrierter Baum umschließt es. Die Schranke entscheidet
  nur über schreibende Werkzeuge, eine Shell-Zeile oder das Dateiwerkzeug eines
  MCP-Servers wird also nicht gegen sie geprüft.
- Was ein Agent in eine solche Datei schreibt, wirkt überall, wo sie geladen
  wird, wie eine Anweisung; bei `AGENT_LEARNINGS.md` hinter einer globalen
  `CLAUDE.md` ist das jede Sitzung in jedem Projekt. Die Liste entscheidet der
  Nutzer.

Eine Ablehnung mit `lies outside every writable tree` nennt, wo geschrieben
werden darf: die erlaubten Bäume, danach das Scratchpad der Sitzung, die
Dateien, die `open.toml` öffnet, und die Memory-Bäume, sofern sie sich
benennen lassen. Gibt es gar keine Registry, sagt die Ablehnung, dass sie sie
nicht lesen kann, und endet mit `register this checkout with "loomux area add"`.

← [Ersteinrichtung](getting-started.md) · [Übersicht](README.md)
