// Command first is the first window of the docs.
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
