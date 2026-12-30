# Protokoll

> Jede Änderung an einer Seite endet hier mit einer Zeile: Datum, Seite,
> was sich geändert hat und aus welcher Quelle. Neueste zuerst, je Tag eine
> Überschrift (OKF §9); `loomux approve` schreibt seine Zeilen genauso.

## 2026-12-23

- 2026-12-23 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/benchmarks.md` (neuer Abschnitt vom 2026-12-23 am Ende: der
  Graph-Build mit Vue, Svelte, Shell und SQL). Die zitierenden Seiten gegen
  den neuen Text gelesen: `entities/qmd.md`, `entities/zvec-grep.md`,
  `topics/abnahmen-und-echte-umgebung.md`, `topics/scheiben-und-abnahme.md`,
  `topics/schreibschranke.md`, `topics/suche-und-profile.md`,
  `syntheses/graph-hinweis-im-waechter.md` und
  `syntheses/warum-fast-die-vorgabe-bleibt.md` bleiben unverändert; nur ihre
  Pins folgen.
- 2026-12-23 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/cli-reference.md` (`graph build` liest Vue, Svelte,
  Shell-Skripte und SQL; Testpfade, Parsefehler, Exit-Codes, Saaten von
  `blast`, `dev compat`), `docs/de/architecture.md` (die Pakete
  `extract/vue`, `extract/svelte`, `extract/embed`, `extract/shell` und
  `extract/sql`), `docs/de/configuration.md` und `docs/de/hooks.md` (Lanes
  von Vue, Svelte, Shell und SQL, geteilte Lanes neben `typescript`, Rang der
  Graph-Lane). Die zitierenden Seiten ganz gegen den neuen Text gelesen:
  `entities/brain-daemon.md`, `entities/okf.md`, `entities/qmd.md`,
  `syntheses/modelladapter-ueber-die-cli.md`,
  `topics/brain-maintenance.md`,
  `topics/datenmodell-und-bereiche.md`, `topics/datenschutz-und-kanaele.md`,
  `topics/scheiben-und-abnahme.md`, `topics/schreibschranke.md`,
  `topics/suche-und-profile.md` und `topics/wiki-schicht.md` bleiben
  unverändert, `topics/code-graph.md` und
  `topics/architektur-grundsaetze.md` sind unten angepasst; ebenso gelesen und
  unverändert die Synthesen
  `syntheses/gegenpruefung-vor-jeder-designempfehlung.md`,
  `syntheses/graph-hinweis-im-waechter.md` und
  `syntheses/warum-fast-die-vorgabe-bleibt.md`, die diese Seiten zitieren.
- 2026-12-23 — `topics/code-graph.md`: Vue und Svelte in der Familie von
  JavaScript und TypeScript, mit Komponenten-Tags, Ereignissen und Klassen
  des Templates und Skripten und Stilen als eingebetteten Teilen; Aliase aus
  einer `tsconfig.app.json`; Shell-Skripte mit `source`, ausgeführten
  Skripten und dem eigenen Verzeichnis des Skripts; SQL mit eigenem Scanner
  für die Definitionen und der Grammatik je Abfrage; dazu Rang und Testpfade
  der Prüfart `graph`, die Saaten ohne Testsignal und die Lücken der vier.
  Quelle: Code von loomux (`internal/code/extract/vue`,
  `internal/code/extract/svelte`, `internal/code/extract/embed`,
  `internal/code/extract/shell`, `internal/code/extract/sql`,
  `internal/code/resolve/vue.go`, `internal/code/resolve/shell.go`,
  `internal/code/resolve/sql.go`, `internal/code/blast/radius.go`,
  `internal/verify/plan.go`) und `docs/de/support.md`.
- 2026-12-23 — `topics/architektur-grundsaetze.md`: „Kein grünes Tor ohne
  Arbeit“ sagt jetzt, wann eine Lane, die nicht laufen kann, rot ist und wann
  neutral; bisher stand dort, sie sei immer rot und nenne den
  Installationsbefehl. Quelle: `docs/de/configuration.md` (Zustände und
  Urteil), `internal/verify/run.go`, `internal/verify/report.go`.

## 2026-11-27

- 2026-11-27 — `topics/code-graph.md`: der Widerspruch „kein `upgrade`-Befehl“
  gegen `loomux upgrade` steht jetzt als Konfliktkasten an der Stelle selbst
  (`open_conflicts: 1`); beide Stände bleiben, die Entscheidung ist offen.
  Quelle: `docs/de/cli-reference.md`.
- 2026-11-27 — `topics/schreibschranke.md` und
  `topics/datenschutz-und-kanaele.md` neu gepinnt; der Text zum Scratchpad
  (ein Basisordner, der ein Link ist oder einem anderen Nutzer gehört, zählt
  nicht) widerspricht keiner der Seiten. Quelle: `docs/de/configuration.md`.

## 2026-11-26

- 2026-11-26 — `topics/datenmodell-und-bereiche.md`: das Zustandsverzeichnis
  nennt die Vorgabe je System (`%LOCALAPPDATA%\loomux`, unter Linux
  `$XDG_STATE_HOME/loomux`, sonst `~/.local/state/loomux`); neuer Absatz zu
  `bin/loomux.exe`, `dev/<ordner>/` und den Hook-Einträgen, die das Verzeichnis
  in der Shell auflösen und `LOOMUX_STATE_DIR` ignorieren. Quellen:
  `docs/de/install.md`, `docs/de/hooks.md`, `docs/de/cli-reference.md`,
  `internal/config/registry.go`.
- 2026-11-26 — `topics/schreibschranke.md`: das Scratchpad nennt
  `<temp>/claude-<uid>/…` unter Linux, die Registry-Stufe `loomux area add` in
  der Ablehnung bei fehlender Registry. Quellen: `docs/de/configuration.md`,
  `internal/brain/guard`.
- 2026-11-26 — `topics/architektur-grundsaetze.md`: „Windows zuerst“ heißt
  „Windows und Linux“; Windows-only bleiben Worktree-Spiegel, Job Objects,
  Antigravity und `serve` als Hintergrunddienst. Quelle: `docs/de/install.md`.
- 2026-11-26 — `topics/brain-maintenance.md`: der post-merge-Hook ruft das
  Binary über den Shell-Ausdruck der Hook-Einträge. Quelle:
  `docs/de/cli-reference.md` (`loomux merge-hook`).
- 2026-11-26 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/cli-reference.md`, `docs/de/configuration.md`,
  `docs/de/getting-started.md` und `docs/de/hooks.md` (Linux, Statusverzeichnis
  in den Host-Einträgen). Die zitierenden Seiten gegen den neuen Text gelesen:
  `entities/brain-daemon.md`, `entities/okf.md`, `entities/qmd.md`,
  `topics/datenschutz-und-kanaele.md`, `topics/scheiben-und-abnahme.md`,
  `topics/suche-und-profile.md` und `topics/wiki-schicht.md` bleiben
  unverändert; `topics/code-graph.md` sagt „kein `upgrade`-Befehl“, was
  `loomux upgrade` schon vor diesem Stand widersprach (offen, nicht
  überschrieben); die Pins der Synthesen folgen ohne Textänderung.

## 2026-11-18

- 2026-11-18 — `topics/code-graph.md`: der Godot-Absatz nennt die
  Engine-Rückrufe (`_ready`, `_process`, …), die `T.new()` und eine Szene mit
  dem Skript eines Knotens erreichen. Quelle:
  `internal/code/extract/gdscript`.
- 2026-11-18 — `topics/code-graph.md`: der Godot-Absatz nennt, wie ein
  Aufruf auf einem Empfänger bekannter Klasse (Typannotation, `:=` aus
  `T.new()`, `as` oder einer Funktion mit Rückgabetyp, Cast in Klammern)
  bei der Klasse landet. Quelle: `internal/code/extract/gdscript`.

## 2026-11-17

- 2026-11-17 — `topics/code-graph.md`: der Graph liest nur noch, was git
  nicht ignoriert (dieselben Regeln wie der Suchkorpus, aus dessen Record,
  solange er steht); der Godot-Absatz nennt, was der Extraktor vor dem
  Parsen umschreibt (reine Kommentarzeilen, `else: if`, Schlüssel mit `.`,
  `-` oder in Anführungszeichen) und dass `remote` als Name offen bleibt.
  Quellen: `docs/de/cli-reference.md` (`loomux graph build`),
  `docs/de/benchmarks.md` (2026-11-17), `internal/code/sourceset/sourceset.go`,
  `internal/code/extract/gdscript`.
- 2026-11-17 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/cli-reference.md` (Dateimenge und Parsefehler von
  `loomux graph build`) und `docs/de/benchmarks.md` (neuer Abschnitt vom
  2026-11-17 am Ende). Die zitierenden Seiten gegen den neuen Text gelesen:
  `entities/brain-daemon.md`, `entities/okf.md`, `entities/qmd.md`,
  `topics/abnahmen-und-echte-umgebung.md`, `topics/brain-maintenance.md`,
  `topics/datenmodell-und-bereiche.md`, `topics/datenschutz-und-kanaele.md`,
  `topics/scheiben-und-abnahme.md`, `topics/schreibschranke.md`,
  `topics/suche-und-profile.md` und `topics/wiki-schicht.md` bleiben
  unverändert, `topics/code-graph.md` ist oben angepasst; die Pins der
  Synthesen `syntheses/graph-hinweis-im-waechter.md` und
  `syntheses/warum-fast-die-vorgabe-bleibt.md` folgen ohne Textänderung.

## 2026-11-15

- 2026-11-15 — `topics/code-graph.md`: ein Absatz zur Graphseite der
  Weboberfläche; der offene Punkt zur Brücke von Code zu Wiki-Seiten nennt,
  was gebaut ist (`code_refs`, die 2D-Graphseite) und was bleibt (3D-Ansicht,
  Blast-Overlays, MCP-Abfrage; `graph viz` ist nicht gebaut). Die Roadmap-Zeile
  „Graph-Visualizer“ ist auf das gekürzt, was noch nicht gebaut ist: 3D-Ansicht
  und Blast-Overlays. Quellen: `docs/de/cli-reference.md`
  (`loomux ui`, `loomux reindex`), `internal/web/graph.go`,
  `internal/brain/graph/coderefs.go`.
- 2026-11-15 — `topics/wiki-schicht.md`: neuer Abschnitt „Codeverweise einer
  Seite“: was als Verweis zählt und wo die Grenzen stehen. Quelle:
  `docs/de/cli-reference.md` (`loomux reindex`),
  `internal/brain/graph/coderefs.go`.
- 2026-11-15 — Quelle neu gepinnt (`loomux wiki repin`): `docs/de/cli-reference.md`
  (Graphseite unter `loomux ui`, Codeverweise unter `loomux reindex`, Stand von
  `graph viz`). Die zitierenden Seiten gegen den neuen Text gelesen:
  `entities/brain-daemon.md`, `entities/okf.md`, `entities/qmd.md`,
  `topics/brain-maintenance.md`, `topics/datenmodell-und-bereiche.md`,
  `topics/datenschutz-und-kanaele.md`, `topics/scheiben-und-abnahme.md` und
  `topics/suche-und-profile.md` bleiben unverändert, `topics/code-graph.md` und
  `topics/wiki-schicht.md` sind oben angepasst. Die Pins der Synthesen
  `syntheses/graph-hinweis-im-waechter.md` (zitiert `topics/code-graph.md`) und
  `syntheses/warum-fast-die-vorgabe-bleibt.md` (zitiert
  `topics/suche-und-profile.md`) rücken mit; beide gegen die zitierte Seite
  gelesen, Inhalt unverändert.
- 2026-11-15 — `docs/{de,en}/stacks/gdscript.md`: Die Grenze für den Bau der
  Rust-Extension ist das git-Repository (nächstes `.git`, Verzeichnis oder
  Datei), nicht mehr die Wurzel, die loomux über `.loomux/config.toml` findet.
  Ohne diese Datei baute das Layout `godot/` + `rust/` sonst nichts. Ohne
  git-Checkout (Compat-Arbeitskopie) gilt das Verzeichnis um das Projekt.
  Quelle: die Nachprüfung des letzten Fix-Durchgangs.
- 2026-11-15 — `topics/code-graph.md` (Lücken von Rust, Kennzahlen, Cargo-Leser),
  `docs/{de,en}/stacks/gdscript.md`, `docs/{de,en}/support.md`,
  `docs/{de,en}/hooks.md`, `docs/{de,en}/configuration.md`, Spec: Berichtigungen
  nach dem letzten Gegenlesen von Rust. Der Bau der Rust-Extension sucht das
  `Cargo.toml` nur noch bis zur Repository-Wurzel und baut kein `target/` oder
  Crate außerhalb (Hinweis statt Bau); bei gesetztem `CARGO_TARGET_DIR` sagt
  der Lauf, dass Godot die alte Bibliothek lädt; der `.gdextension`-Leser
  verträgt BOM und `;`-Kommentare am Zeilenende und überspringt auch den Tag
  `template_release`. `cargo fmt --check -- {file}` bleibt die `on_file`-Form,
  die Doku sagt jetzt, dass es das Crate oder den Workspace prüft. Das
  ungenutzte Feld `Members` des Cargo-Lesers entfällt. Das `use` im
  Funktionsrumpf bindet für die ganze Datei und steht bei den Lücken; die
  Zeitangaben nennen weder Windows noch Kerne und ordnen die 298 000 Zeilen
  allen Sprachen des Repos zu. Die Spec trägt dazu eine datierte Notiz zu
  Aufgabe 3.4 (Entscheidung 10). Quelle: das Gegenlesen des Branches.
- 2026-11-15 — `topics/code-graph.md` (Kennzahlen von Rust), `docs/{de,en}/stacks/gdscript.md`
  (Windows: die Bibliothek ist belegt): Abnahme der Rust-Unterstützung.
  `go test ./...` grün, `check gocover` ohne Befund; der Graph dieses Repos
  gleicht dem des Merge-Basis-Binaries bis auf den Extraktor-Stempel
  (`rust/1`); ripgrep, tokio und gdext bauen ohne Abbruch, die Aufrufzahlen
  stimmen mit dem Probelauf überein, außer in gdext (7112 statt 7530; der Build
  liest 363 von 384 Dateien, die 21 fehlenden vermutlich wegen Ignorier-Regeln
  und `pruneDirs`, nicht nachgemessen). Windows 11, Godot 4.7.1 (Mono-Konsole),
  godot-rust 0.5.5, gdUnit4 6.2.2, gemessen nur mit dem Headless-Editor
  (`--headless --editor`) und einem Headless-Spiel (`--headless --path`); nicht
  gemessen: der Editor mit Fenster, andere Godot-Versionen, Hot Reload. Der
  Headless-Editor lud eine Kopie (`~demo.dll`), `cargo build` und `check
  godot-suite` überschrieben `demo.dll`; die geladene Datei hing nicht von
  `reloadable` ab (`true` wie `false`). Ein Headless-Spiel hielt `demo.dll`
  offen und ließ `cargo build` mit `os error 5` scheitern, ebenfalls bei
  beiden Werten. Das ersetzt die Zeile zur DLL-Sperre unten („noch nicht
  geprüft“). Die Spec (`docs/.superpowers/specs/2026-11-14-rust-design.md`) trägt dazu
  eine datierte Notiz. Quelle: Probeläufe der Abnahme.
- 2026-11-15 — `docs/{de,en}/support.md` (Absatz zur gepflegten Liste und zur
  Rust-Zeile), `README.md`, `README.de.md` (Roadmap: Rust ist nicht mehr unter
  den übrigen Stacks): Der Scout kennt Rust. Die stabile Version liest er aus
  `channel-rust-stable.toml` (`pkg.rust.version`), die Vorabversion aus
  `channel-rust-beta.toml`; die Manifeste sind maschinenlesbar, kommen vom
  Rust-Projekt selbst und stehen vor den GitHub-Releases (die Tags von
  `rust-lang/rust` tragen auch Patch- und Vorabstände). Ein neues Stable
  schlägt alle vier Rust-Einträge vor (die Probe fährt `rust-cargo`, der
  TOML-Block nennt auch die nur-Graph-Einträge); endoflife.date hinkt nach
  (`1.100` fehlte am 2026-11-14), darum überspringt `scoutEOL` für Rust eine
  Version, die neuer ist als jeder Zyklus dort. Ein Beta-Probe läuft auf dem
  Kanal `beta`. CI: rustup installiert die Toolchain mit `clippy`, `rustfmt`
  und `llvm-tools-preview` (`ci/compat-setup.sh`), `cargo-llvm-cov` 0.9.1 kommt
  von `taiki-e/install-action`; der GDScript-Job von `godot4-rust` installiert
  den Kanal aus `rust-toolchain.toml` der Crate (ein Test hält ihn auf der
  Version der Rust-Einträge). Die `godot`-Crate steht als `crates = { godot =
  "0.5.5" }` am GDScript-Eintrag `godot4-rust`: ein neuer Minor auf crates.io
  ist ein Scout-Befund (`godot4-rust@gdscript/crate:godot`, die Zeile trägt
  `crate:`, weil Engine und Crate `godot` heißen), und ein Lauf schreibt die
  Version in die `Cargo.toml` der Arbeitskopie und löscht die `Cargo.lock`
  daneben, damit cargo neu auflöst. Fixture `godot4-rust`:
  `compatibility_minimum = 4.7` (die Crate baut mit `api-4-7`), `Cargo.lock`
  eingecheckt. Quelle: `internal/compat/scout.go`, `internal/compat/run.go`,
  `ci/compat-setup.sh`.
- 2026-11-15 — `docs/{de,en}/support.md` (Geprüfte Kombinationen, Zeile
  `rust`, Graph-Zeile Rust): Rust 1.100 ist geprüft, mit den Einträgen
  `rust-cargo` (Workspace aus Bibliothek und Programm, Inline-Tests,
  `tests/it.rs`, ein `LCOV_EXCL_START`-Block mit Grund; alle Prüfarten),
  `rust-syntax-2021` und `rust-syntax-2024` (nur Graph) und `godot4-rust`
  zweimal (Rust-Eintrag nur Graph, GDScript-Eintrag auf Godot 4.7 mit
  gdUnit4 6.2.2: die Suite baut die Crate und ruft ihre Klasse auf). Die
  Toolchain eines Rust-Eintrags wählt `RUSTUP_TOOLCHAIN` (rustup nimmt
  `1.100` als Kurzform und löst sie auf das neueste Patch-Release auf); liegt
  `project.godot` unter der Wurzel (`godot/`), legt ein Lauf Addons,
  Engine-Version und Rescan dort an. Grammatik-Lücke tree-sitter-rust #250
  (`safe` in `unsafe extern`): der Block ist ein Parse-Fehler, die Elemente
  darum und die Aufrufe seiner Funktionen kommen an; `layer1_test.go` hält das
  fest. Lokal gelaufen (1.100.0, Godot 4.7.1, `godot` 0.5.5 mit `api-4-7`):
  `godot4-rust` (beide Einträge), beide Syntax-Einträge und `rust-cargo` grün.
  Quelle: `internal/compat/`.
- 2026-11-15 — `docs/{de,en}/configuration.md` (Preset-Tabelle, Zeile `rust`):
  `cargo-llvm-cov` schreibt den Bericht nach `{coverprofile}` statt nach
  `{coverdata}/lcov.info`, denn es legt das Verzeichnis nicht an und das
  `.data` von `{coverdata}` gibt es vor dem ersten Schreiben nicht; `check
  linecov --report` liest den Pfad auch ohne den Namen `lcov.info`. Gefunden
  beim ersten echten Lauf von `rust-cargo`. Quelle: `internal/verify/presets.toml`.
- 2026-11-15 — `docs/{de,en}/stacks/gdscript.md` (neuer Abschnitt Rust-Extensionen),
  `cli-reference.md` (`check godot-suite`, `godot rescan`): beide Befehle bauen
  eine godot-rust-Extension (`.gdextension` mit `entry_symbol =
  "gdext_rust_init"`), bevor sie Godot starten. Jeder `[libraries]`-Pfad nach
  `<verz>/target/<profil>/` ergibt einen Bau je Crate und Profil (`debug` ohne
  Flag, `release`, sonst `--profile`; Einträge mit dem Schlüssel-Tag `release`
  baut sie nicht, die Suite lädt Debug oder Editor, nur-Release ergibt einen
  Hinweis); das Crate ist die nächste `Cargo.toml`
  über `target/`, ohne eine gibt es einen Hinweis (eigenes Zielverzeichnis,
  bekannte Lücke). Baufehler und fehlendes `cargo` sind Befunde vor jedem
  Engine-Start. Zeitbudget gemessen: kalter Bau eines Crates mit nur `godot
  =0.5.5` 42 s (debug; release 59 s, wird nicht gebaut) auf 16 Kernen, im Limit von 600 s;
  der Bau zählt gegen `[verify].timeout`. Windows-DLL-Sperre: `reloadable =
  true` laut Spec, noch nicht gegen einen laufenden Editor geprüft. Quelle:
  `internal/verify/godotsuite/gdextension.go`.
- 2026-11-15 — `topics/code-graph.md` (Prüfart `graph`: Preset und Rang nennen
  Rust), `docs/{de,en}/support.md`, `configuration.md`, `hooks.md`,
  `cli-reference.md` (`graph build`): der Stack `rust` hat die Prüfkette:
  clippy mit `--config 'build.warnings="deny"'` (die Anführungszeichen
  gehören zum Wert; Cargo liest ihn als TOML, `deny` steht in der Cargo-Doku
  unter `build.warnings`, ab Cargo 1.97 beachtet), `cargo fmt --all --check`,
  `cargo check --workspace --all-targets`, `cargo test --workspace`,
  Coverage über `cargo-llvm-cov llvm-cov --workspace --lcov` (unter dem
  eigenen Namen aufgerufen, damit ein fehlendes Werkzeug `missing-tool` ist)
  und `check linecov`; `tests_when` ist `*.rs:#[test]`, ein Attributpfad auf
  `::test` (tokio) oder `tests/`; keine Sperre, denn Cargo sperrt `target/`
  selbst und `coverage` wartet per `after`; eine `Cargo.toml` in der Wurzel
  macht die Wurzel zum einzigen Bereich; `rust` steht am Ende des Graph-Rangs.
  `graph build` nennt `.rs` und Rust in seinen Listen. Quelle:
  `internal/verify/presets.toml`, `plan.go`, `internal/detect/signals.go`.
- 2026-11-15 — `docs/{de,en}/cli-reference.md` (`check linecov`): das Profil
  `rust` nimmt die Block-Marker `// LCOV_EXCL_START: <Grund>` …
  `// LCOV_EXCL_STOP` (stable; `#[coverage(off)]` braucht Nightly) und kennt
  den Bericht `lcov.info`; ein absoluter `SF:`-Pfad unter dem Repo gilt als
  Repo-Pfad (schon vorher, jetzt per Test festgehalten). Ein `lcov.info` unter
  `coverage/` bleibt bei vitest, c8 und nyc, aktiviert `rust` nicht mit.
  Quelle: `internal/verify/linecov/tools.toml`, `activate.go`.
- 2026-11-15 — `topics/code-graph.md`: Rust: ein `use`, das den eigenen
  Namen seiner Datei zurückliest, liest an allen solchen vorbei, nicht nur an
  sich selbst (zwei `mod tests { use super::X; }` lasen einander und
  verdeckten das X der Globs); die Lücke über einen Alias steht unter „Was
  offen“. Probelauf unverändert. Quelle: `internal/code/resolve/rust.go`.
- 2026-11-15 — `topics/code-graph.md`: Rust: die Modultabellen sind der
  kleinste Fixpunkt über Kandidatenmengen, über Mehrdeutigkeit entscheidet
  erst das Ergebnis; das Vergiften ist gestrichen (ein Kandidat, den eine
  Reihenfolge zuerst sah, überlebte in einem Kreis von Globs, je nach den
  Namen der Module). Ein `use` liest an sich selbst vorbei, statt bei leerem
  Ergebnis nichts zu binden; der Crate-Name zählt, wenn weder Definition noch
  `use` den Namen binden. Probelauf unverändert. Quelle:
  `internal/code/resolve/rust.go`.
- 2026-11-15 — `topics/code-graph.md`: Rust: Namen lösen sich gegen
  Modultabellen je Namensraum, die Runden bis zum Fixpunkt festlegen, statt
  über eine rekursive Suche mit Merkliste (die einen Kreis von Globs je nach
  Reihenfolge falsch oder gar nicht auflöste); ein `use` verdeckt die Globs
  auch ohne Ziel im Repository, eines, das nur den eigenen Namen der Datei
  zurückliest, bindet nichts; ein Eintrag, der einen Kandidaten verliert, ist
  vergiftet. Probelauf neu gezählt. Quelle: `internal/code/resolve/rust.go`.
- 2026-11-15 — `topics/code-graph.md`: Rust: ein halbes Ergebnis aus einem
  Kreis von Re-Exporten gilt für die laufende Auflösung weiter, damit jede
  Suche einmal läuft (ein dichter Kreis von Globs blähte sonst jede Auflösung
  auf); Cargo-Satz neu umbrochen. Quelle: `internal/code/resolve/rust.go`.
- 2026-11-15 — `topics/code-graph.md`: Rust: ein Crate-Name erreicht die
  Bibliothek unter `[lib] path` (`CargoManifest.LibRoot`), die Lücke dazu ist
  aus „Was offen“ gestrichen; `self.f()` sucht auch in Supertraits; eine
  Suche, die einen Kreis von Re-Exporten nur halb sah, wird nicht gemerkt;
  zwei gleichnamige Methoden eines Typs geben keine Kante. Godot-Angebote: die
  Klasse kommt vom einen Typ dieses Namens, nicht nur einem Struct. Absatz
  neu umbrochen. Quellen: `internal/code/resolve/rust.go`,
  `internal/code/resolve/cargo.go`.
- 2026-11-15 — `topics/code-graph.md`: Rust-Absatz: eine Datei, die kein Baum
  erreicht, sucht ihre `mod x;` nach ihrem Namen (aus `a.rs` in `a/`); Probelauf
  für tokio neu gezählt. Quelle: `internal/code/resolve/rust.go`.
- 2026-11-15 — `topics/code-graph.md`: Absatz „Rust“ um die Auflösung
  (Modulbaum je Crate-Wurzel, Bindungsreihenfolge, `pub use`-Ketten,
  Methoden über `Owner`, Konfidenzen, Probelauf auf ripgrep, tokio und gdext),
  Godot-Angebote um godot-rust, „Was offen“ um die Lücken von Rust; dazu die
  Rust-Zeile in `docs/{en,de}/support.md`. Quelle:
  `internal/code/resolve/rust.go`.
- 2026-11-15 — Quelle neu gepinnt (`loomux wiki repin`), Inhalt unverändert:
  `topics/code-graph.md`. Die zitierende Seite
  `syntheses/graph-hinweis-im-waechter.md` gegen den neuen Text gelesen; sie
  stützt sich nicht auf die Rust-Auflösung.
- 2026-11-15 — `topics/code-graph.md`: `Cargo.toml` ist Moduldatei des Graphen
  (`resolve.Module.Cargo`: Paketname, Bibliothek, Crate-Wurzeln, Workspace-Mitglieder,
  Pfadabhängigkeiten) und macht den Graphen wie `go.mod` nicht veraltet. Quelle:
  `internal/code/resolve/cargo.go`.
- 2026-11-15 — Quelle neu gepinnt (`loomux wiki repin`), Inhalt unverändert:
  `topics/code-graph.md`. Die zitierende Seite
  `syntheses/graph-hinweis-im-waechter.md` gegen den neuen Text gelesen; sie
  stützt sich nicht auf Moduldateien.
- 2026-11-15 — `topics/code-graph.md`: neuer Absatz „Rust“ unter „Wie der Graph
  entsteht“: was der Extraktor heute liest (Items, Methoden über `Node.Owner`,
  Tests am Knoten, gdext-Registrierungen, Rohkanten) und dass die Auflösung
  folgt. Quellen: `internal/code/extract/rust`, `internal/code/extract/all`.
- 2026-11-15 — Quellen neu gepinnt (`loomux wiki repin`), Inhalt unverändert:
  `docs/de/architecture.md` (Paketliste der Extraktoren um `extract/rust`) und
  `topics/code-graph.md`. Die zitierenden Seiten
  `topics/architektur-grundsaetze.md`, `topics/wiki-schicht.md`,
  `syntheses/gegenpruefung-vor-jeder-designempfehlung.md` und
  `syntheses/graph-hinweis-im-waechter.md` gegen den neuen Text gelesen; keine
  stützt sich auf die Sprachliste oder die Paketliste der Extraktoren.

## 2026-11-14

- 2026-11-14 — `topics/code-graph.md`: Rust-Testpfade (`tests/`, `benches/`,
  `tests.rs`, `test.rs`) in der Liste der Testdateien; neuer Absatz „Tests am
  Knoten“: `model.Node.Test`, `blast.IsTestNode` und das Blast-Signal, das
  einen markierten Test in einer Produktivdatei nur dann als geändert zählt,
  wenn ein Hunk seinen Span schneidet. Quellen: `internal/code/blast/radius.go`,
  `internal/code/model/graph.go`.
- 2026-11-14 — Quelle neu gepinnt (`loomux wiki repin`), Inhalt unverändert:
  `topics/code-graph.md`. Die zitierende Seite
  `syntheses/graph-hinweis-im-waechter.md` gegen den neuen Text gelesen; sie
  stützt sich nur auf die Go-Ketten, nicht auf Testpfade oder das Blast-Signal.

## 2026-11-13

- 2026-11-13 — `topics/schreibschranke.md`: `loomux ui stop` beendet nur den
  Prozess, dessen PID `/health` und `ui.json` gemeinsam nennen und der ein
  `loomux`-Binary ausführt; ein Ordner namens loomux in einem Pfad ist kein
  Start, `cmd/loomux/…` und ein relativer Pfad ab `loomux/` zählen weiter.
  Quelle: `docs/de/cli-reference.md`, `internal/hooks/guardspell.go`.
- 2026-11-13 — `topics/scheiben-und-abnahme.md`: ein Satz zur gebauten
  Weboberfläche. Quelle: `docs/de/cli-reference.md`.
- 2026-11-13 — Quellen neu gepinnt (`loomux wiki repin`), Inhalt
  unverändert: `docs/de/cli-reference.md` (Seiten der Weboberfläche, der
  Dienst gehört nicht zur Weboberfläche) und `docs/de/getting-started.md` (der
  Haken `llm_config` auf der Planseite). Die zitierenden Seiten gegen den neuen
  Text gelesen: `entities/brain-daemon.md`, `entities/okf.md`,
  `entities/qmd.md`, `topics/brain-maintenance.md`, `topics/code-graph.md`,
  `topics/datenmodell-und-bereiche.md`, `topics/datenschutz-und-kanaele.md`,
  `topics/suche-und-profile.md`, `topics/wiki-schicht.md`.
- 2026-11-13 — `topics/schreibschranke.md`: die Zustandsdateien werden auch
  über Glob im `cwd`, `${NAME:-x}`, `$($env:NAME)`, `FileSystem::`, Punkt und
  Leerzeichen am Ende, `::$DATA`, `\\?\UNC\…` und einen Link auf einen Ordner
  darüber erkannt; ein von der Shell berechneter Pfad kommt durch. Quellen:
  `docs/de/hooks.md`, `internal/hooks/statefiles.go`.
- 2026-11-13 — `topics/schreibschranke.md`: die `config.toml` im
  Zustandsverzeichnis darf die Regellisten von `[policy]` tragen; sie gelten
  in jedem Projekt vor denen des Projekts. Quellen: `docs/de/configuration.md`,
  `docs/de/hooks.md`, `internal/config/policy.go`. Die Seiten
  `syntheses/modelladapter-ueber-die-cli.md`,
  `topics/datenmodell-und-bereiche.md` und
  `topics/datenschutz-und-kanaele.md` gegen die neue Doku geprüft, unverändert.

## 2026-11-12

- 2026-11-12 — `topics/code-graph.md`: weitere Lücken von HTML, CSS und
  SCSS (lokale Fehler der SCSS-Grammatik und was sie kosten, Namen
  verschachtelter Kombinator-Regeln, exportierte private Platzhalter,
  Grenzen der Inline-Skripte und Klassen, Prüfkette). Quelle: Code von
  loomux (`internal/code/extract/stylesheet`, `internal/code/extract/html`,
  `internal/verify/plan.go`). Danach neu gepinnt (`loomux wiki repin`):
  `syntheses/graph-hinweis-im-waechter.md` gegen die Änderung gelesen,
  keine ihrer Aussagen berührt.
- 2026-11-12 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/cli-reference.md` (`graph build` liest HTML, CSS und SCSS mit den
  Web-Brücken, `blast` nennt Regeln, Elemente und Mixins als Saaten ohne
  Testsignal), `docs/de/architecture.md` (die Pakete `extract/html` und
  `extract/stylesheet`), `docs/de/configuration.md` (eine globale
  stylelint-Konfiguration wird nicht gefunden, `{html-files}` steht allein
  und einmal je Befehl) und, in der Folge, `topics/code-graph.md`,
  `topics/architektur-grundsaetze.md` und `topics/suche-und-profile.md`.
  Die zitierenden Seiten gegen die Änderung gelesen: Nur
  `topics/code-graph.md` trägt Aussagen dazu, und sie ist im selben Zug
  nachgezogen; die übrigen berührt keine.
- 2026-11-12 — `topics/code-graph.md`: HTML, CSS und SCSS als Sprachen mit
  den Familien `html` und `stylesheet`, eingebettete Teile mit Maske und
  `;` hinter jedem Skript-Rumpf, Regelnamen (`~` bleibt, `Eltern › Kind`),
  `pageRef` als einzige Lesart der Seitenverweise, die vier Web-Brücken mit
  ihren Geltungsbereichen (den der Klassen setzt jetzt der Resolver, `webOf`
  ersetzt `scriptPages`) und ihr Stand gegen `blast-audit`; die beiden
  Lücken von JavaScript zu Alias-Stylesheets und klassischen Skripten
  entfallen, die Lücken von HTML, CSS und SCSS kommen dazu. Quelle: Code
  von loomux (`internal/code/extract/html`, `internal/code/extract/stylesheet`,
  `internal/code/resolve/web.go`, `internal/code/resolve/ecmascript.go`,
  `internal/code/resolve/bridge.go`) und
  `docs/.superpowers/specs/2026-11-11-web-design.md`.
- 2026-11-12 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/configuration.md` (die Testsuche des Stacks `typescript` verlangt
  Testdateien, `*.test.*`, `*.spec.*` oder `__tests__/`) berührt keine
  Aussage der zitierenden Seiten, gegen die Änderung gelesen.
- 2026-11-12 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/configuration.md` (eine später gefundene Variante gilt, wo sie
  keine Art formt, die eine frühere gewonnen hat) berührt keine Aussage der
  zitierenden Seiten, gegen die Änderung gelesen.
- 2026-11-12 — `topics/code-graph.md`: Absätze zu Familien und Brücken neu
  umbrochen, die Klammer zur Herkunft der Familien in den Satz gezogen
  (Brücken verbinden, nachdem jede Familie aufgelöst ist), und die Regel
  gegen Selbstbeantwortung ausgeschrieben: Eine Übergabe, die ein Resolver
  weiterreicht, beantwortet kein Export seiner Familie.
  Quelle: Code von loomux (`internal/code/resolve/bridge.go`).
- 2026-11-12 — `topics/code-graph.md`: Subpath-Importe aus `imports` der
  `package.json` als Lücke von JavaScript und TypeScript. Quelle: Code von
  loomux (`internal/code/resolve/ecmascript.go`) und
  `docs/de/cli-reference.md`. Danach neu gepinnt (`loomux wiki repin`): die
  Seiten, die `docs/de/cli-reference.md` zitieren, gegen die Änderung
  gelesen; nur der Absatz zu JavaScript und TypeScript ist neu.
- 2026-11-12 — `topics/code-graph.md`: ein Importpfad wird wie das `src`
  eines `<script>` als URL gelesen, Vites `?worker` und Verwandte lösen auf.
  Quelle: Code von loomux (`internal/code/resolve/ecmascript.go`) und
  `docs/de/cli-reference.md`. Danach neu gepinnt (`loomux wiki repin`): die
  Seiten, die `docs/de/cli-reference.md` zitieren, gegen die Änderung
  gelesen; nur der Absatz zu JavaScript und TypeScript ist neu.
- 2026-11-12 — `topics/code-graph.md`: `export = function …` und `export =
  class …` geben einen Knoten `default`. Quelle: Code von loomux
  (`internal/code/extract/ecmascript/edges.go`) und
  `docs/de/cli-reference.md`. Danach neu gepinnt (`loomux wiki repin`): die
  Seiten, die `docs/de/cli-reference.md` zitieren, gegen die Änderung
  gelesen; nur der Absatz zu JavaScript und TypeScript ist neu.
- 2026-11-12 — `topics/code-graph.md`: der Graph lässt minifizierte Bündel
  (`*.min.js`, `*.min.mjs`, `*.min.cjs`) aus. Quelle: Code von loomux
  (`internal/code/sourceset/sourceset.go`) und `docs/de/cli-reference.md`.
  Danach neu gepinnt (`loomux wiki repin`): die Seiten, die
  `docs/de/cli-reference.md` zitieren, gegen die Änderung gelesen; nur der
  Satz zur Dateiauswahl von `graph build` ist neu.
- 2026-11-12 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/configuration.md` (Variante `jest` des Stacks `typescript`)
  berührt keine Aussage der zitierenden Seiten, gegen die Änderung gelesen.
- 2026-11-12 — `topics/code-graph.md`: die Lanes des Stacks `typescript`
  finden ihre Werkzeuge auch im `node_modules` eines Verzeichnisses über dem
  Bereich bis zur Wurzel, und die Mitglieder eines deklarierten Workspaces
  sind eigene Bereiche. Quelle: Code von loomux (`internal/verify/tests.go`,
  `internal/detect/detect.go`) und `docs/de/configuration.md`. Danach neu
  gepinnt (`loomux wiki repin`): die Seiten, die `docs/de/configuration.md`
  zitieren, gegen die Änderung gelesen; sie berühren weder Workspaces noch
  `node_modules`.
- 2026-11-12 — `topics/code-graph.md`: ein JSX-Tag mit großem
  Anfangsbuchstaben (`<X/>`, `<ns.X/>`) ist ein Aufruf der Komponente.
  Quelle: Code von loomux (`internal/code/extract/ecmascript/edges.go`) und
  `docs/de/cli-reference.md`. Danach neu gepinnt (`loomux wiki repin`): die
  Seiten, die `docs/de/cli-reference.md` zitieren, gegen die Änderung
  gelesen; nur der Absatz zu JavaScript und TypeScript ist neu.
- 2026-11-12 — `topics/code-graph.md`: JavaScript und TypeScript als
  Sprachen des Graphen (ein Extraktor für beide, Resolver mit Aliasen aus
  `tsconfig.json`/`jsconfig.json`, CommonJS und Re-Exporten), Auflösung je
  Familie statt je Sprache, die Web-Übergaben der JavaScript-Seite, der Stack
  `typescript` in Presets und Rang, Testdateien und die Lücken von
  JavaScript und TypeScript als offener Punkt; G5b ist gebaut.
  `topics/scheiben-und-abnahme.md`: G5b ✅. Quelle: Code von loomux
  (`internal/code/extract/ecmascript`, `internal/code/resolve/ecmascript.go`,
  `internal/code/resolve/resolve.go`, `internal/verify/plan.go`) und
  `docs/de/cli-reference.md`. Danach neu gepinnt (`loomux wiki repin`): die
  Seiten, die `docs/de/cli-reference.md`, `docs/de/configuration.md` (Satz zu
  Yarn Plug'n'Play) und `docs/de/architecture.md` zitieren, ohne Bezug zu
  JavaScript oder TypeScript außer den beiden oben, gegen die Änderung
  gelesen.
- 2026-11-12 — `syntheses/graph-hinweis-im-waechter.md`: Abschnitt „Mit dem
  echten Binary“ neu; der Hinweis ist gebaut, standardmäßig an, kostet nach
  drei Korrekturen +5 % Tokens und bleibt im Zeitbudget des Hooks. Quelle:
  `docs/de/benchmarks.md`, Eintrag „Der Graph-Hinweis im Wächter“,
  `internal/hooks/graphhint.go`.
- 2026-11-12 — Quellen neu gepinnt (`loomux wiki repin`), Inhalt
  unverändert: `docs/de/cli-reference.md` hält fest, dass die
  `graph_*`-Werkzeuge kein `scope` mehr verlangen (`loomux mcp` setzt das
  sichtbare Gebiet seines Projekts ein, sonst nimmt der Dienst das einzige
  sichtbare); keine zitierende Seite sagt, dass `scope` Pflicht sei. Quellen:
  `internal/cli/mcp.go`, `internal/serve/graph/tools.go`.
- 2026-11-12 — Quellen neu gepinnt (`loomux wiki repin`), Inhalt
  unverändert: `docs/de/cli-reference.md` hält fest, dass `scope` der
  MCP-Werkzeuge und von `loomux brain` auch das letzte Segment genau eines
  sichtbaren Scopes annimmt (`loomux` für `project/loomux`); keine
  zitierende Seite sagt etwas über die Auflösung eines Scopes. Quelle:
  `internal/brain/privacy/areas.go`.
- 2026-11-12 — Quellen neu gepinnt (`loomux wiki repin`), Inhalt
  unverändert: `docs/de/cli-reference.md` hält fest, welchen Treffer
  `graph callers` und `graph_trace_calls` bei mehreren nehmen (exakte
  Schreibweise vor Groß-/Kleinschreibung, Nicht-Test vor Test); keine
  zitierende Seite sagt etwas über die Auflösung eines Symbols. Quelle:
  `internal/code/blast/resolve.go`.

## 2026-11-11

- 2026-11-11 — `syntheses/graph-hinweis-im-waechter.md` neu: vier
  Agentenrunden zum Graph-Hinweis im Wächter; erst der Graph, dann der
  Hinweis, und die Form ist die einmalige Ablehnung des ersten grep.
  Quelle: `docs/de/benchmarks.md`, Eintrag „Funktionswerte und Ketten im
  Go-Graph“, und die Spike-Läufe dieser Sitzung.
- 2026-11-11 — `topics/code-graph.md`: Absatz „Funktionswerte und Ketten
  (Go)“ neu; der Go-Graph zieht `references`-Kanten für Funktionswerte und
  löst verkettete Aufrufe über den Ergebnistyp auf. Quelle:
  `internal/code/extract/golang/extract.go`, `internal/code/resolve/resolve.go`,
  `docs/de/benchmarks.md`.
- 2026-11-11 — `entities/zvec-grep.md` neu: zvec-grep 0.3.0 gegen
  `loomux graph grep` und tgrep gemessen; exakt ist loomux schneller, `zg`
  ergänzt Suche nach Bedeutung. Quelle: `docs/de/benchmarks.md`, Abschnitt
  „Vergleich mit zvec-grep“, Rohdaten
  `zvec-vergleich-windows-run1.json`.

- 2026-11-11 — Quellen neu gepinnt (`loomux wiki repin`):
  `docs/de/configuration.md` (C#-Variante `mtp` für Microsoft.Testing.Platform,
  `xunit.v3` in `tests_when`) berührt keine Aussage der zitierenden Seiten
  (Schreibschranke, Datenmodell und Bereiche, Datenschutz und Kanäle,
  Modelladapter), gegen die Änderung gelesen.
- 2026-11-11 — `topics/code-graph.md`: PHP als Sprache des Graphen (Extraktor
  mit Namespace je Typ und Funktion, Resolver mit den Namensregeln von PHP,
  Testdateien) und die Lücken von PHP als offener Punkt. Quelle: Code von
  loomux (`internal/code/extract/php`, `internal/code/resolve/php.go`) und
  `docs/de/cli-reference.md`. Danach neu gepinnt (`loomux wiki repin`): die
  Seiten, die `docs/de/cli-reference.md` und `docs/de/architecture.md`
  zitieren, ohne PHP-Bezug außer `topics/code-graph.md`, gegen die Änderung
  gelesen.
- 2026-11-11 — `topics/code-graph.md`, Java: Aufrufe zwischen den Methoden
  auf oberster Ebene einer kompakten Quelldatei lösen sich auf; die Lücke
  entfällt. Quelle: Code von loomux (`internal/code/resolve/java.go`).
  Danach neu gepinnt: `docs/de/cli-reference.md` (Aufrufreihenfolge und
  `*TestCase.java`) berührt keine andere zitierende Seite.
- 2026-11-11 — `topics/code-graph.md`, Java: `super.m()` sucht nur in den
  Basen; die dateiweite Namensmenge hinter `obj.m()` steht unter den Lücken.
  Quelle: Code von loomux (`internal/code/resolve/java.go`,
  `internal/code/extract/java/edges.go`).
- 2026-11-11 — Quellen neu gepinnt (`loomux wiki repin`): `docs/de/cli-reference.md`
  (Herkunft `variant <a> over <b>`, `--show` je Bereich, Receiver-Regel von
  Java) und `docs/de/configuration.md` (Variante je Bereich, Android,
  Gradle-Lint) berühren keine Aussage der zitierenden Seiten außer
  `topics/code-graph.md`, gegen die Änderung gelesen.
- 2026-11-11 — `topics/code-graph.md`: Java als Sprache des Graphen (Extraktor
  mit Paket je Datei, Resolver, Testdateien, Prüfkette) und die Lücken von
  Java als offener Punkt. Quelle: Code von loomux
  (`internal/code/extract/java`, `internal/code/resolve/java.go`) und
  `docs/de/cli-reference.md`.
- 2026-11-11 — Quellen neu gepinnt (`loomux wiki repin`): die Seiten, die
  `docs/de/cli-reference.md` und `docs/de/architecture.md` zitieren, ohne
  Java-Bezug außer `topics/code-graph.md`, gegen die Änderung gelesen.
- 2026-11-11 — `topics/code-graph.md`: C++ als Sprache des Graphen (Extraktor,
  Resolver, Klassen-Scope der Brücke, Szenenknoten und -verbindungen auf
  GDExtension-Klassen, Prüfkette), die Lücken von C++ als offener Punkt, der
  Punkt „C++ für Godot“ entfällt; die `partial`-Lücke steht nur noch einmal.
  `topics/scheiben-und-abnahme.md`: G5d fertig, G5b offen. Quelle: Code von
  loomux (`internal/code/extract/cpp`, `internal/code/resolve/cpp.go`) und
  `docs/de/architecture.md`, `docs/de/cli-reference.md`,
  `docs/de/configuration.md`.
- 2026-11-11 — Quellen neu gepinnt (`loomux wiki repin`): die Seiten, die
  `docs/de/cli-reference.md`, `docs/de/configuration.md` und
  `docs/de/architecture.md` zitieren, ohne C++-Bezug außer den beiden oben,
  gegen die Änderung gelesen.

## 2026-11-09

- 2026-11-09 — Quellen neu gepinnt (`loomux wiki repin`), Inhalt
  unverändert: `docs/de/cli-reference.md` (`dev swap-binary` kopiert das
  Pilot-Binary nach `%LOCALAPPDATA%\loomux\dev\<Ordner>\`) und
  `docs/de/configuration.md` (Go-Lanes nennen ein Low-Label) berühren keine
  Aussage der zitierenden Seiten. Danach erneut gepinnt, nachdem
  `docs/de/cli-reference.md` festgehalten hat, dass eine Worktree-Sitzung die
  Kopie des Hauptcheckouts startet; auch das berührt keine zitierende Seite.
- 2026-11-09 — `topics/code-graph.md`, Go-Punkt: „Feldselektoren als
  Schlüssel“ war falsch; Go 1.27 erlaubt beförderte Felder als Schlüssel in
  Struct-Literalen (`Outer{B: v()}`), ein Selektor wie `Inner.B` bleibt
  ungültig. Quelle: `go/types` (`literals.go`, Versionsprüfung `go1_27`),
  `internal/compat/testdata/go-syntax-1.27/syntax.go`.
- 2026-11-09 — `topics/code-graph.md`, Abschnitt „Wie der Graph entsteht“,
  Go-Punkt: gelesen werden die gepflegten Go-Versionen 1.26 und 1.27 mit
  ihren neuen Sprachmitteln, geprüft je Version über die
  Kompatibilitätsliste, Pre-Releases vorab ohne Gate. Quelle:
  `internal/code/extract/golang/versions_test.go`, go.dev/doc/go1.26,
  go.dev/doc/go1.27.
- 2026-11-09 — Repin von `docs/de/cli-reference.md`: geändert ist nur der
  Satz zu `loomux dev compat run --describe` (das neue Feld `install`, die
  Version in der Schreibweise des Installers). Keine der zitierenden Seiten
  sagt etwas über den Compat-Lauf; ihre `sources:` zieht der Repin nach,
  ebenso die von `syntheses/warum-fast-die-vorgabe-bleibt.md`. Quelle:
  `docs/de/cli-reference.md`.
- 2026-11-09 — Repin von `docs/de/cli-reference.md`: geändert sind nur die
  Zeilen zu `loomux dev compat matrix` und `scout` (`--findings`, die Art
  `kind` der Funde). Keine der zitierenden Seiten (`entities/brain-daemon.md`,
  `entities/okf.md`, `entities/qmd.md`, `topics/brain-maintenance.md`,
  `topics/code-graph.md`, `topics/datenmodell-und-bereiche.md`,
  `topics/datenschutz-und-kanaele.md`, `topics/scheiben-und-abnahme.md`,
  `topics/suche-und-profile.md`, `topics/wiki-schicht.md`) sagt etwas über
  den Compat-Scout; ihre `sources:` zieht der Repin nach, ebenso die von
  `syntheses/warum-fast-die-vorgabe-bleibt.md`, die
  `topics/suche-und-profile.md` zitiert. Quelle:
  `docs/de/cli-reference.md`.

## 2026-11-08

- 2026-11-08 — `topics/code-graph.md`: neuer Abschnitt zum Start von
  `graph grep` (Ursache korrigiert: zwei serielle Walks und Neubau nach einer
  Änderung, nicht das Laden von Wiring-Datei und Index), zum Overlay bis 200
  Dateien, zu `--trust-index` mit `index_built` und zum Graph-Wächter von
  `loomux serve`. `topics/brain-maintenance.md`: ein Halbsatz, dass der
  Graph-Wächter das Brain nicht betrifft. Kein Widerspruch zu einer bestehenden
  Aussage, die frühere Lesart (Laden als Ursache) steht nur noch im
  Benchmark-Eintrag, dort als korrigiert markiert. Quelle: Code von loomux
  (`internal/code/query`, `internal/serve/watch`), `docs/de/cli-reference.md`
  und `docs/de/benchmarks.md`.

## 2026-11-04

- 2026-11-04 — `topics/code-graph.md` und
  `topics/datenschutz-und-kanaele.md`: `graph grep` durchsucht den Suchkorpus
  aller nicht ignorierten Textdateien über einen Trigramm-Index, und
  `--channel cloud` liest die `never`-Deklaration; die Aussage „kein Kanal, kein
  Filter“ gilt nur noch ohne dieses Flag. Quelle: Code von loomux
  (`internal/code/query/grep.go`, `internal/code/corpus`, `internal/code/trigram`)
  und `docs/de/cli-reference.md` §6.

## 2026-10-25

- 2026-10-25 — `syntheses/modelladapter-ueber-die-cli.md`: Abschnitt
  „Umgesetzt“ (drei Adapter, Strata über `claude`, agy-Warnung, gemessene
  Befunde), `realization: implemented`. Kein Widerspruch zu einer bestehenden
  Aussage. Quelle: Code von loomux (`internal/flow/model/cli`).

## 2026-10-24

- 2026-10-24 — `syntheses/modelladapter-ueber-die-cli.md`: neu. Entscheidung des
  Nutzers: Modelladapter zuerst über die CLIs von Claude und Gemini,
  API-Adapter später. Kein Widerspruch zu einer bestehenden Seite. Quelle:
  `docs/de/flows.md`, `docs/de/configuration.md` und Code von loomux
  (`internal/flow/model`).

## 2026-10-19

- 2026-10-19 — `topics/code-graph.md`: Absatz „Godot-Projekte“ um Godot 3
  neben Godot 4 ergänzt (Lesen nach der Form, Methoden und Signale als Wert,
  Szenenverbindungen, Szenen-Autoloads, `uid://`). Kein Widerspruch zu einer
  bestehenden Aussage. Quelle: Code von loomux
  (`internal/code/extract/gdscript`, `internal/code/resolve/gdscript.go`) und
  die Spec `docs/.superpowers/specs/2026-10-19-gdscript-godot-linien-design.md`.

## 2026-10-16

- 2026-10-16 — `topics/code-graph.md`: Abschnitt „In Hook und Prüfkette“ um die
  Prüfart `rules` ergänzt (Ebenenkarte, Kanten aus dem im Prozess gebauten
  Graphen, Lane-Träger, keine Planung ohne `[rules]`). Kein Widerspruch zu einer
  bestehenden Aussage. Quelle: Code von loomux (`internal/verify/rules`,
  `internal/config/rules.go`, `internal/verify`) und die Spec
  `docs/.superpowers/specs/2026-10-16-projektregeln-design.md`; die deutsche
  Nutzerdoku zieht nach dem Repin nach.

## 2026-10-13

- 2026-10-13 — `topics/schreibschranke.md`, `topics/brain-maintenance.md`,
  `topics/code-graph.md`, `topics/datenmodell-und-bereiche.md`,
  `topics/datenschutz-und-kanaele.md`, `topics/scheiben-und-abnahme.md`,
  `topics/suche-und-profile.md`, `topics/wiki-schicht.md`,
  `entities/brain-daemon.md`, `entities/okf.md`, `entities/qmd.md`: gegen
  `docs/de/cli-reference.md` geprüft; die Tabelle der zwölf Werkzeuge nennt
  nun `file` statt `file_path` für `graph_file_api` und führt `in` bei
  `graph_trace_calls` und `graph_find_all` auf, wie das Schema es nimmt. Keine
  Aussage dieser Seiten hing an Argumentnamen, keine Prosa angepasst. Quelle:
  `docs/de/cli-reference.md`.
- 2026-10-13 — `topics/schreibschranke.md`, `topics/brain-maintenance.md`,
  `topics/code-graph.md`, `topics/datenmodell-und-bereiche.md`,
  `topics/datenschutz-und-kanaele.md`, `topics/scheiben-und-abnahme.md`,
  `topics/suche-und-profile.md`, `topics/wiki-schicht.md`,
  `entities/brain-daemon.md`, `entities/okf.md`, `entities/qmd.md`: gegen
  `docs/de/hooks.md` und `docs/de/cli-reference.md` geprüft; die Doku nennt
  nun, dass `loomux worktree remove` einen gesperrten Worktree ablehnt, bevor
  ein Link entfernt wird, dass `remove` als Ausnahme auch eine Junction mit
  anderem Ziel entfernt, und dass nach einer späteren Ablehnung durch Git
  `link` nur die konfigurierten Junctions wieder anlegt. Keine Aussage dieser
  Seiten hing an `worktree remove`, keine Prosa angepasst. Quelle:
  `docs/de/hooks.md`, `docs/de/cli-reference.md`.

## 2026-10-12

- 2026-10-12 — `topics/schreibschranke.md`, `topics/brain-maintenance.md`,
  `topics/code-graph.md`, `topics/datenmodell-und-bereiche.md`,
  `topics/datenschutz-und-kanaele.md`, `topics/scheiben-und-abnahme.md`,
  `topics/suche-und-profile.md`, `topics/wiki-schicht.md`,
  `entities/brain-daemon.md`, `entities/okf.md`, `entities/qmd.md`: gegen
  `docs/de/hooks.md` und `docs/de/cli-reference.md` geprüft; die Doku nennt
  nun, dass `loomux worktree remove` vor Git jede Junction und jeden
  Verzeichnis-Symlink im Baum entfernt (den Link, nie sein Ziel) und
  abbricht, wenn einer bleibt, weil Git for Windows 2.31 bis 2.53 durch eine
  fremde Junction hindurch in den Haupt-Checkout löscht. Keine Aussage dieser
  Seiten hing an `worktree remove`, keine Prosa angepasst. Gemessen am
  2026-10-12 mit MinGit. Quelle: `docs/de/hooks.md`, `docs/de/cli-reference.md`.
- 2026-10-12 — `topics/datenschutz-und-kanaele.md`: gegen
  `docs/de/configuration.md` und `docs/de/cli-reference.md` geprüft; die Seite
  nennt nun die Befehle `loomux graph` auf der Kommandozeile als Ausnahme von
  `never` (kein Kanal, kein Filter: `graph grep` gibt Zeilen einer
  `never`-Datei aus, `graph ask --source` ihren Text).
  `topics/code-graph.md`, `topics/datenmodell-und-bereiche.md`,
  `topics/schreibschranke.md`, `topics/suche-und-profile.md`,
  `topics/brain-maintenance.md`, `topics/scheiben-und-abnahme.md`,
  `topics/wiki-schicht.md`, `entities/brain-daemon.md`, `entities/okf.md`, `entities/qmd.md`: geprüft;
  keine Aussage dieser Seiten hing an den geänderten Stellen (die Kanal-Zeile
  der `brain`-Befehle und der neue Absatz zu `loomux graph`), keine Prosa
  angepasst. Quelle: `docs/de/configuration.md`, `docs/de/cli-reference.md`.
- 2026-10-12 — `topics/datenschutz-und-kanaele.md`: gegen
  `docs/de/configuration.md` geprüft; `never` gilt nun ausdrücklich auf jedem
  Kanal von loomux, und die Seite sagt, dass `never` und `local_only` nicht
  verhindern, dass ein Agent mit den Werkzeugen seines Hosts liest.
  `topics/datenmodell-und-bereiche.md`, `topics/schreibschranke.md`: geprüft;
  keine Aussage dieser Seiten hing am geänderten Abschnitt, keine Prosa
  angepasst. Die Konfigurationsreferenz begrenzt `[privacy]` auf die eigenen
  Kanäle von loomux (Suche, Lesen, MCP-Werkzeuge): Das `Read`-Werkzeug des
  Hosts und ein `cat` erreichen einen `never`-Pfad, weil der Wächter nicht
  liest; die Zusage, sensible Daten gelangten nie an externe Modelle, ist
  gestrichen. Quelle: `docs/de/configuration.md`.
- 2026-10-12 — `topics/schreibschranke.md`: gegen `docs/de/hooks.md` geprüft;
  die Seite sagt, die Schranke prüfe Shell-Zeilen nicht gegen das
  Zustandsverzeichnis, und verweist für die Grenzen auf die Liste in
  Abschnitt 7; beides bleibt wahr, keine Prosa angepasst. Die Liste fasst die
  Shell-Zeilen jetzt weiter: Sie kommen an der Schranke vorbei, wohin sie auch
  schreiben (Zustandsverzeichnis samt installiertem `loomux.exe`,
  `~/.claude/settings.json`, Dateien unter `~/.gemini`); die Nutzereinstellungen
  gehören zur Hook-Verdrahtung, gegen die schreibenden Werkzeuge geschützt, nicht
  gegen die Shell. Gemessen am 2026-10-12. Quelle: `docs/de/hooks.md`.
- 2026-10-12 — `topics/schreibschranke.md`: gegen `docs/de/hooks.md` geprüft;
  die Seite verweist auf die Liste der Grenzen in Abschnitt 7, ohne sie
  aufzuzählen, keine Prosa angepasst. Die Liste führt nun als siebte Grenze die
  Hook-Verdrahtung des Hosts (`.claude/settings.json`,
  `.claude/settings.local.json`, `.agents/hooks.json`): Sie ist nicht
  geschützt, und ein Agent, der sie umschreibt, schaltet den Wächter ab der
  nächsten Sitzung ab. Quelle: `docs/de/hooks.md`.

## 2026-10-11

- 2026-10-11 — `topics/schreibschranke.md`, `topics/datenmodell-und-bereiche.md`,
  `topics/datenschutz-und-kanaele.md`, `entities/qmd.md`: gegen
  `docs/de/hooks.md`, `docs/de/configuration.md` und
  `docs/de/getting-started.md` geprüft. Der Hooks-Leitfaden führt die Grenzen
  von Wächter und Schranke jetzt in einer Liste (Abschnitt 7: Werkzeuge, die der
  Hook nicht beurteilt, Programme, die die Datei selbst öffnen, nicht erkannte
  Schreibweisen, Links und Junctions, Hardlinks, Shell-Zeilen ins
  Zustandsverzeichnis); die Konfigurationsreferenz, der Einstieg, die
  Doku-Übersicht und das README verweisen darauf, statt je eigene Umgehungen
  aufzuzählen. `topics/schreibschranke.md` verweist in „Was bewusst nicht
  geschieht" auf die Liste; die übrigen Seiten sagen nichts, was an einem
  geänderten Satz hängt, ihre `sources:` zieht der Repin nach. Quelle:
  `docs/de/hooks.md`, `docs/de/configuration.md`,
  `docs/de/getting-started.md`.
- 2026-10-11 — `topics/schreibschranke.md`: gegen `docs/de/hooks.md` geprüft;
  die Seite sagt nichts über Zeichenketten, die eine Shell ausführt, keine
  Prosa angepasst. Der Hooks-Leitfaden sagt nun, dass die Befehlsregeln, die
  reguläre Ausdrücke sind (`[policy.commands]`, die eingebaute für
  `git push`), nur die Zeile treffen, wie sie geschrieben steht, und dass nur
  die Regeln für loomux' eigene Befehle die Zeichenkette von `bash -c` lesen.
  Quelle: `docs/de/hooks.md`.
- 2026-10-11 — `entities/qmd.md`, `topics/datenschutz-und-kanaele.md`,
  `topics/schreibschranke.md`, `topics/datenmodell-und-bereiche.md`: gegen die
  neu gegliederten `docs/de/getting-started.md` (Ersteinrichtung, sechs
  Abschnitte) und `docs/de/configuration.md` (Inhaltsverzeichnis, „Der erste
  Tag") geprüft; keine Aussage dieser Seiten hing an einem geänderten
  Abschnitt. Die Konfigurationsreferenz begrenzt jetzt, was die Schranke
  schützt (Dateiwerkzeuge des Hosts, nur solange kein registrierter Baum das
  Zustandsverzeichnis umschließt, Shell-Zeilen und MCP-Dateiwerkzeuge ungeprüft);
  `topics/schreibschranke.md` sagt das in „Was bewusst nicht geschieht" nun
  ebenso, die `sources:` bleiben unberührt. Die Installation steht jetzt in
  `docs/de/install.md`. `topics/code-graph.md` und
  `topics/scheiben-und-abnahme.md`: die Verweise auf die Roadmap im README
  nennen die Funktion statt der entfernten Stufenkürzel (Graph-Visualizer,
  offene Arbeit). Quelle: `docs/de/getting-started.md`,
  `docs/de/configuration.md`, `README.md`.

## 2026-10-06

- 2026-10-06 — `topics/brain-maintenance.md`: Konflikt zu `--reject`
  aufgelöst, die Seite war veraltet. Eine Ablehnung schiebt `revision` und
  `content_hash` in `sources[]` und den Registern vor; die Referenz tat das
  nicht. Kasten entfernt, `open_conflicts` wieder 0. Quelle:
  `docs/de/cli-reference.md` (`loomux approve`).
- 2026-10-06 — `topics/code-graph.md`: Konflikt zu G4c aufgelöst, veraltet war
  die Nutzerdoku. `docs/de/architecture.md` und `docs/en/architecture.md`
  nennen als offen nur noch G5b bis G5d. Kasten entfernt, `open_conflicts`
  wieder 0. Quelle: `docs/de/architecture.md`, `docs/de/cli-reference.md`
  (`check stop`).
- 2026-10-06 — `topics/suche-und-profile.md`: Konflikt zur Tokenmenge in
  `status` aufgelöst; der Absatz nennt sie als Absicht des Vorgängers, gebaut
  ist sie nicht. Kasten entfernt, `open_conflicts` wieder 0. Quelle:
  `docs/de/cli-reference.md` (`loomux brain status`).

## 2026-10-05

- 2026-10-05 — alle Inhaltsseiten mit `sources[]`: die Quellen zeigen auf die
  Nutzerdoku unter `docs/de/` oder, bei den Synthesen, auf Wiki-Seiten, weil
  die Arbeitspapiere ins Archiv-Release gehen; die Vorgänger werden nicht mehr
  genannt. Wo eine Seite einer neuen Quelle widerspricht, steht ein
  Konfliktkasten (`brain-maintenance.md`, `code-graph.md`,
  `suche-und-profile.md`). `_schema.md` nennt die neuen Rohquellen. Quelle:
  Code von loomux (`.loomux/config.toml`, `[index]`).
- 2026-10-05 — `topics/architektur-grundsaetze.md`: sagt jetzt ausdrücklich,
  dass keine Nutzerdoku unter `docs/de/` die Grundsätze, die Vertrauenskette
  und die Fehlerstellen belegt; sie sind aus dem Architektur-Design und der
  Fusions-Spec des Vorgängers verdichtet, die heute in den Arbeitspapieren des
  Archiv-Release `archive/parity-recordings` liegen. `docs/de/architecture.md`
  bleibt die formale Quelle. Quelle: `docs/.superpowers/specs/2026-09-14-loomux-fusion-design.md`
  in den Arbeitspapieren des Archiv-Release `archive/parity-recordings`.
- 2026-10-05 — `topics/datenmodell-und-bereiche.md`: der Konfliktkasten zum
  Ort des Wikis entfällt, `open_conflicts` wieder 0. Die Aufteilung
  Wissens-Vault gegen Code-Repo und ihre vier Gründe sind als Stand bis zum
  Umzug am 2026-09-16 datiert; seit dem Umzug liegt das Wiki im Repo. Quelle:
  `docs/de/cli-reference.md` (`loomux area add`), `docs/de/configuration.md`
  (`[layout] wiki`).
- 2026-10-05 — `topics/wiki-schicht.md`: der Konfliktkasten zu den Achsen von
  `loomux brain check` entfällt, `open_conflicts` wieder 0; es sind zwei
  Achsen, `okf` und `house`, und `house` trägt die Föderationsregeln. Quelle:
  `docs/de/cli-reference.md` (`loomux brain check`).
- 2026-10-05 — `topics/code-graph.md`: nennt das Vorbild nur noch über
  `NOTICE.md`. Quelle: `internal/notices/NOTICE.md`.

## 2026-09-24

- 2026-09-24 — `topics/architektur-grundsaetze.md`: Konflikt zu Grundsatz 5
  aufgelöst — beides gilt in verschiedenem Kontext: die Wissensschicht
  degradiert, Wächter und Tore scheitern geschlossen. Kasten entfernt,
  `open_conflicts` auf 0. Die Entscheidung steht zuerst in der Quelle:
  `docs/.superpowers/specs/2026-09-14-loomux-fusion-design.md` in den
  Arbeitspapieren des Archiv-Release `archive/parity-recordings`,
  „Fehlerverhalten“. Der Titel „Die Stufen und ihre Abnahme“ ist in allen
  Verweisen nachgezogen.
- 2026-09-24 — `audit.md`: die Fälle `loomux-2026-09-24-5565` und
  `loomux-2026-09-24-947f` zweimal abgelehnt; sie meldeten Änderungen der
  Fusions-Spec, gegen die beide Seiten schon verdichtet waren.

- 2026-09-24 — `topics/datenmodell-und-bereiche.md`,
  `topics/suche-und-profile.md`: verweisen auf die beiden neuen Seiten.
- 2026-09-24 — `topics/schreibschranke.md`: neu. Registry, Manifest und
  Policy, verknüpfte Worktrees und `open.toml`. Quelle:
  `docs/.superpowers/specs/2026-09-15-loomux-schranke-worktrees-design.md`,
  `docs/.superpowers/specs/2026-09-16-loomux-schranke-samerepo-design.md` und
  `docs/.superpowers/specs/2026-09-24-schranke-open-toml-design.md` in den
  Arbeitspapieren des Archiv-Release `archive/parity-recordings`; Code von
  loomux (`internal/brain/guard`, `internal/config`).
- 2026-09-24 — `topics/code-graph.md`: neu. Extraktion, Rang und
  Blast-Radius, `graph`-Befehle und die sieben `graph_*`-Werkzeuge; wo die Spec
  überholt ist, steht der gebaute Stand. Quelle:
  `docs/.superpowers/specs/2026-09-14-loomux-code-graph-design.md` in den
  Arbeitspapieren des Archiv-Release `archive/parity-recordings`, Code von
  loomux (`internal/code`), Migrationsplan.
- 2026-09-24 — `topics/wiki-schicht.md`: gegen die Spec der Stufe 3
  verdichtet — zwei Regelsätze im Lint, die Wiki-Werkzeuge, der Commit einer
  Freigabe, die Skills noch nicht in loomux; `implemented_in` auf `db780a0`.
  Quelle: `docs/.superpowers/specs/2026-09-19-loomux-stufe-3-design.md` und
  `docs/.superpowers/specs/2026-09-23-loomux-stufe-4-design.md` in den
  Arbeitspapieren des Archiv-Release `archive/parity-recordings`.
- 2026-09-24 — `topics/brain-maintenance.md`: gegen die Specs der Stufen 3
  und 4 verdichtet — Teilstufen 3a bis 3c, Auffangdurchgang vor `reindex`,
  Prüfzentrum, Ablauf einer Freigabe, der geerbte Fehler von `--reject`, die
  Kandidaten des Merge-Auslösers. Quelle: wie oben.
- 2026-09-24 — `topics/architektur-grundsaetze.md`: Grundsätze der Fusion
  ergänzt, das lokale Modell als Absicht datiert, `realization` auf
  `in_progress`; Konfliktkasten zu Grundsatz 5 gegen das Fehlerverhalten der
  Fusion, `open_conflicts` auf 1. Quelle:
  `docs/.superpowers/specs/2026-09-14-loomux-fusion-design.md` in den
  Arbeitspapieren des Archiv-Release `archive/parity-recordings`.
- 2026-09-24 — `topics/scheiben-und-abnahme.md`: heißt „Die Stufen und ihre
  Abnahme“; die Scheiben des Altprojekts durch die Stufen von loomux ersetzt,
  mit Fertig-Bedingungen, Stand jeder Stufe, Reihenfolge und Paritätsnachweis.
  Quelle: `docs/.superpowers/specs/2026-09-14-loomux-fusion-design.md` in den
  Arbeitspapieren des Archiv-Release `archive/parity-recordings`,
  Migrationsplan.
- 2026-09-24 — `sources/`: alle elf Source-Seiten gelöscht. Die Rohquellen
  liegen im selben Repo und stehen im Register; die Seiten zitieren sie direkt
  (`_schema.md`). Die Links auf die gelöschten Seiten sind Text geworden.
- 2026-09-24 — `topics/wiki-schicht.md`: `loomux lint --scope` und
  `loomux brain check` aus Stufe 3c ergänzt; die Regeln, die es in Go „noch
  nicht“ gab, sind gebaut. Quelle: Code von loomux (`internal/brain/wiki`,
  `internal/brain/check`), Migrationsplan.
- 2026-09-24 — `topics/brain-maintenance.md`: Stufe 3 ist gebaut
  (`reconcile`, `cases`, `case`, `approve`, Nachholen im Dienst),
  `realization` auf `in_progress`; offen bleiben der Prüfvorschlag des lokalen
  Modells und der `post-merge`-Hook (Stufe 4). Quelle: Code von loomux
  (`internal/brain/maintenance`, `internal/brain/apply`), Migrationsplan.
- 2026-09-24 — `log.md`: nach Tagen gruppiert, neueste zuerst, wie OKF §9 es
  verlangt. Quelle: OKF v0.2, §9.
- 2026-09-24 — alle Seiten mit `sources[]`: jede `doc_id` auf die ID gesetzt,
  die das Register von `project/loomux` für ihre `resource` führt. Die alten
  IDs stammten aus dem Register des Vorgängers, und die Quellen unter
  `docs/.superpowers/` (heute in den Arbeitspapieren des Archiv-Release
  `archive/parity-recordings`) standen in keinem Register; `reconcile` konnte eine
  geänderte Quelle so keiner Seite zuordnen. `content_hash` und `revision`
  bleiben der Stand, aus dem die Seiten verdichtet wurden. Quelle:
  `_identities.tsv` nach `loomux reindex`.

## 2026-09-17

- 2026-09-17 — `topics/datenmodell-und-bereiche.md`: die Aussage, ein Wiki im
  Code-Repo sei keine Option, bis zum Umzug datiert.
- 2026-09-17 — `topics/wiki-schicht.md`: `loomux lint` und `loomux wiki-gate`
  mit ihren fünf Regeln beschrieben, der Rest der alten Liste als nicht gebaut
  benannt. Quelle: Code von loomux (`internal/brain/wiki`).
- 2026-09-17 — `topics/suche-und-profile.md`: die drei Ketten am MCP-Daemon und
  die Messung von `brain search --profile fast` vom 2026-09-16 ergänzt. Quelle:
  `docs/de/benchmarks.md`.
- 2026-09-17 — `topics/scheiben-und-abnahme.md`: Scheiben heißen Stufen, die
  Abnahme einer Stufe samt Mutationsrunde ab 1b ergänzt. Quelle: Fusions-Spec,
  Abnahme.
- 2026-09-17 — `topics/datenmodell-und-bereiche.md`: Manifestnamen und Orte von
  loomux ergänzt, die Lint-Regel `wrong-direction` als nur bis zum Umzug
  gültig datiert. Quelle: Code von loomux (`internal/config`, `internal/brain`).
- 2026-09-17 — `topics/brain-maintenance.md`: die Scheibe heißt seit dem Umzug
  Stufe 3, und in Go ist davon nichts gebaut. Quelle: Fusions-Spec, Stufenplan.
- 2026-09-17 — `syntheses/warum-fast-die-vorgabe-bleibt.md`: der Beleg zur
  Entscheidung 46 zeigt auf seinen neuen Ort im Bereich `project/loomux`.
  Quelle: das Messprotokoll zur Entscheidung 46 des Vorgängers
  (`entscheidung-46.md` in den Arbeitspapieren des Archiv-Release
  `archive/parity-recordings`).
- 2026-09-17 — `sources/architektur-spec.md`: Konfliktkasten gesetzt,
  `open_conflicts` auf 1 — der `content_hash` der umgezogenen Spec stimmt nicht
  mehr mit dem verdichteten Stand. Quelle: die Architektur-Spec des Vorgängers
  vom 2026-08-18 (heute in den Arbeitspapieren des Archiv-Release
  `archive/parity-recordings`).
- 2026-09-17 — `entities/qmd.md`: der Aufruf über die Kommandozeile datiert;
  loomux fragt qmds MCP-Daemon, die Reihenfolge trägt der Score nur auf den
  beiden rerankerfreien Wegen. Quelle: Code von loomux (`internal/brain`).
- 2026-09-17 — `entities/brain-daemon.md`: datiert, dass die Seite bis zum
  Umzug gilt; loomux fragt keinen brain-Daemon und spricht nur qmds Daemon über
  HTTP an. Quelle: Code von loomux (`internal/brain`).

## 2026-09-16

- 2026-09-16 — Bündel des Vorgängers übernommen: 24 Inhaltsseiten und das
  Regelwerk; Kataloge, Protokoll, Audit und Register neu angelegt.
