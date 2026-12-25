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
1. `wallctl` (Go, Bubble Tea): TUI, liest Ordner, schreibt `~/.config/wallctl/config.json`.
2. Player (Swift, LaunchAgent): Videofenster hinter den Desktop-Icons, auf allen Bildschirmen
   dasselbe Video, stumm, Endlosschleife. Pause, wenn der Desktop verdeckt ist oder der
   Bildschirm schläft. Übernimmt Änderungen ohne Neustart.
3. `Wallctl.saver` (Swift): liest dieselbe Datei und spielt das Schoner-Video.
- "Zufall pro Tag" ergibt sich aus Datum und Videoliste: Player und Schoner kommen ohne
  Absprache auf dasselbe Ergebnis, es wird nichts gespeichert. Wechsel um Mitternacht.
- `wallctl install` / `uninstall` richtet LaunchAgent und Schoner ein bzw. entfernt sie.
  Den Schoner wählt man einmal selbst in den Systemeinstellungen.

## Formate und Fehler
- mp4, mov, m4v. Andere Formate (webm, mkv) werden nicht gelistet.
- Fehlt das gewählte Video, bleibt das normale macOS-Hintergrundbild; der Schoner bleibt schwarz.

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
- Offen, zuerst zu prüfen: Darf der Schoner `~/.config/wallctl/config.json` lesen und Videos aus
  Schreibtisch, Dokumente, Downloads oder externen Laufwerken? Wenn nicht, legt der Player
  das aktuelle Video in einen Ort, den der Schoner lesen darf.
