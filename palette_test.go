package rime

import (
	"cmp"
	"image"
	"testing"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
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
