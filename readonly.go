package rime

import (
	"image/color"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// ReadOnly lays out w, one control or a whole form, with the controls in it
// read-only: they show what they are set to, in full strength, and nothing
// changes that. Tab still goes to them, and the text of a field can be selected
// and copied. Buttons and menus that are not a Field work as before.
//
// In a disabled gtx a control is dim, and Tab goes past it.
func (th *Theme) ReadOnly(gtx layout.Context, w layout.Widget) layout.Dimensions {
	was := th.l.fixed
	th.l.fixed = true
	d := w(gtx)
	th.l.fixed = was
	return d
}

// fixedStop is where Tab stops at a read-only control, or the arrow keys at a
// disabled one in a Toolbar, in place of tag.
type fixedStop struct{ tag event.Tag }

// asFixed lays out a control in a ReadOnly: as w does in a disabled gtx, where
// it takes nothing, but not dim. Its focus ring has corners of r.
func (th *Theme) asFixed(gtx layout.Context, tag event.Tag, r unit.Dp, w layout.Widget) layout.Dimensions {
	th.l.fixed, th.l.still = false, true
	d := w(gtx.Disabled())
	th.l.fixed, th.l.still = true, false
	if c, ok := tag.(*widget.Clickable); ok && c.SkipTab || !gtx.Enabled() { // Arrows makes a few to choose from one stop
		return d
	}
	th.stopAt(gtx, fixedStop{tag}, d, r)
	return d
}

// stopAt makes a control of the size d take the keys at stop.
func (th *Theme) stopAt(gtx layout.Context, stop fixedStop, d layout.Dimensions, r unit.Dp) {
	for {
		if _, ok := gtx.Event(key.FocusFilter{Target: stop}); !ok {
			break
		}
	}
	switch gtx.Source.Focus() {
	case stop:
		m := op.Record(gtx.Ops)
		th.focusRing(gtx, d.Size, r)
		if ring := m.Stop(); th.l.dim { // the ring is not
			op.Defer(gtx.Ops, ring)
		} else {
			ring.Add(gtx.Ops)
		}
	case stop.tag: // it had the keys before
		gtx.Execute(key.FocusCmd{Tag: stop})
	}
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, stop)
}

// showsOnly is what press lays out for a control that is read-only or disabled. It
// does not add the Clickable, whose clicks an app may ask for in a gtx of its own.
// It still takes the clicks from what is behind it.
func showsOnly(gtx layout.Context, c *widget.Clickable, class semantic.ClassOp, name string, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	d := w(gtx)
	call := m.Stop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	class.Add(gtx.Ops)
	semantic.EnabledOp(false).Add(gtx.Ops)
	if name != "" {
		semantic.LabelOp(name).Add(gtx.Ops)
	}
	event.Op(gtx.Ops, dead{c})
	call.Add(gtx.Ops)
	return d
}

// dead takes the clicks on what c is of, for nothing.
type dead struct{ c *widget.Clickable }

// off says whether a control looks disabled in gtx.
func (th *Theme) off(gtx layout.Context) bool { return !gtx.Enabled() && !th.l.still }

// onFill is the fill of what is on, which is gray when it is read-only.
func (th *Theme) onFill() color.NRGBA {
	if th.l.still {
		return rgb(0x70707a)
	}
	return th.Brand
}

// shell draws the box of a control with bg around w. That of a read-only one is
// a line, with no fill.
func (th *Theme) shell(gtx layout.Context, bg color.NRGBA, w func(bg color.NRGBA) layout.Dimensions) layout.Dimensions {
	if !th.l.still {
		return w(bg)
	}
	d := w(transparent)
	Border(gtx, d.Size, RadiusC, th.Stroke1)
	return d
}
