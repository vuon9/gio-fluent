# <img src="images/rime.svg" width="36" height="36" alt="" align="top"> rime

Frosted glass controls for desktop apps written in Go with [Gio](https://gioui.org). They come in dark and light, and each app brings its own accent color.

*Rime* is the frost that forms from freezing fog.

> [!NOTE]
> rime is tested on macOS only, and its gallery in a desktop browser. It has not been tried on Windows or Linux yet.

![An agent chat in dark glass: a list of sessions beside a conversation with steps, a block of code, a question with two buttons, and the box to write in.](images/agent-dark.png)

![A table of runs in light glass, with a search field, a filter, sortable columns and a status on each row.](images/table-light.png)

**[Try the gallery in your browser](https://rimeui.dev/gallery/)**, or run it as an app:

```bash
git clone https://github.com/vuon9/rime
cd rime
go run ./cmd/gallery
```

To see how many frames a second your computer draws, run `go run ./cmd/gallery -speed` and keep its window in view. `-width` and `-height` set the window size.

## What is in it

- **Controls:** buttons, text fields, checkboxes, radio buttons, switches, sliders, steppers, segmented switches, menus, and tabs.
- **Panes and lists:** glass panes, title bars, side column rows, list rows with an icon and a status, cards, settings groups with rows that open, and tables of many thousand rows to sort and pick.
- **Feedback:** alerts, notifications, dialogs with one to three buttons or anything else in them, badges, meters, and spinners.
- **Chat:** messages, steps, and the box to write in.
- **Code:** a block or a whole file to read, in colors, with line numbers, and text to select and copy.
- **Command palette:** find a command by typing a part of its name.
- **Icons:** a set from Microsoft's Fluent System Icons.

The gallery's code shows how to put them together: [an agent chat](cmd/gallery/agent.go), [a form](cmd/gallery/form.go), [a table](cmd/gallery/table.go), [a code view](cmd/gallery/code.go), [a command palette](cmd/gallery/palette.go), and [settings](cmd/gallery/settings.go).

## Use it

**[The docs](https://rimeui.dev/docs/)** say how to add rime to an app and show a first window. They have a picture and the code of [each component](https://rimeui.dev/docs/components/), and [examples](https://rimeui.dev/docs/examples/) of whole pages.

## What to know before you use it

- **It is new.** Names and sizes still change, and there are no releases yet.
- **Screen readers do not work with it on a desktop.** The controls have labels, but Gio does not pass them on there.
- **It carries a changed Gio.** The [`gio`](gio) folder is Gio v0.10.3 with changes, such as the blur and text in the weight you ask for. Changes that help every Gio app are sent to Gio, starting with [variable fonts](https://github.com/gioui/gio/pull/208). [All the changes](gio/CHANGES.md) are listed.

## Contributing

Bugs and ideas are welcome as [issues](https://github.com/vuon9/rime/issues). Pull requests are closed for now: [why, and what helps the most](https://rimeui.dev/docs/#contribute).

## License

[MIT](LICENSE). Three parts keep their own: Gio in [`gio`](gio/LICENSE), Microsoft's icons in [`icons.txt`](icons.txt), and the Inter font in the gallery's [web page](cmd/gallery/web/fonts/OFL.txt).
