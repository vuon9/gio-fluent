package rime

import (
	"image"
	"time"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// noteFor is how long a Note stays.
const noteFor = 1600 * time.Millisecond

// Note is a word or two beside a control for a moment, about what a press on it
// just did: "Copied". For news from elsewhere, or with more to say, use a Toast.
type Note struct {
	text string
	at   time.Time   // when it was said, or zero until the next frame
	org  image.Point // the pointer's place on the control
}

// Say shows text, in place of what it said before.
func (n *Note) Say(text string) { n.text, n.at = text, time.Time{} }

// NoteFor shows n over c, which has the size d. Call it after c each frame.
func (th *Theme) NoteFor(gtx layout.Context, n *Note, c *widget.Clickable, d layout.Dimensions) {
	track(gtx, &n.org, d.Size)
	if n.text == "" {
		return
	}
	if n.at.IsZero() {
		n.at = gtx.Now
	}
	end := n.at.Add(noteFor)
	if !gtx.Now.Before(end) {
		n.text = ""
		return
	}
	gtx.Execute(op.InvalidateCmd{At: end})
	macro := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(noteWide), gtx.Dp(tipHigh))}
	rec := op.Record(gtx.Ops)
	card := Appear(g, n.at, func(gtx layout.Context) layout.Dimensions {
		return th.popup(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: SpaceXXS, Bottom: SpaceXXS, Left: SpaceXXS, Right: SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "checkmark", icon14, th.Success) }),
					layout.Rigid(layout.Spacer{Width: SpaceSNudge}.Layout),
					layout.Rigid(th.Line(Caption, th.Fg1, n.text).Layout))
			})
		})
	})
	call := rec.Stop()
	gap := gtx.Dp(SpaceXS)
	x, y := th.place(gtx, th.where(gtx, c, n.org), (d.Size.X-card.Size.X)/2, -card.Size.Y-gap, d.Size.Y+gap, card.Size)
	off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	area := clip.Rect{Max: card.Size}.Push(gtx.Ops)
	semantic.LabelOp(n.text).Add(gtx.Ops)
	area.Pop()
	call.Add(gtx.Ops)
	off.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}
