package rime

import (
	"image"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// The popup layer: menus, context menus, tips and toasts draw over every
// pane, one menu open at a time, kept inside the window. Gio gives no
// window position for a widget, so the layer follows the pointer in
// window coordinates (a pass-through area over everything) and each
// popup learns where its button is from the pointer's position on it.

// layer is the popup layer's state, kept in the theme.
type layer struct {
	win   image.Point // the window's size
	ptr   image.Point // the pointer, in window coordinates
	open  *Menu       // the one menu open
	tip   string      // the title hovered, and since when
	tipAt time.Time
	tipOn bool // a tip asked to show this frame
	tips  map[string]*image.Point
	// The title that shows: whether it is there after its rest, when it went,
	// and one that a press sent away until the pointer and the keys leave it.
	tipSeen, tipKept bool
	tipGone, tipOver time.Time // and since when it is asked for
	tipShut          string
	tipOf            *widget.Clickable // the control of the title that shows, nil for a Tip
	tipOrg           image.Point       // where that control is in the window
	tipBox           image.Rectangle   // the title, with the gap up to the control
	tipAtPtr         bool              // the pointer brought it
	tipPlace         TipPlace          // where the titles go in what is laid out
	tipPtr, ptrTip   bool              // the pointer is on a control with a title, in the last frame and in this one
	quiet            event.Tag         // what the keys went back to after a popup, which does not show its title
	tight            bool              // focus rings stay inside
	keyed            *widget.Clickable // what the arrow keys pick, clicked for the next frame
	back             event.Tag         // what the keys were given back to in this frame
	gave             bool              // they were
	top              event.Tag         // the dialog or palette over all others in the last frame
	last             event.Tag         // the one laid out last in this frame
	held             event.Tag         // what had the keys when it was disabled
	press            bool              // a press came in this frame, at ptr
	lists            bool              // a field had its list open in the last frame
	list             bool              // and in this one
	dim              bool              // what is laid out is dim already
	card             bool              // it lies on a pane that floats over the window
	morph            *morph            // how the next Float is drawn, nil for as it is
	tipGlide         glide             // of the title that shows
	fixed            bool              // it is in a ReadOnly
	still            bool              // it is a control there, which looks like one that only shows its value
	fill             bool              // it is in a FieldOf, where a select and a date picker take the least width they are given
	wrong            bool              // and that has an error
	drawers          []*Drawer         // those over the window in the last frame, the lowest first
	drawn            []*Drawer         // and in this one
	find             *Find             // the one that is open
	finds            bool              // it was laid out in this frame
	findHigh         int               // how much of the top it takes
	reads            []Findable        // what it finds in, in this frame
	within           []step            // what is laid out scrolls in these
	frame            int               // how many there were
	scaled           bool              // what is laid out is drawn smaller
	bar              barIn             // the Toolbar that is laid out
	tabTo            event.Tag         // where Tab went from a Toolbar
	pop              *Popover          // the last one that opened under the pointer
	side             *SideColumn       // the folded one whose button the next TitleBar takes
}

// barIn is what the controls in a Toolbar go by.
type barIn struct {
	on      bool // they are in one, whose arrow keys go to all in it
	upright bool // it goes from the top down
	wide    int  // its buttons with a text, when it is upright
	most    int  // what the widest of them needs
	texts   bool // it counts in lacks how much wider all of its texts would make it
	lacks   int
	icons   bool // what has an icon and a text shows only its icon
	offToo  bool // its keys go to what is disabled too, with source
	source  input.Source
}

const (
	tipDelay = 500 * time.Millisecond // before the title of a control shows under the pointer
	tipWarm  = 400 * time.Millisecond // after one went, when the next shows at once
)

// Begin starts a frame of the window: gtx is the whole window's.
func (th *Theme) Begin(gtx layout.Context) {
	l := &th.l
	l.win, l.press = gtx.Constraints.Max, false
	if l.frame++; l.frame == 1 {
		gtx.Execute(op.InvalidateCmd{}) // a sum beside a list may be drawn before the list is worked out
	}
	l.lists, l.list = l.list, false
	if gtx.Source.Focus() != l.tabTo {
		l.tabTo = nil
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: l, Kinds: pointer.Move | pointer.Press | pointer.Drag | pointer.Release | pointer.Enter})
		if !ok {
			break
		}
		e := ev.(pointer.Event)
		l.ptr = e.Position.Round()
		l.press = l.press || e.Kind == pointer.Press
	}
	if !l.tipOn {
		if l.tipSeen {
			l.tipGone = gtx.Now
		}
		l.tip, l.tipSeen = "", false
	}
	if !l.tipKept {
		l.tipShut = ""
	}
	l.tipPtr = l.ptrTip
	l.tipOn, l.tipKept, l.ptrTip = false, false, false
}

// End ends the frame: the layer's pointer area, over everything else
// and passing every event on.
func (th *Theme) End(gtx layout.Context) {
	if c := th.l.keyed; c != nil { // now, as laying it out would have taken the click
		c.Click()
		th.l.keyed = nil
	}
	if !th.l.gave && gtx.Source.Focus() != th.l.quiet {
		th.l.quiet = nil
	}
	th.l.back, th.l.gave = nil, false
	th.l.top, th.l.last = th.l.last, nil
	if !th.l.finds {
		th.l.find, th.l.findHigh = nil, 0
	}
	th.l.finds, th.l.reads = false, th.l.reads[:0]
	th.l.drawers, th.l.drawn = th.l.drawn, th.l.drawers[:0]
	if f := gtx.Source.Focus(); f != nil && f != th.l.held {
		th.l.held = nil
	}
	m := op.Record(gtx.Ops)
	p := pointer.PassOp{}.Push(gtx.Ops)
	a := clip.Rect{Max: th.l.win}.Push(gtx.Ops)
	event.Op(gtx.Ops, &th.l)
	a.Pop()
	p.Pop()
	op.Defer(gtx.Ops, m.Stop())
}

// had is what has the keys, for a popup that opens to give them back to.
func (th *Theme) had(gtx layout.Context) event.Tag {
	if th.l.gave { // by another popup, and it takes until the next frame
		return th.l.back
	}
	return gtx.Source.Focus()
}

// giveBack gives the keys to was, which had them before a popup, or to Back.
func (th *Theme) giveBack(gtx layout.Context, was event.Tag) {
	if th.Back != nil {
		was = th.Back
	}
	th.l.back, th.l.gave, th.l.quiet = was, true, was
	gtx.Execute(key.FocusCmd{Tag: was})
}

// onTop says whether no other dialog lies over the dialog or the palette at
// tag, so that Esc is for it.
func (th *Theme) onTop(tag event.Tag) bool { return th.l.top == nil || th.l.top == tag }

// track keeps *at as the pointer's position over an area of size, in its
// own coordinates; with the layer's pointer it gives the area's place in
// the window.
func track(gtx layout.Context, at *image.Point, size image.Point) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: at, Kinds: pointer.Move | pointer.Press | pointer.Enter | pointer.Drag})
		if !ok {
			break
		}
		*at = ev.(pointer.Event).Position.Round()
	}
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, at)
}

// locate makes *org the place in the window of an area of size, wherever the
// pointer and the keys are. It says whether that is known, which takes a frame.
func locate(gtx layout.Context, org *image.Point, size image.Point) bool {
	b := gtx.Source.Bounds(org)
	*org = b.Min
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, org)
	return !b.Empty()
}

// across says whether what starts at x in the window and is wide has room there.
func (th *Theme) across(gtx layout.Context, x, wide int) bool {
	return x >= gtx.Dp(edge) && x+wide <= th.l.win.X-gtx.Dp(edge)
}

// place moves a popup of size, wanted at (x, y) from an origin at org in
// the window, inside the window: flip is where it goes when it would
// cross the bottom (or the top), then it is pushed in from the edges.
func (th *Theme) place(gtx layout.Context, org image.Point, x, y, flipY int, size image.Point) (int, int) {
	win, e := th.l.win, gtx.Dp(edge)
	if win == (image.Point{}) {
		return x, y
	}
	if top := org.Y + y; top+size.Y > win.Y-e || top < e {
		if f := org.Y + flipY; f >= e && f+size.Y <= win.Y-e {
			y = flipY
		}
	}
	if over := org.Y + y + size.Y - (win.Y - e); over > 0 {
		y -= over
	}
	if under := e - (org.Y + y); under > 0 {
		y += under
	}
	if over := org.X + x + size.X - (win.X - e); over > 0 {
		x -= over
	}
	if under := e - (org.X + x); under > 0 {
		x += under
	}
	return x, y
}

// TextPlace is a place in the text of an area whose origin is at Org in the
// window: where a character starts, and its line's top and bottom.
type TextPlace struct {
	Org            image.Point
	X, Top, Bottom int
	Over           bool // the card goes over the line, else under it
	Live           bool // the card takes events
}

// TextCard floats w beside a place in a text, on the other side of its line
// when it does not fit. It fades in from since.
func (th *Theme) TextCard(gtx layout.Context, at TextPlace, since time.Time, w layout.Widget) {
	macro := op.Record(gtx.Ops)
	rec := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(cardWide), gtx.Dp(cardHigh))}
	d := Appear(g, since, func(gtx layout.Context) layout.Dimensions {
		if !at.Live {
			gtx = gtx.Disabled()
		}
		return th.Float(gtx, th.Frosted, layout.Inset{Top: SpaceS, Bottom: SpaceS, Left: SpaceMNudge, Right: SpaceMNudge}, w)
	})
	card := rec.Stop()
	gap := gtx.Dp(SpaceXS)
	under, over := at.Bottom+gap, at.Top-gap-d.Size.Y
	if at.Over {
		under, over = over, under
	}
	x, y := th.place(gtx, at.Org, at.X-gtx.Dp(SpaceMNudge), under, over, d.Size)
	off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	card.Add(gtx.Ops)
	off.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}

// Layer is a window's popup layer, for an app with more than one window:
// each window swaps its own in for its frames (SwapLayer before Begin,
// and again after End).
type Layer struct{ l layer }

// SwapLayer swaps the theme's popup layer with l.
func (th *Theme) SwapLayer(l *Layer) { th.l, l.l = l.l, th.l }
