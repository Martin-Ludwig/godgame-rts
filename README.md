# Godgame

Du bist ein Gott, der nur Anfänge erschaffen kann, und dein Volk muss daraus selbst etwas machen.

Eine kleine Insel, sechs Bewohner und deine zwei Hände. Die linke wirkt Kräfte (Wasser, Erde,
Feuer, Luft), die rechte legt Stoffe (Samen, Boden, Stein, Erz). Die Bewohner suchen selbst
Wasser und Nahrung. Befehle gibt es nicht: Sie kommen, um deine Taten anzusehen, und fliehen
vor Feuer. Was dunkel ist, siehst nur du.

Nach vier Minuten greifen die Maschinenmenschen zum ersten Mal an, danach alle vier Minuten mit einer
mehr. Du siehst es eine Minute vorher. Matsch bremst die Maschinen und lässt sie rosten, Mauern
halten sie auf, Erz lockt sie an, und wer genug geladen hat, zieht ab.

Legst du Stein oder Erz höchstens drei Felder vom Lager ab, formt dein Volk daraus einen Golem.
Das kostet drei Früchte aus dem Vorrat, und je drei Erwachsene halten einen Golem wach.

Die Welt ist neunmal so groß wie der Bildschirm und liegt im Nebel. Er lichtet sich, wo dein Volk
hinkommt, und nur dort kannst du wirken. Jede Hütte und jeder erfüllte Wunsch macht dein Volk mutiger,
und ein Zeichen am Rand des Nebels lockt es dorthin. Draußen warten Ruinen, Quellen, Verirrte, Wölfe,
Orks und die Festung der Maschinen. Golems aus Erz greifen entdeckte Lager von selbst an.

Eine neue Welt beginnt auf Wunsch mit einer Einführung: acht kurze Aufgaben, bis dahin greift niemand
an. Das Handbuch (das Buch unten in der Mitte, auch im Haupt- und Pausenmenü) zeigt in einer Übersicht
alle Kombos aus Kräften und Stoffen, jede mit einer eigenen Seite zum Durchblättern.

Jede Kraft trifft auch Feinde: Feuer verbrennt sie, Erde lässt sie wanken, Wasser schadet ein wenig, und
ein Windstoß wirft sie fort, treibt Flammen an und bläst Nebel weg. Der Wind weht immer vom Lager weg,
durch das gewählte Feld. Danach sammelt sich die Kraft zwei bis drei Sekunden.

Goldene Ringe zeigen, worum jemand bittet: Regen, einen Samen, Stein für eine Hütte oder Erz für
einen Golem. Erfüllte Wünsche lassen das Dorf wachsen, und zum Dank baut es dir eine Statue. Wolken
ziehen mit dem Wind. Lenkst du ein Gewitter über Maschinen, treffen die Blitze sie.

Du gewinnst im Krieg, wenn die Festung fällt oder 20 Maschinen zerstört sind, oder im Frieden, wenn 12 Maschinen nur mit Erz abziehen.
Verloren ist die Insel, wenn das Lager fällt oder niemand mehr lebt.

## Starten und bauen

| Ziel | Befehl | Ergebnis |
|---|---|---|
| Desktop | `go run .` | Fenster |
| Aussehen des RG 35 am Rechner | `go run -tags rg35 .` | Fenster mit Tastensymbolen |
| Web | `web/build.sh`, dann `python3 -m http.server -d dist/web` | `dist/web` |
| Anbernic RG 35 | `devices/rg35/build.sh` | `dist/rg35` |
| Tests der Spiellogik | `CGO_ENABLED=0 go test ./core` | ohne Fenster |

Unter Linux braucht der Desktop-Bau einen C-Compiler und die Entwicklerpakete von X11,
Wayland, OpenGL, libdrm und gbm. Der Bau für den RG 35 braucht Podman oder Docker und auf
einem PC die Emulation für arm64 (Arch: `qemu-user-static` und `qemu-user-static-binfmt`).

## Auf dem RG 35 installieren

Den Inhalt von `dist/rg35` (die Datei `Godgame.sh` und den Ordner `godgame`) nach
`/roms/ports` auf der SD-Karte kopieren und das Spiel im Menü "Ports" starten. Startet es
nicht, steht der Grund in `/roms/ports/godgame/log.txt`. Der Spielstand liegt in
`$HOME/.config/godgame`, also außerhalb des Ordners: Neue Versionen einfach darüber kopieren.

## Steuerung

| Aktion | RG 35 | Tastatur | Touch |
|---|---|---|---|
| Hand bewegen | Steuerkreuz, linker Stick | Pfeile, WASD | Karte antippen |
| Kraft wirken | L1 | Q | Feld "Kraft" |
| Stoff legen | R1 | E | Feld "Stoff" |
| Andere Kraft, anderer Stoff | L2, R2 | 1, 2 | Felder außen |
| Handbuch | Pausenmenü | H | Buch unten in der Mitte |
| Zu Wunsch, Feind oder Lager springen | X | Tab | Zeichen am Rand |
| Weltkarte | Y | M | im Pausenmenü |
| Bestätigen, letzte Hand noch einmal | A | Enter | |
| Zurück | B | Esc | |
| Pause | Start | P | Symbol oben rechts |
| Tempo 1x, 2x, 4x | Select | T | im Pausenmenü |

## Veröffentlichen

Entwickelt wird auf `dev`. Für eine Version `core/VERSION` erhöhen und `dev` nach `main`
mergen. Die Action testet, baut, veröffentlicht auf GitHub Pages und setzt danach den Tag
`vX.Y.Z`. Einmalig nötig: Settings > Pages > Source "GitHub Actions" und
unter Settings > Environments > `github-pages` eine Regel, die `main` erlaubt.
