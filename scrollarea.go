package rime

import (
	"image"
	"time"

	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// ScrollArea shows a part of something larger than its place, such as a picture
// or a long text, and scrolls it with the wheel, the bars and the keys. It lays
// out all of it, so for a list of many rows use a Scroll.
type ScrollArea struct {
	Sideways bool        // what is in it can be wider than the area too. Else it is as wide as the area
	Hide     bool        // the bars show only while it scrolls, or the pointer is on it
	Fade     bool        // it gets see-through at the ends where there is more
	At       image.Point // how far it is scrolled

	left       [2]gesture.Glide // of the wheel, and of the keys that go far
	part       [2]float32       // of a pixel, until it is a whole one
	view, full image.Point      // the area and what is in it, in the last frame
	bars       [2]areaBar
	was        image.Point // At in the last frame
	moved      time.Time   // when it scrolled last
	over       bool        // the pointer is on it
	shown      Ease        // how much the bars show, with Hide
}

// areaBar is one bar of a ScrollArea: its thumb drags, and a press beside the
// thumb brings it there.
type areaBar struct {
	at, long    int // of the thumb
	grab        int // where in the thumb the pointer holds it
	held, hover bool
}

// ScrollArea lays out w in s. It is as large as w, and no larger than there is
// room.
func (th *Theme) ScrollArea(gtx layout.Context, s *ScrollArea, w layout.Widget) layout.Dimensions {
	s.update(gtx)
	in := gtx
	in.Constraints.Min = image.Point{}
	in.Constraints.Max.Y = 1e6
	if s.Sideways {
		in.Constraints.Max.X = 1e6
	} else {
		in.Constraints.Min.X = gtx.Constraints.Min.X
	}
	m := op.Record(gtx.Ops)
	_, done := th.scrollsIn(s)
	defer done()
	d := w(in)
	call := m.Stop()
	s.full, s.view = d.Size, gtx.Constraints.Constrain(d.Size)
	more := s.more()
	s.At = clampTo(s.At, more)

	area := clip.Rect{Max: s.view}.Push(gtx.Ops)
	if more != (image.Point{}) {
		event.Op(gtx.Ops, s)
	}
	pops := s.fades(gtx, more)
	off := op.Offset(image.Point{}.Sub(s.At)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
	for _, pop := range pops {
		pop.Pop()
	}
	s.showBars(gtx, th)
	area.Pop()
	if more != (image.Point{}) && gtx.Focused(s) {
		th.innerRing(gtx, s.view, roundBar)
	}
	return layout.Dimensions{Size: s.view}
}

// barsStay is how long the bars show after it scrolled.
const barsStay = 800 * time.Millisecond

func (s *ScrollArea) showBars(gtx layout.Context, th *Theme) {
	if s.At != s.was {
		s.was, s.moved = s.At, gtx.Now
	}
	if s.Hide {
		show := float32(1)
		if !s.over && !s.bars[0].held && !s.bars[1].held {
			if at := s.moved.Add(barsStay); gtx.Now.Before(at) {
				gtx.Execute(op.InvalidateCmd{At: at})
			} else {
				show = 0
			}
		}
		defer paint.PushOpacity(gtx.Ops, s.shown.Step(gtx, show, 60*time.Millisecond)).Pop()
	}
	for axis := range s.bars {
		s.bars[axis].layout(gtx, th, s, layout.Axis(axis))
	}
}

func (s *ScrollArea) toRow(int) {} // all of it is laid out

func (s *ScrollArea) show(gtx layout.Context, r image.Rectangle) image.Point {
	was := s.At
	s.left = [2]gesture.Glide{}
	s.At = clampTo(s.At.Add(into(gtx, r, gtx.Source.Bounds(s))), s.more())
	return s.At.Sub(was)
}

// more is how far it can scroll.
func (s *ScrollArea) more() image.Point {
	return image.Pt(max(s.full.X-s.view.X, 0), max(s.full.Y-s.view.Y, 0))
}

func clampTo(p, most image.Point) image.Point {
	return image.Pt(min(max(p.X, 0), most.X), min(max(p.Y, 0), most.Y))
}

// fades makes the ends see-through where there is more. The fade grows with how
// much more there is, so it does not jump in.
func (s *ScrollArea) fades(gtx layout.Context, more image.Point) (pops []paint.OpacityStack) {
	if !s.Fade {
		return nil
	}
	for _, vertical := range []bool{false, true} {
		at, most, view := s.At.X, more.X, s.view.X
		if vertical {
			at, most, view = s.At.Y, more.Y, s.view.Y
		}
		if most > 0 {
			long := min(gtx.Dp(fadeLong), view/3)
			pops = append(pops, paint.PushFade(gtx.Ops, vertical, 0, float32(view), float32(min(at, long)), float32(min(most-at, long))))
		}
	}
	if len(pops) == 2 {
		pops[0], pops[1] = pops[1], pops[0] // the last one is popped first
	}
	return pops
}

func (s *ScrollArea) update(gtx layout.Context) {
	more := s.more()
	for axis := range s.bars {
		s.bars[axis].update(gtx, s, layout.Axis(axis))
	}
	to := s.to()
	named := func(n key.Name) event.Filter { return key.Filter{Focus: s, Name: n} }
	filters := []event.Filter{pointer.Filter{Target: s, Kinds: pointer.Scroll | pointer.Enter | pointer.Leave | pointer.Cancel, // no more than there is, and the rest is for what is around it
		ScrollX: pointer.ScrollRange{Min: -to.X, Max: more.X - to.X}, ScrollY: pointer.ScrollRange{Min: -to.Y, Max: more.Y - to.Y}}}
	if more != (image.Point{}) {
		filters = append(filters, key.FocusFilter{Target: s}, named(key.NameUpArrow), named(key.NameDownArrow), named(key.NameLeftArrow), named(key.NameRightArrow),
			named(key.NamePageUp), named(key.NamePageDown), named(key.NameHome), named(key.NameEnd))
	}
	line, page := gtx.Dp(scrollStep), max(s.view.Y-gtx.Dp(scrollStep), gtx.Dp(scrollStep))
	keys := map[key.Name]image.Point{key.NameUpArrow: {Y: -line}, key.NameDownArrow: {Y: line}, key.NameLeftArrow: {X: -line}, key.NameRightArrow: {X: line},
		key.NamePageUp: {Y: -page}, key.NamePageDown: {Y: page}, key.NameHome: {Y: -1e6}, key.NameEnd: {Y: 1e6}}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case pointer.Event:
			switch e.Kind {
			case pointer.Scroll:
				s.move(gtx, e.Scroll, e.Steps)
			default:
				s.over = e.Kind == pointer.Enter
			}
		case key.Event:
			if e.State == key.Press {
				to := s.to()
				s.move(gtx, layout.FPt(clampTo(to.Add(keys[e.Name]), more).Sub(to)), jumps(e.Name))
			}
		}
	}
	for i := range s.left {
		s.part[i] += s.left[i].Tick(gtx.Now)
		if s.left[i].Left() != 0 {
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	by := f32.Pt(s.part[0], s.part[1]).Round()
	s.part[0], s.part[1] = s.part[0]-float32(by.X), s.part[1]-float32(by.Y)
	s.At = clampTo(s.At.Add(by), more)
}

// to is where it is once it stops.
func (s *ScrollArea) to() image.Point {
	return clampTo(s.At.Add(f32.Pt(s.left[0].Left(), s.left[1].Left()).Round()), s.more())
}

// move scrolls by d, now or over the next frames.
func (s *ScrollArea) move(gtx layout.Context, d f32.Point, glide bool) {
	for i, d := range [2]float32{d.X, d.Y} {
		if glide {
			s.left[i].Add(gtx.Now, d)
		} else {
			s.part[i] += d
		}
	}
}

func (b *areaBar) update(gtx layout.Context, s *ScrollArea, axis layout.Axis) {
	at := axis.Convert(s.At)
	view, more := axis.Convert(s.view).X, axis.Convert(s.more()).X
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: b, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Enter | pointer.Leave})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		p := axis.Convert(e.Position.Round()).X
		switch e.Kind {
		case pointer.Enter:
			b.hover = true
		case pointer.Leave:
			b.hover = false
		case pointer.Release, pointer.Cancel:
			b.held = false
			continue
		case pointer.Press:
			s.left[axis] = gesture.Glide{}
			b.held, b.grab = true, p-b.at
			if b.grab < 0 || b.grab > b.long {
				b.grab = b.long / 2
			}
		}
		if free := b.room(gtx, s, view) - b.long; b.held && free > 0 {
			at.X = min(max((p-b.grab)*more/free, 0), more)
		}
	}
	s.At = axis.Convert(at)
}

// room is how long the bar is: up to the other bar when there is one.
func (b *areaBar) room(gtx layout.Context, s *ScrollArea, view int) int {
	if more := s.more(); more.X > 0 && more.Y > 0 {
		return view - gtx.Dp(scrollerWidth)
	}
	return view
}

func (b *areaBar) layout(gtx layout.Context, th *Theme, s *ScrollArea, axis layout.Axis) {
	view, more, at := axis.Convert(s.view), axis.Convert(s.more()).X, axis.Convert(s.At).X
	if more == 0 {
		b.held = false
		return
	}
	room := b.room(gtx, s, view.X)
	b.long = min(max(room*view.X/(view.X+more), gtx.Dp(scrollerLeast)), room)
	b.at = at * (room - b.long) / more
	c := th.Stroke1
	if b.hover || b.held {
		c = th.Fg3
	}
	w, gap := gtx.Dp(scrollerThin), gtx.Dp(scrollerIn)
	put := func(r image.Rectangle) image.Rectangle {
		return image.Rectangle{Min: axis.Convert(r.Min), Max: axis.Convert(r.Max)}
	}
	paint.FillShape(gtx.Ops, c, shape(gtx, put(image.Rect(b.at+gap, view.Y-gap-w, b.at+b.long-gap, view.Y-gap)), w/2))
	defer clip.Rect(put(image.Rect(0, view.Y-gtx.Dp(scrollerWidth), room, view.Y))).Push(gtx.Ops).Pop()
	pointer.CursorDefault.Add(gtx.Ops)
	event.Op(gtx.Ops, b)
}
