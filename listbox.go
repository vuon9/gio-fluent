package rime

import (
	"image"
	"slices"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// Listbox is a list that is always there to pick from, where a Select opens
// one. It works as a list in Finder: a click or an arrow key picks a row, and
// letters go to a name.
//
// With Several, a click with Shift picks all up to that row, and one with Cmd,
// or Ctrl on Windows and Linux, adds a row or takes it back. Shift with an arrow
// key picks more too, and Cmd-A picks all.
type Listbox struct {
	Title   string // what it is a list of, for screen readers
	Several bool
	// Ticks is for several picks without Shift or Cmd: each row has a tick, which
	// a click, Space or Enter turns on and off. The arrow keys only move then.
	Ticks  bool
	Picked []string // the names of the picked items, or their IDs
	Moves  bool     // the arrow keys only move, and Space or Enter picks
	Across bool     // from left to right, with Left and Right

	list    Scroll
	rows    []gesture.Click
	letters letters
	at      string // the row that the keys are at
	from    string // where a range starts
	ring    bool   // the keys moved last, and not the pointer
}

// Listbox lays out l with items, whose Headings start a group. It says whether
// l.Picked changed in this frame.
func (th *Theme) Listbox(gtx layout.Context, l *Listbox, items []MenuItem) (layout.Dimensions, bool) {
	was := l.Picked
	for len(l.rows) < len(items) {
		l.rows = append(l.rows, gesture.Click{})
	}
	var can []int
	for i, it := range items {
		if !it.Heading && !it.Off {
			can = append(can, i)
		}
	}
	first, end := l.list.Position.First, l.list.Position.First+l.list.Position.Count
	for i := first; i < min(end, len(items)); i++ {
		l.clicks(gtx, items, can, i)
	}
	l.keys(gtx, items, can)

	ring := -1
	if l.ring && gtx.Focused(l) && len(can) > 0 {
		ring = can[max(l.row(items, can), 0)]
	}
	shown := slices.Clone(items)
	for i := range shown {
		shown[i].Checked, shown[i].Stay = false, l.Ticks
	}
	shown = bared(shown)
	defer th.dim(gtx)()
	picked := func(i int) bool {
		return i >= 0 && i < len(items) && !items[i].Heading && slices.Contains(l.Picked, items[i].id())
	}
	l.list.Rows = true
	m := op.Record(gtx.Ops)
	row := func(gtx layout.Context, i int) layout.Dimensions {
		if i < first || i >= end {
			l.rows[i].Update(gtx.Source) // or it would miss a press before the next frame
		}
		shown[i].Checked = l.Ticks && picked(i) // only here, as there can be many rows and picks
		return th.listboxRow(gtx, &l.rows[i], shown[i], picked(i), l.Across, func(gtx layout.Context, size image.Point) {
			switch {
			case picked(i) && !l.Ticks && l.Across:
				Fill(gtx, size, RadiusM, th.Picked)
			case picked(i) && !l.Ticks:
				pickedRow(gtx, size, th.Picked, picked(i-1), picked(i+1))
			case l.rows[i].Hovered() && !items[i].Off && gtx.Enabled():
				Fill(gtx, size, RadiusM, th.Hover)
			}
			if i == ring {
				th.innerRing(gtx, size, RadiusM)
			}
		})
	}
	var d layout.Dimensions
	if l.Across {
		l.list.Axis = layout.Horizontal
		gtx.Constraints.Min.Y = 0
		d = l.list.List.Layout(gtx, len(items), row)
	} else {
		d = th.Scroll(gtx, &l.list, len(items), row)
	}
	call := m.Stop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, l)
	semantic.LabelOp(l.Title).Add(gtx.Ops)
	call.Add(gtx.Ops)
	return d, !slices.Equal(l.Picked, was)
}

// row is the place in can of the row that the keys are at: the one they went to
// last, or else the first that is picked. It is -1 when there is none.
func (l *Listbox) row(items []MenuItem, can []int) int {
	if i := slices.IndexFunc(can, func(i int) bool { return items[i].id() == l.at }); i >= 0 {
		return i
	}
	picked := among(l.Picked)
	return slices.IndexFunc(can, func(i int) bool { return picked[items[i].id()] })
}

// among is for finding many names in names, which takes too long one by one.
func among(names []string) map[string]bool {
	in := make(map[string]bool, len(names))
	for _, name := range names {
		in[name] = true
	}
	return in
}

func (l *Listbox) clicks(gtx layout.Context, items []MenuItem, can []int, i int) {
	for {
		e, ok := l.rows[i].Update(gtx.Source)
		if !ok {
			return
		}
		to := slices.Index(can, i)
		if e.Kind != gesture.KindClick || to < 0 {
			continue
		}
		l.pick(items, can, to, e.Modifiers)
		l.ring = false
		gtx.Execute(key.FocusCmd{Tag: l})
	}
}

// pick is a click on the row at to, or Space there.
func (l *Listbox) pick(items []MenuItem, can []int, to int, mods key.Modifiers) {
	name := items[can[to]].id()
	switch {
	case l.Several && mods.Contain(key.ModShift):
		l.upTo(items, can, to)
		return
	case l.Several && (l.Ticks || mods.Contain(key.ModShortcut)):
		if i := slices.Index(l.Picked, name); i >= 0 {
			l.Picked = slices.Delete(slices.Clone(l.Picked), i, i+1)
		} else {
			l.Picked = append(slices.Clone(l.Picked), name)
		}
	default:
		l.Picked = []string{name}
	}
	l.at, l.from = name, name
}

// upTo picks the rows from where the range starts up to the one at to. With
// Ticks, those that were picked stay so.
func (l *Listbox) upTo(items []MenuItem, can []int, to int) {
	from := slices.IndexFunc(can, func(i int) bool { return items[i].id() == l.from })
	if from < 0 {
		from = max(l.row(items, can), 0)
		l.from = items[can[from]].id()
	}
	var picked []string
	if l.Ticks {
		picked = slices.Clone(l.Picked)
	}
	in := among(picked)
	for _, i := range can[min(from, to) : max(from, to)+1] {
		if name := items[i].id(); !in[name] {
			picked, in[name] = append(picked, name), true
		}
	}
	l.Picked, l.at = picked, items[can[to]].id()
}

func (l *Listbox) keys(gtx layout.Context, items []MenuItem, can []int) {
	filters := []event.Filter{key.FocusFilter{Target: l}, key.Filter{Focus: l, Optional: key.ModShift}}
	if l.Several {
		filters = append(filters, key.Filter{Focus: l, Name: "A", Required: key.ModShortcut})
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return
		}
		if e, ok := ev.(key.FocusEvent); ok && !e.Focus {
			l.ring = true // for the next time, unless a click gives it the keys
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || len(can) == 0 {
			continue
		}
		at, last := l.row(items, can), len(can)-1
		to, page := -1, max(l.list.Position.Count-1, 1)
		back, on := key.NameUpArrow, key.NameDownArrow
		if l.Across {
			back, on = key.NameLeftArrow, key.NameRightArrow
		}
		switch e.Name {
		case back:
			to = max(at-1, 0)
		case on:
			to = min(at+1, last)
		case key.NamePageUp:
			to = max(at-page, 0)
		case key.NamePageDown:
			to = min(max(at, 0)+page, last)
		case key.NameHome:
			to = 0
		case key.NameEnd:
			to = last
		default:
			switch {
			case e.Modifiers.Contain(key.ModShortcut):
				l.Picked = nil
				for _, i := range can {
					l.Picked = append(l.Picked, items[i].id())
				}
				continue
			case l.letters.picks(gtx, e):
				l.ring = true
				l.pick(items, can, max(at, 0), 0)
				continue
			}
			e.Modifiers = 0
			if to = slices.Index(can, l.letters.typeTo(gtx, items, can, at, e)); to < 0 {
				continue
			}
		}
		l.ring = true
		switch {
		case l.Several && e.Modifiers.Contain(key.ModShift):
			l.upTo(items, can, to)
		case l.Ticks, l.Moves:
			l.at, l.from = items[can[to]].id(), items[can[to]].id()
		default:
			l.pick(items, can, to, 0)
		}
		intoView(&l.list.List, can[to], to == 0)
	}
}

// listboxRow lays out it over what back draws.
func (th *Theme) listboxRow(gtx layout.Context, c *gesture.Click, it MenuItem, picked, across bool, back func(gtx layout.Context, size image.Point)) layout.Dimensions {
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	text := func(w layout.Widget) layout.FlexChild { return layout.Flexed(1, w) }
	if across { // as wide as what is in it
		gtx.Constraints.Min.X, text = 0, func(w layout.Widget) layout.FlexChild { return layout.Rigid(w) }
	}
	if it.Heading && across {
		return tall(ControlHeight, layout.Inset{Left: SpaceMNudge, Right: SpaceSNudge}, th.Strong(Caption, th.Fg3, it.Label).Layout)(gtx)
	}
	if it.Heading {
		return layout.Inset{Top: SpaceS, Bottom: SpaceXS, Left: SpaceMNudge}.Layout(gtx, th.Strong(Caption, th.Fg3, it.Label).Layout)
	}
	if it.Off && gtx.Enabled() {
		gtx = gtx.Disabled()
		defer th.dim(gtx)()
	}
	return th.tap(gtx, c, it.Label, picked, func(gtx layout.Context) layout.Dimensions {
		fg := th.Fg1
		if it.Danger {
			fg = th.Danger
		}
		m := op.Record(gtx.Ops)
		d := tall(ControlHeight, menuIn(it), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.menuLead(gtx, it, fg) }),
				text(func(gtx layout.Context) layout.Dimensions { return th.menuText(gtx, it, fg) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.menuKey(gtx, it) }))
		})(gtx)
		face := m.Stop()
		back(gtx, d.Size)
		face.Add(gtx.Ops)
		return d
	})
}
