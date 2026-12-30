package rime

import (
	"cmp"
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// Waits is how long the pointer rests on a control until something opens, and how
// long it may be off that until it closes. 0 is as rime has it.
type Waits struct {
	Tip     time.Duration // a title, and a Popover with Preview: half a second
	Popover time.Duration // a Popover with Hover: 0.3 seconds
	Menu    time.Duration // a Menu with Hover, and a sub menu: 0.1 seconds
	Leave   time.Duration // until a menu or a popover closes: 0.25 seconds
}

func (w Waits) tip() time.Duration   { return cmp.Or(w.Tip, tipDelay) }
func (w Waits) menu() time.Duration  { return cmp.Or(w.Menu, hoverDelay) }
func (w Waits) leave() time.Duration { return cmp.Or(w.Leave, hoverLeave) }

// glideFor is how long a card takes from one control to the next.
const glideFor = 180 * time.Millisecond

// glide is a card on its way from where another one was, in the window.
type glide struct {
	from image.Rectangle
	at   time.Time
}

// morph is what Float draws of a glide: a card from from, in the coordinates of
// where it goes, and how far it is, up to 1.
type morph struct {
	from image.Rectangle
	done float32
}

// draw lays out card, which draws with Float, as far as it glided. place is where
// a card of a size goes in the window. Without Theme.Glide, or once it is there, it
// draws the card as still does.
func (g glide) draw(gtx layout.Context, th *Theme, place func(size image.Point) image.Point, card layout.Widget, still func(gtx layout.Context) layout.Dimensions) layout.Dimensions {
	left := 1 - float32(gtx.Now.Sub(g.at))/float32(glideFor)
	if !th.Glide || g.from.Empty() || left <= 0 {
		return still(gtx)
	}
	gtx.Execute(op.InvalidateCmd{})
	m := op.Record(gtx.Ops) // only for its size
	size := card(gtx).Size
	m.Stop()
	left = min(left, 1)
	th.l.morph = &morph{from: g.from.Sub(place(size)), done: 1 - left*left*left} // quick at first, then slow
	return card(gtx)
}

// drawIn draws the card of a morph, whose content is call and as large as size.
func (m *morph) drawIn(gtx layout.Context, th *Theme, size image.Point, call op.CallOp) {
	at := func(from, to int) int { return from + int(m.done*float32(to-from)) }
	r := image.Rect(at(m.from.Min.X, 0), at(m.from.Min.Y, 0), at(m.from.Max.X, size.X), at(m.from.Max.Y, size.Y))
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	th.Frost(gtx, r.Size(), RadiusL)
	defer Shape(gtx, r.Size(), RadiusL).Push(gtx.Ops).Pop()
	defer paint.PushOpacity(gtx.Ops, m.done).Pop()
	call.Add(gtx.Ops)
}

// arrow draws the arrow of a card over its edge, with the tip at the point at, which
// is out of the card to the side out.
func (th *Theme) arrow(gtx layout.Context, at, out image.Point) {
	wide, high := float32(gtx.Dp(arrowWide))/2, float32(gtx.Dp(arrowHigh)+1) // over the line around the card
	tip, back := layout.FPt(at), layout.FPt(out).Mul(-high)
	side := layout.FPt(image.Pt(out.Y, out.X)).Mul(wide)
	path := func(closed bool) clip.PathSpec {
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(tip.Add(back).Add(side))
		p.LineTo(tip.Add(side.Mul(.15)).Add(back.Mul(.12)))
		p.QuadTo(tip, tip.Sub(side.Mul(.15)).Add(back.Mul(.12)))
		p.LineTo(tip.Add(back).Sub(side))
		if closed {
			p.Close()
		}
		return p.End()
	}
	area := clip.Outline{Path: path(true)}.Op().Push(gtx.Ops)
	Blur(gtx, frostBlur)
	th.Tint(gtx)
	area.Pop()
	line := th.Edge
	if th.Thin {
		line = th.Stroke1
	}
	paint.FillShape(gtx.Ops, line, clip.Stroke{Path: path(false), Width: float32(max(gtx.Dp(1), 1))}.Op())
}
