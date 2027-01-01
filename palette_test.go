package rime

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// In each size a row holds its name and all of its hint, with room around them.
func TestFoundRowsHoldHints(t *testing.T) {
	defer SetSize(picked.size)
	items := []MenuItem{{Label: "Mia Lund", Hint: "Sales"}, {Label: "Sam Okafor"},
		{Label: "Wim Moss", Hint: "Answers the phone in the morning, and writes to the people who asked for a visit in the afternoon, in all of the offices"}}
	for _, size := range AllSizes {
		t.Run(cmp.Or(string(size), "roomy"), func(t *testing.T) {
			SetSize(size)
			at := newAutoTest(Autocomplete{OnClick: true})
			at.items = items
			at.click(t, "City")
			at.frame()
			ct := newComboTest(Combobox{})
			ct.items = items
			ct.focus(&ct.c.Field)
			ct.keys(key.NameDownArrow)
			ct.frame()
			p := new(Palette)
			p.Show()
			pt := &window{th: New(true, NewShaper(), Accent{})}
			pt.w = func(gtx layout.Context) layout.Dimensions {
				pt.th.Palette(gtx, p, items)
				return layout.Dimensions{}
			}
			pt.frame()
			pt.frame()
			for _, part := range []struct {
				name string
				w    *window
			}{{"Combobox", ct.window}, {"Autocomplete", at.window}, {"Palette", pt}} {
				for _, it := range items {
					want := int(RowHeight)
					if it.Hint != "" {
						gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(200, 600)}}
						want = max(want, part.w.th.menuText(gtx, it, part.w.th.Fg1).Size.Y+2*int(SpaceS))
					}
					if got := foundRow(part.w, it.Label); got != want {
						t.Errorf("%s: the row of %s is %d high, want %d", part.name, it.Label, got, want)
					}
				}
			}
		})
	}
}

// foundRow is how high the row with this name is, or 0 when there is none.
func foundRow(w *window, name string) int {
	for _, n := range w.r.AppendSemantics(nil) {
		for _, k := range n.Children {
			if k.Desc.Label == name {
				return n.Desc.Bounds.Dy()
			}
		}
	}
	return 0
}

// The card is as high as what it found, up to what there is room for.
func TestPaletteHeight(t *testing.T) {
	defer SetSize(picked.size)
	items := []MenuItem{{Label: "Apple"}, {Label: "Apricot"}, {Label: "Avocado"}}
	for range 40 {
		items = append(items, MenuItem{Label: "Berry"})
	}
	for _, size := range AllSizes {
		t.Run(cmp.Or(string(size), "roomy"), func(t *testing.T) {
			SetSize(size)
			p := new(Palette)
			p.Show()
			w := &window{th: New(true, NewShaper(), Accent{}), now: time.Date(2027, 3, 11, 10, 20, 0, 0, time.UTC)}
			w.w = func(gtx layout.Context) layout.Dimensions {
				w.th.Palette(gtx, p, items)
				return layout.Dimensions{}
			}
			high := func(typed string) int {
				p.search.SetText(typed)
				for range 60 { // it glides there
					w.now = w.now.Add(16 * time.Millisecond)
					w.frame()
				}
				return int(p.high.V)
			}
			w.frame()
			most := int(p.high.V)
			one := high("apple")
			for _, tc := range []struct {
				typed string
				want  int
			}{{"ap", one + int(RowHeight)}, {"a", one + 2*int(RowHeight)}, {"berry", most}, {"", most}, {"apple", one}} {
				if got := high(tc.typed); got != tc.want {
					t.Errorf("with %q it is %d high, want %d", tc.typed, got, tc.want)
				}
			}
			if most > int(paletteHigh) {
				t.Errorf("it opens %d high, over the most of %v", most, paletteHigh)
			}
		})
	}
}

// The wheel scrolls past the picked row, and picks what comes under the pointer
// when it can be. A key brings the picked one back into view.
func TestPaletteWheel(t *testing.T) {
	for _, tc := range []struct {
		name string
		off  bool // all but the first two
	}{{"rows that can be picked", false}, {"rows that can not", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var items []MenuItem
			for i := range 60 {
				items = append(items, MenuItem{Label: fmt.Sprint("Item ", i), Off: tc.off && i > 1})
			}
			p := new(Palette)
			p.Show()
			w := &window{th: New(true, NewShaper(), Accent{}), now: time.Date(2027, 3, 11, 10, 20, 0, 0, time.UTC)}
			w.w = func(gtx layout.Context) layout.Dimensions {
				w.th.Palette(gtx, p, items)
				return layout.Dimensions{}
			}
			send := func(kind pointer.Kind, by float32) {
				w.r.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Position: f32.Pt(400, 300), Scroll: f32.Pt(0, by)})
				for range 40 {
					w.now = w.now.Add(16 * time.Millisecond)
					w.frame()
				}
			}
			w.frame()
			send(pointer.Move, 0)
			for _, by := range []float32{300, 400, 300, -200} {
				was, before := p.list.Position, p.at
				send(pointer.Scroll, by)
				if got := (p.list.Position.First-was.First)*int(RowHeight) + p.list.Position.Offset - was.Offset; got != int(by) {
					t.Errorf("a turn of %v scrolls it by %d", by, got)
				}
				want := before
				if !tc.off {
					want = slices.IndexFunc(p.rows, func(c widget.Clickable) bool { return c.Hovered() })
				}
				if p.at != want {
					t.Errorf("after a turn of %v row %d is picked, want %d", by, p.at, want)
				}
			}
			at := p.at
			w.keys(key.NameDownArrow)
			if pos := p.list.Position; p.at != at+1 || p.at < pos.First || p.at >= pos.First+pos.Count {
				t.Errorf("a key picked row %d from %d, with rows %d to %d in view", p.at, at, pos.First, pos.First+pos.Count-1)
			}
		})
	}
}

func TestBest(t *testing.T) {
	var items []MenuItem
	for _, name := range []string{"Settings", "Color schemes", "Show the failed runs", "Send a test notification", "Theme: Dark", "Code colors: Tokyo Night"} {
		items = append(items, MenuItem{Label: name})
	}
	items = append(items, MenuItem{Label: "Look", Heading: true})
	for _, tc := range []struct {
		typed string
		want  []string
	}{
		{"set", []string{"Settings"}},
		{"clsc", []string{"Color schemes"}},
		{"shfail", []string{"Show the failed runs"}},
		{"drk", []string{"Theme: Dark"}},
		{"runs FAILED", []string{"Show the failed runs"}},
		{"te", []string{"Send a test notification"}},
		{"xyz", nil},
	} {
		var got []string
		for _, i := range best(items, tc.typed) {
			got = append(got, items[i].Label)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%q finds %q, want %q", tc.typed, got, tc.want)
		}
	}
	if got := best(items, " "); len(got) != len(items) {
		t.Errorf("with nothing typed there are %d of %d", len(got), len(items))
	}
}
