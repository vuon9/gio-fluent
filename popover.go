package rime

import (
	"cmp"
	"image"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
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
			th.opened(gtx, m, m.at, nil)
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
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(popoverMost), gtx.Dp(popoverHigh))}
	rec := op.Record(gtx.Ops)
	size := Appear(g, m.since, func(gtx layout.Context) layout.Dimensions {
		return th.Float(gtx, Clear, layout.UniformInset(SpaceM), w)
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

// Popover is a card with anything in it, beside the control that opens it: a few
// fields, a menu, a picture, or a popover of its own. While it is open nothing
// else takes a click. Esc, a click beside it, and Tab past its last control
// close it, and the keys go back to what had them. To close it from a button in
// it, make Open false.
type Popover struct {
	Button widget.Clickable // of the control that opens it, which you lay out
	Open   bool
	Side   PopoverSide      // where it goes when there is room
	Align  layout.Alignment // along that side: Start, Middle or End of the control
	Width  unit.Dp          // at the most: 320 when 0
	Focus  event.Tag        // what has the keys when it opens, such as the editor of a field in it; nil for none

	Arrow bool // a small arrow on the card points at the control

	// Through lets a click beside it, which closes it, be for what is there too, such
	// as a button. Without it the click only closes it.
	Through bool

	// Hover opens it when the pointer rests on the control, and closes it when
	// the pointer leaves both. From one that is open, the pointer goes on to the
	// next at once. Until a click on the control, it takes no keys
	// from what has them, and the rest of the window works.
	Hover bool

	// Preview is for a look at what the control goes to, such as a link. It opens
	// as with Hover, and when Tab comes to the control too. A click on the control
	// closes it, and is yours: ask Button for it.
	Preview bool

	scrim          widget.Clickable
	fence          fence
	shown          bool // it was open in the last frame
	loose          bool // it is, under the pointer
	shut           bool // it was closed, with the pointer still on the control
	back           event.Tag
	since          time.Time
	restAt, leftAt time.Time
	onAt           time.Time       // since when the pointer or the keys are on the control
	at, size       image.Point     // the pointer on the control, and how big that is
	org            image.Point     // where it is in the window, once the pointer was on it
	placed         bool            // it was
	box            image.Rectangle // the card, from the control
	glide          glide           // from the one that was open before it
	late           bool            // the keys may have to go back, once the click beside it is taken
}

// PopoverSide is a side of the control a Popover is of.
type PopoverSide int

const (
	PopoverBelow PopoverSide = iota
	PopoverAbove
	PopoverLeft
	PopoverRight
)

const (
	popoverRest = 300 * time.Millisecond // before one opens under the pointer
)

// Popover lays out control, which is a button with p.Button or anything else
// that p.Button is laid out in, and card beside it while p is open.
func (th *Theme) Popover(gtx layout.Context, p *Popover, control, card layout.Widget) layout.Dimensions {
	p.update(gtx, th)
	d := control(gtx)
	p.size = d.Size
	was := p.at
	track(gtx, &p.at, d.Size)
	if p.Button.Hovered() || p.at != was {
		p.org, p.placed = th.l.ptr.Sub(p.at), true
	}
	if !p.Open {
		return d
	}
	macro := op.Record(gtx.Ops)
	if !p.loose {
		th.l.last = p
		if !p.Through {
			everywhere(gtx, &p.scrim)
		}
	}
	g := gtx
	width := p.Width
	if width == 0 {
		width = popoverWide
	}
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(width), gtx.Dp(popoverHigh))}
	if th.l.win != (image.Point{}) {
		g.Constraints.Max = image.Pt(min(g.Constraints.Max.X, th.l.win.X-2*gtx.Dp(edge)), min(g.Constraints.Max.Y, th.l.win.Y-2*gtx.Dp(edge)))
	}
	rec := op.Record(gtx.Ops)
	gap := gtx.Dp(SpaceSNudge)
	if p.Arrow {
		gap = gtx.Dp(SpaceXXS + arrowHigh)
	}
	float := func(gtx layout.Context) layout.Dimensions {
		return th.Float(gtx, Clear, layout.UniformInset(SpaceM), card)
	}
	size := p.glide.draw(g, th, func(size image.Point) image.Point { return p.org.Add(p.beside(gtx, th, size, gap)) }, float, func(gtx layout.Context) layout.Dimensions {
		return Appear(gtx, p.since, func(gtx layout.Context) layout.Dimensions {
			d := float(gtx)
			if p.Arrow {
				at := p.beside(gtx, th, d.Size, gap)
				tip, out := p.points(gtx, image.Rectangle{Min: at, Max: at.Add(d.Size)})
				th.arrow(gtx, tip, out)
			}
			return d
		})
	}).Size
	call := rec.Stop()
	at := p.beside(gtx, th, size, gap)
	p.box = image.Rectangle{Min: at, Max: at.Add(size)}
	off := op.Offset(at).Push(gtx.Ops)
	stop := func(tag event.Tag) {
		if !p.loose {
			in := clip.Rect{}.Push(gtx.Ops) // takes no clicks
			event.Op(gtx.Ops, tag)
			in.Pop()
		}
	}
	stop(&p.fence.before)
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, p) // takes the keys, and the clicks beside what is on the card
	area.Pop()           // before the card, whose shadow goes past it
	call.Add(gtx.Ops)
	stop(&p.fence.after)
	off.Pop()
	op.Defer(gtx.Ops, macro.Stop())
	return d
}

// update takes what opens and closes p.
func (p *Popover) update(gtx layout.Context, th *Theme) {
	if !gtx.Enabled() { // nothing could close it
		p.Open = false
	}
	if p.Hover || p.Preview {
		p.hover(gtx, th)
	}
	if !p.Preview && p.Button.Clicked(gtx) {
		if p.Open && p.loose { // it is there already, and stays now
			p.loose = false
			p.take(gtx, th)
		} else {
			p.Open = !p.Open
		}
	}
	if p.scrim.Clicked(gtx) {
		p.Open = false
	}
	if at := th.l.ptr.Sub(p.org); p.Through && p.Open && !p.loose && th.l.press && th.onTop(p) && !at.In(p.box) && !at.In(image.Rectangle{Max: p.size}) {
		p.Open, p.shown, p.shut, p.late = false, false, true, true
		gtx.Execute(op.InvalidateCmd{})
	} else if p.late {
		if p.late = false; gtx.Source.Focus() == nil { // and not at what was clicked
			th.giveBack(gtx, p.back)
		}
	}
	for _, end := range []event.Tag{&p.fence.before, &p.fence.after} {
		for {
			ev, ok := gtx.Event(key.FocusFilter{Target: end})
			if !ok {
				break
			}
			if e, ok := ev.(key.FocusEvent); ok && e.Focus { // Tab left the card
				p.Open = false
			}
		}
	}
	for p.Open && th.onTop(p) && !th.MenuOpen() {
		ev, ok := gtx.Event(key.FocusFilter{Target: p}, key.Filter{Name: key.NameEscape})
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			p.Open = false
		}
	}
	switch {
	case p.Open && !p.shown:
		p.shown, p.since = true, gtx.Now
		if gtx.Source.Focus() == event.Tag(&p.Button) {
			p.org, p.placed = th.where(gtx, &p.Button, p.at), true
		}
		if !p.loose {
			p.take(gtx, th)
		}
	case !p.Open && p.shown:
		if !p.loose {
			th.giveBack(gtx, p.back)
		}
		p.shown, p.loose, p.shut = false, false, true
	}
}

// take gives p the keys.
func (p *Popover) take(gtx layout.Context, th *Theme) {
	p.back = th.had(gtx)
	tag := event.Tag(p)
	if p.Focus != nil {
		tag = p.Focus
	}
	gtx.Execute(key.FocusCmd{Tag: tag})
}

// hover opens p when the pointer rests on its control, and closes it when the
// pointer is off both.
func (p *Popover) hover(gtx layout.Context, th *Theme) {
	control := image.Rectangle{Max: p.size}.Add(p.org)
	on, rest := p.Button.Hovered(), cmp.Or(th.Waits.Popover, popoverRest)
	if p.Preview {
		on, rest = on || gtx.Focused(&p.Button) && th.l.quiet != &p.Button, th.Waits.tip()
	}
	if !on {
		p.shut, p.onAt = false, time.Time{}
	} else if p.onAt.IsZero() {
		p.onAt = gtx.Now
	}
	if h := p.Button.History(); p.Preview && on && len(h) > 0 && !h[len(h)-1].Start.Before(p.onAt) {
		p.Open, p.shut = false, true // it was pressed since the pointer came
	}
	wait := func(since *time.Time, d time.Duration) (over bool) {
		if since.IsZero() {
			*since = gtx.Now
		}
		if at := since.Add(d); gtx.Now.Before(at) {
			gtx.Execute(op.InvalidateCmd{At: at})
			return false
		}
		return true
	}
	switch {
	case p.Open && !p.loose, !p.Open && p.shown:
	case !p.Open && (!on || p.shut):
		p.restAt = time.Time{}
	case !p.Open:
		on := (p.Hover || th.Glide) && th.l.goesOn(p)
		p.glide = glide{}
		if was := th.l.pop; on {
			was.Open = false
			p.glide = glide{was.box.Add(was.org), gtx.Now}
		}
		if on || wait(&p.restAt, rest) {
			p.Open, p.loose, p.leftAt, th.l.pop = true, true, time.Time{}, p
		}
	case on || th.l.ptr.In(control) || th.l.ptr.In(p.box.Add(p.org)) || th.MenuOpen():
		p.leftAt = time.Time{}
	case wait(&p.leftAt, th.Waits.leave()):
		p.Open = false
	}
}

// goesOn says whether the pointer came to the control of p from that of another
// one that it opened, as in a row of them. Then p opens at once in place of it.
func (l *layer) goesOn(p *Popover) bool {
	was := l.pop
	return was != nil && was != p && was.Hover == p.Hover && was.Open && !l.ptr.In(was.box.Add(was.org))
}

// points is where the tip of the arrow is on a card at box, both from the control,
// and the way it points: at the middle of the control, but not at a corner of the
// card. It is in the coordinates of the card.
func (p *Popover) points(gtx layout.Context, box image.Rectangle) (tip, out image.Point) {
	high, keep, size := gtx.Dp(arrowHigh), gtx.Dp(RadiusL)+gtx.Dp(arrowWide)/2, box.Size()
	along := func(control, at, size int) int {
		return min(max(control/2-at, min(keep, size/2)), max(size-keep, size/2))
	}
	x, y := along(p.size.X, box.Min.X, size.X), along(p.size.Y, box.Min.Y, size.Y)
	switch {
	case box.Min.Y >= p.size.Y:
		return image.Pt(x, -high), image.Pt(0, -1)
	case box.Max.Y <= 0:
		return image.Pt(x, size.Y+high), image.Pt(0, 1)
	case box.Min.X >= p.size.X:
		return image.Pt(-high, y), image.Pt(-1, 0)
	}
	return image.Pt(size.X+high, y), image.Pt(1, 0)
}

// beside is where a card of size goes, from the control: on its side, or on the
// other one when there is no room for it, and inside the window.
func (p *Popover) beside(gtx layout.Context, th *Theme, size image.Point, gap int) image.Point {
	along := func(control, card int) int {
		switch p.Align {
		case layout.Middle:
			return (control - card) / 2
		case layout.End:
			return control - card
		}
		return 0
	}
	if p.Side == PopoverBelow || p.Side == PopoverAbove {
		x, y, flip := along(p.size.X, size.X), p.size.Y+gap, -size.Y-gap
		if p.Side == PopoverAbove {
			y, flip = flip, y
		}
		if p.placed {
			x, y = th.place(gtx, p.org, x, y, flip, size)
		}
		return image.Pt(x, y)
	}
	x, y, flip := p.size.X+gap, along(p.size.Y, size.Y), -size.X-gap
	if p.Side == PopoverLeft {
		x, flip = flip, x
	}
	if p.placed {
		fits := func(x int) bool {
			return p.org.X+x >= gtx.Dp(edge) && p.org.X+x+size.X <= th.l.win.X-gtx.Dp(edge)
		}
		if !fits(x) && fits(flip) {
			x = flip
		}
		x, y = th.place(gtx, p.org, x, y, y, size)
	}
	return image.Pt(x, y)
}
