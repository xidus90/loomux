# Volle Claude-Hook-Ereignisse auf der DSH-Schiene — Implementierungsplan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Die nachziehbaren Claude-Hook-Ereignisse (SessionEnd, PostToolUseFailure, PreCompact, PostCompact, CwdChanged, TeammateIdle, InstructionsLoaded, FileChanged, DirectoryAdded) laufen über die bestehenden Cordis-Nähte durch `dsh-loomux-hooks`, und loomux bekommt das Beobachtungs-Ereignis `file-changed`.

**Architecture:** Das Plugin registriert zusätzliche Nähte neben den sechs bestehenden; alle neuen Ereignisse entscheiden `none`, nur `FileChanged`/`PreCompact` dürfen stdout als Lenkungstext (`agent.steer`) zurückgeben. Die FileChanged-Wächter-Ziele leitet das Plugin aus buchstäblichen Matcher-Wörtern der Hook-Datei ab und meldet sie der Harness-Dateibeobachtung (`fs/observed`). loomux-seitig ist `file-changed` ein dünner Beobachter, der Änderungen an seiner eigenen Wächter-Datei meldet.

**Tech Stack:** Go (internal/hooks, internal/cli, internal/setup/hostfile), ESM-Node-Paket `dsh-loomux-hooks` (zero deps), Multiling-Doku.

**Spec:** `docs/.superpowers/specs/2026-11-23-dsh-hook-events-full.md`

**Branch:** gestapelt auf `feat/dsh-native-hooks` (HEAD nach dessen PR-Gruppierung); neuer Branch `feat/dsh-hook-events`.

## Global Constraints

- Kein `for (const [a, b] of …)`-Array-Destructuring im for-of-Kopf im npm-Paket (gebündelte Node 24.21.0-Datei-ESM wirft `.for is not iterable`); Index-Schleifen oder `.forEach` benutzen.
- npm-Paket: ESM, zero runtime deps, `npm test` muss 100 % line+function-Abdeckung halten (Branch nicht gehalten); Aufruf: gebündeltes pnpm `C:\Users\micro\AppData\Local\Programs\DeepSeek Harness\resources\runtime\primary-runtime\dependencies\pnpm\bin\pnpm.cjs` mit dem Node `...\dependencies\node\bin\node.exe`.
- Go: 100 % Deckung pro Funktion (sonst `//coverage:exempt <grund>` direkt über `func`); `gofmt` sauber; Gate `go run ./cmd/loomux check precommit` läuft im Pre-Commit-Hook.
- Commit-Namen nennen keine Arbeitspapiere (kein „Task N", keine Plan-Namen); Conventional Commits; niemand pusht.
- Doku en/de deckungsgleich (`docs/en/dsh-hooks.md`, `docs/de/dsh-hooks.md`); Arbeitspapiere bleiben Deutsch.
- loomux-Binary für Live-Tests nach Go-Änderungen neu bauen und tauschen: `go build -o bin/loomux.new.exe ./cmd/loomux` dann `go run ./cmd/loomux dev swap-binary --dir bin` (kein DSH-Neustart nötig).

## Review Focus

- Matcher-Wort ist eine Regex (z. B. `.*`): Plugin warnt sichtbar, beobachtet nichts, die übrigen Ereignisse laufen unberührt weiter — Test in Task 4.
- Gelöschte und am gleichen Pfad neu angelegte Wächter-Datei: der Harness hält sie beobachtbar (`absent` → Recreation); das Plugin meldet beide Übergänge als `FileChanged` — Test in Task 4.
- `agent/disposed`-Reihenfolge: `SessionEnd`-Hook läuft genau einmal pro Sitzung, erst danach schließen die Wächter — Test in Task 3 (Fake-Sequenz).
- `request/context` feuert pro Anfrage: `InstructionsLoaded` läuft den Hook nur, wenn ein Eintrag existiert, und niemals ungefragt — Test in Task 3.
- Groß-/Kleinschreibung der Pfade auf Windows: die go-seitige Wächter-Datei-Erkennung vergleicht fallunscharf (`strings.EqualFold`), ein `FILE_PATH`-Schreibfehler im Payload führt nicht zu Falschwarnung — Test in Task 1.

---

### Task 1: loomux-Ereignis `file-changed`

**Files:**
- Create: `internal/hooks/filechanged.go`
- Create: `internal/hooks/filechanged_test.go`
- Modify: `internal/cli/hook.go` (malformed-Zeile, switch-Fall)
- Modify: `internal/setup/hostfile/table.go` (dsh-Block um ein Entry)
- Test: `internal/setup/facts_test.go`, `internal/cli/hook_test.go` (Golden anpassen)

**Interfaces:**
- Produces: `hooks.FileChanged(stdin io.Reader, stderr io.Writer, root string, host string) int` — liest `{"file_path": …}`, schreibt die Wächter-Warnung nach stderr, immer 0; kaputtes Payload → `hooks.ExitInternal`.
- Produces: Hook-Datei-Eintrag `{Event: "FileChanged", Command: loomux… hook file-changed --host dsh --root "${CLAUDE_PROJECT_DIR}", Timeout: 10}`.

- [ ] **Step 1: Fehlgeschlagenen Test schreiben** `TestFileChangedNamesGuardedStateOnce` in `filechanged_test.go`: Payload `{"file_path":"C:/p/.LOOMUX/state/runs/0001.jsonl"}` → stderr enthält genau einmal `the guard's own state changed outside the tools that judge it`, Rückgabe 0. Weitere Fälle in Tabellenform: `C:/p/.loomux/no-verify` → Warnung; `C:/p/repo/_identities.tsv` → Warnung; `C:/p/src/main.go` → stille 0; `C:/p/src/FILE_PATH` → stille 0; `{"file_path":"x/../.loomux/state/x"}` → Warnung (Cleanup relativ); kein/kein-String `file_path` → 1 ohne Panik.
- [ ] **Step 2: Test ausführen, rot sehen** — `go test ./internal/hooks/ -run TestFileChanged` → FAIL (undefined).
- [ ] **Step 3: `filechanged.go` implementieren** — Signatur oben; Erkennung: `filepath.ToSlash` + `filepath.Clean`, dann fallunscharf: Pfad-Element `".loomux"` gefolgt von Element `"state"` (beliebige Tiefe), oder Basisname `_identities.tsv`, oder der Pfad endet (fold) auf dem `NoVerifyMarker`; Warnung exakt der Satz oben; Rückgabe 0. `hooks.ExitInternal` existiert.
- [ ] **Step 4: cli verdrahten** — `malformed` um `"file-changed": hooks.ExitInternal` erweitern; `runHook`-switch um `case "file-changed": return hooks.FileChanged(stdin, stderr, resolved, host)`. Test `TestHookFileChangedMalformed` in `hook_test.go`: leeres stdin + `--host dsh` → Exit 1, kein stdout.
- [ ] **Step 5: table.go dsh-Block** um das FileChanged-Entry (Timeout 10) erweitern; die Golden-Tests (`facts_test.go`, ggf. `apply_test.go`) von sechs auf sieben Einträge ziehen; `hostfile.Entries`-Konsistenz-Tests laufen unverändert (Matcher `.*` deckt sowieso alles, und FileChanged hat keinen Matcher).
- [ ] **Step 6: `go test ./internal/hooks/ ./internal/cli/ ./internal/setup/...` grün + `gofmt -l` leer** (Pre-Commit-Gate läuft beim Commit).
- [ ] **Step 7: Commit** `feat(hooks): observe guarded-state changes as a file-changed event`

### Task 2: Spike — Payloads und Warteeigenschaften der neuen Nähte

**Files:** keine Commit-Inhalte; Ergebnisse wandern als Anlage in `docs/.superpowers/specs/2026-11-23-dsh-hook-events-full.md` (Anhang „Spike-Funde") und in das Ledger.

**Interfaces:**
- Produces: gesicherte Feldnamen je Naht (agent/disposed, compact/start, compact/end, working-directory/change, agent/status, request/context, fs/observed), die Beobachtungs-API des Plugins (exacte Methode/Generator-Signatur und das Rückgabeobjekt der change-Generation), und die Antwort, ob `compact/start` auf Plugin-Rückgaben wartet.

- [ ] **Step 1: Installierte Plugin-Kopie im Profil** (`%USERPROFILE%\.dsh\profiles\desktop\node_modules\dsh-loomux-hooks\index.js`) mit Wurf-Log an `%TEMP%\loomux-events.log` ausrüsten (hier-string-Muster, keine Template-Literale in pwsh-quoted-Strings): Probenahme von `payload` an jeder neuen Naht, registriert über `ctx.on('agent/disposed'…)`, `'compact/start'…`, `'compact/end'…`, `'working-directory/change'…`, `'agent/status'…`, `'request/context'…`, `'fs/observed'…`, plus Versuch `ctx.fs`-Fläche (Object.keys) und, wenn vorhanden, ein Test-Watcher auf eine Profildatei.
- [ ] **Step 2: Mensch startet DSH neu**, dabei: Sitzung schließen (agent/disposed), Verzeichnis wechseln, einen Todo schreiben (agent/status idle?), Kontext-Kompression auslösen (/compact), Datei extern anlegen/löschen.
- [ ] **Step 3: Log auswerten**, Funde in die Spec-Anlage schreiben: je Naht Feld-Namen + Beispiel-Payload, Beobachtungs-API-Signatur, `compact/start`-Warte-Verhalten (gemessen an `Promise`-Zeit bis Release), `agent/status`-Werteliste.
- [ ] **Step 4: Wurf-Log wieder entfernen** (saubere Kopie neu installieren wie gehabt: Ordner löschen, `pnpm add file:…tgz`).

### Task 3: npm `config.js` + `decision.js` — neue Ereignisse

**Files:**
- Modify: `dsh-loomux-hooks/config.js` (SEAM-Konstanten, `SEAM_EVENTS`, `CONTEXT_SEAMS` unverändert lassen)
- Modify: `dsh-loomux-hooks/decision.js` (neue Ereignisse nach `decide`)
- Test: `dsh-loomux-hooks/test/config.test.js`, `test/decision.test.js`

**Interfaces:**
- Produces: `SEAM_EVENTS` um: `agent/disposed→SessionEnd`, `compact/start→PreCompact`, `compact/end→PostCompact`, `working-directory/change→CwdChanged`, `agent/status→TeammateIdle`, `request/context→InstructionsLoaded`, `fs/observed→FileChanged` (Felddetails gemäß Spike-Anlage).
- Produces: `decide(seam, result, { eventOverride })` — `eventOverride` (z. B. `PostToolUseFailure` aus der Post-Execute-Bahn) überschreibt die Seamen-Mapping; `FileChanged`/`PreCompact` mit nicht-leerer stdout → `{kind:'steer', text}`; alle anderen neuen → `{kind:'none'}`; `exit 2` auf `compact/start` ohne Spike-Beweis des Wartens → trotzdem `steer` (Kommentar im Code: blockieren ungeprüft).

- [ ] **Step 1: rote Tests** — decision: `decide('agent/disposed',{exitCode:0,stdout:''})` → none; `decide('fs/observed',{exitCode:0,stdout:'note'})` → `{kind:'steer',text:'note'}`; `decide('tools/post-execute',{...},{eventOverride:'PostToolUseFailure'})` gegen einen `PostToolUseFailure`-Eintrag → none; config: `SEAM_EVENTS['fs/observed'] === 'FileChanged'` usw.
- [ ] **Step 2: `npm test` rot sehen.**
- [ ] **Step 3: Implementieren** (Mapping + `eventOverride`), `npm test` grün, 100 % line/function.
- [ ] **Step 4: Commit** `feat(hooks): decide the widened dsh event set as observation`

### Task 4: npm `index.js` — neue Nähte, PostToolUseFailure, Wächter

**Files:**
- Modify: `dsh-loomux-hooks/index.js`
- Test: `dsh-loomux-hooks/test/index.test.js`

**Interfaces:**
- Consumes: Task-3-Produkte; `byEventFor(cwd)` (bestehend); `getAgents`-Thunk (bestehend).
- Produces: Registrierung der neuen Nähte (immer, Stille ohne Einträge wie bisher); `FileChanged`-Payload `{file_path, directory_path?}`; `CwdChanged`-Payload `{old_cwd,new_cwd}`; SessionEnd feuert genau einmal vor dem Wächter-Schließen; steer-Rückgabe (`FileChanged`,`PreCompact`) geht durch `agent.steer`; Wächter-Verwaltung: `watchTargetsFor(entries)` liefert buchstäbliche Pfade/Verzeichnisse aus Matcher-Wörtern (Pipe-Split; Regex-Wörter → einmal `logger.warn('file-changed matcher %s is not watched as a regex', m)` pro Naht und Eintrag), Anmeldung über die im Spike gesicherte `ctx.fs`-API, Abmeldung bei disposed.

- [ ] **Step 1: rote Registrierungstests** (wire-Fake wie gehabt): neuer Naht-Treffer ohne Einträge → kein `runHook`-Aufruf; mit Eintrag → genau ein Aufruf mit korrektem `hook_event_name`; post-execute mit Fehler-Marker im Ergebnis und konfiguriertem `PostToolUseFailure`-Eintrag → dessen Hook läuft zusätzlich zum `PostToolUse`; `agent/disposed`-Sequenz → SessionEnd-Aufruf vor `closeWatchers`-Zähler; `request/context` ohne Einträge → kein Aufruf; Regex-Matcher → genau ein warn und kein `observe`; Literal-Matcher → observe-Aufruf mit exakt den Pfadelementen; `fs/observed`-change `{absent:true}` und Recreation → zwei `FileChanged`-Läufe.
- [ ] **Step 2: rot sehen.**
- [ ] **Step 3: implementieren** — Registrierungsmuster wie die sechs bestehenden (byEventFor + runEntries); Wächter-Map pro Sitzung; steer über den bestehenden `agent.steer`-Pfad; **kein Array-Destructuring-for-of**.
- [ ] **Step 4: `npm test` grün, 100 % line/function.**
- [ ] **Step 5: Commit** `feat(hooks): run the widened event set over the dsh seams`

### Task 5: Doku, README, Live-Checkliste

**Files:**
- Modify: `docs/en/dsh-hooks.md`, `docs/de/dsh-hooks.md` (neue Sektion „Events" / „Ereignisse")
- Modify: `dsh-loomux-hooks/README.md`

- [ ] **Step 1: Ereignistabelle in beide Doku-Zwillinge** — Spalten: Ereignis | Zustand (native/blockiert/beobachtet/keine Naht) | Hinweis; die 11 keine-Naht-Ereignisse namentlich mit Grund; Wortlaut en/de deckungsgleich; README-Bulle ergänzen: `FileChanged` beobachtet buchstäbliche Matcher-Pfade.
- [ ] **Step 2: `sh ci/gate.sh` grün** (Doku-Lanes).
- [ ] **Step 3: Paket neu packen und im Profil installieren** (Ordner löschen, pnpm add file:tgz); Mensch startet DSH neu.
- [ ] **Step 4: Live-Checkliste abfahren** (Ergebnisse ins Ledger): (a) `hook file-changed` von Hand mit `_identities.tsv`-Payload → stderr-Warnung exit 0; (b) extern (pwsh) `bin/probe.txt` anfassen → wenn FileChanged-Eintrag mit Matcher `bin/probe.txt` gesetzt wird, erreicht den Agenten der Hook-stdout als Lenkungstext; (c) /compact → compact-Naht sichtbar im Audit (`hook/invoked loomux:PreCompact:…`); (d) Sitzung schließen → `loomux:SessionEnd` im Audit genau einmal.
- [ ] **Step 5: Commit** `docs: document the widened dsh hook events`
