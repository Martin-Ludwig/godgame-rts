# Godgame

A god game in real time in Go and raylib-go. The player creates only beginnings (seeds, raw
matter, weather) and never gives orders. Martin directs the design, Claude writes the code.
Talk to him in German, explain concepts, he likes to learn. The game speaks German.

## Targets

| Target | Build | Input |
|---|---|---|
| Anbernic RG 35 (RK3326, 640x480, OpenGL ES 2.0, glibc 2.36, not the RG35XX) | `devices/rg35/build.sh` | buttons |
| Browser and phone (PWA, must work offline) | `web/build.sh` | touch, keyboard |
| Desktop (development) | `go run .` | keyboard, gamepad, mouse |

## Rules

- `core/` holds state, rules and the layout of the buttons. It never imports raylib or `syscall/js`; a test checks that. The root package is the thin layer that draws and reads devices.
- Names, texts and tuning numbers live in `core/content.go`.
- What differs between platforms lies in files by build tag: `input_*`, `store_*`, `update_*`, `pictures_*`, `keys_*`.
- The world is deterministic: chance comes from `World.chance`, never from a random source, so a saved world goes on as it would have.
- The people (`core/people.go`) decide by themselves and only know what they have seen (`Village.Mind`). Never add an order: the god changes the world, and `World.sign` tells who sees a deed. After a change to needs or growth run `go test ./core -run HelpMatters -balance -v`: alone the village shrinks slowly, with a helping god it grows.
- The machine people (`core/raid.go`) come by ship. After a change to fights run `go test ./core -run Raids -v`: it compares ways to help with doing nothing, and with four machines every one of them has to be worth it.
- A story ends (`World.judge`): war (20 machines destroyed), peace (12 machines left with nothing but ore) or lost (nobody lives, or the camp is torn down). `go test ./core -run Stories -balance -v` plays all three: doing nothing has to lose.
- The world is 60x36 tiles, the screen shows 20x12 of it (`core/view.go`). It lies in mist (`Village.Sees`) until the people have been near, and the god acts only where the mist is gone. They go farther with every hut and every granted wish (`World.curiosity`), and a deed at the edge of the mist draws them there.
- Enemies live on the map in a `Lair` (`core/lair.go`): wolves, orcs of the elves, and the fortress from which the machines march. Only an island that nobody can walk to gets ships. Golems of ore attack known lairs by themselves (`World.campaign`). `World.connect` makes sure that everything can be reached. `go test ./core -run Explore -balance -v` says how fast the world opens.
- Nothing may search the whole map for every person in every tick: `go test ./core -run XX -bench Step` has to stay below 0.2 ms.
- Somebody always wants something (`core/wish.go`): a `Wish` has a place, and `World.grant` checks after every deed whether it was the right one. Nobody is punished for a wish that is not granted. Granted ones bring huts (children come sooner) and a statue (braver blows).
- The sky acts by itself (`core/sky.go`): clouds go where the wind blows, lightning sets trees on fire and hits machines. `go test ./core -run Happens -v` counts how much happens in the first minutes.
- Every deed has to be felt: `effects.go` shows each force and matter, `World.mark` puts words and numbers above a place, `buzz` lets a phone tremble. The forces hit enemies (`World.smite`) and then rest (`Play.Rest`, `rest` in `core/content.go`). The wind blows from the camp through the chosen tile (`World.Gust`), the cursor shows where to before. A new force or matter needs all of that.
- The guide (`core/content_guide.go`) is a book with every combination, and `core/guide_test.go` plays each one. Whoever adds or changes a rule adds or changes its page and its proof. The lessons (`core/lesson.go`) teach the first steps, until their end nobody attacks.
- The people shape golems (`core/golem.go`) only out of matter that the god puts beside the camp, so none may lie there from the start.
- Everything can be played with buttons alone, on the web also by touch. A confirms, B goes back, Start pauses. Touch targets are at least 72 px high, letters at least 20 px.
- Pictures of buttons (`padKey`) appear only with the tag `rg35`.
- 60 pictures a second. New effects ask `view.pace.Less` whether they may run.
- Only OpenGL ES 2.0: no shaders for desktop GL, pictures in few textures.
- Nobody should see the tiles. `terrain.go` paints the land pixel by pixel out of the heights of the tiles, only where something changed; what stands on it is a `sprite` in `draw.go`, sorted by its feet. The middle of a tile must still look like what it is (`terrain_test.go`).
- Pictures are painted by `art/tiles.py` (cells in the order of `pictures.go`) and `art/keys.py`. Never edit PNG files by hand. In the browser they arrive after the start, so everything needs a plain color until then.
- A saved game is never lost: whoever changes its shape so that old versions cannot read it raises `saveFormat` and teaches `decode` the old one. The key `godgame.save` and the cache name `godgame-files` stay: other games share the same web address.
- The update button is the only thing that takes over a new version (`web/sw.js`, `web/index.html`, `core/game.go`).
- Before calling something done: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go build .` and `web/build.sh` pass.

## Versions

- The version stands only in `core/VERSION` (SemVer).
- Work on `dev`. A release raises the version and merges `dev` into `main`: the push publishes GitHub Pages and tags `vX.Y.Z`.
