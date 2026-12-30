package rime

import (
	"image"
	"image/color"
	"slices"
	"strconv"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
)

// The controls of panes and panels: the pane's bar, tabs, chips
// for filters, fold rows, a confirm in place of a row. Feature code uses
// these instead of drawing its own.

// PaneTitle is a TitleBar's lead: the pane's name.
func (th *Theme) PaneTitle(title string) layout.Widget {
	l := th.Strong(Body, th.Fg1, title)
	l.MaxLines = 1
	return l.Layout
}

// Tab is one tab of a row of tabs.
type Tab struct {
	Label  string
	Title  string // the hover title, when the label does not say it all
	Close  bool   // an X, dim until picked or hovered
	Italic bool   // a preview tab, which the next open replaces
	Dot    bool   // changed since it was last picked
	Bad    int    // errors in it, a red count after the label
	Card   bool   // Title shows as a hover card, its first line bold
	Off    bool   // it cannot be picked or closed now: dim, and the keys go past it
}

// Tabs keeps the clicks of a row of tabs and its scroll: tabs that do not
// fit scroll sideways, and the picked one scrolls into view.
type Tabs struct {
	// Wrap, when set, lays out tab i through it, for a right-click menu.
	Wrap func(gtx layout.Context, i int, w layout.Widget) layout.Dimensions
	// Upright puts them from the top down, each as wide as the room. At is then of
	// the pointer's Y.
	Upright      bool
	tabs, closes []widget.Clickable
	off          []bool // those that were Off last frame
	list         layout.List
	picked       int
	reveal       bool        // the picked tab is not all in view yet
	room         int         // the row's width last frame
	held         int         // the tab pressed, plus one; 0 for none
	from         image.Point // where it was pressed, in the window
	dragging     bool        // moved past a few dp since
	org          image.Point // the row's place in the window, while the pointer is on it
	at           image.Point // the pointer on the row, in its own coordinates
	xs           []int       // each tab shown's left and right edges, in the row's coordinates
	first        int         // the first tab shown
	lifted       bool        // the dragged tab moves along its own row
	place        int         // where the lifted tab goes: the tab it goes before, as for At
}

// along is what p is in the way the tabs go, and across in the other.
func (ts *Tabs) along(p image.Point) int {
	if ts.Upright {
		return p.Y
	}
	return p.X
}

func (ts *Tabs) across(p image.Point) int { return p.X + p.Y - ts.along(p) }

// pt is the point at along and across.
func (ts *Tabs) pt(along, across int) image.Point {
	if ts.Upright {
		return image.Pt(across, along)
	}
	return image.Pt(along, across)
}

// Lifted says a tab is being dragged along its own row: it follows the
// pointer and the others make room.
func (ts *Tabs) Lifted() bool { return ts.lifted }

// Place is the tab the lifted tab would go before, as At says, or -1.
func (ts *Tabs) Place() int {
	if !ts.lifted {
		return -1
	}
	return ts.place
}

// lift works out the lifted tab of this frame from the last frame's
// places: its left edge in the row (following the pointer), where it
// would go, and how far each other tab shown moves to make room.
func (ts *Tabs) lift(th *Theme, h, width int) (x int, shift []int) {
	held := ts.held - 1
	rel := th.l.ptr.Sub(ts.org)
	pi := held - ts.first
	ts.lifted = ts.dragging && held >= 0 && pi >= 0 && 2*pi+1 < len(ts.xs) && ts.across(rel) > -h/2 && ts.across(rel) < h
	if !ts.lifted {
		return 0, nil
	}
	x0, x1 := ts.xs[2*pi], ts.xs[2*pi+1]
	w := x1 - x0
	x = min(max(x0+ts.along(th.l.ptr.Sub(ts.from)), 0), max(width-w, 0))
	edge := x // its place among the others: the tabs whose middle its leading edge passed
	if x > x0 {
		edge = x + w
	}
	p := ts.first
	for i := 0; i+1 < len(ts.xs); i += 2 {
		if i/2 != pi && (ts.xs[i]+ts.xs[i+1])/2 < edge {
			p++
		}
	}
	ts.place = p // as At: the tab it goes before, counting itself
	if p >= held {
		ts.place = p + 1
	}
	shift = make([]int, len(ts.xs)/2)
	for i := range shift {
		j := ts.first + i
		switch {
		case j > held && j <= p:
			shift[i] = -w
		case j < held && j >= p:
			shift[i] = w
		}
	}
	return x, shift
}

// Drag reports a tab being dragged: pressed and moved more than 8 dp. It
// returns the tab, or -1, and whether it was let go this frame (a drop).
func (ts *Tabs) Drag(gtx layout.Context, th *Theme) (int, bool) {
	ts.grow(1)
	if ts.held == 0 {
		for i := range ts.tabs {
			if ts.tabs[i].Pressed() {
				ts.held, ts.from = i+1, th.l.ptr
			}
		}
		return -1, false
	}
	i := ts.held - 1
	if i < len(ts.tabs) && ts.tabs[i].Pressed() {
		if d := th.l.ptr.Sub(ts.from); !ts.dragging && d.X*d.X+d.Y*d.Y > gtx.Dp(dragSlop)*gtx.Dp(dragSlop) {
			ts.dragging = true
		}
		if ts.dragging {
			gtx.Execute(op.InvalidateCmd{})
			return i, false
		}
		return -1, false
	}
	dropped := ts.dragging
	ts.held, ts.dragging = 0, false
	if dropped {
		return i, true
	}
	return -1, false
}

// At is the tab under x in the window, -1 for none, len(tabs) past the
// last one.
func (ts *Tabs) At(x int) int {
	x -= ts.along(ts.org)
	for i := 0; i+1 < len(ts.xs); i += 2 {
		if x < ts.xs[i+1] {
			return ts.first + i/2
		}
	}
	return ts.first + len(ts.xs)/2
}

// Pointer is the pointer's place in the window.
func (th *Theme) Pointer() image.Point { return th.l.ptr }

// Clicked is the tab clicked this frame, or -1.
func (ts *Tabs) Clicked(gtx layout.Context, n int) int {
	i, _ := ts.Click(gtx, n)
	return i
}

// Click is the tab clicked this frame, or -1, and whether it was a double
// click (which keeps a preview tab).
func (ts *Tabs) Click(gtx layout.Context, n int) (int, bool) {
	ts.grow(n)
	for i := range n {
		if c, ok := ts.tabs[i].Update(ts.source(gtx, i)); ok {
			return i, c.NumClicks > 1
		}
	}
	return -1, false
}

// source is gtx for the events of tab i, which gets none while it is Off.
func (ts *Tabs) source(gtx layout.Context, i int) layout.Context {
	if i < len(ts.off) && ts.off[i] {
		return gtx.Disabled()
	}
	return gtx
}

// Overflow says whether some tabs did not fit last frame.
func (ts *Tabs) Overflow() bool {
	p := ts.list.Position
	return p.First > 0 || p.Offset > 0 || p.BeforeEnd
}

// Closed is the tab whose X was clicked this frame, or -1.
func (ts *Tabs) Closed(gtx layout.Context, n int) int {
	ts.grow(n)
	for i := range n {
		if ts.closes[i].Clicked(ts.source(gtx, i)) {
			return i
		}
	}
	return -1
}

// Tab is the clickable of tab i, for its own clicks (a double click).
func (ts *Tabs) Tab(i int) *widget.Clickable {
	ts.grow(i + 1)
	return &ts.tabs[i]
}

func (ts *Tabs) grow(n int) {
	for len(ts.tabs) < n {
		ts.tabs, ts.closes = append(ts.tabs, widget.Clickable{}), append(ts.closes, widget.Clickable{})
	}
}

// TabRow lays out tabs side by side, SmallHeight high: the picked one on a grey
// pill, the others dim until hovered. Read its clicks with ts.Clicked and
// ts.Closed. The arrow keys go to another tab, and Enter or Space picks it.
func (th *Theme) TabRow(gtx layout.Context, ts *Tabs, tabs []Tab, picked int) layout.Dimensions {
	defer th.tight()()
	ts.grow(len(tabs))
	ts.off = ts.off[:0]
	for _, t := range tabs {
		ts.off = append(ts.off, t.Off)
	}
	th.tabKeys(gtx, ts, picked)
	th.tabRevealNew(ts, picked)
	ts.list.Alignment, ts.list.Axis = layout.Middle, layout.Horizontal
	if ts.Upright {
		ts.list.Axis = layout.Vertical
		bar := th.l.bar
		th.l.bar.upright = true // the titles do not cover the next tab
		defer func() { th.l.bar = bar }()
	}
	gtx.Constraints.Min = image.Point{}
	th.tabHear(gtx, ts)
	ws := make([]int, len(tabs))
	liftX, shift := ts.lift(th, ts.across(gtx.Constraints.Max), ts.along(gtx.Constraints.Max))
	var lifted op.CallOp // the dragged tab, drawn over the others
	m := op.Record(gtx.Ops)
	d := ts.list.Layout(gtx, len(tabs), func(gtx layout.Context, i int) layout.Dimensions {
		return th.tabSlot(gtx, ts, tabs, picked, i, shift, ws, &lifted)
	})
	th.tabPlaces(ts, tabs, ws, d)
	th.tabShowPicked(gtx, ts, picked, d)
	call := m.Stop()
	call.Add(gtx.Ops)
	th.tabLiftDraw(gtx, ts, liftX, d, lifted)
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &ts.at)
	return d
}

// tabKeys makes the tabs that are not Off one stop for Tab, and the X of the
// one with the keys the next.
func (th *Theme) tabKeys(gtx layout.Context, ts *Tabs, picked int) {
	var bs []*widget.Clickable
	var at []int // the tab each is
	for i, off := range ts.off {
		if !off {
			bs, at = append(bs, &ts.tabs[i]), append(at, i)
		}
	}
	to := th.Arrows(gtx, bs, slices.Index(at, picked), false)
	for i := range ts.off {
		ts.closes[i].SkipTab = ts.tabs[i].SkipTab && !gtx.Focused(&ts.closes[i])
	}
	if to < 0 {
		return
	}
	if p := ts.list.Position; at[to] < p.First || at[to] >= p.First+p.Count { // only what is laid out has the keys
		ts.list.ScrollTo(at[to])
	}
}

func (th *Theme) tabRevealNew(ts *Tabs, picked int) {
	if picked != ts.picked && picked >= 0 { // a newly picked tab scrolls into view
		ts.picked, ts.reveal = picked, true
		if p := ts.list.Position; picked < p.First || picked >= p.First+p.Count-1 {
			ts.list.ScrollTo(max(picked-1, 0))
		}
	}
}

func (th *Theme) tabHear(gtx layout.Context, ts *Tabs) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &ts.at, Kinds: pointer.Move | pointer.Enter | pointer.Press})
		if !ok {
			return
		}
		ts.at = ev.(pointer.Event).Position.Round()
		ts.org = th.l.ptr.Sub(ts.at)
	}
}

func (th *Theme) tabSlot(gtx layout.Context, ts *Tabs, tabs []Tab, picked, i int, shift, ws []int, lifted *op.CallOp) layout.Dimensions {
	w := func(gtx layout.Context) layout.Dimensions {
		return th.tab(gtx, &ts.tabs[i], &ts.closes[i], tabs[i], i == picked, ts.Upright)
	}
	up := ts.lifted && i == ts.held-1
	var lm op.MacroOp
	if up {
		lm = op.Record(gtx.Ops)
	} else if k := i - ts.first; k >= 0 && k < len(shift) {
		defer op.Offset(ts.pt(shift[k], 0)).Push(gtx.Ops).Pop()
	}
	var d layout.Dimensions
	if ts.Wrap != nil {
		d = ts.Wrap(gtx, i, w)
	} else {
		d = w(gtx)
	}
	if up {
		*lifted = lm.Stop()
	}
	ws[i] = ts.along(d.Size)
	return d
}

func (th *Theme) tabPlaces(ts *Tabs, tabs []Tab, ws []int, d layout.Dimensions) {
	ts.xs, ts.first = ts.xs[:0], ts.list.Position.First
	x := -ts.list.Position.Offset
	for i := ts.list.Position.First; i < len(tabs) && i < ts.list.Position.First+ts.list.Position.Count; i++ {
		ts.xs, x = append(ts.xs, x, x+ws[i]), x+ws[i]
	}
	if room := ts.along(d.Size); room != ts.room { // a row that got shorter may cut the picked tab
		ts.room, ts.reveal = room, true
	}
}

func (th *Theme) tabShowPicked(gtx layout.Context, ts *Tabs, picked int, d layout.Dimensions) {
	if !ts.reveal || picked < 0 {
		return
	}
	pi := picked - ts.first
	switch {
	case pi < 0 || 2*pi+1 >= len(ts.xs): // out of the row
		ts.list.ScrollTo(picked)
	case ts.xs[2*pi] < 0 && ts.xs[2*pi+1] < ts.along(d.Size): // and all of it, not cut at the start
		ts.list.ScrollTo(picked)
	case ts.xs[2*pi+1] > ts.along(d.Size): // nor at the end
		ts.list.Position.Offset += ts.xs[2*pi+1] - ts.along(d.Size)
	default:
		ts.reveal = false
		return
	}
	gtx.Execute(op.InvalidateCmd{})
}

func (th *Theme) tabLiftDraw(gtx layout.Context, ts *Tabs, liftX int, d layout.Dimensions, lifted op.CallOp) {
	pi := ts.held - 1 - ts.first
	if !ts.lifted || pi < 0 || 2*pi >= len(ts.xs) {
		return
	}
	defer op.Offset(ts.pt(liftX, 0)).Push(gtx.Ops).Pop()
	size := ts.pt(ts.xs[2*pi+1]-ts.xs[2*pi]-gtx.Dp(SpaceXXS), ts.across(d.Size)) // a solid pill under it, so it covers the tabs it passes
	Fill(gtx, size, RadiusC, th.Bg4)
	lifted.Add(gtx.Ops)
}

func (th *Theme) tab(gtx layout.Context, c, x *widget.Clickable, t Tab, picked, upright bool) layout.Dimensions {
	if t.Off {
		gtx = gtx.Disabled()
	}
	defer th.dim(gtx)()
	if upright {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
	} else {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(tabWidest))
	}
	d := th.press(gtx, c, semantic.Button, "", RadiusC, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(picked).Add(gtx.Ops)
		bg, fg := transparent, th.Fg2
		switch {
		case picked:
			bg, fg = th.Picked, th.Fg1
		case c.Hovered() || x.Hovered():
			bg = th.Hover
		}
		in := layout.Inset{Left: SpaceM, Right: SpaceM}
		if t.Close {
			in.Right = SpaceSNudge
		}
		return Panel(gtx, bg, transparent, RadiusC, layout.Inset{}, tall(SmallHeight, in, func(gtx layout.Context) layout.Dimensions { return th.tabFace(gtx, c, x, t, picked, upright, fg) }))
	})
	if t.Title != "" {
		if t.Card {
			t.Title = "\x01" + t.Title
		}
		th.TipFor(gtx, c, d, t.Title, false)
	}
	if upright {
		d.Size.Y += gtx.Dp(SpaceXXS)
	} else {
		d.Size.X += gtx.Dp(SpaceXXS)
	}
	return d
}

func (th *Theme) tabFace(gtx layout.Context, c, x *widget.Clickable, t Tab, picked, upright bool, fg color.NRGBA) layout.Dimensions {
	label := layout.Rigid
	if upright { // what comes after it is at the end
		label = func(w layout.Widget) layout.FlexChild { return layout.Flexed(1, w) }
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		label(func(gtx layout.Context) layout.Dimensions {
			l := th.Label(List, fg, t.Label) // as strong when not picked: the tabs after it stay in place
			if t.Italic {
				l.Font.Style = font.Italic
			}
			if t.Close && !upright { // what the X leaves
				gtx.Constraints.Max.X -= gtx.Dp(icon16 + SpaceXS)
			}
			if t.Bad > 0 && !upright {
				gtx.Constraints.Max.X -= gtx.Dp(icon16 + SpaceXS)
			}
			return l.Layout(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if t.Bad == 0 {
				return layout.Dimensions{}
			}
			return layout.Inset{Left: SpaceSNudge}.Layout(gtx, th.Strong(Caption, th.Danger, strconv.Itoa(t.Bad)).Layout)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.tabClose(gtx, c, x, t, picked) }),
	)
}

func (th *Theme) tabClose(gtx layout.Context, c, x *widget.Clickable, t Tab, picked bool) layout.Dimensions {
	if !t.Close {
		return layout.Dimensions{}
	}
	return layout.Inset{Left: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		size, hov := image.Pt(gtx.Dp(icon16), gtx.Dp(icon16)), c.Hovered() || x.Hovered()
		if t.Dot && !picked && !hov {
			defer op.Offset(image.Pt((size.X-gtx.Dp(smallDot))/2, (size.Y-gtx.Dp(smallDot))/2)).Push(gtx.Ops).Pop()
			Fill(gtx, image.Pt(gtx.Dp(smallDot), gtx.Dp(smallDot)), smallDot/2, th.BrandFg)
			return layout.Dimensions{Size: size}
		}
		return th.press(gtx, x, semantic.Button, "Close "+t.Label, RadiusC, func(gtx layout.Context) layout.Dimensions {
			fg := th.Fg3
			if picked || hov {
				fg = th.Fg2
			}
			if x.Hovered() {
				Fill(gtx, size, RadiusC, th.Pressed)
			}
			defer op.Offset(image.Pt(gtx.Dp((icon16-icon12)/2), gtx.Dp((icon16-icon12)/2))).Push(gtx.Ops).Pop()
			Icon(gtx, "dismiss", icon12, fg)
			return layout.Dimensions{Size: size}
		})
	})
}

// Chips is one look for filters: a row of outlines, the picked one filled.
// off[i] dims a chip that has nothing to show (it still takes clicks); off is
// nil when all have something. The arrow keys pick the next one, or with none
// picked only go to it.
func (th *Theme) Chips(gtx layout.Context, bs []*widget.Clickable, labels []string, picked int, off []bool) layout.Dimensions {
	if th.l.fixed && len(bs) > 0 {
		bs[0].SkipTab = false
		return th.asFixed(gtx, bs[0], RadiusC, func(gtx layout.Context) layout.Dimensions { return th.Chips(gtx, bs, labels, picked, off) })
	}
	defer th.dim(gtx)()
	th.Arrows(gtx, bs, picked, picked >= 0)
	kids := make([]layout.FlexChild, len(bs))
	for i, b := range bs {
		kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.press(gtx, b, semantic.RadioButton, "", RadiusC, func(gtx layout.Context) layout.Dimensions {
					semantic.SelectedOp(i == picked).Add(gtx.Ops)
					bg, border, fg := transparent, th.Stroke2, th.Fg2
					switch {
					case i == picked:
						bg, border, fg = th.Picked, th.Stroke1, th.Fg1
					case th.l.still:
						border, fg = transparent, th.Fg3
					case i < len(off) && off[i]:
						fg = th.Disabled
					case b.Hovered():
						bg = th.Hover
					}
					return Panel(gtx, bg, border, RadiusC, layout.Inset{Top: SpaceXS, Bottom: SpaceXS, Left: SpaceM, Right: SpaceM}, th.Line(List, fg, labels[i]).Layout)
				})
			})
		})
	}
	gtx.Constraints.Min = image.Point{}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
}

// Section is a fold row inside a panel: a chevron and the section's
// title, then acts at its right end. A click on it folds or unfolds; the
// caller keeps folded. In a disabled gtx it is dim.
func (th *Theme) Section(gtx layout.Context, c *widget.Clickable, title string, folded bool, acts ...layout.FlexChild) layout.Dimensions {
	icon := "chevron_down"
	if folded {
		icon = "chevron_right"
	}
	kids := append([]layout.FlexChild{layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		defer th.dim(gtx)() // not acts, which are dim by themselves
		return th.press(gtx, c, semantic.Button, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Inset{Top: SpaceS, Bottom: SpaceS, Left: SpaceM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon12, th.Fg3) }),
					layout.Rigid(layout.Spacer{Width: SpaceSNudge}.Layout),
					layout.Flexed(1, th.Strong(Caption, th.Fg2, title).Layout),
				)
			})
		})
	})}, acts...)
	return layout.Inset{Right: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
}

// Confirm is the question in place of the row it asks about, with Cancel
// and the action as a danger button.
func (th *Theme) Confirm(gtx layout.Context, question, action string, yes, no *widget.Clickable) layout.Dimensions {
	return th.ConfirmChoices(gtx, question, []string{action}, []*widget.Clickable{yes}, no)
}

// ConfirmChoices is a Confirm with more than one way to do it: the first
// action is the danger button, the others plain buttons before it.
func (th *Theme) ConfirmChoices(gtx layout.Context, question string, actions []string, bs []*widget.Clickable, no *widget.Clickable) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	kids := []layout.FlexChild{
		layout.Flexed(1, th.Text(Body, th.Fg1, question).Layout),
		layout.Rigid(layout.Spacer{Width: SpaceS}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.SmallButton(gtx, no, Subtle, "Cancel") }),
	}
	for i := len(actions) - 1; i >= 0; i-- {
		kids = append(kids, layout.Rigid(layout.Spacer{Width: SpaceXS}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if i == 0 {
				return th.SmallButton(gtx, bs[i], Danger, actions[i])
			}
			return th.SmallButton(gtx, bs[i], Standard, actions[i])
		}))
	}
	return Panel(gtx, th.DangerBg, transparent, RadiusL, layout.Inset{Top: SpaceS, Bottom: SpaceS, Left: SpaceL, Right: SpaceS}, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
}

// mix is a with b laid over it at alpha.
func mix(a, b color.NRGBA, alpha uint8) color.NRGBA {
	f := func(x, y uint8) uint8 { return uint8((int(x)*(255-int(alpha)) + int(y)*int(alpha)) / 255) }
	return color.NRGBA{R: f(a.R, b.R), G: f(a.G, b.G), B: f(a.B, b.B), A: 0xff}
}

// SegmentedUpright is a Segmented from the top down, as wide as its longest label.
// The titles in tips are at the right.
func (th *Theme) SegmentedUpright(gtx layout.Context, bs []*widget.Clickable, labels, tips []string, picked int) layout.Dimensions {
	r := min(RadiusC, ControlHeight/2) // as round as its first choice, and no oval
	if th.l.fixed && len(bs) > 0 {
		bs[0].SkipTab = false
		return th.asFixed(gtx, bs[0], r, func(gtx layout.Context) layout.Dimensions { return th.SegmentedUpright(gtx, bs, labels, tips, picked) })
	}
	defer th.dim(gtx)()
	th.Arrows(gtx, bs, picked, picked >= 0)
	wide := 0
	for _, l := range labels {
		wide = max(wide, widthOf(wideOf(gtx), th.Label(List, th.Fg1, l).Layout)+gtx.Dp(2*SpaceM))
	}
	wide = min(wide, gtx.Constraints.Max.X-gtx.Dp(2*SpaceXXS))
	bar := th.l.bar
	th.l.bar.upright = true
	defer func() { th.l.bar = bar }()
	kids := make([]layout.FlexChild, len(bs))
	for i, b := range bs {
		kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = wide
			d := th.segment(gtx, b, labels[i], i == picked, false)
			if i < len(tips) {
				th.TipFor(gtx, b, d, tips[i], false)
			}
			return d
		})
	}
	gtx.Constraints.Min = image.Point{}
	return th.shell(gtx, th.Control, func(bg color.NRGBA) layout.Dimensions {
		return Panel(gtx, bg, transparent, r, layout.UniformInset(SpaceXXS), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		})
	})
}

// SegmentedFill is a Segmented whose choices share the width given, for a
// switch that fills its place. tips are the hover titles, nil for none.
func (th *Theme) SegmentedFill(gtx layout.Context, bs []*widget.Clickable, labels, tips []string, picked int) layout.Dimensions {
	if th.l.fixed && len(bs) > 0 {
		bs[0].SkipTab = false
		return th.asFixed(gtx, bs[0], RadiusC, func(gtx layout.Context) layout.Dimensions { return th.SegmentedFill(gtx, bs, labels, tips, picked) })
	}
	defer th.dim(gtx)()
	th.Arrows(gtx, bs, picked, picked >= 0)
	kids := make([]layout.FlexChild, 0, 2*len(bs))
	for i, b := range bs {
		if i > 0 {
			kids = append(kids, layout.Rigid(layout.Spacer{Width: SpaceXXS}.Layout))
		}
		kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			d := th.segment(gtx, b, labels[i], i == picked, true)
			if i < len(tips) {
				th.TipFor(gtx, b, d, tips[i], false)
			}
			return d
		}))
	}
	return th.shell(gtx, th.Control, func(bg color.NRGBA) layout.Dimensions {
		return Panel(gtx, bg, transparent, RadiusC, layout.UniformInset(SpaceXXS), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx, kids...)
		})
	})
}

// segment is one choice of a segmented switch: the picked one a raised
// card on the track, lighter than it in dark mode too.
func (th *Theme) segment(gtx layout.Context, b *widget.Clickable, label string, picked, fill bool) layout.Dimensions {
	return th.press(gtx, b, semantic.RadioButton, "", RadiusC, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(picked).Add(gtx.Ops)
		bg, border, fg := transparent, transparent, th.Fg2
		if picked {
			bg, border, fg = white, th.Stroke2, th.Fg1
			if th.Dark {
				bg, border = th.Pressed, transparent
			}
		} else if b.Hovered() {
			bg = th.Hover
		}
		in, size := layout.Inset{Left: SpaceM, Right: SpaceM}, List
		if fill {
			in, size = layout.Inset{}, Body
		}
		return Panel(gtx, bg, border, RadiusC, layout.Inset{}, tall(ControlHeight-2*SpaceXXS, in, func(gtx layout.Context) layout.Dimensions {
			l := th.Label(size, fg, label) // as strong when not picked, to keep its width
			if fill {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				l.Alignment = text.Middle
			}
			return l.Layout(gtx)
		}))
	})
}

// DropZone tints r, where a dragged tab would go.
func (th *Theme) DropZone(gtx layout.Context, r image.Rectangle) {
	c := th.Brand
	c.A = 0x38
	paint.FillShape(gtx.Ops, c, clip.Rect(r).Op())
}
