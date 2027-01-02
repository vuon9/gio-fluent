<div align="center">

<img src="images/rime.svg" width="72" height="72" alt="">

# rime

**Frosted glass for Go desktop apps.**

**[Get started](https://rimeui.dev/docs/)** · **[Try it in your browser](https://rimeui.dev/#gallery)** · **[Components](https://rimeui.dev/docs/components/)** · **[Examples](https://rimeui.dev/docs/examples/)**

<a href="https://www.youtube.com/watch?v=srIl6v8Ubss"><img src="images/video.webp" alt="Play the video, 48 seconds, with music"></a>

</div>

rime is a set of UI components for desktop apps written in Go with [Gio](https://gioui.org): buttons, forms, menus, tables, charts, dialogs, a chat, a code view, and more, in dark and light. The GPU draws it, and it stays fast with 500,000 rows in a table.

> [!NOTE]
> rime is new, and tested on macOS only. Its gallery also runs in a desktop browser. It has not been tried on Windows or Linux yet.

## What you can build

All of these are pages of [the gallery](https://rimeui.dev/#gallery). Click a picture to see its code.

<table>
<tr valign="top">
<td width="50%"><a href="cmd/gallery/agent.go"><picture><source media="(prefers-color-scheme: light)" srcset="site/pictures/page-agent-chat-light.webp"><img src="site/pictures/page-agent-chat-dark.webp" alt="A chat with steps, code, and a question that waits for an answer"></picture></a><br><b>Agent chat</b><br>Sessions beside a conversation, and a question before a command runs.</td>
<td width="50%"><a href="cmd/gallery/table.go"><picture><source media="(prefers-color-scheme: light)" srcset="site/pictures/page-table-light.webp"><img src="site/pictures/page-table-dark.webp" alt="A table of 500,000 rows with search, a filter, and a box to pick each row"></picture></a><br><b>Table</b><br>500,000 rows to search, filter, sort, and pick.</td>
</tr>
<tr valign="top">
<td><a href="cmd/gallery/code.go"><picture><source media="(prefers-color-scheme: light)" srcset="site/pictures/page-code-light.webp"><img src="site/pictures/page-code-dark.webp" alt="A file to read, in colors, with line numbers"></picture></a><br><b>Code viewer</b><br>A file in colors, to select and copy.</td>
<td><a href="cmd/gallery/form.go"><picture><source media="(prefers-color-scheme: light)" srcset="site/pictures/page-form-light.webp"><img src="site/pictures/page-form-dark.webp" alt="A form with fields, choices, and a menu"></picture></a><br><b>Form</b><br>Fields that say what is wrong with them.</td>
</tr>
<tr valign="top">
<td><a href="cmd/gallery/settings.go"><picture><source media="(prefers-color-scheme: light)" srcset="site/pictures/page-settings-light.webp"><img src="site/pictures/page-settings-dark.webp" alt="Settings in groups, with switches, menus, and the status of each connection"></picture></a><br><b>Settings</b><br>Groups of rows, with connections that open.</td>
<td><a href="cmd/gallery/palette.go"><picture><source media="(prefers-color-scheme: light)" srcset="site/pictures/page-command-palette-light.webp"><img src="site/pictures/page-command-palette-dark.webp" alt="A palette that finds a command by a part of its name"></picture></a><br><b>Command palette</b><br>Every command of an app, one shortcut away.</td>
</tr>
</table>

## Add it to your app

You need Go 1.26 or later, and what [Gio needs on your system](https://gioui.org/doc/install).

```bash
go mod init myapp   # only in a new, empty folder
go mod edit -replace gioui.org=github.com/vuon9/rime/gio@latest
go get github.com/vuon9/rime@latest
```

The `replace` points your app at rime's copy of Gio. The official Gio cannot blur what is behind a pane, so rime does not build with it.

Next, save [a first window](https://rimeui.dev/docs/#first) as `main.go`, and only then tidy and run. Before any code uses rime, `go mod tidy` takes it out of `go.mod` again.

```bash
go mod tidy
go run .
```

Or [give the work to your coding agent](https://rimeui.dev/docs/#agent) with a prompt that is ready to copy.

## What is in it

[The components page](https://rimeui.dev/docs/components/) has a picture and the code of each one.

- **Controls:** buttons, text fields, also for a password or with suggestions, a combobox for one or several picks, boxes for a sign-in code, forms that check their fields and any other control in them, and that can be read-only, number fields, checkboxes, also one over a group of others, radio buttons, switches, toggles, sliders for a value or a range, steppers, pickers for a date, a range of dates, a time and a color, segmented switches, menus, a menu bar for File and Edit, popovers with anything in them, toolbars, also with a search icon that opens into a field or as a navigation menu, and tabs.
- **Panes and lists:** glass panes, title bars, a side column that drags wider, closes with a button, and folds away in a narrow window, its rows, trees that open, lists to pick one or several from, list rows with an icon and a status, lists that scroll with a bar to drag, areas that scroll both ways with soft ends, cards, settings groups with rows that open, and tables of many thousand rows to sort and pick, with columns as wide as their text or to drag wider.
- **Sizes:** roomy, compact, or dense, for every part at once, and the gap between the panes on its own.
- **Color schemes:** 18 that color a whole app, in dark and light: moods, places, famous themes such as Nord and Dracula, and pop culture. Or make your own.
- **Code colors:** 20 for the code an app shows, from the most installed open source themes of VS Code, such as GitHub, Dracula and Catppuccin. They go with any color scheme, and an app can set its own. [LICENSE-code-themes](LICENSE-code-themes) has their licenses.
- **Charts:** bars and lines, with the values under the pointer. They can move when a filter changes them.
- **Feedback:** alerts, notifications that can follow a task from start to end, a note beside a button, dialogs with one to three buttons or anything else in them, such as a form that has to be right, drawers that slide in from a side, badges, also in a color for each kind of thing, avatars, progress bars, also for work with no known end, meters, rings, also around a text, and spinners.
- **Chat:** messages, steps, and the box to write in.
- **Text:** what people read can be selected with the mouse and copied, such as a reply or the text of a dialog. Parts of it can be bold, italic, code, crossed out, underlined or in another color. Cmd-F, or Ctrl-F, finds in it and in code, also in the rows of a long list that are not in view.
- **Code:** a block or a whole file to read, in colors, with line numbers, blocks that close, and text to select and copy.
- **Command palette:** find a command by typing a part of its name.
- **Spotlight:** a search bar that grows to what it finds. On macOS the package `spotlight` opens it in a window of its own, over any app.
- **Icons:** a set from Microsoft's Fluent System Icons.

## Run the gallery as an app

```bash
git clone https://github.com/vuon9/rime
cd rime
go run ./cmd/gallery
```

On macOS, `go run ./cmd/spotlight` shows the Spotlight. Cmd-Shift-J opens and closes it over any app.

To see how many frames a second your computer draws, add `-speed` and keep its window in view. `-width` and `-height` set the window size.

## How fast it is

A screen of 60 frames a second leaves 16 ms for a frame, and one of 200 leaves 5 ms. This is what the CPU needs to lay out one frame of an example in [the docs](https://rimeui.dev/docs/components/), and of parts that hold or search a lot. The drawing of the GPU comes on top.

| | A frame | The first one, with all its text new |
|---|---|---|
| Buttons <!-- Frame/buttons --> | 0.02 ms | 0.4 ms |
| Text fields <!-- Frame/fields --> | 0.07 ms | 1.2 ms |
| Select, open <!-- Frame/select --> | 0.06 ms | 1.9 ms |
| Date picker, open <!-- Frame/dates --> | 0.1 ms | 2.9 ms |
| Command palette <!-- Frame/palette --> | 0.03 ms | 1.1 ms |
| Dialog <!-- Frame/dialog --> | 0.02 ms | 0.7 ms |
| Table <!-- Frame/table --> | 0.03 ms | 1.2 ms |
| Line chart <!-- Frame/lines --> | 0.03 ms | 2.0 ms |
| Table with 50,000 rows <!-- Table --> | 0.06 ms | |
| Tree with 10,000 rows <!-- Tree --> | 0.2 ms | |
| Code with 20,000 lines <!-- CodeView --> | 0.01 ms | |
| Fuzzy search in 5,000 items, for each letter typed <!-- Fuzzy --> | 1.1 ms | |

Measured for v0.5.1 and the changes after it on Apple M4. `./bench.sh` measures all 61 examples on yours.

## What to know before you use it

- **It is new.** Names and sizes still change from one [release](https://github.com/vuon9/rime/releases) to the next.
- **Screen readers do not work with it on a desktop.** The controls have labels, but Gio does not pass them on there.
- **It carries a changed Gio.** The [`gio`](gio) folder is Gio v0.10.3 with changes, such as the blur and text in the weight you ask for. Changes that help every Gio app are sent to Gio, starting with [variable fonts](https://github.com/gioui/gio/pull/208). [All the changes](gio/CHANGES.md) are listed.

## Contributing

Bugs and ideas are welcome as [issues](https://github.com/vuon9/rime/issues). Pull requests are closed for now: [why, and what helps the most](https://rimeui.dev/docs/#contribute).

*Rime* is the frost that forms from freezing fog. If you like it, a star helps others find it.

## License

[MIT](LICENSE). Four parts keep their own: Gio in [`gio`](gio/LICENSE), go-text in [`gio/gotext`](gio/gotext/LICENSE), Microsoft's icons in [`icons.txt`](icons.txt), and the Inter font in the gallery's [web page](cmd/gallery/web/fonts/OFL.txt).
