package rime

import (
	"fmt"
	"image"
	"slices"
	"testing"

	"gioui.org/f32"
	"gioui.org/font/gofont"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget"
)

// A long menu's search keeps matching rows and their heading.
func TestMenuShown(t *testing.T) {
	m := &Menu{}
	m.search.SetText("40")
	items := []MenuItem{{Label: "lab", Heading: true}, {Label: "Page Model 04"}, {Label: "Page Model 40"}}
	if got := m.shown(items, len(items)); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatal(got)
	}
}

// Tabs are as wide as their names, at most tabWidest, and scroll when the
// row is short of room.
func TestTabWidths(t *testing.T) {
	th := New(false, text.NewShaper(text.WithCollection(gofont.Collection())), Accent{})
	tabs := []Tab{{Label: "Files"}, {Label: "A long session title that does not fit in its tab", Close: true}}
	for _, room := range []int{1000, 100} {
		gtx := layout.Context{Ops: new(op.Ops), Constraints: layout.Constraints{Max: image.Pt(room, 28)}}
		ts := &Tabs{}
		th.TabRow(gtx, ts, tabs, 0)
		if xs := ts.xs; len(xs) != 4 || xs[1]-xs[0] > 100 || xs[3]-xs[2] > int(tabWidest+SpaceXXS) || xs[3]-xs[2] < 180 {
			t.Fatalf("a row of %d: %v", room, xs)
		}
	}
}

// A picked tab that is cut at the row's start scrolls back into view.
func TestTabPickedInView(t *testing.T) {
	th := New(false, text.NewShaper(text.WithCollection(gofont.Collection())), Accent{})
	ts, tabs := &Tabs{}, []Tab{{Label: "Changes 3"}, {Label: "Tasks 2/4"}, {Label: "server.go"}, {Label: "titlebar.go"}}
	row := func(picked int) {
		for range 4 {
			th.TabRow(layout.Context{Ops: new(op.Ops), Constraints: layout.Constraints{Max: image.Pt(200, 28)}}, ts, tabs, picked)
		}
	}
	row(1)
	ts.list.Position.First, ts.list.Position.Offset = 0, 20
	row(0)
	if ts.list.Position.Offset != 0 {
		t.Fatal("the picked tab is cut", ts.list.Position)
	}
}

// Tabs work the same side by side and from the top down: where they are, what is
// clicked and closed, where a dragged one goes, and how the picked one comes into view.
func TestTabsUpright(t *testing.T) {
	for _, upright := range []bool{false, true} {
		th, ts, picked, closed := New(true, NewShaper(), Accent{}), &Tabs{Upright: upright}, 0, -1
		tabs := []Tab{{Label: "a.go", Title: "The first"}, {Label: "b.go", Close: true}, {Label: "c.go"}, {Label: "d.go"}}
		dragged, dropped, place := -1, false, -1
		room := image.Pt(400, 28)
		if upright {
			room = image.Pt(200, 400)
		}
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
			if i := ts.Clicked(gtx, len(tabs)); i >= 0 {
				picked = i
			}
			if i := ts.Closed(gtx, len(tabs)); i >= 0 {
				closed = i
			}
			if i, drop := ts.Drag(gtx, th); i >= 0 {
				dragged, dropped, place = i, drop, ts.Place()
			}
			return offsetBy(gtx, image.Pt(50, 130), func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max = room
				return th.TabRow(gtx, ts, tabs, picked)
			})
		}}
		for range 3 {
			s.frame()
		}
		id := fmt.Sprintf("upright %v", upright)
		at := func(i int) f32.Point { // the middle of a tab in the window
			return layout.FPt(ts.pt((ts.xs[2*i]+ts.xs[2*i+1])/2, 14).Add(image.Pt(50, 130)))
		}
		h := int(SmallHeight + SpaceXXS) // of an upright one
		if upright && !slices.Equal(ts.xs, []int{0, h, h, 2 * h, 2 * h, 3 * h, 3 * h, 4 * h}) {
			t.Fatalf("%s: they are at %v", id, ts.xs)
		}
		s.press(at(2))
		if picked != 2 {
			t.Errorf("%s: a click on c.go picks %d", id, picked)
		}
		x := image.Pt(ts.xs[3]-12, 14) // the X at the end of b.go
		if upright {
			x = image.Pt(200-12, h*3/2)
			s.press(f32.Pt(200, float32(130+h*3/2))) // far from its name
			if picked != 1 {
				t.Errorf("%s: a click beside the name picks %d", id, picked)
			}
		}
		s.press(layout.FPt(x.Add(image.Pt(50, 130))))
		if closed != 1 {
			t.Errorf("%s: the X closes %d", id, closed)
		}
		for i := range tabs {
			if got := ts.At(ts.along(at(i).Round())); got != i {
				t.Errorf("%s: At finds %d at tab %d", id, got, i)
			}
		}

		s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at(0)})
		for range 4 {
			s.frame()
		}
		if box := th.l.tipBox; !th.l.tipSeen || upright != (box.Min.X >= 50+200) {
			t.Errorf("%s: the title of a.go shows %v, at %v", id, th.l.tipSeen, box)
		}

		from, to := at(0), at(2).Add(layout.FPt(ts.pt(4, 0)))
		for _, e := range []pointer.Event{{Kind: pointer.Move, Position: from}, {Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: from},
			{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: from.Add(to).Mul(.5)}, {Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: to}} {
			e.Source = pointer.Mouse
			s.r.Queue(e)
			s.frame()
			s.frame()
		}
		if !ts.Lifted() || dragged != 0 || dropped || place != 3 {
			t.Errorf("%s: a.go dragged onto c.go: lifted %v, tab %d, dropped %v, before %d", id, ts.Lifted(), dragged, dropped, place)
		}
		s.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: to})
		s.frame()
		if !dropped {
			t.Errorf("%s: it was not dropped", id)
		}

		picked = 0
		s.frame()
		if upright {
			room.Y = 2*h + 5 // for two of them
		} else {
			room.X = ts.xs[3]
		}
		picked = 3
		for range 5 {
			s.frame()
		}
		if n := len(ts.xs); ts.first+n/2 != 4 || ts.xs[n-1] > ts.along(room) || !ts.Overflow() {
			t.Errorf("%s: with less room the tabs from %d are at %v in %d", id, ts.first, ts.xs, ts.along(room))
		}
	}
}

// The choices of a SegmentedUpright are under each other and as wide as the longest.
func TestSegmentedUpright(t *testing.T) {
	th, picked := New(true, NewShaper(), Accent{}), 0
	var bs [3]widget.Clickable
	size := image.Point{}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		for i := range bs {
			if bs[i].Clicked(gtx) {
				picked = i
			}
		}
		d := th.SegmentedUpright(gtx, []*widget.Clickable{&bs[0], &bs[1], &bs[2]}, []string{"Day", "A longer one", "Week"}, []string{"One day", "", ""}, picked)
		size = d.Size
		return d
	}}
	s.frame()
	s.frame()
	if size.Y != 3*int(ControlHeight-2*SpaceXXS)+2*int(SpaceXXS) || size.X < 80 || size.X > 160 {
		t.Fatalf("it is %v large", size)
	}
	s.press(f32.Pt(float32(size.X-6), float32(size.Y-10))) // the last, far from its short name
	if picked != 2 {
		t.Errorf("a click picks %d", picked)
	}
	s.keys(key.NameTab, key.NameDownArrow)
	if picked != 0 {
		t.Errorf("Down from the last picks %d", picked)
	}
	if th.l.tip != "One day" || th.l.tipBox.Min.X < size.X-int(SpaceS) {
		t.Errorf("the title %q is at %v, and covers the choices", th.l.tip, th.l.tipBox)
	}
}
