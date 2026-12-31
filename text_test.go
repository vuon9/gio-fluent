package rime

import (
	"image"
	"os"
	"testing"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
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
