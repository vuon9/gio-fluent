package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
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

// What closes a dialog, and what the window behind it hears.
func TestDialogCloses(t *testing.T) {
	click := func(s *window, d *Dialog, t *testing.T) { s.press(f32.Pt(20, 15)) }
	esc := func(s *window, d *Dialog, t *testing.T) { s.keys(key.NameEscape) }
	cancel := func(s *window, d *Dialog, t *testing.T) { s.clickText(t, "Cancel") }
	for _, tt := range []struct {
		id     string
		d      Dialog
		do     func(s *window, d *Dialog, t *testing.T)
		want   Answer
		clicks int // on the button behind it
	}{
		{"danger: a click beside it", Dialog{Danger: true}, click, Unanswered, 0},
		{"danger: Esc", Dialog{Danger: true}, esc, Cancelled, 0},
		{"danger: Cancel", Dialog{Danger: true}, cancel, Cancelled, 0},
		{"a click beside it", Dialog{}, click, Cancelled, 0},
		{"stay: a click beside it", Dialog{Stay: true}, click, Unanswered, 0},
		{"stay: Esc", Dialog{Stay: true}, esc, Cancelled, 0},
		{"beside: a click on the window", Dialog{Beside: true}, click, Unanswered, 1},
		{"beside: Esc in it", Dialog{Beside: true}, esc, Cancelled, 0},
		{"beside: Esc in the window", Dialog{Beside: true}, func(s *window, d *Dialog, t *testing.T) {
			s.r.Source().Execute(key.FocusCmd{Tag: d.back})
			s.frame()
			s.frame()
			s.keys(key.NameEscape)
		}, Unanswered, 0},
		{"beside: Enter in it", Dialog{Beside: true}, func(s *window, d *Dialog, t *testing.T) { s.keys(key.NameReturn) }, Agreed, 0},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, behind, clicks, d, got := New(true, NewShaper(), Accent{}), new(widget.Clickable), 0, tt.d, Unanswered
			d.Title, d.Action = "Delete it?", "Delete"
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				if behind.Clicked(gtx) {
					clicks++
				}
				th.Button(gtx, behind, Standard, "", "Behind")
				gtx.Constraints.Min = gtx.Constraints.Max
				if a := th.Dialog(gtx, &d, nil); a != Unanswered {
					got = a
				}
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}}
			s.frame()
			s.r.Source().Execute(key.FocusCmd{Tag: behind})
			s.frame()
			d.Show()
			s.frame()
			s.frame()
			tt.do(s, &d, t)
			s.frame()
			s.frame()
			if got != tt.want || d.Open != (tt.want == Unanswered) || clicks != tt.clicks {
				t.Errorf("answer %v, open %v, %d clicks behind it; want %v, %v, %d", got, d.Open, clicks, tt.want, tt.want == Unanswered, tt.clicks)
			}
			if back := s.r.Source().Focused(behind); got != Unanswered && !back {
				t.Error("the keys did not go back")
			}
		})
	}
}
