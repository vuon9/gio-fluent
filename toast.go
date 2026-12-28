package fluent

import (
	"fmt"
	"image"
	"slices"
	"time"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

// Toasts are the layer's notes and errors: a stack at the top right over
// the panels, newest at the top, each kept until its X, Clear all
// or its action, or for a while (Toast.For). The stack hides into the bell
// and a new toast shows it again. Keys and menus never close one.
type Toasts struct {
	List []Toast // oldest first
	Off  bool    // hidden into the window bar
	n    int
	btns map[string]*widget.Clickable
}

// Toast is one note or error, with an optional action button.
type Toast struct {
	ID     int
	Err    bool
	Text   string
	Action string        // the button's label, "" for none
	Do     func()        // what the button does
	For    time.Duration // how long it stays, 0 until it is closed
	at     time.Time     // when it first showed
	end    time.Time     // when it goes, set once it shows
}

// toastsShown is how many toasts the stack shows; older ones wait under it.
const toastsShown = 5

// toastsTop keeps the stack under the panes' title bars.
const toastsTop = 44

// Add shows a toast; the same text again moves to the top.
func (ts *Toasts) Add(t Toast) {
	ts.List = slices.DeleteFunc(ts.List, func(o Toast) bool { return o.Text == t.Text })
	ts.n++
	t.ID = ts.n
	ts.List = append(ts.List, t)
	ts.Off = false
}

// expire drops the toasts whose time is over, and asks for the frame the
// next one goes in.
func (ts *Toasts) expire(gtx layout.Context) {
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
	ts.expire(gtx)
	if len(ts.List) == 0 || ts.Off {
		return layout.Dimensions{}
	}
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(24), gtx.Dp(420))
	shown := ts.List[max(0, len(ts.List)-toastsShown):]
	var kids []layout.FlexChild
	if len(ts.List) > 1 {
		kids = append(kids, layout.Rigid(th.toastHead(ts, shown)))
	}
	for _, t := range slices.Backward(shown) {
		kids = append(kids, layout.Rigid(layout.Spacer{Height: 8}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Appear(gtx, t.at, th.toastCard(ts, t))
		}))
	}
	return layout.Inset{Right: 12, Top: toastsTop}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	})
}

func (th *Theme) toastClicks(gtx layout.Context, ts *Toasts) {
	hide, clear := ts.btn("hide"), ts.btn("clear")
	if hide.Clicked(gtx) {
		ts.Off = true
	}
	if clear.Clicked(gtx) {
		ts.List = nil
	}
	for _, t := range ts.List {
		x, a := ts.btn(fmt.Sprint("x", t.ID)), ts.btn(fmt.Sprint("a", t.ID))
		did := a.Clicked(gtx)
		if did {
			t.Do()
		}
		if did || x.Clicked(gtx) {
			ts.List = slices.DeleteFunc(ts.List, func(o Toast) bool { return o.ID == t.ID })
			gtx.Execute(op.InvalidateCmd{})
		}
	}
}

func (th *Theme) toastHead(ts *Toasts, shown []Toast) layout.Widget {
	hide, clear := ts.btn("hide"), ts.btn("clear")
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return th.Float(gtx, Clear, layout.Inset{Top: 2, Bottom: 2, Left: 12, Right: 4}, func(gtx layout.Context) layout.Dimensions {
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
		icon, fg, bg := "info", th.BrandFg, Clear
		if t.Err {
			icon, fg, bg = "dismiss_circle", th.Danger, th.DangerBg
		}
		return th.Float(gtx, bg, layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 6}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 2, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 18, fg) })
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: 2}.Layout(gtx, th.Text(Body, th.Fg1, t.Text).Layout)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if t.Action == "" {
								return layout.Dimensions{}
							}
							return layout.Inset{Top: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return th.SmallButton(gtx, ts.btn(fmt.Sprint("a", t.ID)), Standard, t.Action)
							})
						}))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return th.SmallIconButton(gtx, ts.btn(fmt.Sprint("x", t.ID)), "dismiss", "Dismiss", true)
					})
				}))
		})
	}
}

const toastBellHeight = 24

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
	if slices.ContainsFunc(ts.List, func(t Toast) bool { return t.Err }) {
		fg = th.Danger
	}
	tip := "Hide notifications"
	if ts.Off {
		tip = "Show notifications"
	}
	gtx.Constraints.Min.Y = gtx.Dp(toastBellHeight)
	d := b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		pointer.CursorPointer.Add(gtx.Ops)
		return th.BarItem(gtx, b.Hovered(), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "alert", 16, fg) }),
				layout.Rigid(layout.Spacer{Width: 4}.Layout),
				layout.Rigid(th.Line(Caption, fg, fmt.Sprint(len(ts.List))).Layout))
		})
	})
	if b.Hovered() {
		th.Tip(gtx, d, tip, true)
	}
	return d
}
