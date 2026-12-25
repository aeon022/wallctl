# wallctl: Videos als Hintergrundbild und Bildschirmschoner (macOS)

## Ziel
Minimales Werkzeug für den eigenen Mac, wie VidWall, aber im Terminal: Ordner hinzufügen,
alle Videos darin stehen zur Wahl, als Hintergrundbild und/oder Bildschirmschoner.

## Bedienung (TUI)
- `a` Ordner hinzufügen (Verzeichnis-Browser), `x` Ordner aus der Liste nehmen (Dateien bleiben).
- Liste aller Videos aus allen Ordnern, inklusive Unterordner.
- `Tab` wechselt zwischen den zwei Plätzen **Hintergrund** und **Schoner**.
- `Enter` setzt das markierte Video für den aktiven Platz.
- `r` stellt den aktiven Platz auf "Zufall pro Tag", `o` schaltet ihn aus.
- Die Kopfzeile zeigt, was in beiden Plätzen gerade läuft.

## Aufbau
1. `wallctl` (Go, Bubble Tea): TUI, schreibt `~/.config/wallctl/config.json`.
2. `wallctl sync`: entscheidet als einzige Stelle, welches Video je Platz dran ist, und legt eine
   lokale Kopie nach `~/.config/wallctl/current/{wallpaper,saver}.<endung>` (APFS-Klon, wenn möglich).
3. Player (Swift, LaunchAgent): spielt `current/wallpaper.*` hinter den Desktop-Icons auf allen
   Bildschirmen, stumm, in Schleife; pausiert, wenn verdeckt oder Bildschirm schläft; ruft
   jede Minute `wallctl sync` auf (Tageswechsel).
   Er setzt außerdem ein Standbild des Videos als macOS-Hintergrundbild (auch nach einem
   Wechsel des Schreibtischs) und bringt beim Ausschalten das vorherige Bild zurück.
4. `Wallctl.saver` (Swift): spielt `current/saver.*`.
- Ordner dürfen lokal, in iCloud Drive oder Dropbox liegen; der Verzeichnis-Browser bietet
  iCloud und Cloud-Ordner oben an. Durch die Kopie läuft alles auch offline.
- "Zufall pro Tag" ergibt sich aus Datum und Videoliste; stehen beide Plätze auf Zufall,
  zeigen sie dasselbe Video.
- `make install` / `make uninstall` richtet Programm, LaunchAgent und Schoner ein bzw. entfernt sie.
  Den Schoner wählt man einmal selbst in den Systemeinstellungen.

## Formate und Fehler
- mp4, mov, m4v. Andere Formate (webm, mkv) werden nicht gelistet.
- Ist die Quelle gerade nicht lesbar, läuft die letzte Kopie weiter. Ist der Platz aus oder gab es
  nie eine Kopie, kommt das frühere macOS-Hintergrundbild; der Schoner bleibt schwarz.

## Nicht dabei
Keine grafische Oberfläche, keine Video-Galerie zum Herunterladen, kein Ton,
keine Auswahl je Bildschirm, kein Umwandeln von Formaten.

## Ansätze
- **Gewählt:** Go-TUI wie die missionctl-Werkzeuge, dazu Player und Schoner in Swift.
- Alles in Swift: eine Sprache weniger, aber die TUI müsste von Hand gebaut werden.
- Eigener Leerlauf-Schoner im Player statt echtem Schoner: einfacher, sperrt aber nicht.
  Verworfen, weil der Test den echten Schoner bestätigt hat.

## Geprüft und offen
- Geprüft (2026-12-25, macOS 27.2.1): Ein selbst signierter Schoner lädt und spielt Videos
  aus sich selbst und aus `~/Movies`.
- Offen: Darf der Schoner aus `~/.config/wallctl/current` lesen (versteckter Ordner)? Erwartet ja.
- macOS fragt beim ersten Zugriff auf Cloud-Ordner einmal nach Erlaubnis. Ohne Signatur-Identität
  auf diesem Mac kann die Frage nach einem Neubau wiederkommen.
