package rime

import (
	"image"

	"gioui.org/gesture"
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
	d := c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		class.Add(gtx.Ops)
		if name != "" {
			semantic.LabelOp(name).Add(gtx.Ops)
		}
		return w(gtx)
	})
	if gtx.Focused(c) {
		th.focusRing(gtx, d.Size, r)
	}
	return d
}

// dim fades what is drawn until the func it returns is called, in a disabled
// gtx: for a control whose own colors do not say that it does nothing now.
func (th *Theme) dim(gtx layout.Context) func() {
	if gtx.Enabled() {
		return func() {}
	}
	by := float32(.6)
	if th.Dark { // Gio blends light itself, so the same share of white is far stronger
		by = .22
	}
	return paint.PushOpacity(gtx.Ops, by).Pop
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

// focusRing is a strong line at the edge of a control of size. It stays
// inside, since a list or a row of tabs cuts what goes past the control.
func (th *Theme) focusRing(gtx layout.Context, size image.Point, r unit.Dp) {
	paint.FillShape(gtx.Ops, th.Fg1, ring(gtx, size, r, 2))
}
