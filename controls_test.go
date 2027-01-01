package rime

import (
	"image"
	"image/color"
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

// The edge of a Float shows over its tint, as it does on one that is Clear.
func TestFloatEdge(t *testing.T) {
	size := image.Pt(200, 100)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip("nothing to draw with: ", err)
	}
	defer w.Release()
	for _, tc := range []struct {
		name       string
		dark, thin bool
	}{{"dark", true, false}, {"light", false, false}, {"dark, thin", true, true}, {"light, thin", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			th, ops, tint := New(tc.dark, NewShaper(), Accent{}), new(op.Ops), rgb(0x808080)
			th.Thin = tc.thin
			th.Float(layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}, tint, layout.Inset{}, func(layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			img := image.NewRGBA(image.Rectangle{Max: size})
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			if got := contrast(color.NRGBA(img.RGBAAt(size.X/2, 0)), tint); got < 1.2 {
				t.Errorf("its edge has a contrast of %.2f with the tint, want 1.2", got)
			}
		})
	}
}
