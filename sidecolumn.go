package rime

import (
	"cmp"
	"image"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// SideColumn is the column at the left of a window, with what to go to, beside
// the page that is open. The gap between the two drags. A button in the first
// TitleBar of the page closes it and opens it again. In a window with too little
// room for both, the column folds away, and that button opens it over the page.
type SideColumn struct {
	Title  string  // of the button that opens it, such as "Pages". The one that closes it is then "Hide pages"
	Size   unit.Dp // how wide it is: 216 when it is 0, and dragging changes it
	Page   unit.Dp // the least room for the page, 480 when it is 0. With less than that the column folds
	Closed bool    // it was closed with its button, and the page has all the room. The app can set it, such as to what it was the last time
	Open   bool    // it is over the page, while it is folded. The app clears it when something in it is picked

	button      widget.Clickable
	over        Drawer
	folded      bool
	drawn       bool
	in          Ease // how far it is in beside the page, up to 1
	grip        bool // the tag of the gap
	held, hover bool
	from, size  int // where the pointer took the gap, and how wide the column was
}

// Folded says whether there is too little room for it beside the page. One that is
// Closed in a window with room is not folded.
func (s *SideColumn) Folded() bool { return s.folded }

// SideColumn lays out s with side in it, and page beside it, in the whole
// window: after its Backdrop, and before what lies over it, such as a Dialog. page
// lays out its own panes.
func (th *Theme) SideColumn(gtx layout.Context, s *SideColumn, side, page layout.Widget) layout.Dimensions {
	s.Size, s.Page, s.Title = cmp.Or(s.Size, sideSize), cmp.Or(s.Page, pageLeast), cmp.Or(s.Title, "Side column")
	win, gap := gtx.Constraints.Max, gtx.Dp(th.Gap())
	most := win.X - 3*gap - gtx.Dp(s.Page) // for the column
	s.folded = most < gtx.Dp(sideLeast)
	s.drag(gtx, th, most)
	if s.button.Clicked(gtx) {
		if s.folded {
			s.Open = true
		} else {
			s.Closed = !s.Closed
		}
	}
	s.Open = s.Open && s.folded
	to := float32(1)
	if s.Closed {
		to = 0
	}
	if s.folded || !s.drawn { // it glides for a click, and not as the window changes
		s.in.From(to, gtx.Now)
	}
	s.drawn = true
	in := s.in.Step(gtx, to, 45*time.Millisecond)

	r := image.Rectangle{Max: win}.Inset(gap)
	if !s.folded {
		wide := min(gtx.Dp(s.Size), most)
		room := int(in * float32(wide+gap))
		if room > 0 {
			at := r.Min.X + room - wide - gap
			put(gtx, image.Rect(at, r.Min.Y, at+wide, r.Max.Y), func(gtx layout.Context) layout.Dimensions { return th.Glass(gtx, side) })
		}
		r.Min.X += room
	}
	th.l.side = s
	put(gtx, r, page)
	none := th.l.side != nil // the page has no TitleBar
	if th.l.side = nil; none && (s.folded || s.Closed) {
		at := r.Min.Add(image.Pt(gtx.Dp(SpaceM), gtx.Dp(TitleBarHeight-SmallHeight)/2))
		put(gtx, image.Rectangle{Min: at, Max: r.Max}, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return th.sideButton(gtx, s)
		})
	}
	if !s.folded { // side is laid out once, so a larger window closes it at once
		s.over = Drawer{}
		if in == 1 {
			s.gap(gtx, th, r.Min.X-gap, gap, win.Y)
		}
		return layout.Dimensions{Size: win}
	}
	s.over.From, s.over.Size, s.over.Open, s.over.bare = FromLeft, s.Size, s.Open, true
	th.Drawer(gtx, &s.over, side)
	s.Open = s.over.Open
	return layout.Dimensions{Size: win}
}

// put lays out w in r.
func put(gtx layout.Context, r image.Rectangle, w layout.Widget) {
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(max(r.Dx(), 0), max(r.Dy(), 0)))
	w(gtx)
}

// sideButton opens and closes a column.
func (th *Theme) sideButton(gtx layout.Context, s *SideColumn) layout.Dimensions {
	if !s.folded && !s.Closed {
		name := s.Title
		if first, size := utf8.DecodeRuneInString(name); strings.ToUpper(name) != name { // not one such as "FAQ"
			name = string(unicode.ToLower(first)) + name[size:]
		}
		return th.SmallIconButton(gtx, &s.button, "panel_left_contract", "Hide "+name, false)
	}
	return th.SmallIconButton(gtx, &s.button, "panel_left_expand", s.Title, false)
}

// drag takes the pointer on the gap. The column gets no wider than most.
func (s *SideColumn) drag(gtx layout.Context, th *Theme, most int) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.grip, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Enter | pointer.Leave})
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
		case pointer.Press:
			s.held, s.from, s.size = true, th.l.ptr.X, min(gtx.Dp(s.Size), most)
		case pointer.Drag:
			if s.held && !s.folded {
				s.Size = gtx.Metric.PxToDp(min(max(s.size+th.l.ptr.X-s.from, gtx.Dp(sideLeast)), most))
			}
		case pointer.Release, pointer.Cancel:
			s.held = false
		}
	}
}

// gap is where the column drags: the room at x between it and the page, or with
// none a little of the page.
func (s *SideColumn) gap(gtx layout.Context, th *Theme, x, wide, high int) {
	if s.hover || s.held {
		bar := image.Pt(gtx.Dp(drawerBar), gtx.Dp(drawerBarLong))
		off := op.Offset(image.Pt(x+(wide-bar.X)/2, (high-bar.Y)/2)).Push(gtx.Ops)
		Fill(gtx, bar, drawerBar/2, th.Fg3)
		off.Pop()
	}
	in := gtx.Dp(SpaceXXS) // of the column, whose bar is near
	defer clip.Rect(image.Rect(x-in, 0, x+max(wide, gtx.Dp(gripNear)), high)).Push(gtx.Ops).Pop()
	pointer.CursorColResize.Add(gtx.Ops)
	event.Op(gtx.Ops, &s.grip)
}
