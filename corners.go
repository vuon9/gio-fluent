package fluent

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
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

// The corner radii of the choice set.
var (
	RadiusM unit.Dp // rows, buttons, fields
	RadiusL unit.Dp // cards, menus, toasts, the chat box
	RadiusX unit.Dp // the window's panes
)

func init() { SetCorners("") }

func (c Corners) radii() (m, l, x unit.Dp) {
	switch c {
	case "square":
		return 0, 0, 0
	case "subtle":
		return 4, 6, 8
	case "round":
		return 10, 18, 24
	}
	return 8, 12, 14
}

// SetCorners sets the radii.
func SetCorners(c Corners) { RadiusM, RadiusL, RadiusX = c.radii() }

// CornerTile is a pick of c: a picture of a pane's corner over its name.
func (th *Theme) CornerTile(gtx layout.Context, b *widget.Clickable, c Corners, name string, picked bool) layout.Dimensions {
	size := image.Pt(gtx.Dp(72), gtx.Dp(44))
	edge, fg := th.Stroke2, th.Fg3
	if picked {
		edge, fg = th.BrandFg, th.Fg1
	}
	return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				_, _, r := c.radii()
				bg := th.Bg2
				if b.Hovered() {
					bg = th.Hover
				}
				Fill(gtx, size, RadiusM, bg)
				in := clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(RadiusM)).Push(gtx.Ops)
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
