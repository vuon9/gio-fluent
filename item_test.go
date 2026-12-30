package rime

import (
	"image"
	"testing"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// The controls of an Item stay beside its text while there is room for both,
// and go under it when the text would get narrow.
func TestItemNarrow(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	control := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(160, 32)} }
	for _, tc := range []struct {
		name       string
		item       Item
		width      int
		under, fit bool // the controls are under the text; it is one row high
	}{
		{name: "room for both", item: Item{Name: "issue-tracker", About: "Connected as nora"}, width: 600, fit: true},
		{name: "narrow", item: Item{Name: "issue-tracker", About: "Connected as nora, checked today"}, width: 320, under: true},
		{name: "narrow, short text", item: Item{Name: "Theme"}, width: 320, fit: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.item.Ends = []layout.Widget{control}
			r, ops := new(input.Router), new(op.Ops)
			gtx := layout.Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(tc.width, 1000)}}
			d := th.Item(tc.item)(gtx)
			if d.Size.X != tc.width {
				t.Errorf("%d wide, not %d", d.Size.X, tc.width)
			}
			if tc.fit && d.Size.Y > int(twoLines)+2 || tc.under && d.Size.Y < int(twoLines)+32 {
				t.Errorf("%d high", d.Size.Y)
			}
		})
	}
}
