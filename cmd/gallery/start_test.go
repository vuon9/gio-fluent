package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
)

// TestStartPicture draws the gallery as it starts, in a wide window and on a phone,
// to the folder START names, for site/pictures.sh. It has the fonts of the web page, so that on the home page
// the real gallery takes the place of its picture and no letter moves.
func TestStartPicture(t *testing.T) {
	dir := os.Getenv("START")
	if dir == "" {
		t.Skip("START names no folder")
	}
	files, err := filepath.Glob("web/fonts/*.ttf")
	if err != nil || len(files) == 0 {
		t.Fatal("no fonts", err)
	}
	var faces []font.FontFace
	for _, f := range files {
		ttf, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		face, err := opentype.ParseCollection(ttf)
		if err != nil {
			t.Fatal(err)
		}
		faces = append(faces, face...)
	}
	for name, size := range map[string]image.Point{"start": {X: 1200, Y: 675}, "start-phone": {X: 390, Y: 580}} {
		t.Run(name, func(t *testing.T) {
			const scale = 2
			size := size.Mul(scale)
			g := newGallery()
			g.shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(faces))
			g.retheme()
			w, err := headless.NewWindow(size.X, size.Y)
			if err != nil {
				t.Fatal(err)
			}
			defer w.Release()
			r, ops := new(input.Router), new(op.Ops)
			for i := range 5 { // what fades in is there by then
				ops.Reset()
				g.layout(layout.Context{Ops: ops, Now: time.Unix(int64(i), 0), Source: r.Source(), Metric: unit.Metric{PxPerDp: scale, PxPerSp: scale}, Constraints: layout.Exact(size)})
				r.Frame(ops)
			}
			img := image.NewRGBA(image.Rectangle{Max: size})
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, img); err != nil {
				t.Fatal(err)
			}
		})
	}
}
