package rime

import (
	"image"
	"image/color"
	"math"
	"os"
	"testing"

	"gioui.org/font"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"golang.org/x/image/math/fixed"
)

// The macOS system font is one file for all weights: a stronger one must
// still come out stronger, which shows in its width.
func TestSystemFontWeights(t *testing.T) {
	if _, err := os.Stat("/System/Library/Fonts/SFNS.ttf"); err != nil {
		t.Skip("no macOS system font")
	}
	th, last := New(false, NewShaper(), Accent{}), 0
	for _, w := range []font.Weight{font.Normal, font.Medium, font.SemiBold} {
		l := th.Text(100, th.Fg1, "The quick brown fox")
		l.Font.Weight = w
		d := l.Layout(layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(5000, 500)}})
		if d.Size.X <= last {
			t.Errorf("%v is %d wide, the lighter one %d", w, d.Size.X, last)
		}
		last = d.Size.X
	}
}

// The font of code has every letter of Vietnamese. One of another font has
// another height.
func TestCodeFontHasVietnamese(t *testing.T) {
	if _, err := os.Stat("/System/Library/Fonts/SFNSMono.ttf"); err != nil {
		t.Skip("no macOS code font")
	}
	th := New(false, NewShaper(), Accent{})
	glyph := func(s string) text.Glyph {
		th.Shaper.LayoutString(text.Parameters{Font: th.Mono, PxPerEm: fixed.I(100), MaxWidth: 1000}, s)
		g, _ := th.Shaper.NextGlyph()
		return g
	}
	a := glyph("a")
	for _, r := range "àáảãạăằắẳẵặâầấẩẫậđèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵÀÁẢÃẠĂẰẮẲẴẶÂẦẤẨẪẬĐÈÉẺẼẸÊỀẾỂỄỆÌÍỈĨỊÒÓỎÕỌÔỒỐỔỖỘƠỜỚỞỠỢÙÚỦŨỤƯỪỨỬỮỰỲÝỶỸỴ" {
		if g := glyph(string(r)); g.Advance != a.Advance || g.Ascent != a.Ascent {
			t.Errorf("%c is %v wide and %v high, and a is %v and %v", r, g.Advance, g.Ascent, a.Advance, a.Ascent)
		}
	}
}

// Text and icons look as strong in the light theme as in the dark one: of all
// the contrast they could have by eye, their pixels have about as much.
func TestLightTextIsAsStrong(t *testing.T) {
	size := image.Pt(500, 60)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip(err)
	}
	defer w.Release()
	byEye := func(c color.Color) float64 {
		r, g, b, _ := c.RGBA()
		light := func(v uint32) float64 { return math.Pow(float64(v)/0xffff, 2.2) }
		return math.Cbrt(0.2126*light(r) + 0.7152*light(g) + 0.0722*light(b))
	}
	const words = "Dates and times, Text fields"
	for _, tt := range []struct {
		name string
		c    func(th *Theme) color.NRGBA
		part func(th *Theme, gtx layout.Context)
	}{
		{"label", func(th *Theme) color.NRGBA { return th.Fg1 }, func(th *Theme, gtx layout.Context) { th.Text(Body, th.Fg1, words).Layout(gtx) }},
		{"secondary label", func(th *Theme) color.NRGBA { return th.Fg2 }, func(th *Theme, gtx layout.Context) { th.Text(Body, th.Fg2, words).Layout(gtx) }},
		{"selectable", func(th *Theme) color.NRGBA { return th.Fg1 }, func(th *Theme, gtx layout.Context) {
			th.Selectable(gtx, new(Selectable), th.Text(Body, th.Fg1, words))
		}},
		{"editor", func(th *Theme) color.NRGBA { return th.Fg1 }, func(th *Theme, gtx layout.Context) {
			ed := new(widget.Editor)
			ed.SetText(words)
			th.Editor(ed, "").Layout(gtx)
		}},
		{"hint", (*Theme).hint, func(th *Theme, gtx layout.Context) { th.Editor(new(widget.Editor), words).Layout(gtx) }},
		{"code", func(th *Theme) color.NRGBA { return th.Fg1 }, func(th *Theme, gtx layout.Context) {
			var c Code
			c.SetText(words)
			th.CodeView(gtx, &c)
		}},
		{"icon", func(th *Theme) color.NRGBA { return th.Fg1 }, func(th *Theme, gtx layout.Context) { Icon(gtx, IconNames()[0], 20, th.Fg1) }},
	} {
		var strong [2]float64
		for i, dark := range []bool{false, true} {
			th, ops := New(dark, NewShaper(), Accent{}), new(op.Ops)
			bg := alpha(th.Frosted, 255)
			paint.Fill(ops, bg)
			tt.part(th, layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: size}})
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			img := image.NewRGBA(image.Rectangle{Max: size})
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			for y := range size.Y {
				for x := range size.X {
					strong[i] += (byEye(img.At(x, y)) - byEye(bg)) / (byEye(tt.c(th)) - byEye(bg))
				}
			}
		}
		if got := strong[0] / strong[1]; got < 0.8 || got > 1.15 {
			t.Errorf("%s: %.0f%% as strong as in the dark theme", tt.name, got*100)
		}
	}
}
