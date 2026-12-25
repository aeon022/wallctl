# wallctl

Videos aus Ordnern als Hintergrundbild und Bildschirmschoner (macOS, Terminal).

    make install      # Programm, Player (startet beim Login) und Schoner
    wallctl           # auswählen
    make uninstall

Den Schoner einmal wählen: Systemeinstellungen → Hintergrundbild → Bildschirmschoner → Wallctl.

| Taste | |
|---|---|
| `a` | Ordner hinzufügen (Enter öffnet, Leertaste nimmt den Ordner) |
| `x` | Ordner aus der Liste nehmen |
| `Tab` | zwischen Hintergrund und Schoner wechseln |
| `Enter` | Video setzen |
| `r` / `o` | Zufall pro Tag / aus |

Formate: mp4, mov, m4v. Das gewählte Video liegt als Kopie in `~/.config/wallctl/current`,
läuft also auch, wenn iCloud oder Dropbox offline sind. Beim ersten Zugriff auf Cloud-Ordner
fragt macOS nach Erlaubnis.

Der Player setzt außerdem ein Standbild des Videos als macOS-Hintergrund; `o` bringt das vorherige Bild zurück.
