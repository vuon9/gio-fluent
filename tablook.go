package rime

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// TitleBar is the header of a pane, a title or a row of tabs: the pane's
// own color, TitleBarHeight high with a line under it, lead taking what acts leave.
// The first one beside a SideColumn that is folded has the button that opens it.
// It has no room of its own under the line: give what follows an Inset.
func (th *Theme) TitleBar(gtx layout.Context, lead layout.Widget, acts ...layout.FlexChild) layout.Dimensions {
	h, w := gtx.Dp(TitleBarHeight), gtx.Constraints.Max.X
	paint.FillShape(gtx.Ops, th.Stroke2, clip.Rect{Min: image.Pt(0, h), Max: image.Pt(w, h+gtx.Dp(1))}.Op())
	in := layout.Inset{Left: SpaceXL, Right: SpaceM}
	var kids []layout.FlexChild
	if s := th.l.side; s != nil { // it is the first one beside a SideColumn
		th.l.side, in.Left = nil, SpaceM
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return th.sideButton(gtx, s)
		}), layout.Rigid(layout.Spacer{Width: SpaceS}.Layout))
	}
	in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = 0, h
		kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			d := lead(gtx)
			d.Size.X = gtx.Constraints.Max.X
			return d
		}))
		m := op.Record(gtx.Ops)
		d := layout.Flex{Alignment: layout.Middle}.Layout(gtx, append(kids, acts...)...)
		call := m.Stop()
		defer op.Offset(image.Pt(0, (h-d.Size.Y)/2)).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
		return d
	})
	return layout.Dimensions{Size: image.Pt(w, h+gtx.Dp(1))}
}

// Clear is no color: a row that lets its panel's background show.
var Clear color.NRGBA

func alpha(c color.NRGBA, a uint8) color.NRGBA { c.A = a; return c }

var white, black = color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{A: 255}
