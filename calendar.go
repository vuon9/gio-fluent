package rime

import (
	"cmp"
	"image"
	"image/color"
	"slices"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// DatePicker is a field for a day, which opens a calendar. With WithTime it
// has a time of day too, under the calendar. A click on a day picks it and,
// without a time, closes the calendar. The arrow keys go from day to day,
// Page Up and Page Down from month to month, Enter picks a day and closes,
// and Space picks it and stays. Theme.FirstDay is the day a week starts with.
type DatePicker struct {
	Value    time.Time // the start of the day picked, or the time on it; zero for none
	WithTime bool
	Title    string // what it is for, shown under the pointer and told to a screen reader: "Due date"
	Hint     string // what it says with nothing picked, "Pick a date" unless set

	cal calendar
}

// DateRange is a DatePicker for two days and all between them: the first
// click picks one end, the second the other, in any order. With WithTime
// both ends have a time of day.
type DateRange struct {
	From, To time.Time // the first and the last day, each at its start or the time on it; zero for none
	WithTime bool
	Title    string // what it is for, shown under the pointer and told to a screen reader: "Period"
	Hint     string // what it says with nothing picked, "Pick dates" unless set

	cal calendar
}

// DatePicker lays out p, and says whether its Value was changed.
func (th *Theme) DatePicker(gtx layout.Context, p *DatePicker) (layout.Dimensions, bool) {
	c, to := &p.cal, p.Value
	c.withTime = p.WithTime
	return th.calendar(gtx, c, p.Title, cmp.Or(p.Hint, "Pick a date"), &p.Value, &to)
}

// DateRange lays out r, and says whether From and To were changed. They
// change together, once both ends are picked.
func (th *Theme) DateRange(gtx layout.Context, r *DateRange) (layout.Dimensions, bool) {
	c := &r.cal
	c.withTime, c.ranged = r.WithTime, true
	return th.calendar(gtx, c, r.Title, cmp.Or(r.Hint, "Pick dates"), &r.From, &r.To)
}

// calendar is what a DatePicker and a DateRange keep. A single day is a range
// that ends where it starts. While it is open, days are at midnight UTC, where
// each has 24 hours, and turn into the app's times when they are picked.
type calendar struct {
	popover
	withTime, ranged bool
	loc              *time.Location
	from, to         time.Time // what is picked, zero for none
	half             bool      // only one end of a range is, and from and to are both it
	at               time.Time // the day the keys are on, in the month shown
	keyed            bool      // the keys moved it, so it shows
	days             [6 * 7]gesture.Click
	nav              [4]widget.Clickable // a year and a month back, a month and a year on
	clocks           [2]TimePicker
}

func (th *Theme) calendar(gtx layout.Context, c *calendar, title, hint string, from, to *time.Time) (layout.Dimensions, bool) {
	if th.l.fixed {
		return th.asFixed(gtx, &c.menu.button, RadiusC, func(gtx layout.Context) layout.Dimensions {
			d, _ := th.calendar(gtx, c, title, hint, from, to)
			return d
		}), false
	}
	changed := false
	if c.update(gtx, th) {
		c.start(gtx, *from, *to)
	}
	if c.menu.Open && c.pick(gtx, th) {
		changed = true
		*from, *to = c.when(0), c.when(1)
		if to.Before(*from) { // two times on one day
			*from, *to = *to, *from
		}
	}
	b := &c.menu.button
	d := th.press(gtx, b, semantic.Button, title, RadiusC, func(gtx layout.Context) layout.Dimensions {
		bg, fg := th.buttonPaint(gtx, b, Standard)
		if th.l.still {
			bg, fg = th.Control, th.Fg1
		}
		if c.menu.Open {
			bg = th.Picked
		}
		icon, says := fg, c.says(th, *from, *to)
		if says == "" {
			says = hint
			if !th.off(gtx) {
				fg = th.hint()
			}
		}
		wide := 0
		if th.l.fill {
			wide = max(gtx.Constraints.Min.X-2*gtx.Dp(SpaceL), 0)
		}
		d := th.shell(gtx, bg, func(bg color.NRGBA) layout.Dimensions {
			return box(gtx, ControlHeight, SpaceL, RadiusC, bg, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = wide
				return th.iconLabel("calendar_ltr", icon16, th.Label(Body, fg, says), icon)(gtx)
			})
		})
		if th.l.wrong {
			Border(gtx, d.Size, RadiusC, th.Danger)
		}
		return d
	})
	last := &c.nav[3]
	if c.withTime {
		clock := &c.clocks[0]
		if c.ranged {
			clock = &c.clocks[1]
		}
		last = &clock.parts[clock.last(th.AmPm)]
	}
	th.popover(gtx, &c.popover, d, last, func(gtx layout.Context) layout.Dimensions { return th.calendarCard(gtx, c) })
	if !c.menu.Open && !th.l.fill { // in a FieldOf the label over it says it
		th.TipFor(gtx, b, d, title, false)
	}
	return d, changed
}

// says is what is picked, in words, each part of it once.
func (c *calendar) says(th *Theme, from, to time.Time) string {
	if from.IsZero() {
		return ""
	}
	const day = "Jan 2, 2006"
	first, last, clock := from.Format(day), to.Format(day), "15:04"
	if th.AmPm {
		clock = "3:04 PM"
	}
	if c.withTime {
		first += ", " + from.Format(clock)
	}
	switch {
	case !c.ranged, !c.withTime && dayOf(from) == dayOf(to):
		return first
	case c.withTime && dayOf(from) == dayOf(to):
		last = to.Format(clock)
	case c.withTime:
		last += ", " + to.Format(clock)
	case from.Year() == to.Year():
		first = from.Format("Jan 2")
	}
	return first + " – " + last
}

// start shows what is picked, or today.
func (c *calendar) start(gtx layout.Context, from, to time.Time) {
	c.half, c.keyed = false, false
	c.from, c.to, c.loc = dayOf(from), dayOf(to), from.Location()
	clock := func(i int, t time.Time) { c.clocks[i].Hour, c.clocks[i].Minute = t.Hour(), t.Minute() }
	clock(0, from)
	clock(1, to)
	c.at = c.from
	if from.IsZero() {
		c.loc, c.at = gtx.Now.Location(), dayOf(gtx.Now)
		if c.ranged { // whole days
			c.clocks[1].Hour, c.clocks[1].Minute = 23, 59
		} else { // the next full hour
			c.clocks[0].Hour = (gtx.Now.Hour() + 1) % 24
		}
	}
}

// when is the end i of what is picked, as a time of the app's.
func (c *calendar) when(i int) time.Time {
	d, clock := c.from, TimePicker{}
	if i == 1 {
		d = c.to
	}
	if c.withTime && c.ranged {
		clock = c.clocks[i]
	} else if c.withTime {
		clock = c.clocks[0]
	}
	return time.Date(d.Year(), d.Month(), d.Day(), clock.Hour, clock.Minute, 0, 0, c.loc)
}

// pick takes the clicks and keys on the calendar and the times under it, and
// says whether they changed what is picked.
func (c *calendar) pick(gtx layout.Context, th *Theme) bool {
	changed := false
	take := func(day time.Time, stay bool) {
		c.at = day
		if c.ranged && !c.half {
			c.from, c.to, c.half = day, day, true
			return
		}
		if !c.half {
			c.from = day
		}
		c.to, c.half, changed = day, false, true
		if c.to.Before(c.from) {
			c.from, c.to = c.to, c.from
		}
		if !stay {
			c.close(gtx, th)
		}
	}
	first := c.first(th)
	for i := range c.days {
		if tapped(gtx, &c.days[i]) {
			c.keyed = false
			take(first.AddDate(0, 0, i), c.withTime)
		}
	}
	for i, months := range []int{-12, -1, 1, 12} {
		if c.nav[i].Clicked(gtx) {
			c.at = addMonths(c.at, months)
		}
	}
	for i := range c.clocks {
		if c.clocks[i].update(gtx, th.AmPm) && !c.half && !c.from.IsZero() {
			changed = true
		}
	}
	m := &c.menu
	for {
		ev, ok := gtx.Event(key.Filter{Focus: m, Name: key.NameLeftArrow}, key.Filter{Focus: m, Name: key.NameRightArrow},
			key.Filter{Focus: m, Name: key.NameUpArrow}, key.Filter{Focus: m, Name: key.NameDownArrow},
			key.Filter{Focus: m, Name: key.NamePageUp}, key.Filter{Focus: m, Name: key.NamePageDown},
			key.Filter{Focus: m, Name: key.NameReturn}, key.Filter{Focus: m, Name: key.NameEnter}, key.Filter{Focus: m, Name: key.NameSpace})
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		c.keyed = true
		switch e.Name {
		case key.NameLeftArrow:
			c.at = c.at.AddDate(0, 0, -1)
		case key.NameRightArrow:
			c.at = c.at.AddDate(0, 0, 1)
		case key.NameUpArrow:
			c.at = c.at.AddDate(0, 0, -7)
		case key.NameDownArrow:
			c.at = c.at.AddDate(0, 0, 7)
		case key.NamePageUp:
			c.at = addMonths(c.at, -1)
		case key.NamePageDown:
			c.at = addMonths(c.at, 1)
		default:
			take(c.at, e.Name == key.NameSpace)
		}
	}
	return changed
}

// first is the first day shown: the start of the week the month starts in.
func (c *calendar) first(th *Theme) time.Time {
	m := c.at.AddDate(0, 0, 1-c.at.Day())
	return m.AddDate(0, 0, -(int(m.Weekday()-th.FirstDay)+7)%7)
}

// dayOf is the day of t, at midnight UTC, or zero for none.
func dayOf(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// addMonths is the same day n months on, or the last of a shorter month.
func addMonths(day time.Time, n int) time.Time {
	first := day.AddDate(0, 0, 1-day.Day()).AddDate(0, n, 0)
	last := first.AddDate(0, 1, -1)
	return first.AddDate(0, 0, min(day.Day(), last.Day())-1)
}

// calendarCard is the open calendar: a month under its name, and the times.
func (th *Theme) calendarCard(gtx layout.Context, c *calendar) layout.Dimensions {
	gtx.Constraints = layout.Constraints{Min: image.Pt(7*gtx.Dp(dayCell), 0), Max: image.Pt(7*gtx.Dp(dayCell), gtx.Constraints.Max.Y)}
	kids := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.monthBar(gtx, c) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.monthDays(gtx, c) }),
	}
	if c.withTime {
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: SpaceS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) })
		}))
		if c.ranged {
			kids = append(kids, th.timeRow(&c.clocks[0], "From", "Start time"), th.timeRow(&c.clocks[1], "To", "End time"))
		} else {
			kids = append(kids, th.timeRow(&c.clocks[0], "Time", "Time"))
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

func (th *Theme) timeRow(t *TimePicker, label, title string) layout.FlexChild {
	t.Title = title
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: SpaceS, Left: SpaceS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, th.Line(Body, th.Fg2, label).Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					d, _ := th.TimePicker(gtx, t)
					return d
				}))
		})
	})
}

func (th *Theme) monthBar(gtx layout.Context, c *calendar) layout.Dimensions {
	kids := []layout.FlexChild{
		layout.Rigid(layout.Spacer{Width: SpaceS}.Layout),
		layout.Flexed(1, th.Strong(Body, th.Fg1, c.at.Format("January 2006")).Layout)}
	for i, b := range []struct{ icon, title string }{{"chevron_double_left", "Previous year"}, {"chevron_left", "Previous month"},
		{"chevron_right", "Next month"}, {"chevron_double_right", "Next year"}} {
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return th.SmallIconButton(gtx, &c.nav[i], b.icon, b.title, true)
		}))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
}

func (th *Theme) monthDays(gtx layout.Context, c *calendar) layout.Dimensions {
	cell, line := gtx.Dp(dayCell), gtx.Dp(dayCell+SpaceXXS)
	first, today := c.first(th), dayOf(gtx.Now.In(c.loc))
	put := func(col, y int, w layout.Widget) {
		defer op.Offset(image.Pt(col*cell, y)).Push(gtx.Ops).Pop()
		gtx := gtx
		gtx.Constraints = layout.Exact(image.Pt(cell, cell))
		w(gtx)
	}
	middle := func(l material.LabelStyle) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return l.Layout(gtx)
			})
		}
	}
	for i := range 7 {
		put(i, 0, middle(th.Line(Caption, th.Fg3, first.AddDate(0, 0, i).Format("Mon")[:2])))
	}
	from, to := c.shown(first)
	for week := range 6 { // the band behind a range, round at its ends and where a week ends
		a, b := max(from, week*7), min(to, week*7+6)
		if from == to || a > b {
			continue
		}
		at := op.Offset(image.Pt(a%7*cell, (week+1)*line)).Push(gtx.Ops)
		Fill(gtx, image.Pt((b-a+1)*cell, cell), RadiusC, th.BrandBg)
		at.Pop()
	}
	for i := range c.days {
		day, b := first.AddDate(0, 0, i), &c.days[i]
		picked := i == from || i == to
		fg, bg := th.Fg1, transparent
		switch {
		case picked:
			fg, bg = th.OnBrand, th.Brand
		case day == today:
			fg = th.BrandFg
		case day.Month() != c.at.Month():
			fg = th.Disabled
		}
		if b.Hovered() && !picked {
			bg = th.Hover
		}
		put(i%7, (i/7+1)*line, func(gtx layout.Context) layout.Dimensions {
			return th.tap(gtx, b, day.Format("Monday, January 2, 2006"), picked, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Min
				if bg.A > 0 {
					Fill(gtx, size, RadiusC, bg)
				}
				middle(th.Line(Body, fg, day.Format("2")))(gtx)
				if c.keyed && day == c.at && gtx.Focused(&c.menu) {
					th.focusRing(gtx, size, RadiusC)
				}
				return layout.Dimensions{Size: size}
			})
		})
	}
	return layout.Dimensions{Size: image.Pt(7*cell, 7*line-gtx.Dp(SpaceXXS))}
}

// shown is where what is picked starts and ends, in days from first. A range
// with one end goes on to the day the pointer or the keys are on.
func (c *calendar) shown(first time.Time) (from, to int) {
	if c.from.IsZero() {
		return -1, -1
	}
	place := func(day time.Time) int { return int(day.Sub(first).Hours() / 24) }
	from, to = place(c.from), place(c.to)
	if c.half && c.keyed {
		to = place(c.at)
	} else if c.half {
		if i := slices.IndexFunc(c.days[:], func(d gesture.Click) bool { return d.Hovered() }); i >= 0 {
			to = i
		}
	}
	return min(from, to), max(from, to)
}
