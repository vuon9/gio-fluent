package rime

import (
	"image"

	"gioui.org/io/semantic"
	"gioui.org/layout"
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

// focusRing is a strong line at the edge of a control of size. It stays
// inside, since a list or a row of tabs cuts what goes past the control.
func (th *Theme) focusRing(gtx layout.Context, size image.Point, r unit.Dp) {
	paint.FillShape(gtx.Ops, th.Fg1, ring(gtx, size, r, 2))
}
