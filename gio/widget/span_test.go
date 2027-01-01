package widget_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Each rune is in the color of its span, and what is after the last one in the
// color of the text, wherever the text is scrolled to.
func TestSpans(t *testing.T) {
	size := image.Pt(200, 120)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip("nothing to draw with: ", err)
	}
	defer w.Release()
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	r, g, b := color.NRGBA{R: 255, A: 255}, color.NRGBA{G: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	type spans = []widget.Span
	for _, tc := range []struct {
		name, txt string
		spans     spans
		want      string // the color of each rune, or a space for one that shows nothing
		single    bool
		caret     int
	}{
		{"none", "HHH", nil, "bbb", true, 0},
		{"some", "HHHHHH", spans{{2, r}, {1, g}, {2, r}}, "rrgrrb", true, 0},
		{"more than the text", "HHH", spans{{1, g}, {20, r}}, "grr", true, 0},
		{"empty ones", "HHH", spans{{0, g}, {1, r}, {0, r}, {0, b}, {1, g}}, "rgb", true, 0},
		{"more than one byte", "éHéH", spans{{1, r}, {2, g}}, "rggb", true, 0},
		{"a tab", "H\tHH", spans{{1, r}, {1, b}, {1, g}}, "r gb", true, 0},
		{"lines", "HH\nHH\nHH", spans{{1, r}, {3, g}, {2, r}}, "rg gr bb", false, 0},
		{"scrolled sideways", "HHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHH", spans{{45, r}, {3, g}}, "rrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrgggbb", true, 50},
		{"scrolled down", "H\nH\nH\nH\nH\nH\nH\nH\nH\nH", spans{{16, r}, {1, g}}, "r r r r r r r r g b", false, 19},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ops := new(op.Ops)
			gtx := layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}
			ink := func(c color.NRGBA) op.CallOp {
				m := op.Record(ops)
				paint.ColorOp{Color: c}.Add(ops)
				return m.Stop()
			}
			ed := &widget.Editor{SingleLine: tc.single, Spans: tc.spans}
			ed.SetText(tc.txt)
			ed.SetCaret(tc.caret, tc.caret)
			paint.Fill(ops, color.NRGBA{A: 255})
			ed.Layout(gtx, shaper, font.Font{}, 20, ink(b), ink(r))

			img := image.NewRGBA(image.Rectangle{Max: size})
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			seen := 0
			for i, want := range []rune(tc.want) {
				for _, at := range ed.Regions(i, i+1, nil) {
					box := at.Bounds.Intersect(img.Rect)
					if want == ' ' || box.Dx() < 10 {
						continue
					}
					seen++
					var sum [3]int
					for y := box.Min.Y; y < box.Max.Y; y++ {
						for x := box.Min.X; x < box.Max.X; x++ {
							c := img.RGBAAt(x, y)
							sum[0], sum[1], sum[2] = sum[0]+int(c.R), sum[1]+int(c.G), sum[2]+int(c.B)
						}
					}
					for k, name := range "rgb" {
						if (sum[k] > 0) != (name == want) {
							t.Errorf("rune %d has red, green and blue %v, want only %c", i, sum, want)
							break
						}
					}
				}
			}
			if seen == 0 {
				t.Error("no rune shows")
			}
		})
	}
}
