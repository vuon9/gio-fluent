package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
)

// A card glides from one place to the other, to its own size, and only with Glide.
func TestGlide(t *testing.T) {
	from, start := image.Rect(100, 50, 200, 90), time.Unix(1000, 0)
	place, size := image.Pt(300, 50), image.Pt(200, 80)
	for _, tt := range []struct {
		id    string
		on    bool
		after time.Duration
		want  image.Rectangle // in the window, or empty when it is drawn as it is
	}{
		{"it starts where the other was", true, 0, from},
		{"half of the time, most of the way", true, glideFor / 2, image.Rect(275, 50, 462, 125)},
		{"it is there", true, glideFor, image.Rectangle{}},
		{"without Glide", false, 0, image.Rectangle{}},
	} {
		th := New(true, NewShaper(), Accent{})
		th.Glide = tt.on
		var got image.Rectangle
		s := &window{th: th, now: start.Add(tt.after), w: func(gtx layout.Context) layout.Dimensions {
			card := func(gtx layout.Context) layout.Dimensions {
				if m := th.l.morph; m != nil {
					at := func(a, b int) int { return a + int(m.done*float32(b-a)) }
					got = image.Rect(at(m.from.Min.X, 0), at(m.from.Min.Y, 0), at(m.from.Max.X, size.X), at(m.from.Max.Y, size.Y)).Add(place)
				}
				return th.Float(gtx, Clear, layout.Inset{}, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
			}
			d := glide{from, start}.draw(gtx, th, func(image.Point) image.Point { return place }, card, card)
			if d.Size != size || th.l.morph != nil {
				t.Errorf("%s: it is %v large, and what comes next is drawn as it", tt.id, d.Size)
			}
			return d
		}}
		s.frame()
		if got != tt.want {
			t.Errorf("%s: at %v, want %v", tt.id, got, tt.want)
		}
	}
}

// Titles, popovers under the pointer and the menus of a bar start their glide where
// the one before them was.
func TestGlidesOn(t *testing.T) {
	tt := newTipTest()
	tt.to(image.Pt(16, 16), tipRest)
	was := tt.th.l.tipBox.Inset(int(SpaceXS))
	tt.to(image.Pt(56, 16), 0)
	if g := tt.th.l.tipGlide; g.from != was {
		t.Errorf("a title glides from %v, want %v", g.from, was)
	}
	tt.to(image.Pt(600, 400), time.Minute)
	tt.to(image.Pt(16, 16), tipRest)
	if g := tt.th.l.tipGlide; !g.from.Empty() {
		t.Errorf("one that comes alone glides from %v", g.from)
	}

	mt := newMenubarTest()
	mt.click(0)
	file := mt.b.menus[0].box.Add(mt.b.menus[0].org)
	mt.move(mt.at(1))
	if g := mt.b.menus[1].glide; g.from != file || file.Empty() {
		t.Errorf("a menu glides from %v, want %v", g.from, file)
	}
	mt.press(mt.at(1))
	mt.frame()
	mt.click(1)
	if g := mt.b.menus[1].glide; !g.from.Empty() {
		t.Errorf("a menu that opens alone glides from %v", g.from)
	}
}
