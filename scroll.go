package rime

import (
	"image"
	"image/color"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// SetSmoothScroll sets whether the steps of a mouse wheel, and keys such as Page
// Down, glide to where they go. They do at first. An app may call it at any time,
// for a switch in its settings.
func SetSmoothScroll(on bool) { gesture.Smooth = on }

// scroller is the bar at the right edge of a long list: its thumb drags, and a
// press beside the thumb brings it there.
type scroller struct {
	size  image.Point // of the list
	y, h  int         // the thumb
	grab  float32     // where in the thumb the pointer holds it
	held  bool
	hover bool
	tall  []int // 1 more than how high each row is, 0 for one not seen yet; nil when all are alike
}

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
			l.Take(gtx.Now, e)
		case pointer.Release, pointer.Cancel:
			s.held = false
		case pointer.Press:
			l.Stop()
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
	long, row := s.length(l, n)
	at := float64(s.y) / float64(free) * (long - float64(s.size.Y))
	first := 0
	if s.tall == nil {
		first = int(at / row)
		at -= float64(first) * row
	} else {
		for ; first < n-1 && at >= s.high(first, row); first++ {
			at -= s.high(first, row)
		}
	}
	l.Position = layout.Position{BeforeEnd: true, First: first, Offset: int(at), Length: l.Position.Length}
}

// length is how long all n rows are, and how high one is that was not seen
// yet: as high as the others on average.
func (s *scroller) length(l *layout.List, n int) (long, row float64) {
	if s.tall == nil {
		return float64(l.Position.Length), float64(l.Position.Length) / float64(n)
	}
	seen := 0
	for _, h := range s.tall {
		if h > 0 {
			long += float64(h - 1)
			seen++
		}
	}
	row = long / float64(max(seen, 1))
	return long + row*float64(n-seen), row
}

func (s *scroller) high(i int, row float64) float64 {
	if s.tall[i] > 0 {
		return float64(s.tall[i] - 1)
	}
	return row
}

// reveal scrolls a list whose rows are all row high, in a view high, no
// further than it takes to show the row at. It glides there, or is there at once.
func reveal(gtx layout.Context, l *layout.List, at, row, high int, glide bool) {
	l.Stop()
	p := &l.Position
	top := p.First*row + p.Offset
	y := min(max(top, (at+1)*row-high), at*row)
	from := y
	if glide {
		from = min(max(top, y-high), y+high) // a long way starts near its end
	}
	if from != top {
		p.First, p.Offset, p.BeforeEnd = from/row, from%row, true
	}
	if from != y {
		l.Glide(gtx.Now, y-from)
	}
}

// jumps says that a key goes further than a row, so that the list glides there.
func jumps(k key.Name) bool {
	return k == key.NamePageUp || k == key.NamePageDown || k == key.NameHome || k == key.NameEnd
}

// glideToEnd glides l, a list of n rows about row high in a view high, to its
// start or its end. A long way starts near its end.
func glideToEnd(gtx layout.Context, l *layout.List, n, row, high int, end bool) {
	l.Stop()
	p := l.Position
	if end {
		if (n-p.First-p.Count)*row-p.OffsetLast > high { // OffsetLast is less than 0 by what the last row in view goes on
			l.Position = layout.Position{First: n, Offset: -2 * high}
		}
		l.Glide(gtx.Now, 2*high)
		return
	}
	if p.First*row+p.Offset > high {
		l.Position = layout.Position{Offset: high}
	}
	l.Glide(gtx.Now, -2*high)
}

// layout draws the thumb over l, after it.
func (s *scroller) layout(gtx layout.Context, th *Theme, l *layout.List, n int, size image.Point) {
	p := l.Position
	long, row := s.length(l, n)
	if n == 0 || long <= float64(size.Y) {
		s.held = false
		return
	}
	s.size = size
	s.h = min(max(int(float64(size.Y*size.Y)/long), gtx.Dp(scrollerLeast)), size.Y)
	if !s.held { // a held one stays at the pointer: the length of a list is a guess that changes
		at := float64(p.Offset)
		if s.tall == nil {
			at += float64(p.First) * row
		} else {
			for i := range p.First {
				at += s.high(i, row)
			}
		}
		s.y = min(max(int(at/(long-float64(size.Y))*float64(size.Y-s.h)), 0), size.Y-s.h)
	}
	c := th.Stroke1
	if s.hover || s.held {
		c = th.Fg3
	}
	w, gap := gtx.Dp(scrollerThin), gtx.Dp(scrollerIn) // off the edges of the pane it is in
	paint.FillShape(gtx.Ops, c, shape(gtx, image.Rect(size.X-gap-w, s.y+gap, size.X-gap, s.y+s.h-gap), w/2))
	defer clip.Rect{Min: image.Pt(size.X-gtx.Dp(scrollerWidth), 0), Max: size}.Push(gtx.Ops).Pop()
	pointer.CursorDefault.Add(gtx.Ops)
	event.Op(gtx.Ops, s)
}

// Scroll is a list of rows of any height that scrolls, with a bar at its right
// edge to drag. The app keeps one for each list or page. Position is where it
// is scrolled to, and ScrollToEnd keeps it at its end, as in a chat. With very
// many rows of one height, set Even.
type Scroll struct {
	layout.List
	// Rows is for rows that are pressed or picked, such as a ListItem. They leave
	// room for the bar while there is one, and what is cut off at the ends has
	// the round corners of a row.
	Rows bool

	// Texts is what a person can read in row i, from the top down, so that a Find finds
	// in the rows that are not in view too: a Selectable with Says, or a Code. It is
	// asked for all rows while a Find is open.
	Texts func(i int) []Findable

	bar scroller
}

// rowList lays out l, a list with Rows, and leaves lane for its bar.
func (th *Theme) rowList(gtx layout.Context, l *layout.List, n int, lane unit.Dp, row layout.ListElement) layout.Dimensions {
	var d layout.Dimensions
	var call op.CallOp
	bar := l.Position.Length > gtx.Constraints.Max.Y // as it was in the last frame
	room := gtx.Constraints.Max.X
	for range 2 {
		room = gtx.Constraints.Max.X
		if bar {
			room -= gtx.Dp(lane)
		}
		m := op.Record(gtx.Ops)
		d = l.Layout(gtx, n, func(gtx layout.Context, i int) layout.Dimensions {
			gtx.Constraints.Max.X = room
			gtx.Constraints.Min.X = min(gtx.Constraints.Min.X, room)
			return row(gtx, i)
		})
		call = m.Stop()
		if now := l.Position.Length > d.Size.Y; now == bar {
			break
		} else {
			bar = now
		}
	}
	if bar {
		defer Shape(gtx, image.Pt(room, d.Size.Y), RadiusM).Push(gtx.Ops).Pop()
		d.Size.X = gtx.Constraints.Max.X
	}
	call.Add(gtx.Ops)
	return d
}

// Scroll lays out n rows, and asks row only for those in view.
func (th *Theme) Scroll(gtx layout.Context, s *Scroll, n int, row layout.ListElement) layout.Dimensions {
	s.Axis = layout.Vertical
	if s.Even {
		s.bar.tall = nil
	} else {
		s.bar.tall = append(s.bar.tall, make([]int, max(n-len(s.bar.tall), 0))...)[:n]
	}
	s.bar.update(gtx, &s.List, n)
	at, done := th.scrollsIn(s)
	defer done()
	if s.Texts != nil && th.l.find != nil {
		for i := range n {
			at(i)
			for j, it := range s.Texts(i) {
				th.finds(it, th.l.within, j)
			}
		}
	}
	one := func(gtx layout.Context, i int) layout.Dimensions {
		at(i)
		d := row(gtx, i)
		if !s.Even {
			s.bar.tall[i] = 1 + d.Size.Y + s.Gap
		}
		return d
	}
	var d layout.Dimensions
	if s.Rows {
		d = th.rowList(gtx, &s.List, n, barLane, one)
	} else {
		d = s.List.Layout(gtx, n, one)
	}
	s.bar.layout(gtx, th, &s.List, n, d.Size)
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, s)
	return d
}

func (s *Scroll) toRow(i int) {
	if p := s.Position; i < p.First || i >= p.First+p.Count {
		s.Stop()
		s.ScrollTo(i)
	}
}

func (s *Scroll) show(gtx layout.Context, r image.Rectangle) image.Point {
	by := into(gtx, r, gtx.Source.Bounds(s))
	by.X = 0
	if by.Y != 0 {
		s.Stop()
		s.Position.Offset, s.Position.BeforeEnd = s.Position.Offset+by.Y, true
	}
	return by
}

// pickedRow fills a picked row with c. With picked rows over or under it, they
// are one block.
func pickedRow(gtx layout.Context, size image.Point, c color.NRGBA, over, under bool) {
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	r, top := gtx.Dp(RadiusM), 0
	if over {
		top = r
	}
	if under {
		size.Y += r
	}
	defer op.Offset(image.Pt(0, -top)).Push(gtx.Ops).Pop()
	Fill(gtx, size.Add(image.Pt(0, top)), RadiusM, c)
}
