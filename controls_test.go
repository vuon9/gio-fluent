package rime

import (
	"image"
	"math"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// A large ring is round: its band is filled right up to its edge, all the way
// around. Straight pieces leave gaps there.
func TestRingIsRound(t *testing.T) {
	const size = 400
	w, err := headless.NewWindow(size, size)
	if err != nil {
		t.Skip("nothing to draw with: ", err)
	}
	defer w.Release()
	th := New(true, NewShaper(), NewAccent(white, true))
	ops := new(op.Ops)
	th.RingIn(layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}, size, 1, white)
	if err := w.Frame(ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	if err := w.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	for deg := range 360 {
		sin, cos := math.Sincos(float64(deg) * math.Pi / 180)
		at := image.Pt(int(size/2+(size/2-1.5)*cos), int(size/2+(size/2-1.5)*sin))
		if c := img.RGBAAt(at.X, at.Y); c.R < 128 {
			t.Errorf("a gap at %d degrees: %v", deg, c)
		}
	}
}

// What is in a RingOf has the room inside its line, and is in the middle of it.
func TestRingOf(t *testing.T) {
	const size, thick = 200, 12
	th, room := New(true, NewShaper(), Accent{}), layout.Constraints{}
	gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(800, 600))}
	d := th.RingOf(gtx, size, thick, .5, th.BrandFg, func(gtx layout.Context) layout.Dimensions {
		room = gtx.Constraints
		return layout.Dimensions{}
	})
	if want := image.Pt(size, size); d.Size != want {
		t.Errorf("it is %v, want %v", d.Size, want)
	}
	if want := (layout.Constraints{Max: image.Pt(size-2*thick, size-2*thick)}); room != want {
		t.Errorf("the room in it is %v, want %v", room, want)
	}
}
