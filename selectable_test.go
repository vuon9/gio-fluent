package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// bounds is where the text is in the window.
func (s *window) bounds(t *testing.T, text string) image.Rectangle {
	t.Helper()
	for _, n := range s.r.AppendSemantics(nil) {
		if n.Desc.Label == text {
			return n.Desc.Bounds
		}
	}
	t.Fatalf("nothing says %q", text)
	return image.Rectangle{}
}

// clicks presses n times at one place, with no time between.
func (s *window) clicks(at f32.Point, n int) {
	for range n {
		for _, k := range []pointer.Kind{pointer.Press, pointer.Release} {
			s.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at})
		}
	}
	s.frame()
	s.frame()
}

// with is a click with another button, or with a key held down.
func (s *window) with(at f32.Point, b pointer.Buttons, mods key.Modifiers) {
	for _, e := range []pointer.Event{{Kind: pointer.Press, Buttons: b}, {Kind: pointer.Release}} {
		e.Source, e.Position, e.Modifiers, e.Time = pointer.Mouse, at, mods, time.Second // no double click
		s.r.Queue(e)
	}
	s.frame()
	s.frame()
}

// across is a drag over all of the text.
func (s *window) across(t *testing.T, text string) {
	t.Helper()
	b := s.bounds(t, text)
	s.drag(layout.FPt(b.Min.Add(image.Pt(1, 5))), layout.FPt(image.Pt(b.Max.X-1, b.Max.Y-5)))
	s.frame()
}

func (s *window) copied() string {
	s.r.Queue(key.Event{Name: "C", Modifiers: key.ModShortcut, State: key.Press})
	s.frame()
	_, got, _ := s.r.WriteClipboard()
	return string(got)
}

func TestSelectable(t *testing.T) {
	const one, two = "Hello brave world", "Another text"
	for _, tt := range []struct {
		id         string
		do         func(s *window)
		one, two   string // what is selected
		copied     string
		keysAtText bool
	}{
		{"a drag", func(s *window) { s.across(t, one) }, one, "", one, true},
		{"two clicks take a word", func(s *window) { s.clicks(layout.FPt(s.bounds(t, one).Min.Add(image.Pt(8, 5))), 2) }, "Hello", "", "Hello", true},
		{"three take the line", func(s *window) { s.clicks(layout.FPt(s.bounds(t, one).Min.Add(image.Pt(8, 5))), 3) }, one, "", one, true},
		{"one takes nothing", func(s *window) { s.clicks(layout.FPt(s.bounds(t, one).Min.Add(image.Pt(8, 5))), 1) }, "", "", "", true},
		{"a press beside it clears it", func(s *window) { s.across(t, one); s.press(f32.Pt(500, 400)) }, "", "", "", true},
		{"a drag in another one clears it", func(s *window) { s.across(t, one); s.across(t, two) }, "", two, two, true},
		{"Shift with a click goes on to there", func(s *window) {
			b := s.bounds(t, one)
			s.clicks(layout.FPt(b.Min.Add(image.Pt(1, 5))), 1)
			s.with(layout.FPt(image.Pt(b.Max.X-1, b.Max.Y-5)), pointer.ButtonPrimary, key.ModShift)
		}, one, "", one, true},
		{"a right click on it keeps it", func(s *window) {
			s.across(t, one)
			s.with(layout.FPt(s.bounds(t, one).Min.Add(image.Pt(8, 5))), pointer.ButtonSecondary, 0)
		}, one, "", one, true},
		{"Tab goes past it", func(s *window) { s.keys(key.NameTab, key.NameTab) }, "", "", "", false},
	} {
		th := New(true, NewShaper(), Accent{})
		var a, b Selectable
		var before, after widget.Clickable
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &before, Standard, "", "Before") }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Selectable(gtx, &a, th.Text(Body, th.Fg1, one)) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Selectable(gtx, &b, th.Text(Body, th.Fg1, two)) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &after, Standard, "", "After") }))
		}}
		s.frame()
		s.frame()
		tt.do(s)
		src := s.r.Source()
		if keys := src.Focused(&a.Selectable) || src.Focused(&b.Selectable); keys != tt.keysAtText || !keys && !src.Focused(&after) {
			t.Errorf("%s: the keys are at a text: %v, want %v", tt.id, keys, tt.keysAtText)
		}
		if a.SelectedText() != tt.one || b.SelectedText() != tt.two {
			t.Errorf("%s: %q and %q are selected, want %q and %q", tt.id, a.SelectedText(), b.SelectedText(), tt.one, tt.two)
		}
		if got := s.copied(); got != tt.copied {
			t.Errorf("%s: %q was copied, want %q", tt.id, got, tt.copied)
		}
	}
}

// A text takes the same room when it can be selected.
func TestSelectableSize(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	long := "A text that goes on in the next line when there is no more room for it in this one"
	cut := th.Text(Body, th.Fg1, long)
	cut.MaxLines = 2
	high := th.Text(Body+1, th.Fg1, long)
	high.LineHeightScale = 1.35
	for id, l := range map[string]material.LabelStyle{"short": th.Text(Body, th.Fg1, "Short"), "long": th.Text(Body, th.Fg1, long), "strong": th.Strong(Title, th.Fg1, long), "cut": cut, "high": high} {
		for _, c := range []layout.Constraints{{Max: image.Pt(200, 1000)}, {Min: image.Pt(200, 0), Max: image.Pt(200, 1000)}, {Min: image.Pt(100, 90), Max: image.Pt(600, 1000)}} {
			gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: c}
			if got, want := th.Selectable(gtx, new(Selectable), l), l.Layout(gtx); got != want {
				t.Errorf("%s in %v: %v, want %v", id, c, got, want)
			}
		}
	}
}

// The text of a dialog and of an alert can be selected, and the dialog still takes
// Enter and Esc.
func TestSelectableInDialog(t *testing.T) {
	for _, tt := range []struct {
		id     string
		danger bool
		key    key.Name
		want   Answer
	}{
		{"Enter", false, key.NameReturn, Agreed},
		{"Enter with Danger", true, key.NameReturn, Unanswered},
		{"Esc", false, key.NameEscape, Cancelled},
	} {
		for _, text := range []string{"Delete it?", "It is gone for good."} {
			th, d, got := New(true, NewShaper(), Accent{}), &Dialog{Title: "Delete it?", Text: "It is gone for good.", Action: "Delete", Danger: tt.danger, Open: true}, Unanswered
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				if a := th.Dialog(gtx, d, nil); a != Unanswered {
					got = a
				}
				return layout.Dimensions{}
			}}
			s.frame()
			s.frame()
			s.across(t, text)
			if !d.Open || s.copied() != text {
				t.Errorf("%s: %q was copied from the dialog, which is open: %v", tt.id, s.copied(), d.Open)
			}
			s.keys(tt.key)
			if got != tt.want {
				t.Errorf("%s with the keys at %q: the answer is %v, want %v", tt.id, text, got, tt.want)
			}
		}
	}

	th, a := New(true, NewShaper(), Accent{}), &Alert{Title: "The server did not answer", Text: "Error 503"}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions { d, _ := th.Alert(gtx, a); return d }}
	s.frame()
	s.frame()
	for _, text := range []string{a.Title, a.Text} {
		if s.across(t, text); s.copied() != text {
			t.Errorf("of the alert %q was copied, want %q", s.copied(), text)
		}
	}
}

// A drag in the text of a popover selects, and the popover stays.
func TestSelectableInPopover(t *testing.T) {
	th, p, sel := New(true, NewShaper(), Accent{}), &Popover{Through: true, Open: true}, new(Selectable)
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		return th.Popover(gtx, p, func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &p.Button, Standard, "", "Open") },
			func(gtx layout.Context) layout.Dimensions {
				return th.Selectable(gtx, sel, th.Text(Body, th.Fg1, "On a card"))
			})
	}}
	for range 3 {
		s.frame()
	}
	s.across(t, "On a card")
	if !p.Open || sel.SelectedText() != "On a card" {
		t.Errorf("it is open: %v, with %q selected", p.Open, sel.SelectedText())
	}
	s.keys(key.NameEscape)
	if p.Open {
		t.Error("Esc does not close it from there")
	}
}
