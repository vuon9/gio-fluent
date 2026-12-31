package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

// TestShots draws every page in both themes to the folder SHOTS names, in the
// size SIZE names, such as dense, and in a window as wide as WIDE says.
func TestShots(t *testing.T) {
	dir := os.Getenv("SHOTS")
	if dir == "" {
		t.Skip("SHOTS names no folder")
	}
	size := image.Pt(2400, 1350) // as wide as a video, for the site
	if wide, err := strconv.Atoi(os.Getenv("WIDE")); err == nil {
		size.X = 2 * wide
	}
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	for _, p := range newGallery().pages() {
		for dark, theme := range themes {
			g, r, ops := newGallery(), new(input.Router), new(op.Ops)
			g.open(p.name)
			g.look.dark = dark
			g.look.size = slices.Index(rime.AllSizes, rime.Size(os.Getenv("SIZE")))
			g.retheme()
			if p.name == "Command palette" {
				g.palette.Show()
			}
			for i := range 5 { // what fades in is there by then
				ops.Reset()
				g.layout(layout.Context{Ops: ops, Now: time.Unix(int64(i), 0), Source: r.Source(), Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Constraints: layout.Exact(size)})
				r.Frame(ops)
			}
			img := image.NewRGBA(image.Rectangle{Max: size})
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			f, err := os.Create(filepath.Join(dir, p.name+" "+theme+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, img); err != nil {
				t.Fatal(err)
			}
			f.Close()
		}
	}
}
