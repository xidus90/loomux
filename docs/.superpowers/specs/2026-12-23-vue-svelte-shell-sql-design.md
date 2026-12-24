# Vue, Svelte, Shell und SQL wie die anderen Stacks

## Ziel

Die vier Stacks bekommen, was die anderen haben: Prüfkette, Code-Graph,
Layer-Regeln, Einträge in der Kompatibilitätsmatrix und Dokumentation in
beiden Sprachen. Was es für eine Sprache nicht als verbreitetes Werkzeug
gibt, bleibt `—`; es wird keine Prüfung erfunden.

## Ansätze

- **Gewählt:** je Sprache ein Extraktor auf der vorhandenen Grammatik von
  gotreesitter, ein Resolver und ein Preset, nach dem Muster von PHP, Rust und
  HTML. Skripte und Styles in Komponenten lesen die vorhandenen Extraktoren
  über `internal/code/extract/embed`.
- **SQL, abweichend:** die Grammatik kennt nur PostgreSQL, und davon wenig;
  `IN (SELECT …)`, `UNION` oder ein Trigger auf zwei Ereignisse enden in einem
  ERROR, der die folgenden Anweisungen mitnimmt. Eine ganze Datei von rund
  1 MB kostete sie 1,9 bis 15,3 s. Darum zerlegt ein eigener, vom Dialekt
  unabhängiger Scanner die Datei in Tokens und Anweisungen und liest
  Definitionen, Fremdschlüssel, Aufrufe und das Ziel von `INSERT`, `UPDATE` und
  `MERGE`; die Grammatik bekommt nur einzelne Abfragen (`FROM`, `JOIN`), höchstens
  100 kB je Abfrage und 500 kB je Datei. Gemessen an Dateien von 980 kB:
  `COPY`-Daten 11 ms, `INSERT`-Daten 63 bis 112 ms, lauter verschiedene Abfragen
  8 bis 12 s (Rechner unter Last).
- **Verworfen für SQL:** die Datei ganz mit der Grammatik lesen (Verluste nach
  jedem ERROR, Laufzeit); ganz ohne Grammatik (Aliase und
  Unterabfragen in `FROM` müsste der Scanner dann selbst unterscheiden).
- **Verworfen:** nur Prüfkette ohne Graph (das ist der heutige Stand mit mehr
  Lanes); Vue und Svelte als HTML lesen (die Komponentensyntax ginge verloren).

## Umfang je Stack

| Stack | lint | types | test | coverage | graph, rules |
|---|---|---|---|---|---|
| vue | eslint, biome-Variante | vue-tsc | vitest, Jest-Variante | lcov über linecov | ja |
| svelte | eslint, biome-Variante | svelte-check | vitest, Jest-Variante | lcov über linecov | ja |
| shell | shellcheck, Bereich und Datei | — | bats, wo vorhanden | kcov, nur wenn es real läuft | ja |
| sql | sqlfluff, Bereich und Datei | — | — | — | ja |

- Werkzeuge aus `node_modules` laufen erst, wenn sie installiert sind
  (`when_found`), wie bei TypeScript. Liegen Vue oder Svelte und TypeScript
  im selben Bereich, darf keine Lane doppelt laufen.

## Graph

- **vue, svelte:** Dateiknoten; Definitionen aus `<script>` (auch
  `setup`, `lang="ts"`, `context="module"`) und `<style>` (CSS, SCSS) als
  Teile. Importe zwischen Komponenten, JS und TS in beide Richtungen, ein
  Komponenten-Tag als Verweis auf die importierte Komponente, Handler im
  Template als Aufruf der Funktion im Skript, Klassen zu den eigenen Styles.
- **shell:** Dateien (`.sh`, `.bash`), Funktionen; `source`/`.` und der Aufruf
  eines Skripts des Repositorys als Import, Funktionsaufrufe in der Datei und
  über `source`. Pfade mit Variablen geben keine geratene Kante. `.zsh` nur,
  wenn die Bash-Grammatik es trägt.
- **sql:** Dateien, Tabellen, Views, Funktionen, Prozeduren, Trigger, Indizes,
  Typen; Verweise per Fremdschlüssel, `ALTER TABLE`, Vererbung und Partition,
  `FROM`/`JOIN`, `INSERT`/`UPDATE`/`DELETE`/`MERGE`; Aufrufe, auch in Rümpfen in SQL
  und PL/pgSQL. Namen ohne Rücksicht auf Groß- und Kleinschreibung, solange
  sie nicht in doppelten Anführungszeichen stehen, nach Schema, wo beide
  Seiten eines nennen. Die Definition derselben Datei geht vor; ein Name, den
  mehrere Dateien definieren (Migrationen), gibt keine Kante; eine temporäre
  Tabelle sieht nur ihre eigene Datei.

## Versionen

Gepflegte Versionen werden an der Quelle nachgeschlagen, je Version ein
Fixture mit Syntax, die sie eingeführt hat. SQL zählt nach
der Release-Linie von sqlfluff, geprüft mit vier Dialekten neben ANSI; Shell
nach der Bash-Version.

## Abnahme

`sh ci/gate.sh` grün, 100 % je Funktion, Matrix- und Doku-Tests grün, ein
Probelauf auf je einem echten Repository ohne Absturz.
