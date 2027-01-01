// SPDX-License-Identifier: Unlicense OR MIT

//go:build darwin && !ios

package app

import (
	"image/color"
	"math"
	"os"
	"testing"
	"time"

	"gioui.org/app/internal/glasswindow"
	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// What shows a part of the window under it mixes with that as in any other app on
// macOS: by the numbers of the colors. It opens a window, so it runs only with
// WINDOW set.
func TestGlass(t *testing.T) {
	if os.Getenv("WINDOW") == "" {
		t.Skip("WINDOW is not set")
	}
	const side = 20 // of a patch, in pixels
	var (
		lime  = color.NRGBA{R: 0xd5, G: 0xf1, B: 0x64, A: 0xff}
		ink   = color.NRGBA{R: 0x1b, G: 0x19, B: 0x2b, A: 0xff}
		light = color.NRGBA{R: 0xeb, G: 0xe9, B: 0xfc, A: 0xff}
		dark  = color.NRGBA{R: 0x1e, G: 0x1c, B: 0x28, A: 0xff}
	)
	patches := []struct {
		name  string
		color color.NRGBA
		solid float64 // how much of the color shows
		edge  bool    // by the part of a pixel it covers, not by its alpha
	}{
		{"the edge of a shape", lime, .75, true},
		{"the thin edge of a shape", lime, .25, true},
		{"the edge of dark text", ink, .5, true},
		{"a see-through fill", lime, .5, false},
		{"a faint fill", ink, .1, false},
		{"nothing", lime, 0, false},
		{"solid", lime, 1, false}, // the last two say how the screen shows the colors
		{"solid and dark", ink, 1, false},
	}
	var (
		w     Window
		views = make(chan uintptr, 1)
		drawn = make(chan bool, 100)
	)
	go func() {
		w.Option(Size(300, 200), Title("TestGlass"))
		var ops op.Ops
		for {
			switch ev := w.Event().(type) {
			case AppKitViewEvent:
				if ev.Valid() {
					views <- ev.View
				}
			case FrameEvent:
				ops.Reset()
				for i, p := range patches {
					at := f32.Pt(float32(i*side), side)
					c := p.color
					if p.edge { // a row of pixels is covered in part
						at.Y += float32(1 - p.solid)
					} else {
						c.A = uint8(p.solid*255 + .5)
					}
					var path clip.Path
					path.Begin(&ops)
					path.MoveTo(at)
					path.LineTo(at.Add(f32.Pt(side, 0)))
					path.LineTo(at.Add(f32.Pt(side, side)))
					path.LineTo(at.Add(f32.Pt(0, side)))
					path.Close()
					paint.FillShape(&ops, c, clip.Outline{Path: path.End()}.Op())
				}
				ev.Frame(&ops)
				drawn <- true
			}
		}
	}()
	var view uintptr
	select {
	case view = <-views:
	case <-time.After(10 * time.Second):
		t.Fatal("no window")
	}
	<-drawn
	for _, under := range []struct {
		name          string
		color         color.NRGBA
		width, height int
	}{{"light", light, 300, 200}, {"dark", dark, 300, 200}, {"dark in a larger window", dark, 400, 260}} {
		w.Option(Size(unit.Dp(under.width), unit.Dp(under.height)))
		glasswindow.Set(view, under.color)
		time.Sleep(500 * time.Millisecond) // macOS shows it
		shot, err := glasswindow.Shoot(view)
		if err != nil {
			t.Fatal(err)
		}
		// The view is at the bottom of the window, under the title bar.
		top := shot.Bounds().Dy() - under.height*shot.Bounds().Dx()/under.width + side
		bg := shot.RGBAAt(shot.Bounds().Dx()/2, shot.Bounds().Dy()/2)
		at := func(i int) color.RGBA { return shot.RGBAAt(i*side+side/2, top) }
		shown := map[color.NRGBA]color.RGBA{lime: at(len(patches) - 2), ink: at(len(patches) - 1)}
		for i, p := range patches {
			got, over := at(i), shown[p.color]
			mix := func(over, under uint8) uint8 {
				return uint8(math.Round(float64(over)*p.solid + float64(under)*(1-p.solid)))
			}
			want := color.RGBA{R: mix(over.R, bg.R), G: mix(over.G, bg.G), B: mix(over.B, bg.B), A: 0xff}
			if far(got, want) > 2 {
				t.Errorf("%s on %s: got %v, want %v", p.name, under.name, got, want)
			}
		}
	}
}

func far(a, b color.RGBA) int {
	d := 0
	for _, v := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}, {a.A, b.A}} {
		d = max(d, int(v[0])-int(v[1]), int(v[1])-int(v[0]))
	}
	return d
}
