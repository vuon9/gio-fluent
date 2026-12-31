package rime

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Toasts are the layer's notes and errors: a stack at the top right over
// the panels, newest at the top, each kept until its X, Clear all
// or its action, or for a while (Toast.For). One that is dragged to its side of
// the window goes too. The stack hides into the bell
// and a new toast shows it again. Keys and menus never close one.
//
// F6 goes to the newest one, and back to where the keys were. While the pointer
// or the keys are on the stack, none goes by itself.
type Toasts struct {
	List []Toast // oldest first
	Off  bool    // hidden into the window bar
	// Corner is another corner of the window for the stack. At the bottom the newest
	// is the lowest one.
	Corner ToastCorner
	Most   int // how many show at once, 5 when it is 0. Older ones wait under them

	n    int
	btns map[string]*widget.Clickable

	over, held bool      // the pointer is on the stack, and the time stands still
	now        time.Time // of the last frame
	back       event.Tag // what had the keys before F6
	drags      map[int]*toastDrag
	wide       int // of a toast, in the last frame
}

// ToastCorner is a corner of the window.
type ToastCorner int

const (
	ToastTopRight ToastCorner = iota
	ToastTopLeft
	ToastBottomRight
	ToastBottomLeft
)

func (c ToastCorner) left() bool   { return c == ToastTopLeft || c == ToastBottomLeft }
func (c ToastCorner) bottom() bool { return c == ToastBottomRight || c == ToastBottomLeft }

// toastDrag is a toast on its way to the side.
type toastDrag struct {
	drag gesture.Drag
	from float32   // where it was pressed
	by   float32   // how far it is from its place
	let  time.Time // when it was let go, zero while it is held
	away bool      // it goes, and not back
}

// toastGo is how long a toast takes away or back once it is let go.
const toastGo = 160 * time.Millisecond

// at is how far a toast is from its place now, on its way to out or back.
func (d *toastDrag) at(gtx layout.Context, out float32) float32 {
	if d.by == 0 || d.let.IsZero() {
		return d.by
	}
	left := 1 - float32(gtx.Now.Sub(d.let))/float32(toastGo)
	if left <= 0 {
		left = 0
	} else {
		gtx.Execute(op.InvalidateCmd{})
	}
	left *= left * left // quick at first, then slow
	if d.away {
		return out - (out-d.by)*left
	}
	return d.by * left
}

func (ts *Toasts) dragging() bool {
	for _, d := range ts.drags {
		if d.drag.Dragging() {
			return true
		}
	}
	return false
}

// dragged takes the drags, and says whether the toast with this ID is gone now.
func (ts *Toasts) dragged(gtx layout.Context, id int) bool {
	d := ts.drags[id]
	if d == nil {
		return false
	}
	side := float32(1)
	if ts.Corner.left() {
		side = -1
	}
	for {
		e, ok := d.drag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		if d.away {
			continue
		}
		switch e.Kind {
		case pointer.Press:
			d.from, d.by, d.let = e.Position.X, 0, time.Time{}
		case pointer.Drag:
			d.by = max((e.Position.X-d.from)*side, 0)
		default:
			d.let, d.away = gtx.Now, e.Kind == pointer.Release && d.by > float32(ts.wide)/4
		}
	}
	return d.away && gtx.Now.Sub(d.let) >= toastGo
}

// Toast is one note or error, with an optional action button.
type Toast struct {
	ID     int
	Tone   Tone
	Err    bool   // the same as Tone: Error
	Busy   bool   // a spinner in place of the icon, until Toasts.Change says how it went
	Title  string // over the text, "" for none
	Text   string
	Action string        // the button's label, "" for none
	Do     func()        // what the button does. The toast closes, unless this changes it
	For    time.Duration // how long it stays, 0 until it is closed
	at     time.Time     // when it first showed
	end    time.Time     // when it goes, set once it shows
	rev    int           // how often it was changed
}

// toastsShown is how many toasts the stack shows, but for Toasts.Most.
const toastsShown = 5

// toastsTop keeps the stack under the panes' title bars, and toastsSide in the
// pane it is over.
func toastsTop() unit.Dp  { return TitleBarHeight + paneGap + SpaceMNudge }
func toastsSide() unit.Dp { return paneGap + SpaceM }

// Add shows a toast; the same text again moves to the top. It returns the ID of
// the toast, for Change.
func (ts *Toasts) Add(t Toast) int {
	ts.List = slices.DeleteFunc(ts.List, func(o Toast) bool { return o.Text == t.Text && o.Title == t.Title })
	ts.n++
	t.ID = ts.n
	ts.List = append(ts.List, t)
	ts.Off = false
	return t.ID
}

// Change puts t in place of the toast with this ID, such as "Uploaded" for the
// Busy one that said "Uploading", and starts its time again. When that one was
// closed, t is added.
func (ts *Toasts) Change(id int, t Toast) int {
	i := slices.IndexFunc(ts.List, func(o Toast) bool { return o.ID == id })
	if i < 0 {
		return ts.Add(t)
	}
	t.ID, t.at, t.rev = id, ts.List[i].at, ts.List[i].rev+1
	ts.List[i] = t
	return id
}

// expire drops the toasts whose time is over, and asks for the frame the
// next one goes in.
func (ts *Toasts) expire(gtx layout.Context) {
	if ts.held {
		for i := range ts.List {
			if t := &ts.List[i]; !t.end.IsZero() {
				t.end = t.end.Add(gtx.Now.Sub(ts.now))
			}
		}
	}
	ts.now = gtx.Now
	ts.List = slices.DeleteFunc(ts.List, func(t Toast) bool { return !t.end.IsZero() && !gtx.Now.Before(t.end) })
	for i := range ts.List {
		t := &ts.List[i]
		if t.at.IsZero() {
			t.at = gtx.Now
		}
		if t.For == 0 {
			continue
		}
		if t.end.IsZero() {
			t.end = gtx.Now.Add(t.For)
		}
		gtx.Execute(op.InvalidateCmd{At: t.end})
	}
}

func (ts *Toasts) btn(key string) *widget.Clickable {
	if ts.btns == nil {
		ts.btns = map[string]*widget.Clickable{}
	}
	b := ts.btns[key]
	if b == nil {
		b = new(widget.Clickable)
		ts.btns[key] = b
	}
	return b
}

// forget drops the buttons and drags of the toasts that are gone. It comes after
// toastClicks, which finds the keys on a button of a toast that is gone.
func (ts *Toasts) forget() {
	if len(ts.btns) <= 3+2*len(ts.List) { // bell, hide and clear, and two for each toast
		return
	}
	btns, drags := ts.btns, ts.drags
	ts.btns, ts.drags = map[string]*widget.Clickable{}, map[int]*toastDrag{}
	keep := func(name string) {
		if b := btns[name]; b != nil {
			ts.btns[name] = b
		}
	}
	keep("bell")
	keep("hide")
	keep("clear")
	for _, t := range ts.List {
		keep(fmt.Sprint("x", t.ID))
		keep(fmt.Sprint("a", t.ID))
		if d := drags[t.ID]; d != nil {
			ts.drags[t.ID] = d
		}
	}
}

// ToastStack draws the stack: the newest toasts, under a slim head (the
// count, Clear all, Hide) when there is more than one. A toast's action
// closes it. Lay it out in layout.NE over the whole window, also for another Corner.
func (th *Theme) ToastStack(gtx layout.Context, ts *Toasts) layout.Dimensions {
	th.toastClicks(gtx, ts)
	th.toastKey(gtx, ts)
	ts.forget()
	ts.hovers(gtx)
	ts.expire(gtx)
	ts.held = !ts.Off && len(ts.List) > 0 && (ts.over || ts.keyed(gtx) != "" || ts.dragging())
	if len(ts.List) == 0 || ts.Off {
		ts.wide = 0
		return layout.Dimensions{}
	}
	room := gtx.Constraints.Max
	gtx.Constraints.Min = image.Point{}
	side := gtx.Dp(toastsSide())
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-2*side, gtx.Dp(toastWide)) - side
	shown := ts.List[max(0, len(ts.List)-cmp.Or(ts.Most, toastsShown)):]
	// As wide as the widest one needs, and no narrower again while there are any.
	for _, t := range shown {
		needs, _ := th.toastNeeds(gtx, t)
		ts.wide = max(ts.wide, needs)
	}
	if len(ts.List) > 1 {
		ts.wide = max(ts.wide, gtx.Dp(toastHeadWide))
	}
	ts.wide = min(ts.wide, gtx.Constraints.Max.X)
	gtx.Constraints.Max.X = ts.wide + side
	var kids []layout.FlexChild
	if len(ts.List) > 1 {
		kids = append(kids, layout.Rigid(th.toastHead(ts, shown)))
	}
	for _, t := range slices.Backward(shown) {
		kids = append(kids, layout.Rigid(layout.Spacer{Height: SpaceS}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Appear(gtx, t.at, func(gtx layout.Context) layout.Dimensions { return th.toastSlot(gtx, ts, t) })
		}))
	}
	in := layout.Inset{Right: toastsSide(), Left: toastsSide(), Top: toastsTop()}
	if !ts.Corner.left() { // a Find is there
		in.Top += gtx.Metric.PxToDp(th.l.findHigh)
	}
	if ts.Corner.bottom() {
		in.Top, in.Bottom = 0, toastsSide()
		slices.Reverse(kids)
		gtx.Constraints.Max.Y = 1e6 // the newest has room first, and the oldest go over the top
	}
	if ts.Corner.left() {
		in.Right = 0
	} else {
		in.Left = 0
	}
	m := op.Record(gtx.Ops)
	d := in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		d := layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		defer pointer.PassOp{}.Push(gtx.Ops).Pop() // the clicks go to the toasts
		defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, ts)
		return d
	})
	stack := m.Stop()
	at := image.Point{}
	if ts.Corner != ToastTopRight { // else the app put it there
		if !ts.Corner.left() {
			at.X = room.X - d.Size.X
		}
		if ts.Corner.bottom() {
			at.Y = room.Y - d.Size.Y
		}
		d = layout.Dimensions{Size: room}
	}
	defer op.Offset(at).Push(gtx.Ops).Pop()
	stack.Add(gtx.Ops)
	return d
}

// toastSlot is a toast where it is dragged to. Its place takes the drags.
func (th *Theme) toastSlot(gtx layout.Context, ts *Toasts, t Toast) layout.Dimensions {
	drag := ts.drags[t.ID]
	if drag == nil {
		drag = new(toastDrag)
		if ts.drags == nil {
			ts.drags = map[int]*toastDrag{}
		}
		ts.drags[t.ID] = drag
	}
	m := op.Record(gtx.Ops)
	d := th.toastCard(ts, t)(gtx)
	card := m.Stop()
	area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	drag.drag.Add(gtx.Ops)
	area.Pop()
	out := float32(d.Size.X + gtx.Dp(toastsSide()))
	by := drag.at(gtx, out)
	if by > 0 {
		defer paint.PushOpacity(gtx.Ops, 1-by/out/2).Pop()
	}
	if ts.Corner.left() {
		by = -by
	}
	defer op.Offset(image.Pt(int(by), 0)).Push(gtx.Ops).Pop()
	card.Add(gtx.Ops)
	return d
}

func (ts *Toasts) hovers(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: ts, Kinds: pointer.Enter | pointer.Leave | pointer.Cancel})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok {
			ts.over = e.Kind == pointer.Enter
		}
	}
	if ts.Off || len(ts.List) == 0 {
		ts.over = false // it is not told that the pointer left
	}
}

// keyed is the name of the button of the stack that has the keys, or "".
func (ts *Toasts) keyed(gtx layout.Context) string {
	for name, b := range ts.btns {
		if name != "bell" && gtx.Focused(b) {
			return name
		}
	}
	return ""
}

// toastKey takes F6, which goes to the newest toast and back.
func (th *Theme) toastKey(gtx layout.Context, ts *Toasts) {
	if len(ts.List) == 0 || !th.onTop(ts) {
		return
	}
	for {
		ev, ok := gtx.Event(key.Filter{Name: key.NameF6})
		if !ok {
			return
		}
		if e, ok := ev.(key.Event); !ok || e.State != key.Press {
			continue
		}
		if ts.keyed(gtx) != "" {
			th.giveBack(gtx, ts.back)
			continue
		}
		ts.back, ts.Off = gtx.Source.Focus(), false
		ts.toNewest(gtx)
	}
}

// toNewest gives the keys to the newest toast: to its action, or else its X.
func (ts *Toasts) toNewest(gtx layout.Context) {
	t := ts.List[len(ts.List)-1]
	name := "x"
	if t.Action != "" {
		name = "a"
	}
	gtx.Execute(key.FocusCmd{Tag: ts.btn(fmt.Sprint(name, t.ID))})
	gtx.Execute(op.InvalidateCmd{})
}

func (th *Theme) toastClicks(gtx layout.Context, ts *Toasts) {
	hide, clear := ts.btn("hide"), ts.btn("clear")
	if hide.Clicked(gtx) {
		ts.Off = true
	}
	if clear.Clicked(gtx) {
		ts.List = nil
	}
	keyed := ts.keyed(gtx) != ""
	for _, t := range ts.List {
		x, a := ts.btn(fmt.Sprint("x", t.ID)), ts.btn(fmt.Sprint("a", t.ID))
		did := a.Clicked(gtx)
		if did {
			t.Do()
		}
		if did || x.Clicked(gtx) || ts.dragged(gtx, t.ID) {
			delete(ts.drags, t.ID)
			ts.List = slices.DeleteFunc(ts.List, func(o Toast) bool { return o.ID == t.ID && o.rev == t.rev })
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	if keyed && (ts.Off || len(ts.List) == 0) { // what had the keys is gone
		th.giveBack(gtx, ts.back)
	} else if keyed && !slices.ContainsFunc(ts.List, func(t Toast) bool {
		return gtx.Focused(ts.btn(fmt.Sprint("x", t.ID))) || gtx.Focused(ts.btn(fmt.Sprint("a", t.ID)))
	}) &&
		!gtx.Focused(hide) && !gtx.Focused(clear) {
		ts.toNewest(gtx)
	}
}

func (th *Theme) toastHead(ts *Toasts, shown []Toast) layout.Widget {
	hide, clear := ts.btn("hide"), ts.btn("clear")
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return th.Float(gtx, Clear, layout.Inset{Top: SpaceSNudge, Bottom: SpaceSNudge, Left: SpaceL, Right: SpaceS}, func(gtx layout.Context) layout.Dimensions {
			label := fmt.Sprintf("%d notifications", len(ts.List))
			if len(ts.List) == 1 {
				label = "1 notification"
			}
			if n := len(ts.List) - len(shown); n > 0 {
				label += fmt.Sprintf(", %d older hidden", n)
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, th.Line(Caption, th.Fg2, label).Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.SmallIconButton(gtx, clear, "delete", "Clear all", true)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.SmallIconButton(gtx, hide, "chevron_down", "Hide notifications", true)
				}))
		})
	}
}

// toastNeeds is how wide t is with each text on one line, and whether its button
// is on that line too: there is one text, and room for both.
func (th *Theme) toastNeeds(gtx layout.Context, t Toast) (wide int, line bool) {
	free := wideOf(gtx)
	text := max(widthOf(free, th.Strong(Body, th.Fg1, t.Title).Layout), widthOf(free, th.Text(Body, th.Fg1, t.Text).Layout))
	around := gtx.Dp(SpaceL+icon20+SpaceMNudge) + gtx.Dp(SpaceS+SmallHeight+SpaceM) + gtx.Dp(1) // 1: for what is rounded
	if t.Action == "" {
		return around + text, false
	}
	button := widthOf(free, func(gtx layout.Context) layout.Dimensions {
		return th.SmallButton(gtx, new(widget.Clickable), Standard, t.Action)
	})
	if wide = around + text + gtx.Dp(SpaceXS) + button; (t.Title == "" || t.Text == "") && wide <= gtx.Constraints.Max.X {
		return wide, true
	}
	return around + max(text, button), false
}

func (th *Theme) toastCard(ts *Toasts, t Toast) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		outer := gtx
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		if t.Err {
			t.Tone = Error
		}
		icon, fg, _ := th.tone(t.Tone)
		return th.Float(gtx, Clear, layout.Inset{Top: SpaceM, Bottom: SpaceM, Left: SpaceL, Right: SpaceM}, func(gtx layout.Context) layout.Dimensions {
			lead := func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon20, fg) }
			if t.Busy {
				lead = func(gtx layout.Context) layout.Dimensions { return th.Spinner(gtx, icon20) }
			}
			a, action := ts.btn(fmt.Sprint("a", t.ID)), t.Action
			end := func(gtx layout.Context) layout.Dimensions {
				return th.SmallIconButton(gtx, ts.btn(fmt.Sprint("x", t.ID)), "dismiss", "Dismiss", true)
			}
			if _, line := th.toastNeeds(outer, t); line {
				x := end
				action, end = "", func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Gap: gtx.Dp(SpaceXS)}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.SmallButton(gtx, a, Standard, t.Action) }),
						layout.Rigid(x))
				}
			}
			return th.news(gtx, lead, t.Title, t.Text, nil, action, a, end)
		})
	}
}

// ToastBell is the window bar's item for the stack: the count of toasts,
// in red when one is an error; a click shows or hides the stack.
func (th *Theme) ToastBell(gtx layout.Context, ts *Toasts) layout.Dimensions {
	if len(ts.List) == 0 {
		return layout.Dimensions{}
	}
	b := ts.btn("bell")
	if b.Clicked(gtx) {
		ts.Off = !ts.Off
	}
	fg := th.Fg2
	if slices.ContainsFunc(ts.List, func(t Toast) bool { return t.Err || t.Tone == Error }) {
		fg = th.Danger
	}
	tip := "Hide notifications"
	if ts.Off {
		tip = "Show notifications"
	}
	gtx.Constraints.Min.Y = gtx.Dp(SmallHeight - SpaceXS)
	d := th.press(gtx, b, semantic.Button, tip, RadiusC, func(gtx layout.Context) layout.Dimensions {
		return th.BarItem(gtx, b.Hovered(), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "alert", icon16, fg) }),
				layout.Rigid(layout.Spacer{Width: SpaceXS}.Layout),
				layout.Rigid(th.Line(Caption, fg, fmt.Sprint(len(ts.List))).Layout))
		})
	})
	th.TipFor(gtx, b, d, tip, true)
	return d
}
