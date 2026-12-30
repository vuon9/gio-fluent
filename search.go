package rime

import (
	"cmp"
	"image"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Search is a search icon that opens into a field, where there is no room for a
// field all the time, such as in a Toolbar. Esc and the button at its end empty
// it and close it. It closes by itself when the person leaves it empty, and
// stays open with a text in it, so that they see what is searched.
//
// It opens away from the side it is held at: to the right in a row that starts
// at the left, and to the left in one at the right side, such as after a
// layout.Flexed.
type Search struct {
	Field
	Title string  // the tip of the icon, "Search" when it is empty
	Wide  unit.Dp // how wide it opens, 200 when it is 0
	Open  bool    // set it to open it from a shortcut

	icon, x  widget.Clickable
	was, had bool // open and with the keys, in the last frame
	wide     Ease // from 0 to 1
	box      image.Rectangle
}

// Search lays out s. Its Text is what is searched.
func (th *Theme) Search(gtx layout.Context, s *Search) layout.Dimensions {
	s.update(gtx, th)
	small := gtx.Dp(ControlHeight)
	full := max(min(gtx.Dp(cmp.Or(s.Wide, searchWide)), gtx.Constraints.Max.X), small)
	to := float32(0)
	if s.Open {
		to = 1
	}
	by := s.wide.Step(gtx, to, 50*time.Millisecond)
	size := image.Pt(small+int(by*float32(full-small)+.5), small)
	gtx.Constraints.Min = image.Point{}
	if !s.Open {
		if by > 0 {
			fade := paint.PushOpacity(gtx.Ops, by)
			Fill(gtx, size, RadiusC, th.Bg1)
			paint.FillShape(gtx.Ops, th.Stroke1, ring(gtx, size, RadiusC, 1))
			fade.Pop()
		}
		th.IconButton(gtx, &s.icon, Subtle, "search", cmp.Or(s.Title, "Search"), false)
		return layout.Dimensions{Size: size}
	}
	if gtx.Focused(&s.Editor) {
		th.l.list = true // it takes Esc
	}
	gtx.Constraints.Max.X = full
	if by == 1 {
		return th.Field(gtx, &s.Field)
	}
	m := op.Record(gtx.Ops)
	th.Field(gtx, &s.Field)
	field := m.Stop()
	part := Shape(gtx, size, RadiusC).Push(gtx.Ops)
	field.Add(gtx.Ops)
	part.Pop()
	paint.FillShape(gtx.Ops, th.BrandFg, ring(gtx, size, RadiusC, focusLine))
	return layout.Dimensions{Size: size}
}

func (s *Search) update(gtx layout.Context, th *Theme) {
	s.Icon, s.Hint, s.lead = "search", cmp.Or(s.Hint, "Search"), (ControlHeight-icon16)/2 // where the icon is when it is closed
	if s.icon.Clicked(gtx) || s.Text() != "" {
		s.Open = true
	}
	if s.Open && !s.was {
		s.take = true
	}
	focused := gtx.Focused(&s.Editor)
	shut := s.x.Clicked(gtx)
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &s.Editor, Name: key.NameEscape})
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			shut = true
		}
	}
	switch left := s.had && !focused || th.l.press && !th.l.ptr.In(s.box); {
	case !s.Open || !s.was:
	case shut:
		s.Editor.SetText("")
		s.Open = false
		th.giveBack(gtx, &s.icon)
	case left && s.Text() == "":
		s.Open = false
	}
	s.was, s.had = s.Open, focused
	s.end = func(gtx layout.Context, box image.Point, r unit.Dp) {
		th.fieldButton(gtx, &s.x, box, r, "dismiss", "Close the search", false)
	}
	s.under = func(gtx layout.Context, box, org image.Point) {
		if gtx.Focused(&s.Editor) {
			s.box = image.Rectangle{Max: box}.Add(org)
		}
	}
}
