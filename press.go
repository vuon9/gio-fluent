package rime

import (
	"image"
	"image/color"
	"slices"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// press lays out w as the control c clicks. class says what it is to a
// screen reader, and name what it is called where its text does not.
// While the keys are on it, it shows a ring with corners of r.
func (th *Theme) press(gtx layout.Context, c *widget.Clickable, class semantic.ClassOp, name string, r unit.Dp, w layout.Widget) layout.Dimensions {
	if th.l.still {
		return showsOnly(gtx, c, class, name, w)
	}
	if !gtx.Enabled() {
		if gtx.Source.Focus() == c { // it cannot keep them, and gets them back when it works again
			th.l.held = c
		}
		d := showsOnly(gtx, c, class, name, w)
		if bar := th.l.bar; bar.offToo {
			gtx.Source = bar.source
			th.stopAt(gtx, fixedStop{c}, d, r)
		}
		return d
	}
	d := c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		class.Add(gtx.Ops)
		if name != "" {
			semantic.LabelOp(name).Add(gtx.Ops)
		}
		return w(gtx)
	})
	switch focus := gtx.Source.Focus(); {
	case focus == c:
		th.focusRing(gtx, d.Size, r)
	case focus == event.Tag(fixedStop{c}): // it is not read-only or disabled any more
		gtx.Execute(key.FocusCmd{Tag: c})
	case th.l.held == c:
		th.l.held = nil
		if focus == nil {
			gtx.Execute(key.FocusCmd{Tag: c})
		}
	}
	return d
}

// dim fades what is drawn until the func it returns is called, in a disabled
// gtx: for a control whose own colors do not say that it does nothing now.
func (th *Theme) dim(gtx layout.Context) func() {
	if gtx.Enabled() || th.l.dim || th.l.still { // or in something that is dim
		return func() {}
	}
	th.l.dim = true
	by := float32(.6)
	switch {
	case th.Window != (color.NRGBA{}) && !th.l.card: // macOS blends it with the window, by the numbers of the colors
		by = .45
	case th.Dark: // Gio blends light itself, so the same share of white is far stronger
		by = .22
	}
	fade := paint.PushOpacity(gtx.Ops, by)
	return func() {
		fade.Pop()
		th.l.dim = false
	}
}

// inCard says that what is laid out lies on a pane of its own over the window,
// until the func it returns is called.
func (th *Theme) inCard() func() {
	was := th.l.card
	th.l.card = true
	return func() { th.l.card = was }
}

// step is where the arrow keys go from at, one of n, by 1 or -1.
func (th *Theme) step(at, by, n int) int {
	if th.NoLoop {
		return min(max(at+by, 0), n-1)
	}
	return (at + by + n) % n
}

// Arrows makes bs, a few to choose from, one stop for Tab: the arrow keys go
// from one to the next and around, and Home and End to the first and the last.
// Tab comes in at the picked one, -1 for none. With pick, the one the keys go
// to is clicked too, as with radio buttons. It goes before bs are laid out, and
// returns the one the keys went to, or -1. Segmented, Chips and TabRow do it
// themselves. In a Toolbar, the arrow keys of the bar go to each of them.
func (th *Theme) Arrows(gtx layout.Context, bs []*widget.Clickable, picked int, pick bool) int {
	if !gtx.Enabled() || len(bs) == 0 {
		return -1
	}
	if th.l.bar.on {
		for _, b := range bs {
			b.SkipTab = false
		}
		return -1
	}
	to, at := -1, slices.IndexFunc(bs, func(b *widget.Clickable) bool { return gtx.Focused(b) })
	for at >= 0 {
		var filters []event.Filter
		for _, name := range []key.Name{key.NameLeftArrow, key.NameUpArrow, key.NameRightArrow, key.NameDownArrow, key.NameHome, key.NameEnd} {
			filters = append(filters, key.Filter{Focus: bs[at], Name: name})
		}
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		switch e.Name {
		case key.NameHome:
			to = 0
		case key.NameEnd:
			to = len(bs) - 1
		case key.NameLeftArrow, key.NameUpArrow:
			to = th.step(at, -1, len(bs))
		default:
			to = th.step(at, 1, len(bs))
		}
	}
	if to >= 0 {
		at = to
		gtx.Execute(key.FocusCmd{Tag: bs[to]})
		if pick && to != picked {
			th.l.keyed = bs[to]
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	stop := at
	if stop < 0 {
		stop = max(picked, 0)
	}
	for i, b := range bs {
		b.SkipTab = i != min(stop, len(bs)-1)
	}
	return to
}

// tap lays out w as something for the pointer alone, named for a screen
// reader: a day or an arrow, which the keys of the part around it do too, so
// that Tab does not stop at each.
func (th *Theme) tap(gtx layout.Context, c *gesture.Click, name string, picked bool, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	d := w(gtx)
	call := m.Stop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	semantic.Button.Add(gtx.Ops)
	semantic.LabelOp(name).Add(gtx.Ops)
	semantic.SelectedOp(picked).Add(gtx.Ops)
	c.Add(gtx.Ops)
	call.Add(gtx.Ops)
	return d
}

// tapped says whether c was clicked.
func tapped(gtx layout.Context, c *gesture.Click) bool {
	for {
		e, ok := c.Update(gtx.Source)
		if !ok || e.Kind == gesture.KindClick {
			return ok
		}
	}
}

// focusRing is a soft band in the accent color around a control of size, as on
// macOS. It lies on the control's edge, so that nothing shows between the two.
// In a table or a row of tabs, which would cut it, it is an innerRing.
func (th *Theme) focusRing(gtx layout.Context, size image.Point, r unit.Dp) {
	if th.l.tight {
		th.innerRing(gtx, size, r)
		return
	}
	px := gtx.Dp(ringOut)
	defer op.Offset(image.Pt(-px, -px)).Push(gtx.Ops).Pop()
	paint.FillShape(gtx.Ops, th.ringColor(), ring(gtx, size.Add(image.Pt(2*px, 2*px)), r+ringOut, ringWide))
}

// innerRing is a focusRing that stays inside, where there is no room around it.
func (th *Theme) innerRing(gtx layout.Context, size image.Point, r unit.Dp) {
	paint.FillShape(gtx.Ops, th.ringColor(), ring(gtx, size, r, focusLine))
}

func (th *Theme) ringColor() color.NRGBA {
	if th.Dark {
		return mix(th.Brand, white, 50)
	}
	return alpha(th.Brand, 0xd8)
}

// tight makes the focus rings inner ones until the func it returns is called.
func (th *Theme) tight() func() {
	th.l.tight = true
	return func() { th.l.tight = false }
}
