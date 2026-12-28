# <img src="images/rime.svg" width="36" height="36" alt="" align="top"> rime

Frosted glass controls for desktop apps written in Go with [Gio](https://gioui.org). They come in dark and light, and each app brings its own accent color.

*Rime* is the frost that forms from freezing fog.

> [!NOTE]
> rime is tested on macOS only, and its gallery in a desktop browser. It has not been tried on Windows or Linux yet.

![An agent chat in dark glass: a list of sessions beside a conversation with steps, a block of code, a question with two buttons, and the box to write in.](images/agent-dark.png)

![A table of runs in light glass, with a search field, a filter, sortable columns and a status on each row.](images/table-light.png)

**[Try the gallery in your browser](https://rimeui.dev/)**, or run it as an app:

```bash
git clone https://github.com/vuon9/rime
cd rime
go run ./cmd/gallery
```

To see how many frames a second your computer draws, run `go run ./cmd/gallery -speed` and keep its window in view. `-width` and `-height` set the window size.

## What is in it

- **Controls:** buttons, text fields, checkboxes, radio buttons, switches, sliders, steppers, segmented switches, menus, and tabs.
- **Panes and lists:** glass panes, title bars, side column rows, list rows with an icon and a status, cards, settings groups with rows that open, and tables.
- **Feedback:** alerts, notifications, dialogs with one to three buttons or anything else in them, badges, meters, and spinners.
- **Chat:** messages, steps, code blocks, and the box to write in.
- **Command palette:** find a command by typing a part of its name.
- **Icons:** a set from Microsoft's Fluent System Icons.

The gallery's code shows how to put them together: [an agent chat](cmd/gallery/agent.go), [a form](cmd/gallery/form.go), [a table](cmd/gallery/table.go), [a command palette](cmd/gallery/palette.go), and [settings](cmd/gallery/settings.go).

## Add it to an app

You need Go 1.26 or later, and what [Gio needs on your system](https://gioui.org/doc/install).

1. Point your module at rime's copy of Gio. The official Gio cannot blur what is behind a pane, so rime does not build with it.

   ```bash
   go mod edit -replace gioui.org=github.com/vuon9/rime/gio@main
   ```

2. Add rime.

   ```bash
   go get github.com/vuon9/rime@main
   go mod tidy
   ```

`go mod tidy` replaces `main` with a fixed version. Your app stays on that version until you run both steps again.

## A first window

```go
package main

import (
	"image/color"
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"github.com/vuon9/rime"
)

func main() {
	go func() {
		if err := run(new(app.Window)); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	blue := color.NRGBA{R: 0x3a, G: 0x63, B: 0xd8, A: 0xff}
	th := rime.New(true, rime.NewShaper(), rime.NewAccent(blue, true))
	th.SetRoom(rime.RoomSky)

	var ops op.Ops
	var save widget.Clickable
	name := rime.Field{Label: "Name", Hint: "webshop"}
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if save.Clicked(gtx) {
				log.Println("saved", name.Text())
			}
			th.Begin(gtx)
			th.Backdrop(gtx, false)
			layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &name) }),
							layout.Rigid(layout.Spacer{Height: 16}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.Button(gtx, &save, rime.Primary, "", "Save")
							}))
					})
				})
			})
			th.End(gtx)
			e.Frame(&ops)
		}
	}
}
```

## What to know before you use it

- **It is new.** Names and sizes still change, and there are no releases yet.
- **Screen readers do not work with it on a desktop.** The controls have labels, but Gio does not pass them on there.
- **It carries a changed Gio.** The [`gio`](gio) folder is Gio v0.10.3 with changes, such as the blur and text in the weight you ask for. Changes that help every Gio app are sent to Gio, starting with [variable fonts](https://github.com/gioui/gio/pull/208). [All the changes](gio/CHANGES.md) are listed.

## License

[MIT](LICENSE). Three parts keep their own: Gio in [`gio`](gio/LICENSE), Microsoft's icons in [`icons.txt`](icons.txt), and the Inter font in the gallery's [web page](cmd/gallery/web/fonts/OFL.txt).
