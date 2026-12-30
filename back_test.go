package rime

import (
	"testing"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
)

// pressed presses a key and lets it go.
func (s *window) pressed(names ...key.Name) {
	for _, n := range names {
		s.keys(n)
		s.r.Queue(key.Event{Name: n, State: key.Release})
		s.frame()
		s.frame()
	}
}

// What a popup is opened from has the keys again when it closes, in every way
// it can close.
func TestKeysGoBack(t *testing.T) {
	const enter, esc, down = key.NameReturn, key.NameEscape, key.NameDownArrow
	th := New(true, NewShaper(), Accent{})
	open := new(widget.Clickable)
	menu, date, color := &Menu{Title: "Edit"}, new(DatePicker), new(ColorPicker)
	dialog, palette, field := &Dialog{Title: "Save?", Action: "Save"}, new(Palette), new(Field)
	items := []MenuItem{{Label: "Rename"}, {Label: "Delete"}}
	under := func(w layout.Widget, over func(gtx layout.Context)) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			w(gtx)
			over(gtx)
			return layout.Dimensions{}
		}
	}
	button := func(show func()) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			if open.Clicked(gtx) {
				show()
			}
			return th.Button(gtx, open, Standard, "", "Open")
		}
	}
	ask := under(button(dialog.Show), func(gtx layout.Context) { th.Dialog(gtx, dialog, nil) })
	for _, tt := range []struct {
		id   string
		w    layout.Widget
		from event.Tag
		keys []key.Name
	}{
		{"a menu, with Esc", func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Menu(gtx, menu, "", "", items, false)
			return d
		}, &menu.button, []key.Name{enter, esc}},
		{"a menu, with a pick", func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Menu(gtx, menu, "", "", items, false)
			return d
		}, &menu.button, []key.Name{enter, down, enter}},
		{"a date picker, with Esc", func(gtx layout.Context) layout.Dimensions { d, _ := th.DatePicker(gtx, date); return d }, &date.cal.menu.button, []key.Name{enter, esc}},
		{"a date picker, with a pick", func(gtx layout.Context) layout.Dimensions { d, _ := th.DatePicker(gtx, date); return d }, &date.cal.menu.button, []key.Name{enter, enter}},
		{"a color picker", func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, color) }, &color.pop.menu.button, []key.Name{enter, esc}},
		{"a dialog, with Esc", ask, open, []key.Name{enter, esc}},
		{"a dialog, with Enter", ask, open, []key.Name{enter, enter}},
		{"a dialog a menu item opens", func(gtx layout.Context) layout.Dimensions {
			d, i := th.Menu(gtx, menu, "", "", items, false)
			if i >= 0 {
				dialog.Show()
			}
			th.Dialog(gtx, dialog, nil)
			return d
		}, &menu.button, []key.Name{enter, down, enter, esc}},
		{"the palette", under(button(palette.Show), func(gtx layout.Context) { th.Palette(gtx, palette, items) }), open, []key.Name{enter, esc}},
		{"a dialog over a field", under(func(gtx layout.Context) layout.Dimensions {
			for {
				ev, ok := gtx.Event(key.Filter{Name: "K", Required: key.ModShortcut})
				if !ok {
					return th.Field(gtx, field)
				}
				if e := ev.(key.Event); e.State == key.Press {
					dialog.Show()
				}
			}
		}, func(gtx layout.Context) { th.Dialog(gtx, dialog, nil) }), &field.Editor, []key.Name{"K", esc}},
	} {
		t.Run(tt.id, func(t *testing.T) {
			s := &window{th: th, w: tt.w}
			s.frame()
			s.r.Source().Execute(key.FocusCmd{Tag: tt.from})
			s.frame()
			s.frame()
			if !s.r.Source().Focused(tt.from) {
				t.Fatal("it cannot have the keys")
			}
			for i, n := range tt.keys {
				if n == "K" {
					s.r.Queue(key.Event{Name: n, Modifiers: key.ModShortcut, State: key.Press})
					s.frame()
					s.frame()
				} else {
					s.pressed(n)
				}
				if i == 0 && s.r.Source().Focused(tt.from) {
					t.Fatal("nothing opened")
				}
			}
			if !s.r.Source().Focused(tt.from) {
				t.Errorf("the keys are at %T", s.r.Source().Focus())
			}
		})
	}
}

// An app that sets Back has the keys there, wherever they were.
func TestBack(t *testing.T) {
	th, m, box := New(true, NewShaper(), Accent{}), new(Menu), new(Field)
	th.Back = &box.Editor
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		th.Field(gtx, box)
		d, _ := th.Menu(gtx, m, "", "Edit", []MenuItem{{Label: "Cut"}}, false)
		return d
	}}
	s.frame()
	s.r.Source().Execute(key.FocusCmd{Tag: &m.button})
	s.frame()
	s.frame()
	s.pressed(key.NameReturn, key.NameEscape)
	if m.Open || !s.r.Source().Focused(&box.Editor) {
		t.Errorf("open %v, the keys are at %T", m.Open, s.r.Source().Focus())
	}
}

// With a dialog over another, Esc closes the one on top, then the other, also
// when it is pressed twice at once.
func TestEscOnTop(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	a, b, p := &Dialog{Title: "A", Action: "Go"}, &Dialog{Title: "B", Action: "Go"}, new(Palette)
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		th.Dialog(gtx, a, nil)
		th.Dialog(gtx, b, nil)
		th.Palette(gtx, p, []MenuItem{{Label: "Open"}})
		return layout.Dimensions{}
	}}
	for _, show := range []func(){a.Show, b.Show, p.Show} {
		show()
		s.frame()
		s.frame()
	}
	for i, want := range [][3]bool{{true, true, false}, {true, false, false}, {false, false, false}} {
		s.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
		s.frame()
		if got := [3]bool{a.Open, b.Open, p.Open}; got != want {
			t.Fatalf("after Esc %d, A, B and the palette are open: %v, want %v", i+1, got, want)
		}
	}
}

// A button that is disabled while it has the keys gets them back when it works
// again, unless they went to another control.
func TestDisabledKeepsKeys(t *testing.T) {
	th, c, other, off := New(true, NewShaper(), Accent{}), new(widget.Clickable), new(widget.Clickable), false
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		g := gtx
		if off {
			g = gtx.Disabled()
		}
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(layout.Context) layout.Dimensions { return th.Button(g, c, Standard, "", "Save") }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, other, Standard, "", "Other") }))
	}}
	for _, tt := range []struct {
		id   string
		move bool // the keys, while it is disabled
		want event.Tag
	}{{"stays", false, c}, {"moved on", true, other}} {
		off = false
		s.frame()
		s.r.Source().Execute(key.FocusCmd{Tag: c})
		s.frame()
		off = true
		s.frame()
		s.frame()
		if tt.move {
			s.keys(key.NameTab)
		}
		off = false
		s.frame()
		s.frame()
		if got := s.r.Source().Focus(); got != tt.want {
			t.Errorf("%s: the keys are at %p, want %p", tt.id, got, tt.want)
		}
	}
}
