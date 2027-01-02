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

// A picture drawn much smaller than it is has the average of its colors, as light.
func TestSmallPicture(t *testing.T) {
	for name, size := range map[string]image.Point{
		"small": {X: 64, Y: 64}, "large": {X: 512, Y: 512}, "wide": {X: 128, Y: 64},
	} {
		t.Run(name, func(t *testing.T) {
			w, release := newTestWindow(t)
			defer release()
			img := image.NewRGBA(image.Rectangle{Max: size})
			for y := range size.Y {
				for x := range size.X {
					c := color.RGBA{A: 255}
					if x%4 == 0 && y%4 == 0 {
						c = color.RGBA{R: 255, G: 255, B: 255, A: 255}
					}
					img.SetRGBA(x, y, c)
				}
			}
			ops := new(op.Ops)
			op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(1./8, 1./8))).Add(ops)
			clip.Rect{Max: size}.Push(ops)
			paint.NewImageOp(img).Add(ops)
			paint.PaintOp{}.Add(ops)
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			got := image.NewRGBA(image.Rectangle{Max: w.Size()})
			if err := w.Screenshot(got); err != nil {
				t.Fatal(err)
			}
			const want = 71 // a 16th of the light
			if c := got.RGBAAt(size.X/16, size.Y/16); max(c.R, want)-min(c.R, want) > 2 || c.A != 255 {
				t.Errorf("got %v, want %d", c, want)
			}
		})
	}
}
