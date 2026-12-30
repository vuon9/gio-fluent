package rime

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// popover is a card with anything in it, under the button that opens it. It
// is a Menu with no rows: one is open at a time, menus too, and Esc and a
// click outside close it. The keys start at &p.menu, which the part listens
// to for its own.
type popover struct {
	menu  Menu // its button is what the part lays out
	fence fence
}

// update takes what opens and closes p, and says whether it opened now.
func (p *popover) update(gtx layout.Context, th *Theme) bool {
	m, opened := &p.menu, false
	if !gtx.Enabled() { // nothing could close it
		m.Open = false
	}
	if m.button.Clicked(gtx) {
		if m.Open {
			p.close(gtx, th)
		} else {
			m.Open, opened = true, true
			th.opened(gtx, m, m.at, 0)
		}
	}
	if m.scrim.Clicked(gtx) {
		p.close(gtx, th)
	}
	for m.Open {
		ev, ok := gtx.Event(key.FocusFilter{Target: m}, key.Filter{Name: key.NameEscape})
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			p.close(gtx, th)
		}
	}
	return opened
}

func (p *popover) close(gtx layout.Context, th *Theme) {
	p.menu.Open = false
	th.closed(gtx, &p.menu)
}

// popover draws w on a card beside p's button, which has the size d, while p
// is open. last is the last stop for Tab in w.
func (th *Theme) popover(gtx layout.Context, p *popover, d layout.Dimensions, last event.Tag, w layout.Widget) {
	m := &p.menu
	track(gtx, &m.at, d.Size)
	if !m.Open {
		return
	}
	macro := op.Record(gtx.Ops)
	th.menuScrim(gtx, m)
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(400), gtx.Dp(480))}
	rec := op.Record(gtx.Ops)
	size := Appear(g, m.since, func(gtx layout.Context) layout.Dimensions {
		return th.Float(gtx, Clear, layout.UniformInset(12), w)
	})
	card := rec.Stop()
	x, y := th.menuAt(gtx, m, d, size, false)
	at := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	end := p.fence.open(gtx, m, last)
	area := clip.Rect{Max: size.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, m) // takes the keys, and the clicks beside what is on the card
	area.Pop()           // before the card, whose shadow goes past it
	card.Add(gtx.Ops)
	end()
	at.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}
