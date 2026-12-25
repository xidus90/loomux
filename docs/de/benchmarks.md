# Benchmarks

Chronologische Leistungsmessungen für loomux, kalt und warm.

Einträge vor dem 2026-09-26 tragen die Befehlsnamen ihres Tages: `dev bench-hooks` heißt jetzt `dev bench hooks`, `dev bench` jetzt `dev bench repos`.

## 2026-09-14 16:05 — Basismessung (Vorläufer-Programme)

Gemessen unter Windows x86_64, warm Median über 5 Läufe. Grundlage für die Zielwerte der Loomux-Fusion.

| Fall | Vorläufer-Laufzeit | Zeit | Loomux-Zielwert |
|---|---|---:|---|
| `ulguard --root` (PreToolUse, Edit) | Go (`ulguard.exe` 6,0 MB) | 33 ms | < 35 ms |
| `brain guard` | Go (`brain.exe` 13,7 MB) | 72 ms | vereint in `hook pre-tool-use` |
| Beide Wächter parallel (wie Edit sie sieht) | Go + Go | 73 ms | < 35 ms (vereint im Prozess) |
| Beide Wächter sequenziell (CPU-Zeit) | Go + Go | 114 ms | < 35 ms |
| Go-Startboden (`brain version`, `ulinit --version`) | Go (`ulinit.exe` 8,5 MB) | 32–34 ms | ~32 ms |
| `ulguard hook session-start` | Go | 67 ms | < 100 ms (Stufe 2) |
| `ultraloom hook subagent-start` | Python (mit/ohne `uv run`) | 706–730 ms | < 100 ms (Go-Port) |
| `brain-mcp --help` | Python | 898 ms | < 35 ms (Go-Port) |
| `brain-mcp status` / `brain status` | Python / Go | 3.113 ms / 36 ms | < 35 ms |
| `brain-mcp search` / `brain search` | Python / Go | 7.773 ms / 242 ms | < 50 ms |

### Wichtigste Befunde
1. Die Binärgröße bestimmt die Startzeit nicht: `brain.exe` (13,7 MB) startet in 32 ms, `ulinit.exe` (8,5 MB) in 34 ms, `ulguard.exe` (6,0 MB) in 33 ms.
2. Der Startboden wird ausschließlich durch Paket-`init()`-Funktionen und das Parsen eingebetteter Daten bestimmt, nicht durch die Dateigröße.
3. Python-Hooks und CLI-Brücken verursachten 700–3.000 ms Verzögerung, die durch das reine Go-Binary vollständig entfallen.

## 2026-09-15 01:20 — Der vereinte Wächter gegen die beiden, die er ersetzt

Repo `loomux`, Worktree `C:/Users/me/Documents/#GIT/loomux-sdd-1a`, Zweig
`sdd-1a`, Commit `8ebdc93` plus dem uncommitteten Baum von Task 15 — dieser Task
fügt das Messwerkzeug und diesen Eintrag hinzu, er ändert den Hook-Pfad nicht.

**Ziel.** Zeigen, was `loomux hook pre-tool-use` gegen den Zielwert von 72 ms
kostet (dem Paritätswert beider alter Wächter, wie ein Edit sie traf), und
zerlegen, wofür Startboden und Schreibschranke ihre Zeit ausgeben.

**Methode.** `loomux dev bench-hooks testdata/bench/1a-hooks.json -n 20`: je Fall
ein kalter Lauf, dann 20 warme; die Tabelle nennt kalt, warmen Median, warmes
Minimum, warmes Maximum und die Exit-Codes. Nutzlast: ein `Edit` auf die
`README.md` dieses Worktrees (`testdata/bench/edit-readme.json`). Gelaufen mit
`LOOMUX_STATE_DIR=$TEMP/loomux-bench-state`, darin eine `registry.toml` mit einem
`[[area]]` für diesen Worktree (`workspace = true`); eine `.loomux/config.toml`
gibt es hier nicht (eine fehlende Datei ist eine leere Policy), die echte
Pilot-Konfiguration aus Task 16 kostet also ein TOML-Parse mehr als diese
Messung. Gemessene Binaries: `bin/loomux.exe`, aus diesem Baum mit Go 1.27
gebaut, und die Vorgänger
`C:/Users/me/AppData/Local/Temp/loomux-old/{ulguard,brain}.exe`, gebaut aus
den Tag-Worktrees `loomux-1a-source` von `ultraloom` und `ultra-brain` — die
getaggten Stände, nicht das, was auf dem PATH liegt.

| Fall | kalt (1. Lauf) | warmer Median | warmes Min | warmes Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| loomux hook pre-tool-use (Edit auf README.md) | 30,4 ms | 24,5 ms | 23,5 ms | 27,5 ms | [0] |
| ulguard --root (alter Policy-Wächter) | 26,1 ms | 23,7 ms | 23,4 ms | 24,5 ms | [0] |
| brain guard (alte Schreibschranke) | 29,0 ms | 27,3 ms | 26,5 ms | 34,5 ms | [2] |
| beide alten Wächter parallel (wie ein Edit sie trifft) | 37,5 ms | 30,5 ms | 29,5 ms | 32,8 ms | [0 2] |
| beide alten Wächter nacheinander (CPU-Zeit) | 52,6 ms | 51,1 ms | 50,1 ms | 57,1 ms | [0 2] |
| loomux hook session-start | 26,7 ms | 25,0 ms | 24,0 ms | 30,5 ms | [0] |
| loomux version (Startboden) | 28,1 ms | 23,6 ms | 23,0 ms | 24,9 ms | [0] |

### Lesart

1. **Der Zielwert hält mit Abstand.** `hook pre-tool-use` liegt warm bei 24,5 ms
   gegen einen Zielwert von 72 ms und 0,9 ms über seinem eigenen Startboden
   (23,6 ms): der vereinte Wächter entscheidet in unter einer Millisekunde,
   alles andere ist Prozessstart.
2. **Der Vergleich ist nicht der Vergleich vom 2026-09-14, und die Exit-Codes
   sagen warum.** `brain guard` endet hier mit 2, weil dieses Repo nicht in der
   alten Registry steht; es verweigert nach dem Lesen der Registry und tut damit
   weniger als am 2026-09-14, wo dasselbe Binary 72 ms brauchte. Auf einer
   registrierten Area gemessen (`ultra-brain/docs/wiki/index.md`, Exit 0)
   braucht dasselbe getaggte `brain.exe` heute 26,7 ms warm gegen seinen eigenen
   Boden von 24,3 ms (`brain version`). Die 72 / 33 / 73 / 114 ms der Grundlinie
   wurden über 5 Läufe auf einer kälteren Maschine gemessen; gegen die Zahlen
   hier entfällt durch die Fusion weiterhin ein ganzer Prozess: 51,1 ms
   nacheinander und 30,5 ms parallel für zwei Binaries gegen 24,5 ms für eines.
3. **Startzeit: keine `init`-Zeile aus loomux-Code liegt über 1 ms.**
   `GODEBUG=inittrace=1 bin/loomux.exe version` nennt genau zwei Zeilen über der
   Schwelle, und keine davon ist unsere: `github.com/BurntSushi/toml/internal`
   mit 18–22 ms clock (1.673 Allokationen — das Paket löst beim Start die lokale
   Zeitzone auf) und `net` mit 0,5–1,0 ms. Die größte loomux-Zeile ist
   `github.com/xidus90/loomux/internal/config` mit 0,49 ms. Die Startzeit-Regel
   der Spec hält damit. Dagegen gemessen: ein leeres Go-`main` startet auf
   dieser Maschine in 4,5 ms warm; von den ~23,6 ms Boden sind also rund
   4,5 ms Prozessstart und die restlichen ~19 ms das `init` dieser einen
   Abhängigkeit — sie löst die lokale Zeitzone auf (`time.Now().Zone()` in
   `internal/tz.go`) und lädt dafür die Zeitzonendaten des Betriebssystems.
   Dieselben 21 ms stehen im alten `brain.exe`.
4. **Die Schranke selbst, zerlegt.** `LOOMUX_BENCH_REGISTRY=<Kopie>
   LOOMUX_BENCH_TARGET=<Datei in einer registrierten Area> go test
   ./internal/brain/guard/ -run '^$' -bench
   BenchmarkDecideAgainstTheRealRegistry -benchtime 50x -cpuprofile …`
   gegen eine Kopie des echten Zustandsverzeichnisses
   (`%LOCALAPPDATA%\brain`, 10 Areas) misst **916.728 ns/op** für ein `Decide`.
   Das Profil (`go tool pprof -top`) legt alles davon in die Windows-Pfad­auf­lösung:
   `guard.writableRoots` → `finalPath` 66,7 % (ein `CreateFile` plus
   `GetFinalPathNameByHandle` je registrierter Wurzel), das `resolvePath` des
   Ziels selbst 33,3 %, und `runtime.cgocall` trägt 100 % der flachen Samples —
   die TOML-Lesevorgänge von Registry und Manifesten erreichen kein einziges
   Sample. Der vor der Messung notierte Verdacht, ein
   `git rev-parse --git-common-dir` je Ziel in `askGit`, **trat nicht auf**:
   `sameRepository` erreicht ihn nur für ein Ziel unter einem Verzeichnis, das
   ein Manifest und ein eigenes `.git` trägt und nicht die registrierte Wurzel
   selbst ist — was diese Nutzlast nie ist.

Ein Zielwert für Stufe 2 wird hier über die drei benannten Posten hinaus nicht
gesetzt; der Hebel, auf den sie zeigen, ist die Auflösung je Wurzel in
`writableRoots`.

## 2026-09-15 12:00 — Der Exec-Hook gegen einen Function Hook (Claude Mods)

Repo `loomux`, Haupt-Worktree, Commit `311d5b2`, sauberer Baum — diese Messung
ändert keinen Code im Repository; der Probe-Mod, die Probe-Binaries und der
Ersatz-Daemon liegen in einem Scratch-Verzeichnis.

**Ziel.** Entscheiden, ob die in
[anthropics/claude-code#91870](https://github.com/anthropics/claude-code/issues/91870)
vorgeschlagenen Function Hooks („Claude Mods") einen Adapter wert sind. Sie
laufen im Prozess von Claude Code selbst und zahlen deshalb keinen Prozessstart.
Die Frage ist nicht, ob das schneller ist — das ist es bauartbedingt —, sondern
wie viel der heutigen 28 ms der Spawn ist, den wir entfernen würden, was der
Adapter zu einem langlebigen `loomux` stattdessen kostet, und ob dieser Spawn
nicht in Go billig zu machen ist.

**Was das Merkmal ist, am Binary und an den veröffentlichten Deklarationen
nachgerechnet, nicht am Issue.** Claude Code 2.1.272 trägt es hinter
`CLAUDE_CODE_ENABLE_FUNCTION_HOOKS=1` (Rollout-Flag
`tengu_plugin_hooks_modules`). Ein Mod ist ein gewöhnliches Plugin, dessen
`hooks/hooks.json` ein Modul mit `register(on)` nennt; Hooks sind `($, e, next)`
und verschachteln in Registrierungsreihenfolge. Zwei Tatsachen prägen jeden
Adapter, beide aus `anthropics/claude-code:mods/types/claude-code.d.ts`:

- `tool.check` ist genau der Sitz der Schreibschranke: es nimmt `{ tool, input,
  tool_use_id }` und gibt `{ decision: 'allow' | 'ask' | 'deny', reason?,
  rule? }` zurück — dasselbe Urteil, das `hook pre-tool-use` heute schreibt,
  plus `ask`, das der Exec-Hook nicht ausdrücken kann.
- Ein Hook erreicht einen langlebigen Prozess auf zwei Wegen: `$.http.fetch`
  (ein Loopback-Server, den wir betreiben würden) oder `$.mcp.call(server, tool,
  args)` (ein stdio-MCP-Server, den Claude Code startet und besitzt, ohne Port).
  `$.process.run` ist wieder ein Spawn. Gemessen ist unten nur `$.http.fetch`.

**Methode.** Drei Messungen, je ein Glied der Kette.

1. Spawn, wie der Hook ihn heute zahlt, und woraus er besteht:
   `loomux dev bench-hooks -n 20` in einem Durchgang über fünf Fälle — der Hook,
   der Startboden, ein leeres Go-`main`, ein `main`, dessen einziger Import
   `github.com/BurntSushi/toml` v1.6.0 ist, und ein `main`, dessen einzige
   Anweisung `time.Now().Zone()` ist. Alle fünf mit Go 1.27 gebaut, der Hook im
   Haupt-Worktree mit der Pilot-`.loomux/config.toml` an Ort und Stelle und ohne
   `LOOMUX_STATE_DIR`-Überschreibung, Nutzlast ein `Edit` auf die `README.md`
   dieses Repos. Je Fall ein kalter Lauf, dann 20 warme.
2. Dispatch durch die Faltung, in situ: ein Probe-Mod (`register` hängt sich an
   `tool.check`, fragt über `$.http.fetch` und fällt mit `next(e)` durch), unter
   `claude plugin test` gelaufen, 500 Dispatches von `$.tool.check`, der Fetch
   aus dem Speicher beantwortet von einem Hook, den der Test darunter setzt. Der
   Test zählt die Fetches und fordert 501, damit ein still übersprungener Hook
   nicht als schneller durchgeht — der erste Anlauf dieser Messung tat genau
   das, und der Testkasten meldete `no implementation for http.fetch` erst, als
   die Zahl eingefordert wurde.
3. Transport: 200 POSTs von einem Client an einen Go-`net/http`-Server auf
   `127.0.0.1:47613`, der das Urteil so beantwortet wie die Schranke. Gemessen
   von Node 24.14.1 außerhalb von Claude Code, weil der eigene Transportweg
   eines Hooks im Testkasten nicht messbar war (darunter liegt kein echtes
   `http.fetch`). Zwei ungemessene Faktoren liegen zwischen dieser Zahl und der
   echten: Claude Code läuft auf Bun, und `$.http.fetch` geht durch das Noun der
   Engine, nicht durch nacktes `fetch`.

| Fall | kalt (1. Lauf) | warmer Median | warmes Min | warmes Max |
|---|---:|---:|---:|---:|
| `loomux hook pre-tool-use` (Edit auf README.md) | 36,1 ms | 28,0 ms | 27,1 ms | 30,0 ms |
| `loomux version` (Startboden) | 27,5 ms | 27,5 ms | 26,0 ms | 30,0 ms |
| leeres Go-`main` (Spawn-Boden) | 10,6 ms | 8,0 ms | 7,7 ms | 10,0 ms |
| Go-`main`, das nur `BurntSushi/toml` importiert | 93,0 ms | 27,5 ms | 26,0 ms | 32,5 ms |
| Go-`main`, das nur die lokale Zeitzone auflöst | 78,1 ms | 26,7 ms | 25,6 ms | 29,4 ms |
| Mod-`tool.check` durch die Faltung, Fetch aus dem Speicher | — | 0,26 ms | 0,20 ms | 2,14 ms |
| Loopback-Umlauf zu einem Go-Daemon (Node-Client) | 22,4 ms | 0,34 ms | 0,22 ms | 1,53 ms |

Die letzten beiden Zeilen stammen aus Messung 2 und 3 und gehören nicht zum
`bench-hooks`-Durchgang; die ersten fünf sind ein Durchgang, ein Maschinenstand.

### Lesart

1. **Der Function Hook samt Adapter liegt in der Größenordnung 0,6 ms gegen
   28,0 ms.** Das ist die Summe zweier getrennt gemessener Hälften — Dispatch
   0,26 ms in situ, Transport 0,34 ms außerhalb —, also eine Schätzung, keine
   Messung eines Pfades. Je bewachtem Tool-Aufruf sind das ~27 ms. Bevor man das
   dem Mod gutschreibt, Punkt 2 lesen.
2. **19 dieser 28 ms sind Go beim Auflösen der lokalen Zeitzone, und dafür
   braucht es keinen Mod.** Ein `main`, dessen einzige Anweisung
   `time.Now().Zone()` ist, kostet **26,7 ms** gegen **8,0 ms** für ein leeres:
   18,7 ms, auf dem Windows-Weg, der die Zone aus der Registry liest. Der Import
   von `BurntSushi/toml` kostet dieselben 27,5 ms und nichts darüber hinaus, und
   `GODEBUG=inittrace=1 bin/loomux.exe version` nennt
   `github.com/BurntSushi/toml/internal` mit 22 ms Uhrzeit und 1.673 Allocs —
   dieses Paket löst die Zone in seinem `init` auf. **Der Hebel heißt also nicht
   „den TOML-Parser austauschen", sondern „keine lokale Zeit auf dem Hook-Pfad".**
   Jedes Paket und jede Logzeile, die einen lokalen Zeitstempel formatiert, holt
   dieselben 19 ms zurück, einmal je Prozess. Ein Exec-Hook, der die lokale Zone
   nie anfasst, läge bei etwa 9 ms — ~19 der ~27 ms Abstand, in Go geschlossen,
   ohne eine Zeile TypeScript und ohne den portablen Pfad aufzugeben. Nur die
   verbleibenden ~8 ms Windows-Prozessstart brauchen einen In-Process-Hook.
3. **Die Entscheidung selbst liegt weiterhin unter dem Rauschen des Bodens.**
   `hook pre-tool-use` mit 28,0 ms gegen `version` mit 27,5 ms sind 0,5 ms
   auseinander, bei warmen Spannen, die einander fast vollständig überdecken
   (27,1–30,0 gegen 26,0–30,0); in einem zweiten Durchgang lag der Hook
   *unter* dem Boden. Die 24,5 ms vom 2026-09-15 01:20 sind dagegen kein
   Rückschritt: jener Lauf war ein anderer Worktree ohne `.loomux/config.toml`
   (ein TOML-Parse weniger) auf einer ruhigeren Maschine, und `version` wanderte
   mit (23,6 → 27,5 ms). Der Boden ist die ganze Geschichte, in beiden Läufen.
4. **Kalt ist ein Daemon am schlechtesten, und das einmalig.** Der erste
   Loopback-Aufruf kostet 22,4 ms — Client-Aufwärmen und Verbindung. Eine
   Sitzung zahlt ihn einmal; der Exec-Hook zahlt seinen Kaltpreis beim ersten
   Edit und ~28 ms bei jedem weiteren.
5. **Was der Mod kauft, das keine Millisekunden sind.** `ask` als Urteil, eine
   Begründung im Transkript statt einer zurückgegebenen Fehlerzeichenkette, und
   `ui.*`, um den Zustand der Schranke zu zeigen. Dagegen: es gilt nur für
   Claude Code (das Tor `.githooks/pre-commit` und jeder andere Host brauchen
   weiter den Exec-Pfad), die API darf sich zwischen Releases ohne Ankündigung
   ändern, und eine zweite Sprache zieht in einen Baum ein, dessen Entwurf ein
   Go-Binary ist.

**Der Hebel, auf den das zeigt, ist Punkt 2, nicht der Mod.** Die lokale
Zeitzone vom Startpfad fernzuhalten ist eine Go-Änderung in diesem Repository,
messbar mit dem Werkzeug, das schon hier liegt, und sie ist mehr wert als der
Adapter, den sie unattraktiver machen würde.

## 2026-09-15 15:39 — Die Schreibschranke im verknüpften Worktree

Repository `loomux`, Worktree `C:/Users/me/Documents/#GIT/loomux-sdd-1b1`, Branch
`barrier-worktrees`, Commit `d8bfad2`.

**Ziel.** Zeigen, was das Öffnen verknüpfter Worktrees kostet: ein Write in einem
Worktree ohne eigenen Registry-Eintrag, vor der Änderung (verweigert) und danach
(erlaubt), und ein Write im Hauptcheckout vorher und nachher, den die Änderung
unberührt lassen muss.

**Methode.** `loomux dev bench-hooks testdata/bench/barrier-worktrees.json -n 20`:
je Fall ein kalter Lauf, dann 20 warme. `LOOMUX_STATE_DIR` zeigt auf eine Kopie der
Registry, die nur den Hauptcheckout registriert (`workspace = true`). Binaries:
`before.exe` gebaut aus `b55ae6d`, `after.exe` gebaut aus dem Commit oben, beide
mit Go `go1.27.0 windows/amd64`.

| Fall | kalt (1. Lauf) | warmer Median | warmes Min | warmes Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| before: Write in linked worktree, no registry entry | 180,4 ms | 66,8 ms | 62,0 ms | 84,6 ms | [2] |
| after: Write in linked worktree, no registry entry | 177,3 ms | 65,3 ms | 62,4 ms | 69,8 ms | [0] |
| before: Edit on README.md in main checkout | 33,2 ms | 31,9 ms | 29,0 ms | 40,4 ms | [0] |
| after: Edit on README.md in main checkout | 34,0 ms | 31,0 ms | 27,1 ms | 32,5 ms | [0] |

### Lesart

1. **Worktree: das Öffnen kostet nichts Messbares.** Nachher gegen vorher sind
   warm 65,3 ms gegen 66,8 ms (1,5 ms weniger) und kalt 177,3 ms gegen 180,4 ms
   (3,1 ms weniger). Die warme Spanne nachher (62,4–69,8) liegt innerhalb der
   Spanne vorher (62,0–84,6). Die beiden Läufe tun verschiedene Arbeit: vorher
   geht die Ablehnung den ganzen Weg bis zur Meldung und sucht dabei das
   Review-Zentrum; nachher versucht die Schranke je Elternverzeichnis einen
   `.git`-Lesezugriff und liest die drei Zeigerdateien (`.git`, `gitdir`,
   `commondir`) nur an der Worktree-Wurzel.
2. **Hauptcheckout: unberührt, wie er sein muss.** Nachher gegen vorher sind warm
   31,0 ms gegen 31,9 ms (0,9 ms weniger) und kalt 34,0 ms gegen 33,2 ms (0,8 ms
   mehr), bei warmen Spannen, die einander überlappen (27,1–32,5 gegen 29,0–40,4).
   Dieser Unterschied ist Rauschen: `Decide` kehrt vor der Worktree-Suche zurück,
   weil das Ziel in einem registrierten Baum liegt.
3. **Gegen den Zielwert von 72 ms, und was die Abstände zwischen den Zeilen
   bedeuten.** Warm bleiben beide Writes unter dem Zielwert: der Worktree-Write mit
   65,3 ms (6,7 ms darunter), der Write im Hauptcheckout mit 31,0 ms (41,0 ms
   darunter). Die Kaltwerte der beiden Gruppen sind nicht vergleichbar. Die
   Worktree-Fälle liefen zuerst, ihr kalter Lauf (180,4 und 177,3 ms) ist also
   zugleich der erste Start des jeweils frisch gebauten Binarys; die kalten Läufe
   im Hauptcheckout (33,2 und 34,0 ms) nutzten die bereits zwischengespeicherten
   Binaries. Der Kaltwert sagt deshalb nichts über den Worktree-Write allein. Der
   warme Abstand von rund 34–35 ms zwischen Worktree- und Hauptcheckout-Zeilen
   (vorher 66,8 gegen 31,9, nachher 65,3 gegen 31,0) besteht in beiden Binaries,
   diese Änderung verursacht ihn also nicht. Nach dem Codepfad ist er vereinbar mit
   den zwei `git rev-parse`-Aufrufen, die `declaredWikiRoot` → `sameRepository` für
   einen Worktree macht, dessen `.loomux/config.toml` einen registrierten Scope
   nennt; der Hauptcheckout überspringt sie, weil sein Pfad dem registrierten
   gleicht (`path.go:468`). Diese Zuordnung hat dieser Durchgang nicht gemessen.
   Der Eintrag vom 2026-09-16 19:32 unten misst sie.

## 2026-09-16 19:10 — Die Brain-Datenbefehle auf der echten Registry

Repo `loomux`, Worktree `C:/Users/me/Documents/#GIT/loomux-sdd-1b1`, Zweig
`sdd-1b-1`, Commit `9ca6364` plus der uncommittete Baum von Task 15 — dieser Task
fügt die Messfälle, drei Benchmarks und diesen Eintrag hinzu; er ändert keinen Befehl.

**Ziel.** Zeigen, was `loomux brain search` warm und kalt je Profil kostet, gemessen am
Zielwert ≤ 150 ms für `--profile fast` warm Ende zu Ende (Spec: 63–83 ms qmd, 5–17 ms
Probe und Handshake, rund 35 ms Go-Startboden), mit dem Anteil fürs Lesen aller
Identitätsregister eigens ausgewiesen; was `loomux brain status` kostet; und ob der
Einzug der Brain-Pakete Startzeit hinzugefügt hat.

**Methode.** `loomux dev bench-hooks testdata/bench/1b-1-brain.json -n 20` gegen die
echten Zustandsverzeichnisse (`%LOCALAPPDATA%\loomux` mit 11 Bereichen,
`%LOCALAPPDATA%\brain` für die Artefakte schreibgeschützter Bereiche und den
Reconcile-Stempel; weder `LOOMUX_STATE_DIR` noch `LOOMUX_LEGACY_BRAIN_DIR` gesetzt),
Anfrage `latenz`, nach einem Aufwärmaufruf je Profil: Die Kalt-Spalte ist ein kalter
Prozess gegen einen warmen qmd-Daemon. Der kalte Daemon ist getrennt gemessen: Daemon
gestoppt, dann ein zeitgemessenes `brain search` je Profil, dreimal; jeder der neun
Läufe druckte den Aufwärm-Hinweis, hat den Daemon also selbst gestartet. Der
Registeranteil: `go test ./internal/brain/search/ -run '^$' -bench 'OfTheRealRegistry|WithoutTheEngine' -benchtime 50x -benchmem`
mit `LOOMUX_BENCH_REGISTRY`/`LOOMUX_BENCH_LEGACY` auf denselben Verzeichnissen.
Startzeit: `GODEBUG=inittrace=1 loomux --version`, je drei Läufe, am Binary des Commits
vor Task 3 (`aa945cb^`) und an `bin/loomux.exe`. Maschine: AMD Ryzen 7 9800X3D,
Go `windows/amd64`, GOMAXPROCS 16, qmd 2.8.3 auf CUDA (der Vorgabe-Backbone von
loomux; weder `QMD_LLAMA_GPU` noch `QMD_FORCE_CPU` gesetzt).

**Was diese Zahlen unvergleichbar macht.** Dreierlei. (1) `qmd mcp stop` konnte den Daemon
nicht beenden: Ein einziges `qmd status` löscht `~/.cache/qmd/mcp.pid`, während der
Daemon weiterläuft; der Stopp antwortet dann `Not running (no PID file).`, und der
nächste Lauf misst einen warmen Daemon. Die neun kalten Läufe haben darum den Prozess
auf Port 8765 unmittelbar gestoppt, und jeder wurde am Aufwärm-Hinweis geprüft.
(2) Elf weitere qmd-MCP-Daemons früherer Sitzungen lagen die ganze Zeit auf anderen
Ports; ein kalter `fast`-Lauf starb mit einem CUDA-Fehler (`ggml-cuda.cu:106`) und Exit 1
und wurde wiederholt. (3) Die Reihenfolge der Fälle: `version` lief zuerst und war aus
den drei Aufwärmaufrufen schon warm, `status` zuletzt.

| Fall | kalt (1. Lauf) | warmer Median | warmes Min | warmes Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| loomux version (Startboden) | 45,0 ms | 30,2 ms | 27,7 ms | 44,0 ms | [0] |
| loomux brain search latenz --profile keyword (warmer Daemon) | 79,0 ms | 67,9 ms | 63,9 ms | 106,6 ms | [0] |
| loomux brain search latenz --profile fast (warmer Daemon) | 284,8 ms | 260,7 ms | 236,0 ms | 373,7 ms | [0] |
| loomux brain search latenz --profile full (warmer Daemon) | 805,4 ms | 834,9 ms | 752,8 ms | 940,0 ms | [0] |
| loomux brain status | 2458,3 ms | 2396,7 ms | 2300,9 ms | 2979,8 ms | [0] |

| kalter Daemon (vor jedem Lauf gestoppt) | Lauf 1 | Lauf 2 | Lauf 3 |
|---|---:|---:|---:|
| brain search latenz --profile keyword | 1,15 s | 0,90 s | 0,89 s |
| brain search latenz --profile fast | 11,62 s (Wiederholung) | 4,34 s | 7,71 s |
| brain search latenz --profile full | 4,36 s | 4,41 s | 11,92 s |

| Benchmark (50 Läufe) | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| VisibleAreasOfTheRealRegistry | 1.236.552 | 236.531 | 2.213 |
| RegistersOfTheRealRegistry (11 Register) | 813.614 | 610.488 | 1.121 |
| ExecuteSearchWithoutTheEngine | 1.971.952 | 868.143 | 3.574 |

### Lesart

1. **Der Zielwert hält nicht, und qmd hält ihn offen.** `--profile fast` warm liegt bei
   **260,7 ms** gegen den Zielwert 150 ms — 110,7 ms darüber, mit einer warmen Spanne von
   236,0–373,7 ms, die ihn nie erreicht. Der Posten, der ihn reißt, ist nicht Go: Der
   Startboden (`loomux version`) sind 30,2 ms, alles, was loomux außer Prozessstart und
   qmd tut, sind 1,97 ms (`ExecuteSearchWithoutTheEngine`), und derselbe Aufruf auf dem
   Keyword-Weg kostet 67,9 ms. Der Anteil von qmd an der Antwort sind damit rund 228 ms —
   260,7 abzüglich des Startbodens und der 1,97 ms von oben — gegen die 63–83 ms, die die
   Spec für den ganzen qmd-Aufruf veranschlagt hat; rund 193 ms dieses Anteils sind das,
   was die Vektorsuche gegenüber dem Keyword-Weg hinzufügt. Ein Umbau folgt in diesem
   Task nicht.
2. **Die Register sind 0,3 % einer fast-Antwort.** `RegistersOfTheRealRegistry` liest die
   `_identities.tsv` aller **11** registrierten Bereiche in **0,81 ms**; am warmen
   fast-Median von 260,7 ms sind das 0,31 %. `VisibleAreasOfTheRealRegistry` — die
   Registry plus je Bereich ein Manifest — sind 1,24 ms. Beide zusammen (2,05 ms) machen
   im Rahmen der Streuung schon das ganze `ExecuteSearchWithoutTheEngine` (1,97 ms) aus:
   Registry, Manifeste und Register lesen *ist* das, was loomux außer Prozessstart und
   qmd verbringt.
3. **Kalter Daemon: Das Modell-Laden beherrscht die Zahl und streut.** Gegen die
   23 ms / 5,4 s / 11,9 s des Spikes für einen frisch gestarteten Daemon stehen je Profil
   0,89–1,15 s (keyword), 4,34–11,62 s (fast) und 4,36–11,92 s (full). Die Streuung
   innerhalb eines Profils ist größer als der Abstand zwischen `fast` und `full`; diese
   neun Werte ordnen also nichts: Sie messen einen Daemon-Start samt Modell-Laden, und das
   schwankte um den Faktor drei auf einer Maschine mit elf weiteren liegenden Daemons.
   Ablesbar ist keyword: Es braucht kein Einbettungsmodell und kostet trotzdem rund 1 s,
   weil der Daemon überhaupt hochkommen muss. Jeder Wert bleibt unter seiner geplanten
   Schranke (6,3 s / 22,4 s / 41,9 s). Der warme `full`-Median oben ist keine neue
   Anfrage: Die Messung wiederholt `latenz` 21-mal, was der Spike mit rund 250 ms und
   dieser Lauf mit 834,9 ms gemessen hat, während eine neue Anfrage an einen warmen
   Daemon 4,2–7,9 s brauchte.
4. **`brain status` sind 2,4 s, und nichts davon ist Go.** Warmer Median 2396,7 ms gegen
   einen Startboden von 30,2 ms: Der Befehl fragt die qmd-CLI einmal je indiziertem
   Bereich und einmal nach dem Rückstand, ist also an qmd-Prozessstarts gebunden.
5. **Der Einzug der Brain-Pakete hat keine Startzeit gekostet.** Nur eine `init`-Zeile
   erreicht 1 ms, vor wie nach dem Einzug: `github.com/BurntSushi/toml/internal` mit
   21/20/20 ms clock davor und 18/18/22 ms clock danach (71.264 bytes, und 71.280 im
   letzten Lauf davor; 1.673 allocs durchgehend). **Keine Zeile aus
   `github.com/xidus90/loomux/...` erreicht 1 ms.** Neu nach
   dem Einzug, keine davon über 0 ms clock außer einem Lauf von `internal/brain/search`
   mit 0,50 ms: `internal/brain/catalog` und `internal/brain/search` (die umgezogenen
   `regexp.MustCompile`-Paketvariablen), `internal/dev/mutants` und die fünf
   `golang.org/x/text`-Pakete `unicode/norm`, `internal/language`,
   `internal/language/compact`, `language` und `cases`, die das Binary vor Task 3 gar
   nicht linkt. Step 10 hat darum nicht gegriffen; die sieben Quelldateien mit einer
   `regexp.MustCompile`-Paketvariablen sind genau die, die der Plan nennt.

## 2026-09-16 19:32 — sameRepository ohne git rev-parse

Repository `loomux`, Branch `claude/cranky-kilby-f5a456`, Commit `ee1aadf`;
gemessener Worktree `C:/Users/me/Documents/#GIT/loomux-sdd-1b1` auf `9ca6364`.

**Ziel.** Die Zuordnung prüfen, die der Eintrag vom 2026-09-15 15:39 offen ließ:
dass der warme Abstand von rund 34 ms zwischen einem Write in einem verknüpften
Worktree und einem im Hauptcheckout die zwei `git rev-parse --git-common-dir`-Aufrufe
sind, die `sameRepository` machte. Diese Änderung liest stattdessen gits
Zeigerdateien.

**Methode.** `loomux dev bench-hooks testdata/bench/barrier-worktrees.json -n 20`:
je Fall ein kalter Lauf, dann 20 warme. `LOOMUX_STATE_DIR` zeigt auf eine Kopie der
Registry, die nur den Hauptcheckout registriert (`workspace = true`). Binaries:
`before.exe` gebaut aus `3855de4` (Code identisch mit `e4e0dc2`), `after.exe`
gebaut aus dem Commit oben, beide mit Go `go1.27.0 windows/amd64`. Beide Binaries
erlauben den Worktree-Write; die Fallnamen sind die vom 2026-09-15. Die Tabelle
zeigt den zweiten von zwei Läufen. Der erste (19:31) wurde zusammen mit dem Bau
von `after.exe` gestartet und hat sich womöglich mit ihm überschnitten, er ist
deshalb nicht gezeigt; seine warmen Mediane liegen höchstens 3,3 ms neben diesen
(Worktree 73,8 vorher / 31,3 nachher, Hauptcheckout 30,3 vorher / 32,0 nachher).
Weil beide Binaries schon einmal gestartet waren, sind alle vier Kaltwerte hier
Starts aus dem Cache und zeilenübergreifend vergleichbar.

| Fall | kalt (1. Lauf) | warmer Median | warmes Min | warmes Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| before: Write in linked worktree, no registry entry | 79,4 ms | 72,8 ms | 70,6 ms | 94,4 ms | [0] |
| after: Write in linked worktree, no registry entry | 37,9 ms | 34,6 ms | 31,4 ms | 41,6 ms | [0] |
| before: Edit on README.md in main checkout | 34,2 ms | 31,4 ms | 28,2 ms | 34,4 ms | [0] |
| after: Edit on README.md in main checkout | 32,2 ms | 30,5 ms | 28,6 ms | 35,9 ms | [0] |

### Lesart

1. **Worktree: der Write fällt auf weniger als die Hälfte.** Nachher gegen vorher
   sind warm 34,6 ms gegen 72,8 ms (38,2 ms weniger) und kalt 37,9 ms gegen
   79,4 ms (41,5 ms weniger). Die warmen Spannen überlappen nicht (31,4–41,6 gegen
   70,6–94,4). Der Abstand zum Hauptcheckout war vorher 41,4 ms (72,8 gegen 31,4)
   und ist nachher 4,1 ms (34,6 gegen 30,5), bei überlappenden warmen Spannen
   (31,4–41,6 gegen 28,6–35,9). Diese 4,1 ms liegen in der Schwankung zwischen
   Läufen: im ersten Lauf lag der Worktree-Write nachher (31,3 ms) unter dem Write
   im Hauptcheckout nachher (32,0 ms).
2. **Hauptcheckout: Rauschen.** Nachher gegen vorher sind warm 30,5 ms gegen
   31,4 ms (0,9 ms weniger) und kalt 32,2 ms gegen 34,2 ms (2,0 ms weniger), bei
   warmen Spannen, die einander überlappen (28,6–35,9 gegen 28,2–34,4).
   `sameRepository` kehrt dort zurück, bevor es eine von gits Dateien liest, weil
   der Pfad des Checkouts dem registrierten gleicht.
3. **Die Zuordnung: bestätigt.** Der Worktree-Write fällt warm um 38,2 ms, etwa um
   den Abstand, den er zum Hauptcheckout hatte (41,4 ms in diesem Lauf, rund
   34–35 ms am 2026-09-15), und was vom Abstand bleibt, liegt im Rauschen. Der
   Abstand waren die zwei `git rev-parse`-Aufrufe. Gegen den Zielwert von 72 ms:
   der Worktree-Write nachher liegt 37,4 ms darunter. `before.exe` liegt in diesem
   Lauf 0,8 ms darüber (72,8 ms) und 7,5 ms über den 65,3 ms des `after.exe` vom
   2026-09-15, gebaut aus `d8bfad2`, das den Worktree-Write ebenfalls erlaubte.
   Diese Zeile lief dasselbe Urteil und dieselben zwei `git rev-parse`-Aufrufe:
   zwischen `d8bfad2` und `e4e0dc2` ist der einzige Code-Commit `c2e172d`, der
   `linkedCommon` ein `Lstat` und einen Pfadvergleich hinzufügt. Die 7,5 ms sind
   ungeklärt. Die Hauptcheckout-Zeilen zeigen keine allgemeine Verlangsamung: sie
   sind etwas schneller als am 2026-09-15 (vorher 31,4 gegen 31,9, nachher 30,5
   gegen 31,0). Eine andere Sitzung im gemessenen Worktree würde zu einer
   Verlangsamung passen, die nur den Worktree trifft, bleibt aber eine offene
   Vermutung. Die Zuordnung stützt sich auf den Abstand innerhalb dieses Laufs,
   vorher 41,4 ms und nachher 4,1 ms.

## 2026-09-16 22:13 — Registry- und Deklarationsprüfungen an einer Stelle

Repository `loomux`, Worktree
`C:/Users/me/Documents/#GIT/loomux/.claude/worktrees/recursing-bartik-b2d7a1`,
Branch `claude/recursing-bartik-b2d7a1`, Commit `222465b` (Task 5 des Plans
`2026-09-16-loomux-registry-manifest-pruefungen`).

**Ziel.** Zeigen, was die strengen Leser der Registry und der Bereichsdeklarationen
an der Schreibschranke und an `brain catalog` kosten.

**Methode.** `loomux dev bench-hooks testdata/bench/registry-checks.json -n 20`: je
Fall ein kalter Lauf, dann 20 warme, gegen das echte Zustandsverzeichnis
(`%LOCALAPPDATA%\loomux` mit 11 Bereichen, kein `LOOMUX_STATE_DIR`); der Schrankenfall
editiert `C:/Users/me/Documents/#GIT/loomux/README.md` mit `--root` auf dem
Hauptcheckout. Binaries: `loomux-before.exe` gebaut aus `219ccb1` (dem Plan-Commit vor
Task 2), `bin/loomux.exe` gebaut vom Pre-Commit-Gate auf `222465b`. Go-Benchmarks, je
fünf Läufe, Median der fünf:
`go test ./internal/brain/guard/ -run '^$' -bench DecideAgainstTheRealRegistry -benchtime 50x -benchmem -count 5`
mit `LOOMUX_BENCH_REGISTRY` auf einer Kopie von `%LOCALAPPDATA%\loomux` und
`LOOMUX_BENCH_TARGET=C:/Users/me/Documents/#GIT/loomux/README.md`, sowie
`go test ./internal/brain/search/ -run '^$' -bench VisibleAreasOfTheRealRegistry -benchtime 50x -benchmem -count 5`
mit `LOOMUX_BENCH_REGISTRY` auf derselben Kopie und `LOOMUX_BENCH_LEGACY` auf
`%LOCALAPPDATA%\brain`. Für die Go-Benchmarks lief „vorher“ in Task 1 auf
`219ccb1` und „nachher“ auf `222465b`, beide auf derselben Zustandskopie; die
bench-hooks-Zeilen vorher/nachher liefen in einem Lauf gegen das echte
Zustandsverzeichnis. Maschine: AMD Ryzen 7 9800X3D, Go
`go1.27.0 windows/amd64`, GOMAXPROCS 16.

| Fall | kalt (1. Lauf) | warmer Median | warmes Min | warmes Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| before: loomux hook pre-tool-use (Edit on README.md, real registry) | 73,7 ms | 35,5 ms | 33,1 ms | 47,7 ms | [0] |
| after: loomux hook pre-tool-use (Edit on README.md, real registry) | 36,0 ms | 35,7 ms | 32,6 ms | 44,4 ms | [0] |
| before: loomux brain catalog (real registry) | 39,5 ms | 35,6 ms | 33,0 ms | 44,5 ms | [0] |
| after: loomux brain catalog (real registry) | 35,0 ms | 37,0 ms | 31,9 ms | 42,5 ms | [0] |

| Benchmark | ns/op vorher | ns/op nachher | B/op vorher | B/op nachher | allocs/op vorher | allocs/op nachher |
|---|---:|---:|---:|---:|---:|---:|
| DecideAgainstTheRealRegistry | 1.596.244 | 1.384.310 | 137.694 | 140.757 | 1.277 | 1.327 |
| VisibleAreasOfTheRealRegistry | 1.217.696 | 1.432.590 | 237.694 | 226.964 | 2.213 | 2.079 |

### Lesart

1. **Schranke, Ende zu Ende.** Nachher gegen vorher sind 35,7 ms gegen 35,5 ms warm
   (0,2 ms mehr), mit überlappenden warmen Spannen (32,6–44,4 gegen 33,1–47,7).
   Kalt sind es nachher 36,0 ms gegen 73,7 ms (37,7 ms weniger).
2. **`brain catalog`, Ende zu Ende.** Nachher gegen vorher sind 37,0 ms gegen
   35,6 ms warm (1,4 ms mehr), mit überlappenden warmen Spannen (31,9–42,5 gegen
   33,0–44,5). Kalt sind es nachher 35,0 ms gegen 39,5 ms (4,5 ms weniger).
3. **`DecideAgainstTheRealRegistry`.** 1.384.310 gegen 1.596.244 ns/op (211.934 ns
   oder 13,3 % weniger); die fünf Läufe überlappen nicht (1.361.546–1.452.418 gegen
   1.502.812–1.720.166). 140.757 gegen 137.694 B/op (2,2 % mehr), 1.327 gegen
   1.277 allocs/op (50 oder 3,9 % mehr).
4. **`VisibleAreasOfTheRealRegistry`.** 1.432.590 gegen 1.217.696 ns/op
   (214.894 ns oder 17,6 % mehr); die fünf Läufe überlappen nicht
   (1.395.594–1.503.752 gegen 1.146.422–1.388.878). 226.964 gegen 237.694 B/op
   (4,5 % weniger), 2.079 gegen 2.213 allocs/op (134 oder 6,1 % weniger).
5. **Gegen die Grenzen des Plans** (warmer Median der Schranke höchstens 3 ms mehr,
   Go-Benchmarks höchstens 20 % mehr): Schranke +0,2 ms,
   `DecideAgainstTheRealRegistry` −13,3 %, `VisibleAreasOfTheRealRegistry` +17,6 %.

### Ursache

Untersucht am 2026-09-16 um 22:20 nach dem Branch-Review. Ein Worktree von
`219ccb1` und der Branch auf `e01977b` (seit `222465b` ohne Codeänderung) liefen
den obigen `VisibleAreasOfTheRealRegistry`-Befehl abwechselnd, drei Runden mit je
fünf Läufen pro Seite, mit derselben Umgebung. Vorher: Rundenmediane 1.147.168,
1.163.598 und 1.421.438 ns/op; Median aller 15 Läufe 1.178.826
(1.096.538–1.614.158). Nachher: 1.127.922, 1.123.730 und 1.120.828 ns/op; Median
aller 15 Läufe 1.123.730 (1.076.292–1.323.442). Die +17,6 % lassen sich nicht
wiederholen: Die dritte Vorher-Runde springt auf unverändertem Code genauso, also
stammt der Sprung vom Zustand der Maschine während des Laufs, nicht von der
Änderung. CPU-Profile mit 3.000 Iterationen, je Seite zwei Läufe zusammengeführt,
vorher gegen nachher: `ReadAreaManifestUntilStage4` kumuliert 6,41 s gegen 6,42 s,
alle Systemaufrufe 5,13 s gegen 4,99 s, TOML-Dekodierung 1,70 s gegen 1,71 s,
`ReadRegistry` 0,73 s gegen 0,67 s. Die Reihenfolge Stat vor Lesen verschiebt Zeit
von fehlschlagenden Öffnungen der fehlenden Namen (`os.Open` 2,50 s → 1,07 s) zu
Stats (`os.Stat` 1,20 s → 2,55 s) und lässt die Summe gleich. Am Code wurde nichts
geändert.

## 2026-09-17 14:16 — Der Startpfad ohne lokale Zeitzone

Repository `loomux`, Worktree `.claude/worktrees/recursing-bartik-b2d7a1`, Branch
`perf-lazy-local-zone` auf `6cafdd8`. Die Änderung: `go.mod` ersetzt
`github.com/BurntSushi/toml` v1.6.0 durch eine gekürzte Kopie unter
`third_party/toml`, deren `internal/tz.go` die drei lokalen Zonen beim ersten
Gebrauch baut statt in einer Paketvariable.

**Ziel.** Die 18,7 ms, die der Eintrag vom 2026-09-15 12:00 dem Auflösen der
lokalen Zeitzone zuschrieb, vom Hook-Pfad nehmen und prüfen, dass sonst nichts auf
dem Pfad sie zur Laufzeit auflöst.

**Methode.** `loomux dev bench-hooks testdata/bench/lazy-local-zone.json -n 20`,
ein Durchgang, je Fall ein kalter Lauf und 20 warme. `before.exe` ist aus `master`
auf `6cafdd8` gebaut, `after.exe` aus dem Branch, beide mit Go 1.27, kopiert nach
`%TEMP%\loomux-zone-bench`. Der Hook läuft im Hauptcheckout mit dessen
Pilot-`.loomux/config.toml` und der echten Registry, Nutzlast
`testdata/bench/edit-readme-main.json`. Die Böden sind ein leeres `main` und ein
`main`, dessen einzige Anweisung `time.Now().Zone()` ist. Weder
`.loomux/config.toml` noch `registry.toml` enthält einen Datums- oder Zeitwert,
also fragt kein Parse auf diesem Pfad die verzögerten Zonen an.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| vorher: loomux hook pre-tool-use (Edit auf README.md) | 51,9 ms | 26,5 ms | 25,5 ms | 32,5 ms | [0] |
| nachher: loomux hook pre-tool-use (Edit auf README.md) | 9,5 ms | 7,5 ms | 7,0 ms | 8,0 ms | [0] |
| vorher: loomux version (Startboden) | 25,5 ms | 24,1 ms | 23,1 ms | 25,0 ms | [0] |
| nachher: loomux version (Startboden) | 7,0 ms | 5,5 ms | 5,5 ms | 6,0 ms | [0] |
| leeres Go-`main` (Spawn-Boden) | 48,0 ms | 4,5 ms | 4,5 ms | 5,7 ms | [0] |
| Go-`main`, das nur die lokale Zone auflöst | 75,6 ms | 23,9 ms | 22,4 ms | 32,1 ms | [0] |

### Lesart

1. **Der Hook, Ende zu Ende.** Nachher gegen vorher sind 7,5 ms gegen 26,5 ms warm
   (19,0 ms weniger), mit getrennten warmen Spannen (7,0–8,0 gegen 25,5–32,5).
   Kalt sind es 9,5 ms gegen 51,9 ms.
2. **Der Startboden hat sich um denselben Betrag bewegt.** `version` braucht
   5,5 ms gegen 24,1 ms warm (18,6 ms weniger), 1,0 ms über dem leeren `main`.
   Das `main` nur mit der Zone kostet in diesem Durchgang 19,4 ms mehr als das
   leere, gegen 18,7 ms am 2026-09-15; die Ersparnis ist genau diese Last.
3. **Nichts auf dem Pfad löst die Zone später auf.** Der Hook liegt nach der
   Änderung 2,0 ms über seinem Boden, vorher 2,4 ms; eine Auflösung zur Laufzeit
   zeigte sich wieder als die 19 ms.
4. **Der Init-Trace, Allokationen statt Uhrzeit.**
   `GODEBUG=inittrace=1 loomux version`: `github.com/BurntSushi/toml/internal`
   fällt von 20 ms Uhrzeit und 1.673 Allokationen auf 0 ms und 2 Allokationen.
   Der Test `TestStartDoesNoWorkInPackageInit` in `cmd/loomux` baut jetzt das
   Binary und schlägt fehl, sobald ein Paket-Init mehr als 500 Allokationen
   macht; eine Abhängigkeit, die die Zone zurückbringt, fängt also das Tor, nicht
   erst die nächste Messung.

## 2026-09-17 20:30 — Der Startboden mit gelinktem MCP-SDK

Repository `loomux`, Worktree `C:/Users/me/Documents/#GIT/loomux-sdd-1b-2`,
Branch `sdd-1b-2`, vorher `48e5d38`. Stufe 1b-2, Task 1: `go-sdk` v1.8.0 kommt
herein, `x/sys` steigt auf v0.48.0 und `x/text` auf v0.42.0, die `go`-Direktive
auf 1.26.0.

**Ziel.** Den Startboden festhalten, gegen den der MCP-Dienst gemessen wird, und
sagen, was daran die Abhängigkeitsanhebung ist und was der SDK selbst. Der SDK
ist die erste Abhängigkeit dieser Größe im Binary, und jeder Hook zahlt seinen
Start.

**Methode.** PowerShell, ein `Measure-Command` je Lauf, zwölf Läufe je Binary:
der erste ist der Kaltwert, der Median der übrigen elf der warme. In jedem Fall
`loomux --version`, Go `go1.27.0 windows/amd64`. Drei Binaries: `before` ist
`bin/loomux.exe`, wie `48e5d38` es baute; `bump only` ist ein Bau im
Kratzverzeichnis nach der Anhebung, bei dem nichts den SDK importiert, sodass der
Linker ihn wegwirft; `after` ist `bin/loomux.exe`, wie das Tor es neu baute, mit
`cmd/loomux`, das `internal/mcptools` importiert, und damit gelinktem SDK. Die
Kaltwerte sind erste Läufe in einer schon warmen Shell und zeilenübergreifend
nicht vergleichbar; sie stehen da, gelesen werden sie nicht.

| Fall | Größe | kalt (1. Lauf) | warmer Median | warmes Min | warmes Max |
|---|---:|---:|---:|---:|---:|
| before: `48e5d38` | 13.736.448 B | 18,9 ms | 7,4 ms | 7,3 ms | 7,8 ms |
| bump only: SDK vom Linker verworfen | 13.755.904 B | 46,8 ms | 7,6 ms | 7,3 ms | 8,3 ms |
| after: SDK gelinkt | 16.004.608 B | 45,7 ms | 7,6 ms | 7,4 ms | 8,0 ms |

Paket-Inits über 100 Allokationen, aus `GODEBUG=inittrace=1 loomux version`
auf `after`:

| Paket | Allokationen |
|---|---:|
| `encoding/gob` | 369 |
| `github.com/google/jsonschema-go/jsonschema` | 298 |
| `gopkg.in/yaml.v3` | 274 |
| `github.com/modelcontextprotocol/go-sdk/mcp` | 183 |
| `github.com/xidus90/loomux/internal/brain/wiki` | 131 |
| `github.com/xidus90/loomux/internal/brain/search` | 103 |

### Lesart

1. **Die Startzeit bewegt sich nicht.** Nachher gegen vorher sind warm 7,6 ms
   gegen 7,4 ms (0,2 ms mehr), bei warmen Spannen, die einander fast ganz
   überlappen (7,4–8,0 gegen 7,3–7,8). Das Binary mit bloßer Anhebung liegt bei
   denselben 7,6 ms, also sind auch diese 0,2 ms nicht der SDK. Der Init des SDK
   selbst sind 183 Allokationen und keine messbare Uhrzeit.
2. **Die Größe bewegt sich, und der SDK ist die ganze Bewegung.** Nachher gegen
   vorher sind es 16.004.608 B gegen 13.736.448 B, 2.268.160 B mehr, 16,5 %.
   Davon gehören 19.456 B der Abhängigkeitsanhebung und 2.248.704 B dem gelinkten
   SDK: `mcp`, `jsonschema-go`, `segmentio/encoding`, `uritemplate`, `x/oauth2`
   und `encoding/gob`.
3. **Die Allokationsgrenze hält, mit Luft.** Der größte Init ist `encoding/gob`
   mit 369, unter den 500, die `TestStartDoesNoWorkInPackageInit` zulässt, und
   nahe den 367, die der Plan notiert hat. `gob` ist neu auf diesem Pfad: es kommt
   mit dem SDK herein, ebenso `jsonschema-go` mit 298. Beide liegen unter der
   Grenze, aber unter der Grenze stehen jetzt zwei Pakete, die kein loomux-Code
   unmittelbar verlangt hat, und eine weitere SDK-Abhängigkeit könnte eines
   darüber schieben.
## 2026-09-18 11:10 — Die Graph-Befehle, kalt und warm, und die Schuld aus G1

Repository `loomux`, Worktree `C:/Users/me/Documents/#GIT/loomux-code-g2`,
Branch `code-g2`, Commit `75c8136`. Diese Aufgabe ergänzt zwei Benchmark-Dateien
und diesen Eintrag; sie ändert keinen Produktionscode.

**Ziel.** Vier Zahlen, die Aufgabe 10 schuldete. Erstens die kalte Zahl zur
Dangling-Masse-Optimierung in `internal/code/pagerank`, die der Eintrag vom
2026-09-16 offen ließ (nur die warme ~9 ms gepoolt gegen ~4,5 s je Dangling-Knoten
existierte). Zweitens und drittens `loomux graph build` auf diesem Repository,
kalt und warm, gegen den ~27–32-ms-Parse-Boden aus §11 der Spezifikation
(254 Dateien; siehe die Korrektur unter „Lesart", Punkt 2, unten — die Zahl,
die ich für diesen Boden zuerst hatte, war über einen verdoppelten Baum
gemessen). Viertens `internal/code/freshness.Probe` allein, gegen die ~3 ms der
Referenzimplementierung für 280 Dateien — die Zahl, von der §7.1 der
Design-Spec seine Entscheidung über die Dateimenge abhängig macht.

**Methode.**

*Dangling-Masse, kalt.* `internal/code/pagerank/dangling_bench_test.go` gab es
vor dieser Aufgabe nicht; sie enthält jetzt `BenchmarkDanglingPooled` (ruft das
produktive `Rank`) und `BenchmarkDanglingPerNode` (eine Kopie von `Rank`s
Schleife mit der einen Zeile, die die Optimierung ersetzt hat: die
Dangling-Masse wird je Dangling-Knoten einzeln zurückgegeben statt gepoolt und
in einem Durchgang verteilt). Beide nutzen dieselbe Fixtur wie
`TestRankBroadSeedsOnMostlyDanglingGraph`: 20.000 Knoten, eine Kette aus 100,
der Rest dangling, jeder Knoten geseedet. Kalt heißt ein Prozess je Messung,
nicht mehrere Runden in einem:

```
$ go test ./internal/code/pagerank/ -run XXX -bench BenchmarkDanglingPooled -benchtime 1x -count 1
BenchmarkDanglingPooled-16    	       1	   5875500 ns/op

$ go test ./internal/code/pagerank/ -run XXX -bench BenchmarkDanglingPerNode -benchtime 1x -count 1
BenchmarkDanglingPerNode-16    	       1	3299862800 ns/op
```

*`graph build`, kalt und warm.* Ein aus diesem Commit gebautes Binary
(`go build -o /tmp/loomux-bench.exe ./cmd/loomux`), gegen dieses Repository
gefahren. Kalt heißt: Graph und Frischeakte vorher entfernt, sodass die
gemessene Zeit das Schreiben beider auf einen Baum einschließt, der keins von
beiden hatte:

```
$ rm -rf .loomux/state/graph && time /tmp/loomux-bench.exe graph build --root .
254 files, 2801 nodes, 8980 edges (2547 contains, 5081 calls, 1352 imports)
1123 unresolved import targets, 3 files without a symbol, 196ms

real	0m0.219s
```

Warm, drei Wiederholungen direkt danach, Graph und Frischeakte unverändert:

```
$ time /tmp/loomux-bench.exe graph build --root .
254 files, 2801 nodes, 8980 edges (2547 contains, 5081 calls, 1352 imports)
1123 unresolved import targets, 3 files without a symbol, 191ms   real 0m0.213s
254 files, 2801 nodes, 8980 edges (2547 contains, 5081 calls, 1352 imports)
1123 unresolved import targets, 3 files without a symbol, 190ms   real 0m0.214s
254 files, 2801 nodes, 8980 edges (2547 contains, 5081 calls, 1352 imports)
1123 unresolved import targets, 3 files without a symbol, 212ms   real 0m0.236s
```

*`graph check`, warm.* Dasselbe Binary, derselbe Baum, der Graph bereits vom
Lauf oben geschrieben:

```
$ time /tmp/loomux-bench.exe graph check --root .
loomux graph check: OK
real	0m0.213s

$ time /tmp/loomux-bench.exe graph check --root .
loomux graph check: OK
real	0m0.223s
```

*Die Sonde allein.* `internal/code/freshness/probe_bench_test.go` gab es vor
dieser Aufgabe nicht. `BenchmarkProbe` schreibt eine Frischeakte für die
echte Dateimenge dieses Repositories — 254 Go-Dateien, einmal außerhalb des
Timers gelesen und gehasht — und misst dann `Probe` allein, wiederholt, gegen
diese Akte:

```
$ go test ./internal/code/freshness/ -bench BenchmarkProbe -benchtime 10x -v
BenchmarkProbe
    probe_bench_test.go:61: probing 254 files
    probe_bench_test.go:61: probing 254 files
BenchmarkProbe-16    	      10	  57477360 ns/op
PASS

$ go test ./internal/code/freshness/ -bench BenchmarkProbe -benchtime 10x
BenchmarkProbe-16    	      10	  59840350 ns/op
```

Zwei getrennte Läufe, als zwei getrennte Blöcke gezeigt statt als eine
zusammengesetzte Zeile: 57,48 ms/op mit `-v` (daher auch die Log-Zeile
„probing 254 files"), 59,84 ms/op bei einer direkten Wiederholung ohne `-v`.
Beide werden unten verwendet; die Zahl, die Tabelle und Lesart dieses Eintrags
tragen, ist 59,84 ms/op — der jüngere der beiden methodisch gleichen Läufe.

Maschine: AMD Ryzen 7 9800X3D, Go `go1.27.0 windows/amd64`, GOMAXPROCS 16 —
dieselbe Maschine, auf der die gepoolten/je-Knoten-Zahlen vom 2026-09-16 und
die Graft-Referenzvergleiche entstanden sind.

| Fall | kalt | warm | Referenz / Boden |
|---|---:|---:|---|
| Pagerank-Dangling-Masse, gepoolt (20k Knoten, 19.900 dangling) | 5,88 ms | — | ~9 ms gepoolt, 2026-09-16 |
| Pagerank-Dangling-Masse, je Knoten (derselbe Graph) | 3,30 s | — | ~4,5 s je Knoten, 2026-09-16 |
| `graph build --root .` (dieses Repository, vor `SkipDir`, überholt) | 219 ms Wanduhrzeit / 196 ms selbstgemeldet | 213–236 ms Wanduhrzeit / 190–212 ms selbstgemeldet | überholt — siehe den Eintrag vom 2026-09-18 11:49 unten für die aktuelle Zahl und ihre eigene Parse-Boden-Bank |
| `graph check --root .` (dieses Repository, vor `SkipDir`, überholt) | — | 213–223 ms | entfällt |
| `freshness.Probe` allein (254 Dateien, dieses Repository) | — | 59,8 ms/op (10 Wdh.) | ~3 ms für 280 Dateien (Graft) |

### Lesart

1. **Die Schuld aus G1 ist beglichen, und die Zahl bestätigt den
   Design-Kommentar fast wörtlich.** Kalt sind gepoolt 5,88 ms gegen 3,30 s je
   Knoten — ein Faktor von rund 561, je auf einem kalten Prozess, nicht als
   Mittel über viele warme. Beide liegen nahe an den warmen Zahlen vom
   2026-09-16 (~9 ms, ~4,5 s) auf derselben Maschine, was für eine Rechnung
   ohne I/O und ohne aufzuwärmenden Cache genau die kleine Lücke zwischen kalt
   und warm ist, die man erwarten würde: die Kosten sind Arithmetik, kein
   Prozesszustand.
2. **`graph build` unterscheidet kalt nicht von warm, und der Code erklärt das,
   bevor die Zahl es tut.** Kalt (219 ms) und warm (213–236 ms) überlappen
   vollständig. `buildGraph`s eigener Kommentar sagt es: der Befehl „reads and
   hashes every file, every time — never the probe's stat fast path", weil ein
   Stat entscheiden darf, ob eine *Abfrage* neu baut, aber nie, wonach der
   Neubau selbst schaut. Für `build` gibt es nichts aufzuwärmen.
   **Korrektur (2026-09-18, später am selben Tag).** Dieser Eintrag lautete
   ursprünglich „gegen den 44–46-ms-Parse-Boden aus §11 sind 190–219 ms das
   4,3- bis 4,8-fache", und eine Korrektur am selben Tag schrieb dann „`build`s
   190–219 ms selbstgemeldet" — auch falsch, denn 219 ms sind in der Tabelle
   dieses Eintrags oben die *kalte Wanduhrzeit*, nicht selbstgemeldet
   (selbstgemeldet kalt sind 196 ms). **Sowohl der Boden als auch die
   `build`-Zahlen dieses Eintrags sind überholt, und keine von beiden gehört
   hier weiter hin**: `SkipDir` kam nach diesem Eintrag hinzu und machte
   `build` selbst schneller (siehe den Eintrag vom 2026-09-18 11:49 unten, der
   seinen eigenen Befehl und seine eigene Rohausgabe trägt, einmal gemessen
   auf dem endgültigen Baum, nach jeder Codeänderung dieser Aufgabe). Dieser
   Absatz bleibt stehen, im Geiste durchgestrichen statt gelöscht, weil das
   Journal chronologisch ist und eine falsche Zahl, die verschwindet, den
   nächsten Leser nichts darüber lehrt, warum sie falsch war.
3. **`graph check`, warm, kostet ungefähr, was `build` kostet, und das ist
   Design, kein Mangel.** 213–223 ms gegen `build`s 190–212 ms warm: `check`
   extrahiert den ganzen Baum neu, um Rumpf-Hashes zu vergleichen, seine Kosten
   sind also ein zweites `buildGraph` plus ein Diff, minus das Schreiben. Dass
   die beiden Zahlen nahe beieinanderliegen, ist die Behauptung der
   CLI-Referenz sichtbar gemacht — `check` liest die Frischeakte nicht, ein
   `touch` ist deshalb kein Befund, aber eben auch kein billiger.
4. **Die Sonde liegt beim 20-Fachen der Referenz, und die Prämisse von §7.1
   hält nicht so sicher, wie sie sich liest.** 59,8 ms/op gegen Grafts ~3 ms
   für 280 Dateien ist weit über dem, was ein Hook-Budget von wenigen zehn
   Millisekunden neben allem anderen auf diesem Pfad noch tragen kann. Es sind
   nicht die Extraktionskosten — `Probe` öffnet nie eine Datei, wenn Größe und
   Änderungszeit übereinstimmen, was hier konstruktionsbedingt der Fall ist.
   Eine separate Messung von `sourceset.Stat` allein gegen die Wurzel dieses
   Repositories reproduzierte dieselben ~57–70 ms, die Kosten liegen also im
   Verzeichnis-Walk von `internal/code/sourceset`, nicht im Vergleich danach.
   Der Baum dieses Repositories hat insgesamt 1.910 Verzeichnisse, davon
   1.826 unterhalb eines der 3 mit `testdata` benannten Verzeichnisse
   (überwiegend aufgezeichnete Testfälle ohne `.go`-Dateien); Grafts
   Referenzbaum mit 280 Dateien hat diese Form nicht. Das Argument aus
   §7.1 — dass ein `git ls-files`-Subprozess je Sondenaufruf mehr kosten würde
   als die Sonde — stimmt weiterhin gegen den Boden eines *Subprozesses*
   (einige zehn Millisekunden), aber der eigene Boden der Sonde auf einem Baum
   mit so vielen Nicht-Quell-Verzeichnissen sind nicht die ~3 ms, von denen der
   Abschnitt ausgeht; er liegt näher an den Subprozess-Kosten, die er vermeiden
   wollte. Dieser Eintrag entscheidet die Design-Frage nicht; er gibt der
   nächsten eine Zahl mit, die sagt, dass die Annahme auf einem
   verzeichnislastigen Baum neu geprüft werden muss, nicht nur auf einem
   dateilastigen.

## 2026-09-18 11:35 — Der fehlende Sperrlisten-Eintrag der Sonde

Repository `loomux`, Worktree `C:/Users/me/Documents/#GIT/loomux-code-g2`,
Branch `code-g2`. Dieser Eintrag klärt die Frage, die der vorige offen ließ:
ob die Design-Entscheidung aus §7.1 (Verzeichnislauf statt `git ls-files`)
umgekehrt werden soll. Soll sie nicht — die Ursache war ein fehlender Name auf
der Sperrliste, nicht der Lauf selbst.

**Die Prüfung.** `internal/code/sourceset.skipDirs` enthielt `testdata` nicht,
also lief `sourceset.Stat`s `filepath.WalkDir` in jedes Verzeichnis unter
`testdata/` hinein, auf der Suche nach `.go`-Dateien, die dort nie standen —
keine der Fixturen dieses Repositories unter `testdata/` ist `.go` (sie sind
`.go.txt` oder aufgezeichnete Testfall-Korpora). Gos eigenes `go/build`
ignoriert `testdata/` bereits; Grafts eigene Sperrliste kennt den Namen nur
deshalb nicht, weil Graft nicht Go-spezifisch ist. `"testdata"` zur
`skipDirs`-Liste hinzuzufügen, in ihrer bestehenden Reihenfolge, ist die ganze
Änderung (`internal/code/sourceset/sourceset.go`); ein neuer Test,
`TestListSkipsTestdata`, prüft, dass eine `.go`-Datei unter `testdata/` nie
aufgenommen wird.

**Vorher und nachher, derselbe Befehl, derselbe Baum:**

```
$ go test ./internal/code/freshness/ -bench BenchmarkProbe -benchtime 10x
```

| Zeitpunkt | ns/op | sondierte Dateien | Verzeichnisse insgesamt | Verzeichnisse unterhalb einer `testdata`-Wurzel |
|---|---:|---:|---:|---:|
| vorher (wie in der ersten Runde committet) | 59.840.350 | 254 | 1.910 | 1.826 |
| nachher (`testdata` zu `skipDirs` ergänzt) | 4.293.460 und 2.719.400 (zwei Läufe) | 254 | 1.910 (unverändert — die Verzeichnisse selbst sind nicht weg, nur nicht mehr durchlaufen) | 1.826 (unverändert) |

„Verzeichnisse unterhalb einer `testdata`-Wurzel" ist das Prädikat, das trifft,
was der Sperreintrag tatsächlich einspart: 3 Verzeichnisse in diesem Baum
heißen `testdata`, und `filepath.WalkDir` besucht jedes dieser 3 weiterhin
einmal, um zu entscheiden, es zu überspringen — nur die 1.826 Verzeichnisse
darunter werden nicht mehr durchlaufen. (Die Zahl „3 `testdata`-Wurzeln plus
alles darunter" ist 1.829; das ist eine andere, ebenfalls richtige Zahl, aber
nicht die, die der Fix aus dem Lauf entfernt.)

Rohausgabe der beiden „nachher"-Läufe:

```
BenchmarkProbe-16    	      10	   4293460 ns/op
BenchmarkProbe-16    	      10	   2719400 ns/op
```

**`graph build` und `graph check` danach, zur Bestätigung, dass sich nichts
Indizierbares bewegt hat:**

```
$ rm -rf .loomux/state/graph && time /tmp/loomux-bench2.exe graph build --root .
254 files, 2802 nodes, 8983 edges (2548 contains, 5083 calls, 1352 imports)
1123 unresolved import targets, 3 files without a symbol, 157ms
real	0m0.217s

$ time /tmp/loomux-bench2.exe graph build --root .
254 files, 2802 nodes, 8983 edges (2548 contains, 5083 calls, 1352 imports)
1123 unresolved import targets, 3 files without a symbol, 152ms
real	0m0.176s

$ time /tmp/loomux-bench2.exe graph check --root .
loomux graph check: OK
real	0m0.177s
```

Dateizahl: 254, unverändert gegenüber dem Eintrag vom 2026-09-18 11:10.
Knotenzahl bewegt sich um +1 (2801 → 2802) und Kanten um +3 (8980 → 8983) —
beides erklärt durch den eigenen neuen Testcode dieser Runde innerhalb von
`internal/code` (die ergänzte Funktion `TestListSkipsTestdata` und ihre
Aufrufstellen), nicht durch die `skipDirs`-Änderung: eine `.go`-Datei unter
`testdata/` war nie Teil der Dateimenge, weder vorher noch nachher, also
konnte das Überspringen des Verzeichnisses keinen Knoten entfernen, den es nie
gab. Bau- und Prüfzeiten (152–217 ms) liegen innerhalb des Rauschens des
11:10-Eintrags (190–236 ms).

### Lesart

1. **Die 20-fache Lücke schließt sich auf etwa die Referenz oder darunter, mit
   einer geänderten Zeile.** 59,8 ms/op vorher, 2,7–4,3 ms/op nachher, gegen
   Grafts ~3 ms für 280 Dateien: der zweite Lauf liegt unter der Referenz, der
   erste knapp darüber — beide in der richtigen Größenordnung, wo die Zahl des
   vorigen Eintrags um das 20-Fache daneben lag. Die Dateizahl hat sich nicht
   bewegt (254, beide Male), das ist die Prüfung, dass hier ein Lauf-Kosten-
   Fehler behoben wurde und nicht stillschweigend etwas aus dem Index gefallen
   ist.
2. **Die Bedingung aus §7.1 löst sich in eine dritte Antwort auf, keine der
   beiden vorgesehenen.** Der Abschnitt fragte, ob die Kosten der Sonde einen
   Wechsel auf `git ls-files` erzwingen würden. Taten sie nicht: der
   Verzeichnislauf selbst war nie das Problem, und das Fehlen von Git auch
   nicht. Das Problem war ein fehlender Name auf einer Liste, die genau für
   diesen Zweck schon existierte. §7.1, §13 und die Abweichungstabelle aus
   §3.7 der Spec sind aktualisiert, um das festzuhalten, statt die Bedingung
   so aussehen zu lassen, als wäre sie nie offen gewesen.
3. **`graph build` und `graph check` haben sich nicht aus dem Grund bewegt,
   der zählen würde.** Ihre Datei-, Knoten- und Kantenzahlen sind unverändert,
   abgesehen von den eigenen Testergänzungen dieser Runde — die Bestätigung,
   dass `testdata/` nichts enthielt, was der Graph braucht, und dass die
   Korrektur die Sonde ihre Laufzeit gekostet hat, den Graphen aber nichts.

Die `graph build`/`graph check`-Zahlen oben (152–157 ms selbstgemeldet,
176–217 ms Wanduhrzeit) sind die dieser Runde, ehrlich gemessen und so
belassen; eine spätere Änderung (`goModPaths` teilt sich jetzt
`sourceset.SkipDir`, siehe den Commit nach diesem) machte `build` noch
schneller. Die aktuelle Zahl, einmal gemessen nach jeder Codeänderung dieser
Aufgabe, steht im Eintrag vom 2026-09-18 11:49 unten.

## 2026-09-18 11:49 — Endzahlen, einmal gemessen nach der letzten Codeänderung

Repository `loomux`, Worktree `C:/Users/me/Documents/#GIT/loomux-code-g2`,
Branch `code-g2`, auf Commit `cc8f7f0` (`goModPaths` teilt sich jetzt
`sourceset.SkipDir`) — diesem Eintrag folgt keine weitere Codeänderung. Jede
Zahl unten wurde in einer Sitzung gemessen, nachdem alle Codeänderungen dieser
Aufgabe gelandet waren, gezielt um zwei Probleme der vorigen beiden Einträge
zu schließen: die `build`-Zahlen des Eintrags vom 2026-09-18 11:10 wurden von
genau dem Commit überholt, den dieser Eintrag beschrieb (`SkipDir` hielt
`goModPaths` davon ab, `testdata/` zu durchlaufen, also wurde `build`
schneller am selben Tag, an dem es langsamer gemessen wurde), und der
„~27–32-ms-Parse-Boden", den beide Benchmark-Dateien behaupteten, hatte keinen
eigenen Befehl und keine eigene Rohausgabe — er verwies auf die Design-Spec,
die wiederum hierher zurückverwies. Jede Zahl unten trägt ihren eigenen Befehl
und ihre eigene Rohausgabe; keine zitiert die Spec, und keine übernimmt eine
Zahl, die diese Aufgabe nicht selbst auf dieser Maschine gemessen hat.

**Der Parse-Boden, hier zum ersten Mal als echte Bank gemessen**
(`internal/code/extract/golang/parsefloor_bench_test.go`, neu in diesem
Commit): `go/parser` allein über die echte Dateimenge dieses Repositories,
mit und ohne `parser.SkipObjectResolution`, spiegelbildlich zu der
Entscheidung, die `extract.go` dokumentiert (`ast.Object` ist abgekündigt,
also führt der Extraktor einen eigenen Gültigkeitsbereich-Stapel, statt
`go/parser` Bezeichner auflösen zu lassen).

```
$ go test ./internal/code/extract/golang/ -bench BenchmarkParse -benchtime 10x -v
goos: windows
goarch: amd64
pkg: github.com/xidus90/loomux/internal/code/extract/golang
cpu: AMD Ryzen 7 9800X3D 8-Core Processor
BenchmarkParseSkipObjectResolution
    parsefloor_bench_test.go:57: parsing 255 files
    parsefloor_bench_test.go:57: parsing 255 files
BenchmarkParseSkipObjectResolution-16    	      10	  18755780 ns/op
BenchmarkParseWithObjectResolution
    parsefloor_bench_test.go:74: parsing 255 files
    parsefloor_bench_test.go:74: parsing 255 files
BenchmarkParseWithObjectResolution-16    	      10	  26208830 ns/op
PASS
ok  	github.com/xidus90/loomux/internal/code/extract/golang	0.735s
```

**Diese Zahlen — 18,8 ms / 26,2 ms warm über 255 Dateien — weichen von den
~27–32 ms / ~38–45 ms ab, die der Koordinator mit einem separaten
Wegwerfwerkzeug am 2026-09-17 gemessen hat.** Meine liegen auf beiden Seiten
niedriger und sind die, die dieses Dokument jetzt trägt, weil sie mit dem
Befehl oben kommen, mit `go test` reproduzierbar sind und auf demselben Baum
entstanden wie jede andere Zahl dieses Eintrags. Die Lücke habe ich nicht
untersucht (anderer Zeitpunkt, anderer Prozess, möglicherweise eine andere
Dateimenge — diese Bank zählt 255, das Werkzeug des Koordinators zählte 254)
über das bloße Feststellen hinaus, statt still die bequemere Zahl zu wählen.

**`graph build` und `graph check`, kalt und warm, auf einem Binary aus diesem
Commit:**

```
$ go build -o /tmp/loomux-final.exe ./cmd/loomux
$ rm -rf .loomux/state/graph && time /tmp/loomux-final.exe graph build --root .
255 files, 2808 nodes, 9003 edges (2553 contains, 5092 calls, 1358 imports)
1128 unresolved import targets, 3 files without a symbol, 94ms
real	0m0.151s

$ time /tmp/loomux-final.exe graph build --root .
255 files, 2808 nodes, 9003 edges (2553 contains, 5092 calls, 1358 imports)
1128 unresolved import targets, 3 files without a symbol, 106ms
real	0m0.131s

$ time /tmp/loomux-final.exe graph build --root .
255 files, 2808 nodes, 9003 edges (2553 contains, 5092 calls, 1358 imports)
1128 unresolved import targets, 3 files without a symbol, 98ms
real	0m0.127s

$ time /tmp/loomux-final.exe graph check --root .
loomux graph check: OK
real	0m0.136s
```

**`freshness.Probe` allein:**

```
$ go test ./internal/code/freshness/ -bench BenchmarkProbe -benchtime 10x -v
BenchmarkProbe
    probe_bench_test.go:61: probing 255 files
    probe_bench_test.go:61: probing 255 files
BenchmarkProbe-16    	      10	   4245920 ns/op
PASS
```

**Das Pagerank-Dangling-Masse-Paar, kalt, je ein Prozess, auf diesem Baum neu
bestätigt** (kein Code in `internal/code/pagerank` hat sich seit dem Eintrag
vom 2026-09-18 11:10 geändert, aber die Regel dieses Eintrags ist „in dieser
Sitzung gemessen, sonst steht es nicht hier"):

```
$ go test ./internal/code/pagerank/ -run XXX -bench BenchmarkDanglingPooled -benchtime 1x -count 1
BenchmarkDanglingPooled-16    	       1	   6352900 ns/op

$ go test ./internal/code/pagerank/ -run XXX -bench BenchmarkDanglingPerNode -benchtime 1x -count 1
BenchmarkDanglingPerNode-16    	       1	3865115600 ns/op
```

| Fall | Zahl | Befehl |
|---|---:|---|
| Parse-Boden, `SkipObjectResolution` (255 Dateien, warm) | 18,8 ms | `go test ./internal/code/extract/golang/ -bench BenchmarkParseSkipObjectResolution -benchtime 10x` |
| Parse-Boden, mit Objektauflösung (255 Dateien, warm) | 26,2 ms | `go test ./internal/code/extract/golang/ -bench BenchmarkParseWithObjectResolution -benchtime 10x` |
| `graph build --root .`, kalt (255 Dateien) | 151 ms Wanduhrzeit / 94 ms selbstgemeldet | `rm -rf .loomux/state/graph && time /tmp/loomux-final.exe graph build --root .` |
| `graph build --root .`, warm (255 Dateien, zwei Wiederholungen) | 127–131 ms Wanduhrzeit / 98–106 ms selbstgemeldet | `time /tmp/loomux-final.exe graph build --root .` |
| `graph check --root .`, warm | 136 ms Wanduhrzeit, Exit 0 | `time /tmp/loomux-final.exe graph check --root .` |
| `freshness.Probe` allein (255 Dateien, 10 Wdh.) | 4,25 ms/op | `go test ./internal/code/freshness/ -bench BenchmarkProbe -benchtime 10x` |
| Pagerank-Dangling-Masse, gepoolt (20k Knoten, kalt, ein Prozess) | 6,35 ms | `go test ./internal/code/pagerank/ -run XXX -bench BenchmarkDanglingPooled -benchtime 1x -count 1` |
| Pagerank-Dangling-Masse, je Knoten (20k Knoten, kalt, ein Prozess) | 3,87 s | `go test ./internal/code/pagerank/ -run XXX -bench BenchmarkDanglingPerNode -benchtime 1x -count 1` |

### Lesart

1. **`build` gegen den eigenen Boden: rund das 5- bis 7-Fache, mit Zahlen, die
   je einen eigenen Befehl tragen.** 94–106 ms selbstgemeldet (255 Dateien)
   gegen einen reinen Parse-Boden von 18,8 ms sind das 5,0- bis 5,6-Fache;
   gegen die 26,2 ms mit Objektauflösung das 3,6- bis 4,0-Fache. Beide liegen
   im selben Bereich, in dem der frühere, zufällig doppelt gezählte Vergleich
   landete (4,3- bis 4,8-fache und, korrigiert, 5- bis 7-fache) — das
   Verhältnis hielt über einen falschen Boden, einen korrigierten, aber nicht
   committeten Boden und jetzt einen Boden mit eigener reproduzierbarer Bank
   hinweg stand, was ein Indiz dafür ist, dass die Kosten von Extraktion und
   Auflösung über dem Parse-Boden ein stabiles Vielfaches davon sind, nicht
   ein Artefakt der einen oder anderen fehlerhaften Messung.
2. **`build` wurde schneller, als jeder vorige Eintrag dieser Datei berichtete,
   und der Grund ist eine Änderung dieser Aufgabe, kein Rauschen.** 94–106 ms
   selbstgemeldet hier gegen 190–212 ms im 11:10-Eintrag und 152–157 ms im
   11:35-Eintrag, auf denselben 254–255 Dateien: `goModPaths` durchläuft die
   1.826 `testdata/`-Verzeichnisse nicht mehr auf der Suche nach einem
   `go.mod`, das es dort ohnehin nie findet. Dieser Eintrag ist der einzige
   der drei, in dem Zahl und Code, der sie erzeugt hat, derselbe Commit sind.
3. **Das Dangling-Massen-Verhältnis ist über Neumessungen stabil.** 6,35 ms
   gepoolt gegen 3,87 s je Knoten hier, gegen 5,88 ms / 3,30 s im
   11:10-Eintrag und ~9 ms / ~4,5 s am 2026-09-16 — alle kalt, ein Prozess,
   dieselbe Maschine, drei verschiedene Sitzungen. Die absoluten Zahlen
   bewegen sich mit Lauf-zu-Lauf-Rauschen (ein Faktor von ~1,1–1,2); das
   Verhältnis von rund dem 500- bis 600-Fachen zwischen gepoolt und je Knoten
   nicht.

## 2026-09-18 15:30 — Stufe 1b-2 abgeschlossen: Größe, Hook-Pfad, Handschlag und die zwei Sprünge

Repository `loomux`, Worktree `C:/Users/me/Documents/#GIT/loomux-sdd-1b-2`,
Branch `sdd-1b-2`, Commit `0a4786c` — die vier Messungen, gegen die die Stufe
abgenommen wird. Maschine: AMD Ryzen 7 9800X3D, GOMAXPROCS 16, Go
`go1.27.0 windows/amd64`.

**Eine Berichtigung am Auftrag dieser Aufgabe.** Er nannte als Vorwerte
„13,7 MB / 8,1 ms ohne SDK, 16,0 MB / 8,2 ms mit ihm, am 2026-09-17 mit
`Measure-Command` über 20 Läufe gemessen". Der Eintrag vom 2026-09-17 20:30
oben sagt 12 Läufe (einer kalt, Median der elf warmen) und 7,4 / 7,6 ms. Die
hier wiederholte Methode ist die der Datei, und die Zahlen der Datei sind die
Grundlinie.

### 1. Binärgröße und Startboden, vor und nach dem SDK

**Methode.** PowerShell, ein `Measure-Command` je Lauf, zwölf Läufe je Binary:
der erste ist der kalte Wert, der Median der übrigen elf der warme; in jedem
Fall `loomux --version`. `nachher` ist `bin/loomux.exe` auf `0a4786c`.
`vorher` ist `48e5d38` — der Commit vor dem Einzug des SDK, derselbe, den der
Eintrag vom 2026-09-17 gemessen hat —, hier aus einem `git archive`-Export in
ein Kratzverzeichnis neu gebaut; daher 13.746.688 B gegen die damals notierten
13.736.448 B: der Export ist kein Git-Repository, der Bau trägt also keinen
VCS-Stempel. Die kalten Werte sind erste Läufe in einer bereits warmen Shell und
über Zeilen hinweg nicht vergleichbar; sie stehen da, sie werden nicht gelesen.

**Dieser Abschnitt benutzt keine Vorrichtung.** Er misst `loomux --version`
unmittelbar mit `Measure-Command`; die JSON-Vorrichtung gehört allein zu
Abschnitt 2. Die beiden nennen deshalb zwei verschiedene Startböden für dasselbe
Binary — 8,4 ms hier, 6,4 ms dort —, und das ist das Messgerät und nicht das
Binary. Abschnitt 4 sagt, welchen der beiden er abzieht und warum er eine Spanne
angibt.

Das `vorher`-Binary bauen, in PowerShell, weil es im Baum niemand baut:

```powershell
git archive -o "$env:TEMP\loomux-1b-2-src.tar" 48e5d38
New-Item -ItemType Directory -Force "$env:TEMP\loomux-1b-2-src" | Out-Null
tar -xf "$env:TEMP\loomux-1b-2-src.tar" -C "$env:TEMP\loomux-1b-2-src"
Push-Location "$env:TEMP\loomux-1b-2-src"
go build -o "$env:TEMP\loomux-1b-2\before.exe" ./cmd/loomux
Pop-Location
```

| Fall | Größe | kalt (1. Lauf) | warmer Median | warm min | warm max |
|---|---:|---:|---:|---:|---:|
| vorher `48e5d38`: ohne SDK | 13.746.688 B | 53,2 ms | 8,3 ms | 7,9 ms | 10,5 ms |
| nachher `0a4786c`: die ganze Stufe | 17.559.552 B | 46,3 ms | 8,4 ms | 8,1 ms | 10,7 ms |

Paket-Inits über 100 Allokationen, `GODEBUG=inittrace=1 loomux version` auf
`nachher`:

| Paket | Allokationen |
|---|---:|
| `encoding/gob` | 369 |
| `github.com/google/jsonschema-go/jsonschema` | 298 |
| `gopkg.in/yaml.v3` | 274 |
| `github.com/modelcontextprotocol/go-sdk/mcp` | 183 |
| `github.com/xidus90/loomux/internal/brain/wiki` | 131 |
| `github.com/xidus90/loomux/internal/brain/search` | 103 |

**Lesart.** Der Startboden hat sich über die ganze Stufe nicht bewegt: 8,4 ms
gegen 8,3 ms warm, bei warmen Spannen, die einander fast ganz überlappen
(8,1–10,7 gegen 7,9–10,5). Die Größe schon: 17.559.552 B gegen 13.746.688 B,
3.812.864 B mehr, 27,7 %. Davon waren 2.268.160 B der SDK, der in Task 1 kam;
die übrigen ~1.545.000 B sind der Code, den diese Stufe hinzugefügt hat, und die
Teile des SDK, die er erreicht — Streamable-HTTP-Server und -Client,
`x/oauth2`, `uritemplate`. Das ist mehr als die fünf neuen Pakete:
`git diff --stat 48e5d38..0a4786c -- cmd/ internal/` nennt darunter auch den
Fall-Rekorder, den Fall-Importeur und den Korpuslader.
Die Allokationsgrenze ist unbewegt: der größte Init
ist weiterhin `encoding/gob` mit 369, unter den 500, die
`TestStartDoesNoWorkInPackageInit` zulässt, und kein Paket aus
`internal/serve`, `internal/bridge`, `internal/lock`, `internal/mcptools` oder
`internal/brain/answer` steht überhaupt in der Liste.

### 2. Der Hook-Pfad, unverändert und gemessen

**Methode.** `loomux dev bench-hooks testdata/bench/1b-2-hooks.json -n 20`, ein
Durchgang, ein kalter Lauf je Fall und 20 warme. Nutzlast ein `Edit` auf der
`README.md` dieses Worktrees (`testdata/bench/edit-readme-1b-2.json`) gegen das
echte Zustandsverzeichnis — dieser Worktree ist ein verknüpfter Worktree eines
registrierten Workspace, die Schranke geht also den Worktree-Weg. Dieselben zwei
Binaries wie oben, in einem Durchgang mit ihren eigenen Böden, damit der Hook
gegen sie gelesen werden kann.

**Ehe dieser Befehl anderswo läuft, muss die Vorrichtung umgepfadet werden.**
`1b-2-hooks.json` und `edit-readme-1b-2.json` tragen absolute Pfade des
Worktrees, in dem sie aufgezeichnet wurden — jedes `dir`, jedes `stdin` und
zwei `argv`-Einträge in der ersten Datei, drei weitere in der zweiten —, genau
wie `1a-hooks.json` es für Stufe 1a tut. Das `nachher`-Binary ist
`bin/loomux.exe` jenes Worktrees; das `vorher`-Binary baut das PowerShell aus
Abschnitt 1. Die Vorrichtung nennt `%TEMP%\loomux-1b-2\before.exe`, einen
stabilen Ort statt eines Sitzungsverzeichnisses, es sind also nur die
Worktree-Pfade zu ersetzen.

| Fall | kalt (1. Lauf) | warmer Median | warm min | warm max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| vorher: `loomux version` (Startboden, ohne SDK) | 10,2 ms | 7,6 ms | 6,0 ms | 14,1 ms | [0] |
| nachher: `loomux version` (Startboden, SDK gelinkt) | 7,5 ms | 6,4 ms | 5,7 ms | 7,0 ms | [0] |
| vorher: `loomux hook pre-tool-use` (Edit auf README.md) | 12,0 ms | 9,9 ms | 9,0 ms | 12,0 ms | [0] |
| nachher: `loomux hook pre-tool-use` (Edit auf README.md) | 11,5 ms | 9,0 ms | 8,1 ms | 11,0 ms | [0] |

**Lesart.** Der Hook liegt nach der Stufe bei 9,0 ms warm gegen 9,9 ms davor,
kalt bei 11,5 gegen 12,0 ms; die warmen Spannen überlappen (8,1–11,0 gegen
9,0–12,0). Über seinem eigenen Boden kostet der Hook nachher 2,6 ms und vorher
2,3 ms — dieselbe Entscheidung, und der Unterschied liegt im Rauschen, das beide
Böden zeigen. Dass der MCP-Stapel nicht auf diesem Pfad liegt, ist strukturell
und wird von `TestHooksNeverImportServeOrBridge` in
`internal/cli/imports_test.go` gehalten: der Test liest `go list -deps` von
`internal/hooks` und schlägt bei `internal/serve`, `internal/bridge` oder
`.../go-sdk/mcp` fehl. Diese Tabelle ist die gemessene Hälfte derselben
Behauptung. Gegen die 7,5 ms vom 2026-09-17 14:16: jener Lauf war der
Hauptcheckout, wo der Pfadvergleich der Schranke vor der Worktree-Suche endet;
die beiden Zeilen sind nicht vergleichbar, und beide liegen weit unter dem
Zielwert von 72 ms.

#### 2026-09-18 19:40 — dieselben vier Fälle, nachdem die Vorrichtung umgepfadet wurde

Die committete Vorrichtung ist nicht die, aus der die Tabelle oben stammt: das
`vorher`-Binary ist aus einem Sitzungsverzeichnis nach `%TEMP%\loomux-1b-2\`
gezogen und die Vorrichtung darauf umgeschrieben worden. Gleiche Binaries,
gleiche Nutzlast, weniger Läufe — `-n 5` statt `-n 20`, einer kalt und fünf
warm:

| Fall | kalt (1. Lauf) | warmer Median | warm min | warm max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| vorher: `loomux version` (Startboden, ohne SDK) | 39,5 ms | 6,5 ms | 6,0 ms | 6,6 ms | [0] |
| nachher: `loomux version` (Startboden, SDK gelinkt) | 8,0 ms | 6,5 ms | 5,5 ms | 6,6 ms | [0] |
| vorher: `loomux hook pre-tool-use` (Edit auf README.md) | 14,9 ms | 9,2 ms | 9,0 ms | 9,5 ms | [0] |
| nachher: `loomux hook pre-tool-use` (Edit auf README.md) | 10,0 ms | 9,0 ms | 8,5 ms | 9,5 ms | [0] |

**Lesart.** Die Vorrichtung läuft weiterhin, und der Schluss bleibt — aber es
sind nicht dieselben Zahlen, und „reproduziert" wäre dafür zu stark. Der
Abstand vorher/nachher am Hook ist hier **0,2 ms gegen 0,9 ms oben**, und die
beiden Startböden sind hier gleich, wo sie oben um 1,2 ms auseinanderlagen.
Beide Durchgänge sagen dasselbe — der Abstand liegt im Rauschen, der Hook hat
sich nicht bewegt —, und dieser sagt es deutlicher, auf fünf warmen Läufen statt
zwanzig und auf einer beschäftigteren Maschine (die kalte Spalte zeigt es). Wo
die beiden auseinandergehen, ist der Zwanzig-Lauf-Durchgang oben die Messung und
dieser der Beleg, dass die umgepfadete Vorrichtung läuft.

### 3. Der Handschlag der Brücke, mit laufendem und mit kaltem Dienst

**Methode.** Eine Go-Sonde ohne Fremdabhängigkeiten in einem Kratzverzeichnis
startet `loomux mcp --channel local`, schreibt `initialize` als eine Zeile JSON
auf dessen stdin und stempelt den Augenblick, in dem die passende Antwort auf
dessen stdout ankommt; die Uhr läuft vor dem Prozess an, die Zahl enthält also
den Start der Brücke selbst. `LOOMUX_STATE_DIR` zeigt auf ein Kratzverzeichnis
mit einer Kopie der echten `registry.toml` (11 Bereiche), nichts hier rührt also
den echten Dienst an. Warm: 21 Läufe gegen einen bereits laufenden Dienst. Kalt:
`loomux serve stop`, dann ein Lauf, dreimal.

| Fall | erster Lauf | warmer Median | warm min | warm max |
|---|---:|---:|---:|---:|
| `initialize`, Dienst läuft bereits (21 Läufe) | 10,4 ms | 8,5 ms | 7,5 ms | 10,5 ms |
| `initialize`, kein Dienst (3 Läufe: 9,0 / 9,1 / 10,0 ms) | — | 9,1 ms | 9,0 ms | 10,0 ms |

**Lesart.** Beides ist dieselbe Zahl, und das ist der Entwurf und kein Zufall:
`bridge.Run` bietet die fünf Werkzeuge aus `internal/mcptools` selbst an und
stößt den Dienst in einer Goroutine an (`go func() { ensure(...) }()` in
`bridge.go`), also sitzt nie ein Start im Handschlag des Wirts. Ein Wirt sieht
einen antwortenden Server nach etwa 9 ms, ob es einen Dienst gibt oder nicht —
das ist der Startboden der Brücke plus ein Umlauf über ihre Leitungen. Den
kalten Preis zahlt stattdessen der erste `tools/call`, siehe 4.

### 4. Ein `brain_search` über die Brücke gegen die Kommandozeile

**Methode.** Dieselbe Sonde, dasselbe Kratz-Zustandsverzeichnis. Nach dem
Handschlag schickt sie einen `tools/call` für `brain_search` und stempelt die
Antwort; die Kommandozeile ist
`loomux brain search latenz --profile keyword -n 5 --channel local`, mit
`Measure-Command` gemessen. Beide Seiten nageln `profile`, `n` und `channel`
fest, weil die beiden Fronten verschieden zurückfallen (`n` ist über MCP 10 und
auf der Kommandozeile 5) und weil `keyword` das eine Profil ist, dessen warme
Streuung eine Millisekunde nicht begräbt: der Eintrag vom 2026-09-16 19:10 zeigt
`fast` mit 236–373 ms. Je 21 Läufe, der erste gesondert ausgewiesen. Der
qmd-Dämon auf Port 8765 lief durchgehend warm; fünf Verbindungen lagen auf ihm.

| Fall | erster Lauf | warmer Median | warm min | warm max |
|---|---:|---:|---:|---:|
| `brain_search` über die Brücke, Dienst läuft | 55,5 ms | 49,5 ms | 44,5 ms | 61,0 ms |
| `loomux brain search`, direkt | 61,5 ms | 44,5 ms | 37,5 ms | 60,7 ms |
| `brain_search` über die Brücke, kein Dienst (3 Läufe) | — | 310,1 ms | 310,0 ms | 310,2 ms |
| der Dienst meldet sich nach entkoppeltem Start (3 Läufe) | — | 41,9 ms | 41,3 ms | 43,1 ms |

**Lesart.**

1. **Die zwei Sprünge kosten 5 ms von Ende zu Ende und 11–13 ms Arbeit.**
   Der Aufruf über die Brücke liegt bei 49,5 ms gegen 44,5 ms der
   Kommandozeile, 5,0 ms mehr, bei überlappenden warmen Spannen (44,5–61,0 gegen
   37,5–60,7). Die Kommandozeile zahlt aber einen Prozessstart, den der
   Brückenaufruf nicht zahlt; die nackte Antwort sind also 44,5 ms abzüglich des
   Startbodens, und die zwei Sprünge — JSON-RPC über die Leitungen des Wirts,
   dann HTTP mit Bearer-Token zum Dienst — sind die Differenz. **Welcher Boden
   abzuziehen ist, ist nicht frei vom Messgerät.** Mit demselben
   `Measure-Command` wie die 44,5 ms genommen, ist der Boden 8,4 ms (Messung 1)
   und die Sprünge kosten 13,4 ms; mit `dev bench-hooks` genommen, das den
   Prozess selbst startet, ist er 6,4 ms (Messung 2) und die Sprünge kosten
   11,4 ms. Die ehrliche Angabe ist die Spanne: **11–13 ms**, und keine
   Subtraktion über zwei Messgeräte hinweg ist enger. So oder so ist es eine
   Millisekundenzahl gegen eine Antwort, die qmd beherrscht.
2. **Ein kalter Dienst kostet 260 ms, und 250 davon sind ein Abfrageintervall,
   kein Start.** Die drei kalten Läufe sind 310,0, 310,2 und 310,1 ms — eine
   Spanne von 0,2 ms, die Signatur eines gerasterten Wartens und nicht von
   Arbeit. Der Dienst selbst steht und hat `serve.json` 41,3–43,1 ms nach einem
   entkoppelten Start geschrieben. Worauf die Brücke wartet, ist
   `waitForService`, und das fragt im Takt `StartTick = 250 ms`
   (`internal/bridge/connect.go`): ein Dienst, der nach 42 ms bereit ist, wird
   erst nach 250 ms bemerkt. **Das ist der billigste offene Hebel der Stufe:**
   ein kürzerer erster Takt oder ein sich verlangsamender nähme dem ersten
   Aufruf nach einem Kaltstart etwa 200 ms, ohne sonst etwas anzufassen. Es ist
   kein Mangel — die 250 ms sind mit Absicht aus dem qmd-Handschlag übernommen,
   damit es im Projekt einen Warterhythmus gibt — und es wird hier nicht
   geändert.
3. **Die Maschine muss sich erst setzen.** Ein früherer Satz von zehn warmen
   Läufen, unmittelbar nach dem allerersten Kaltstart genommen, ergab
   Handschläge von 20–118 ms und Aufrufe von 101–161 ms. Die Tabellen oben sind
   der gesetzte Zustand, gemessen, nachdem qmd einmal geantwortet hatte. Der
   frühere Satz steht hier, weil er zeigt, wie die erste Minute einer Sitzung
   aussieht, nicht weil er etwas misst.
## 2026-09-18 19:30 - Antwortzeit von graph ask und die Beiakte

Antwortzeit von `loomux graph ask "write barrier refuse" --limit 8 --no-refresh`
auf diesem Repository (267 Dateien, 2.982 Knoten, 9.637 Kanten) im Vergleich:
warmer Pfad mit der Beiakte `ask-index.json` gegen Abfrage ohne Beiakte (nur
Namen und Pfade) sowie Kaltstart.

### Messungen

| Fall | Wert | Befehl |
|---|---:|---|
| `graph ask`, warm mit Beiakte (10 Läufe, Median) | 47,6 ms (Spanne 46,5 - 59,2 ms) | `./bin/loomux.exe graph ask "write barrier refuse" --limit 8 --no-refresh` |
| `graph ask`, warm ohne Beiakte (10 Läufe, Median) | 37,5 ms (Spanne 35,6 - 44,1 ms) | (bei entfernter `ask-index.json`) `./bin/loomux.exe graph ask "write barrier refuse" --limit 8 --no-refresh` |
| `graph ask`, kalt (frischer Prozess, Graph und Beiakte im Cache) | 52,7 ms | `./bin/loomux.exe graph ask "write barrier refuse" --limit 8 --no-refresh` |

### Einordnung

1. **Kosten und Nutzen der Beiakte bei 3.000 Knoten.**
   Warme Anfragen mit Beiakte benötigen ~48 ms; ohne Beiakte (Matching nur auf Namen
   und Pfaden ohne invertierten Rumpfindex) liegen sie bei ~37 ms. Das Deserialisieren
   des 1-MB-JSON-Bestands von `ask-index.json` kostet ~10-12 ms. Bei einem Projekt
   dieser Größe (~3.000 Knoten) ist das Auswerten der Namen im Speicher so schnell,
   dass die Ladezeit der Beiakte die Ersparnis übersteigt.
2. **Warum die Beiakte dennoch existiert.**
   Wie in der Spezifikation und der Graft-Referenz festgehalten, wird das erneute
   Extrahieren aller Funktionsrümpfe ab etwa 30.000 Knoten zu langsam (Graft verzeichnete
   bei dieser Größe ~45 % Ersparnis durch den Index). Die Beiakte skaliert auf große
   Codebasen, bei denen ein voller Rumpf-Scan das interaktive Zeitbudget sprengen würde.
   Dieser Befund wird hier ehrlich als Merkmal der aktuellen Projektgröße festgehalten,
   statt künstlich geschönt zu werden.


## 2026-09-18 21:20 - Eine sortierte Term-Reihenfolge je Abfrage statt dreier je Dokument

### Was gemessen wurde

`ask.Run` über einem synthetischen Graphen aus 3.000 Knoten und 2.999 Kanten mit
einer fünfwortigen Abfrage, vor und nach dem Umzug der Term-Reihenfolge aus dem
Dokument-Scoring (`lexical` rief `overlap` zweimal und `bm25` einmal, jeder
sortierte dieselben Begriffe erneut) in ein `newQuestion` je Abfrage.
Wegwerf-Benchmark, nicht im Baum behalten, `-benchmem -count=5` auf der
Referenzmaschine (AMD Ryzen 7 9800X3D, Windows x86_64).

### Messwerte

| Fall | ns/op (Median aus 5) | B/op (Median aus 5) | allocs/op |
|---|---:|---:|---:|
| Ausgangsstand, Reihenfolge je Dokument | 8.318.985 (Spanne 7,49 - 8,64 ms) | 3.881.243 | 18.167 |
| Änderung, eine Reihenfolge je Abfrage | 8.510.965 (Spanne 7,98 - 9,58 ms) | 3.148.879 | 9.167 |

Der CLI-Weg wurde ebenfalls gemessen, 10 warme Läufe von
`graph ask "how does the write barrier decide what to refuse and why" --limit 5`
auf diesem Repository: 77 ms Median vorher, 79,5 ms nachher. Dort dominiert der
Prozessstart, und der Unterschied ist Rauschen.

### Lesart

1. **Die Zahl der Allokationen halbiert sich, die Zeit bewegt sich nicht.**
   18.167 -> 9.167 Allokationen je Abfrage und 19 % weniger Bytes, während die
   Uhr innerhalb der Lauf-zu-Lauf-Streuung von +-1 ms bleibt. Vier Strings zu
   sortieren ist billig; es 9.000-mal zu tun, ist nur im Allokator messbar,
   nicht auf der Uhr.
2. **Verbucht als entfernte Doppelarbeit, nicht als Beschleunigung.** Bei 3.000
   Knoten ist kein Zeitgewinn zu behaupten. Ob aus der Allokationsersparnis bei
   30.000 Knoten ein Zeitgewinn wird, ist ungeprüft und darf nicht angenommen
   werden.


## 2026-09-19 00:15 - Die Beiaktenprüfung, die die Frischesonde jetzt macht

### Was gemessen wurde

`loomux graph ask` auf einem sauberen Baum, wo die Frischeakte keine Abweichung
meldet und die Sonde ohne Neubau zurückkehrt. Nur diesen Weg berührt die
Änderung: `EnsureFresh` ruft jetzt `lexicon.Usable`, ein `open` und eine
Teillesung der `ask-index.json`, dekodiert bis zum Feld `version`, bevor es
früh zurückkehren darf.

Beide Binaries aus der Quelle an getrennte Pfade gebaut, `86fa192` (v1.1.0) als
Grundstand und `f160d73` samt Arbeitsstand dieses Zweigs als Änderung, gegen
dieselbe Wurzel und denselben Graphenstand gemessen: ein Checkout dieses
Repositories auf `86fa192`, 282 Dateien, 3.073 Knoten, 9.884 Kanten, Beiakte auf
der Platte. Anfrage `"retry backoff" --limit 1`, drei Aufwärmläufe verworfen,
dann 10 Läufe mit `Measure-Command` auf der Referenzmaschine (AMD Ryzen 7
9800X3D, Windows x86_64).

### Messwerte

| Fall | Median | Min | Max |
|---|---:|---:|---:|
| Grundstand, saubere Akte genügt | 51,2 ms | 49,1 ms | 53,6 ms |
| Änderung, saubere Akte plus Beiaktenversion | 49,9 ms | 48,9 ms | 53,1 ms |

### Lesart

1. **Die zusätzliche Lesung zeigt sich nicht.** Die Änderung misst 1,3 ms
   *unter* dem Grundstand, was innerhalb der Streuung beider Reihen liegt (die
   Bereiche überlappen fast vollständig) und damit Rauschen ist, kein Gewinn.
   Die Kosten sind ein `open` und ein paar hundert gepufferte Bytes gegen einen
   50-ms-Prozess, dessen Zeit von Start und Graphenlesung bestimmt wird.
2. **Einen kalten Fall gibt es hier nicht zu messen.** Eine kalte Anfrage hat
   keinen brauchbaren Graphenstand und baut neu; der Bau liest und hasht jede
   Datei und brauchte auf dieser Wurzel 283 ms. Die eine zusätzliche Lesung
   liegt bauartbedingt auf dem warmen Weg und wird auf dem kalten nicht
   erreicht.
3. **`Usable` ist nicht `Read`.** Es dekodiert bis zum Feld `version` und hört
   auf. Das ganzdateiige `Read` zu messen hätte eine andere und größere Zahl
   ergeben; genau dafür existiert die Prüfung als eigene Funktion.


## 2026-09-19 00:31 — `loomux dev bench` an loomux und am Open-Source-Korpus

Repo `loomux`, Zweig `open-source-matrix`, `loomux dev bench --dir . --warm 3`
nach dem Korpuslauf `--corpus docs/de/open-source-matrix.md --languages 25
--warm 3`. Jeder Hook bekommt eine Claude-Code-Nutzlast für einen Edit an
`cmd/loomux/main.go`, post-tool-use fährt also seine echten Lanes.
Referenzmaschine (AMD Ryzen 7 9800X3D, Windows x86_64).

### loomux

| Komponente | Kalt | Warmer Median | Warm Min | Warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| pre-tool-use | 11,1 ms | 9,0 ms | 8,5 ms | 11,0 ms | 0 |
| post-tool-use | 557,6 ms | 509,4 ms | 507,1 ms | 530,0 ms | 0 |
| graph build | 259,8 ms | 252,7 ms | 250,1 ms | 293,4 ms | 0 |

### Korpus

243 Repositorys aus 25 Sprachen, eines übersprungen
(`membraneframework/membrane_core`: ein `|` im Pfad lässt sich unter Windows
nicht auschecken). post-tool-use endete in 137 Repositorys mit 0 und in 95 mit
2; 11 hatten keine Beispieldatei. Details je Repository: [Open-Source
Benchmark-Matrix](benchmarks/matrix.md).

### Lesart

1. **post-tool-use ist der Preis des Edits, und der sind die Lanes.** Rund
   0,5 s bei loomux sind `go vet ./...` auf warmem Build-Cache; der Hook selbst
   liegt im Bereich von pre-tool-use. Eine frühere Pilotmessung dieses
   Werkzeugs nannte 11,5 ms für post-tool-use; jener Lauf schickte keine
   Nutzlast, es lief also keine Lane, und seine Zahlen sind verworfen.
2. **Exit 2 heißt: loomux blockiert, nicht: der Benchmark scheitert.** Von Hand
   geprüft: `go vet` findet Befunde in gorm, `ruff` in celery. Ob ruff dort die
   Konfiguration des Repositorys selbst benutzt, ist nicht geprüft.
3. **Der Baseline-Speedup von 1,1x bei loomux vergleicht loomux mit sich
   selbst**: Die `.claude/settings.json` dieses Repositorys ruft dasselbe
   Binary.

## 2026-09-19 00:40 - Stufe G3: die Startschwelle, und graph_find_code über die Brücke gegen graph ask

### Was gemessen wurde

Zweierlei. **Die Kontrolle:** die Startschwelle (`loomux --version`) und die
Binärgröße des Ausgangsstands `11222c8` gegen die Änderung `c25575f` (HEAD von
`code-g3`), beide mit `go build -o … ./cmd/loomux` in ein Scratch-Verzeichnis
gebaut, der Ausgangsstand aus einem abgelösten Worktree, der danach entfernt
wurde. G3 linkt nichts Neues — `extract/golang` hängt seit G2a über
`internal/cli` im Binary —, erwartet war also Gleichstand im Rauschen.
`Measure-Command` in PowerShell, je Durchgang ein erster Lauf und 20 warme, in
drei Durchgängen: Durchgang 1 nur der Ausgangsstand, direkt nach seinem Bau;
Durchgang 2 nur die Änderung, direkt nach ihrem Bau; Durchgang 3 beide Binaries
nacheinander. **Kalt und warm der ersten Tabelle stammen aus verschiedenen
Durchgängen:** kalt ist der erste Lauf nach dem Bau (Durchgang 1 für den
Ausgangsstand, Durchgang 2 für die Änderung), warm ist Durchgang 3. **Die neue
Zahl:** die Antwortzeit von `graph_find_code` und
`graph_check_freshness` über `loomux mcp` gegen `loomux graph ask` und
`graph check` auf der Kommandozeile.

Der Bereich war der Worktree `code-g3` auf HEAD, Scope `project/loomux`, sein
Graph einmal mit `graph build --root <worktree>` gebaut (339 Dateien, 3.719
Knoten, 11.833 Kanten). Jeder Befehl lief mit `LOOMUX_STATE_DIR` auf einem
isolierten Scratch-Zustandsverzeichnis, dessen `registry.toml` nur diesen
Bereich enthält; die Brücke startete also ihren eigenen Dienst und traf nie den
des Nutzers (eine neuere Brücke ersetzt einen älteren laufenden Dienst). Die
MCP-Seite ist ein Wegwerf-Client in Go außerhalb des Baums
(`mcp.CommandTransport` über `loomux mcp`), der jeden `tools/call` nach dem
Handschlag mit `time.Since` misst: 11 Aufrufe je Sitzung, der erste getrennt,
der Median der übrigen zehn als warm. Die Kommandozeile ist `Measure-Command`,
ein erster Lauf und zehn warme. Danach `serve stop` mit demselben
Zustandsverzeichnis; kein loomux-Prozess blieb zurück.

### Messwerte

| Fall | kalt (1. Lauf) | Median warm | warm min | warm max |
|---|---:|---:|---:|---:|
| Ausgangsstand `11222c8`: `loomux --version` (20 Läufe) | 48,5 ms | 8,0 ms | 7,7 ms | 8,6 ms |
| Änderung `c25575f`: `loomux --version` (20 Läufe) | 48,6 ms | 8,0 ms | 7,7 ms | 11,4 ms |

Die warmen Mediane der anderen Durchgänge: Ausgangsstand 7,9 ms in Durchgang 1
(Spanne 7,6–10,1 ms), Änderung 8,5 ms in Durchgang 2 (Spanne 7,9–9,5 ms). Die
ersten Läufe von Durchgang 3 lagen bei 15,2 ms (Ausgangsstand) und 9,6 ms
(Änderung); sie sind nicht kalt, denn jedes Binary war vorher schon gelaufen.
Durchgang 3 steht als warm in der Tabelle, weil er als einziger beide Binaries
in einem Zug gemessen hat, im selben Maschinenzustand; die Durchgänge 1 und 2
liefen getrennt, zu verschiedenen Zeitpunkten.

Binärgröße: 17.839.616 Bytes vorher, 17.863.680 Bytes nachher (+24.064 Bytes,
+0,13 %).

| Fall | erster Lauf / Aufruf | Median warm (10) | warm min | warm max |
|---|---:|---:|---:|---:|
| `graph ask "run" --root <worktree>` (Limit 8, ohne Quelltext) | 69,6 ms | 57,6 ms | 55,9 ms | 62,4 ms |
| `graph ask "run" --limit 5 --source --root <worktree>` (die MCP-Vorgaben) | 58,4 ms | 58,6 ms | 56,9 ms | 62,6 ms |
| `graph_find_code` `{"scope": "project/loomux", "query": "run"}`, Dienst von dieser Brücke gestartet | 342,6 ms | 62,2 ms | 59,4 ms | 80,4 ms |
| `graph_find_code`, dasselbe, zweite Sitzung gegen den laufenden Dienst | 88,6 ms | 67,8 ms | 63,2 ms | 79,4 ms |
| `graph check --root <worktree>` | 104,3 ms | 104,1 ms | 99,6 ms | 109,3 ms |
| `graph_check_freshness` `{"scope": "project/loomux"}`, laufender Dienst | 122,7 ms | 96,3 ms | 93,6 ms | 117,2 ms |

Der Handschlag (`Connect`, samt Prozessstart der Brücke) dauerte in den drei
Sitzungen 9,5, 8,5 und 8,0 ms. Alle Antworten hatten `isError: false`; die
Prüfung meldete jedes Mal `OK`.

### Lesart

1. **Die Kontrolle hält; die Lauf-zu-Lauf-Streuung, auf der sie steht, ist
   0,1–0,5 ms.** Der warme Median desselben Binarys bewegte sich zwischen den
   Durchgängen um 0,1 ms (Ausgangsstand, 7,9 -> 8,0 ms) und 0,5 ms (Änderung,
   8,5 -> 8,0 ms). Ausgangsstand und Änderung liegen in Durchgang 3, in dem
   beide in einem Zug liefen, 0,0 ms auseinander und über die Durchgänge 1 und
   2 0,6 ms — nicht mehr als diese beiden Verschiebungen zusammen. Die kalten
   Läufe liegen 0,1 ms auseinander, und das Binary ist 24 KB größer für zwei
   Handler und zwei Werkzeugdefinitionen. G3 hat die Startschwelle nicht über
   das hinaus bewegt, was die Durchgänge von selbst verschieben.
2. **Über die Brücke braucht `graph_find_code` 11,6 ms mehr als seine nackte
   Antwort, und dieser Eintrag weiß nicht, warum.** Die beiden Spalten messen
   nicht dasselbe: die Kommandozeile enthält einen Prozessstart, der MCP-Client
   misst einen Aufruf auf offener Sitzung. Zieht man die Schwelle von 8,0 ms
   von der gleich arbeitenden Kommandozeile (58,6 ms) ab, bleiben 50,6 ms; die
   62,2 ms der Brücke liegen 11,6 ms darüber. Die Spanne der 67,8 ms der zweiten
   Sitzung überlappt die der ersten. Der Dienst liest Graph und Beiakte je
   Aufruf und behält nichts zwischen Aufrufen; ein warmer Dienst ist keine
   zwischengespeicherte Antwort.
3. **Dieselbe Rechnung für die Driftprüfung ergibt 0,2 ms, die beiden
   Differenzen widersprechen sich also.** 96,3 ms über die Brücke gegen
   104,1 − 8,0 = 96,1 ms nackt. Beide Aufrufe nehmen dieselben zwei Sprünge
   (JSON-RPC über die Pipes, HTTP zum Dienst); die Sprünge allein können nicht
   zugleich 11,6 ms und 0,2 ms kosten. Die Ursache der 11,6 ms ist ungemessen.
   Unbestätigte Kandidaten: die Antwort von `graph_find_code` trägt den
   eingefügten Quelltext von fünf Treffern durch beide Sprünge, die der Prüfung
   ist eine Zeile, und die Rechnung mischt zwei Instrumente
   (`Measure-Command` gegen `time.Since`). Die eigene Streuung der Prüfung
   (93,6–117,2 ms) ist zudem breiter als beide Differenzen.
4. **Der erste Aufruf nach einem Kaltstart trägt wieder den Abfragetakt.**
   342,6 ms enthalten dieselbe Wartezeit von 250 ms, die der Eintrag vom
   2026-09-18 15:30 gefunden hat (dort 310 ms, samt Aufruf): die Brücke fragt im
   Takt `StartTick = 250 ms` nach dem Dienst. 250 ms plus ein warmer Aufruf
   (62,2 ms) erklären etwa 312 ms; die übrigen ~30 ms sind eine einzelne,
   nicht wiederholte Probe und werden hier nicht zerlegt. Eine frische Sitzung
   gegen einen laufenden Dienst zahlt beim ersten Aufruf 88,6 ms, etwa 20 ms
   über warm.

## 2026-09-19 08:31 — check und post-edit der Stufe 2a, Lanes aus den Presets

Repository `loomux`, Worktree `.claude/worktrees/fusion-migration-teil-2-79865c`,
Branch `claude/fusion-migration-teil-2-79865c` auf `c2e640c`. Stufe 2a ersetzt die
fest verdrahteten post-edit-Lanes durch Lanes, die `[verify]` und die
eingebetteten Presets auslegen, und bringt `loomux check`. `c2e640c` benennt
Läufe in UTC (siehe Lesart 2); ein erster Durchgang um 08:26 auf `2aceea1`, vor
diesem Commit, hat die Last gefunden, die er entfernt.

**Ziel.** Zeigen, was `check` und post-edit jetzt kosten, post-edit gegen seine
Basis (`master` `86fa192`, v1.1.0, fest verdrahtete Lanes) und gegen den
1a-Zielwert von 72 ms; und zeigen, dass die Presets beim ersten Gebrauch geparst
werden, nicht beim Start.

**Methode.** `bin/loomux.exe dev bench-hooks -n 20 testdata/bench/2a-check.json`,
ein Durchgang, je Fall ein kalter Lauf und 20 warme. `change.exe` ist aus
`c2e640c` gebaut, `base.exe` aus `86fa192` in einem Wegwerf-Worktree, beide mit
Go 1.27, kopiert nach `%TEMP%\loomux-2a-bench`. Die Welt ist eine Kopie von
`testdata/cases/2a-worlds/go-only` im selben Verzeichnis (`check precommit` legt
darin `.loomux/state/cover` an). Jedes Werkzeug ist das Faketool
(`internal/dev/faketool/_faketool`, gebaut als `go.exe`, `gofmt.exe`, `uv.exe`,
`uvx.exe`) vorn auf dem `PATH` und antwortet über `LOOMUX_FAKE_TOOL_FIXTURE` aus
der `faketool.json` der Welt; die Lanes messen also loomux und einen
Prozessstart, nicht `go vet`. Nutzlast: ein `Edit` auf `a.go` der Welt, absolut
benannt, wie Claude es benennt. Die Falldatei nennt die Pfade dieser Maschine
(`C:/Users/me/AppData/Local/Temp/loomux-2a-bench/…`), wie schon
`1a-hooks.json`. Vor der Messung liefen beide Binaries einmal gegen ein Fixture,
dessen `go` mit 1 endet: Beide blockierten mit 2, keines überspringt seine Lanes
also still.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| check-precommit (Änderung) | 45,2 ms | 16,5 ms | 15,1 ms | 18,5 ms | [1] |
| check-show (Änderung: Laden, Presets, Plan, kein Kind) | 9,2 ms | 7,9 ms | 7,0 ms | 9,0 ms | [0] |
| post-edit-go (Änderung: Lanes aus den Presets) | 17,0 ms | 15,9 ms | 15,0 ms | 18,4 ms | [0] |
| post-edit-go (Basis 86fa192: fest verdrahtete Lanes) | 31,5 ms | 29,2 ms | 27,0 ms | 37,3 ms | [0] |
| loomux version (Änderung, Startboden) | 7,7 ms | 6,5 ms | 6,0 ms | 7,0 ms | [0] |
| loomux version (Basis 86fa192, Startboden) | 8,5 ms | 6,3 ms | 6,0 ms | 7,0 ms | [0] |

Der erste Durchgang, 08:26, dieselbe Falldatei und derselbe Aufbau, `change.exe`
aus `2aceea1` gebaut (Lauf-ID in lokaler Zeit):

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| check-precommit (2aceea1) | 63,8 ms | 34,1 ms | 33,1 ms | 39,5 ms | [1] |
| check-show (2aceea1) | 26,5 ms | 25,1 ms | 24,7 ms | 27,0 ms | [0] |
| post-edit-go (2aceea1) | 36,5 ms | 33,0 ms | 32,0 ms | 35,9 ms | [0] |
| post-edit-go (Basis 86fa192) | 32,0 ms | 27,5 ms | 26,0 ms | 39,5 ms | [0] |
| loomux version (2aceea1) | 7,5 ms | 6,0 ms | 6,0 ms | 6,5 ms | [0] |
| loomux version (Basis 86fa192) | 7,9 ms | 6,0 ms | 5,6 ms | 7,5 ms | [0] |

Der Parse der Presets allein (`BenchmarkLoadPresets` in
`internal/verify/presets_test.go`, `parsePresets(presetsText)`):

```
$ go test ./internal/verify/ -bench LoadPresets -run '^$' -benchmem -count 5
BenchmarkLoadPresets-16    	    7468	    135381 ns/op	  159596 B/op	    1757 allocs/op
BenchmarkLoadPresets-16    	    9241	    135440 ns/op	  159593 B/op	    1757 allocs/op
BenchmarkLoadPresets-16    	    9342	    139665 ns/op	  159593 B/op	    1757 allocs/op
BenchmarkLoadPresets-16    	    7710	    146760 ns/op	  159593 B/op	    1757 allocs/op
BenchmarkLoadPresets-16    	    8348	    147377 ns/op	  159593 B/op	    1757 allocs/op
```

Der Start-Trace, drei Läufe auf `c2e640c`:

```
$ GODEBUG=inittrace=1 bin/loomux.exe version 2>&1 | grep -E 'verify|child'
init github.com/xidus90/loomux/internal/verify/commit @1.5 ms, 0 ms clock, 4416 bytes, 16 allocs
init github.com/xidus90/loomux/internal/verify @2.5 ms, 0 ms clock, 88 bytes, 2 allocs
init github.com/xidus90/loomux/internal/verify/commit @1.4 ms, 0 ms clock, 4416 bytes, 16 allocs
init github.com/xidus90/loomux/internal/verify @2.4 ms, 0 ms clock, 88 bytes, 2 allocs
init github.com/xidus90/loomux/internal/verify/commit @2.0 ms, 0 ms clock, 4416 bytes, 16 allocs
init github.com/xidus90/loomux/internal/verify @3.0 ms, 0 ms clock, 88 bytes, 2 allocs
```

### Lesart

1. **post-edit liegt unter seiner Basis und weit unter dem 1a-Zielwert.**
   15,9 ms warm gegen 29,2 ms für die fest verdrahteten Lanes von `86fa192`
   (13,3 ms weniger, getrennte warme Spannen 15,0–18,4 gegen 27,0–37,3) und gegen
   72 ms. Kalt sind es 17,0 ms gegen 31,5 ms. Beide Startböden liegen bei
   6,3–6,5 ms.
2. **Die lokale Zeitzone war der größte Teil der Eigenzeit, und die Lauf-ID hat
   sie geladen.** Im ersten Durchgang lag `check all --show`, das kein Kind
   startet, 19,1 ms über seinem Boden, und post-edit war 5,5 ms langsamer als die
   Basis. `verify.NewRunID` formatierte `time.Now()` in lokaler Zeit, und Windows
   lädt die Zone beim ersten Gebrauch — die rund 18 ms, die der Eintrag vom
   2026-09-17 vom Startpfad genommen hat, stattdessen zur Laufzeit bezahlt.
   `c2e640c` formatiert `now.UTC()`: `check all --show` fällt von 25,1 auf
   7,9 ms (1,4 ms über dem Boden), post-edit von 33,0 auf 15,9 ms,
   `check precommit` von 34,1 auf 16,5 ms. Die Namen der Cover-Dateien tragen
   jetzt die UTC-Zeit.
3. **Die Presets kosten 0,14 ms.** 135–147 µs und 1.757 Allokationen je Parse,
   einmal je Prozess beim ersten Gebrauch bezahlt; das ist ein kleiner Teil
   dessen, was `check all --show` noch über dem Boden braucht, und kein Hebel.
4. **Beim Start wird nichts geparst.** Die `verify`-Zeile ist die Closure von
   `sync.OnceValues`: 0 ms Uhrzeit, 88 Bytes, 2 Allokationen. `@2,4–3,0 ms` ist
   der Abstand vom Prozessstart, zu dem dieser Init lief, nicht seine Dauer; die
   Dauer steht in der Spalte `clock`. `verify/commit` (16 Allokationen, 0 ms)
   sind nicht die Presets.
5. **`check precommit` endet mit 1, weil die Welt so gebaut ist.** Die
   Coverage-Lane liest ein Profil, das der messende `go test` an einen Pfad mit
   der Lauf-ID schreiben soll; das eigenständige Faketool kann diesen Pfad nicht
   kennen, also scheitert die Lane sofort mit „the measuring run did not write
   it“. Lint und Test liefen (`ok`), Typen gibt es für Go nicht; die 16,5 ms sind
   der Pfad von loomux mit allen gestarteten Lanes, nicht die Laufzeit eines
   scheiternden Werkzeugs.

## 2026-09-20 02:20 — Das Stopp-Tor und die Subagentenhooks der Stufe 2c

Repository `loomux`, Worktree `.claude/worktrees/github-versioning-releases-cli-ca4f58`,
Branch `sdd-2c` auf `745e301`. Windows 11, AMD Ryzen 7 9800X3D (16 Threads),
Go 1.27, `bin/loomux.exe` aus diesem Baum gebaut.

**Ziel.** Zeigen, was `hook stop` an einem Rundenende kostet, das nichts Neues
findet — der Weg, der an jedem Rundenende läuft und kein Werkzeug startet —,
und was die beiden Subagentenhooks kosten, die `git ls-remote` sind und wenig
sonst. Der Zielwert des Plans für den Leerweg liegt bei etwa 300 ms auf diesem
Repository.

**Methode.** `bin/loomux.exe dev bench-hooks -n 20 testdata/bench/2c-hooks.json`,
je Fall ein kalter Lauf und 20 warme. Zwei Welten liegen in
`%TEMP%\loomux-2c-bench` und werden von `cases.BuildGitWorld` aus den
`git.toml`-Erklärungen in `testdata/bench/2c-worlds/` gebaut — `dev bench-hooks`
baut keine Welt, also rief ein Wegwerf-`main` unter `internal/dev/_benchworld/`
`cases.StageWorld(src, dst)` und danach `cases.BuildGitWorld(dst)` und wurde
wieder gelöscht: `clean`, ein
Go-Modul aus drei Dateien, dessen Arbeitsbaum sein letzter Commit ist und dessen
`origin` das bare `.origin.git` daneben ist, und `dirty`, dasselbe Modul mit
einer nicht eingecheckten `b.go`. Die Nutzlasten sind `stop.json`
(`hook_event_name` `Stop` und `session_id`) und `subagent.json`
(`hook_event_name` `SubagentStart`, `session_id`, `agent_id` und `agent_type`)
im selben Verzeichnis; `subagent-stop` bekam dieselbe `subagent.json`, was
geht, weil kein Hook den Ereignisnamen liest. Jedes Werkzeug ist das Faketool
(`internal/dev/faketool/_faketool`, gebaut als `go.exe`, `gofmt.exe`, `uv.exe`,
`uvx.exe`) vorn auf dem `PATH` und antwortet über `LOOMUX_FAKE_TOOL_FIXTURE` aus
`dirty/faketool.json`. Der Kettenfall läuft im Modus `seq` mit einem Schritt,
der die Zustandsdatei der Sitzung vor dem Tor löscht: Nach einem Durchgang merkt
sich das Tor den grünen Baum, und jeder warme Lauf nähme sonst den Leerweg; nach
einem Block ließe die Aufgeberegel jeden vierten Lauf durch. Das Zurücksetzen
wird einzeln gemessen, damit es abgezogen werden kann.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| stop-unchanged (kleine Welt, sauberer Baum) | 121,3 ms | 121,3 ms | 114,7 ms | 169,4 ms | [0] |
| stop-fake-chain (kleine Welt, geänderter Baum, Faketool) inkl. Zustandsreset | 159,1 ms | 143,8 ms | 139,2 ms | 154,1 ms | [0 2] |
| nur Zustandsreset (Kontrolle zum Kettenfall) | 11,0 ms | 10,0 ms | 9,5 ms | 11,0 ms | [0] |
| subagent-start (kleine Welt, lokales Bare-Remote) | 105,9 ms | 101,4 ms | 97,0 ms | 218,0 ms | [0] |
| subagent-start + subagent-stop (kleine Welt, lokales Bare-Remote) | 200,6 ms | 201,6 ms | 193,5 ms | 215,1 ms | [0 0] |
| git rev-parse HEAD (ein Git-Prozess, kleine Welt) | 17,0 ms | 13,0 ms | 12,0 ms | 16,3 ms | [0] |
| git ls-remote origin (lokales Bare-Remote) | 37,1 ms | 36,8 ms | 35,5 ms | 39,7 ms | [0] |
| git ls-remote origin (GitHub, dieser Worktree) | 991,5 ms | 1017,1 ms | 946,6 ms | 1506,5 ms | [0] |
| subagent-start (dieser Worktree, GitHub-Remote) | 1008,0 ms | 1038,7 ms | 997,0 ms | 1098,8 ms | [0] |
| loomux version (Startschwelle) | 8,5 ms | 6,5 ms | 6,0 ms | 12,5 ms | [0] |

Das Tor auf **diesem** Repository (7.341 verfolgte Dateien), gemessen in einem
ersten Durchgang um 02:05, bevor diese Aufgabe eine Datei geschrieben hatte: Der
Arbeitsbaum war sauber, und das Tor nahm seinen Leerweg. Der Fall steht in
`2c-hooks.json` und wiederholt sich, sobald dieser Eintrag eingecheckt ist:

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| stop-unchanged (dieser Worktree, sauberer Baum, 7.341 Dateien) | 176,1 ms | 169,5 ms | 164,4 ms | 178,0 ms | [0] |
| git ls-remote origin (GitHub, dieser Worktree) | 992,7 ms | 951,2 ms | 912,4 ms | 1048,3 ms | [0] |
| subagent-start (dieser Worktree, GitHub-Remote) | 1072,8 ms | 1035,2 ms | 997,4 ms | 1085,9 ms | [0] |
| subagent-start + subagent-stop (dieser Worktree, GitHub-Remote) | 2059,0 ms | 2068,6 ms | 2027,5 ms | 2206,0 ms | [0 0] |
| loomux version (Startschwelle) | 8,5 ms | 6,5 ms | 6,0 ms | 7,3 ms | [0] |

Es wiederholt sich: Die ganze Falldatei, um 02:52 gegen den eingecheckten Baum
gelaufen, liest für diesen Fall 172,4 ms warm (167,7–217,1, kalt 190,0), und
jeder andere Fall bleibt in seiner früheren Spanne.

Der Fingerabdruck allein (`BenchmarkContentTree` in
`internal/gitwork/gitwork_test.go`, über dieses Repository):

```
$ go test ./internal/gitwork/ -bench ContentTree -run '^$' -benchmem -count 5
BenchmarkContentTree-16    	      10	 110482790 ns/op	 1440883 B/op	    2091 allocs/op
BenchmarkContentTree-16    	      10	 112377110 ns/op	 1439894 B/op	    2090 allocs/op
BenchmarkContentTree-16    	      10	 114720320 ns/op	 1439653 B/op	    2088 allocs/op
BenchmarkContentTree-16    	      10	 107556430 ns/op	 1438593 B/op	    2086 allocs/op
BenchmarkContentTree-16    	      10	 109411100 ns/op	 1439019 B/op	    2087 allocs/op
```

### Lesart

1. **Der Leerweg kostet auf diesem Repository 169,5 ms, deutlich unter den
   300 ms des Plans.** Er startet kein Werkzeug: 6,5 ms Prozessstart, 107–115 ms
   für den Inhaltsfingerabdruck, der Rest ist `Head` (`check-ignore`,
   `rev-parse --is-inside-work-tree`, `rev-parse HEAD^{commit}`) und `TreeOf`
   für den Baum der Basis — acht Git-Prozesse insgesamt, vier davon in
   `ContentTree` (`rev-parse --git-path index`, `add -A`, `rm --cached`,
   `write-tree`).
2. **Das Tor bezahlt acht Git-Starts und einen Inhaltsanteil, der mitwächst.**
   Ein Git-Prozess in der kleinen Welt kostet 13,0 ms warm, oben als
   Kontrollfall gemessen. Acht davon sind 104 ms; mit den 6,5 ms Prozessstart
   sind das 110,5 ms der 121,3 ms der kleinen Welt, die restlichen ~11 ms sind
   die Index-Arbeit über drei Dateien. Dieses Repository kostet 169,5 ms:
   derselbe Boden von ~110 ms, ~11 ms Index-Arbeit und etwa 48 ms mehr für das
   Lesen und Hashen von 7.341 Dateien. Eine erste Fassung dieses Eintrags teilte
   diesen Rest durch acht und nannte 14 ms je Prozess; der Kontrollfall misst
   13,0 ms, die Rechnung muss nicht mehr dafür einstehen. Der Boden ist für
   jedes Repository gleich, der Inhaltsanteil nicht: Zehnmal so viele Dateien
   legten rund 480 ms darauf, und eine Maschine mit langsamerem `git`-Start
   bewegt stattdessen den Boden.
3. **Die 224–245 ms im Kommentar der Funktion sind eine andere Messung, keine
   verlorene.** Sie stehen in
   `docs/.superpowers/specs/2026-09-19-loomux-stufe-2c-design.md`, in der
   Tabelle „Kosten, gemessen auf diesem Repo (7.322 Dateien, warm, Windows 11)“:
   der Index kopiert und `git add -A`, `git rm --cached` und `git write-tree`
   je aus einer Shell gestartet, um die ganze Folge herum gestoppt, ohne
   Laufzahl. Heute genau so wiederholt, fünf warme Läufe auf diesem Worktree,
   liest es 150, 137, 139, 140 und 141 ms — etwa 30 ms über
   `BenchmarkContentTree`, der dieselben vier Schritte prozessintern misst. Das
   Shell-Protokoll erklärt also 30 ms des Abstands; die übrigen ~85 ms zwischen
   damals und heute erklärt nichts, was hier gemessen wurde — dieselbe Maschine,
   dasselbe Repository, 19 Dateien mehr. Mitzunehmen sind 107–115 ms
   prozessintern, 137–150 ms aus der Shell und 176–190 ms kalt für den ganzen
   Hook.
4. **Die Subagentenhooks sind `git ls-remote`, und sonst ist nichts zu
   nennen.** Gegen ein lokales Bare-Remote kostet `subagent-start` 101,4 ms,
   davon 36,8 ms `ls-remote`; gegen GitHub über das Netz 1.038,7 ms, davon
   1.017,1 ms `ls-remote`. Das ganze Leben eines Subagenten — Start und Stopp,
   zwei Momentaufnahmen — kostet lokal 201,6 ms und gegen GitHub 2.068,6 ms. Die
   1,30–1,45 s, die die Tabelle der Entwurfs-Spec für `ls-remote origin` am
   2026-09-19 nennt — dieselbe Tabelle wie in Lesart 3 —, galten demselben
   Remote und denselben 24 Refs; zwischen 0,95 s und 1,45 s liegt das Netz,
   nicht der Code, und die Frist von 10 s ist, was das begrenzt.
5. **Die Kette selbst bringt wenig Eigenes mit.** Das Tor mit geändertem Baum
   und vier gefälschten Lanes kostet 143,8 ms einschließlich 10,0 ms
   Zustandsreset, also etwa 134 ms gegen die 121,3 ms des Leerwegs in derselben
   Welt: rund 13 ms für `detect`, die Konfiguration, den Plan und vier
   Kindprozesse. Es endet mit 2, weil die Coverage-Lane `b.go` als ungedeckt
   sieht — so ist die Welt gebaut, nicht so langsam eine Lane. Was ein echtes
   Rundenende kostet, sind die echten Werkzeuge: mit der echten Go-Werkzeugkette
   auf dem `PATH` statt des Faketools kostet `bin/loomux.exe check precommit`
   über dieselbe Bank 627,0 ms (warmer Median aus 5, kalt 641,8 ms) in der Welt
   `dirty` und 622,9 ms (warmer Median aus 10, kalt 719,0 ms) in einer Kopie von
   `testdata/cases/2a-worlds/go-only`.
6. **Ein Faketool, das nicht wirklich auf dem `PATH` steht, sieht man den Zahlen
   nicht an.** Ein erster Durchgang setzte `C:/Users/...` aus einer
   POSIX-Shell auf den `PATH`, wo der Doppelpunkt der Trenner ist: Der Eintrag
   zerfiel, die echte Go-Werkzeugkette antwortete, und die Kette las sich als
   768,9 ms, ohne dass irgendetwas auffiel. Erst `exec.LookPath` in einer Sonde
   sagte, welche `go.exe` startet. Jede Messung mit dem Faketool sollte den
   aufgelösten Pfad einmal prüfen, bevor sie zählt.

## 2026-09-22 11:42 — Stufe 3a: reconcile, reindex und area add gegen die Python-Referenz

Repository `loomux`, Worktree `.claude/worktrees/planung-von-3-c56c81`, Branch
`claude/planung-von-3-c56c81` auf `4ca3fc2` (Code wie `01c2a2a`; Task 19
fügt nur Tests hinzu). Referenz: ultra-brain `loomux-3-source` (`3cc72d2`),
gelaufen als `ultra-brain/.venv/Scripts/brain-mcp.exe`, Python 3.14.7.

**Ziel.** Die drei Messungen der Stufe: `reconcile` warm, `reindex` kalt und
warm, `area add` auf einem leeren Repo, jeweils gegen die Python-Form. Ein
Zielwert war nicht gesetzt (Spec 3a, „Messen“).

**Methode.** Keiner der beiden Befehle hat einen Bereichsfilter, beide laufen
über die ganze Registry. Gemessen wurde darum **nicht** im echten Zustand,
sondern auf Kopien: die fünf Repos der schreibbaren Bereiche samt `.git` unter
`%TEMP%\lx3a\<Welt>\repos`, die drei schreibgeschützten Bereiche im Original
(nur gelesen), eine Registry-Kopie mit den zehn Bereichen, die beide Werkzeuge
kennen (ohne `project/loomux`, das die Referenz mangels `.brain.toml`
überspringt), `%LOCALAPPDATA%\brain` kopiert. Eine Welt je Werkzeug, beide aus
derselben Vorlage. **Mit qmd** (2.8.3), aber mit `QMD_CONFIG_DIR`,
`INDEX_PATH` und `XDG_CACHE_HOME` auf die Welt umgeleitet — jede Welt beginnt
mit einem leeren qmd-Index, `reindex` ruft `qmd update` gegen ihn. Zeitmessung:
ein PEP-723-Skript, `time.perf_counter_ns` um `subprocess.run`, je Fall ein
erster Lauf und zehn warme, Median der warmen. Reihenfolge je Welt:
`reindex` (der erste Lauf ist der kalte), dann `reconcile`. `area add`: für
jeden Lauf ein frisches `git init`-Repo und ein frisches Zustandsverzeichnis
mit leerer `registry.toml` (ohne sie scheitert die Referenz, Ruling B5), nur
der Befehl gemessen. Maschine: AMD Ryzen 7 9800X3D, Go 1.27.0
`windows/amd64`.

**Was „kalt“ hier heißt.** Der erste `reindex` einer frischen Welt: leerer
qmd-Index, und bei loomux ein leeres Zustandsverzeichnis — loomux liest den
Stat-Zwischenspeicher nur aus dem eigenen Verzeichnis (Akte, Befund S5), der
Auffangdurchgang vor dem Indexlauf hasht also jede Quelle. Die Referenz findet
ihren Zwischenspeicher in der kopierten `%LOCALAPPDATA%\brain` vor. Nicht
kalt im Sinne des Dateisystem-Caches: die Kopien waren kurz vorher angelegt.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| loomux reindex (10 Bereiche) | 14983,0 ms | 4105,9 ms | 3770,6 ms | 4803,7 ms | [0] |
| brain-mcp reindex (10 Bereiche) | 37490,6 ms | 27822,7 ms | 25086,0 ms | 32346,4 ms | [0] |
| loomux reconcile (10 Bereiche) | 1083,0 ms | 962,2 ms | 924,2 ms | 1006,1 ms | [0] |
| brain-mcp reconcile (10 Bereiche) | 13087,1 ms | 12717,3 ms | 11775,6 ms | 17791,9 ms | [0] |
| loomux area add -y | 286,9 ms | 274,6 ms | 264,3 ms | 290,2 ms | [0] |
| loomux area add -y -no-reindex | 32,6 ms | 33,5 ms | 30,0 ms | 40,3 ms | [0] |
| brain-mcp init -y | 947,9 ms | 922,9 ms | 900,4 ms | 973,6 ms | [0] |

Dazu loomux allein über alle elf Bereiche (Welt mit `project/loomux`, dessen
Register nach dem ersten Lauf 2147 Quellen hält — 3064 geprüfte über elf Bereiche weniger 917 über die zehn):

| Fall | erster Lauf | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| loomux reindex (11 Bereiche) | 12381,4 ms | 6837,7 ms | 6460,2 ms | 7893,9 ms | [0] |
| loomux reconcile (11 Bereiche) | 1552,3 ms | 1385,0 ms | 1375,5 ms | 1446,8 ms | [0] |
| loomux --version (Startboden, 20 warme) | 11,0 ms | 7,6 ms | 7,3 ms | 13,3 ms | [0] |

### Lesart

1. **`reindex` warm ist 6,8-mal so schnell, kalt 2,5-mal.** 4105,9 ms gegen
   27822,7 ms, getrennte warme Spannen (3770,6–4803,7 gegen 25086,0–32346,4).
   Kalt 14983,0 ms gegen 37490,6 ms; die loomux-Zahl trägt den Auffangdurchgang,
   der mangels Zwischenspeicher jede Quelle hasht, und das erste `qmd update`
   gegen einen leeren Index.
2. **`reconcile` warm ist 13,2-mal so schnell.** 962,2 ms gegen 12717,3 ms.
   Beide Seiten hashen in den warmen Läufen nichts (`0 davon gehasht`), der
   Unterschied ist also Begehung und Stat, nicht Hashing. Gezählt hat loomux
   917 Quellen, die Referenz 910; die sieben sind die Befunde S1, S2 und S6 der
   Akte (+14 Pakete im Prüfzentrum, −4 in `ultraloom`, −3 über die Junction in
   `space`).
3. **`area add` ist 3,4-mal so schnell, obwohl es mehr tut.** 274,6 ms gegen
   922,9 ms — und `area add` indiziert am Ende (Ruling Task 15), `brain init`
   nicht. Ohne Indexlauf sind es 33,5 ms, 27,5-mal so schnell; der Indexlauf
   über das leere Repo kostet damit 241,1 ms, fast ganz der Start von qmd.
4. **`project/loomux` kostet 2731,8 ms je `reindex` und 422,8 ms je
   `reconcile`.** Das ist der Bereich ohne `[index]`, der das ganze Repo samt
   `testdata/` begeht (Akte, Befund S3). Mit einem `[index]`, das nur
   `docs/wiki` nimmt, fiele der Posten weg.
5. **Der Startboden hat sich nicht bewegt.** 7,6 ms warm gegen 5,5–7,6 ms in den
   Einträgen vom 2026-09-17 und 2026-09-19.

**Startzeit.** `GODEBUG=inittrace=1 loomux --version`, drei Läufe. Die
neuen Pakete der Stufe:

| Paket | Uhrzeit | Bytes | Allokationen |
|---|---:|---:|---:|
| `internal/brain/index` | 0 ms (3/3) | 11.512 | 94 |
| `internal/brain/maintenance` | 0 ms (3/3) | 3.576 | 36 |
| `internal/brain/vcs`, `internal/lock` | kein Init | — | — |

Kein `init()` und kein `//go:embed` in den vier Paketen; was beim Start läuft,
sind Paketvariablen: in `index` drei `regexp.MustCompile` über Literale
(`document.go:16`, `:21`, `:22`) und die Ausschlusslisten, in `maintenance`
eines (`package.go:38`) und kleine Tabellen. Eingebettete Daten parst keines.
Der größte Init von loomux bleibt `internal/cases` mit 438 Allokationen, unter
den 500 von `TestStartDoesNoWorkInPackageInit`; über 300 liegen sonst nur
`encoding/gob` (366–370) und `internal/verify/commit` (322), beide vor 3a
schon da.

## 2026-09-23 00:06 — Stufe 3b: `apply` und `evidence` auf dem Startpfad

Worktree `.claude/worktrees/stuffe-4-brainstorming-74e215`, Zweig
`feat/review-cases` auf `d3a5303` samt den Fixups davor. Mit `loomux approve`
importiert `internal/cli` erstmals `internal/brain/apply` und darüber
`internal/brain/evidence`. Beide legten ihre regulären Ausdrücke als
Paketvariablen an (`regexp.MustCompile`), und
`TestStartDoesNoWorkInPackageInit` schlug fehl. Die Änderung übersetzt jeden
Ausdruck erst beim ersten Gebrauch über `sync.OnceValue`, nach dem Muster, das
`internal/cases/state.go` schon hat.

**Methode.** `before.exe` ist `d3a5303`, die vier Dateien mit den Ausdrücken
(`evidence/evidence.go`, `apply/patch.go`, `apply/frontmatter.go`,
`apply/pyyaml.go`) aber aus `04de33c`. `after.exe` ist der Zweig. Beide sind mit
Go 1.27 in den Scratchpad der Sitzung gebaut. Gemessen mit
`loomux dev bench-hooks <fixture> -n 20` in diesem Worktree: ein Durchgang, je Fall
ein kalter und 20 warme Läufe. Die Hook-Nutzlast ist
`testdata/bench/edit-readme.json`. Ihr Pfad liegt außerhalb des Worktrees, also
weisen beide Binaries auf demselben Weg mit Exit 2 ab. Die Init-Zahlen stammen
aus `GODEBUG=inittrace=1 loomux version`.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exitcodes |
|---|---:|---:|---:|---:|---|
| vorher: loomux version (Ausdrücke beim Start übersetzt) | 40,5 ms | 7,5 ms | 7,0 ms | 13,0 ms | [0] |
| nachher: loomux version (Ausdrücke beim ersten Gebrauch) | 8,5 ms | 6,5 ms | 6,0 ms | 7,5 ms | [0] |
| vorher: loomux hook pre-tool-use (Edit auf README.md) | 13,5 ms | 10,0 ms | 9,5 ms | 17,5 ms | [2] |
| nachher: loomux hook pre-tool-use (Edit auf README.md) | 12,0 ms | 9,1 ms | 8,6 ms | 15,0 ms | [2] |

| Paket-Init | vorher | nachher |
|---|---:|---:|
| `internal/brain/evidence` | 646 Allokationen, 74.544 Bytes | 20 Allokationen, 720 Bytes |
| `internal/brain/apply` | 1.299 Allokationen, 148.096 Bytes | 26 Allokationen, 1.896 Bytes |

### Lesart

Der Befund sind die Allokationen: beide Pakete liegen wieder weit unter den 500
der Startregel. Die warmen Mediane verschieben sich um etwa 1 ms, das liegt in
der Streuung eines einzelnen Durchgangs. Die kalte Zeile „vorher“ ist der erste
Start eines frisch geschriebenen Binaries und trägt den Datei-Cache. Sie ist
nicht der Preis der Ausdrücke.

## 2026-09-23 01:54 — Stufe 3b: cases, case und approve --defer gegen die Python-Referenz

Worktree `.claude/worktrees/stuffe-4-brainstorming-74e215`, Zweig
`feat/review-cases` auf `07d0881` (der Code wie in `a882946`; die Commits
dazwischen fügen nur Tests hinzu). Referenz: ultra-brain `master` auf `3cc72d2`
(der Tag `loomux-3-source`), aufgerufen als
`ultra-brain/.venv/Scripts/brain-mcp.exe`, Python 3.14.7 — das Konsolenskript
der venv statt `uv run brain`, damit uvs eigener Start nicht in der Zahl steckt.
loomux gebaut mit Go 1.27.0 `windows/amd64`. Rechner: AMD Ryzen 7 9800X3D.

**Ziel.** Die drei Befehle der Stufe, die nichts entscheiden oder nur
hinsehen: `cases`, `case <id>` und `approve --defer <id>`, je gegen die
Python-Form. Ein Zielwert war nicht gesetzt.

**Methode.** Eine Wegwerfwelt, nie der echte Zustand: die Welt
`testdata/cases/3b-worlds/cases-three` in den Scratchpad der Sitzung kopiert,
`{{WORLD}}` ersetzt und das Repository, das ihr `git.toml` erklärt, von Hand
gebaut (ein Commit `base`, die Quelle im Arbeitsbaum geändert). Drei Fälle in
zwei Bereichen, der erste mit Paket und Vorschlag. Beide Werkzeuge zeigen
darauf — `LOOMUX_STATE_DIR` und `BRAIN_STATE_DIR` auf die Welt,
`LOOMUX_LEGACY_BRAIN_DIR` auf ein leeres Verzeichnis, `QMD_CONFIG_DIR`,
`INDEX_PATH` und `XDG_CACHE_HOME` in die Welt. Beide Werkzeuge gaben für alle
drei Befehle dasselbe stdout, dasselbe (leere) stderr und Exit 0, sobald das
CRLF, das Pythons Textmodus-stdout unter Windows schreibt, zu LF gefaltet ist;
loomux schreibt LF. Zeitmessung: ein
PEP-723-Skript, `time.perf_counter_ns` um `subprocess.run`, je Fall ein erster
und zehn warme Läufe, Median der warmen. Die Dateien der Welt hatten vor und
nach der Reihe denselben Hash (`b0d3974bcb2db8b6`), und unter
`%LOCALAPPDATA%\brain` und `%LOCALAPPDATA%\loomux` war nichts jünger als eine
vorher gesetzte Marke.

**Was „kalt“ hier heißt.** Für loomux der erste Start einer frisch
geschriebenen Kopie des Binärs, eine Kopie je Befehl. Für brain-mcp der erste
Lauf der Reihe, kein kalter Datei-Cache: brain-mcp war in derselben Sitzung
etwa eine Stunde vorher gelaufen. Nur die allererste Zeile (`cases`) fällt
heraus.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exitcodes |
|---|---:|---:|---:|---:|---|
| loomux cases | 66,1 ms | 26,9 ms | 26,2 ms | 28,4 ms | [0] |
| brain-mcp cases | 1879,7 ms | 852,2 ms | 835,3 ms | 873,8 ms | [0] |
| loomux case \<id\> | 67,3 ms | 26,9 ms | 25,8 ms | 28,2 ms | [0] |
| brain-mcp case \<id\> | 848,5 ms | 841,1 ms | 827,7 ms | 879,9 ms | [0] |
| loomux approve --defer \<id\> | 72,9 ms | 26,5 ms | 25,8 ms | 33,0 ms | [0] |
| brain-mcp approve --defer \<id\> | 847,2 ms | 842,3 ms | 821,3 ms | 917,6 ms | [0] |
| loomux --version (Startboden, 20 warm) | 9,6 ms | 6,9 ms | 6,8 ms | 12,8 ms | [0] |

**Startzeit.** `GODEBUG=inittrace=1 loomux --version`, drei Läufe, in jedem
dasselbe. Die Pakete der Stufe:

| Paket | Uhr | Bytes | Allokationen |
|---|---:|---:|---:|
| `internal/brain/apply` | 0 ms (3/3) | 1.896 | 26 |
| `internal/brain/evidence` | 0 ms (3/3) | 720 | 20 |
| `internal/brain/vcs` | kein Init | — | — |
| `internal/cases` | 0–0,5 ms | 43.216 | 446 |
| `internal/cli` | 0 ms (3/3) | 1.752 | 10 |

### Lesart

1. **Alle drei sind warm 31- bis 32-mal so schnell.** 26,9 ms gegen 852,2 ms bei
   `cases`, 26,9 gegen 841,1 bei `case`, 26,5 gegen 842,3 bei
   `approve --defer`, mit getrennten Spannen. Die Python-Zahlen sind für alle
   drei fast gleich, obwohl die Arbeit verschieden ist; das deutet auf das
   Gemeinsame: den Start des Interpreters und die Importe von `brain`
   (nicht getrennt gemessen).
2. **loomux braucht etwa 20 ms über seinem Startboden.** 26,5–26,9 ms gegen
   6,9 ms für `--version`, gleich für drei Befehle mit verschiedener Arbeit —
   auflisten, einen Fall samt Paket lesen, nichts entscheiden. Gemeinsam ist
   ihnen das Lesen der Registry und der Erklärungen der Bereiche und der Gang
   durch das Prüfzentrum; welcher Teil die 20 ms kostet, ist nicht gemessen.
3. **Kalt braucht loomux 66–73 ms.** Ein frisch geschriebenes Binär, erster
   Start; woraus die 39–46 ms über der warmen Zahl bestehen, ist nicht
   gemessen.
4. **Die Startregel hält.** `TestStartDoesNoWorkInPackageInit` bleibt grün,
   und kein Paket der Stufe kommt in die Nähe seiner 500 Allokationen. Das
   größte Init von loomux ist weiter `internal/cases`, mit 446 (438 in Stufe
   3a): der Abstand zu 500 schrumpft. Über 300 liegen sonst nur `encoding/gob`
   (367–373) und `internal/verify/commit` (322), wie bisher.

## 2026-09-23 20:21 — Stufe 3c: brain check, lint und wiki types gegen die Referenz

Worktree `.claude/worktrees/recursing-bartik-b2d7a1`, Zweig
`claude/mit-3c-fortsetzen-94e9a0` auf `c081369`. Referenz: ultra-brain auf
`3cc72d2` (der Tag `loomux-3-source`); `brain check` gegen `brain-3c.exe`,
das der Nutzer am 2026-09-23 vom Tag gebaut hat, `lint` und `types` gegen
`ultra-brain/.venv/Scripts/brain-mcp.exe`, Python 3.14.7. loomux gebaut mit
Go 1.27.0 `windows/amd64`. Rechner: AMD Ryzen 7 9800X3D.

**Ziel.** Die drei lesenden Befehle der Stufe gegen die echte Registry dieses
Rechners, je gegen ihre Referenz. Ein Zielwert war nicht gesetzt.

**Methode.** Nur lesend. Beide Seiten auf dieselbe Registry:
`LOOMUX_STATE_DIR` und `LOOMUX_LEGACY_BRAIN_DIR` auf `%LOCALAPPDATA%\brain`,
den Zustandsort der Referenz, zehn Bereiche. Ausgaben verglichen (Akte
`parity/stufe-3c.md`, „Selbstnutzung“): `check all --notes` byte-gleich,
`lint --scope all` und `types` gleich bis auf das CRLF, das Pythons
Textmodus-stdout unter Windows schreibt. Zeitmessung wie in 3b: ein
PEP-723-Skript, `time.perf_counter_ns` um `subprocess.run`, je Fall ein erster
und zehn warme Läufe, Median der warmen. Kalt heißt für loomux der erste Start
einer frisch geschriebenen Kopie des Binärs, eine Kopie je Befehl; für die
Referenz der erste Lauf der Reihe.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exitcodes |
|---|---:|---:|---:|---:|---|
| brain.exe check all | 50,7 ms | 44,0 ms | 38,7 ms | 46,4 ms | [0] |
| loomux brain check all | 79,9 ms | 38,2 ms | 36,2 ms | 66,7 ms | [0] |
| brain-mcp lint --scope all | 936,5 ms | 930,2 ms | 914,6 ms | 1025,9 ms | [0] |
| loomux lint --scope all | 88,9 ms | 44,8 ms | 43,9 ms | 60,7 ms | [0] |
| brain-mcp types | 908,5 ms | 919,5 ms | 903,6 ms | 932,1 ms | [0] |
| loomux wiki types | 59,3 ms | 20,7 ms | 20,0 ms | 28,5 ms | [0] |
| loomux --version (Startboden) | 47,1 ms | 11,9 ms | 11,4 ms | 12,3 ms | [0] |

**Startzeit.** `GODEBUG=inittrace=1 loomux --version`. Die Pakete der Stufe:

| Paket | Uhr | Bytes | Allokationen |
|---|---:|---:|---:|
| `internal/brain/check/okf` | 0 ms | 72 | 2 |
| `internal/brain/check/run` | 0 ms | 256 | 2 |
| `internal/brain/check/house` | kein Init | — | — |
| `internal/brain/wiki` | 0 ms | 15.680 | 131 |
| `internal/cli` | 0 ms | 1.752 | 10 |

### Lesart

1. **`brain check` ist gleichauf mit dem Go-Binär.** 38,2 ms gegen 44,0 ms
   warm, beide über zehn Bereiche und dieselben Regeln; die Spannen
   überschneiden sich am Rand (loomux bis 66,7 ms in einem Ausreißer).
2. **`lint` und `types` sind 21- und 44-mal so schnell wie Python.** 44,8 ms
   gegen 930,2 ms, 20,7 ms gegen 919,5 ms. Die Python-Zahlen liegen fast
   gleich, obwohl `types` weniger tut; das deutet wie in 3b auf den Start von
   Interpreter und Importen (nicht getrennt gemessen).
3. **Der Startboden liegt bei 11,9 ms**, gegen 6,9 ms in der Messung von 3b.
   Das Binär misst heute 20,2 MB; woraus die fünf Millisekunden bestehen, ist
   nicht gemessen.
4. **Die Startregel hält.** `okf` kompilierte seinen Regex für
   Datumsüberschriften beim Paketstart (68 Allokationen, 0,5 ms) und tut das
   seit dieser Stufe beim ersten Gebrauch (2 Allokationen). `wiki` steht mit
   seinen drei Regexen aus Stufe 1a bei 131; der neue Leser des Lints baut
   seine Muster erst im Aufruf.

## 2026-09-23 20:21 — Post-edit auf einer .go-Datei, vor dem Blast-Monitor

Repository `loomux`, der Haupt-Checkout, Zweig `feat/code-g4b` auf `219dd0f`
(der Baum sauber bis auf die zwei neuen Falldateien). `bin/loomux.exe` aus
diesem Baum gebaut mit Go 1.27.0 `windows/amd64`. Rechner: AMD Ryzen 7
9800X3D. Die Basis für den post-edit-Hook auf einer Go-Datei, bevor der Hook
einen Monitor bekommt; der Nachher-Teil ist der Eintrag
[2026-09-23 22:55](#2026-09-23-2255--post-edit-auf-einer-go-datei-mit-dem-blast-monitor).

**Ziel.** Was der post-edit-Hook heute für ein `Edit` auf einer `.go`-Datei in
diesem Repository kostet, mit den echten Werkzeugen und dem echten Graphen. Ein
Zielwert war nicht gesetzt.

**Methode.** Das Protokoll, das der Nachher-Teil wiederholt:

1. `go build -o bin/loomux.new.exe ./cmd/loomux`, dann
   `go run ./cmd/loomux dev swap-binary --dir bin`.
2. `bin/loomux.exe graph build`: 555 Dateien, 6551 Knoten, 21706 Kanten (5996
   contains, 12330 calls, 3380 imports), 897 ms;
   `.loomux/state/graph/wiring.json` hat 7.161.354 Bytes.
3. Ein Durchgang, der verworfen wird (Durchgang 1 unten).
4. Der gezählte Durchgang:
   `bin/loomux.exe dev bench-hooks testdata/bench/g4b-post-edit.json -n 10`,
   ein kalter Lauf und zehn warme.

Nutzlast `testdata/bench/edit-go.json`: ein `PostToolUse`-`Edit` auf
`internal/code/blast/reach.go`, absolut benannt, wie Claude es benennt, mit
`old_string` gleich `new_string`; die Datei wird nicht angefasst (`git status`
zeigte nach der Reihe keine Änderung). Die Falldatei nennt die Pfade dieser
Maschine. Das Edit-Profil fährt laut `bin/loomux.exe check edit --show` die
Go-Lint-Lane `on_file`: `go vet ./...` über das ganze Repository und
`{loomux} check gofmt {file}`, parallel. Die Shell-Lane greift bei einer
`.go`-Datei nicht. Kein Faketool: das sind das echte `go vet` und der echte
Graph.

| Durchgang (Uhrzeit) | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exitcodes |
|---|---:|---:|---:|---:|---|
| 1 (20:20, direkt nach Build, Swap und Graph-Build; verworfen) | 2090,0 ms | 1796,7 ms | 988,1 ms | 1965,7 ms | [0] |
| 2 (20:20) | 685,9 ms | 657,0 ms | 622,8 ms | 969,0 ms | [0] |
| 3 (20:21, gezählt) | 644,2 ms | 638,8 ms | 623,6 ms | 964,0 ms | [0] |

Die beiden Lanes allein, um 20:22, über dieselbe Messbank aus einer
Wegwerf-Falldatei (nicht eingecheckt):

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exitcodes |
|---|---:|---:|---:|---:|---|
| go vet ./... (allein) | 628,2 ms | 612,9 ms | 595,8 ms | 647,1 ms | [0] |
| loomux check gofmt reach.go (allein) | 11,0 ms | 7,5 ms | 7,0 ms | 8,5 ms | [0] |

### Lesart

1. **Die Basis ist 638,8 ms warm.** Der erste Lauf des gezählten Durchgangs 3
   las 644,2 ms; die kalte Zahl nach einem Neubau ist der erste Lauf von
   Durchgang 1, 2090,0 ms. Die Durchgänge 2 und 3
   stimmen im Median auf 18 ms überein (657,0 gegen 638,8), und jeder hat einen
   Lauf bei etwa 965 ms; das ist die Auflösung dieses Aufbaus. Ein Monitor, der
   einige zehn Millisekunden kostet, liegt in ihrer Nähe.
2. **Der erste Durchgang nach einem Neubau ist nicht die Basis.** Durchgang 1,
   direkt nach `go build`, `swap-binary` und `graph build`, las 1796,7 ms warm
   und setzte sich noch innerhalb des Durchgangs (Min 988,1 ms). Was sich dabei
   nachgefüllt hat, ist nicht getrennt gemessen. Der Nachher-Teil verwirft
   seinen ersten Durchgang genauso.
3. **`go vet ./...` ist der Preis des Hooks.** 612,9 ms allein gegen 638,8 ms
   für den ganzen Hook; gofmt auf einer Datei kostet 7,5 ms und läuft neben vet.
   Für den eigenen Weg von loomux bleiben etwa 26 ms. Der ganze Hook, 638,8 ms,
   ist das 40-Fache der 15,9 ms aus dem Eintrag vom 2026-09-19, der denselben
   Hook gegen das Faketool in der Welt `go-only` maß und damit nicht `go vet`.

## 2026-09-23 21:48 — blast-audit über die letzten 50 Commits

Repository `loomux`, Zweig `feat/code-g4b` auf `cad8255`; `bin/loomux.exe`
aus diesem Baum gebaut mit Go 1.27.0 `windows/amd64` (`go build -o
bin/loomux.new.exe ./cmd/loomux`, dann `go run ./cmd/loomux dev swap-binary
--dir bin`). Rechner: AMD Ryzen 7 9800X3D. Nachgespielte Historie: die letzten
50 First-Parent-Commits von `master` bis `e3cab29c` (v2.7.0), `d902e8fa` bis
`e3cab29c`. Alle 50 haben einen Elternteil: die Historie ist linear, jeder
nachgespielte Diff ist also ein Commit, die Einheit, die die Pre-Commit-Lane
prüft.

**Ziel.** Wie oft `loomux check blast-audit` auf der jüngeren Historie dieses
Repositorys rot gewesen wäre, für die Schwellen 3, 5 und 10, mit und ohne
`--skip-test-callers`. Die Zahlen entscheiden Vorgabeschwelle und Zählweise
der Pre-Commit-Lane. Ein Zielwert war nicht gesetzt.

**Methode.** Ein abgelöster Worktree im Scratchpad der Sitzung, vom ältesten
Commit an durchlaufen. Für jeden Commit `c` ist der Diff `c~1...c`
(`--base c~1`, der Worktree auf `c`), geprüft gegen zwei Graphen:

- **Graph von `c~1`** (der Elternstand), noch vom Schritt davor auf der
  Platte; ihn verlangt der Entwurfstext;
- **Graph von `c`**, nach dem Checkout neu gebaut. Das ist, was die Lane
  sieht: `check graph-fresh` läuft zuerst, und `query.Build` liest den Baum
  auf der Platte, der die gestagte Änderung enthält.

Das Urteil kommt aus stdout, nicht aus dem Exit-Code: `check blast-audit`
endet auch bei einem Fehler mit 1 (`internal/cli/check.go`), der Exit-Code
trennt also Befund und Fehler nicht. `R` ist ein Bericht, der mit
`blast audit:` beginnt, `G` einer, der mit `no area at or above` beginnt, `E`
alles andere oder alles auf stderr. Die Zahl der Bereiche kommt aus einem
zusätzlichen Aufruf mit `--threshold 999999`, weil nur der saubere Bericht sie
nennt. Das Skript im Wortlaut:

```sh
#!/bin/sh
# Replays blast-audit over the last 50 first-parent commits of master, oldest
# first, in one detached worktree. For each commit c and the diff c~1...c it
# audits twice: once against the graph of c~1 (the parent state, still on disk
# from the previous step) and once against the graph of c (what the lane sees
# after graph-fresh has rebuilt from the tree). Each for N = 3, 5, 10, with and
# without test callers. The verdict comes from stdout, not the exit code:
# check blast-audit exits 1 both for findings and for errors.
# R = red, G = green, E = error. areas comes from a call whose threshold no
# seed reaches, since only the clean report prints the area count.
set -u
repo="C:/Users/me/Documents/#GIT/loomux"
bin="$repo/bin/loomux.exe"
out="C:/Users/me/AppData/Local/Temp/claude/C--Users-me-Documents--GIT-loomux/e346e4ea-8ea8-4af2-b360-1800a79cfdec/scratchpad/e2"
wt="$out/wt"
mkdir -p "$out/n3"
: > "$out/times.txt"
: > "$out/builds.txt"

# audit <n> <skip> <tag>: prints R, G or E; saves the N=3 reports.
audit() {
  t0=$(date +%s%N)
  "$bin" check blast-audit --root "$wt" --base "$c~1" --threshold "$1" $2 >"$out/stdout" 2>"$out/stderr"
  t1=$(date +%s%N)
  echo $(( (t1 - t0) / 1000000 )) >> "$out/times.txt"
  if [ "$1" = 3 ]; then cat "$out/stdout" "$out/stderr" > "$out/n3/$c-$3${2:+-skip}.txt"; fi
  if [ -s "$out/stderr" ]; then echo E
  elif head -1 "$out/stdout" | grep -q '^blast audit:'; then echo R
  elif head -1 "$out/stdout" | grep -q '^no area at or above'; then echo G
  else echo E; fi
}

areas() {
  "$bin" check blast-audit --root "$wt" --base "$c~1" --threshold 999999 2>/dev/null \
    | sed -n 's/.*(\([0-9]*\) areas)$/\1/p'
}

build() {
  t0=$(date +%s%N)
  "$bin" graph build --root "$wt" >/dev/null 2>"$out/build-stderr" || echo "build failed at $1" >&2
  t1=$(date +%s%N)
  echo $(( (t1 - t0) / 1000000 )) >> "$out/builds.txt"
}

commits=$(git -C "$repo" rev-list --first-parent --reverse -n 50 master)
first=$(echo "$commits" | head -1)
git -C "$repo" worktree add -q --detach "$wt" "$first~1" || { echo "worktree add failed" >&2; exit 2; }
build "$first~1"
echo "commit,areas_parent,p3,p5,p10,p3s,p5s,p10s,areas_c,n3,n5,n10,n3s,n5s,n10s"
for c in $commits; do
  if ! git -C "$wt" checkout -q --detach "$c"; then echo "$c,ERR_CHECKOUT"; continue; fi
  line="$c,$(areas)"
  for skip in "" "--skip-test-callers"; do
    for n in 3 5 10; do line="$line,$(audit "$n" "$skip" parent)"; done
  done
  build "$c"
  line="$line,$(areas)"
  for skip in "" "--skip-test-callers"; do
    for n in 3 5 10; do line="$line,$(audit "$n" "$skip" own)"; done
  done
  echo "$line"
done
git -C "$repo" worktree remove --force "$wt"
git -C "$repo" worktree prune
```

Der Lauf ging von 21:48 bis 21:53. Kein Aufruf endete mit `E`, kein Checkout
scheiterte, jeder Graph-Neubau gelang.

**Rote Commits von 50.** „alle Aufrufer" ist die Vorgabe-Zählung,
„ohne Tests" ist `--skip-test-callers`. In Klammern der Anteil an den Commits,
deren Diff mindestens einen Bereich hatte: 34 beim Graphen von `c`, 18 beim
Graphen von `c~1` (eine neue Datei steht nicht im Elterngraphen und ist dort
kein Bereich).

| Graph | Zählweise | N = 3 | N = 5 | N = 10 |
|---|---|---:|---:|---:|
| von `c` (was die Lane sieht) | alle Aufrufer | 3/50 = 6 % (3/34) | 1/50 = 2 % (1/34) | 0/50 |
| von `c` (was die Lane sieht) | ohne Tests | 3/50 = 6 % (3/34) | 1/50 = 2 % (1/34) | 0/50 |
| von `c~1` (Elternstand) | alle Aufrufer | 2/50 = 4 % (2/18) | 1/50 = 2 % (1/18) | 1/50 = 2 % (1/18) |
| von `c~1` (Elternstand) | ohne Tests | 1/50 = 2 % (1/18) | 0/50 | 0/50 |

Bereiche je Commit (Graph von `c`): 16 Commits mit 0 Bereichen (Doku,
Releases, aufgezeichnete Fälle), 14 mit 1–3, 15 mit 4–9, 5 mit 10 oder mehr;
Median 2, zusammen 175. Rot bei N = 3 nach dieser Größe: 0 von 16, 1 von 14,
1 von 15, 1 von 5.

**Laufzeit.** Ein Aufruf `check blast-audit --base c~1`: Median 129 ms über
600 Aufrufe (min 98 ms, max 663 ms), beide Graphen zusammen. Ein `graph build`
eines Commits: Median 655 ms über 51 Neubauten (min 510 ms, max 2520 ms, der
erste Neubau im frischen Worktree).

**Die roten Commits, von Hand gelesen.** In der Tabelle kommen vier Commits
vor; die Berichte bei N = 3:

1. `245be87d` feat(cli): add reindex, embed, reconcile and area add — Graph
   von `c`, `internal/cli/index.go [none]: refusesArguments in-degree 4` und
   `internal/cli/maintenance.go [none]: reportReconcileError in-degree 3,
   germanCount in-degree 3`. **Lärm.** Der Commit bringt `index_test.go`,
   `index_catchup_test.go` und `maintenance_test.go` mit; sie treiben die
   Befehle über die Befehlstabelle der CLI, ein Aufruf über einen
   Funktionswert, den der Graph nicht zeichnet, also „erreicht" keine
   Testdatei den Bereich.
2. `d2c45688` feat(vcs): commit named paths onto the current ref — beide
   Graphen, `internal/brain/vcs/vcs.go [stale]: run in-degree 3`. **Lärm, bei
   richtigem Signal.** `run` wurde zu einem einzeiligen Umschlag um das neue
   `runWith`; die unveränderten `vcs`-Tests, die es erreichen, decken das alte
   Verhalten weiter ab, ein geänderter Test hätte nichts hinzuzufügen.
3. `a0de5983` feat(apply): write only inside the vault and name every touched
   file — Graph von `c`, `internal/brain/apply/place.go [none]: refuse
   in-degree 7, touch 3, gate 6, isScaffoldName 3`. **Lärm.** Die neue Datei
   kommt mit einem 774-zeiligen `place_test.go`, das diese Methoden auf 34 Zeilen
   ruft, aber über ein `*place` aus einer Hilfsfunktion; der Graph löst
   Methodenaufrufe auf einer lokalen Variablen nicht auf, also erreicht der
   Test nichts.
4. `df3fb48c` feat(blast): add Resolve with Go package filter, EdgeWalk and
   Quote — nur im Graphen von `c~1`, bei jedem N,
   `internal/code/blast/index.go [stale]: New in-degree 11`. **Lärm, aus dem
   Elterngraphen.** Die neuen `edgewalk_test.go` und `quote_test.go` rufen
   `New`, stehen aber nicht im Elterngraphen; im Graphen von `c` ist der
   Bereich grün.

Kein roter Commit war ein echter Befund. Drei von vier sind blinde Flecken des
Aufrufgraphen (ein Aufruf über einen Funktionswert, ein Methodenaufruf auf
einer lokalen Variablen, ein Test, der im Elterngraphen fehlt); der vierte ist
ein Umbau, den seine unveränderten Tests schon abdecken.

### Lesart

1. **Die Rot-Quote ist bei jeder Einstellung niedrig.** Aus Sicht der Lane
   (Graph von `c`) ist N = 3 auf 3 von 50 Commits rot, N = 5 auf 1, N = 10 auf
   keinem. Die Sorge „fast jeder Commit rot" hat sich auf dieser Historie
   nicht bestätigt.
2. **`--skip-test-callers` ändert aus Sicht der Lane nichts.** Die drei roten
   Bereiche bei N = 3 sind `none`-Bereiche, und ein `none`-Bereich hat per
   Definition keinen Testaufrufer; der inDegree ist in beiden Zählungen
   gleich. Der Schalter wirkt nur auf `stale`-Bereiche, und der eine rote
   `stale`-Bereich aus Sicht der Lane (`d2c45688`, `run`) hat drei Aufrufer
   außerhalb von Tests.
3. **Der Elterngraph ist für die Lane die falsche Basis.** Ihm fehlen neue
   Dateien als Bereiche (18 gegen 34 Commits mit Bereichen), und er liefert
   das eine Rot, das die Lane nicht hätte (`df3fb48c`), weil die Tests
   desselben Commits nicht in ihm stehen. Für die Entscheidung gelten die
   Zeilen „Graph von `c`".
4. **Jedes Rot hier ist Lärm.** Den Befund, den die Lane fangen soll, gab es
   in diesen 50 Commits nicht; die Rots kommen aus Kanten, die der Graph nicht
   zeichnet. Bei N = 5 bleibt ein Rot (`a0de5983`), bei N = 10 keins.
5. **Die Kosten sind klein.** 129 ms je Prüfaufruf und ein Graph-Neubau von
   rund 650 ms, wenn der Baum abgewichen ist; das ist der Preis je Commit.

## 2026-09-23 22:55 — Post-edit auf einer .go-Datei, mit dem Blast-Monitor

Der Nachher-Teil zur Basis in [2026-09-23 20:21 — Post-edit auf einer .go-Datei, vor dem Blast-Monitor](#2026-09-23-2021--post-edit-auf-einer-go-datei-vor-dem-blast-monitor), gemessen nach ihrem Protokoll.

Gemessen um 22:55–22:58 auf `6dcbc00e`, derselbe Zweig, nachdem der Monitor in
den Hook gebaut war (`internal/hooks/blast_monitor.go`); der Baum sauber.
Derselbe Rechner, dasselbe Go, dieselbe Falldatei und Nutzlast. Das Protokoll
jenes Eintrags: `go build -o bin/loomux.new.exe ./cmd/loomux`, `go run ./cmd/loomux
dev swap-binary --dir bin`, `bin/loomux.exe graph build` (571 Dateien, 6777
Knoten, 22506 Kanten: 6206 contains, 12795 calls, 3505 imports; 2,527 s;
`wiring.json` 7.415.396 Bytes = 7,07 MiB), ein verworfener Durchgang, dann
der gezählte.

Der Monitor läuft nach den Lanes, nur wenn keine rot ist, und nur für eine
`.go`-Datei. Bei unveränderter Datei haben ihre Symbole dieselben Hashes wie im
Graphen, er schweigt also: der Hook schrieb nichts auf `stdout`. Für die zweite
Reihe wurde der Rumpf von `Reach` in `reach.go` geändert (`var hits []Hit` →
`var hits []Hit // edited`, dieselbe Änderung, die der Go-Benchmark unten
nachspielt); `go vet` und gofmt bleiben grün, und der Hook schrieb, einmal von
Hand aufgerufen:

```text
{"hookSpecificOutput":{"additionalContext":"[graph] internal/code/blast/reach.go: changed Reach; callers in other files:\n  EdgeWalk (internal/code/blast/edgewalk.go)\n  Radius (internal/code/blast/radius.go)\n  signal (internal/code/blast/radius.go)","hookEventName":"PostToolUse"}}
```

Die Änderung wurde danach zurückgenommen und der Graph aus dem sauberen Baum
neu gebaut.

| Reihe | Durchgang (Uhrzeit) | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exitcodes |
|---|---|---:|---:|---:|---:|---|
| vorher (20:21, `219dd0f`) | 3, gezählt | 644,2 ms | 638,8 ms | 623,6 ms | 964,0 ms | [0] |
| nachher, Datei unverändert (Monitor schweigt) | 1 (22:55, direkt nach Build, Swap und Graph-Build; verworfen) | 1088,6 ms | 720,0 ms | 707,7 ms | 1639,7 ms | [0] |
| nachher, Datei unverändert (Monitor schweigt) | 2 (22:55, gezählt) | 716,2 ms | 722,7 ms | 694,8 ms | 798,2 ms | [0] |
| nachher, Datei unverändert (Monitor schweigt) | 3 (22:55) | 724,3 ms | 762,1 ms | 703,5 ms | 961,8 ms | [0] |
| nachher, Rumpf von `Reach` geändert (Monitor meldet) | 1 (22:56; verworfen) | 717,2 ms | 713,1 ms | 678,8 ms | 770,6 ms | [0] |
| nachher, Rumpf von `Reach` geändert (Monitor meldet) | 2 (22:56, gezählt) | 836,0 ms | 738,1 ms | 691,4 ms | 859,7 ms | [0] |

Die beiden Lanes allein, um 22:55, über dieselbe Messbank aus einer
Wegwerf-Falldatei (nicht eingecheckt), wie vorher:

| Fall | vorher (20:22) warm Median | nachher (22:55) kalt (1. Lauf) | nachher warm Median | nachher warm Min | nachher warm Max |
|---|---:|---:|---:|---:|---:|
| go vet ./... (allein) | 612,9 ms | 672,8 ms | 678,0 ms | 643,1 ms | 848,3 ms |
| loomux check gofmt reach.go (allein) | 7,5 ms | 10,7 ms | 8,0 ms | 7,5 ms | 19,0 ms |

**Der Monitor allein**, `go test ./internal/hooks/ -run '^$' -bench
BlastAside -benchtime 20x -count=3` um 22:58 (`wiring.json` lesen und
dekodieren, die bearbeitete Datei parsen, die Hashes vergleichen, eine Ebene
nach innen laufen). Der Median der drei Zählungen; `BenchmarkBlastAsideScaled`
schreibt den Graphen dieses Repositorys `k`-mal, jede Id und jeden Pfad unter
`copyN/`, und ändert den Rumpf von `Reach` in `copy0/`:

| Fall | `wiring.json` | ms je Aufruf (Median aus 3) | die drei |
|---|---:|---:|---|
| unverändert (schweigt) | 7,07 MiB | 24,7 | 24,1, 24,7, 25,1 |
| Rumpf von `Reach` geändert | 7,07 MiB | 27,6 | 25,0, 28,3, 27,6 |
| k = 1 | 7,41 MiB | 30,4 | 30,6, 28,8, 30,4 |
| k = 2 | 14,81 MiB | 58,0 | 58,5, 57,4, 58,0 |
| k = 5 | 37,03 MiB | 148,5 | 148,0, 148,5, 153,2 |
| k = 10 | 74,07 MiB | 298,8 | 323,3, 298,8, 295,1 |
| k = 20 | 148,7 MiB | 625,2 | 625,2, 681,8, 589,6 |

Ein einzelner Lauf mit `-count=1` kurz davor, um 22:57, las 23,3 und 22,3 ms
für die ersten beiden Zeilen, aber 86,4 ms für k = 2 und 312,4 ms für k = 5; er
fehlt in der Tabelle als der Ausreißer, der er gegen die drei folgenden war.
(k = 1 ist derselbe Graph wie die Zeile „unverändert“, jede Id und jeder Pfad
mit dem Präfix `copy0/`; daher 7,41 gegen 7,07 MiB.)

**Die Befehle der Graph-Lane**, je 11 Aufrufe in einer Shell-Schleife, gemessen
mit `date +%s%N`, der erste Aufruf als kalt, die übrigen zehn als warm:

| Befehl | Zustand | kalt | warm Median | warm Min | warm Max | Exit |
|---|---|---:|---:|---:|---:|---|
| `check graph-fresh` | Drift vor jedem Aufruf (ein Kommentar in `reach.go` umgeschaltet), also jeder Aufruf ein Neubau | 582 ms | 597,5 ms | 578 ms | 647 ms | 0, `graph rebuilt` |
| `check graph-fresh` | keine Drift | 88 ms | 73,5 ms | 68 ms | 105 ms | 0, `graph is fresh` |
| `check blast-audit --cached` | die Änderung an `reach.go` gestagt; Durchgang 1, 22:56 (verworfen) | 190 ms | 164,5 ms | 106 ms | 362 ms | 1 |
| `check blast-audit --cached` | dasselbe, Durchgang 2, 22:57 (gezählt) | 105 ms | 110,5 ms | 104 ms | 125 ms | 1 |
| `git rev-parse --git-path MERGE_HEAD HEAD` | erster Probe-Aufruf von `GraphReady` | 65 ms | 46,5 ms | 43 ms | 57 ms | 0 |
| `git diff --cached --quiet` | zweiter Probe-Aufruf, etwas gestagt | 58 ms | 52,5 ms | 47 ms | 111 ms | 1 |

`blast-audit --cached` fand mit der Vorgabe-Schwelle 3
`internal/code/blast/reach.go [stale]: Reach in-degree 3`; mit dem
`--threshold 5` des Presets ist derselbe Index grün (`no area at or above 5
callers lacks a changed test (1 areas)`, Exit 0). Danach wurde der Index
geleert und die Datei zurückgesetzt; kein Commit lief, solange etwas gestagt
war.

### Lesart

1. **Der Hook ging von 638,8 auf 722,7 ms warm, und das meiste davon ist
   `go vet`.** `go vet ./...` allein stieg von 612,9 auf 678,0 ms: der Baum
   wuchs zwischen den beiden Messungen von 555 auf 571 Dateien. Was für den
   eigenen Weg von loomux bleibt, stieg von etwa 26 auf etwa 45 ms (722,7 −
   678,0). Der Unterschied, etwa 19 ms, passt zu den 24,7 ms, die der Monitor
   allein kostet; er läuft nach den Lanes, nicht neben ihnen, und zählt darum
   ganz.
2. **Ein Monitor, der meldet, kostet nicht mehr als einer, der schweigt,
   soweit der Hook es auflöst.** 738,1 gegen 722,7 ms warm liegt innerhalb der
   40 ms, um die zwei Durchgänge derselben Reihe auseinanderliegen (722,7 und
   762,1). Im Go-Benchmark kostet der geänderte Rumpf 2,9 ms mehr (27,6 gegen
   24,7): Parsen und Vergleichen laufen in beiden Fällen, nur Walk und Text
   kommen dazu.
3. **Die Kosten sind das Dekodieren von `wiring.json`, linear in seiner
   Größe.** 58,0, 148,5, 298,8 und 625,2 ms für 14,81, 37,03, 74,07 und
   148,7 MiB sind 3,9 bis 4,2 ms je MiB. Der Entwurf nahm 12 ms für
   `store.Read` auf einem Graphen von 3 MB an; bei etwa 4 ms je MiB hält das,
   aber der Graph dieses Repositorys hat heute 7,07 MiB.
4. **Der Monitor reißt die 100 ms bei etwa 25 MiB `wiring.json` (k ≈ 3,4).**
   Linear interpoliert zwischen k = 2 (14,81 MiB, 58,0 ms) und k = 5
   (37,03 MiB, 148,5 ms), 4,07 ms je MiB; kein gemessener Punkt liegt bei
   100 ms. Das ist etwa das 3,5-Fache des Graphen dieses Repositorys.
5. **Die Graph-Lane kostet einen Neubau, wenn der Baum driftete, und etwa
   180 ms, wenn nicht.** `graph-fresh` braucht 597,5 ms mit Neubau und 73,5 ms
   ohne; `blast-audit --cached` 110,5 ms warm, sein erster Durchgang streute
   stärker (106 bis 362 ms). Die Prüfung im Plan, `GraphReady`, legt ihre zwei
   git-Aufrufe, 46,5 und 52,5 ms, auf jeden Check, der eine Graph-Lane plant,
   auch wenn die Lane `not-applicable` endet — außer bei der ersten Prüfung,
   einem fehlenden `wiring.json`, die keinen git-Aufruf kostet.

## 2026-09-24 03:55 — Stufe 4a-1: der Hook-Pfad mit `[modules]`, und `config list`

Worktree `.claude/worktrees/fusion-migration-teil-2-79865c`, Zweig
`feat/stage-4-config` auf `58b4a8d`. `before.exe` ist `master` auf `1d42d2f`
(die Merge-Basis des Zweigs), `after.exe` der Zweig; beide mit Go 1.27.0
`windows/amd64` in den Scratchpad der Sitzung gebaut. Maschine: AMD Ryzen 7
9800X3D.

**Ziel.** `hook pre-tool-use` liest `[modules]` nicht und darf sich nicht
bewegen; `hook post-tool-use` liest es einmal je Aufruf und darf höchstens um
das Rauschen steigen. `config list`, ein Befehl, den ein Mensch tippt, wird
für sich gemessen. Die Baseline, die der Plan nennt, 7,5 ms warm für
`pre-tool-use` (2026-09-17 14:16), stammt aus dem Hauptcheckout auf einem
Startboden von 5,5 ms; der Vergleich, der trägt, ist das Paar vorher/nachher
unten, weil beide im selben Durchgang laufen.

**Methode.** `bin/loomux.exe dev bench-hooks <fälle> -n 20`, ein Durchgang,
je Fall ein kalter und 20 warme Läufe, in diesem Worktree mit seiner eigenen
`.loomux/config.toml` und der Registry der Maschine. Nutzlasten: ein `Edit`
von `README.md` (pre-tool-use, erlaubt), ein `PostToolUse`-`Edit` von
`README.md` (keine Lane für Markdown außerhalb des Wikis) und einer von
`docs/wiki/index.md`. Für `config list`: `dev bench-hooks <fall> -n 10` auf
einer frisch kopierten Binärdatei, sodass der kalte Lauf der erste Start
dieser Datei ist. Die Init-Zahlen aus `GODEBUG=inittrace=1 loomux version`.
Zwei Mutationsrunden liefen vor diesem Durchgang, keine während.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| vorher: loomux hook pre-tool-use (Edit auf README.md) | 16,5 ms | 13,0 ms | 12,5 ms | 13,5 ms | [0] |
| nachher: loomux hook pre-tool-use (Edit auf README.md) | 15,0 ms | 12,7 ms | 12,0 ms | 26,7 ms | [0] |
| vorher: loomux hook post-tool-use (Edit auf README.md) | 17,9 ms | 17,0 ms | 16,0 ms | 17,8 ms | [0] |
| nachher: loomux hook post-tool-use (Edit auf README.md) | 17,4 ms | 17,5 ms | 16,4 ms | 33,0 ms | [0] |
| vorher: loomux hook post-tool-use (Edit auf docs/wiki/index.md) | 17,4 ms | 16,6 ms | 16,5 ms | 18,8 ms | [0] |
| nachher: loomux hook post-tool-use (Edit auf docs/wiki/index.md) | 18,8 ms | 17,8 ms | 16,5 ms | 32,0 ms | [0] |
| vorher: loomux version (Startboden) | 10,6 ms | 10,7 ms | 10,0 ms | 13,0 ms | [0] |
| nachher: loomux version (Startboden) | 11,0 ms | 10,5 ms | 10,0 ms | 24,9 ms | [0] |
| loomux config list (dieses Repository, n = 10) | 24,0 ms | 11,0 ms | 10,0 ms | 11,8 ms | [0] |

| Paket-Init (nachher) | Uhr | Bytes | Allokationen |
|---|---:|---:|---:|
| `internal/config/edit` | 0 ms | 104 | 2 |
| `internal/tui` | 0 ms | 72 | 2 |
| `internal/config/schema` | kein Init | — | — |
| `internal/cli` | 0 ms | 1.752 | 10 |

### Lesart

1. **`pre-tool-use` hat sich nicht bewegt.** 12,7 ms gegen 13,0 ms warm, die
   Spannen überschneiden sich (12,0–26,7 gegen 12,5–13,5). Das Maximum von
   26,7 ms ist ein Ausreißer; die Zeilen des Startbodens tragen im selben
   Durchgang einen gleich großen.
2. **`post-tool-use` stieg um 0,5 und 1,2 ms**, innerhalb der Streuung: Die
   Minima liegen bei 16,4 gegen 16,0 und 16,5 gegen 16,5 ms. `[modules]` zu
   lesen ist je Aufruf ein kleiner Dateizugriff und ein TOML-Parse mehr.
3. **Gegen die 7,5 ms vom 2026-09-17 ist der Hook 5,2 ms langsamer**, der
   Startboden 5,0 ms (10,5 gegen 5,5 ms). Die Stufe hat das nicht verursacht:
   `vorher`, ohne diese Stufe, steht an derselben Stelle. Der Eintrag zu 3c
   hat den Startboden schon bei 11,9 ms gemessen; das Binär misst jetzt
   20,3 MB.
4. **`config list` kostet etwa so viel wie `version`** (11,0 gegen 10,5 ms
   warm): `list` liest die Datei einmal und dekodiert sie einmal; die Leser,
   die `set` über `Validate` fährt, liegen nicht auf seinem Pfad.
5. **Die Startregel hält für die neuen Pakete**: `edit` und `tui` kompilieren
   ihre Ausdrücke beim ersten Gebrauch (je 2 Allokationen), `schema` hat kein
   Paket-Init.

## 2026-09-24 10:45 — Die Schreibschranke liest open.toml

Gemessen auf `eb83426e` mit `internal/brain/guard/open.go` uncommittet
darüber, go1.27.0 windows/amd64, dieser Rechner. `Decide` ruft `openFiles`
jetzt bei jedem schreibenden Werkzeugaufruf, vor dem schnellen Weg fürs
Memory; die Kosten fallen also auf den Hook, den der Host am häufigsten fährt.
Ein Wegwerf-Benchmark in Go (nicht committet) lief `openFiles` über ein
frisches temporäres Zustandsverzeichnis, `-count 5`; `b.Loop` wärmt selbst
auf, eine eigene Kaltzahl gibt es daher nicht.

| Fall | ns/op, 5 Läufe | Median |
|---|---|---:|
| kein `open.toml` | 90293, 80033, 74248, 82883, 101659 | 82883 |
| `open.toml` mit einem Eintrag | 222814, 196172, 203734, 253601, 216453 | 216453 |

### Lesart

1. **Ohne die Datei zahlt die Schranke etwa 0,08 ms je Aufruf**: eine
   Pfadauflösung des Zustandsverzeichnisses und ein fehlschlagendes Lesen. Mit
   einem Eintrag sind es etwa 0,22 ms: das Lesen, das TOML-Dekodieren und eine
   zweite Auflösung für den Eintrag.
2. **Gegen den Hook ist das Rauschen.** Ein `pre-tool-use`-Aufruf startet
   einen Prozess im Bereich von Dutzenden Millisekunden; 0,2 ms liegen unter
   der Streuung zweier Durchläufe derselben Reihe in den Einträgen oben.

## 2026-09-24 20:06 — Stufe 4a-2: `init --dry-run` und der Hook-Pfad neben `internal/setup`

Worktree `.claude/worktrees/beautiful-noether-local-c6dd1a`, Zweig
`feat/stage-4a-2-init` auf `309f592b`. `before.exe` ist `master` auf
`540ea728`, `after.exe` der Zweig; beide mit Go 1.27.0 `windows/amd64` in den
Scratchpad der Sitzung gebaut. `master` ist seit der Merge-Basis `3453354e`
um einen Doku-Commit weiter; unter `cmd`, `internal`, `third_party`, `go.mod`
und `go.sum` hat sich nichts geändert, vorher ist also der Code der
Merge-Basis.
Maschine: AMD Ryzen 7 9800X3D.

**Ziel.** `hook pre-tool-use` darf warm nicht messbar steigen: Die Stufe
bringt `internal/setup/...` ins Binär, und der Wächter kennt `merge-hook`;
den Installer erreicht der Hook-Pfad nicht (`TestHooksNeverImportTheInstaller`).
`init --dry-run`, ein Befehl, den ein Mensch tippt, wird für sich gemessen.

**Methode.** `after.exe dev bench-hooks <fälle> -n 10`, zwei Durchgänge
direkt hintereinander und ein dritter um 20:28, je Fall ein kalter und 10 warme Läufe, in diesem
Worktree mit seiner `.loomux/config.toml` und der Registry der Maschine.
Nutzlast für `pre-tool-use`: ein `Edit` von `README.md` dieses Worktrees
(erlaubt), `--host claude --root <worktree>`. `init --dry-run --root
<worktree>` läuft auf einer frisch kopierten Binärdatei, sodass sein kalter
Lauf im ersten Durchgang der erste Start dieser Datei ist; für `before.exe`
und `after.exe` ist er das nicht (beide liefen vorher einmal für die
Init-Zahlen). `master` hat kein `init`, die Zeile gibt es nur nachher. Die
Init-Zahlen aus `GODEBUG=inittrace=1 loomux --version`. Die Mutationsrunde
lief vor diesem Durchgang, keine während.

Erster Durchgang:

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| vorher: loomux hook pre-tool-use (Edit auf README.md) | 16,5 ms | 10,4 ms | 10,0 ms | 11,0 ms | [0] |
| nachher: loomux hook pre-tool-use (Edit auf README.md) | 36,5 ms | 11,8 ms | 10,0 ms | 24,9 ms | [0] |
| vorher: loomux version (Startboden) | 12,0 ms | 9,0 ms | 7,0 ms | 11,2 ms | [0] |
| nachher: loomux version (Startboden) | 9,5 ms | 8,5 ms | 7,5 ms | 9,5 ms | [0] |
| nachher: loomux init --dry-run (dieser Worktree) | 119,7 ms | 63,7 ms | 58,6 ms | 84,9 ms | [0] |

Zweiter Durchgang:

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| vorher: loomux hook pre-tool-use (Edit auf README.md) | 15,0 ms | 10,5 ms | 10,0 ms | 11,5 ms | [0] |
| nachher: loomux hook pre-tool-use (Edit auf README.md) | 12,5 ms | 10,5 ms | 9,5 ms | 42,0 ms | [0] |
| vorher: loomux version (Startboden) | 9,5 ms | 7,8 ms | 7,5 ms | 14,5 ms | [0] |
| nachher: loomux version (Startboden) | 9,0 ms | 7,0 ms | 7,0 ms | 7,5 ms | [0] |
| nachher: loomux init --dry-run (dieser Worktree) | 60,1 ms | 58,5 ms | 57,0 ms | 76,5 ms | [0] |

Dritter Durchgang, 20:28:

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| vorher: loomux hook pre-tool-use (Edit auf README.md) | 16,0 ms | 10,3 ms | 10,0 ms | 19,0 ms | [0] |
| nachher: loomux hook pre-tool-use (Edit auf README.md) | 13,0 ms | 9,8 ms | 9,0 ms | 14,5 ms | [0] |
| vorher: loomux version (Startboden) | 10,0 ms | 7,5 ms | 7,5 ms | 8,0 ms | [0] |
| nachher: loomux version (Startboden) | 8,5 ms | 7,0 ms | 6,5 ms | 27,5 ms | [0] |
| nachher: loomux init --dry-run (dieser Worktree) | 61,5 ms | 54,7 ms | 52,3 ms | 65,5 ms | [0] |

| Paket-Init | vorher: Bytes / Allokationen | nachher: Bytes / Allokationen |
|---|---:|---:|
| `internal/setup` | — | 256 / 2 |
| `internal/setup/hostfile`, `gitfiles`, `templates`, `write` | — | kein Init |
| `internal/brain/maintenance` | 3.576 / 36 | 3.624 / 38 |
| `internal/cli` | 1.752 / 10 | 2.008 / 12 |

### Lesart

1. **`pre-tool-use` hat sich nicht bewegt.** Die warmen Mediane nachher
   gegen vorher: 11,8 gegen 10,4 ms im ersten Durchgang, 10,5 gegen 10,5 im
   zweiten, 9,8 gegen 10,3 im dritten. Im ersten lag mehr als die Hälfte der
   Läufe nachher über dem langsamsten vorher (11,0 ms); die beiden folgenden
   Durchgänge zeigen das nicht, der dritte kehrt es um. Die Minima liegen
   in allen drei gleich oder nachher darunter (10,0/9,5/9,0 gegen
   10,0/10,0/10,0 ms). Der erste Durchgang war der erste nach der
   Mutationsrunde; eine Verschiebung, die die Stufe verursacht, müsste in
   allen dreien stehen. Die Maxima von 24,9 und 42,0 ms und der kalte Lauf
   von 36,5 ms sind Ausreißer einzelner Läufe.
2. **Der Startboden auch nicht**, obwohl das Binär von 20,7 auf 24,2 MB
   wuchs (8,5/7,0/7,0 gegen 9,0/7,8/7,5 ms warm).
3. **`init --dry-run` kostet warm 55 bis 64 ms**, kalt beim ersten Start
   der Datei 120 ms. Es liest die Git-Konfiguration über `git`, sucht fünf
   Werkzeuge auf dem `PATH`, liest die Registry und plant jede Datei; für
   einen Befehl, den ein Mensch einmal je Projekt tippt, ist das kein Thema.
4. **Die Startregel hält**: Von den neuen Paketen hat nur `internal/setup`
   ein Paket-Init (2 Allokationen); `maintenance` und `cli` wachsen um je
   2. Kein neues Init kommt in die Nähe von 500.

## 2026-09-26 17:25 — Python-Extraktion auf gotreesitter: Hook-Pfad, Binär und `graph build`

Worktree `.claude/worktrees/g5-python`, Zweig `feat/graph-python` bei
`69ce9fde`. `before.exe` ist `master` bei `b5c99cf1`, `after.exe` der Zweig;
beide mit Go 1.27.0 `windows/amd64`, `CGO_ENABLED=0`, in den Scratchpad der
Sitzung gebaut. gotreesitter v0.55.0. Maschine: AMD Ryzen 7 9800X3D.

**Ziel.** Der Zweig linkt die Tree-sitter-Laufzeit in reinem Go,
`github.com/odvcencio/gotreesitter`, ins Binär. Ihr Paket-`init` läuft bei
jedem Start, auch bei Hooks; Entscheidung E1 nimmt etwa 2 ms davon an und
nennt einen Auslöser: steigt der warme Median von `hook pre-tool-use` auf
ruhiger Maschine um 3 ms oder mehr, kommt die gepatchte Kopie unter
`third_party/` als Ausweg auf den Tisch. Der Blast-Monitor im Post-Edit
bleibt Go-only, also darf sich `post-tool-use` nicht bewegen.

**Methode.** `dev bench-hooks <fälle> -n 30`, drei Durchgänge, vorher und
nachher im Wechsel, je Fall ein kalter und 30 warme Läufe, über einem
Worktree bei `b5c99cf1` (nur Go). Jedes Binär lief gegen einen Graphen, den
es selbst gebaut hatte, damit der Blast-Monitor seine eigene
Extraktorkennung sah. Nutzlasten: ein `Edit` der `README.md` dieses
Worktrees für `pre-tool-use`, ein `Edit` von `internal/code/blast/reach.go`
für `post-tool-use`. Die Maschine war ruhig: ein Probelauf direkt davor gab
`before` einen warmen `pre-tool-use`-Median von 9,1 ms. Die Init-Summen
stammen aus `GODEBUG=inittrace=1 loomux --version`, je fünf Läufe.

| Fall | Durchgang 1 warm Median | Durchgang 2 | Durchgang 3 | warm Min (1/2/3) |
|---|---:|---:|---:|---:|
| vorher: hook pre-tool-use | 9,3 ms | 9,7 ms | 10,4 ms | 7,4 / 7,7 / 8,0 ms |
| nachher: hook pre-tool-use | 11,2 ms | 10,3 ms | 9,4 ms | 8,2 / 8,4 / 8,0 ms |
| vorher: hook post-tool-use (.go) | 1033,8 ms | 1016,4 ms | 1012,9 ms | 965,8 / 937,0 / 930,4 ms |
| nachher: hook post-tool-use (.go) | 1017,1 ms | 1012,0 ms | 1028,8 ms | 955,7 / 952,1 / 967,9 ms |
| vorher: --version | 7,9 ms | 8,9 ms | 8,3 ms | 7,0 / 6,7 / 6,6 ms |
| nachher: --version | 9,1 ms | 9,2 ms | 9,6 ms | 7,2 / 7,4 / 7,2 ms |

| | vorher | nachher |
|---|---:|---:|
| Größe des Binärs | 24.256.000 B | 36.276.736 B |
| Init-Summe, fünf Läufe | 4,03 / 3,25 / 2,94 / 2,55 / 2,00 ms | 7,27 / 4,56 / 5,57 / 3,02 / 4,09 ms |
| Pakete mit Init | 141 | 145 |

`graph build` auf Scratch-Klonen zweier Python-Repos (nie auf den
Originalen):

| Repo | Dateien | kalt | warm (Cache) | `--no-reuse` | `extract.json` |
|---|---|---:|---:|---:|---:|
| `iam_backend` (Django) | 399 Python | 3,61 s | 446 ms (0 geparst) | 1,30 s | 11,0 MB |
| `ultra-brain` | 174 Go + 182 Python | 3,95 s | 478 ms (0 geparst) | 1,36 s | 10,3 MB |

`graph check` auf dem Klon von `ultra-brain`: 232 / 187 / 185 ms mit dem
Extraktions-Cache, 823 / 762 / 817 ms ohne ihn.

`graph build` nach einer geänderten Datei, am selben Abend später mit dem
letzten Binär des Zweigs gemessen (`c51378ca` vor dem Umgruppieren),
während auf der Maschine eine Review lief: `iam_backend` 326 / 327 / 325 ms
(1 geparst, 398 übernommen), `ultra-brain` 371 / 378 / 447 ms (1 geparst,
355 übernommen); ein warmer Build ohne Änderung brauchte dort 342–467 ms und
377–381 ms.

Die Probe, die gotreesitter statt `wazero` wählte (2026-09-25/26, dieselbe
Maschine, gotreesitter v0.55.0 gegen `web-tree-sitter` 0.25.10 in node mit
`tree-sitter-cpp` 0.23.4 und `tree-sitter-python` 0.25.0): Python parst auf
8.556 Dateien ohne Fehlerknoten, mit 0,36–0,68 ms je KB etwa halb so schnell
wie die C-Laufzeit; C++ meldet in 193 von 397 PrusaSlicer-Dateien
Fehlerknoten gegen 55 bei der C-Laufzeit und ist 4,7-mal langsamer.
Einzelheiten im Entwurf
(`docs/.superpowers/specs/2026-09-26-loomux-code-g5-design.md` §2).

### Lesart

1. **`pre-tool-use` bewegte sich um eine halbe Millisekunde, nicht um drei.**
   Die warmen Mediane liegen im Mittel bei 9,8 ms vorher und 10,3 ms
   nachher; die Durchgänge widersprechen sich im Vorzeichen (+1,9, +0,6,
   −1,0 ms). Die Minima liegen 0,5 ms höher. Der Auslöser aus E1 ist nicht
   erreicht; die gepatchte Kopie bleibt vom Tisch.
2. **Der Startboden trägt die Init-Kosten.** `--version` stieg warm um
   0,9 ms, die Init-Summe um etwa 1,6 ms (Median 2,94 → 4,56 ms). Das ist
   der Preis, den E1 angenommen hat: gotreesitters `init` läuft bei jedem
   Start, und keine Importgrenze hält ihn aus einem Binär heraus.
3. **`post-tool-use` bewegte sich nicht.** Seine Sekunde verbrauchen die
   Edit-Lanes; der Blast-Monitor bleibt bei `go/parser`, und die neue
   kombinierte Extraktorkennung lässt ihn den Graphen weiter lesen.
4. **Das Binär wuchs um 12,0 MB**, fast alles die Tree-sitter-Laufzeit
   selbst; eine auf drei Grammatiken gestutzte Kopie sparte in der Probe
   0,5 MB.
5. **Der Cache lohnt sich bei Python.** Ein warmer Build von `iam_backend`
   braucht ein Drittel eines Builds mit `--no-reuse`, der ebenfalls jede
   Datei parst. Der kalte Lauf war der erste Start eines frisch gebauten
   Binärs auf einem frischen Klon; warum er fast dreimal so lange brauchte
   wie `--no-reuse`, ist nicht eigens gemessen. Bei reinem Go spart der
   Cache wenig — 17 MB JSON zu dekodieren kostet fast so viel wie
   `go/parser` —, aber `graph check` wird viermal schneller.

## 2026-09-27 00:47 — Stufe 4c-2: Suchqualität am Korpus `v1` und Alltagslatenz über den Dienst

Worktree `.claude/worktrees/4c-planung-bd1521`, Zweig `feat/bench-search`,
ein aus dem Zweig gebautes Binär; qmd 2.8.3 (`facd35e`) mit den drei Modellen
der `index.yml` des Rechners (embeddinggemma-300M, qmd-query-expansion-1.7B,
Qwen3-Reranker-0.6B). Rechner: `windows/amd64`, AMD64 Family 26 Model 68
(wie der Bericht ihn nennt). Backbone von qmd in beiden Läufen:
`QMD_LLAMA_GPU=vulkan`; unter dem Vorgabe-Backbone (CUDA) kam auf diesem
Rechner keiner der beiden Läufe durch (Einzelheiten in der Paritätsakte
`stufe-4c-2.md`).

**Methode.** Qualität: `loomux dev bench search --corpus v1 --profile fast
--out <scratch>`, 00:47–00:57, über die qmd-Befehlszeile in einem eigenen
benannten Index, 100 Dokumente, 50 Fragen; gegen die Baseline vom
2026-08-21 (`testdata/bench/search/v1/baseline/`). Latenz: `loomux dev bench
search --scope all --latency` über eine Scratch-Kopie des echten
Fragensatzes, über den qmd-Dienst (`port: daemon`), 511 indizierte
Dokumente, Berichtsstempel `2026-09-26-2304` UTC (01:04 Ortszeit); je
Operation ein kalter und 10 warme Läufe, nach dem Qualitätsdurchgang, die
Kette ist beim kalten Lauf also schon warm. Gelesenes Dokument
`engineering/craft/_schema.md`, Anfrage `latenz`.

Qualität am Korpus, `fast`:

| Sorte | 2026-09-27 | Baseline 2026-08-21 |
|---|---:|---:|
| exakt | 12/13 | 13/13 |
| umschreibung | 11/13 | 11/13 |
| gemischt | 7/10 | 8/10 |
| sprachuebergreifend | 10/14 | 11/14 |
| gesamt | 40/50 | 43/50 |

Latenz über den Dienst:

| Operation | kalt | warm Median | warm Min | warm Max |
|---|---:|---:|---:|---:|
| catalog | 1,0 ms | 1,0 ms | 1,0 ms | 1,5 ms |
| read | 1,0 ms | 1,0 ms | 1,0 ms | 1,5 ms |
| keyword | 13,5 ms | 12,6 ms | 12,0 ms | 14,5 ms |
| fast | 185,7 ms | 185,5 ms | 179,1 ms | 209,7 ms |
| full | 9.293,0 ms | 706,7 ms | 653,0 ms | 730,6 ms |

### Lesart

1. **Der Korpus verliert drei Treffer gegen die Baseline.** Mit der Baseline
   gemeinsame Fehlschläge sind `c16`, `c21`, `c27`, `c40`, `c44`, `c49`; neu
   sind `c07`, `c32`, `c35` (nicht gefunden) und `c50` (Rang 4); `c33` trifft
   jetzt. Der Lauf klärt den Abstand nicht auf.
2. **Die Latenz des Korpuslaufs ist keine Zahl zum Behalten.** Der Median je
   Frage liegt bei rund 10,8 s (Treffer 10.804 ms, Fehlschläge 11.132 ms),
   weil die Befehlszeile die Modelle bei jedem Aufruf lädt; der Dienst nicht.
3. **Die Alltagsqualität ließ sich nicht sauber messen.** Der Index ist unter
   CUDA eingebettet; unter Vulkan passen die Einbettungen der Anfragen nicht
   dazu, und `fast` kam auf 0/50 mit derselben Seite für jede Anfrage.
   `keyword` kam auf 8/50, was nur zeigt, dass loomux Treffer auf Bereich und
   Pfad abbildet. Die Referenz kam im Alltag mit `fast` am 2026-08-22 auf
   26/50; jener Lauf indizierte 276 Dokumente gegen 511 heute, mit dem
   Fragensatz von vor dem Umzug des Wikis von `space`; die beiden Zahlen
   sind also nicht direkt vergleichbar. Eine saubere Zahl braucht einen
   funktionierenden CUDA-Weg oder einen Index, der unter dem Backbone
   eingebettet ist, unter dem gesucht wird.
4. **`full` zahlt einmal.** Sein kalter Lauf, die erste `full`-Suche des
   Laufs (der Qualitätsdurchgang fragte `fast`), dauert 9,3 s; warm sind es
   0,7 s, `fast` 0,19 s, `keyword` 13 ms.

## 2026-09-27 01:14 — Stufe 4c-2: `dev bench hooks` und `dev bench repos` mit `--out`

Derselbe Worktree, Zweig und dasselbe Binär wie im Eintrag darüber; Go
1.27.0. Berichtsstempel `2026-09-26-2314` UTC. Beide Läufe schrieben beide
Berichtsdateien.

**Methode.** `loomux dev bench hooks <fall> -n 10 --out <scratch>` über
einen für den Lauf geschriebenen Fall: den Wächter `pre-tool-use` bei einem
`Edit` in diesem Worktree. `loomux dev bench repos --dir . --warm 3 --out
<scratch>` auf diesem Worktree, Beispieldatei `cmd/loomux/main.go`; ein
kalter und drei warme Läufe.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit-Codes |
|---|---:|---:|---:|---:|---|
| hooks: Wächter pre-tool-use (dieser Worktree) | 14,5 ms | 9,0 ms | 8,5 ms | 9,5 ms | [0] |
| repos: pre-tool-use | 11,5 ms | 10,5 ms | 9,7 ms | 10,5 ms | [0] |
| repos: post-tool-use | 787,2 ms | 791,2 ms | 783,6 ms | 844,4 ms | [0] |
| repos: graph build | 675,5 ms | 679,2 ms | 677,0 ms | 687,6 ms | [0] |
| repos: gesamt | 1.474,2 ms | 1.489,3 ms | 1.472,5 ms | 1.531,9 ms | [0] |

### Lesart

1. **Der Wächter bleibt unter dem Budget von 35 ms**, kalt wie warm, in
   beiden Befehlen.
2. **Die umbenannten Befehle schreiben die gemeinsame Hülle**: das JSON von
   `repos` trägt `schema` 1, `command` `repos` und eine `payload` mit
   `repos` und `skipped`.

## 2026-09-27 16:18 — Die Flow-Laufzeit: `session-start` mit wartenden Läufen und die Flow-Regeln des Wächters

Worktree `.worktrees/flow-a`, Zweig `feat/flow-runtime`. `before.exe` ist
`fa1e83dc`, die damalige Merge-Basis des Zweigs, gebaut aus `git archive` im
Scratchpad; `after.exe` ist der Kopf des Zweigs `0e39521d`, bevor der Zweig
auf `a7805df8` rebased wurde. Beide gebaut mit Go 1.27.0 `windows/amd64`.
Maschine: AMD Ryzen 7 9800X3D, Windows 11 Pro.

**Ziel.** Die Flow-Laufzeit bringt zweierlei auf den Hook-Pfad:
`session-start` liest `.loomux/state/runs/` und meldet einen Lauf, der an
einem Tor wartet, und `pre-tool-use` bekommt die eingebauten Regeln für
Laufdateien, Ordner mitgelieferter Flows und Torantworten. Beides darf keine
messbare Zeit kosten. Die Flow-Laufzeit von ultraloom (ulflow M1) maß für
ihren Session-Start +2,1 ms warm, innerhalb der Streuung.

**Methode.** `after.exe dev bench-hooks <fälle> -n 30` (der Befehl hieß damals
mit Bindestrich), drei Durchgänge von 16:18:28 bis 16:18:40, before und after
abwechselnd, das Binary in `argv` je Durchgang getauscht. Falldatei
`testdata/bench/flow-hooks.json`; ihre stdin-Nutzlasten lagen unter `%TEMP%`
und sind nicht eingecheckt. Fünf Fälle: `pre-tool-use` mit einem `Edit` von
`internal/hooks/guard.go` (außerhalb von `.loomux/`), mit einem `Edit` von
`.loomux/flows/mine/flow.toml` (der Wächter liest dafür `[flow]` aus der
`.loomux/config.toml` dieses Worktrees) und mit einem `Bash` `git status`;
`session-start` gegen eine kleine Git-Welt ohne Läufe und gegen eine, deren
einziger Lauf an einem Tor wartet (Marke und die ersten zwei Journalzeilen
aus dem Golden-Journal des Flows `example`; `after` meldet ihn, `before`
kennt keine Läufe). Beide Welten haben einen Commit und keine
`.loomux/config.toml`. Echter Zustandsordner und echte Registry. „Kalt“ ist
der erste Lauf eines Falls, nicht ein kalter Datei-Cache. Die Tabelle nennt
den Median der drei Durchgangs-Mediane, warm über je 30 Läufe, das kleinste
Minimum der drei Durchgänge und kalt als Median der drei ersten Läufe. Alle
Läufe endeten mit Exit 0. Die Falldatei läuft unverändert unter dem heutigen
`loomux dev bench hooks` (geprüft am 2026-09-27 um 16:52, Exit 0).

| Fall | before kalt | after kalt | before warm Median | after warm Median | before warm Min | after warm Min |
|---|---:|---:|---:|---:|---:|---:|
| pre-tool-use Edit außerhalb `.loomux/` | 16,5 ms | 14,5 ms | 13,8 ms | 12,5 ms | 11,5 ms | 10,5 ms |
| pre-tool-use Edit unter `.loomux/flows/mine/` | 14,5 ms | 13,0 ms | 13,5 ms | 12,5 ms | 11,5 ms | 10,9 ms |
| pre-tool-use Bash `git status` | 11,0 ms | 10,0 ms | 10,5 ms | 9,7 ms | 9,0 ms | 8,0 ms |
| session-start, Projekt ohne Läufe | 12,0 ms | 11,5 ms | 11,0 ms | 9,3 ms | 9,0 ms | 8,0 ms |
| session-start, ein wartender Lauf | 12,5 ms | 11,0 ms | 11,0 ms | 10,0 ms | 9,5 ms | 8,1 ms |

| Binary | Größe |
|---|---:|
| before (`fa1e83dc`) | 36.457.472 Byte |
| after (`0e39521d`) | 37.006.336 Byte (+548.864, +1,5 %; der ganze Zweig, nicht nur die Regeln) |

### Lesart

1. **Die neuen Regeln kosten keine messbare Zeit.** `after` liegt in jedem
   Fall rund 1 ms vor `before`, auch in den Fällen, die die neuen Regeln kaum
   berühren (`Bash` `git status`, der Session-Start ohne Läufe). Der
   Vorsprung kommt also nicht von dieser Änderung; naheliegend sind der Build
   (`before` aus `git archive`, ohne `.git` und damit ohne VCS-Stempel) oder
   die Reihenfolge im Durchgang (`before` lief jeweils zuerst). Er liegt
   innerhalb der Streuung (warme Maxima bis 26 ms).
2. **`[flow]` zu lesen kostet bei einem Edit unter `.loomux/flows/` nichts
   Sichtbares**: after liegt dieser Fall gleichauf mit dem Edit außerhalb von
   `.loomux/`.
3. **Der wartende Lauf** kostet `after` warm 0,7 ms gegenüber dem Projekt
   ohne Läufe, weniger als die Streuung jedes der beiden Fälle.

## 2026-09-27 21:04 — Stufe 4d: der Startaufwand der eingebetteten Tabelle und `convert` über einen echten Eingang

Windows 11 Pro 10.0.26200, Go 1.27.0.

**Startaufwand.** `GODEBUG=inittrace=1 <binär> --version`, je Binär sechs
Läufe hintereinander, alle zwölf in 21:04:43 +0200. Basis: `origin/master`
`9428f0af`, in einem Scratch-Worktree gebaut mit `go build -o
<scratch>/base.exe ./cmd/loomux`. Änderung: `feat/convert-fetch` auf
`c5477e58`, ebenso gebaut. Der erste Lauf jedes Binärs folgt seinem Bau, der
Cache des Systems ist also warm: Einen echten Kaltlauf gibt es nicht. Die
Tabelle summiert alle `init`-Zeilen eines Laufs.

| Lauf | Pakete mit init | Allokationen | Bytes | Uhr (Summe) |
|---|---:|---:|---:|---:|
| Basis, erster Lauf | 146 | 14.538 | 1.521.336 | 3,48 ms |
| Basis, warm (5) | 146 | 14.534 bis 14.541 | 1.520.696 bis 1.521.816 | Median 2,48 ms |
| Änderung, erster Lauf | 149 | 14.573 | 1.523.096 | 2,98 ms |
| Änderung, warm (5) | 149 | 14.569 bis 14.582 | 1.522.456 bis 1.524.536 | Median 2,98 ms |

Größe des Binärs: Basis 36.687.872 Bytes, Änderung 37.185.024 Bytes
(+497.152; davon die gzip-Zipf-Tabelle 288.299, `NOTICE.md` 48.428, der
eigene Hinweis der Tabelle 6.191).

**`convert` über einen echten Eingang.** Gemessen vom Menschen nach der
Selbstnutzung am selben Abend (die Uhrzeit ist nicht festgehalten), in
PowerShell mit
`1..6 | ForEach-Object { (Measure-Command { bin\loomux.exe convert }).TotalMilliseconds }`,
über den Eingang des Bereichs `knowledge`: zwei PDFs und das eine Ziel, das
ein früherer Lauf schrieb, nichts Neues zu wandeln (eine PDF ist ganz
gescannt, eine behält sieben Scanseiten, jeder Lauf gibt darum zwei
`skipped:`-Zeilen aus und endet mit 1). Modell aus, Poppler 25.07.0.
`convert` ist neu; es gibt keine Basis, gegen die es sich stellen ließe.

| Befehl | kalt (1. Lauf) | warm Median | warm Min | warm Max |
|---|---:|---:|---:|---:|
| `loomux convert` (2 PDFs, 1 Ziel, nichts Neues) | 556,8 ms | 437,1 ms | 413,6 ms | 526,1 ms |

Warme Läufe: 452,0, 526,1, 413,6, 437,1, 434,1 ms.

### Lesart

1. **Die eingebettete Tabelle kostet beim Start nichts.** Drei Pakete
   bekommen ein `init` — `internal/brain/model` (10 Allokationen,
   360 Bytes), `internal/brain/convert` (18, 832) und `internal/dev/notices`
   (4, 144) —, und `internal/cli` wächst von 14 auf 16 Allokationen:
   zusammen etwa 35 Allokationen und 1,6 KB, 0,24 %. Die Zipf-Tabelle
   (`zipf/de.txt.gz`, beim ersten Gebrauch hinter `sync.OnceValue`
   entpackt) und beide Hinweisdateien sind Byte-Slices und Zeichenketten aus
   `//go:embed` und allokieren beim Start nichts. Das größte init bleibt in
   beiden Builds `gotreesitter/grammars/runtime` (784.832 Bytes, 10.180
   Allokationen).
2. **Die Uhrspalte ist Rauschen.** Windows meldet jedes Paket-init mit 0
   oder etwa 0,5 ms, Timer-Ticks; beide Summen springen darum gleich in
   Schritten von 0,5 ms. Das Maß ist die Zahl der Allokationen.
3. **Ein Lauf ohne Neues wandelt trotzdem jede PDF.** Er startet `pdftotext`
   über beide PDFs (46 Seiten), um zu erfahren, dass sich nichts änderte,
   denn verglichen wird der Text des Ziels, nicht die Zeit der Quelle.
   Welchen Teil der 0,44 s das kostet, trennt dieser Lauf nicht.

## 2026-09-28 09:25 — Alltagsqualität der Suche: das qmd-Backbone und `fast` über mehrere Bereiche

Was: `loomux dev bench search` über den Alltags-Fragensatz von
`brain-knowledge` (50 Fragen), loomux 4.2.0 gegen den Fix dieses Zweigs,
qmd 2.8.3, `--repeat 10`. Der Fragensatz lief aus einer Kopie, in der 27
`expect`-Pfade von `space/wiki/` nach `space/docs/wiki/` umgesetzt sind (das
Wiki ist am 2026-09-07 umgezogen). Jeder Index wurde unter dem Backbone, unter
dem gesucht wurde, vollständig neu eingebettet (`qmd embed -f --timeout 0`).

| Lauf | Vulkan | CUDA |
|---|---:|---:|
| volle Einbettung, 587 Dokumente, 2 986 Abschnitte | 2 min 51 s, nichts ausstehend | 3 min 0 s, nichts ausstehend |
| `keyword`, `--scope all` | 8/50, Median 15 ms | 8/50, Median 13 ms |
| `fast`, `--scope project/space` | 19/50, Median 93 ms | 20/50, Median 117 ms |
| `fast`, `--scope all`, loomux 4.2.0 | 0/50 | 0/50 |
| `fast`, `--scope all`, dieser Fix | 31/50 (exakt 9/13, umschreibung 5/13, gemischt 7/10), Median 92 ms | — |

### Lesart

1. **CUDA lief diesmal sauber.** Am 2026-09-27 lief die Einbettung unter CUDA
   40 min und ließ 94 % der Dokumente ohne Vektor, und der Dienst stürzte bei
   der ersten Frage ab. Heute lief sie auf demselben Rechner in 3 min durch.
   Ein sauberer Lauf gegen einen Absturz; der Unterschied zwischen den beiden
   Backbones (19 zu 20, 93 zu 117 ms) liegt in der Streuung.
2. **`fast` über mehrere Bereiche fand nichts, gleich unter welchem Backbone.**
   qmd verschmilzt eine Rangliste je genannter Sammlung und gewichtet die erste
   doppelt; so kommt der beste Treffer jeder Sammlung in der Reihenfolge
   zurück, in der die Sammlungen genannt wurden (Werte 1, ½, ⅓ …). Eine Suche
   ohne genannte Sammlung ordnet den ganzen Index auf einmal; loomux fragt jetzt
   so und behält die Treffer der gefragten Bereiche.
3. **`keyword` bleibt, wie es ist.** Auf dieselbe Weise gefragt, kam es auf
   7/50 gegen 8/50; das ist Rauschen, kein Gewinn.
## 2026-09-28 11:58 — Das Stopp-Tor mit der Graph-Lane

Binary aus `feat/g4c-stop-blast` bei `2ffa19ac`, bevor der Zweig auf
`849ac5eb` rebased wurde, in einem abgelösten
Scratch-Worktree dieses Repositorys (711 Dateien, Graph mit
`loomux graph build` in 968 ms gebaut). Jeder Lauf: eine Zeile Änderung in
`gitenv.Environ` (Eingangsgrad 58, kein Test geändert), dann
`loomux hook stop --host claude` mit neuer Sitzungskennung (keine Basis, also
gegen `HEAD`), von der Shell gestoppt. „Kalt“ ist der erste Hook nach dem
Edit, „warm“ ein zweiter auf demselben Baum. Fünf Edits je Fall.

„Fünf Arten“ ist die neue Vorgabe `stop` (lint, types, test, coverage,
graph). „Vier Arten“ ist derselbe Hook mit beiseitegelegtem
`.loomux/state/graph`: ohne `wiring.json` entsteht keine Indexkopie und die
Graph-Lane ist `not-applicable`, die Kette sind also die alten vier Arten.
(Ein Profil `[verify.profiles] stop` im Scratch-Klon verweigerte die
Schreibschranke, die jede `.loomux/config.toml` schützt.)

| Fall | kalte Läufe (ms) | kalt Median | warme Läufe (ms) | warm Median | Exit |
|---|---|---:|---|---:|---|
| vier Arten (ohne Graph), 12:17 | 110523, 103169, 108144, 154151, 123440 | 110,5 s | 111804, 122729, 100235, 122478, 115371 | 115,4 s | 0 |
| fünf Arten, 11:58 | 119908, 130246, 93726, 94839, 108384 | 108,4 s | 141636, 137273, 92550, 111495, 109087 | 111,5 s | 2 |

Die Lane `graph/go`, wie der Hook sie meldete (immer rot, `gitenv.go
[stale]: Environ in-degree 58`): kalt 1,4, 1,3, 1,5, 1,7, 1,0 s (Neubau nach
dem Edit), warm 0,7, 0,2, 0,2, 0,3, 0,3 s (keine Drift).

### Lesart

1. **Die Lane kostet kalt 1,0–1,7 s und warm 0,2–0,7 s** und läuft parallel
   zu `test` und `coverage`, die den Rest der ~100 s tragen.
2. **Der ganze Hook bewegt sich nicht messbar.** Die Streuung innerhalb
   eines Falls (93–154 s) ist weit größer als die Lane; die Mediane mit fünf
   Arten liegen sogar unter denen mit vier, das ist Rauschen der Testlanes.
3. Die roten Läufe mit fünf Arten und die grünen mit vier enden auf
   verschiedenen Wegen (Exit 2 gegen einen grünen Durchgang, der die Basis
   vorrückt); beide fahren vorher die ganze Kette.

## 2026-09-28 15:53 — Der Wächter liest Schreibziele einer Shell-Zeile als Pfade

Worktree `.worktrees/guard-shell`, Zweig `fix/guard-shell-paths`.
`before.exe` ist `24f12d2c`, die Merge-Basis des Zweigs mit `origin/master`,
gebaut aus `git archive` im Scratchpad; `after.exe` ist der Code des Zweigs
bei `45902725`. Beide gebaut mit Go 1.27.0 `windows/amd64`. Maschine: AMD Ryzen 7
9800X3D, Windows 11 Pro.

**Ziel.** `pre-tool-use` liest eine Shell-Zeile jetzt anhand einer Tabelle
von Verben und Wrappern, faltet Braces auf, gleicht Globs gegen die Platte ab
und fragt bei einem Löschen, was unter dem gelöschten Ordner liegt; jedes Ziel
geht danach durch dieselben Pfadregeln wie das Ziel eines schreibenden
Werkzeugs. Die Verbtabelle, Brace- und Glob-Auflösung und die
Vorfahrenprüfung dürfen `pre-tool-use` nicht über 35 ms warm heben.

**Methode.** `after.exe dev bench hooks <fälle> -n 30 --out <ordner>`, drei
Durchgänge von 15:53:51 bis 15:54:09, before und after abwechselnd, das
jeweilige Binary vor jedem Durchgang auf das Binary kopiert, das `argv` nennt.
Falldatei `testdata/bench/guard-shell-hooks.json`:
die fünf Fälle aus `testdata/bench/flow-hooks.json` gegen diesen Worktree und
dieselben zwei Welten, dazu ein sechster, eine `Bash`-Zeile mit Wrappern,
Braces und Globs:

```sh
cd docs && sudo -u root env X=1 timeout -s KILL 60 cp -r notes/{a,b,c}/*.md build/out/ ; tee -a build/log.txt < in.txt | xargs -n 1 echo && rm -rf build/tmp/* 2>&1 ; git status
```

`after` liest `cd docs` und prüft `docs/build/out/`, `docs/build/log.txt` und
`docs/build/tmp/*` (das auf der Platte nichts trifft und so stehen bleibt,
wie es geschrieben ist); keines der beiden Binaries verweigert sie. Die
stdin-Nutzlasten und die Welten lagen im Scratchpad der Sitzung und sind nicht
eingecheckt; die Falldatei nennt diesen Pfad und läuft darum wie ihre
Vorgängerin nur auf dieser Maschine. Echter Zustandsordner und echte
Registry. „Kalt“ ist der erste Lauf eines Falls, nicht ein kalter
Datei-Cache. Die Tabelle nennt den Median der drei Durchgangs-Mediane, warm
über je 30 Läufe, das kleinste Minimum der drei Durchgänge und kalt als Median
der drei ersten Läufe. Alle Läufe endeten mit Exit 0.

| Fall | before kalt | after kalt | before warm Median | after warm Median | before warm Min | after warm Min |
|---|---:|---:|---:|---:|---:|---:|
| pre-tool-use Edit außerhalb `.loomux/` | 74,0 ms | 83,9 ms | 14,0 ms | 14,0 ms | 11,5 ms | 12,0 ms |
| pre-tool-use Edit unter `.loomux/flows/mine/` | 15,5 ms | 15,0 ms | 14,7 ms | 15,0 ms | 12,0 ms | 12,3 ms |
| pre-tool-use Bash `git status` | 10,0 ms | 11,0 ms | 12,0 ms | 11,5 ms | 10,0 ms | 9,5 ms |
| pre-tool-use Bash, die lange Zeile oben | 11,0 ms | 12,0 ms | 12,3 ms | 12,0 ms | 10,0 ms | 10,0 ms |
| session-start, Projekt ohne Läufe | 21,5 ms | 13,0 ms | 12,2 ms | 11,5 ms | 9,8 ms | 9,5 ms |
| session-start, ein wartender Lauf | 18,5 ms | 14,5 ms | 12,2 ms | 12,1 ms | 10,5 ms | 10,5 ms |

| Binary | Größe |
|---|---:|
| before (`24f12d2c`) | 37.279.744 Byte |
| after (`45902725`) | 37.410.304 Byte (+130.560, +0,35 %) |

**Der strikte Modus** (`[guard] mode = "strict"`) ist im Prozess gemessen,
nicht als Hook: eine Welt dafür braucht eine `.loomux/config.toml`, die der
Wächter der messenden Sitzung einem Agenten unter jedem Ordner zu Recht
verweigert. `BenchmarkCheckTool` (`internal/hooks/guardstrict_bench_test.go`)
prüft eine lange Zeile in einem temporären Projekt mit einer Pfadregel
`bin/*`, in beiden Modi:

```sh
sudo -u root env X=1 timeout -s KILL 60 frob --out bin/app.exe src/notes/{a,b,c}/*.md ; tee -a build/log.txt < in.txt | xargs -n 1 echo && rm -rf build/tmp/* 2>&1 ; git status
```

`frob` ist kein Programm, das der Wächter kennt, und nennt das geschützte
`bin/app.exe`: der strikte Modus verweigert die Zeile, nachdem er jedes Ziel
über das Dateisystem aufgelöst hat, der Standardmodus lässt sie durch. `go
test ./internal/hooks/ -run '^$' -bench CheckTool -benchtime 200x -count 3`,
`45902725` plus der Benchmark:

| `checkTool`, die Zeile oben | Lauf 1 | Lauf 2 | Lauf 3 |
|---|---:|---:|---:|
| Standardmodus | 0,76 ms | 0,81 ms | 1,35 ms |
| strikter Modus | 5,36 ms | 4,28 ms | 4,62 ms |

### Lesart

1. **Das neue Lesen kostet keine messbare Zeit.** Jeder warme Median von
   `after` liegt innerhalb von 0,7 ms um `before`, in beide Richtungen, und
   weit unter dem Budget von 35 ms; die lange Zeile läuft gleichauf mit `git
   status`. Die warmen Maxima reichen bis 50 ms (before) und 44 ms (after),
   ein Unterschied unter 1 ms ist also Rauschen.
2. **Der strikte Modus kostet je Zeile rund 4 ms mehr** als der
   Standardmodus, im Prozess: jedes Ziel samt seiner Brace- und
   Glob-Varianten wird über das Dateisystem aufgelöst. Zu den 12 ms warm des
   Standard-Hooks addiert bleibt das unter 35 ms, eine Schätzung aus zwei
   Messungen, kein Hook-Lauf.
3. **Der kalte Lauf des ersten Falls** (74 und 84 ms) ist wahrscheinlich der
   erste Start eines frisch kopierten Binarys in jedem Durchgang, nicht der
   Wächter: der zweite Fall, der dasselbe Binary gleich danach startet, ist
   kalt bei 15 ms.
4. **Ein Glob kostet einen Verzeichnislauf nur, wo ein Ziel einen trägt**:
   das Glob-Ziel `build/tmp/*` der langen Zeile trifft nichts und kostet
   gegenüber `git status` nichts Sichtbares (die Globs in den Quellen von
   `cp` werden gelesen, nicht geschrieben, und gar nicht aufgelöst).

## 2026-09-28 16:09 — Der Leerweg des Stop-Tors mit der Graph-Lane

Ein abgelöster Scratch-Worktree dieses Repositorys am Kopf des Zweigs
`feat/g4c-stop-blast` (15.138 versionierte Dateien). `before.exe` ist der
Merge-Base des Zweigs, `849ac5eb`, `after.exe` der Zweig mit seinen
Review-Korrekturen; beide mit Go 1.27.0 `windows/amd64` ins
Scratch-Verzeichnis gebaut. Rechner: AMD Ryzen 7 9800X3D, Windows 11 Pro.

**Ziel.** Der Zweig lädt die Konfiguration vor dem Fingerabdruck des Inhalts
und schreibt den Fingerabdruck mit Graph über eine Kopie, die im
Git-Verzeichnis liegen bleibt. Beides darf das Rundenende ohne Neues nicht
spürbar teurer machen.

**Methode.** `after.exe dev bench hooks -n 20` über eine Falldatei mit beiden
Binaries, einer stdin-Nutzlast (`{"session_id":"bench","hook_event_name":"Stop"}`)
und einem Sitzungszustand, dessen `base` `HEAD` und dessen `green`
`HEAD^{tree}` ist, sodass beide den Leerweg nehmen. Zwei Durchgänge ohne
Graph, dann `graph build` im Worktree und zwei Durchgänge mit Graph. Jeder
Lauf endete mit Exit 0.

| Fall | kalt (1. Lauf) | warm Median | warm Min | warm Max |
|---|---:|---:|---:|---:|
| before, ohne Graph, Durchgang 1 | 252,6 ms | 245,2 ms | 221,0 ms | 295,4 ms |
| after, ohne Graph, Durchgang 1 | 265,2 ms | 266,6 ms | 238,5 ms | 464,0 ms |
| before, ohne Graph, Durchgang 2 | 320,9 ms | 238,5 ms | 211,6 ms | 633,3 ms |
| after, ohne Graph, Durchgang 2 | 225,5 ms | 238,6 ms | 218,0 ms | 291,9 ms |
| before, mit Graph, Durchgang 1 | 229,9 ms | 235,7 ms | 215,5 ms | 298,0 ms |
| after, mit Graph, Durchgang 1 | 241,6 ms | 256,1 ms | 238,3 ms | 407,6 ms |
| before, mit Graph, Durchgang 2 | 237,6 ms | 236,9 ms | 216,3 ms | 276,2 ms |
| after, mit Graph, Durchgang 2 | 250,9 ms | 256,4 ms | 239,8 ms | 274,8 ms |

### Lesart

1. **Ohne Graph bewegt sich der Leerweg nicht.** Die beiden Durchgänge sind
   uneins (+21 ms, dann +0,1 ms); die Konfiguration, die jetzt zuerst lädt,
   kostet weniger als die Streuung.
2. **Mit Graph kostet er rund 20 ms mehr**, in beiden Durchgängen: Die Kopie
   wird ins Git-Verzeichnis geschrieben und behalten, und der Baum von `HEAD`
   wird für die Prüfung der Lane einmal mehr erfragt. `before` hat keine Art
   `graph` in `stop` und nimmt den einfachen Weg.
3. **Das Repository hat sich seit dem 2026-09-20 verdoppelt** (7.341 auf
   15.138 Dateien); der Leerweg wuchs mit ihm von 169,5 ms auf rund 237 ms,
   das meiste davon der Fingerabdruck über den größeren Index.

## 2026-09-28 17:29 — Der Wächter geht ein `find` mit Namensfilter durch

Ein `find`, das unter einem Namensfilter löscht, wird jetzt an dem geprüft,
was es auf der Platte nimmt: der Wächter geht die Startpfade einmal je Aufruf
durch (bis 50000 Einträge) und prüft jeden treffenden Eintrag. Gemessen als
Hook im Worktree dieses Repos (21392 Einträge, 19163 davon unter
`testdata/`), je sechs Läufe hintereinander, der erste als kalt gezählt, mit
dem Binary aus `4f385ebd` (vorher) und aus `dbd96590` (nachher):

```sh
find . -type d -name __pycache__ -exec rm -rf {} +
```

| `hook pre-tool-use` | kalt | warm, Läufe 2–6 | Urteil |
|---|---:|---|---|
| vorher, die Zeile oben | 99 ms | 35, 35, 35, 42, 36 ms | verweigert (der Startpfad `.` als ganzes Projekt genommen) |
| nachher, die Zeile oben | 348 ms | 351, 335, 351, 343, 340 ms | erlaubt |
| vorher, `ls src` | 35 ms | 34, 35, 34, 36, 56 ms | erlaubt |
| nachher, `ls src` | 35 ms | 42, 50, 41, 58, 36 ms | erlaubt |

### Lesart

1. **Das Durchgehen kostet rund 300 ms in einem Baum von 21000 Einträgen**,
   weit über dem Budget von 35 ms, und nur für ein `find` oder
   `Get-ChildItem`, das unter einem Namensfilter löscht; jede andere Zeile
   zahlt nichts (`ls src` bleibt gleich). Die Zeile wurde vorher verweigert,
   der Preis kauft also eine Zeile, die durchkommt.
2. **Über einen großen Baum entscheidet die Grenze.** Mit 20000 Einträgen als
   Grenze hielt ein erster Bau diesen Worktree für zu groß und verweigerte die
   Zeile nach 330 ms; 50000 lässt sie durch. Ein Baum über der Grenze wird wie
   vorher verweigert, nachdem bis zur Grenze gelesen wurde.

## 2026-09-28 20:20 — `reconcile` mit dem echten lokalen Modell gegen ohne

**Ziel.** Die Zeit je Vorschlag des lokalen Modells (Kriterium der Referenz:
unter zwei Sekunden, dort 563 bis 1 314 ms), wie Schritt 2 des Plans von 4c-1
sie verlangt: `reconcile` mit Modell gegen ohne, kalt und warm.

**Methode.** `bin/loomux.exe` aus `origin/master` (`85f06f66`), Ollama 0.34.0
auf `127.0.0.1:11434` mit CUDA (22,8 GiB frei), Modell
`hf.co/unsloth/gemma-4-E4B-it-qat-GGUF:UD-Q4_K_XL` (die Vorgabe,
`temperature` 0). Je Lauf eine frische Kopie der Welt
`testdata/cases/4c1/reconcile/proposal-kept` (ein `local_only`-Bereich, eine
geänderte Quelle, eine zitierende Seite) im Scratchpad, `LOOMUX_STATE_DIR`,
`LOOMUX_LEGACY_BRAIN_DIR` und `XDG_CONFIG_HOME` in der Welt, `[model]` dort
`enabled = true` oder `false`. Gemessen wurde die Wanduhr um den ganzen
Prozess.

| Fall | Läufe | Zeit | Ergebnis |
|---|---|---:|---|
| Modell aus, kalt | 1 | 239 ms | manueller Fall |
| Modell aus, warm | 5 | Median 209 ms (184–217) | manueller Fall |
| Modell an, kalt (Modell nicht geladen) | 1 | 30 348 ms | manueller Fall: Frist von 30 s abgelaufen |
| Modell an, erste Frage nach dem Laden | 1 | 28 307 ms | Vorschlag, `vorschlag-v4` |
| Modell an, warm | 4 | Median 793 ms (584–1 036) | Vorschlag, `vorschlag-v4` |

Ollama selbst meldete für die vier warmen Fragen 350 bis 798 ms.

### Wichtigste Befunde
1. **Warm hält das Kriterium.** Warm mit Modell minus warm ohne ergibt rund
   580 ms je Vorschlag, im Band der Referenz.
2. **Kalt liegt die erste Frage an der Frist von 30 s.** Beim ersten Lauf lud
   Ollama das Modell noch, als loomux nach 30 s abbrach; Ollama verwarf daraufhin
   das halb geladene Modell (`client connection closed before llama-server
   finished loading, aborting load`), und der Fall öffnete ohne Vorschlag. Ein
   von Hand vorgeladenes Modell half nicht: loomux fragt mit eigenem `num_ctx`
   (`internal/brain/model/client.go`), Ollama lud das Modell dafür neu (3,4 s), und die erste Auswertung des
   Prompts brauchte 20,4 s für 1 289 Token, die folgenden unter einer Sekunde.
   Die Frist ist eine Entscheidung der Spec („30 s insgesamt für eine Frage“);
   ob die erste Frage nach dem Laden mehr Zeit bekommt, entscheidet der Nutzer.

## 2026-09-29 08:56 — `reconcile` mit dem Aufwärmen des lokalen Modells

**Ziel.** Prüfen, ob das Aufwärmen vor der ersten Frage eines Clients die
Frist von 30 s aus der Messung vom 2026-09-28 20:20 löst.

**Methode.** Wie am 2026-09-28: frische Kopie der Welt
`testdata/cases/4c1/reconcile/proposal-kept` je Lauf, `[model] enabled =
true`, Vorgabemodell, Ollama 0.34.0 mit CUDA, frisch gestartet und ohne
geladenes Modell (`/api/ps` leer). Binär aus dem Zweig mit
`fix(model): load and warm the local model before the first question`.
Zeiten je Anfrage aus dem Log von Ollama.

| Fall | Zeit | Ergebnis |
|---|---:|---|
| kalt, ganzer Lauf | 17 297 ms | Vorschlag, `vorschlag-v4` |
| kalt, Aufwärmen | 14 643 ms | davon 12,6 s Start des llama-server; Auswertung des Prompts 0,37 s für 13 Token |
| kalt, die Frage | 2 298 ms | Auswertung des Prompts 0,55 s für 1 289 Token |
| warm, ganzer Lauf (5) | 1 867–3 053 ms | Vorschlag in jedem Lauf |
| warm, Aufwärmen | 104–211 ms | |
| warm, die Frage | 1 230–2 319 ms | |

### Wichtigste Befunde
1. **Die Frist trägt wieder.** Die erste Auswertung des Prompts, gestern
   20,4 s, dauert nach dem Aufwärmen 0,55 s; kalt kommt der Vorschlag nach
   17 s statt gar nicht.
2. **Warm kostet das Aufwärmen 0,1–0,2 s je Client.**
3. **Die Fragen selbst waren heute langsamer als gestern** (54 statt 107
   Token je Sekunde beim Erzeugen): Die GPU stand während der Messung durch
   einen fremden Prozess auf 100 % Auslastung und 20 GB Speicher, auch nach
   dem Beenden von Ollama. Die Zeit je Vorschlag ist darum hier kein Vergleich
   mit dem Kriterium der Referenz (unter 2 s); das hielt die Messung vom
   2026-09-28 20:20 fest.

## 2026-09-30 08:10 — Zwei Projekte auf loomux umgestellt, vorher gegen nachher

**Ziel.** Was die Hooks und die Wissensbefehle eines Projekts vor und nach
seiner Umstellung von den alten Werkzeugen auf loomux kosten: alles Alte,
alles Neue und alles Weggefallene, für die beiden Pilotprojekte der
Umstellung.

**Methode.** Zwei Projekte des Nutzers, anonymisiert. Beispielprojekt 1 ist
ein Python-Projekt, das keine `.claude/settings.json` und damit keine alten
Hooks hatte; Beispielprojekt 2 ist ein Godot-Projekt, das die Hooks beider
alten Werkzeuge trug. Je Projekt und Seite baute `loomux dev bench cases` die
Fälle aus der `.claude/settings.json` des Projekts und einer Datei mit
Zusatzfällen für die Befehle neben den Hooks, `loomux dev bench hooks -n 5`
maß sie (ein Kaltlauf, danach fünf Warmläufe; frühere Einträge nutzen 20,
die fünf sind die Wahl des Nutzers für die Umstellung), und
`loomux dev bench compare` paarte die beiden Berichte nach Fallnamen. Die
Tabellen sind dessen Ausgabe: kalt, Mittelwert und Median der Warmläufe, ein
Faktor über 1, wo die neue Seite schneller ist, und die Exit-Codes, mit
denen ein Fall endete.

Die alte Seite sind die alten Werkzeuge, wie sie installiert waren, gemessen
am 2026-09-29 gegen 21:00, bevor eines der Projekte angefasst wurde. Für
Beispielprojekt 2 stammen die drei Sitzungshooks (`SubagentStart`,
`SubagentStop`, `Stop`) aus einer Nachmessung eine halbe Stunde später: Die
ersten Nutzlasten trugen keine `session_id`, und diese Hooks lehnten sie ab,
bevor sie arbeiteten. Die neue Seite ist das installierte loomux, das die
Hooks des Projekts nach der Umstellung rufen: 5.3.0 (beta) für
Beispielprojekt 1, gemessen am 2026-09-29 gegen 22:40, und 5.3.1 (beta) für
Beispielprojekt 2, gemessen am 2026-09-30 gegen 08:09. Am zweiten Tag lief
der qmd-Dienst nicht, der während der ganzen Baseline lief; stattdessen
liefen ein `loomux serve --foreground` und die `loomux mcp` von fünf offenen
Sitzungen.

**Beispielprojekt 1, verglichen**

| Fall | kalt alt | kalt neu | × | warm Ø alt | warm Ø neu | × | Median alt | Median neu | Exit alt | Exit neu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| status | 49,5 ms | 6 308,6 ms | 0,01× | 67,6 ms | 5 196,1 ms | 0,01× | 43,0 ms | 5 238,4 ms | [0] | [0] |
| search (fast) | 206,4 ms | 2 739,9 ms | 0,08× | 250,7 ms | 145,6 ms | 1,72× | 236,0 ms | 121,7 ms | [0] | [0] |
| wiki lint | 47,0 ms | 156,4 ms | 0,30× | 49,5 ms | 162,4 ms | 0,30× | 48,5 ms | 158,3 ms | [0] | [0] |

**Beispielprojekt 1, neu**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| SessionStart | 213,5 ms | 13,3 ms | 13,0 ms |
| PreToolUse (Edit on README.md) | 27,5 ms | 45,2 ms | 19,5 ms |
| PostToolUse (Edit on README.md) | 22,0 ms | 45,6 ms | 21,8 ms |
| SubagentStart | 292,5 ms | 678,4 ms | 568,9 ms |
| SubagentStop | 292,5 ms | 13,0 ms | 13,0 ms |
| Stop | 806,3 ms | 1 042,5 ms | 827,1 ms |
| graph stats | 123,3 ms | 218,0 ms | 134,0 ms |
| graph check | 28,0 ms | 24,0 ms | 23,5 ms |

**Beispielprojekt 2, verglichen**

| Fall | kalt alt | kalt neu | × | warm Ø alt | warm Ø neu | × | Median alt | Median neu | Exit alt | Exit neu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| SessionStart | 683,9 ms | 553,7 ms | 1,24× | 552,6 ms | 253,0 ms | 2,18× | 456,8 ms | 251,4 ms | [0] | [0 0] |
| PreToolUse (Edit on AGENTS.md) | 54,0 ms | 12,4 ms | 4,35× | 48,8 ms | 9,8 ms | 4,98× | 48,4 ms | 9,6 ms | [0 0] | [0] |
| PostToolUse (Edit on AGENTS.md) | 52,4 ms | 18,8 ms | 2,79× | 67,5 ms | 13,7 ms | 4,92× | 52,2 ms | 13,2 ms | [0] | [0] |
| SubagentStart | 2 093,3 ms | 1 735,5 ms | 1,21× | 1 837,0 ms | 1 127,5 ms | 1,63× | 1 765,4 ms | 1 112,6 ms | [0] | [0] |
| SubagentStop | 1 935,8 ms | 1 088,9 ms | 1,78× | 1 866,0 ms | 8,1 ms | 230,60× | 1 820,6 ms | 8,0 ms | [0] | [0] |
| Stop | 618,9 ms | 1 099,8 ms | 0,56× | 664,2 ms | 336,7 ms | 1,97× | 608,8 ms | 408,3 ms | [1 1] | [2] |
| commit-msg | 603,2 ms | 355,8 ms | 1,70× | 587,6 ms | 261,8 ms | 2,24× | 488,1 ms | 262,1 ms | [0] | [0] |
| status | 201,6 ms | 2 336,0 ms | 0,09× | 206,7 ms | 2 143,4 ms | 0,10× | 208,1 ms | 2 113,9 ms | [0] | [0] |
| search (fast) | 267,7 ms | 11 506,8 ms | 0,02× | 232,4 ms | 76,1 ms | 3,05× | 197,6 ms | 76,1 ms | [0] | [0] |
| wiki lint | 45,5 ms | 173,6 ms | 0,26× | 47,4 ms | 169,8 ms | 0,28× | 47,8 ms | 169,0 ms | [0] | [1] |

**Beispielprojekt 2, neu**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| graph stats | 10,0 ms | 7,5 ms | 7,5 ms |
| graph check | 84,5 ms | 37,0 ms | 36,5 ms |

**Beispielprojekt 2, weggefallen**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| python entry (ultraloom --help) | 247,1 ms | 119,1 ms | 116,9 ms |

### Wichtigste Befunde
1. **Zwei Messtage sind ohne Kontrollfall nicht vergleichbar.** `commit-msg`
   von Beispielprojekt 2 ist auf beiden Seiten derselbe Hook des Projekts und
   lief am zweiten Tag trotzdem schneller (Median 488,1 → 262,1 ms, 2,24× im
   warmen Mittel). Ein Faktor bis etwa 2 belegt hier also nichts;
   `SessionStart` (2,18×) liegt in diesem Rauschen, und dort laufen jetzt
   zwei Befehle nebeneinander statt einem.
2. **Die Hooks an jedem Edit sind über dieses Rauschen hinaus schneller.** In
   Beispielprojekt 2 ging `PreToolUse` von 48,4 auf 9,6 ms und `PostToolUse`
   von 52,2 auf 13,2 ms (Median warm): ein loomux-Prozess statt der beiden
   alten Wächter.
3. **Regression: `status`.** Median warm 43,0 → 5 238,4 ms in
   Beispielprojekt 1 und 208,1 → 2 113,9 ms in Beispielprojekt 2. Der neue
   Befehl fragt qmd ab, der alte tat es nicht. Offen; nichts auf diesem Zweig
   ändert es.
4. **Regression: `wiki lint`.** Median warm 48,5 → 158,3 ms und 47,8 →
   169,0 ms (0,30× und 0,28× im warmen Mittel). In Beispielprojekt 2 endet es
   außerdem mit Exit 1 statt 0: Die neue Prüfung meldet Befunde, die die alte
   still durchließ.
5. **`search (fast)` ist warm schneller und kalt langsamer.** Median warm
   236,0 → 121,7 ms und 197,6 → 76,1 ms; der Kaltlauf braucht 2 739,9 ms in
   Beispielprojekt 1, wo der erste Aufruf den Suchdienst anläuft, und
   11 506,8 ms in Beispielprojekt 2, gemessen ohne laufenden qmd-Dienst.
6. **Die Sitzungshooks vergleichen zwei Arten zu scheitern.** `Stop` von
   Beispielprojekt 2 endete vorher mit `[1 1]` und nachher mit `[2]`; keine
   Seite hat eine Prüfkette bis zum Ende gefahren, und das neue Stop-Tor gibt
   nach drei Blockaden in Folge einmal auf, seine fünf Warmläufe sind also
   gemischt. `SubagentStop` fiel warm von 1 820,6 auf 8,0 ms, braucht kalt
   aber 1 088,9 ms: Nur der erste Lauf arbeitet sichtbar, der warme Wert ist
   darum kein Maß für den Hook. `Stop` von Beispielprojekt 1, dort neu, endet
   ebenfalls mit Exit 2: Es fährt das Tor des Projekts, und das fällt an
   Lint-Befunden, die schon vor der Umstellung dastanden.
7. **Nicht gemessen: das pre-commit-Tor der Projekte**, auf keiner Seite.
   Eine Probe lief in die Zeitgrenze der Testsuite eines Projekts, und die
   Tore anderer Projekte brauchen Werkzeuge, die nicht bereitstanden (Docker,
   Godot); das Tor bleibt darum vorher wie nachher draußen.
8. **Beispielprojekt 1 vergleicht nur die Wissensbefehle.** Es hatte keine
   alten Hooks, alle sechs Hooks erscheinen darum als neu; was eine
   Umstellung mit alten Hooks tut, zeigt allein Beispielprojekt 2.

## 2026-10-01 14:45 — Der Wächter nach dem Lesen von Zeichenketten, Ordnern, Variablen und Patches

**Ziel.** Prüfen, was es den Wächter je Aufruf kostet, die Zeilen zu lesen,
die eine Shell aus einer Zeichenkette oder einer Pipe ausführt, die
Variablen, die eine Zeile setzt, den Ordner, in dem eine Kopie landet,
Patch-Dateien und 8.3-Namen.

**Methode.** `go test -bench BenchmarkCheckTool -count=10 ./internal/hooks`
(`internal/hooks/guardstrict_bench_test.go`: eine lange Zeile mit Wrappern,
Braces und Globs, in einem Projekt mit Manifest), Go 1.27.0 unter Windows 11,
dieselbe Maschine direkt hintereinander: Ausgangsstand master bei `e6c21eed`,
Änderung der Zweig `fix/guard-wrapper-holes` bei `ac9a4a73`. Warm, im
Prozess; der Start der Binärdatei gehört nicht dazu. Median, Minimum und
Maximum aus zehn Läufen.

| Modus | Ausgangsstand | Änderung |
|---|---:|---:|
| default | 483 µs (453–530) | 681 µs (549–731) |
| strict | 4,68 ms (3,87–5,17) | 4,59 ms (4,44–4,93) |

### Wichtigste Erkenntnisse
1. **Der Standardmodus kostet 0,2 ms mehr je Aufruf** (+41 %): Jede Zeile
   wird noch einmal auf die Zeilen gelesen, die sie aus Zeichenketten
   ausführt, und mit den Variablen, die sie setzt, und jedes Ziel bekommt
   seine lexikalischen Schreibweisen.
2. **Der strikte Modus ändert sich nicht messbar**: Die Auflösung über das
   Dateisystem bestimmt ihn, und das neue Lesen liegt in seiner Streuung.
3. **Die geschützten Elemente werden einmal je Aufruf berechnet**: Ein
   früherer Stand tat es je Ziel, und die Testsuite der Hooks brauchte 135 s
   statt 80 s (nicht mit dem Benchmark gemessen).

## 2026-10-02 12:35 — Fünf weitere Ziele auf loomux umgestellt, vorher gegen nachher

**Ziel.** Wie im Eintrag vom 2026-09-30: was die Hooks und die Wissensbefehle
vor und nach der Umstellung von den alten Werkzeugen auf loomux kosten, jetzt
für die Welle nach den beiden Piloten. Die Nummern setzen die des Eintrags vom
2026-09-30 fort (Beispielprojekt 1 und 2 sind die Piloten).

**Methode.** Fünf Ziele des Nutzers, anonymisiert, in der Reihenfolge der
Welle: Beispielprojekt 3, 4 und 5 sind Code-Projekte mit den Hooks beider
alten Werkzeuge, umgestellt ohne eigenes Wissensbündel; Beispielprojekt 6 ist
ein reines Wiki-Repository ohne Hooks, umgestellt nur als Wiki-Bereich;
Beispielprojekt 7 ist ein Wissens-Vault, der vorher keine Hooks hatte. Je
Projekt und Seite baute `loomux dev bench cases` die Fälle aus der
`.claude/settings.json` und einer Datei mit Zusatzfällen (für
Beispielprojekt 6 von Hand, weil es keinen Hook hat), `loomux dev bench hooks
-n 5` maß sie (ein Kaltlauf, danach fünf Warmläufe; berichtet werden
Mittelwert und Median der Warmläufe), und `loomux dev bench compare` paarte
die Berichte nach Fallnamen. Ein Faktor über 1 heißt: die neue Seite ist
schneller.

Die alte Seite ist die Baseline vom 2026-09-29 gegen 21:00, mit dem qmd-Dienst
laufend. Für Beispielprojekt 3, 4 und 5 stammen die Sitzungshooks
(`SubagentStart`, `SubagentStop`, `Stop`, soweit vorhanden) aus der
Nachmessung ohne Last eine Dreiviertelstunde später, wie beim Piloten 2. Die
neue Seite ist das installierte loomux 6.1.0 (beta), gemessen am 2026-10-02
zwischen 12:35 und 12:40, seriell, unter Windows 11 Pro auf derselben
Maschine. Der qmd-Dienst lief auch hier; daneben liefen ein
`loomux serve --foreground`, die `loomux mcp` von zehn offenen Sitzungen und
ein fremder Sprachmodell-Server mit rund 45 GB Arbeitsspeicher (CPU-Last vor
dem ersten Lauf 24 %). Das pre-commit-Tor ist wie am 2026-09-30 auf keiner
Seite gemessen.

**Beispielprojekt 3, verglichen**

| Fall | kalt alt | kalt neu | × | warm Ø alt | warm Ø neu | × | Median alt | Median neu | Exit alt | Exit neu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| PreToolUse (Edit on README.md) | 53,5 ms | 16,8 ms | 3,18× | 42,1 ms | 13,3 ms | 3,16× | 41,5 ms | 13,0 ms | [0] | [2] |
| PostToolUse (Edit on README.md) | 80,0 ms | 33,0 ms | 2,42× | 79,6 ms | 29,2 ms | 2,72× | 64,5 ms | 30,0 ms | [0] | [0] |
| Stop | 216,7 ms | 201,2 ms | 1,08× | 273,0 ms | 164,8 ms | 1,66× | 260,8 ms | 156,2 ms | [1] | [0] |
| commit-msg | 569,4 ms | 28,5 ms | 19,95× | 103,0 ms | 24,5 ms | 4,21× | 98,9 ms | 24,1 ms | [0] | [0] |
| status | 90,1 ms | 5 293,5 ms | 0,02× | 109,0 ms | 3 109,2 ms | 0,04× | 105,1 ms | 3 191,8 ms | [0] | [0] |
| search (fast) | 226,2 ms | 5 182,6 ms | 0,04× | 236,1 ms | 97,1 ms | 2,43× | 208,0 ms | 97,6 ms | [0] | [0] |

**Beispielprojekt 3, neu**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| SessionStart | 147,2 ms | 103,0 ms | 99,7 ms |
| SubagentStart | 1 234,0 ms | 1 168,1 ms | 1 178,1 ms |
| SubagentStop | 1 121,7 ms | 9,7 ms | 9,5 ms |
| graph stats | 34,5 ms | 33,5 ms | 34,5 ms |
| graph check | 1 620,3 ms | 117,2 ms | 113,5 ms |

**Beispielprojekt 4, verglichen**

| Fall | kalt alt | kalt neu | × | warm Ø alt | warm Ø neu | × | Median alt | Median neu | Exit alt | Exit neu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| SessionStart | 558,0 ms | 135,6 ms | 4,12× | 411,0 ms | 82,3 ms | 4,99× | 221,4 ms | 81,0 ms | [0] | [0] |
| PreToolUse (Edit on AGENTS.md) | 136,1 ms | 16,9 ms | 8,04× | 41,4 ms | 13,3 ms | 3,11× | 41,0 ms | 13,6 ms | [0] | [2] |
| PostToolUse (Edit on AGENTS.md) | 58,0 ms | 19,0 ms | 3,05× | 47,1 ms | 14,9 ms | 3,16× | 46,9 ms | 15,0 ms | [0] | [0] |
| SubagentStart | 1 705,2 ms | 1 378,0 ms | 1,24× | 2 033,0 ms | 1 101,4 ms | 1,85× | 2 135,1 ms | 1 098,1 ms | [0] | [0] |
| SubagentStop | 1 989,5 ms | 1 036,6 ms | 1,92× | 1 909,6 ms | 9,6 ms | 198,48× | 1 898,3 ms | 9,6 ms | [0] | [0] |
| Stop | 346,9 ms | 27 559,8 ms | 0,01× | 239,8 ms | 182,0 ms | 1,32× | 232,8 ms | 178,7 ms | [1] | [0] |
| commit-msg | 105,9 ms | 39,0 ms | 2,72× | 120,6 ms | 30,2 ms | 3,99× | 103,7 ms | 29,6 ms | [0] | [0] |
| status | 119,9 ms | 3 173,5 ms | 0,04× | 118,1 ms | 3 177,2 ms | 0,04× | 101,0 ms | 3 135,5 ms | [0] | [0] |
| search (fast) | 241,3 ms | 168,0 ms | 1,44× | 253,3 ms | 67,8 ms | 3,74× | 249,0 ms | 67,6 ms | [0] | [0] |

**Beispielprojekt 4, neu**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| graph stats | 10,6 ms | 8,0 ms | 8,0 ms |
| graph check | 15,0 ms | 13,6 ms | 13,5 ms |

**Beispielprojekt 4, weggefallen**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| python entry (ultraloom --help) | 391,3 ms | 230,3 ms | 223,4 ms |

**Beispielprojekt 5, verglichen**

| Fall | kalt alt | kalt neu | × | warm Ø alt | warm Ø neu | × | Median alt | Median neu | Exit alt | Exit neu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| SessionStart | 433,3 ms | 113,0 ms | 3,83× | 160,6 ms | 75,0 ms | 2,14× | 147,6 ms | 75,7 ms | [0] | [0] |
| PreToolUse (Edit on AGENTS.md) | 46,5 ms | 13,5 ms | 3,44× | 65,6 ms | 12,1 ms | 5,42× | 43,0 ms | 12,0 ms | [0] | [2] |
| PostToolUse (Edit on AGENTS.md) | 49,5 ms | 16,5 ms | 3,00× | 68,3 ms | 12,2 ms | 5,58× | 45,5 ms | 12,0 ms | [0] | [0] |
| SubagentStart | 2 007,9 ms | 1 218,9 ms | 1,65× | 1 829,0 ms | 1 167,3 ms | 1,57× | 1 844,9 ms | 1 182,1 ms | [0] | [0] |
| SubagentStop | 1 794,4 ms | 1 072,1 ms | 1,67× | 1 840,9 ms | 8,3 ms | 222,76× | 1 745,2 ms | 8,5 ms | [0] | [0] |
| commit-msg | 103,9 ms | 31,6 ms | 3,29× | 150,8 ms | 26,3 ms | 5,74× | 101,5 ms | 25,7 ms | [0] | [0] |
| status | 225,4 ms | 3 602,2 ms | 0,06× | 120,6 ms | 3 266,2 ms | 0,04× | 108,0 ms | 3 307,8 ms | [0] | [0] |
| search (fast) | 259,6 ms | 92,8 ms | 2,80× | 251,4 ms | 73,9 ms | 3,40× | 206,6 ms | 70,7 ms | [0] | [0] |

**Beispielprojekt 5, neu**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| Stop | 143,8 ms | 160,0 ms | 164,6 ms |
| graph stats | 11,6 ms | 8,8 ms | 9,0 ms |
| graph check | 103,4 ms | 13,8 ms | 13,5 ms |

**Beispielprojekt 5, weggefallen**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| python entry (ultraloom --help) | 255,8 ms | 151,6 ms | 135,5 ms |

**Beispielprojekt 6, verglichen**

| Fall | kalt alt | kalt neu | × | warm Ø alt | warm Ø neu | × | Median alt | Median neu | Exit alt | Exit neu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| status | 51,4 ms | 3 481,7 ms | 0,01× | 68,3 ms | 3 206,6 ms | 0,02× | 42,5 ms | 3 119,7 ms | [0] | [0] |
| search (fast) | 233,7 ms | 70,8 ms | 3,30× | 198,2 ms | 70,0 ms | 2,83× | 196,7 ms | 68,1 ms | [0] | [0] |
| wiki lint | 43,1 ms | 675,3 ms | 0,06× | 59,8 ms | 81,5 ms | 0,73× | 47,5 ms | 81,1 ms | [0] | [1] |

**Beispielprojekt 7, verglichen**

| Fall | kalt alt | kalt neu | × | warm Ø alt | warm Ø neu | × | Median alt | Median neu | Exit alt | Exit neu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| status | 71,4 ms | 3 514,4 ms | 0,02× | 43,8 ms | 3 133,6 ms | 0,01× | 43,0 ms | 3 207,6 ms | [0] | [0] |
| search (fast) | 213,3 ms | 74,5 ms | 2,86× | 204,8 ms | 81,6 ms | 2,51× | 202,6 ms | 82,4 ms | [0] | [0] |
| wiki lint | 137,1 ms | 41,4 ms | 3,31× | 46,2 ms | 40,9 ms | 1,13× | 47,0 ms | 41,4 ms | [0] | [1] |

**Beispielprojekt 7, neu**

| Fall | kalt | warm Ø | Median |
|---|---:|---:|---:|
| SessionStart | 43,0 ms | 9,0 ms | 9,0 ms |
| PreToolUse (Edit on AGENTS.md) | 13,5 ms | 12,7 ms | 12,4 ms |
| PostToolUse (Edit on AGENTS.md) | 22,7 ms | 20,5 ms | 20,4 ms |
| SubagentStart | 1 219,5 ms | 1 170,2 ms | 1 163,6 ms |
| SubagentStop | 1 131,2 ms | 10,8 ms | 11,0 ms |
| Stop | 222,9 ms | 188,4 ms | 189,0 ms |
| commit-msg | 30,0 ms | 26,2 ms | 25,9 ms |

### Wichtigste Befunde
1. **Die Hooks an jedem Edit sind drei- bis fünfmal schneller.** Median warm
   `PreToolUse` 41,5 → 13,0 ms, 41,0 → 13,6 ms und 43,0 → 12,0 ms,
   `PostToolUse` 64,5 → 30,0 ms, 46,9 → 15,0 ms und 45,5 → 12,0 ms
   (Beispielprojekt 3, 4, 5): ein loomux-Prozess statt der beiden alten
   Wächter.
2. **Aber `PreToolUse` endet in Beispielprojekt 3, 4 und 5 mit Exit 2 statt
   0:** Der Wächter verweigert den Edit, weil ein Projekt ohne eigenes
   Wissensbündel keinen Bereich bekommt und damit in keinem beschreibbaren
   Baum liegt. Die schnellere Zeit ist die einer Ablehnung; das ist ein Befund
   der Umstellung, kein Messfehler. In Beispielprojekt 7 trifft dieselbe
   Ablehnung eine Datei neben den beschreibbaren Ordnern und ist erwartet.
3. **`SessionStart` 221,4 → 81,0 ms und 147,6 → 75,7 ms** (Beispielprojekt 4
   und 5), über dem Rauschen von etwa Faktor 2: Das alte Python fällt weg.
   Der Python-Einstieg selbst (Median 223,4 und 135,5 ms) ist weggefallen.
4. **`SubagentStop` warm 1 898,3 → 9,6 ms und 1 745,2 → 8,5 ms, kalt aber
   1 036,6 und 1 072,1 ms**, wie beim Piloten 2: Nur der erste Lauf arbeitet
   sichtbar. `SubagentStart` braucht neu rund 1,1–1,2 s und ist in
   Beispielprojekt 4 und 5 1,6- bis 1,9-mal schneller.
5. **`commit-msg` 98,9 → 24,1, 103,7 → 29,6 und 101,5 → 25,7 ms**: Der Hook
   ist jetzt der von loomux statt eines Python-Skripts. Weil es nicht derselbe
   Hook ist, gibt es diesmal keinen Kontrollfall, und zwischen den Seiten
   liegen drei Tage; Faktoren bis etwa 2 belegen für sich nichts.
6. **Regression: `status`** in allen fünf Zielen, Median warm rund 100 ms
   (Vault und Wiki: 43 ms) gegen 3,1–3,3 s, kalt bis 5,3 s: Der neue Befehl
   fragt qmd ab. Weiter offen wie am 2026-09-30.
7. **`search (fast)` warm 2,4- bis 3,7-mal schneller** (rund 200–250 ms gegen
   68–98 ms); kalt in Beispielprojekt 3 5 182,6 ms, als erster Suchaufruf der
   Messung.
8. **`wiki lint` endet in Beispielprojekt 6 und 7 mit Exit 1 statt 0**: Die
   neue Prüfung meldet Hausregeln, die die alte still durchließ. In
   Beispielprojekt 6 ist sie langsamer (47,5 → 81,1 ms), in Beispielprojekt 7
   etwas schneller (47,0 → 41,4 ms).
9. **`Stop`**: in Beispielprojekt 3 und 4 vorher Exit 1, nachher Exit 0 in 156–179 ms warm (Median); der Kaltlauf von
   Beispielprojekt 4 fuhr Lint und Typen über das Projekt (27,6 s), die
   Warmläufe trafen eine unveränderte Basis. In Beispielprojekt 7 endet der
   neue Stop-Hook mit Exit 1, weil sein Profil Prüfarten enthält, für die es in
   einem Vault ohne Code nichts zu prüfen gibt.
10. **Neu:** `graph stats` und `graph check` in den Code-Projekten (warm
    8–118 ms), in Beispielprojekt 3 außerdem die Sitzungshooks, die vorher
    nicht liefen, und in Beispielprojekt 7 alle sechs Hooks und `commit-msg`.
    **Weggefallen:** der Python-Einstieg der alten Werkzeuge.
11. **Nicht gemessen:** zwei weitere Ziele der ursprünglichen Planung; sie
    werden nicht umgestellt.

## 2026-10-03 23:58 — Lesen ohne das alte Zustandsverzeichnis

**Ziel.** Was die Brain-Leser kosten, nachdem sie das alte
Zustandsverzeichnis nicht mehr ansehen, gegen den Stand davor.

**Methode.** Drei Benchmarks aus `internal/brain/search` gegen die echte
Registry unter `%LOCALAPPDATA%\loomux`, nur lesend:
`VisibleAreasOfTheRealRegistry`, `RegistersOfTheRealRegistry` (10 Register)
und `ExecuteSearchWithoutTheEngine`. Basis ist `0517ea75` (`origin/master`),
gemessen in einem losgelösten Worktree am 2026-10-03 um 22:03; die Änderung ist
der Zweig `refactor/stage-4e-cleanup` bei `82eadb95`, gemessen um 23:58. Je
Seite ein Kaltlauf (`-benchtime=1x -count=1`), danach fünf Warmläufe
(`-count=5`, berichtet wird der Median), nacheinander, auf einem AMD Ryzen 7
9800X3D unter Windows 11 Pro. Auf keiner Seite wurde ein Benchmark übersprungen.

| Benchmark | Kalt vorher | Kalt nachher | Warm vorher (Median) | Warm nachher (Median) | Warm-Änderung |
| --- | ---: | ---: | ---: | ---: | ---: |
| `VisibleAreasOfTheRealRegistry` | 1,560 ms | 1,102 ms | 1,523 ms | 1,282 ms | -15,8 % |
| `RegistersOfTheRealRegistry` | 0,814 ms | 0,943 ms | 0,789 ms | 0,697 ms | -11,7 % |
| `ExecuteSearchWithoutTheEngine` | 2,338 ms | 1,864 ms | 2,468 ms | 2,017 ms | -18,3 % |

Warm-Spannen (schnellster bis langsamster von fünf): `VisibleAreas`
1,464–1,673 ms vorher, 1,142–1,454 ms nachher; `Registers` 0,751–0,877 ms
vorher, 0,683–0,770 ms nachher; `ExecuteSearch` 2,363–2,614 ms vorher,
1,978–2,030 ms nachher.

**Kernbefunde**

1. **Nach dem Registry-Schritt bleibt in der Registry kein read-only-Bereich
   übrig**, darum liefert `VisibleAreas` auf beiden Seiten dieselben Bereiche;
   die Änderung liegt nicht in dem, was es zurückgibt.
2. **Gespart ist wohl das zusätzliche `os.Stat` in `Resolve` für den
   Stempel und die Sammlungsliste**, der Blick ins alte Zustandsverzeichnis
   (der entfernte Code prüfte den Primärpfad und bei einem Fehlschlag den
   Rückfall; keine eigene Messung isoliert es). Die Warm-Mediane sinken um
   12 bis 18 %.
3. **`VisibleAreas` und `ExecuteSearch` sind über das Rauschen hinaus
   schneller:** ihre Warm-Spannen vorher und nachher überlappen sich nicht.
   **`Registers` überlappt** (0,770 ms nachher gegen 0,751 ms vorher) und
   liegt im Rauschen; sein kalter Einzellauf ist 16 % langsamer (0,814 →
   0,943 ms), eine einzelne Probe, die für sich nichts aussagt.
4. **Die Kalt-Einzelläufe** sind je eine Probe: 1,560 → 1,102 ms und 2,338 →
   1,864 ms sind ebenfalls schneller als die Warmläufe; als Beleg taugen sie
   nicht für sich.

## 2026-10-06 22:09 — Was eine Lane sparen könnte, wenn sie einen Commit aussetzt

**Ziel.** Ob es sich lohnt, Lanes Commits aussetzen zu lassen, die sie nicht
berühren, und ob loomux diese Commits allein am Stack erkennen kann.

**Methode.** Ein Warmlauf des eigenen Tors von loomux (`go run ./cmd/loomux
check precommit`, `757d600b`, AMD Ryzen 7 9800X3D, Windows 11 Pro): 3 min
50 s, davon `test/go` 226,6 s. Die geänderten Pfade aufzulisten, `git diff
--cached --name-only` und `git diff HEAD --name-only` in `space`, Median aus
10 Läufen mit PowerShell `Measure-Command`: 89 ms und 83 ms.
`Godot_v4.7.1-stable_mono_win64_console.exe --version`, Median aus 5: 57 ms.
Die letzten 400 Nicht-Merge-Commits von 12 Repositories, gegen zwei Regeln
nachgespielt: *nach Stack* setzt eine Lane aus, wenn kein geänderter Pfad
die Endung ihres Stacks hat; *hybrid* setzt nur aus, wenn jeder Pfad die
Endung eines anderen Stacks hat, und läuft bei einem Pfad, den kein Stack
beansprucht. *Verpasst* zählt ausgesetzte Commits, die eine Datei geändert
haben, die ein Test dieses Stacks nachweislich liest. Kalte Läufe wurden nicht
gemessen.

| Repository, Lane | Nach Stack | Hybrid | Verpasst |
| --- | ---: | ---: | ---: |
| loomux, go | 39 % | 35 % | 0 |
| space, python | 97 % | 77 % | 83 |
| odysseus, python | 31 % | 29 % | 65 |
| iam_backend, python | 33 % | 25 % | 16 |
| open-design, typescript | 24 % | 15 % | 13 |
| Strata, python | 66 % | 34 % | 1 |

**Ergebnis.** Eine Regel nach Stack würde in fünf von sechs geprüften
Repositories Tests abschalten, die betroffen waren; darum benennt
`skip_when_only` die Pfade je Lane, und ohne es wird nichts ausgesetzt. Der
Torlauf ist ein Warmlauf, kein Median.

## 2026-10-08 07:41 — GDScript-Extraktion: graph build auf space

**Ziel.** Was `loomux graph build` von einem Godot-Projekt liest. Vor dieser
Stufe hielt der Graph 0 Dateien des Godot-Projekts von `space` (kein Extraktor
beanspruchte `.gd`, `.tscn`, `.tres` oder `.godot`); Ziel war ein Graph mit
Kanten für extends, imports, calls und references und ohne Parsefehler.

**Methode.** Zweig `feat/graph-gdscript` bei `829a9c14`, Binary gebaut mit
`go build -o <scratch>/loomux-g5c.exe ./cmd/loomux`. Es lief auf einem frischen
Klon von `space` beim Commit `92046087` (ein schlichter `git clone` des lokalen
Repositorys, der echte Checkout blieb unberührt; der Klon wurde danach
gelöscht). Kalt ist `graph build --no-reuse`, warm der nächste `graph build`
mit jeder Datei im Extraktions-Cache. Windows 11 Pro, je ein Lauf.

```
loomux-g5c graph build --root <Klon von space> --no-reuse
loomux-g5c graph build --root <Klon von space>
loomux-g5c graph stats --root <Klon von space>
```

**Rohausgabe, kalt**

```
706 files, 9385 nodes, 37920 edges (8679 contains, 18436 calls, 199 imports, 322 extends, 10284 references)
0 unresolved import targets, 55 files without a symbol, 6.021s
  gdscript: 706 files, 706 parsed, 0 reused, 104 parse errors
  gdscript parse errors in: godot/addons/gdUnit4/src/core/GdDiffTool.gd, godot/addons/gdUnit4/src/core/parse/GdScriptParser.gd, godot/test/ui/game_root_colony_test.gd
```

**Rohausgabe, warm**

```
706 files, 9385 nodes, 37920 edges (8679 contains, 18436 calls, 199 imports, 322 extends, 10284 references)
0 unresolved import targets, 55 files without a symbol, 670ms
  gdscript: 706 files, 0 parsed, 706 reused, 104 parse errors
  gdscript parse errors in: godot/addons/gdUnit4/src/core/GdDiffTool.gd, godot/addons/gdUnit4/src/core/parse/GdScriptParser.gd, godot/test/ui/game_root_colony_test.gd
```

**`graph stats`**

```
Code Graph Stats:
  Files:        706
  Symbols:      8679
  Edges:        37920
  Wiring size:  13534623 bytes
  Languages:    gd, godot, tres, tscn
  Relations:
    calls        18436
    contains     8679
    extends      322
    imports      199
    references   10284
```

| Messgröße | Vorher | Nachher |
| --- | ---: | ---: |
| Dateien des Godot-Projekts im Graphen | 0 | 706 |
| Knoten | 0 | 9385 |
| Kanten | 0 | 37920 |
| contains / calls / imports / extends / references | 0 | 8679 / 18436 / 199 / 322 / 10284 |
| Kalter Bau | — | 6,021 s |
| Warmer Bau | — | 670 ms |

**Kernbefunde**

1. **Der Bau liest alle 706 Godot-Dateien als eine Sprache** und hat Kanten
   jeder Relation, darunter 10284 `references` (die Klassen, Autoloads und
   Signale, die eine GDScript-Definition nennt) und 322 `extends`.
2. **104 Parsefehler in 3 Dateien** (zwei Dateien des Addons `gdUnit4` und
   `godot/test/ui/game_root_colony_test.gd`); der Build endet mit 0 und jede
   Datei behält ihren Dateiknoten, aber die drei verlieren Verschiedenes:
   `addons/gdUnit4/src/core/parse/GdScriptParser.gd` behält nur den
   Dateiknoten und verliert alle 65 Definitionen und seine `class_name`-Klasse
   (98 der 104 Fehler), weil eine Kommentarzeile, die tiefer eingerückt ist als
   die `match`-Zweige darunter, die Grammatik die ganze Datei in einen
   ERROR-Knoten wickeln lässt, und der Extraktor, wie der Python-Extraktor,
   steigt nicht in einen ERROR hinab. `GdDiffTool.gd` (5 Fehler, `else: if
   cond:` in einer Zeile) und `godot/test/ui/game_root_colony_test.gd` (1
   Fehler, der Variablenname `remote`) verlieren keine Definition. Die Zahl ist
   eine Untergrenze (siehe `cli-reference.md`).
3. **Warm ist 9-mal schneller als kalt** (670 ms gegen 6,021 s), alle 706
   Dateien kommen aus dem Extraktions-Cache.

## 2026-10-16 09:10 — `check godot-suite` gegen das gdUnit4-Tor, das es ersetzt

**Ziel.** Dasselbe Urteil wie das Tor von `space`
(`.claude/hooks/godot_quality.py`, das die Suite mit `suite_shards.py`
aufteilt), und nicht langsamer.

**Ergebnis in einer Zeile.** Das *Suite*-Urteil stimmt überein (beide grün,
kein fehlgeschlagener Fall), und die Suite ist nicht langsamer (kalt +1,8 %,
warm +0,2 %). Das *Coverage*-Urteil stimmt noch nicht überein: das
Coverage-Tor der Referenz ist grün, `loomux check linecov` über dieselben
Berichte ist rot mit 3629 Befunden. Jeder davon wird unten durch etwas erklärt,
das die `space`-Migration ändert (oder durch einen loomux-Fehler); nichts davon
wurde nach diesen Änderungen neu gemessen.

**Methode.** Zweig `feat/godot-suite` bei `2952a7b1`, Binary mit
`go build -o <scratch>/loomux.exe ./cmd/loomux`. Zwei Scratch-Kopien von
`space`: (A) das ganze Repository ohne `.tools` und die Worktrees, über
`uv run --script`, die Engine benannt durch `GODOT4_BIN` (der
`godot4-headless.cmd`-Wrapper des Repositorys); (B) nur eine Kopie von
`godot/`, in ein frisches Git-Repository eingecheckt, danach der Eintrag
`[gdunit4] hooks/session_hooks`, der `coverage_shard_hook.gd` nennt,
entfernt und erneut eingecheckt (loomux bringt seinen eigenen Hook mit). In B:
`loomux check godot-suite --root <B> --godot <Godot_v4.7.1 mono console exe>
--coverage <dir>`; B hat keine `.loomux/config.toml`, deshalb lag der Zustand
(Shard-Gewichte) unter `<B>/.loomux/state/godot-suite/`. Beide Seiten messen
mit Nano Coverage (`[nano_coverage]` in `project.godot`; der Hilfetext von
`--coverage` in loomux nennt es ebenso) und führen die Shard-Berichte
zusammen. Bei der Referenz wurde die Suite-Phase getrennt von den übrigen
Phasen des Tors gemessen, mit einem Scratch-Skript, das die Funktionen des
Tors selbst aufruft (`fast_findings`, `suite_findings`, `lint_findings`,
`coverage_gate.findings`); die Zeilen „volles Tor“ sind die Summe dieser
Phasen, kein Lauf des Einstiegspunkts.

Kalt heißt: keine früheren Shard-Gewichte, Referenz `godot/.shards` und
`godot/reports` gelöscht, loomux keine Zustandsdatei. Import-Cache: der kalte
Referenzlauf behielt das mit Kopie A aus `space` kopierte `.godot` (nicht
gelöscht). Das `.godot` von Kopie B ist nicht B's eigenes: ein früheres
`godot rescan`-Experiment hatte es gelöscht und neu importiert (dabei
entstanden `*.uid`-Dateien, `*.import`-Dateien wurden berührt), B wurde mit
`git checkout`/`git clean` zurückgesetzt und bekam das `.godot` von Kopie A,
genommen nach dem ersten Referenzlauf in A. Beide Seiten liefen also mit
warmem Import-Cache; keine hat einen Import gemessen. Auf beiden Seiten 8
Shards. AMD Ryzen 7 9800X3D (8 Kerne, 16 Threads; aus `Win32_Processor`),
Windows 11 Pro, je ein Lauf.

```
Referenz, Phasensumme, kalt:  fast=4.0s suite=160.3s lint=20.6s covgate=0.1s total=185.1s
Referenz, Phasensumme, warm:  fast=0.9s suite=115.6s lint=16.6s covgate=0.1s total=133.2s
Referenz, schlicht `uv run --script godot_quality.py`: Exit 0, still, 137,2 s
    (erster Lauf; die Kopie trug noch die mitkopierten `.shards` und `reports`, Shard-Gewichte lagen also vor)
loomux kalt:   check godot-suite --coverage   Exit 0   163,2 s
loomux warm:   check godot-suite --coverage   Exit 0   115,8 s
loomux warm:   check godot-suite (ohne Coverage) Exit 0    50,9 s
```

| Messgröße | Referenz (Suite-Phase) | loomux | Unterschied |
| --- | ---: | ---: | ---: |
| Kalt, mit Coverage | 160,3 s | 163,2 s | +1,8 % |
| Warm, mit Coverage | 115,6 s | 115,8 s | +0,2 % |
| Warm, ohne Coverage | nicht gemessen | 50,9 s | — |
| Fehlgeschlagene Fälle | 0 von 3294 | 0 (Exit 0, 207 Suiten) | gleich |
| Coverage-Urteil | grün | `check linecov`: rot, 3629 Befunde | verschieden, siehe unten |
| `git status --porcelain` in B danach | — | leer (aber siehe unten) | — |

Das Referenztor außerhalb der Suite (`gdlint`, `gdformat`, Verzeichnis- und
Paarungsprüfungen, Coverage-Tor) brauchte in der Phasensumme weitere 17,6 s
warm und 24,7 s kalt; diese Arbeit gehört nicht zu `check godot-suite` und
bleibt in den anderen Lanes. Die `git status`-Prüfung schloss `.loomux/` aus
(Git-Ausschluss in Kopie B), das Zustandsverzeichnis, das `check godot-suite`
dort anlegt, war also nicht Teil davon.

**`check linecov --root <B> --report <dir>`** über die acht zusammengeführten
Berichte: Exit 1, 3629 Befunde (3616 ungedeckte Zeilen, 13 Dateien fehlen im
Bericht).

| Befunde | Anzahl | Erklärung |
| --- | ---: | --- |
| Ungedeckte Zeilen mit `# no-cover:` | 63 | Gewollt. Der Marker wird in der `space`-Migration zu `# coverage:exempt <Grund>` (linecov-Spec, `docs/.superpowers/specs/2026-10-14-check-linecov-design.md`, Abschnitt „Folgen für space“). |
| Ungedeckte Zeilen in `harness/` | 3553 | Derselbe Fall: die Migration verschiebt `harness/**` nach `[nano_coverage] general/ignore_paths` (dieselbe Tabelle; das Referenztor führt es als `UNMEASURED_DIRS`). |
| Fehlend: `.godot/loomux/{disk,hook,run_GdUnitCmdTool}.gd` | 3 | Ein loomux-Fehler: linecov darf keine Dateien unter `.godot/` erwarten. Auf diesem Zweig behoben; hier nicht neu gemessen. |
| Fehlend: `harness/{disk_instrumentation,hex_mesh_probe,probe_context}.gd` | 3 | Wieder `harness/`: von derselben Migration ausgenommen. |
| Fehlend: `core/cie_1931.gd`, `data/resource_entry.gd`, `model/{extractor,planet,race_origin,trade_order,transfer_order}.gd` | 7 | Gegen die Referenz geprüft: keine der sieben deklariert eine Funktion außer `_init` (`cie_1931` und `resource_entry` keine, die anderen fünf nur `_init`), genau die Form, die `_has_instrumentable_code` in `coverage_gate.py` der Referenz entschuldigt, weil Nano Coverage in einem `_init`-Rumpf keine Sonde setzt. Die Migration drückt sie als `# coverage:exempt-file <Grund>` aus (dieselbe Tabelle). |

Ohne `harness/` und `.godot/` bleiben 70 Befunde: die 63 markierten Zeilen und
die 7 Dateien oben.

**Kernergebnisse**

1. **Suite-Urteil gleich:** beide Tore sind grün, 207 Suiten, kein
   fehlgeschlagener Fall. **Coverage-Urteil noch nicht gleich:** Referenz grün,
   `check linecov` rot, jeder Befund oben erklärt und keiner nach der
   `space`-Migration neu gemessen.
2. **Nicht langsamer:** kalt +1,8 %, warm +0,2 % auf der Suite-Phase, innerhalb
   der erlaubten 10 %. Die Referenzzahl von 63 s für 8 Shards ist der Lauf ohne
   Coverage; die Referenz ohne Coverage wurde hier nicht erneut gemessen
   (loomux ohne Coverage: 50,9 s).
3. **Kalt kostet rund 47 s mehr als warm** (163,2 s gegen 115,8 s; 160,3 s
   gegen 115,6 s bei der Referenz). Die Ursache wurde nicht gemessen; eine
   ungeprüfte Vermutung ist, dass die fehlenden Shard-Gewichte einen
   schlechteren Shard-Plan ergeben.
4. **Der Baum bleibt sauber:** keine Quelldatei bleibt instrumentiert zurück,
   und nach der Entfernung ist kein Hook-Eintrag mehr nötig.

## 2026-10-17 04:57 — Der Pre-Tool-Wächter mit dem Schalter `llm_config`

Ist `llm_config` an, lässt der Wächter das eigene Manifest
`.loomux/config.toml` der Hook-Wurzel durch, dazu `loomux config set|unset … --yes`
aus einer Shell, die an dieser Wurzel steht, und hängt jeder Ablehnung einen
Satz zum Schalter an. Den Schalter fragt er nur, wenn ein Aufruf das Manifest
oder eine solche Zeile betrifft oder abgelehnt wird. Ein gewöhnlicher Aufruf
liest die Registry nicht öfter als vorher.

`before.exe` ist die Merge-Basis `18566e83`, `after.exe` ist `dca64716`; beide
mit Go 1.27.0 `windows/amd64` gebaut. Rechner: AMD Ryzen 7 9800X3D, Windows 11
Pro.

**Methode.** `after.exe dev bench hooks <fälle> -n 20 --out <scratch>` über
vier Fälle, zwei Durchgänge, mit `LOOMUX_STATE_DIR` auf eine Registry aus einer
Area (`workspace = true`, `llm_config = true`) um ein leeres Projekt im
Temp-Verzeichnis. Die Nutzlast ist ein `Write` mit absolutem Pfad auf
`src/a.go` bzw. auf `.loomux/config.toml`, der Hook läuft mit
`--host claude --root <projekt>`.

| Fall | Durchgang | kalt (1. Lauf) | warm Median | warm Min | warm Max | Exit |
|---|---|---:|---:|---:|---:|---|
| before: Write src/a.go, Schalter an | 1 | 435,5 ms | 9,4 ms | 8,5 ms | 10,0 ms | 0 |
| after: Write src/a.go, Schalter an | 1 | 10,5 ms | 8,5 ms | 8,0 ms | 9,5 ms | 0 |
| before: Write .loomux/config.toml, Schalter an | 1 | 9,5 ms | 9,0 ms | 8,1 ms | 11,5 ms | 2 |
| after: Write .loomux/config.toml, Schalter an | 1 | 12,5 ms | 9,0 ms | 8,2 ms | 16,0 ms | 0 |
| before: Write src/a.go, Schalter an | 2 | 11,5 ms | 9,5 ms | 9,0 ms | 10,0 ms | 0 |
| after: Write src/a.go, Schalter an | 2 | 11,5 ms | 8,5 ms | 8,0 ms | 9,0 ms | 0 |
| before: Write .loomux/config.toml, Schalter an | 2 | 9,5 ms | 9,0 ms | 8,5 ms | 15,5 ms | 2 |
| after: Write .loomux/config.toml, Schalter an | 2 | 9,5 ms | 9,0 ms | 8,5 ms | 9,6 ms | 0 |

**Kernergebnisse**

1. **Ein Write außerhalb des Manifests bleibt im Rauschen:** warm 8,5 ms
   nachher gegen 9,4 und 9,5 ms vorher. Der Wächter fragt den Schalter dort
   nicht.
2. **Ein Write auf das Manifest mit Schalter an kostet keine messbare Zeit:**
   warm 9,0 ms in beiden Durchgängen. `after` lässt ihn durch (Exit 0),
   `before` lehnte ihn in derselben Zeit ab (Exit 2). Das zusätzliche Lesen
   der Registry in `AreaAt` geht im Prozessstart unter.
3. Die 435,5 ms kalt im ersten Durchgang sind der erste Start des frisch
   gebauten `before.exe`, nicht der Wächter; im zweiten Durchgang liegt
   derselbe Fall bei 11,5 ms.
## 2026-10-17 08:09 — Der Wächter zählt die Links eines Schreibziels

Worktree `.claude/worktrees/gifted-raman-6c1008`. `before.exe` ist
`18566e83`, gebaut aus `git archive` im Scratchpad; `after.exe` ist der Code
des Zweigs, der jedes bestehende Schreibziel in beiden Stufen auf mehr als
einen Link prüft. Beide gebaut mit Go 1.27.0 `windows/amd64`. Maschine: AMD
Ryzen 7 9800X3D, Windows 11 Pro.

**Ziel.** Die Linkzahl kostet je Ziel ein `CreateFile` ohne Zugriffsrechte
und ein `GetFileInformationByHandle`, in der Policy und in der Schranke. Das
darf `pre-tool-use` nicht über 72 ms heben.

**Methode.** `after.exe dev bench hooks testdata/bench/hardlink-hooks.json -n
30 --out <ordner>`, fünf Durchgänge von 08:09:12 bis 08:10:26, before und
after abwechselnd, das jeweilige Binary vor jedem Durchgang auf das Binary
kopiert, das `argv` nennt. Vier Fälle gegen diesen Worktree mit echtem
Zustandsordner und echter Registry: `Edit` auf das bestehende `README.md`,
`Write` auf eine Datei, die es nicht gibt, `echo x >> README.md` und `git
status`. Die stdin-Nutzlasten liegen im Scratchpad der Sitzung und sind nicht
eingecheckt. Die Tabelle nennt den Median der fünf Durchgangs-Mediane, warm
über je 30 Läufe, das kleinste Minimum und kalt als Median der fünf ersten
Läufe. Alle Läufe endeten mit Exit 0.

| Fall | before kalt | after kalt | before warm Median | after warm Median | before warm Min | after warm Min |
|---|---:|---:|---:|---:|---:|---:|
| `Edit` einer bestehenden Datei | 932,7 ms | 1125,6 ms | 15,0 ms | 15,5 ms | 11,5 ms | 11,5 ms |
| `Write` einer neuen Datei | 18,0 ms | 20,0 ms | 16,7 ms | 14,5 ms | 12,0 ms | 12,5 ms |
| `Bash` `echo x >> README.md` | 11,5 ms | 13,0 ms | 11,2 ms | 10,5 ms | 9,0 ms | 9,0 ms |
| `Bash` `git status` | 11,5 ms | 10,5 ms | 10,5 ms | 9,8 ms | 9,0 ms | 8,5 ms |

### Lesart

1. **Die Linkzahl kostet keine messbare Zeit.** Jeder warme Median liegt
   innerhalb von 2,2 ms um `before`, in beide Richtungen, und weit unter
   72 ms. Einzelne warme Läufe beider Binaries erreichen 200 bis 300 ms; der
   erste Durchgang trägt sie gehäuft (after 240 ms Median beim `Edit`, before
   26 ms), die übrigen vier kaum.
2. **Der kalte Lauf des ersten Falls** ist der erste Start eines frisch
   kopierten Binarys, nicht der Wächter: zwei Gegendurchgänge mit after vor
   before ergaben kalt 946 und 967 ms für after, 887 und 1117 ms für before.


## 2026-10-19 09:12 — GDScript von Godot 3 und 4: Graph-Build auf space

**Ziel.** Die Formen von Godot 3 neben denen von Godot 4 zu lesen (`.f()`,
`setget`, `yield`, Signale und Methoden per String), dazu
Szenenverbindungen, Szenen-Autoloads, `uid://`-Pfade und
`@abstract`-Funktionen, darf den Build eines Godot-4-Projekts nicht
verlangsamen und keine seiner Kanten kosten.

**Methode.** Binary aus `origin/master` (`chore(release): v1.10.2`) gegen
Zweig `feat/gdscript-godot-lines`, beide mit `go build` gebaut. Sie liefen auf
einem frischen Klon von `space` auf `5e72f83f` (650 `.uid`-Dateien unter
1360 Godot-Dateien). Kalt ist `graph build --no-reuse`, warm der nächste
`graph build`; je drei Läufe, die Zeit des Builds selbst. Windows 11 Pro.
Die Kantenmengen beider Graphen wurden nach Quelle, Relation und Ziel
verglichen.

| Messgröße | Vorher | Nachher |
| --- | ---: | ---: |
| Dateien des Godot-Projekts | 710 | 1360 (650 `.uid`, kein Knoten) |
| Knoten | 9412 | 9661 |
| Kanten | 38125 | 38683 |
| contains / calls / imports / extends / references | 8702 / 18525 / 206 / 327 / 10365 | 8951 / 18539 / 206 / 327 / 10660 |
| Parse-Fehler | 104 in 3 Dateien | 104 in 3 Dateien |
| Kalter Build, drei Läufe | 1,590 / 1,607 / 1,621 s | 1,695 / 1,609 / 1,638 s |
| Warmer Build, drei Läufe | 676 / 680 / 680 ms | 689 / 675 / 684 ms |

**Erkenntnisse**

1. **Keine Kante geht verloren**: Von den Kanten des alten Graphen fehlt im
   neuen keine, 558 sind neu.
2. **Die 249 neuen Knoten sind alle `@abstract`-Funktionen** des Addons
   gdUnit4 (Godot 4.5), die ohne Rumpf vorher keinen Knoten bekamen.
3. **Die 295 neuen Referenzen** sind an `connect` übergebene Handler,
   Callables in Dictionaries (`TYPE_PROJECTION: _on_type_Projection`) und
   Handler und Signale aus Szenenverbindungen; die 14 neuen Aufrufe sind
   `call_deferred` und `rpc` per Name. Drei davon wurden am Quelltext geprüft.
4. **Die Build-Zeit bewegt sich nicht**: kalt und warm bleiben in der Streuung
   der Läufe eines Binarys. Die 650 `.uid`-Dateien werden gelesen und
   gehasht, aber nicht geparst.

## 2026-11-03 23:15 — Basis für den Grep-Index: was `graph grep` heute kostet

**Ziel.** Die Basis, die ein Trigramm-Index schlagen muss, vor jeder Änderung
gemessen: die Kosten von `loomux graph grep` über die Dateiliste des Graphen,
kalt und warm, dazu die Größe beider Korpora, damit spätere Einträge einen
Nenner haben.

**Methode.** Binary aus Zweig `docs/tgrep-loomux-fusion` (`1816634d`), gebaut
mit `go build -o bin/loomux.exe ./cmd/loomux`. Kalt ist `graph build
--no-reuse` (die Zeit des Builds selbst steht unten); warm sind fünf Läufe von
`graph grep <muster> --no-refresh --json` mit dem Median und dem kleinsten und
größten Wert daneben, damit die Streuung sichtbar ist. Muster: ein Literal
(`func Search`), eine Alternation (`Search|Grep`), ein Muster ohne Literal
(`[A-Z]{3}\w+`) und ein fallunabhängiges (`-i search`). Eine weitere Reihe
schickt dasselbe Literal durch die Freshness-Probe (`graph grep 'func Search'
--json`, ohne `--no-refresh`). Jede Zeit enthält den Prozessstart. Windows 11
Pro, Repository `loomux` auf diesem Commit.

| Messgröße | Wert |
| --- | ---: |
| Kalter `graph build --no-reuse`, Bericht des Builds | 1,278 s |
| Kalter Build, Uhrzeit des Aufrufs | 1,329 s |
| Dateien des Graphen | 1136 |
| Knoten (Symbole) | 12296 |
| Kanten | 46110 (12296 contains, 26800 calls, 7014 imports) |
| `wiring.json` | 15 635 411 Bytes |
| Dateien, die git listet (getrackt + untracked-unignored) | 8372 + 23 |
| Bytes dieser Dateien | 16 960 190 |

| Muster | Warmer Median | Min | Max |
| --- | ---: | ---: | ---: |
| `func Search` (Literal) | 142,1 ms | 131,0 ms | 149,6 ms |
| `Search|Grep` (Alternation) | 273,5 ms | 250,7 ms | 289,2 ms |
| `[A-Z]{3}\w+` (ohne Literal) | 241,6 ms | 230,6 ms | 249,7 ms |
| `-i search` | 275,9 ms | 264,5 ms | 346,3 ms |
| `func Search` mit Freshness-Probe | 223,5 ms | — | — |

**Erkenntnisse**

1. **Der Korpus ist die Geschichte, nicht der Graph.** Der Graph indiziert 1136
   Dateien; git listet 8395 Pfade. Eine Suche, die heute nur die Dateiliste des
   Graphen sieht, verfehlt den größten Teil des Repositories — genau das ändert
   der vierte Durchgang des Designs.
2. **Ein Scan kostet 142 ms für ein Literal und 276 ms für `-i`** auf 16,96 MB.
   Der Index muss diese Zahlen auf dem größeren Korpus schlagen, nicht auf
   diesem.
3. **Die Freshness-Probe ist nicht kostenlos**: 223,5 ms gegen 142,1 ms für
   dasselbe Literal, eine Abfrage mit Refresh zahlt heute also rund 80 ms für
   Walk und Stat-Vergleich.
4. **Kein tgrep-Vergleich.** Die Binary ist auf dieser Maschine nicht auf
   `PATH`; das Gate aus Teil C des Plans kann deshalb noch nicht laufen. Es ist
   hier als nicht messbar vermerkt und wird nach `C1` gemessen.
## 2026-11-04 20:05 — Der Trigramm-Index auf dem Suchkorpus: kalter Build, warme Suche, Freshness-Probe

Der Suchkorpus von `graph grep` hat sich in diesem Branch geändert: Er ist
jetzt jede Textdatei, die git nicht ignoriert (Punktverzeichnisse bleiben
draußen, Binärdateien und Dateien über dem Größenlimit werden gezählt und
übersprungen), nicht mehr die Dateiliste des Graphen. `graph build` schreibt
dafür einen Trigramm-Index neben den Graphen
(`.loomux/state/graph/cache/trigram.idx`), und `graph grep` antwortet aus
diesem Index, wenn das Muster eine Literalbedingung hat, sonst aus einem Scan
derselben Liste. Basis ist der Eintrag vom 2026-11-03 23:15. Gleiche Maschine,
gleiches Repository, Windows 11 Pro; der Korpus ist von den 1136 Dateien des
Graphen auf den unten gemessenen Suchkorpus gewachsen, der Vergleich gilt also
einem anderen Korpus, nicht einer anderen Maschine.

Methode: ein kalter `graph build --no-reuse`, dann fünf warme Läufe je Muster
mit `--no-refresh --json`, Median und Spanne der fünf; eine weitere Reihe
schickt das Literal durch die Freshness-Probe (`graph grep 'func Search'
--json`). Jede Zeit enthält den Prozessstart. Die Muster sind die der Basis:
Literal (`func Search`), Alternation (`Search|Grep`), ohne Literal
(`[A-Z]{3}\w+`), fallunabhängig (`-i search`).

| Messgröße | Wert |
| --- | ---: |
| Kalter `graph build --no-reuse`, Bericht des Builds | 3,494 s |
| Kalter Build, Uhrzeit des Aufrufs | 3,397 s |
| Dateien des Graphen | 1166 |
| Knoten (Symbole) | 13772 |
| Kanten | 47184 (12606 contains, 27402 calls, 7176 imports) |
| `wiring.json` | 15 997 261 Bytes |
| Dateien des Suchkorpus | 7648 |
| Bytes dieser Dateien | 15 663 204 |
| Übersprungene Binärdateien | 6 (292 185 Bytes) |
| Ignorierte Dateien (gezählt, nicht durchsucht) | 12 |
| `cache/corpus.json` | 2 341 282 Bytes |
| `cache/trigram.idx` | 13 134 390 Bytes |
| Index als Anteil der Korpus-Bytes | 83,9 % |

| Muster | Warmer Median | Min | Max | Median der Basis |
| --- | ---: | ---: | ---: | ---: |
| `func Search` (Literal) | 288,6 ms | 279,6 ms | 289,9 ms | 142,1 ms |
| `Search|Grep` (Alternation) | 459,8 ms | 431,4 ms | 465,3 ms | 273,5 ms |
| `[A-Z]{3}\w+` (ohne Literal) | 796,9 ms | 765,8 ms | 811,0 ms | 241,6 ms |
| `-i search` | 371,1 ms | 363,5 ms | 378,9 ms | 275,9 ms |
| `func Search` mit Freshness-Probe | 417,8 ms | — | — | 223,5 ms |

**Erkenntnisse**

1. **Der Korpus ist 6,7-mal größer geworden; ein warmes Literal ist 2,0-mal
   langsamer.** Aus 1136 Graphdateien wurden 7648 Suchdateien mit 15,66 MB
   Text. Ein Literal kostet 288,6 ms; der Index erspart nur das Lesen von
   Dateien ohne passendes Trigramm, der Walk über 7678 Verzeichniseinträge und
   der Stat-Vergleich bleiben — und die sind der größte Teil der Zeit.
2. **Ein Muster ohne Literal scannt alle 7648 Dateien**: 796,9 ms. Diesen Pfad
   gab es vorher auch; er ist erwartbar teuer, der Index kann
   `[A-Z]{3}\w+` nicht eingrenzen.
3. **Die Freshness-Probe kostet 129 ms** (417,8 ms gegen 288,6 ms für dasselbe
   Literal). Sie geht den Baum entlang und vergleicht Größe und mtime; ein
   sauberer Baum antwortet aus dem Record ohne git-Aufruf.
4. **Beide Performance-Ziele des Designs werden in diesem Repository
   verfehlt.** Das warme Ziel von unter 50 ms und das Index-Ziel von unter 10 %
   der Korpus-Bytes (83,9 %) sind Entwurfszahlen, keine Gates; das Gate des
   Plans ist der Vergleich gegen tgrep in Teil C, und der ist offen. Der kalte
   Build kostet 3,494 s gegen 1,278 s der Basis (+173 %) — über dem
   Entwurfsziel von 20 % Build-Overhead —, weil derselbe Durchgang jetzt 7648
   Dateien hasht und indiziert statt 1136.
5. **Die Ignore-Semantik stimmt in diesem Repository mit git überein.** Ein
   Orakel-Lauf über 7678 besuchte Dateien fand keine Abweichung gegen
   `git check-ignore --stdin`. Der gewählte Korpus (7648 Dateien) unterscheidet
   sich von `git ls-files --cached --others --exclude-standard` (8426) genau in
   den erwarteten Klassen: 778 Dateien unter Punktverzeichnissen, die der Walk
   nicht betritt, 6 Pfade, die git C-quotet (Nicht-ASCII-Namen), und dieselben
   6 Pfade ungequotet auf unserer Seite; keine unerklärte Abweichung.

**Offen**: der tgrep-Vergleich aus Teil C, eine Entscheidung über eine
Kompression des Index (83,9 % sind zu groß für das Entwurfsziel) und der
Build-Overhead über dem Entwurfsziel.

## 2026-11-06 11:35 — Das Gate gegen tgrep (Teil C)

Gemessen auf Windows x86_64. tgrep ist Messwerkzeug, nie Laufzeit-Abhängigkeit
des Plugins: Version **1.2.3**, über WinGet installiert als
`C:\Users\micro\AppData\Local\Microsoft\WinGet\Packages\Microsoft.tgrep_Microsoft.Winget.Source_8wekyb3d8bbwe\tgrep.exe`,
nur per absolutem Pfad aufgerufen. loomux ist `bin\loomux.exe` des
Fusionsbranchs.

**Methode.** Dasselbe Repository, dieselben Ignore-Regeln, dieselbe
Größenpolitik (beide standardmäßig 64 MiB), dieselben Muster: ein Literal
(`func Search`), eine Alternation (`Search|Grep`), ein Muster ohne Literal
(`[A-Z]{3}\w+`) und `-i` mit einem ASCII-Muster (`func search`). Beide Seiten
lesen ASCII-Klassen: tgrep läuft mit `--no-unicode`, Go-RE2 ist standardmäßig
ASCII. Verglichen wird die Menge aller `(path, line)`-Paare. Kalt ist der erste
Lauf nach einem Neuaufbau, dessen Build-Zeit getrennt steht; warm ist der
Median aus fünf Läufen nach einem Vorlauf. Der Dateicache des Systems wird
nicht geleert.

**Gleichheit des Korpus.** tgrep zählt im Walk 7668 Dateien, loomux 7662; die
sechs Unterschiede sind Binärdateien, die loomux am ersten NUL-Byte verwirft
(`.gz`, `.idx`, drei `testdata`/`index`-Dateien, ein verschlüsseltes PDF).
tgrep indiziert intern 8419 Dateien, antwortet aber im selben Ignore-Bereich:
für alle vier Muster sind die `(path, line)`-Mengen identisch (24, 790, 8931
und 27 Treffer), mit `truncated_hits == 0` auf der loomux-Seite.

**Build.** loomux `graph build --no-reuse`: 3829 ms Wanduhr (3,758 s Bericht).
tgrep `index --index-path .cache\tgrep-index .`: 503 ms (Index 101770 Trigramme,
8419 Dateien).

| Muster | Kalt loomux | Kalt tgrep | Warm loomux | Warm tgrep |
| --- | ---: | ---: | ---: | ---: |
| `func Search` (Literal) | 421,3 ms | 23,6 ms | 279,3 ms | 21,2 ms |
| `Search|Grep` (Alternation) | 650,1 ms | 58,9 ms | 427,5 ms | 51,3 ms |
| `[A-Z]{3}\w+` (ohne Literal) | 954,0 ms | 4.297,8 ms | 817,4 ms | 4.621,7 ms |
| `-i func search` | 484,6 ms | 70,7 ms | 306,6 ms | 82,3 ms |

**Zweiter Korpus `iam_backend`.** Der echte Baum ist nicht an Ort und Stelle
messbar: ein Prozess dieser Sitzung darf außerhalb des Arbeitsbereichs keinen
Zustand anlegen (`graph build --root C:\Users\micro\Documents\#GIT\iam_backend`
scheitert mit `Zugriff verweigert` beim ersten `.loomux`-Schreiben). Sein
`.loomux` enthält außerdem keinen Trigramm-Index. Der Korpus wurde deshalb aus
tgrep's 517-Dateien-Liste in einen Scratch-Baum im Arbeitsbereich kopiert und
dieselbe Methode dort gefahren; 515 Dateien liegen in loomux' Korpus (die zwei
`.mo`-Dateien sind binär). Die `(path, line)`-Mengen sind wieder für alle vier
Muster identisch (0, 50, 11338, 0 Treffer). Build: loomux 3,2 s, tgrep 0,2 s.

| Muster | Kalt loomux | Kalt tgrep | Warm loomux | Warm tgrep |
| --- | ---: | ---: | ---: | ---: |
| `func Search` (Literal) | 198,2 ms | 24,2 ms | 124,7 ms | 31,6 ms |
| `Search|Grep` (Alternation) | 310,7 ms | 38,0 ms | 227,2 ms | 40,8 ms |
| `[A-Z]{3}\w+` (ohne Literal) | 538,0 ms | 408,7 ms | 577,9 ms | 434,0 ms |
| `-i func search` | 123,3 ms | 18,2 ms | 121,6 ms | 24,1 ms |

**Kernbefunde**

1. **Das Gate scheitert.** Es verlangt Median loomux höchstens Median tgrep für
   jedes Muster und jeden Korpus. Im Repository ist loomux bei drei von vier
   Mustern langsamer (Literal 13-mal, Alternation 8-mal, `-i` 3,7-mal) und
   gewinnt nur, wo tgrep keinen Index hat: ein Muster ohne Literal (817 ms
   gegen 4.622 ms). Im zweiten Korpus gewinnt es Literal und Muster ohne
   Literal und verliert Alternation und `-i`.
2. **Die Kosten sind der Prozessstart, nicht die Suche.** loomux lädt bei jedem
   Aufruf die 16 MB große Wiring-Datei und den 13 MB großen Trigramm-Index;
   tgrep beantwortet ein warmes Literal in 21 ms aus seinem Index. Ein Daemon
   würde das Bild ändern, aber der Entwurf hält loomux als Einmal-Binary.
   **Korrigiert (2026-11-08):** Die Profile der Startlücken-Untersuchung
   zeigen als Kosten zwei serielle Walks pro Aufruf, das Dekodieren von
   `wiring.json` und einen vollen Neubau bei jeder Drift, nicht das Laden des
   Index. Siehe [das Research-Dokument](../.superpowers/research/2026-11-07-grep-startluecke.md)
   und den Eintrag „2026-11-08 18:48 — Abnahme des Starts von graph grep“ unten.
3. **Die Treffermengen stimmen exakt.** In beiden Korpora ergeben alle vier
   Muster identische `(path, line)`-Mengen, auch die 8931 Treffer ohne Literal
   im Repository. Die Fusion ist korrekt; sie ist noch nicht schnell genug, um
   tgrep zu ersetzen.
4. **Folgen.** Teil C4 (tgrep entfernen, `dsh-tgrep` abschalten) wird nicht
   ausgeführt. tgrep bleibt als Messwerkzeug verfügbar und `dsh-tgrep` bleibt
   aktiv; `dsh-loomux` ist daneben installiert, und welches `grep` antwortet,
   entscheidet das Profil nach einem Neustart.

**Offen**: den Startvorsprung schließen (verzögertes Laden des Index, kleinere
Wiring-Datei oder ein residenter Prozess) und die Profilfrage, welches Plugin
`grep` besitzt.
**Korrigiert (2026-11-08):** Die Arbeit an der Startlücke kam ohne residenten
Prozess aus, mit einem parallelen einzigen Walk, abgebildeten Beiakten und
einem Drift-Overlay. Ihre Abnahme verfehlt die Schwelle für den ersten Aufruf
nach einem Commit, und ob die Lücke als geschlossen gilt, entscheidet der
Mensch; siehe den Eintrag „2026-11-08 18:48 — Abnahme des Starts
von graph grep“ unten und [das Research-Dokument](../.superpowers/research/2026-11-07-grep-startluecke.md).
Die Profilfrage bleibt offen.


## 2026-11-08 18:48 — Abnahme des Starts von graph grep

Gemessen unter Windows x86_64 (Go 1.27.3, tgrep 1.2.3 aus WinGet, nur über den
absoluten Pfad aufgerufen) und unter Linux in WSL2 (Kernel 6.6.114.1, ext4, GNU
grep 3.12). Alt ist `loomux.exe` aus `bab2f74e`, neu der Stand von
`feat/grep-startup` (`a516c28e`), beide mit `CGO_ENABLED=0`.

**Methode.** `acceptance.py` (PEP 723, im
[Research-Ordner](../.superpowers/research/2026-11-07-grep-startluecke/))
klont den Baum auf `a516c28e` (8490 verfolgte Dateien) zweimal in ein
temporäres Verzeichnis, einen Klon je Binary, damit jedes seinen eigenen
Zustand behält; der Worktree selbst bleibt unberührt. tgreps Index liegt
außerhalb des Baums. Jeder Aufruf ist `graph grep -- <muster> --json --channel
cloud --max-hits 300`, so wie `dsh-loomux` ihn absetzt. Muster: Literal
`func Search`, Alternation `Search|Grep`, `-i func search`, ohne Literal
`[A-Z]{3}\w+`. Ein Aufwärmlauf, dann 11 verschränkte Läufe je Variante; es
zählt der Median. Szenarien: sauberer Baum; 20 Go-Dateien unter
`internal/brain` nach dem Build geändert (jeder Aufruf beginnt beim Zustand des
sauberen Builds, der vor dem Aufruf zurückgespielt wird); die Änderung
committet (erster Aufruf: Zustand vor jedem Aufruf zurückgespielt; spätere
Aufrufe: der erste hat den neuen Stempel des git-Index gespeichert);
`--trust-index` auf dem sauberen Baum. Die Schwellen sind die Ziele des
Designs plus 20 % Toleranz. Der Windows-Lauf lief dreimal; Lauf 2 lief bei
belasteter Maschine (Graph-Builds 42,6 s und 31,3 s statt 20–22 s und
17–18 s) und steht gesondert. Die Last hat nicht alle Werkzeuge um denselben
Faktor gebremst; siehe „Lauf 2“ unten. Rohdaten: `acceptance-windows-run{1,2,3}.json` und
`acceptance-wsl.txt`.

**Gleiche Treffer.** In allen drei Läufen und allen vier Mustern sind die
Gruppen von alt und neu (Pfad, Symbol, `in_degree`, Trefferzeilen) auf dem
sauberen Baum gleich, und neu mit `--trust-index` liefert dasselbe JSON wie neu
ohne, bis auf `index` und `index_built`. Nach der Änderung und nach dem Commit
stimmen die `(path, line)`-Mengen von alt (baut neu) und neu (Overlay) überein.
Treffer: 35, 929, 47 und 9075 auf dem sauberen Baum; 55, 949, 67 und 9075 nach
der Änderung. Neu meldet nach Änderung und Commit `overlay` und mit
`--trust-index` `trusted`.

**Sauberer Baum, Windows** (Median in ms, Lauf 1 / Lauf 3):

| Muster | alt | neu | Schwelle | neu `--trust-index` | tgrep | Schwelle 1,2 × tgrep |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `func Search` | 492,5 / 494,5 | 74,4 / 73,3 | 108 | 24,4 / 24,9 | 26,6 / 26,6 | 31,9 / 31,9 |
| `Search\|Grep` | 664,2 / 615,0 | 113,2 / 102,5 | 132 | 69,6 / 64,0 | 71,8 / 65,9 | 86,2 / 79,1 |
| `-i func search` | 515,7 / 463,7 | 82,5 / 70,6 | 114 | 34,7 / 30,5 | 103,5 / 96,2 | 124,2 / 115,4 |
| `[A-Z]{3}\w+` | 1066,7 / 1057,3 | 246,2 / 226,0 | 324 | 205,5 / 186,1 | 5118,9 / 4920,9 | — |

**Nach Änderung an 20 Dateien, Windows** (Median in ms, Lauf 1 / Lauf 3;
Schwelle 420):

| Muster | alt | neu |
| --- | ---: | ---: |
| `func Search` | 3963,0 / 3962,3 | 105,9 / 99,1 |
| `Search\|Grep` | 4099,6 / 4078,9 | 141,1 / 135,0 |
| `-i func search` | 3989,8 / 4070,7 | 113,3 / 107,6 |
| `[A-Z]{3}\w+` | 4711,2 / 4811,6 | 294,2 / 303,6 |

**Nach dem Commit der Änderung, Windows** (Median in ms, Lauf 1 / Lauf 3;
Schwelle 108 für das Literal):

| Muster | alt | neu, erster Aufruf | neu, spätere Aufrufe |
| --- | ---: | ---: | ---: |
| `func Search` | 4356,5 / 4182,2 | **203,2 / 180,6** | 65,3 / 82,2 |
| `Search\|Grep` | 4209,3 / 4353,5 | 219,5 / 229,5 | 116,0 / 122,1 |
| `-i func search` | 3929,1 / 4184,7 | 186,7 / 187,8 | 85,2 / 86,4 |
| `[A-Z]{3}\w+` | 4796,8 / 4648,2 | 387,2 / 341,4 | 278,9 / 230,8 |

**Lauf 2 (belastete Maschine).** Sauber, neu: 254,1, 406,0, 167,8 und
276,4 ms; `--trust-index`: 54,8, 271,4, 67,4 ms gegen tgrep 38,8, 91,7,
130,2 ms. Nach der Änderung: 102,6, 161,6, 121,5, 279,1 ms. Nach dem Commit,
erster Aufruf: 190,9, 236,0, 181,5, 352,1 ms; spätere Aufrufe 75,0, 160,9,
91,7, 256,4 ms. Auf dem sauberen Baum verfehlt dieser Lauf fünf weitere
Schwellen: Literal, Alternation und `-i` im Prüfmodus sowie `--trust-index`
bei Literal und Alternation. Die Last traf nicht alle Werkzeuge gleich. Von
Lauf 1 zu Lauf 2 wurde alt 1,08- bis 1,51-mal langsamer und tgrep 1,07- bis
1,46-mal, neu im Prüfmodus aber 3,4-mal beim Literal (74,4 auf 254,1 ms),
3,6-mal bei der Alternation und 2,0-mal bei `-i`, und neu mit
`--trust-index` 2,2-mal beim Literal und 3,9-mal bei der Alternation (69,6 auf
271,4 ms, während tgrep von 71,8 auf 91,7 ms ging). Die Daten zeigen Lauf 2
also nicht als bloß belastete Kopie der Läufe 1 und 3, und die Ursache der
stärkeren Verlangsamung von neu ist nicht bekannt. Ob Lauf 2 zählt,
entscheidet der Mensch.

**Linux (WSL2, ext4)**, `acceptance-wsl.sh` auf einem `git archive` desselben
Baums, nur neu, Prüfmodus, gegen `grep -rnE --exclude-dir=.git
--exclude-dir=.loomux` (Median aus 11 in ms; Schwelle 1,2 × grep). grep
durchsucht jede Datei des Baums und gibt mehr Zeilen aus (74, 1098, 94, 10718),
als loomux in seinem Korpus Treffer hat (35, 929, 47, 9075, wie unter
Windows). Build 2,8 s.

| Muster | grep mit Ausschlüssen | loomux | Ergebnis |
| --- | ---: | ---: | --- |
| `func Search` | 42,3 | 37,8 | bestanden |
| `Search\|Grep` | 65,8 | 70,0 | bestanden |
| `-i func search` | 55,9 | 46,9 | bestanden |
| `[A-Z]{3}\w+` | 146,3 | 103,2 | bestanden |

**Nachtrag: der erste Aufruf nach einem Commit (2026-11-08, `597b49c7`).**
Im Prozess profiliert auf dem Baum von `acceptance.py` nach dem Commit (8497
Dateien, Record 2,36 MB JSON plus 1,57 MB Spiegel), Median aus 14 Aufrufen.
Ohne bewegten git-Index kostet die Sonde (Record, Walk, beide Driften) etwa
65 ms. Der bewegte Index fügte drei Schritte hinzu, einen nach dem anderen:
`git ls-files -z --cached` 48 ms, ein zweites Lesen des Records, um zu prüfen,
dass kein Neubau ihn ersetzt hat, 9 ms, und das Neustempeln über
`corpus.Write` 14 ms (davon `MarshalIndent` des ganzen Records 9–10 ms, gob
2–3 ms, die beiden Dateischreibvorgänge etwa 1,5 ms). Die Behebung:

- git listet die verfolgten Dateien in einer Goroutine, während der Baum
  gelaufen wird; die Sonde wartet darauf, bevor sie zurückkehrt. Nur `grep`
  startet das, die Driftprüfung des Wächters nicht.
- Die Prüfung auf einen nebenläufigen Neubau vergleicht den Stempel der
  Record-Datei, genommen, bevor die Sonde sie las, statt den Record noch
  einmal zu lesen.
- `corpus.Restamp` liest die JSON-Bytes, ersetzt nur das Objekt
  `index_stamp`, tauscht die Datei ein und schreibt den Spiegel neu. Das
  Ergebnis ist byte-gleich mit dem, was `Write` schreibt; ein Record in einem
  anderen Layout wird ganz geschrieben.

Danach im Prozess: Sonde mit dem git-Aufruf daneben 75–80 ms statt 65 + 48 ms,
das Neustempeln 7–9 ms. Gepaart auf einem Baum, mit der Wiederherstellung aus
`acceptance.py` vor jedem Aufruf, verschränkt, Median aus 21 (zwei Serien):
alter Stand `81086940` 189,4 / 176,9 ms, neuer Stand 136,5 / 131,7 ms, neuer
Stand auf einem Zustand, der den neuen Stempel schon trägt (der Boden eines
wiederhergestellten ersten Aufrufs), 114,4 / 105,1 ms. Der bewegte Index
kostet über diesem Boden jetzt etwa 22–27 ms statt 72–75 ms. Die Treffer sind
unverändert (die Trefferprüfungen aller drei Läufe unten bestehen).

Die drei Läufe von `acceptance.py` auf `597b49c7` (Rohdaten
`acceptance-windows-run{4,5,6}.json`) liefen durchgehend auf einem belasteten
Rechner (CPU auch ohne den Benchmark bei 100 %, Graph-Builds 17,9–55,6 s statt
17–22 s, alt im Prüfmodus 484–1487 ms statt 492–495 ms für das Literal). Nach
dem Commit, Literal, erster Aufruf / spätere Aufrufe: 267,6 / 450,2, 154,6 /
93,1 und 136,7 / 71,4 ms; nach der Änderung, Literal: 119,0, 134,0 und
110,5 ms. Lauf 4 ist nach dem Commit unbrauchbar (spätere Aufrufe langsamer als
erste, alt mit Alternation 13,6 s). Lauf 5 verfehlt neun Schwellen, Lauf 6
vier (Literal, Alternation und `-i` im Prüfmodus auf dem sauberen Baum und den
ersten Aufruf nach dem Commit). Kein Lauf erreicht 108 ms für den ersten
Aufruf nach einem Commit.

`--trust-index` mit der Alternation: 70,7 / 70,6 (tgrep), 273,6 / 123,0 und
105,6 / 92,9 ms in den Läufen 4 bis 6. Lauf 5, der am stärksten belastete,
wiederholt das Bild von Lauf 2 (neu leidet unter der Last stärker als tgrep);
die Läufe 4 und 6 bestehen. Der Ausreißer tritt nur unter Last auf; seine
Ursache wurde nicht weiter untersucht.

**Zweiter Nachtrag: die Messung und der git-Index (2026-11-09,
`9d7b6648`).** Zwei Änderungen, getrennt gemessen:

- **Methode.** Bis Lauf 6 löschte `acceptance.py` vor jedem Aufruf den ganzen
  Zustand (85 MB) und kopierte ihn zurück. Der gemessene Aufruf öffnete dann
  frisch geschriebene Dateien zum ersten Mal (Virenscan, Dateicache). Ein
  Zustand, den ein Build vor langer Zeit geschrieben hat, hat das bezahlt.
  Seit Lauf 7 kopiert die Wiederherstellung nur die Dateien zurück, die ein
  Aufruf verändert hat (Größe oder mtime weichen ab, überzählige werden
  gelöscht), und liest jede kopierte Datei vor dem Aufruf einmal. Die
  Schwellen sind unverändert.
- **Code.** `grep` liest die verfolgten Pfade selbst aus `.git/index`
  (`corpus.IndexTracked`, DIRC Version 2–4), statt `git ls-files` zu
  starten; was der Leser nicht sicher versteht (geteilter oder dünner Index,
  ungemergte Pfade, falsche Prüfsumme, unbekannte Version, fehlende Datei),
  geht weiter an git. Der Build bleibt bei `git ls-files`.

Gepaart auf einem Baum nach dem Commit (alter Stand `7457ee45`, neuer Stand
mit dem Index-Leser), verschränkt, Median aus 15, zwei Serien, auf einem
Rechner bei 100 % CPU: volle Wiederherstellung 160,4 / 140,6 ms (alt) und
151,2 / 129,3 ms (neu); gezielte Wiederherstellung 133,3 / 110,4 ms (alt) und
119,2 / 98,6 ms (neu). Die Methode macht 27–32 ms aus, der Index-Leser
9–14 ms. In der zweiten Serie brauchte ein Zustand, der den neuen Stempel
schon trägt, 92,0 ms und der Aufruf danach 89,9 ms; der erste Aufruf nach
einem Commit kostet also noch etwa 7–9 ms mehr als ein späterer.

Drei Läufe von `acceptance.py` auf `9d7b6648` (Rohdaten
`acceptance-windows-run{7,8,9}.json`; alt ist `d15cdecb`, die Basis des
Zweigs; 8507 Dateien). CPU vor jedem Lauf: 99–100 %. Lauf 7 erwischte in
seiner ersten Phase eine Lastspitze (Graph-Builds 34,2 / 32,1 s gegen
15,5–18,1 s in den Läufen 8 und 9, neu im Prüfmodus 622 ms für das Literal)
und verfehlt sechs Schwellen auf dem sauberen Baum; die Szenarien nach der
Änderung und nach dem Commit besteht er. Die Läufe 8 und 9 bestehen alle
Schwellen. Literal nach dem Commit, erster Aufruf / spätere Aufrufe: 74,0 /
78,7, 80,3 / 66,9 und 80,6 / 71,1 ms (Schwelle 108). Nach der Änderung,
Literal: 250,0, 71,4 und 60,1 ms. `--trust-index` mit der Alternation: 203,4 /
129,5 (tgrep), 67,1 / 70,7 und 63,5 / 68,1 ms. Alle Trefferprüfungen sind in
allen drei Läufen wahr.

**Wiederholung auf einem weniger belasteten Rechner (2026-11-09,
`7ba44719`).** Die Läufe 10 bis 12 (Rohdaten
`acceptance-windows-run{10,11,12}.json`; dieselben Binärdateien wie zuvor,
nur neu stammt vom Kopf des Zweigs, der sich von `9d7b6648` nur in Tests,
Doku und der Rebase unterscheidet; 8512 Dateien; Schwellen unverändert). Der
Rechner war nicht ruhig: Die anderen Sitzungen und VS Code liefen weiter und
ließen sich nicht anhalten. CPU vor jedem Lauf, mit dem Zähler „Processor
Utility“ über 30 s gemessen (die `LoadPercentage`-Werte der Läufe 7 bis 9
oben waren unzuverlässig, die Last lag dort wohl eher bei 50 %):

| Lauf | CPU Mittel / Max | Drei größte Prozesse (Kerne von 16) |
| --- | ---: | --- |
| 10 | 80,2 % / 108 % | `Code` 1,75, `claude` 0,43, `hooks.test` 0,21 |
| 11 | 45,3 % / 86 % | `Code` 1,47, `claude` 0,51, `hooks.test` 0,24 |
| 12 | 43,2 % / 62 % | `Code` 1,79, `go` 1,34, `Godot` 1,33 |

Mediane in ms; bei `--trust-index` steht Wert / Schwelle (1,2-mal tgrep):

| Schwelle | Grenze | Lauf 10 | Lauf 11 | Lauf 12 |
| --- | ---: | ---: | ---: | ---: |
| sauber, Prüfmodus, Literal | 108 | 69,3 | 54,5 | 67,7 |
| sauber, Prüfmodus, Alternation | 132 | 111,5 | 88,4 | 96,3 |
| sauber, Prüfmodus, `-i` | 114 | 74,3 | 59,5 | 70,2 |
| sauber, Prüfmodus, ohne Literal | 324 | **335,0 verfehlt** | 211,1 | **434,7 verfehlt** |
| nach der Änderung, Literal | 420 | 215,7 | 169,1 | 74,7 |
| nach der Änderung, Alternation | 420 | 112,6 | 110,7 | 104,1 |
| nach der Änderung, `-i` | 420 | 212,2 | 70,2 | 121,0 |
| nach der Änderung, ohne Literal | 420 | 283,9 | 181,3 | 230,4 |
| nach dem Commit, Literal, erster Aufruf | 108 | 91,2 | 74,5 | 73,4 |
| `--trust-index`, Literal | 1,2 x tgrep | 21,0 / 27,6 | 18,4 / 25,0 | 23,4 / 28,4 |
| `--trust-index`, Alternation | 1,2 x tgrep | 66,5 / 85,6 | 52,7 / 69,5 | 59,8 / 77,4 |
| `--trust-index`, `-i` | 1,2 x tgrep | 30,6 / 118,4 | 25,9 / 93,0 | 34,3 / 123,2 |
| Urteil | | 1 verfehlt | bestanden | 1 verfehlt |

Literal nach dem Commit, erster Aufruf / spätere Aufrufe: 91,2 / 67,1,
74,5 / 66,9 und 73,4 / 75,2 ms (Schwelle 108); die Vorgabe hält also in allen
drei Läufen. Das Overlay beantwortete jeden Aufruf nach der Änderung und nach
dem Commit, und alle Trefferprüfungen sind wahr.

Verfehlt wird nur das Muster ohne Literal im Prüfmodus auf dem sauberen Baum,
in den Läufen 10 und 12. Dieses Muster hat kein Literal, durchsucht also jede
Datei und berührt weder den Index noch den Commit-Pfad. Lastspitzen ziehen
seinen Median hoch: Die Maxima liegen bei 858 und 902 ms (Lauf 11: 254 ms),
die Minima von 222 und 241 ms unter der Schwelle, und alt (1526 und 1853 ms)
und tgrep (6569 und 6978 ms) sind 1,7- und 2,0-mal (alt) und 1,3- und
1,4-mal (tgrep) langsamer als in Lauf 11 (921 und 4898 ms). Die Läufe 8 und 9
ergaben 224,8 und 232,1 ms. Die Ursache wurde nicht weiter untersucht, und
die Schwelle bleibt, wie sie ist.

**Lauf 13 (2026-11-10, dieselben Binärdateien, neu frisch vom Kopf
gebaut).** Rohdaten `acceptance-windows-run13.json`. Diesmal lief die Messung
im Vordergrund der Sitzung, also ohne die Go-Testsuite des Stop-Hooks
daneben; VS Code und die anderen Sitzungen liefen weiter (`LoadPercentage`
vorher 48–76 %). Lauf 13 besteht alle Schwellen. Mediane in ms:

| Schwelle | Grenze | Lauf 13 |
| --- | ---: | ---: |
| sauber, Prüfmodus, Literal / Alternation / `-i` | 108 / 132 / 114 | 55,7 / 91,0 / 65,1 |
| sauber, Prüfmodus, ohne Literal | 324 | 191,5 |
| nach der Änderung, alle vier Muster | 420 | 61,2 / 91,1 / 65,0 / 236,7 |
| nach dem Commit, Literal, erster / späterer Aufruf | 108 | 65,1 / 56,4 |
| `--trust-index`, Literal / Alternation / `-i` | 1,2 x tgrep | 20,4 / 24,2, 63,9 / 77,6, 28,4 / 109,9 |
| Urteil | | bestanden |

Alle Trefferprüfungen sind wahr. tgrep braucht für das Muster ohne Literal
4471 ms, neu 191,5 ms.

**Läufe 14 und 15 (2026-11-10/11, `6edee97c`).** Rohdaten
`acceptance-windows-run{14,15}.json`. Alt ist frisch aus `master` (v1.20.0)
gebaut, neu aus dem Kopf des Zweigs nach der Rebase auf `master`. VS Code und
die anderen Sitzungen liefen weiter; `LoadPercentage` vor Lauf 14 51 %, vor
Lauf 15 15–40 %. Beide Läufe bestehen alle Schwellen, alle Trefferprüfungen
sind wahr. Sauberer Baum, Mediane in ms (Lauf 14 / Lauf 15):

| Muster | alt | neu | neu `--trust-index` | tgrep |
| --- | ---: | ---: | ---: | ---: |
| `func Search` | 355,1 / 352,6 | 52,0 / 48,0 | 19,2 / 18,3 | 19,4 / 19,1 |
| `Search\|Grep` | 483,5 / 473,0 | 78,7 / 69,1 | 50,2 / 44,3 | 54,9 / 53,6 |
| `-i func search` | 365,9 / 380,9 | 59,7 / 56,5 | 28,0 / 26,5 | 79,1 / 75,3 |
| `[A-Z]{3}\w+` | 913,6 / 781,6 | 181,1 / 140,8 | 137,8 / 105,1 | 4000,7 / 4111,9 |

Nach der Änderung braucht neu 57,9 / 51,0, 126,8 / 77,3, 58,4 / 58,0 und
132,9 / 127,9 ms (alt 2,8–3,6 s), nach dem Commit im ersten Aufruf 55,3 /
56,1, 78,4 / 81,9, 64,1 / 62,2 und 132,8 / 145,1 ms.

**Schnitt über alle Läufe.** `averages.py` im Research-Ordner rechnet je Lauf
die Zeit von neu in Prozent von tgrep (sauberer Baum) und von alt und mittelt
diese Prozente. Hohe Last sind die Läufe, die diese Seite als belastet führt
(2, 4, 5, 6, 7 und 10: CPU bei 80–100 % oder Graph-Builds deutlich über
20 s); die Läufe 1, 3, 8, 9 und 11 bis 15 zählen als niedrige Last. Die Läufe
8 und 9 zeigten 99–100 % `LoadPercentage`, der Wert gilt aber als
unzuverlässig, und ihre Builds lagen bei 16 s. Die Läufe messen nicht alle
denselben Code: 1 bis 3 `a516c28e`, 4 bis 6 `597b49c7`, 7 bis 12 `9d7b6648`
und `7ba44719`, 13 `06eb7d97`, 14 und 15 `6edee97c`.

Neu in Prozent von tgrep, sauberer Baum (100 % = gleich schnell; alle /
niedrige / hohe Last):

| Muster | Prüfmodus | `--trust-index` |
| --- | ---: | ---: |
| `func Search` | 412 / 273 / 622 % | 125 / 96 / 167 % |
| `Search\|Grep` | 206 / 149 / 291 % | 121 / 93 / 164 % |
| `-i func search` | 97 / 76 / 129 % | 39 / 34 / 47 % |
| `[A-Z]{3}\w+` | 5,4 / 4,7 / 6,4 % | 4,2 / 3,7 / 4,9 % |

Neu in Prozent von alt (alle / niedrige / hohe Last):

| Muster | sauber, Prüfmodus | nach der Änderung | nach dem Commit, erster Aufruf |
| --- | ---: | ---: | ---: |
| `func Search` | 18,4 / 14,7 / 24,0 % | 2,4 / 2,1 / 2,9 % | 2,9 / 2,6 / 3,4 % |
| `Search\|Grep` | 20,5 / 16,5 / 26,6 % | 3,5 / 3,0 / 4,2 % | 4,1 / 3,6 / 4,8 % |
| `-i func search` | 18,1 / 15,7 / 21,8 % | 2,5 / 2,2 / 2,9 % | 3,3 / 3,0 / 3,7 % |
| `[A-Z]{3}\w+` | 23,7 / 21,7 / 26,6 % | 5,5 / 5,3 / 6,0 % | 6,5 / 6,0 / 7,3 % |

Bei niedriger Last ist `--trust-index` bei Literal und Alternation im Schnitt
etwas schneller als tgrep und bei `-i` dreimal so schnell; der Prüfmodus
braucht beim Literal das 2,7-Fache und bei der Alternation das 1,5-Fache von
tgrep. Last trifft neu stärker als tgrep: Unter hoher Last steigt der Anteil
an tgrep bei Literal und Alternation um 70–130 %.

**Vergleich mit zvec-grep (2026-11-11, `69204137`).** zvec-grep (`zg`,
github.com/zvec-ai/zvec-grep, Version 0.3.0 aus npm, Rust, Apache-2.0)
vereint ein mitgeliefertes ripgrep, BM25 und Vektorsuche hinter einer
Oberfläche. `zvec-vergleich.py` im Research-Ordner misst auf einem frischen
Klon loomux (Prüfmodus und `--trust-index`), tgrep, `zg --rg` (ripgrep ohne
Index, exhaustiv) und `zg --fts` (BM25, nach Relevanz sortiert, höchstens
300 Ergebnisse) einmal als eigener Prozess je Aufruf (`--mode direct`) und
einmal gegen den laufenden Server (`--mode server`). `--fts` ist keine
Regex-Suche und läuft nur für die Muster aus Wörtern. Ein Aufwärmlauf, dann
11 verschränkte Läufe; `LoadPercentage` vorher 18 %. Rohdaten
`zvec-vergleich-windows-run1.json`. Mediane in ms:

| Muster | loomux | loomux `--trust-index` | tgrep | `zg --rg` | `zg --fts` Server | `zg --fts` direkt |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `func Search` | 48,8 | 19,7 | 19,3 | 95,4 | 197,2 | 2320,2 |
| `Search\|Grep` | 71,2 | 44,8 | 53,1 | 118,0 | — | — |
| `-i func search` | 55,5 | 26,8 | 74,7 | 94,7 | 195,7 | 2272,1 |
| `[A-Z]{3}\w+` | 137,4 | 103,3 | 3959,5 | 124,4 | — | — |

Index: loomux-Graph 2,6 s, tgrep 0,5 s, zg 24,3 s (6215 Dateien, BM25 und
Vektoren mit `local/potion-code-16m-v2`). loomux und tgrep liefern in allen
vier Mustern dieselben Zeilen (51, 989, 78, 9210); `zg --rg` durchsucht einen
anderen Dateiumfang und zählt 68, 817, 103 und 13359 Zeilen, warum, wurde
nicht untersucht. `zg --fts` liefert Einheiten nach Rang, nicht jede Fundstelle.
Bei den drei Mustern mit Literal sucht loomux im Prüfmodus 1,7- bis 2-mal so
schnell wie `zg --rg`, mit `--trust-index` 2,6- bis 4,8-mal; nur beim Muster ohne Literal liegt
`zg --rg` 13 ms vor dem Prüfmodus. Ein einzelner Lauf.

**Kernbefunde**

1. **Eine Schwelle verfehlt: der erste Aufruf nach einem Commit.** Das
   Literal braucht in den Läufen 1 bis 3 180,6–203,2 ms bei einer Schwelle
   von 108 ms. Spätere Aufrufe, nachdem der erste den neuen Stempel des
   git-Index gespeichert hat, brauchen 65–82 ms.
   **Aktualisiert (2026-11-08):** Das Profil verortete die Mehrkosten in drei
   seriellen Schritten (git-Liste 48 ms, zweites Lesen des Records 9 ms,
   volles Neuschreiben des Records 14 ms). Seit `597b49c7` läuft git neben dem
   Walk, das zweite Lesen ist ein Stat, und das Neustempeln ersetzt nur den
   Stempel; gepaart fiel der erste Aufruf von 177–189 ms auf 132–137 ms. Er
   verfehlt 108 ms weiterhin: Die verbleibenden 22–27 ms über einem
   wiederhergestellten Zustand (der git-Aufruf, der länger dauert als der
   Walk, und das Neustempeln) kommen auf einen Boden von 105–114 ms, den die
   Wiederherstellung der Messung selbst auf dem belasteten Rechner setzt
   (siehe „Nachtrag“ oben). Nach dem Plan stoppt der Merge hier, und die
   Zahlen gehen an den Menschen.
   **Aktualisiert (2026-11-09):** Der Boden war vor allem die Methode: die
   volle Kopie des Zustands vor jedem Aufruf. Mit einer Wiederherstellung,
   die nur zurückkopiert, was ein Aufruf verändert hat, und mit den
   verfolgten Pfaden aus `.git/index` statt aus `git ls-files` ergeben die
   Läufe 7 bis 9 für den ersten Aufruf 74,0, 80,3 und 80,6 ms (Schwelle 108);
   die Läufe 8 und 9 bestehen alle Schwellen (siehe „Zweiter Nachtrag“ oben).
   **Aktualisiert (2026-11-09, Wiederholung):** Die Läufe 10 bis 12 auf einem
   weniger belasteten Rechner ergeben für den ersten Aufruf 91,2, 74,5 und
   73,4 ms. Lauf 11 besteht alle Schwellen; die Läufe 10 und 12 verfehlen nur
   das Muster ohne Literal im Prüfmodus auf dem sauberen Baum (siehe
   „Wiederholung auf einem weniger belasteten Rechner“ oben).
   **Aktualisiert (2026-11-10):** Lauf 13 ohne die Testsuite des Stop-Hooks
   daneben besteht alle Schwellen, auch das Muster ohne Literal (191,5 ms);
   der erste Aufruf nach dem Commit braucht 65,1 ms.
2. **In den Läufen 1 und 3 halten alle anderen Schwellen; Lauf 2 verfehlt
   fünf weitere.** Die Verfehlungen von Lauf 2 stehen oben unter „Lauf 2“, und
   ob dieser Lauf zählt, ist offen. In den Läufen 1 und 3 ist der Prüfmodus auf
   dem sauberen Baum
   4- bis 7-mal schneller als alt (70–113 ms für die Muster mit Index), eine
   Änderung an 20 Dateien kostet 99–304 ms statt eines Neubaus von 4 s, und
   `--trust-index` ist bei Literal und Alternation so schnell wie tgrep und bei
   `-i` dreimal schneller. Unter Linux liegt loomux bei allen vier Mustern auf
   dem Niveau von `grep -rn` mit Ausschlüssen.
3. **Die Treffer ändern sich nicht.** Alt und neu stimmen in jedem Muster und
   Szenario überein, und `--trust-index` liefert auf einem Baum, der zum Index
   passt, dasselbe JSON wie der Prüfmodus.

**Offen**: ob Lauf 2 zählt (siehe Befund 2) und eine Wiederholung auf einem
ruhigen Rechner: Die Läufe 10 bis 12 liefen bei 43–80 % CPU, der erste Aufruf
nach einem Commit hält in allen seine Schwelle, aber das Muster ohne Literal
im Prüfmodus verfehlt in den Läufen 10 und 12 unter Lastspitzen die 324 ms.
Die Läufe 13 bis 15 ohne die Testsuite des Stop-Hooks bestehen alles; ein
ganz ruhiger Rechner (ohne VS Code und die anderen Sitzungen) wurde weiterhin
nicht erreicht.

## 2026-11-11 20:45 — Funktionswerte und Ketten im Go-Graph

Repo `loomux`, Zweig `feat/go-func-values` auf `82af8fb1`, Windows x86_64,
Go 1.27.4. Verglichen werden zwei Binaries aus demselben Baum: `alt` ist
`master` (`go/2`), `neu` der Zweig (`go/3`). Gemessen wurde auf demselben
Baum, die Maschine war mit anderen Sitzungen belegt.

**Ziel.** Der Go-Graph verlor Aufrufketten an Funktionswerten
(`Deps{Blast: query.Blast}`, `var postToolUse = hooks.PostToolUse`) und an
verketteten Aufrufen (`blast.New(g).Reach()`). Ein Agent fand dort mit grep
mehr als mit dem Graph. Die Messung zeigt, ob der neue Extraktor diese
Ketten schließt, was er kostet und ob Agenten danach anders arbeiten.

**Graph-Build** (`graph build`, je drei kalte mit `--no-reuse`, je zwei
warme, alt und neu abwechselnd in zwei Durchgängen):

| Binary | kalt (s) | warm (s) |
|---|---|---|
| alt | 3,75 / 3,91 / 3,35 · 3,24 / 3,89 / 3,48 | 3,10 / 3,14 · 3,26 / 2,95 |
| neu | 3,35 / 3,46 / 3,39 · 3,50 / 3,30 / 3,92 | 3,55 / 3,03 · 3,38 / 6,12 |

Kein messbarer Unterschied; der Ausreißer 6,12 s fiel mit Last anderer
Sitzungen zusammen.

**Kanten** (derselbe Baum, `wiring.json` alt gegen neu): 1771 Kanten kommen
hinzu, 88 fallen weg. Hinzu kommen 930 `calls` extracted, 181 `calls`
inferred und 660 `references` extracted; 1288 gehen von Testdateien aus.
Eine Stichprobe von 25 neuen Kanten aus Nicht-Testcode stimmte in allen 25
Fällen mit dem Quelltext überein. Die 88 entfallenen sind Aufrufe über eine
lokale Funktionsvariable (`mk()`, `m["k"]()`), die der repo-weite Fallback
auf eine gleichnamige Funktion eines anderen Pakets geraten hatte, etwa
`advanceRegisterLocked` → `selfupdate/fake_test.go#release`; alle zehn
geprüften waren falsch.

**Ketten** (`graph callers --depth 6`, Treffer außerhalb von Tests):

| Symbol | alt | neu | neu gefunden |
|---|---:|---:|---|
| `blast.Radius` | 8 | 14 | `handlers`, `listen`, `serve.Run` (MCP `graph_blast`), Befehlstabelle `commands.go` |
| `(*Index).Reach` | 11 | 24 | `blastAside`, `query.Callers`, `graphCallers`, `PostToolUse`, `hook.go`, MCP-Verdrahtung |
| `hooks.PostToolUse` | 0 | 1 | `cli/hook.go` (`postToolUse = hooks.PostToolUse`) |

Jede Kette, die grep in den Agentenläufen vorher allein fand, liegt jetzt
im Graph.

**`check blast-audit --threshold 5`** auf den letzten zwölf
Nicht-Release-Commits von `master` (`--base <c>^`, Graph je Commit und
Binary frisch gebaut): Die Ausgabe ist bei allen zwölf byte-gleich. Elf
melden keinen Befund, `99ddeee3` mit beiden Binaries denselben
(`internal/code/query/refresh.go [stale]: RefreshIfDrifted in-degree 7`).
Die zusätzlichen Kanten lösen im Pre-commit-Gate nichts Neues aus.

**Agenten** (Claude Code headless, Opus, `--max-turns 25`; drei Aufgaben,
die alle Einstiegspunkte über `blast.Radius`, `relInRoot` und `Reach`
verlangen). Die Aufgaben stammen aus den bekannten Lücken des alten Graphen
und sind darum zu seinen Gunsten gewählt. v0 ist ohne Hinweis, v3 lehnt
das erste grep über Code einmal ab und nennt `loomux graph callers`. Runde 2
lief mit dem alten Graph (eine Wiederholung), Runde 3 mit dem neuen (zwei
Wiederholungen, neues Binary über `PATH` und `--mcp-config`). Runde 2 lud
die vollständige MCP-Konfiguration des Nutzers, Runde 3 mit
`--strict-mcp-config` nur loomux. Das allein verschiebt die Tokens; sie
sind darum nur innerhalb einer Runde vergleichbar.

| Runde | Variante | Läufe | richtig | Tool-Aufrufe je Aufgabe | Graph-Aufrufe | Input-Tokens je Aufgabe |
|---|---|---:|---:|---:|---:|---:|
| 2 (alt) | v0 | 3 | 3 | 7,7 | 2 | 407 k |
| 2 (alt) | v3 | 3 | 3 | 8,3 | 7 | 494 k |
| 3 (neu) | v0 | 6 | 6 | 8,0 | 0 | 350 k |
| 3 (neu) | v3 | 6 | 6 | 6,8 | 13 | 317 k |

### Lesart

1. **Der Graph schließt die Lücken.** Alle Ketten aus der grep-Wahrheit
   sind jetzt im Graph, ohne Kante zu verlieren und ohne messbare
   Build-Kosten.
2. **Der Hinweis dreht sich.** Mit dem alten Graph kostete v3 gegenüber v0
   21 % mehr Tokens, weil der Agent die Graph-Antwort mit grep
   nachbessern musste. Mit dem neuen Graph braucht v3 15 % weniger
   Tool-Aufrufe und 9 % weniger Tokens als v0, bei gleicher Trefferquote.
3. **Die Stichprobe ist klein** (6 Läufe je Variante, eine Wiederholung in
   Runde 2) und die Aufgaben sind auf die geschlossenen Lücken
   zugeschnitten. Für einen Graph-Hinweis im Wächter reicht das als
   Richtung, nicht als Beleg.

**Bestätigungsrunde** (Runde 4, neuer Graph, gleiches Setup wie Runde 3):
acht Aufgaben aus anderen Teilen des Repos, nicht aus den geschlossenen
Lücken. Gefragt waren die direkten Aufrufer von `store.Read`, `verify.Plan`
und `Manifest.WikiLayout`, alle Verwendungen von `child.Run`, die
Einstiegspunkte über `verify.Run` und `freshness.Probe`, die Folgen einer
Änderung an `sessions.Revive` und der Aufrufer von `trigram.Build`. Jede
Variante lief jede Aufgabe zweimal, zusammen 32 Läufe.

| Variante | Läufe | vollständig | Tool-Aufrufe je Lauf | Graph-Aufrufe | Input-Tokens je Lauf | Zeit je Lauf |
|---|---:|---:|---:|---:|---:|---:|
| v0 | 16 | 15 | 5,2 | 0 | 238 k | 34 s |
| v3 | 16 | 16 | 5,3 | 16 | 236 k | 38 s |

Der eine unvollständige Lauf (v0, `store.Read`) nannte die vier direkten
Aufrufer und übersah die drei, die über `readGraph = store.Read` und
`monitorRead = store.Read` gehen. Beide v3-Läufe fanden sie. Bei Aufgaben
außerhalb der geschlossenen Lücken kosten die Varianten gleich viel; v3
lenkt auf den Graph um, ohne zu verteuern, und war einmal vollständiger.
Ein Lauf fand nebenbei, dass `graph callers Build` einen Testhelfer `build`
auflöste statt `trigram.Build`.

## 2026-11-12 09:30 — Der Graph-Hinweis im Wächter: Hook-Zeit und Abnahme

Repo `loomux`, Zweig `feat/graph-hint` auf `f2a99a85`, Windows x86_64,
Go 1.27.4; die Maschine war mit anderen Sitzungen belegt.

**Ziel.** Zeigen, was der Hinweis den PreToolUse-Hook kostet, und ob er mit
dem echten Binary hält, was der Spike (Eintrag vom 2026-11-11) versprach.

**Hook-Zeit** (`loomux dev bench hooks testdata/bench/graph-hint-hooks.json
-n 30`, Pfade auf den Rechner umgeschrieben; der Graph ist gebaut, die
Session hat ihren Hinweis schon bekommen, gemessen wird also der Weg, den
jeder spätere Aufruf geht):

| Fall | kalt | warmer Median | warmes Min | warmes Max |
|---|---:|---:|---:|---:|
| Bash-grep über Code, alt (`master`) | 23,2 ms | 15,3 ms | 12,9 ms | 118,2 ms |
| Bash-grep über Code, neu | 119,8 ms | 17,4 ms | 12,9 ms | 104,6 ms |
| Bash-grep über Code ohne Session, neu | 100,7 ms | 16,0 ms | 12,9 ms | 116,5 ms |
| Grep-Werkzeug über Code, neu | 13,1 ms | 14,1 ms | 11,8 ms | 106,0 ms |

Die warmen Mediane liegen bei 14–17 ms, im Rahmen der alten Version und
unter dem Budget von 35 ms; die Kaltwerte und Maxima streuen mit der Last.

**Abnahme** (Claude Code headless, Opus, die acht Aufgaben der
Bestätigungsrunde vom 2026-11-11, je vier Wiederholungen; v0 ohne Hook, v5
mit dem echten Binary als PreToolUse-Hook auf `Bash|PowerShell|Grep`, CLI und
MCP aus demselben Binary):

| Runde | Variante | Läufe | Tool-Aufrufe je Lauf | Graph-Aufrufe | Tokens Mittel / Median | `store.Read` vollständig |
|---|---|---:|---:|---:|---:|---:|
| 5 | v0 ohne Hinweis | 32 | 4,6 | 14 | 226 k / 177 k | 0/4 |
| 5 | v5 Hinweis, erste Fassung | 32 | 5,8 | 36 | 257 k / 237 k | 4/4 |
| 6 | v5 Hinweis, verbessert | 32 | 4,9 | 36 | 238 k / 177 k | 2/4 |

Der Hinweis griff in Runde 5 in 31 von 32 Läufen. Die Abläufe zeigten drei
Verluste: In 7 Läufen kam der Hinweis, nachdem der Agent den Graph schon über
MCP gefragt hatte; der nackte Name im Hinweis traf ein gleichnamiges
falsches Symbol (`corpus.Probe` statt `freshness.Probe`); und zehn
MCP-Aufrufe scheiterten an `scope: "loomux"`. Runde 6 lässt eine
Graph-Abfrage den Hinweis verbrauchen, behält ein Paketpräfix aus dem
Suchmuster und lässt `graph callers` gleichnamige Symbole nennen. Das senkt
die Mehrkosten von +14 % auf +5 % im Mittel, der Median ist gleich. Die
Wanduhr stieg in Runde 6 auf 43,7 s je Lauf (Runde 5: 32,0 s), weil parallel
Testsuiten liefen.

### Lesart

1. **Die Hook-Zeit bleibt im Budget.**
2. **Der Hinweis kostet nach den Verbesserungen kaum noch** (+5 % im Mittel,
   gleicher Median).
3. **Die Vollständigkeit bei `store.Read` fiel auf 2/4.** Die Ursache ist die
   dritte Lücke: Ein MCP-Aufruf mit `scope: "loomux"` scheitert, verbraucht
   aber den Hinweis. Der Fix dafür (Kurzname wird zu `project/loomux`) ist seit
   v1.24.2 enthalten; mit ihm gelingt dieser Aufruf.

## 2026-11-17 12:03 — Die Dateimenge des Graphen folgt der .gitignore

**Was:** `loomux graph build` und `loomux graph check` (eine Sonde, je drei
Läufe nach dem eigenen Build jedes Binarys) auf einem Repository mit Godot 4.8
und Rust unter Windows: 752 getrackte Dateien, 31 848 Dateien im Baum außerhalb
von Punktverzeichnissen. Basis v1.29.0, die ohne Ignore-Regeln lief und
ausgeschlossene Verzeichnisse erst nach dem Walk verwarf; Änderung: der Walk
mit den Ignore-Regeln von git, aus dem Record des Suchkorpus, solange dessen
Ignore-Quellen stehen.

| | v1.29.0 | Änderung |
|---|---:|---:|
| `graph build -no-reuse`: Dateien | 753 | 628 |
| Knoten | 6 648 | 4 739 |
| HTML-/JavaScript-Dateien | 88 / 68 | 3 / 3 |
| GDScript-Parsefehler | 51 | 0 |
| `graph check`, warm | 296–323 ms | 245–256 ms |
| `graph ask`, warm | 241 ms | 188 ms |

Die Dateimenge in der Sonde (`sourceset.Stat`) braucht mit den Regeln des
Records etwa 3 ms, gegen 37–51 ms für den Walk ohne Regeln, der auch `build/`
und `target/` betrat. Die Regeln stattdessen bei git zu erfragen kostet einen
Prozess je Aufruf, hier etwa 70 ms, acht davon für `corpus.Load`; eine erste
Fassung, die immer git fragte, brauchte für dasselbe `graph check` 454 ms, darum
kommen die Regeln des Records zuerst.

## 2026-12-23 15:57 — Vue, Svelte, Shell und SQL im Graph-Build

**Was:** `loomux graph build -no-reuse` (kalt: jede Datei neu geparst),
`loomux graph build` (warm: aus dem Extrakt-Cache) und `loomux graph check`,
jeweils mit `-root <Baum>`, als Wanduhrzeit des ganzen Prozesses, unter Windows
x86_64 mit 16 logischen Kernen. Je Baum und Binary vorab ein Build, der nicht
zählt, dann je drei Läufe, Basis und Änderung im Wechsel, jede auf einem eigenen
Klon. Der Datei-Cache des Systems war in jedem Lauf warm. Basis `0c90d4ad`
(`master`); Änderung `b02a946d`, die auch `.vue`, `.svelte`, `.sh`, `.bash` und
`.sql` liest. Die Maschine war mit anderer Arbeit beschäftigt: 57–96 % CPU-Last
vor den Läufen, 97–100 % danach. Median, in Klammern die Spanne.

| Baum | | `0c90d4ad` | Änderung |
|---|---|---:|---:|
| loomux auf `b02a946d` | Dateien / Knoten / Kanten | 1 445 / 17 240 / 61 412 | 1 453 / 17 255 / 61 437 |
| | `graph build -no-reuse` | 3 635 ms (3 500–4 480) | 3 954 ms (3 622–4 031) |
| | `graph build`, warm | 3 613 ms (3 273–3 979) | 3 475 ms (3 191–3 742) |
| | `graph check` | 443 ms (412–506) | 416 ms (412–473) |
| LemmyNet/lemmy auf `367901f` | Dateien / Knoten / Kanten | 543 / 3 507 / 15 153 | 1 281 / 5 985 / 22 917 |
| | `graph build -no-reuse` | 1 874 ms (1 710–2 218) | 2 469 ms (2 457–2 606) |
| | `graph build`, warm | 929 ms (911–1 007) | 1 098 ms (1 072–1 107) |
| | `graph check` | 264 ms (213–291) | 373 ms (344–401) |

Eine SQL-Datei von 980 kB allein in einem Baum, nur mit der Änderung, da die
Basis `.sql` nicht liest:

| Datei | `graph build -no-reuse` | `graph build`, warm | `graph check` |
|---|---:|---:|---:|
| Zeilen eines `COPY` | 147 ms (139–153) | 119 ms (106–124) | 32 ms (31–48) |
| Zeilen eines `INSERT` | 217 ms (196–220) | 111 ms (107–122) | 61 ms (36–69) |
| nur verschiedene Abfragen | 9 862 ms (9 560–10 817) | 138 ms (132–149) | 62 ms (59–75) |

lemmy wurde in allen dreien langsamer: der Build um 32 % kalt und 18 % warm, die
Prüfung um 41 %. Der Graph nimmt dort 738 Dateien mehr auf, 706 davon SQL und 32
Shell. Auf loomux selbst, mit acht Dateien mehr, liegt der kalte Median 9 %
höher, die Spannen überlappen aber bei dieser Last, die Läufe belegen also
keinen Unterschied. Die Datei aus lauter verschiedenen Abfragen ist der langsame
Fall: Die Grammatik liest die ersten 500 kB ihrer Abfragen und nicht mehr, und
im Graphen kehrt die Wartezeit erst wieder, wenn sich die Datei ändert;
`check rules` hat keinen Cache und parst die Datei in jedem Lauf.

## 2026-12-25 10:50 — Git-Aufrufe ohne die Programme des Repositorys

**Was:** Wanduhrzeit des ganzen Prozesses, gestartet aus Git Bash unter Windows
x86_64, in einem Klon von loomux (9 108 Dateien) mit einer geänderten Datei.
Basis v1.33.0; Änderung: Jeder Git-Aufruf schaltet die Programme ab, die das
Repository nennt, und ein Vergleich des Arbeitsbaums listet vorher die
Konfiguration und den Index. Nur warm: ein Lauf, der nicht zählt, dann 40 Läufe
je Binary, beide Lauf für Lauf im Wechsel. Median (Minimum).

| Befehl | v1.33.0 | Änderung |
|---|---:|---:|
| `wiki-gate` | 112 ms (107) | 144 ms (139) |
| `graph blast --no-refresh` | 217 ms (209) | 268 ms (242) |
| `graph blast --no-refresh --cached` | 134 ms (128) | 135 ms (130) |
| `graph map` | 163 ms (152) | 160 ms (153) |
| `hook pre-tool-use`, Edit | 44 ms (37) | 44 ms (36) |
| `hook session-start` | 41 ms (35) | 43 ms (35) |

Ein Vergleich des Arbeitsbaums kostet unter Windows 30 bis 50 ms mehr: zwei
weitere Git-Prozesse, `git config --list` und `git ls-files --stage`. Die übrigen
Befehle und die beiden Hooks vergleichen nichts, dort zeigt sich kein
Unterschied. Die Ausgabe aller Befehle war gleich.
