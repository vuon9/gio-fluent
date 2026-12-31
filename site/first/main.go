// Command first is the first window of the docs.
package main

import (
	"image/color"
	"log"
	"os"
	"os/exec"
	"strings"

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

// systemDark tells whether the Mac is dark now. It is false on other systems.
func systemDark() bool {
	style, _ := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	return strings.TrimSpace(string(style)) == "Dark"
}

func run(w *app.Window) error {
	blue, dark := color.NRGBA{R: 0x3a, G: 0x63, B: 0xd8, A: 0xff}, systemDark()
	th := rime.New(dark, rime.NewShaper(), rime.NewAccent(blue, dark))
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
