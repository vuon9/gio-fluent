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
	changed := t.update(gtx, th.AmPm)
	fg, quiet := th.Fg1, th.Fg3
	if !gtx.Enabled() {
		fg, quiet = th.Disabled, th.Disabled
	}
	part := func(i int, name, text string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.press(gtx, &t.parts[i], semantic.Button, strings.TrimSpace(t.Title+" "+name), min(RadiusM, 8), func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Dp(28), gtx.Dp(24))
				if t.parts[i].Hovered() {
					Fill(gtx, size, min(RadiusM, 8), th.Hover)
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
	kids := []layout.FlexChild{space(8),
		part(0, "hour", t.hour(th.AmPm)), layout.Rigid(th.Line(Body, quiet, ":").Layout), part(1, "minute", fmt.Sprintf("%02d", t.Minute))}
	if th.AmPm {
		kids = append(kids, part(2, "AM or PM", t.at().Format("PM")))
	}
	kids = append(kids, space(4), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, th.timeArrow(t, 0, "chevron_up", "Later"), th.timeArrow(t, 1, "chevron_down", "Earlier"))
	}), space(8))
	d := box(gtx, ControlHeight, 0, RadiusC, th.Bg1, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
	paint.FillShape(gtx.Ops, th.Stroke1, ring(gtx, d.Size, RadiusC, 1))
	return d, changed
}

func (th *Theme) timeArrow(t *TimePicker, i int, icon, name string) layout.FlexChild {
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return th.tap(gtx, &t.arrows[i], strings.TrimSpace(t.Title+" "+name), false, func(gtx layout.Context) layout.Dimensions {
			fg := th.Fg3
			if !gtx.Enabled() {
				fg = th.Disabled
			} else if t.arrows[i].Hovered() {
				fg = th.Fg1
			}
			gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(18), gtx.Dp(13)))
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 11, fg) })
		})
	})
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
