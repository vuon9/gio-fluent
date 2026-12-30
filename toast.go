package rime

import (
	"fmt"
	"image"
	"slices"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Toasts are the layer's notes and errors: a stack at the top right over
// the panels, newest at the top, each kept until its X, Clear all
// or its action, or for a while (Toast.For). The stack hides into the bell
// and a new toast shows it again. Keys and menus never close one.
//
// F6 goes to the newest one, and back to where the keys were. While the pointer
// or the keys are on the stack, none goes by itself.
type Toasts struct {
	List []Toast // oldest first
	Off  bool    // hidden into the window bar
	n    int
	btns map[string]*widget.Clickable

	over, held bool      // the pointer is on the stack, and the time stands still
	now        time.Time // of the last frame
	back       event.Tag // what had the keys before F6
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

// toastsShown is how many toasts the stack shows; older ones wait under it.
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

// ToastStack draws the stack: the newest toasts, under a slim head (the
// count, Clear all, Hide) when there is more than one. A toast's action
// closes it.
func (th *Theme) ToastStack(gtx layout.Context, ts *Toasts) layout.Dimensions {
	th.toastClicks(gtx, ts)
	th.toastKey(gtx, ts)
	ts.hovers(gtx)
	ts.expire(gtx)
	ts.held = !ts.Off && len(ts.List) > 0 && (ts.over || ts.keyed(gtx) != "")
	if len(ts.List) == 0 || ts.Off {
		return layout.Dimensions{}
	}
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(2*toastsSide()), gtx.Dp(toastWide))
	shown := ts.List[max(0, len(ts.List)-toastsShown):]
	var kids []layout.FlexChild
	if len(ts.List) > 1 {
		kids = append(kids, layout.Rigid(th.toastHead(ts, shown)))
	}
	for _, t := range slices.Backward(shown) {
		kids = append(kids, layout.Rigid(layout.Spacer{Height: SpaceS}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Appear(gtx, t.at, th.toastCard(ts, t))
		}))
	}
	return layout.Inset{Right: toastsSide(), Top: toastsTop()}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		d := layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		defer pointer.PassOp{}.Push(gtx.Ops).Pop() // the clicks go to the toasts
		defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, ts)
		return d
	})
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
		if did || x.Clicked(gtx) {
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

func (th *Theme) toastCard(ts *Toasts, t Toast) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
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
			return th.news(gtx, lead, t.Title, t.Text, t.Action, ts.btn(fmt.Sprint("a", t.ID)), func(gtx layout.Context) layout.Dimensions {
				return th.SmallIconButton(gtx, ts.btn(fmt.Sprint("x", t.ID)), "dismiss", "Dismiss", true)
			})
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
