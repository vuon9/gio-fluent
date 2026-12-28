package rime

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// scroller is the bar at the right edge of a long list: its thumb drags, and a
// press beside the thumb brings it there.
type scroller struct {
	size  image.Point // of the list
	y, h  int         // the thumb
	grab  float32     // where in the thumb the pointer holds it
	held  bool
	hover bool
}

const scrollerWidth unit.Dp = 12 // what takes the pointer; the thumb is thinner

// update moves l, a list of n rows, as the thumb was dragged. It goes before
// the list.
func (s *scroller) update(gtx layout.Context, l *layout.List, n int) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: s, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Enter | pointer.Leave | pointer.Scroll,
			ScrollY: pointer.ScrollRange{Min: -1e6, Max: 1e6}})
		if !ok {
			return
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Enter:
			s.hover = true
		case pointer.Leave:
			s.hover = false
		case pointer.Scroll:
			l.Position.Offset += int(e.Scroll.Y)
		case pointer.Release, pointer.Cancel:
			s.held = false
		case pointer.Press:
			s.held, s.grab = true, e.Position.Y-float32(s.y)
			if s.grab < 0 || s.grab > float32(s.h) {
				s.grab = float32(s.h) / 2
				s.to(l, n, e.Position.Y)
			}
		case pointer.Drag:
			if s.held {
				s.to(l, n, e.Position.Y)
			}
		}
	}
}

// to scrolls l so that the thumb is where the pointer holds it.
func (s *scroller) to(l *layout.List, n int, y float32) {
	free := s.size.Y - s.h
	s.y = min(max(int(y-s.grab), 0), free)
	if s.y == free {
		l.Position = layout.Position{First: n, Length: l.Position.Length}
		return
	}
	row := float64(l.Position.Length) / float64(n)
	at := float64(s.y) / float64(free) * float64(l.Position.Length-s.size.Y)
	first := int(at / row)
	l.Position = layout.Position{First: first, Offset: int(at - float64(first)*row), Length: l.Position.Length}
}

// layout draws the thumb over l, after it.
func (s *scroller) layout(gtx layout.Context, th *Theme, l *layout.List, n int, size image.Point) {
	p := l.Position
	if n == 0 || p.Length <= size.Y {
		s.held = false
		return
	}
	s.size = size
	s.h = min(max(size.Y*size.Y/p.Length, gtx.Dp(28)), size.Y)
	if !s.held { // a held one stays at the pointer: the length of a list is a guess that changes
		at := float64(p.First)*float64(p.Length)/float64(n) + float64(p.Offset)
		s.y = min(max(int(at/float64(p.Length-size.Y)*float64(size.Y-s.h)), 0), size.Y-s.h)
	}
	c := th.Stroke1
	if s.hover || s.held {
		c = th.Fg3
	}
	w, r := gtx.Dp(5), size.X-gtx.Dp(1)
	paint.FillShape(gtx.Ops, c, shape(gtx, image.Rect(r-w, s.y, r, s.y+s.h), w/2))
	defer clip.Rect{Min: image.Pt(size.X-gtx.Dp(scrollerWidth), 0), Max: size}.Push(gtx.Ops).Pop()
	pointer.CursorDefault.Add(gtx.Ops)
	event.Op(gtx.Ops, s)
}
