package rime

import (
	"image"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Dialog asks one question over the whole window. While it is open nothing
// else takes a click, and Tab stays in it; Esc and a click beside it cancel.
// Then the keys go back to what had them. One can open over another.
type Dialog struct {
	Title, Text string
	Action      string    // the button that does it, a verb: "Delete 3 runs"; "" for a dialog with only an X
	Other       string    // a second way out, at the left: "Don't save"; "" for none
	Danger      bool      // it cannot be undone: a red button, and Enter does not press it
	Message     bool      // there is nothing to decide: Action is its only button
	Width       unit.Dp   // 0 for that of a question
	Focus       event.Tag // what has the keys when it opens, such as the editor of a field in it; nil for none
	Open        bool

	yes, other, no, scrim widget.Clickable
	shown                 bool // it has the keys
	fence                 fence
	back                  event.Tag // what had the keys before
	since                 time.Time
}

// Answer is how a Dialog was closed.
type Answer int

const (
	Unanswered Answer = iota // still open, or not open at all
	Agreed                   // its Action was taken
	TookOther                // its Other was
	Cancelled
)

// Show opens it.
func (d *Dialog) Show() { d.Open, d.shown = true, false }

// Dialog lays out d, last in the window, with w under its text if it is not
// nil. The answer is there in the frame it is given.
func (th *Theme) Dialog(gtx layout.Context, d *Dialog, w layout.Widget) Answer {
	if !d.Open {
		return Unanswered
	}
	if !d.shown {
		d.shown, d.since, d.back = true, gtx.Now, th.had(gtx)
		focus := event.Tag(d)
		if d.Focus != nil {
			focus = d.Focus
		}
		gtx.Execute(key.FocusCmd{Tag: focus})
	}
	if a := d.answer(gtx, !th.onTop(d) || th.MenuOpen()); a != Unanswered {
		d.Open = false
		th.giveBack(gtx, d.back)
		return a
	}
	th.l.last = d
	size := gtx.Constraints.Max
	g := gtx
	g.Constraints = layout.Exact(size)
	d.scrim.Layout(g, func(gtx layout.Context) layout.Dimensions {
		th.scrim(gtx)
		return layout.Dimensions{Size: size}
	})
	last := &d.yes
	if d.Action == "" {
		last = &d.no
	}
	defer d.fence.open(gtx, d, last)()
	middle(gtx, func(gtx layout.Context) layout.Dimensions {
		width := d.Width
		if width == 0 {
			width = dialogWide
		}
		gtx.Constraints.Max = image.Pt(min(size.X-gtx.Dp(2*windowRoom), gtx.Dp(width)), size.Y-gtx.Dp(2*windowRoom))
		return Appear(gtx, d.since, func(gtx layout.Context) layout.Dimensions { return th.dialogCard(gtx, d, w) })
	})
	return Unanswered
}

// answer takes the clicks and keys that close d. Esc closes what is open over
// it first.
func (d *Dialog) answer(gtx layout.Context, over bool) Answer {
	a := Unanswered
	switch {
	case d.yes.Clicked(gtx):
		a = Agreed
	case d.other.Clicked(gtx):
		a = TookOther
	case d.no.Clicked(gtx), d.scrim.Clicked(gtx):
		a = Cancelled
	}
	filters := []event.Filter{key.FocusFilter{Target: d}, key.Filter{Focus: d, Name: key.NameReturn}}
	if !over {
		filters = append(filters, key.Filter{Name: key.NameEscape})
	}
	if d.Focus != nil {
		filters = append(filters, key.Filter{Focus: d.Focus, Name: key.NameReturn})
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return a
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		if e.Name == key.NameEscape {
			a = Cancelled
		} else if d.Action != "" && !d.Danger {
			a = Agreed
		}
	}
}

// fence keeps Tab in what lies over the window. It is a stop before it and
// one after it, which send the keys back in at the other end.
type fence struct{ before, after bool }

// open starts what is in the fence, whose first and last stops these are, and
// returns what ends it.
func (f *fence) open(gtx layout.Context, first, last event.Tag) func() {
	for _, end := range []struct{ at, to event.Tag }{{&f.before, last}, {&f.after, first}} {
		for {
			ev, ok := gtx.Event(key.FocusFilter{Target: end.at})
			if !ok {
				break
			}
			if e, ok := ev.(key.FocusEvent); ok && e.Focus {
				gtx.Execute(key.FocusCmd{Tag: end.to})
			}
		}
	}
	stop := func(tag event.Tag) {
		defer clip.Rect{}.Push(gtx.Ops).Pop() // takes no clicks
		event.Op(gtx.Ops, tag)
	}
	stop(&f.before)
	return func() { stop(&f.after) }
}

func (th *Theme) dialogCard(gtx layout.Context, d *Dialog, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	size := layout.UniformInset(SpaceXL).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
		kids := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.dialogHead(gtx, d) })}
		if w != nil {
			kids = append(kids, layout.Rigid(layout.Spacer{Height: SpaceL}.Layout), layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = 0
				return w(gtx)
			}))
		}
		if d.Action != "" {
			kids = append(kids, layout.Rigid(layout.Spacer{Height: SpaceXL}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.dialogButtons(gtx, d) }))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	}).Size
	call := m.Stop()
	th.Frost(gtx, size, RadiusX)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, d) // takes the clicks beside its buttons, and the keys
	call.Add(gtx.Ops)
	if d.Action == "" { // after what is in it, so Tab gets to the X last
		defer op.Offset(image.Pt(size.X-gtx.Dp(SpaceXL+SmallHeight), gtx.Dp(SpaceXL))).Push(gtx.Ops).Pop()
		gtx.Constraints.Min = image.Point{}
		th.SmallIconButton(gtx, &d.no, "dismiss", "Close", true)
	}
	return layout.Dimensions{Size: size}
}

func (th *Theme) dialogHead(gtx layout.Context, d *Dialog) layout.Dimensions {
	in := layout.Inset{}
	if d.Action == "" {
		in.Right = SmallHeight // for the X
	}
	return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		kids := []layout.FlexChild{layout.Rigid(th.Strong(Subtitle, th.Fg1, d.Title).Layout)}
		if d.Text != "" {
			kids = append(kids, layout.Rigid(layout.Spacer{Height: SpaceSNudge}.Layout), layout.Rigid(th.Text(Body, th.Fg2, d.Text).Layout))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	})
}

func (th *Theme) dialogButtons(gtx layout.Context, d *Dialog) layout.Dimensions {
	kind := Primary
	if d.Danger {
		kind = Danger
	}
	var kids []layout.FlexChild
	button := func(c *widget.Clickable, k Kind, label string) {
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return th.Button(gtx, c, k, "", label)
		}))
	}
	if d.Other != "" {
		button(&d.other, Standard, d.Other)
	}
	kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} }))
	if !d.Message {
		button(&d.no, Standard, "Cancel")
		kids = append(kids, layout.Rigid(layout.Spacer{Width: SpaceS}.Layout))
	}
	button(&d.yes, kind, d.Action)
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
}
