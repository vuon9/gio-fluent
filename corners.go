package rime

import (
	"image"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

// Corners is how round the app's corners are: "square", "subtle", "rounded" or
// "round". Set it with SetCorners. An app starts with rounded, which "" is too.
type Corners string

// AllCorners are the choices and their names, squarest first.
var (
	AllCorners  = []Corners{"square", "subtle", "", "round"}
	CornerNames = []string{"Square", "Subtle", "Rounded", "Round"}
)

// CornerTile is a pick of c: a picture of a pane's corner over its name.
func (th *Theme) CornerTile(gtx layout.Context, b *widget.Clickable, c Corners, name string, picked bool) layout.Dimensions {
	size := image.Pt(gtx.Dp(tileWide), gtx.Dp(tileHigh))
	edge, fg := th.Stroke2, th.Fg3
	if picked {
		edge, fg = th.BrandFg, th.Fg1
	}
	return th.press(gtx, b, semantic.RadioButton, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(picked).Add(gtx.Ops)
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				r := radii[c][3]
				bg := th.Bg2
				if b.Hovered() {
					bg = th.Hover
				}
				Fill(gtx, size, RadiusM, bg)
				in := Shape(gtx, size, RadiusM).Push(gtx.Ops)
				st := op.Offset(image.Pt(gtx.Dp(tileX), gtx.Dp(tileY))).Push(gtx.Ops)
				Fill(gtx, size.Mul(2), r, th.Bg1) // only its corner shows
				Border(gtx, size.Mul(2), r, th.Fg3)
				st.Pop()
				in.Pop()
				Border(gtx, size, RadiusM, edge)
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(layout.Spacer{Height: SpaceXS}.Layout),
			layout.Rigid(th.Text(Caption, fg, name).Layout),
		)
	})
}

// CornerTiles is a pick of how round the corners are: a tile for each of
// AllCorners. bs are their clicks.
func (th *Theme) CornerTiles(gtx layout.Context, bs []*widget.Clickable, picked int) layout.Dimensions {
	kids := make([]layout.FlexChild, len(AllCorners))
	for i, c := range AllCorners {
		kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			in := layout.Inset{}
			if i > 0 {
				in.Left = SpaceMNudge
			}
			return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.CornerTile(gtx, bs[i], c, CornerNames[i], i == picked)
			})
		})
	}
	return layout.Flex{}.Layout(gtx, kids...)
}
