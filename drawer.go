package rime

import (
	"cmp"
	"image"
	"math"
	"slices"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Drawer is a panel that slides in from a side of the window, such as for the
// details of what is picked. Its edge drags to make it larger, and dragged most
// of the way out it closes.
//
// Like a Dialog it lies over the window, which takes no clicks until it is
// closed. With Beside the window stays usable, and it stays open until its X, or
// Esc while the keys are in it.
//
// When another one comes over it from the same side, it goes back a little and its
// edge stays in view, as in a stack. Lay out the one that is over the other later.
type Drawer struct {
	Title string
	From  Side
	Size  unit.Dp // how wide it is, or how high from the top or the bottom. 340 when it is 0, and dragging changes it
	// Stops are the only sizes it has: parts of the window, smallest first, such as .5
	// and 1. When its edge is let go it goes to the nearest one. Stop is which one it
	// is at.
	Stops  []float32
	Stop   int
	Beside bool
	Stay   bool      // a click beside it does not close it
	Focus  event.Tag // what has the keys when it opens, such as the editor of a field in it; nil for none
	Open   bool      // the app sets it, and closing it here clears it

	x, scrim    widget.Clickable
	fence       fence
	back        event.Tag // what had the keys before
	was         bool      // it was open in the last frame
	in          Ease      // how far it is in, up to 1
	grip        bool      // the tag of its edge
	held, hover bool
	from        int // where the pointer took the edge, and how large it was
	size        int
	out         int // how far it is dragged out
	room        unit.Dp
	grow        Ease    // its size in pixels, on its way to one of Stops
	shows       float32 // how much of it is in, up to 1
	reach       int     // how far it comes into the window, moved by the one over it
	bare        bool    // it has no title, X or edge to drag, and what is in it fills it
}

// Side is a side of the window.
type Side int

const (
	FromRight Side = iota
	FromLeft
	FromBottom
	FromTop
)

// Drawer lays out d with w in it, after what is in the window and before its
// dialogs.
func (th *Theme) Drawer(gtx layout.Context, d *Drawer, w layout.Widget) {
	d.Size = cmp.Or(d.Size, drawerSize)
	opens := d.Open && !d.was
	d.update(gtx, th)
	d.toStop(gtx, opens)
	in := d.in.Step(gtx, map[bool]float32{true: 1}[d.Open], 55*time.Millisecond)
	if !d.Open && in < .01 {
		d.in.V, d.out, d.shows = 0, 0, 0
		d.take(gtx, 0)
		return
	}
	win := gtx.Constraints.Max
	if d.Open && !d.Beside {
		th.l.last = d
	}
	if !d.Beside {
		g := gtx
		g.Constraints = layout.Exact(win)
		if !d.Open { // the window is usable at once
			g = g.Disabled()
		}
		fade := paint.PushOpacity(gtx.Ops, in)
		shade := func(gtx layout.Context) layout.Dimensions {
			th.scrim(gtx)
			return layout.Dimensions{Size: win}
		}
		if d.Open {
			d.scrim.Layout(g, shade)
		} else {
			shade(g)
		}
		fade.Pop()
	}
	gap := gtx.Dp(th.Gap())
	long := d.long(gtx, win)
	r := image.Rectangle{Max: win}.Inset(gap)
	hidden := d.out + int((1-in)*float32(long+2*gap))
	d.take(gtx, max(long+gap-hidden, 0))
	d.shows = in * max(1-float32(d.out)/float32(max(long, 1)), 0)
	small := float32(1)
	d.reach = long
	if !d.Beside && !d.bare {
		th.l.drawn = append(th.l.drawn, d)
		if over := th.l.over(d); over != nil {
			small -= stackLess * over.shows
			d.reach = int(small * float32(long))
			push := int(over.shows * float32(max(over.reach+gtx.Dp(SpaceXL)-d.reach, 0)))
			d.reach += push
			hidden -= push
		}
	}
	switch d.From {
	case FromRight:
		r.Min.X = r.Max.X - long
		r = r.Add(image.Pt(hidden, 0))
	case FromLeft:
		r.Max.X = r.Min.X + long
		r = r.Sub(image.Pt(hidden, 0))
	case FromBottom:
		r.Min.Y = r.Max.Y - long
		r = r.Add(image.Pt(0, hidden))
	case FromTop:
		r.Max.Y = r.Min.Y + long
		r = r.Sub(image.Pt(0, hidden))
	}
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	if small < 1 {
		defer th.smaller(gtx, d.side(r.Size()), small)()
	}
	gtx.Constraints = layout.Exact(r.Size())
	if !d.Open {
		gtx = gtx.Disabled()
	}
	if !d.Beside && d.Open {
		last := event.Tag(&d.x)
		if d.bare {
			last = d
		}
		defer d.fence.open(gtx, d, last)()
	}
	th.drawerCard(gtx, d, w)
	if d.Open && !d.bare {
		th.drawerGrip(gtx, d)
	}
}

// Behind lays out w, which is all that is in the window but for the drawers and
// dialogs over it. It gets a little smaller while a drawer lies over it. One with
// Beside leaves it as it is.
func (th *Theme) Behind(gtx layout.Context, w layout.Widget) layout.Dimensions {
	shows := float32(0)
	for _, d := range th.l.drawers {
		shows = max(shows, d.shows)
	}
	if shows == 0 {
		return w(gtx)
	}
	small := 1 - behindLess*shows
	defer th.smaller(gtx, layout.FPt(gtx.Constraints.Max).Div(2), small)()
	return w(gtx)
}

// smaller draws what comes smaller, toward the point at, until the func it returns is
// called.
func (th *Theme) smaller(gtx layout.Context, at f32.Point, by float32) func() {
	was, scale := th.l.scaled, op.Affine(f32.AffineId().Scale(at, f32.Pt(by, by))).Push(gtx.Ops)
	th.l.scaled = true
	return func() {
		scale.Pop()
		th.l.scaled = was
	}
}

// over is the drawer that lies on d in the last frame, from the same side.
func (l *layer) over(d *Drawer) *Drawer {
	for _, o := range l.drawers[slices.Index(l.drawers, d)+1:] {
		if o != d && o.From == d.From {
			return o
		}
	}
	return nil
}

// side is the middle of the edge at the side it comes from, in its own coordinates.
func (d *Drawer) side(size image.Point) f32.Point {
	at := layout.FPt(size)
	return map[Side]f32.Point{FromRight: {X: at.X, Y: at.Y / 2}, FromLeft: {Y: at.Y / 2}, FromBottom: {X: at.X / 2, Y: at.Y}, FromTop: {X: at.X / 2}}[d.From]
}

// toStop brings its size to the stop it is at.
func (d *Drawer) toStop(gtx layout.Context, opens bool) {
	switch {
	case len(d.Stops) == 0:
		return
	case d.held:
		d.grow.From(float32(gtx.Dp(d.Size)), gtx.Now)
		return
	}
	d.Stop = min(max(d.Stop, 0), len(d.Stops)-1)
	to := float32(d.stopAt(gtx, gtx.Constraints.Max, d.Stop))
	if opens {
		d.grow.From(to, gtx.Now)
	}
	d.Size = gtx.Metric.PxToDp(int(d.grow.Step(gtx, to, 55*time.Millisecond) + .5))
}

// stopAt is how large it is at one of Stops.
func (d *Drawer) stopAt(gtx layout.Context, win image.Point, i int) int {
	all := win.X
	if d.upright() {
		all = win.Y
	}
	return min(int(d.Stops[i]*float32(all)), d.most(gtx, win))
}

// nearest is the stop that is nearest to its size.
func (d *Drawer) nearest(gtx layout.Context, win image.Point) int {
	best, by := 0, math.MaxInt
	for i := range d.Stops {
		off := d.stopAt(gtx, win, i) - gtx.Dp(d.Size)
		if off = max(off, -off); off < by {
			best, by = i, off
		}
	}
	return best
}

// Room is what d takes of the window at its side, for an app that keeps the rest
// of the window free of a drawer with Beside.
func (d *Drawer) Room() layout.Inset {
	return map[Side]layout.Inset{FromRight: {Right: d.room}, FromLeft: {Left: d.room}, FromBottom: {Bottom: d.room}, FromTop: {Top: d.room}}[d.From]
}

// take sets the room to px, which what is beside it goes by in the next frame.
func (d *Drawer) take(gtx layout.Context, px int) {
	if room := gtx.Metric.PxToDp(px); room != d.room {
		d.room = room
		gtx.Execute(op.InvalidateCmd{})
	}
}

// upright says whether it goes up and down.
func (d *Drawer) upright() bool { return d.From == FromBottom || d.From == FromTop }

func (d *Drawer) long(gtx layout.Context, win image.Point) int {
	return min(gtx.Dp(d.Size), d.most(gtx, win))
}

func (d *Drawer) most(gtx layout.Context, win image.Point) int {
	if d.upright() {
		win.X = win.Y
	}
	return max(win.X-gtx.Dp(drawerRest), win.X/2)
}

func (d *Drawer) update(gtx layout.Context, th *Theme) {
	if d.Open && !d.was {
		d.back, d.out, d.held = th.had(gtx), 0, false
		switch {
		case d.Focus != nil:
			gtx.Execute(key.FocusCmd{Tag: d.Focus})
		case !d.Beside:
			gtx.Execute(key.FocusCmd{Tag: d})
		}
	}
	if d.Open {
		d.drag(gtx, th)
		beside := d.scrim.Clicked(gtx) && !d.Stay
		if d.x.Clicked(gtx) || beside || d.escape(gtx, th) {
			d.Open = false
		}
	}
	if !d.Open && d.was && (!d.Beside || keysIn(gtx, d)) {
		th.giveBack(gtx, d.back)
	}
	d.was = d.Open
}

// escape says whether Esc is for it. What is open over it closes first.
func (d *Drawer) escape(gtx layout.Context, th *Theme) (esc bool) {
	filters := []event.Filter{key.FocusFilter{Target: d}}
	if !th.MenuOpen() && (!d.Beside && th.onTop(d) || d.Beside && th.l.top == nil && keysIn(gtx, d)) {
		filters = append(filters, key.Filter{Name: key.NameEscape})
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return esc
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			esc = true
		}
	}
}

// drag takes the pointer on its edge.
func (d *Drawer) drag(gtx layout.Context, th *Theme) {
	at := th.l.ptr.X
	if d.upright() {
		at = th.l.ptr.Y
	}
	if d.From == FromRight || d.From == FromBottom {
		at = -at
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &d.grip, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Enter | pointer.Leave})
		if !ok {
			return
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Enter:
			d.hover = true
		case pointer.Leave:
			d.hover = false
		case pointer.Press:
			d.held, d.from, d.size = true, at, d.long(gtx, th.l.win)
		case pointer.Drag:
			if !d.held {
				break
			}
			want, least := d.size+at-d.from, min(gtx.Dp(drawerLeast), d.size)
			if len(d.Stops) > 0 {
				least = d.stopAt(gtx, th.l.win, 0)
			}
			d.Size = gtx.Metric.PxToDp(min(max(want, least), d.most(gtx, th.l.win)))
			d.out = max(least-want, 0)
		case pointer.Release, pointer.Cancel:
			if !d.held {
				break
			}
			if e.Kind == pointer.Release && d.out > d.long(gtx, th.l.win)/2 {
				d.Open = false
				d.Size = gtx.Metric.PxToDp(d.size) // as it was, for the next time
				if len(d.Stops) > 0 {
					d.Stop, d.Size = 0, gtx.Metric.PxToDp(d.stopAt(gtx, th.l.win, 0))
				}
			} else {
				d.out = 0
				if len(d.Stops) > 0 {
					d.Stop = d.nearest(gtx, th.l.win)
				}
			}
			d.held = false
		}
	}
}

func (th *Theme) drawerCard(gtx layout.Context, d *Drawer, w layout.Widget) {
	defer th.inCard()()
	size := gtx.Constraints.Max
	th.Frost(gtx, size, th.Corner())
	defer Shape(gtx, size, th.Corner()).Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, d) // takes the clicks beside what is in it, and the keys
	if d.bare {
		w(gtx)
		return
	}
	layout.UniformInset(SpaceXL).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = gtx.Dp(SmallHeight)
				return Middle(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: SmallHeight + SpaceS}.Layout(gtx, th.Strong(Subtitle, th.Fg1, d.Title).Layout)
				})
			}),
			layout.Rigid(layout.Spacer{Height: SpaceL}.Layout),
			layout.Flexed(1, w))
	})
	// After what is in it, so Tab gets to the X last.
	defer op.Offset(image.Pt(size.X-gtx.Dp(SpaceXL+SmallHeight), gtx.Dp(SpaceXL))).Push(gtx.Ops).Pop()
	gtx.Constraints.Min = image.Point{}
	th.SmallIconButton(gtx, &d.x, "dismiss", "Close", true)
}

// drawerGrip is the edge that drags, with a short bar to show that.
func (th *Theme) drawerGrip(gtx layout.Context, d *Drawer) {
	size := gtx.Constraints.Max
	near, in, wide, long := gtx.Dp(gripNear), gtx.Dp(drawerBarIn), gtx.Dp(drawerBar), gtx.Dp(drawerBarLong)
	c := th.Stroke1
	if d.hover || d.held {
		c = th.Fg3
	}
	area, bar := image.Rect(-near, 0, 2*in+wide, size.Y), image.Rect(in, (size.Y-long)/2, in+wide, (size.Y+long)/2)
	cursor := pointer.CursorColResize
	if d.upright() {
		area, bar = image.Rect(0, -near, size.X, 2*in+wide), image.Rect((size.X-long)/2, in, (size.X+long)/2, in+wide)
		cursor = pointer.CursorRowResize
	}
	// It is at the edge that is in the window.
	flip := func(r image.Rectangle) image.Rectangle {
		switch d.From {
		case FromLeft:
			return image.Rect(size.X-r.Max.X, r.Min.Y, size.X-r.Min.X, r.Max.Y)
		case FromTop:
			return image.Rect(r.Min.X, size.Y-r.Max.Y, r.Max.X, size.Y-r.Min.Y)
		}
		return r
	}
	bar = flip(bar)
	off := op.Offset(bar.Min).Push(gtx.Ops)
	Fill(gtx, bar.Size(), drawerBar/2, c)
	off.Pop()
	defer clip.Rect(flip(area)).Push(gtx.Ops).Pop()
	cursor.Add(gtx.Ops)
	event.Op(gtx.Ops, &d.grip)
}
