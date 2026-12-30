// SPDX-License-Identifier: Unlicense OR MIT

package headless

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// TestFade fades a white square on black at some of its ends, moved by an
// offset, and one with both axes: it is as clear as asked at each place, and as
// it was between the ends.
func TestFade(t *testing.T) {
	w, release := newTestWindow(t)
	defer release()
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	draw := func(ends func(ops *op.Ops) func()) *image.RGBA {
		var ops op.Ops
		paint.FillShape(&ops, color.NRGBA{A: 255}, clip.Rect{Max: w.Size()}.Op())
		off := op.Offset(image.Pt(100, 200)).Push(&ops)
		pop := ends(&ops)
		// In two halves, which a fade does not show.
		paint.FillShape(&ops, white, clip.Rect{Max: image.Pt(120, 200)}.Op())
		paint.FillShape(&ops, white, clip.Rect{Min: image.Pt(120, 0), Max: image.Pt(200, 200)}.Op())
		pop()
		off.Pop()
		if err := w.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rectangle{Max: w.Size()})
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img
	}
	light := func(img *image.RGBA, x, y int) uint8 { return img.RGBAAt(100+x, 200+y).R }

	across := draw(func(ops *op.Ops) func() { return paint.PushFade(ops, false, 0, 200, 40, 0).Pop })
	was := uint8(0)
	for x := range 200 {
		got := light(across, x, 100)
		if got < was || x >= 40 && got != 255 || x == 0 && got > 30 {
			t.Fatalf("at %d of a fade over 40 it is %d, and was %d before", x, got, was)
		}
		was = got
	}
	if a, b := light(across, 10, 0), light(across, 10, 199); a != b || a == 0 || a == 255 {
		t.Errorf("the strip at 10 is %d at the top and %d at the bottom", a, b)
	}

	both := draw(func(ops *op.Ops) func() {
		x := paint.PushFade(ops, false, 0, 200, 0, 40)
		y := paint.PushFade(ops, true, 0, 200, 40, 40)
		return func() { y.Pop(); x.Pop() }
	})
	for _, p := range []struct{ x, y, min, max int }{
		{100, 100, 255, 255}, {0, 100, 255, 255}, {199, 100, 0, 30}, {100, 0, 0, 30}, {100, 199, 0, 30}, {180, 20, 60, 200}, {180, 100, 150, 220},
	} {
		if got := int(light(both, p.x, p.y)); got < p.min || got > p.max {
			t.Errorf("at %d, %d it is %d, want %d to %d", p.x, p.y, got, p.min, p.max)
		}
	}
	if a, b := light(both, 100, 20), light(both, 100, 179); a != b {
		t.Errorf("the top fades to %d, and the bottom to %d", a, b)
	}

	short := draw(func(ops *op.Ops) func() { return paint.PushFade(ops, true, 50, 150, 0, 0).Pop })
	if light(short, 100, 49) != 0 || light(short, 100, 50) != 255 || light(short, 100, 149) != 255 || light(short, 100, 150) != 0 {
		t.Error("it is drawn past the ends")
	}
}
