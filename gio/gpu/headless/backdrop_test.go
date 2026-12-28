// SPDX-License-Identifier: Unlicense OR MIT

package headless

import (
	"image"
	"image/color"
	"math"
	"testing"

	"gioui.org/internal/f32color"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// TestBackdrop blurs the edge between a white and a black half: the blur is
// as wide as asked, and stays inside its clip, in an opacity layer too.
func TestBackdrop(t *testing.T) {
	for _, sigma := range []float32{4, 12, 30, 60} {
		for _, opacity := range []float32{1, .5, 0} {
			w, release := newTestWindow(t)
			size := w.Size()
			var ops op.Ops
			paint.FillShape(&ops, color.NRGBA{A: 255}, clip.Rect{Max: size}.Op())
			paint.FillShape(&ops, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, clip.Rect{Max: image.Pt(size.X/2, size.Y)}.Op())
			o := paint.PushOpacity(&ops, opacity)
			c := clip.Rect{Min: image.Pt(0, 200), Max: image.Pt(size.X, 400)}.Push(&ops)
			paint.BackdropOp{Sigma: sigma}.Add(&ops)
			paint.PaintOp{}.Add(&ops)
			c.Pop()
			o.Pop()
			if err := w.Frame(&ops); err != nil {
				t.Fatal(err)
			}
			img := image.NewRGBA(image.Rectangle{Max: size})
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			release()
			light := func(x, y int) float64 {
				c := img.RGBAAt(x, y)
				return float64(f32color.LinearFromSRGB(color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}).R)
			}
			// The brightness across the edge is the blur's sum: its slope
			// has the blur's own width.
			var sum, mean, sq float64
			for x := range size.X - 1 {
				d := light(x, 300) - light(x+1, 300)
				at := float64(x+1) - float64(size.X)/2
				sum, mean, sq = sum+d, mean+d*at, sq+d*at*at
			}
			got, want := math.Sqrt(sq/sum-mean*mean/sum/sum), float64(sigma*opacity)
			if math.Abs(got-want) > max(want*.12, .5) || math.Abs(mean/sum) > 1 {
				t.Errorf("sigma %v opacity %v: blurred by %.1f, %.1f off the edge", sigma, opacity, got, mean/sum)
			}
			if light(size.X/2-1, 199) != 1 || light(size.X/2, 401) != 0 {
				t.Errorf("sigma %v: blurred outside its clip", sigma)
			}
		}
	}
}

// TestBackdropClear blurs in a window that is see-through: the pixels it
// blurs are gone, not seen under the blur.
func TestBackdropClear(t *testing.T) {
	w, release := newTestWindow(t)
	defer release()
	size := w.Size()
	var ops op.Ops
	line := clip.Rect{Min: image.Pt(size.X/2-1, 0), Max: image.Pt(size.X/2+1, size.Y)}
	paint.FillShape(&ops, color.NRGBA{A: 255}, line.Op())
	for _, c := range []clip.Op{clip.Rect{Max: image.Pt(size.X, 200)}.Op(), clip.UniformRRect(image.Rect(0, 300, size.X, 500), 20).Op(&ops)} {
		area := c.Push(&ops)
		paint.BackdropOp{Sigma: 20}.Add(&ops)
		paint.PaintOp{}.Add(&ops)
		area.Pop()
	}
	if err := w.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := w.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	for _, y := range []int{100, 400} {
		if a := img.RGBAAt(size.X/2, y).A; a == 0 || a > 20 {
			t.Errorf("at %d the line's alpha is %d", y, a)
		}
	}
	if a := img.RGBAAt(size.X/2, 250).A; a != 255 {
		t.Errorf("outside the blur the line's alpha is %d", a)
	}
}
