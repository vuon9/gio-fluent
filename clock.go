package rime

import (
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// TimePicker is a time of day, to type or to step through with its arrows. A
// click picks the hour or the minute, digits set it and go on to the next,
// Up and Down step it, and Left and Right move between them. Minutes step by
// five, and any can be typed. Theme.AmPm sets how times are written.
type TimePicker struct {
	Hour, Minute int    // 0 to 23, and 0 to 59
	Title        string // what it is for, to a screen reader: "Start time"

	parts  [3]widget.Clickable // the hour, the minute, and AM or PM
	arrows [2]gesture.Click    // up and down
	on     int                 // the part the arrows step
	typed  string              // the digits typed in it so far
}

// minuteStep is how many minutes an arrow goes.
const minuteStep = 5

// TimePicker lays out t, and says whether the time was changed.
func (th *Theme) TimePicker(gtx layout.Context, t *TimePicker) (layout.Dimensions, bool) {
	if th.l.fixed {
		return th.asFixed(gtx, t, RadiusC, func(gtx layout.Context) layout.Dimensions {
			d, _ := th.TimePicker(gtx, t)
			return d
		}), false
	}
	changed := t.update(gtx, th.AmPm)
	fg, quiet := th.Fg1, th.Fg3
	if th.off(gtx) {
		fg, quiet = th.Disabled, th.Disabled
	}
	part := func(i int, name, text string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.press(gtx, &t.parts[i], semantic.Button, strings.TrimSpace(t.Title+" "+name), min(RadiusM, roundPart), func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Dp(clockWide), gtx.Dp(SmallHeight-2*SpaceXXS))
				if t.parts[i].Hovered() {
					Fill(gtx, size, min(RadiusM, roundPart), th.Hover)
				}
				gtx.Constraints = layout.Exact(size)
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return th.Line(Body, fg, text).Layout(gtx)
				})
			})
		})
	}
	space := func(w unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Width: w}.Layout) }
	kids := []layout.FlexChild{space(SpaceS),
		part(0, "hour", t.hour(th.AmPm)), layout.Rigid(th.Line(Body, quiet, ":").Layout), part(1, "minute", fmt.Sprintf("%02d", t.Minute))}
	if th.AmPm {
		kids = append(kids, part(2, "AM or PM", t.at().Format("PM")))
	}
	kids = append(kids, space(stepRoom))
	bg := th.Bg1
	if th.l.still {
		bg = transparent
	}
	d := box(gtx, ControlHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
	paint.FillShape(gtx.Ops, th.Stroke1, ring(gtx, d.Size, RadiusC, 1))
	if th.l.still {
		return d, changed
	}
	th.stepArrows(gtx, d.Size, RadiusC, &t.arrows, [2]string{strings.TrimSpace(t.Title + " Later"), strings.TrimSpace(t.Title + " Earlier")}, [2]bool{true, true})
	return d, changed
}

// stepArrows draws two small arrows over the end of a box with corners of r, up
// and down. Each has half of the box's height to be pressed in, up to its edge.
// What is under the pointer is lit a little inside of that, along the corner.
// One that is not on can not go further.
func (th *Theme) stepArrows(gtx layout.Context, box image.Point, r unit.Dp, cs *[2]gesture.Click, names [2]string, on [2]bool) {
	w, gap, mid := gtx.Dp(stepRoom), gtx.Dp(SpaceXXS), box.Y/2
	inner := box.Sub(image.Pt(2*gap, 2*gap))
	round := max(min(r, gtx.Metric.PxToDp(mid))-SpaceXXS, 0)
	for i, icon := range []string{"chevron_up", "chevron_down"} {
		half := image.Rect(box.X-w, 0, box.X, mid)
		lit := image.Rect(box.X-w, gap, box.X-gap, mid)
		if i == 1 {
			half.Min.Y, half.Max.Y = mid, box.Y
			lit.Min.Y, lit.Max.Y = mid+gtx.Dp(1), box.Y-gap
		}
		at := op.Offset(half.Min).Push(gtx.Ops)
		th.tap(gtx, &cs[i], names[i], false, func(gtx layout.Context) layout.Dimensions {
			defer op.Offset(image.Point{}.Sub(half.Min)).Push(gtx.Ops).Pop()
			fg := th.Fg3
			if !gtx.Enabled() || !on[i] {
				fg = th.Disabled
			} else if cs[i].Hovered() {
				fg = th.Fg1
				bg := th.Hover
				if cs[i].Pressed() {
					bg = th.Pressed
				}
				in := op.Offset(image.Pt(gap, gap)).Push(gtx.Ops)
				edge := Shape(gtx, inner, round).Push(gtx.Ops)
				to := op.Offset(lit.Min.Sub(image.Pt(gap, gap))).Push(gtx.Ops)
				Fill(gtx, lit.Size(), min(round, roundBar), bg)
				to.Pop()
				edge.Pop()
				in.Pop()
			}
			size := gtx.Dp(icon10)
			defer op.Offset(lit.Min.Add(lit.Size().Sub(image.Pt(size, size)).Div(2))).Push(gtx.Ops).Pop()
			Icon(gtx, icon, icon10, fg)
			return layout.Dimensions{Size: half.Size()}
		})
		at.Pop()
	}
}

// at is the time on some day, to write it.
func (t *TimePicker) at() time.Time { return time.Date(2000, 1, 1, t.Hour, t.Minute, 0, 0, time.UTC) }

func (t *TimePicker) hour(ampm bool) string {
	if ampm {
		return t.at().Format("3")
	}
	return t.at().Format("15")
}

// last is the part after which Tab leaves t.
func (t *TimePicker) last(ampm bool) int {
	if ampm {
		return 2
	}
	return 1
}

// update takes the clicks and keys, and says whether they changed the time.
func (t *TimePicker) update(gtx layout.Context, ampm bool) bool {
	hour, minute := t.Hour, t.Minute
	last := t.last(ampm)
	focus := func(i int) {
		t.on, t.typed = min(max(i, 0), last), ""
		gtx.Execute(key.FocusCmd{Tag: &t.parts[t.on]})
	}
	t.on = min(t.on, last)
	for i := range last + 1 {
		if t.parts[i].Clicked(gtx) {
			focus(i)
		} else if gtx.Focused(&t.parts[i]) && t.on != i { // by Tab
			t.on, t.typed = i, ""
		}
	}
	for i, by := range []int{1, -1} {
		for tapped(gtx, &t.arrows[i]) {
			t.step(by)
			focus(t.on)
		}
	}
	filters := make([]event.Filter, 0, len(timeKeys))
	for _, name := range timeKeys {
		filters = append(filters, key.Filter{Focus: &t.parts[t.on], Name: name})
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return t.Hour != hour || t.Minute != minute
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		switch e.Name {
		case key.NameUpArrow, key.NameDownArrow:
			t.typed = ""
			t.step(map[key.Name]int{key.NameUpArrow: 1, key.NameDownArrow: -1}[e.Name])
		case key.NameLeftArrow:
			focus(t.on - 1)
		case key.NameRightArrow:
			focus(t.on + 1)
		case "A", "P":
			if ampm {
				t.Hour %= 12
				if e.Name == "P" {
					t.Hour += 12
				}
			}
		default:
			if t.on < 2 && t.digit(string(e.Name), ampm) {
				focus(t.on + 1)
			}
		}
	}
}

// timeKeys are the keys a TimePicker takes.
var timeKeys = []key.Name{key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow,
	"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "A", "P"}

// step takes the picked part one on or back, and round at its ends.
func (t *TimePicker) step(by int) {
	switch t.on {
	case 0:
		t.Hour = (t.Hour + by + 24) % 24
	case 1:
		if by < 0 {
			t.Minute += minuteStep - 1 // so that 32 goes to 30, not to 25
		}
		t.Minute = ((t.Minute/minuteStep+by)*minuteStep + 60) % 60
	case 2:
		t.Hour = (t.Hour + 12) % 24
	}
}

// digit types d in the picked part, and says whether that fills it.
func (t *TimePicker) digit(d string, ampm bool) bool {
	most := 59
	if t.on == 0 && ampm {
		most = 12
	} else if t.on == 0 {
		most = 23
	}
	t.typed += d
	n, _ := strconv.Atoi(t.typed)
	if n > most {
		n, _ = strconv.Atoi(d)
	}
	switch {
	case t.on == 1:
		t.Minute = n
	case ampm: // it stays in its half of the day
		t.Hour = t.Hour/12*12 + n%12
	default:
		t.Hour = n
	}
	return len(t.typed) == 2 || n*10 > most
}
