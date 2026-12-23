# Spec: volle Claude-Hook-Ereignisse auf der DSH-Schiene

Datum: 2026-11-23. Freigegeben vom Nutzer („k") nach Brainstorming.

## Kontext

`dsh-loomux-hooks` bedient sechs Ereignisse (SessionStart, PreToolUse,
PostToolUse, Stop, SubagentStart, SubagentStop). Die Claude-Referenz
(code.claude.com/docs/de/hooks) führt 31. Abgleich gegen den echten
Cordis-Ereigniskatalog des Harness (aus app.asar extrahiert, 2026-11-23):

- Nachziehbar (Naht vorhanden): SessionEnd→agent/disposed,
  PostToolUseFailure→tools/post-execute mit Fehler-Marker,
  PreCompact/PostCompact→compact/start / compact/end,
  CwdChanged→working-directory/change,
  FileChanged/DirectoryAdded→fs/observed (ctx.fs-Beobachtung; Verzeichnisse
  nur direkte Einträge), TeammateIdle→agent/status,
  InstructionsLoaded→request/context (Näherung).
- Nur teilweise: StopFailure→agent/error (unbestätigt),
  PermissionDenied→approval/decided (nur Beobachtung),
  ConfigChange (andere Semantik), TaskCreated/Completed→todo+goal,
  Pre/PostModelSwitch→agent-preset/selected (nur Beobachtung).
- Keine Naht: PermissionRequest (Entscheidung liegt beim Harness),
  Elicitation/ElicitationResult, WorktreeCreate/Remove, Notification,
  MessageDisplay, PostToolBatch.

## Beschlossene Sache

1. loomux bekommt EIN neues Hook-Ereignis `file-changed` (Beobachtung):
   Warnung auf stderr, wenn eine Wächter-Datei (state, no-verify,
   `_identities.tsv`) außerhalb der judizierenden Werkzeuge geändert wurde;
   sonst still 0. Die übrigen neuen Ereignisse sind Projekt-Hooks
   (belibige Befehle), keine loomux-Unter-Befehle (YAGNI).
2. Das Hook-Datei-Table (hostfile/table.go) bekommt für dsh genau einen
   neuen Standard-Eintrag: `FileChanged` → `loomux hook file-changed`.
3. Das Plugin bedient die Beobachtungs-Nähte: SessionEnd,
   PostToolUseFailure, PreCompact, PostCompact, CwdChanged, TeammateIdle,
   InstructionsLoaded, FileChanged, DirectoryAdded. Alle geben `none`;
   stdout eines FileChanged-/PreCompact-Hooks wird als Lenkungstext
   injiziert (agent.steer), wie beim Stop-Hook. Blockierende Semantik
   (compact wartet) wird gespickt, nicht angenommen.
4. FileChanged-Wächter: Beobachtungsziele entstehen aus den Matcher-Wörtern
   der FileChanged-/DirectoryAdded-Einträge — nur buchstäbliche Pfade
   (Regex-Matcher warnen und bleiben unbeobachtet); Verzeichnisse wegen
   „nur direkte Einträge" explizit anmelden.
5. Doku en/de + Paket-README bekommen die Ereignistabelle mit ehrlicher
   Spalte Beobachtung/blockierbar/DSH-Lücke.

## Non-Goals

PermissionRequest-Injektion, Elicitation, Worktree, Notification,
MessageDisplay, PostToolBatch, rekursive Verzeichnis-Wächter,
neue loomux-Unter-Befehle außer file-changed.

## Anhang: Spike-Funde (2026-12-23)

Quelle: das installierte Harness-Paket (`app.asar`: Doku, Ereigniskatalog,
Quelltext) und das Spike-Log vom 27.11.2026. Live belegt sind nur
`agent/status` und `fs/observed`; der Rest ist aus dem Quelltext gelesen und
wartet auf die Live-Checkliste.

| Annahme | Befund |
|---|---|
| `compact/start`, `compact/end` sind Nähte | Nein. Es sind Sitzungseinträge `compaction/start` und `compaction/end` mit `{compactionId, sourceCommandId?, turn, error?}`, sichtbar über `session/event(session, event)`. `turn: null` heißt manuell |
| `compact/start` wartet vielleicht | Nein. `session/event` ist ein synchrones emit; PreCompact kann nur beobachten und lenken |
| `working-directory/change` ist eine Naht | Nein, Sitzungseintrag `{cwd}` ohne alten Wert; das Plugin merkt ihn sich |
| `request/context` nähert InstructionsLoaded an | Nein, er trägt Provider, Modell und Kontextfenster. Richtig ist `user/message` mit `source.kind = "agent-instructions"` und `source.changes[].path` |
| `fs/observed` trägt FileChanged | Nein. Es meldet, was die Dateiwerkzeuge des Agenten sahen, auch Lesen, und nie Änderungen von außen |
| Beobachtungs-API | `ctx.fs.watch(target, changed(error?), signal): Promise<close>`; ohne Angabe, was sich änderte, daher Vergleich über `stat`/`listDir`. Direkte Einträge, nicht rekursiv; fehlende Dateien sind erlaubt |
| Zugriff auf `ctx.fs` | Ohne `inject` wirft die Eigenschaft; `ctx.get('fs')` nicht. Kein `inject`, sonst hinge die Schreibschranke an einem fs-Anbieter |
| Fehler-Marker | `result.isError === true` in `tools/post-execute` |
| `agent/status` | nur `idle` und `running`, für jeden Agenten; TeammateIdle gilt daher nur bei `header.origin = "subagent"`, SessionEnd nur ohne |

Weitere Folgen:

- Ein `append` innerhalb von `session/event` wirft. Die Hooks samt Audit
  starten deshalb eine Mikrotask später.
- Der Standard-Eintrag `FileChanged` ohne Matcher wurde zu `.*` und hätte nie
  beobachtet. Er nennt jetzt `_identities.tsv|.loomux/no-verify`.
  `.loomux/state` fehlt bewusst: jeder Hook-Lauf schreibt dorthin.
- `steer` weckt einen ruhenden Agenten; Hook-Ausgabe kostet dann eine Runde.
