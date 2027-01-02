# AGENTS.md

rime is a set of frosted glass controls for desktop apps written in Go with Gio. Several apps are built on it, so a change here changes all of them.

[README.md](README.md) says what rime has and how an app adds it. [gio/CHANGES.md](gio/CHANGES.md) lists what we changed in Gio.

## Build and check

Run these before you finish:

```bash
gofmt -l *.go cmd site internal spotlight                 # must print nothing
go vet . ./cmd/... ./site/... ./internal/... ./spotlight
go test . ./cmd/... ./site/... ./internal/...
GOOS=js GOARCH=wasm go vet ./cmd/gallery        # the web page
(cd gio && go test ./text ./gotext/font ./app ./gpu/headless ./widget/material)   # after a change in gio/
(cd gio && WINDOW=1 go test -run TestFastKeys ./app)                # after a change to keys, on a Mac: it opens a window
(cd gio && WINDOW=1 go test -run TestGlass ./app)                   # after a change to how Gio draws a Mac window: it opens one
```

Then look at it. Tests check behavior, not looks:

```bash
go run ./cmd/gallery                                   # the gallery
mkdir -p /tmp/shots && SHOTS=/tmp/shots go test -run TestShots ./cmd/gallery   # every page, dark and light, as pictures
site/build.sh /tmp/site                                # all of rimeui.dev, to serve from that folder
```

Pull requests have no CI. A release publishes `site/` and the gallery to https://rimeui.dev/, and a push to `main` does not.

## Where things are

- **`theme.go`**: colors, fonts, and the accent. Start here.
- **`scheme.go`**: the color schemes, which set all of these at once.
- **`codetheme.go`**: the colors of code, apart from the schemes. A theme that is added needs its notice in `LICENSE-code-themes`, and a license that lets a closed app ship it.
- **`size.go`**: every size: heights, the room in and between parts, the gap between panes, text sizes, and radii, for each of the sizes an app can pick.
- **`corners.go`, `shape.go`, `glass.go`**: the choice of corners, the smooth corner curve, the panes, the blur, and the shadows.
- **`controls.go`, `choice.go`, `field.go`, `autocomplete.go`, `combobox.go`, `codefield.go`, `listbox.go`, `form.go`, `readonly.go`, `number.go`, `menu.go`, `submenu.go`, `menubar.go`, `slider.go`, `toolbar.go`, `search.go`**: what you press and type in. `press.go` gives each of them its label and focus ring.
- **`calendar.go`, `clock.go`**: picking dates and times. **`color.go`, `colorspace.go`**: picking a color, and colors as numbers. **`popover.go`, `glide.go`**: the card a button opens, for anything in it.
- **`pane.go`, `tablook.go`, `group.go`, `item.go`, `table.go`**: title bars, tabs, settings groups and their rows, and tables.
- **`tree.go`**: rows in rows that open, such as files in folders.
- **`sidecolumn.go`**: the column at the left of a window and the page beside it.
- **`chart.go`**: bars and lines.
- **`progress.go`**: how far some work is. **`avatar.go`**: people, in small round pictures.
- **`dialog.go`, `drawer.go`, `alert.go`, `toast.go`, `note.go`, `palette.go`, `layer.go`**: what lies over the window. **`lookup.go`, `match.go`**: the search of the palette and the Spotlight, with the lists inside an item.
- **`spotlight.go`**: the search bar that grows to what it finds. **`spotlight`**: its window on macOS, which opens over other apps. **`cmd/spotlight`**: both of them in an app.
- **`chat.go`**: the parts of a chat. **`code.go`, `codefold.go`**: code to read, which draws its own text, and the blocks in it that close. **`selectable.go`**: other text that the mouse can select. **`find.go`**: finding in it with Cmd-F.
- **`icons.txt`, `icons.go`**: the icons, one to a line. Add one from Fluent System Icons, 20 px regular.
- **`scroll.go`**: the bar of a long list, which drags. **`scrollarea.go`**: a part of something larger, which scrolls both ways.
- **`ease.go`**: how things glide and fade.
- **`cmd/gallery`**: every part on its own, and the examples made of them.
- **`site`**: rimeui.dev, with an intro, the docs, and the gallery on the home page, one click away.
- **`internal/gocode`**: colors for Go code, for the gallery only.
- **`gio`**: our copy of Gio, a module of its own.

## How it looks

- **Dark and light are equal.** Check both for every change.
- **Glass is neutral.** The app's accent is only for the main button, what is on, and small touches. Only a `Scheme` that an app picks gives the glass a hue, and `TestSchemesAreReadable` checks all text on it.
- **Two corner rules.** What is small and pressed is a pill. Rows and surfaces are soft, and what sits in a surface takes its radius less the gap between them. Use `RadiusC`, `RadiusM`, `RadiusL`, and `RadiusX`, never a number.
- **Every size has a name in `size.go`.** Heights are `ControlHeight`, `RowHeight`, and such. The room in and between parts is one of the steps from `SpaceXXS` to `SpaceXL`. What belongs to one drawing, such as the knob of a switch, has a name there too. `TestSizesHaveNames` fails for a number anywhere else.
- **Check a change in every size.** It is roomy at first, and an app can pick compact or dense, where the panes touch and are square. `SIZE=dense` before the command for the pictures draws them in that size.
- **Nothing moves when its state changes.** Picked, hovered, and focused change color, not text weight or size.
- **Colors come from the theme.** Use `tint` for a new see-through shade: Gio blends in linear light, so a CSS alpha comes out wrong.
- **It behaves like macOS** where platforms differ.

## Add or change a part

- **It is for more than one app.** An app takes rime as it is, and proposes what it lacks: the screen, the use, and what is missing. A new combination of parts goes in the gallery's examples before it becomes a part.
- **Look for it first.** Many needs are an option on a part there is.
- **The app keeps the state.** A part is a struct the app holds and a method on `Theme` that lays it out, as `Dialog` and `th.Dialog`.
- **Anything you press goes through `th.press`**, for its name to a screen reader and its focus ring. It works with the keyboard.
- **Put it in the gallery**, in all its states, and in the README's list when it is new.
- **Its comment is its docs.** The components page of the docs takes its words from the comments in the code: on a part, on each of its options, and on its methods. Say what the part is for, and say behind each field what it does, so it reads well there. What no example shows is listed at the end by itself. For a part that needs a picture and code, add an example in `site/examples_more.go`, and put it in one of the `groups` in `site/examples.go`. If people know it by another name, add that to `finds` there.
- **Two pages of the docs are written by hand.** `site/docs_look.html` is about colors, sizes and motion. `site/docs_window.html` is about how a window goes together, and its code is `site/window`, which you can run. Change them with what they are about.
- **Run `site/pictures.sh` when the look changes.** It draws every picture of the site again.
- **A renamed or removed name breaks the apps.** Say so in the commit, with what to use instead.
- **No app's names here.** Examples use made-up data.

## Change Gio

Change `gio/` only when rime cannot do it from outside. Keep the change small, add a test, and add it to [gio/CHANGES.md](gio/CHANGES.md) in the same commit. An app takes `gio/` with a `replace` line, so rime and `gio/` have to work at the same commit.

## Code

- The simplest thing that works. No code for a case that cannot happen, and no new dependency without a strong reason.
- A comment says why, or what a part is for. It does not repeat the code.
- Tests press and type as a person would, through the labels on the screen (`click`, `typed`, and `find` in `cmd/gallery/main_test.go`). Cases of one shape go in one table.
- For a bug, write the test first and see it fail.
- No em dashes, in code, docs, or commits.

## Git

- Commit, push, and open or merge a pull request only when asked. Commits are signed.
- Every change goes to `main` through a pull request, and every pull request has an artifact (see below).
- Do not commit plans, reports, or mockups. `design/` stays local.
- No line in a commit or pull request says that a tool wrote it.

## Release

rime and `gio/` are two modules, so a version is two tags on one commit: `v0.3.0` and `gio/v0.3.0`. The Release workflow makes both, and the release on GitHub with the notes of the version. Then it publishes rimeui.dev. A version is permanent, so run it only when asked:

```bash
gh workflow run release.yml -f version=v0.3.0
```

Without a version, it makes no release and only publishes rimeui.dev from `main`. Run that only when asked too:

```bash
gh workflow run release.yml
```

Before each version, test all of it, and fix what turns up first:

```bash
./check.sh /tmp/shots
```

- **It runs every test in every size**, lays out the parts that hold a lot with 10,000 items, uses every page of the gallery at random, and draws every page. It takes about two minutes and opens no window. The Release workflow runs it too, without the pictures, and makes no tag when it fails.
- **Look at the pictures**, in all sizes and in the narrow window, for text that is cut off, parts that cover each other, and what is hard to read.
- **Compare the times it prints with those of the last version**, in a `git worktree` of its tag. It fails only when a frame takes longer than 16 ms, or 33 ms on GitHub, which has slower Macs.
- **Compare every part with the last version too**: `./bench.sh v0.5.1`. It measures a frame of each example of the docs on both, in turns, and lists only what differs. Without a version it lists all of them as they are now. It takes a few minutes, and is the CPU's part only: `go run ./cmd/gallery -speed` has the frames a second of a window.
- **Put the times of the version in the README**: `./bench.sh readme v0.3.0` fills its table, and says under it which version and computer that was. Merge that before the release: the workflow stops when the README has no times for its version. Measure on the same Mac as the last time, with little else open. GitHub's Macs are too slow to compare with.
- **A new part that can hold a lot** gets a row in `TestManyItems`.

Each version has its own notes, which are its part of https://rimeui.dev/changelog/ and of the release on GitHub. The workflow stops without them, so write and merge them first:

```bash
site/notes.sh v0.3.0
```

- **It makes `site/changelog/v0.3.0.html`**, with a title and a few headings to fill in. Leave out what the version does not have. A few lines are enough.
- **It lists every change since the last version in `site/changelog/v0.3.0.txt`.** Run it again before the release, and it adds the new ones.
- **Change `draft` in the first line to the date of the release**, such as `2027-01-15`, just before it.
- **A large version gets one picture or one video at the top, and the rest is short lists**, as in `v0.4.0.html` and `v0.3.0.html`. `{{picture "hoi-an" "What it shows"}}` takes `hoi-an-dark.webp` and `hoi-an-light.webp` from `site/pictures/v0.4.0/`. They stay as rime looked in that version. Keep them small, because an app downloads them with rime.
- **What moves goes in a video on YouTube**, never in a file here. `{{video "srIl6v8Ubss" "Play the video, 48 seconds, with music"}}` takes its id, and shows `site/pictures/v0.3.0/video.webp` until it is played. The home page has the newest one, in `site/intro.html`.
- **Leave the dark pictures of a version that is out.** Its release on GitHub shows them from rimeui.dev.

Do not ask Go for a version before its tags are there, such as with `go get`. Go's proxy then keeps "not found" for up to 30 minutes, and the release waits for that.

If it fails on the way, run its failed jobs again, not a new run: the tags that are there stay.

## The artifact of a pull request

A [pull request artifact](https://docs.github.com/en/pull-requests/reference/pull-request-artifacts) is a report in the **Artifacts** tab of the pull request. Ours is named `What changed`, and says:

- what an app gets, or has to change, in a few lines
- how it looks before and after, in dark and light, when something looks different (`TestShots` draws the pages)
- what was checked, and what was not

Write the report outside the repository, and publish it from its folder:

```bash
gh extension install github/gh-pr-artifact      # once
gh pr-artifact publish <pull request> --name "What changed" --body-file report.md --attach after-dark.png
```

Give each picture in the report its own `--attach`. After another push, publish under the same name again: it replaces the report, and ties it to the new commit.
