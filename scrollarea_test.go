package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
)

// areaTest is a window with a ScrollArea of 200 by 100, and something of size in
// it, in a larger area.
type areaTest struct {
	*window
	s, around ScrollArea
	size      image.Point
}

func newAreaTest(s ScrollArea, size image.Point) *areaTest {
	at := &areaTest{s: s, size: size}
	th := New(true, NewShaper(), Accent{})
	at.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(300, 300)
		return th.ScrollArea(gtx, &at.around, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max = image.Pt(200, 100)
			th.ScrollArea(gtx, &at.s, func(gtx layout.Context) layout.Dimensions {
				d := at.size
				if !at.s.Sideways {
					d.X = min(d.X, gtx.Constraints.Max.X)
				}
				return layout.Dimensions{Size: d}
			})
			return layout.Dimensions{Size: image.Pt(300, 1000)}
		})
	}}
	at.frame()
	at.frame()
	return at
}

func (at *areaTest) wheel(x, y float32) {
	at.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(50, 50), Scroll: f32.Pt(x, y)})
	at.frame()
	at.frame()
}

func (at *areaTest) drag(from, to f32.Point) {
	send := func(k pointer.Kind, p f32.Point) {
		b := pointer.ButtonPrimary
		if k == pointer.Release {
			b = 0
		}
		at.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: b, Position: p})
		at.frame()
	}
	send(pointer.Press, from)
	send(pointer.Move, to)
	send(pointer.Release, to)
	at.frame()
}

func (at *areaTest) is(t *testing.T, what string, want image.Point) {
	t.Helper()
	if at.s.At != want {
		t.Errorf("%s: it is at %v, want %v", what, at.s.At, want)
	}
}

// A wide picture scrolls both ways, and stops at its ends.
func TestScrollAreaWheel(t *testing.T) {
	at := newAreaTest(ScrollArea{Sideways: true, Fade: true}, image.Pt(500, 400))
	at.wheel(30, 40)
	at.is(t, "the wheel", image.Pt(30, 40))
	at.wheel(1000, 200)
	at.is(t, "past its right end", image.Pt(300, 240))
	if at.around.At.Y != 0 {
		t.Errorf("what is around it moved to %v", at.around.At)
	}
	at.wheel(0, 1000)
	at.is(t, "past its bottom", image.Pt(300, 300))
	if at.around.At.Y != 700 {
		t.Errorf("the rest of the wheel moved what is around it to %v, want 700", at.around.At)
	}
	at.size = image.Pt(250, 120)
	at.frame()
	at.is(t, "when it gets smaller", image.Pt(50, 20))
	at.size = image.Pt(100, 50)
	at.frame()
	at.is(t, "when all of it fits", image.Point{})

	at = newAreaTest(ScrollArea{}, image.Pt(500, 400))
	at.wheel(100, 50)
	at.is(t, "one that does not go sideways", image.Pt(0, 50))
}

func TestScrollAreaKeys(t *testing.T) {
	at := newAreaTest(ScrollArea{Sideways: true}, image.Pt(500, 400))
	at.r.Source().Execute(key.FocusCmd{Tag: &at.s})
	at.frame()
	for _, step := range []struct {
		key  key.Name
		want image.Point
	}{
		{key.NameDownArrow, image.Pt(0, 40)}, {key.NameRightArrow, image.Pt(40, 40)}, {key.NamePageDown, image.Pt(40, 100)}, {key.NameEnd, image.Pt(40, 300)},
		{key.NameDownArrow, image.Pt(40, 300)}, {key.NamePageUp, image.Pt(40, 240)}, {key.NameUpArrow, image.Pt(40, 200)}, {key.NameLeftArrow, image.Pt(0, 200)},
		{key.NameHome, image.Pt(0, 0)},
	} {
		at.keys(step.key)
		at.is(t, string(step.key), step.want)
	}
	at = newAreaTest(ScrollArea{Sideways: true}, image.Pt(100, 50))
	at.keys(key.NameTab)
	if at.r.Source().Focused(&at.s) {
		t.Error("Tab stops at one that has nothing to scroll")
	}
}

// The bars drag to both ends, a press beside a thumb brings it there, and they
// do not meet in the corner.
func TestScrollAreaBars(t *testing.T) {
	at := newAreaTest(ScrollArea{Sideways: true}, image.Pt(500, 400))
	at.drag(f32.Pt(195, 5), f32.Pt(195, 99))
	at.is(t, "the right bar dragged down", image.Pt(0, 300))
	at.drag(f32.Pt(195, 80), f32.Pt(195, 0))
	at.is(t, "and up", image.Pt(0, 0))
	at.drag(f32.Pt(10, 95), f32.Pt(199, 95))
	at.is(t, "the lower bar dragged to the right", image.Pt(300, 0))
	at.drag(f32.Pt(20, 95), f32.Pt(20, 95))
	at.is(t, "a press at its start", image.Pt(0, 0))
	at.drag(f32.Pt(196, 96), f32.Pt(100, 50))
	at.is(t, "a press in the corner", image.Pt(0, 0))
	at.s.At = image.Pt(300, 300)
	at.frame()
	x, y := at.s.bars[0], at.s.bars[1]
	if x.at+x.long > 200-12 || y.at+y.long > 100-12 {
		t.Errorf("at the end the lower bar goes to %d and the right one to %d", x.at+x.long, y.at+y.long)
	}
}

// With Hide the bars show while it scrolls and a moment after, and while the
// pointer is on it.
func TestScrollAreaHides(t *testing.T) {
	is := func(at *areaTest, what string, want float32) {
		t.Helper()
		if got := at.s.shown.V; got != want {
			t.Errorf("%s: the bars show %v, want %v", what, got, want)
		}
	}
	wait := func(at *areaTest, d time.Duration) {
		for end := at.now.Add(d); at.now.Before(end); {
			at.now = at.now.Add(20 * time.Millisecond)
			at.frame()
		}
	}
	point := func(at *areaTest, x, y float32) {
		at.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(x, y)})
		at.frame()
	}
	at := newAreaTest(ScrollArea{Hide: true}, image.Pt(200, 900))
	at.now = time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) // after the frames so far
	wait(at, time.Second)
	is(at, "at first", 0)
	at.r.Source().Execute(key.FocusCmd{Tag: &at.s})
	at.frame()
	at.keys(key.NameDownArrow)
	wait(at, 600*time.Millisecond)
	is(at, "as it scrolls with the keys", 1)
	wait(at, 2*time.Second)
	is(at, "a while after", 0)
	point(at, 50, 50)
	wait(at, 5*time.Second)
	is(at, "with the pointer on it", 1)
	point(at, 250, 250)
	wait(at, time.Second)
	is(at, "and once it left", 0)

	point(at, 194, 10)
	at.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(194, 10)})
	at.frame()
	at.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(280, 40)})
	at.frame()
	wait(at, 3*time.Second)
	is(at, "while its thumb is held from beside it", 1)
}
