package rime

import (
	"image"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Corners is how round the app's corners are.
type Corners string

// AllCorners are the choices and their names, squarest first.
var (
	AllCorners  = []Corners{"square", "subtle", "", "round"}
	CornerNames = []string{"Square", "Subtle", "Rounded", "Round"}
)

// The corner radii of the choice set. There are two rules: what is small and
// pressed is a pill, and rows and surfaces are soft, where what sits in a
// surface takes its radius less the gap between them, so their corners run in
// parallel.
var (
	RadiusC unit.Dp // controls: buttons, tabs, one-line fields, switches between views
	RadiusM unit.Dp // rows
	RadiusL unit.Dp // cards, menus, toasts, fields of many lines
	RadiusX unit.Dp // the window's panes
)

// pill is more than half the height of any control.
const pill unit.Dp = 100

func init() { SetCorners("") }

func (c Corners) radii() (ctl, m, l, x unit.Dp) {
	switch c {
	case "square":
		return 0, 0, 0, 0
	case "subtle":
		return 8, 8, 14, 16
	case "round":
		return pill, 16, 22, 30
	}
	return pill, 12, 18, 24
}

// SetCorners sets the radii.
func SetCorners(c Corners) { RadiusC, RadiusM, RadiusL, RadiusX = c.radii() }

// CornerTile is a pick of c: a picture of a pane's corner over its name.
func (th *Theme) CornerTile(gtx layout.Context, b *widget.Clickable, c Corners, name string, picked bool) layout.Dimensions {
	size := image.Pt(gtx.Dp(72), gtx.Dp(44))
	edge, fg := th.Stroke2, th.Fg3
	if picked {
		edge, fg = th.BrandFg, th.Fg1
	}
	return th.press(gtx, b, semantic.RadioButton, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(picked).Add(gtx.Ops)
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				_, _, _, r := c.radii()
				bg := th.Bg2
				if b.Hovered() {
					bg = th.Hover
				}
				Fill(gtx, size, RadiusM, bg)
				in := Shape(gtx, size, RadiusM).Push(gtx.Ops)
				st := op.Offset(image.Pt(gtx.Dp(20), gtx.Dp(14))).Push(gtx.Ops)
				Fill(gtx, size.Mul(2), r, th.Bg1) // only its corner shows
				Border(gtx, size.Mul(2), r, th.Fg3)
				st.Pop()
				in.Pop()
				Border(gtx, size, RadiusM, edge)
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(layout.Spacer{Height: 4}.Layout),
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
				in.Left = 10
			}
			return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.CornerTile(gtx, bs[i], c, CornerNames[i], i == picked)
			})
		})
	}
	return layout.Flex{}.Layout(gtx, kids...)
}
