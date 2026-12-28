package fluent

import (
	"image"
	"testing"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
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
		if xs := ts.xs; len(xs) != 4 || xs[1]-xs[0] > 100 || xs[3]-xs[2] > int(tabWidest+tabGap) || xs[3]-xs[2] < 180 {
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
