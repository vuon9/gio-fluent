// SPDX-License-Identifier: Unlicense OR MIT

package headless

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// TestInk paints a square that covers half of the pixels at its left edge, as
// InkOp and as ColorOp: only a dark color that is not see-through gets a
// stronger edge, and no color changes inside.
func TestInk(t *testing.T) {
	w, release := newTestWindow(t)
	defer release()
	white, black := color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{A: 255}
	type brush interface{ Add(*op.Ops) }
	draw := func(b brush, bg color.NRGBA) (edge, inside color.RGBA) {
		var ops op.Ops
		paint.Fill(&ops, bg)
		var p clip.Path
		p.Begin(&ops)
		p.MoveTo(f32.Pt(10.5, 10))
		for _, to := range []f32.Point{{X: 30, Y: 10}, {X: 30, Y: 30}, {X: 10.5, Y: 30}} {
			p.LineTo(to)
		}
		p.Close()
		area := clip.Outline{Path: p.End()}.Op().Push(&ops)
		b.Add(&ops)
		paint.PaintOp{}.Add(&ops)
		area.Pop()
		if err := w.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rectangle{Max: w.Size()})
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img.RGBAAt(10, 20), img.RGBAAt(20, 20)
	}
	for _, tt := range []struct {
		name     string
		c, bg    color.NRGBA
		stronger bool
	}{
		{"dark on light", color.NRGBA{R: 0x1b, G: 0x1b, B: 0x20, A: 255}, white, true},
		{"light on dark", color.NRGBA{R: 0xf5, G: 0xf5, B: 0xf7, A: 255}, black, false},
		{"gray", color.NRGBA{R: 0x80, G: 0x80, B: 0x80, A: 255}, white, false},
		{"see-through", color.NRGBA{A: 0x80}, white, false},
	} {
		edge, inside := draw(paint.ColorOp{Color: tt.c}, tt.bg)
		inkEdge, inkInside := draw(paint.InkOp{Color: tt.c}, tt.bg)
		if inkInside != inside {
			t.Errorf("%s: inside it is %v, not %v", tt.name, inkInside, inside)
		}
		if stronger := inkEdge.R < edge.R; stronger != tt.stronger || !stronger && inkEdge != edge {
			t.Errorf("%s: the edge is %v, and %v without InkOp", tt.name, inkEdge, edge)
		}
	}
}
