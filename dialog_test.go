package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// While a dialog or the palette is open, Tab and Shift-Tab go around what is
// in it, and never to what is behind it.
func TestKeysStay(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	var behind, inside Field
	d := &Dialog{Title: "Save?", Action: "Save", Other: "Don't save"}
	rename := &Dialog{Title: "Rename", Action: "Rename", Focus: &inside.Editor}
	wide := &Dialog{Title: "Pick one"}
	p := new(Palette)
	field := func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &inside) }
	for _, tc := range []struct {
		name  string
		show  func()
		draw  func(gtx layout.Context)
		stops []event.Tag // each is reached
	}{
		{"question", d.Show, func(gtx layout.Context) { th.Dialog(gtx, d, nil) }, []event.Tag{&d.other, &d.no, &d.yes}},
		{"with a field", rename.Show, func(gtx layout.Context) { th.Dialog(gtx, rename, field) }, []event.Tag{&inside.Editor, &rename.no, &rename.yes}},
		{"no action", wide.Show, func(gtx layout.Context) { th.Dialog(gtx, wide, field) }, []event.Tag{&inside.Editor, &wide.no}},
		{"palette", p.Show, func(gtx layout.Context) { th.Palette(gtx, p, []MenuItem{{Label: "Open"}, {Label: "Close"}}) }, []event.Tag{&p.search}},
	} {
		for dir, name := range map[key.FocusDirection]string{key.FocusForward: "Tab", key.FocusBackward: "Shift-Tab"} {
			t.Run(tc.name+", "+name, func(t *testing.T) {
				r, now := new(input.Router), time.Unix(1000, 0)
				frame := func() {
					now = now.Add(time.Second)
					ops := new(op.Ops)
					gtx := layout.Context{Ops: ops, Now: now, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(800, 600))}
					th.Begin(gtx)
					th.Field(gtx, &behind)
					tc.draw(gtx)
					th.End(gtx)
					r.Frame(ops)
				}
				tc.show()
				frame()
				frame()
				seen := map[event.Tag]bool{}
				for step := range 12 {
					r.MoveFocus(dir)
					frame()
					frame()
					if r.Source().Focused(&behind.Editor) {
						t.Fatalf("step %d went to the field behind", step+1)
					}
					for _, s := range tc.stops {
						seen[s] = seen[s] || r.Source().Focused(s)
					}
				}
				for i, s := range tc.stops {
					if !seen[s] {
						t.Errorf("stop %d was not reached", i+1)
					}
				}
			})
		}
	}
}
