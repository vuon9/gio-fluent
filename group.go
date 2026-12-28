package rime

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// Group is a list of settings or facts on one surface, under its title:
// rows, such as those of Setting, with a line between two.
func (th *Theme) Group(gtx layout.Context, title string, rows ...layout.Widget) layout.Dimensions {
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	kids := make([]layout.FlexChild, 0, 2*len(rows))
	for i, w := range rows {
		if i > 0 {
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) }))
		}
		kids = append(kids, layout.Rigid(w))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if title == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Left: 4, Bottom: 8}.Layout(gtx, th.Strong(Body, th.Fg1, title).Layout)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Panel(gtx, th.Bg1, th.Stroke2, RadiusL, layout.Inset{}, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			})
		}))
}

// Setting is a row of a Group: a name, what it is about, and its control at
// the right end.
func (th *Theme) Setting(name, about string, control layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return atLeast(gtx, 50, layout.Inset{Left: 16, Right: 12}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 7, Bottom: 8, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(th.Text(Body, th.Fg1, name).Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if about == "" {
									return layout.Dimensions{}
								}
								return th.Text(Caption, th.Fg3, about).Layout(gtx)
							}))
					})
				}),
				layout.Rigid(control))
		})
	}
}

// atLeast lays out w as wide as it can be, in the middle of at least h.
func atLeast(gtx layout.Context, h unit.Dp, in layout.Inset, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	m := op.Record(gtx.Ops)
	d := in.Layout(gtx, w)
	call := m.Stop()
	high := max(d.Size.Y, gtx.Dp(h))
	defer op.Offset(image.Pt(0, (high-d.Size.Y)/2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: image.Pt(d.Size.X, high)}
}

// Empty says that there is nothing here and what to do about it, in the
// middle of the room there is.
func (th *Theme) Empty(gtx layout.Context, icon, title, about string) layout.Dimensions {
	gtx.Constraints.Min = gtx.Constraints.Max
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 28, th.Fg3) }),
			layout.Rigid(layout.Spacer{Height: 10}.Layout),
			layout.Rigid(th.Strong(Body, th.Fg1, title).Layout),
			layout.Rigid(layout.Spacer{Height: 3}.Layout),
			layout.Rigid(th.Text(Body, th.Fg3, about).Layout))
	})
}

// Glass is a pane of the window with w on it: glass that the room behind the
// window shows through.
func (th *Theme) Glass(gtx layout.Context, w layout.Widget) layout.Dimensions {
	size := gtx.Constraints.Max
	gap := gtx.Dp(th.Gap()) // the shadow stays in it, off the panes beside this one
	around := clip.Rect{Min: image.Pt(-gap, -gap), Max: size.Add(image.Pt(gap, gap))}.Push(gtx.Ops)
	th.Under(gtx)
	around.Pop()
	th.SheetPane(gtx)
	in := Shape(gtx, size, th.Corner()).Push(gtx.Ops)
	g := gtx
	g.Constraints = layout.Exact(size)
	w(g)
	in.Pop()
	return layout.Dimensions{Size: size}
}

// scrim dims what a dialog is over.
func (th *Theme) scrim(gtx layout.Context) {
	c := alpha(black, 120)
	if !th.Dark {
		c = alpha(rgb(0x1b1b20), 90)
	}
	paint.Fill(gtx.Ops, c)
}

// middle draws w in the middle of the room there is.
func middle(gtx layout.Context, w layout.Widget) layout.Dimensions {
	max := gtx.Constraints.Max
	m := op.Record(gtx.Ops)
	gtx.Constraints.Min = image.Point{}
	d := w(gtx)
	call := m.Stop()
	defer op.Offset(max.Sub(d.Size).Div(2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: max}
}
