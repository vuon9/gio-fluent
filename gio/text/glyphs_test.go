// SPDX-License-Identifier: Unlicense OR MIT

package text

import (
	"image"
	"runtime"
	"testing"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/gpu/headless"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"golang.org/x/image/math/fixed"
)

func lineOf(l *Shaper, f font.Font, str string) (gs []Glyph) {
	l.LayoutString(Parameters{Font: f, PxPerEm: fixed.I(40), MaxWidth: 1e6}, str)
	for g, ok := l.NextGlyph(); ok; g, ok = l.NextGlyph() {
		gs = append(gs, g)
	}
	return gs
}

// A new line of letters that were shown before does not read them from the font again.
func TestLettersOnce(t *testing.T) {
	l := NewShaper(NoSystemFonts(), WithCollection(gofont.Collection()))
	l.Shape(lineOf(l, font.Font{}, "0123456789"))
	size := func(str string) uint64 {
		gs := lineOf(l, font.Font{}, str)
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		l.Shape(gs)
		runtime.ReadMemStats(&b)
		return b.TotalAlloc - a.TotalAlloc
	}
	if known, other := size("9876543210"), size("abcdefghij"); known > other/4 {
		t.Errorf("a line of known letters takes %d bytes, and one of new letters %d", known, other)
	}
}

// Lines look right next to each other in one window, whatever they share: the font,
// the letters, the size, or only their places in two shapers.
func TestLinesInOneWindow(t *testing.T) {
	all := gofont.Collection()
	first, second := NewShaper(NoSystemFonts(), WithCollection(all[:1])), NewShaper(NoSystemFonts(), WithCollection(all[1:2]))
	lines := []struct {
		shaper *Shaper
		str    string
	}{{first, "Same"}, {second, "Same"}, {first, "emaS"}, {second, "Sam"}, {first, "S ame"}, {first, "Same"}}
	draw := func(w *headless.Window, which ...int) *image.RGBA {
		ops := new(op.Ops)
		for _, i := range which {
			off := op.Offset(image.Pt(10, 50+50*i)).Push(ops)
			area := clip.Outline{Path: lines[i].shaper.Shape(lineOf(lines[i].shaper, font.Font{}, lines[i].str))}.Op().Push(ops)
			paint.PaintOp{}.Add(ops)
			area.Pop()
			off.Pop()
		}
		if err := w.Frame(ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rectangle{Max: w.Size()})
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img
	}
	window := func() *headless.Window {
		w, err := headless.NewWindow(200, 50*len(lines)+50)
		if err != nil {
			t.Skip(err)
		}
		t.Cleanup(w.Release)
		return w
	}
	shared := window()
	for range 3 { // again once the letters that no line shows are gone
		got := draw(shared, 0, 1, 2, 3, 4, 5)
		for i := range lines {
			want := draw(window(), i)
			for y := 10 + 50*i; y < 60+50*i; y++ {
				for x := range 200 {
					g, w := got.RGBAAt(x, y), want.RGBAAt(x, y)
					if d := int(g.A) - int(w.A); d < -2 || d > 2 {
						t.Fatalf("line %d differs at %d,%d: %v, want %v", i, x, y, g, w)
					}
				}
			}
		}
		runtime.GC()
		runtime.GC()
	}
}

// What draws nothing makes no path. Vulkan and Direct3D refuse one without points, and
// the app crashes.
func TestNoEmptyPath(t *testing.T) {
	l := NewShaper(NoSystemFonts(), WithCollection(gofont.Collection()))
	for _, tc := range []struct {
		name, str string
		path      bool
	}{
		{"empty text", "", false},
		{"new line", "\n", false},
		{"spaces", "   ", false},
		{"letter and new line", "a\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := lineOf(l, font.Font{}, tc.str)
			if path := l.Shape(gs); (path != clip.PathSpec{}) != tc.path {
				t.Errorf("%d glyphs make the path %v, want one: %v", len(gs), path, tc.path)
			}
		})
	}
}
