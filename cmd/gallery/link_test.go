package main

import (
	"image"
	"image/jpeg"
	"os"
	"slices"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

// TestLinkPicture draws the picture that a link to the site shows in a post or
// a chat to the file LINK names, for site/pictures.sh.
func TestLinkPicture(t *testing.T) {
	file := os.Getenv("LINK")
	if file == "" {
		t.Skip("LINK names no file")
	}
	size := image.Pt(1200, 630)
	const left, top, lean = 560, 70, 90 // of the window, and of its slices
	schemes := []struct {
		name string
		dark int
	}{{"Synthwave", 0}, {"Hoi An", 0}, {"Nord", 0}, {"Calm", 1}, {"Joyful", 1}, {"Catppuccin", 1}}
	var windows []*gallery
	for _, s := range schemes {
		g := newGallery()
		g.open("Table")
		g.look.dark = s.dark
		g.setScheme(slices.IndexFunc(rime.Schemes, func(is rime.Scheme) bool { return is.Name == s.name }) + 1)
		g.retheme()
		windows = append(windows, g)
	}
	shaper := newShaper()
	th := rime.New(true, shaper, rime.Accent{})
	th.SetRoom(rime.RoomSky)

	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	r, ops := new(input.Router), new(op.Ops)
	for i := range 5 { // what fades in is there by then
		ops.Reset()
		gtx := layout.Context{Ops: ops, Now: time.Unix(int64(i), 0), Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}
		th.Begin(gtx)
		th.Backdrop(gtx, false)
		put := func(x, y int, w layout.Widget) {
			defer op.Offset(image.Pt(x, y)).Push(ops).Pop()
			gtx := gtx
			gtx.Constraints = layout.Constraints{Max: image.Pt(left-x-20, size.Y)}
			w(gtx)
		}
		put(64, 150, func(gtx layout.Context) layout.Dimensions { return logo(gtx, 72) })
		put(154, 150, th.Strong(56, th.Fg1, "rime").Layout)
		put(64, 256, th.Strong(50, th.Fg1, "UI components for Go desktop apps").Layout)
		put(64, 420, th.Label(28, th.Fg2, "rimeui.dev").Layout)

		in := image.Pt(1000, 620)
		at := op.Offset(image.Pt(left, top)).Push(ops)
		th.Shadow(gtx, in, 24, 40)
		round := rime.Shape(gtx, in, 24).Push(ops)
		step := float32(size.X-left+lean) / float32(len(windows))
		for i, g := range windows {
			x := float32(i) * step
			if i == 0 {
				x = -lean
			}
			var p clip.Path
			p.Begin(ops)
			p.MoveTo(f32.Pt(x+lean, 0))
			p.LineTo(f32.Pt(2000, 0))
			p.LineTo(f32.Pt(2000, 620))
			p.LineTo(f32.Pt(x, 620))
			p.Close()
			slice := clip.Outline{Path: p.End()}.Op().Push(ops)
			gtx := gtx
			gtx.Constraints = layout.Exact(in)
			g.layout(gtx)
			slice.Pop()
		}
		round.Pop()
		at.Pop()
		th.End(gtx)
		r.Frame(ops)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := w.Frame(ops); err != nil {
		t.Fatal(err)
	}
	if err := w.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
}
