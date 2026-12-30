package rime

import (
	"image"
	"slices"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// The sub menus of a Menu, one beside the other. The menu itself is level 0,
// the sub menu open beside it level 1, and so on.

// subMenu is a sub menu that is open.
type subMenu struct {
	of   int // the item it is of, in the level before
	hl   int // the item the keys are at, -1 for none
	rows []widget.Clickable
	high []rowHigh
	box  image.Rectangle // where it is, from the menu's button
}

// rowHigh is how high a row is, and that with the line over it.
type rowHigh struct{ row, all int }

// spot is an item of a level.
type spot struct{ level, item int }

// hoverDelay is how long the pointer rests before a sub menu or a menu opens,
// and hoverLeave how long it may be off a menu it opened.
const (
	hoverDelay = 100 * time.Millisecond
	hoverLeave = 250 * time.Millisecond
)

func (m *Menu) itemsAt(items []MenuItem, level int) []MenuItem {
	for _, s := range m.subs[:level] {
		items = items[s.of].Sub
	}
	return items
}

func (m *Menu) rowsAt(level int) []widget.Clickable {
	if level == 0 {
		return m.items
	}
	return m.subs[level-1].rows
}

func (m *Menu) hlAt(level int) *int {
	if level == 0 {
		return &m.hl
	}
	return &m.subs[level-1].hl
}

// openSub opens the sub menu of an item, in place of others from its level.
func (m *Menu) openSub(at spot) {
	if !m.isOpen(at) {
		m.subs = append(m.subs[:at.level:at.level], subMenu{of: at.item, hl: -1})
	}
}

func (m *Menu) isOpen(at spot) bool { return at.level < len(m.subs) && m.subs[at.level].of == at.item }

// closeSubs closes the sub menus after a level, and leaves the keys no deeper.
func (m *Menu) closeSubs(level int) {
	if level < len(m.subs) {
		m.subs = m.subs[:level]
	}
	m.level = min(m.level, level)
}

// keepSubs makes room for the rows, and closes a sub menu whose item is gone.
func (m *Menu) keepSubs(items []MenuItem) {
	m.items = grown(m.items, len(items))
	for i := range m.subs {
		s := &m.subs[i]
		if s.of >= len(items) || len(items[s.of].Sub) == 0 {
			m.closeSubs(i)
			return
		}
		items = items[s.of].Sub
		s.rows = grown(s.rows, len(items))
	}
}

// firstSub puts the keys on the first row they can go to of the deepest sub
// menu.
func (m *Menu) firstSub(items []MenuItem) {
	m.level = len(m.subs)
	if rows := subRows(m.itemsAt(items, m.level)); len(rows) > 0 {
		*m.hlAt(m.level) = rows[0]
	}
}

// subRows are the rows of a sub menu the keys go to.
func subRows(sub []MenuItem) []int {
	var out []int
	for i, it := range sub {
		if !it.Off && !it.Heading {
			out = append(out, i)
		}
	}
	return out
}

// hover opens the sub menu of the item the pointer rests on, or closes those
// beside it. On the way to an open sub menu, the pointer may cross other items.
func (m *Menu) hover(gtx layout.Context, th *Theme, items []MenuItem) {
	over := spot{level: -1}
	for level := len(m.subs); level >= 0 && over.level < 0; level-- {
		rows := m.rowsAt(level)
		for i := range rows {
			if rows[i].Hovered() {
				over = spot{level, i}
			}
		}
	}
	switch ptr := th.l.ptr; {
	case over != m.over:
		m.over, m.overAt, m.rested, m.from = over, gtx.Now, false, ptr
	case ptr != m.from:
		if over.level >= 0 && over.level < len(m.subs) && aims(m.from, ptr, m.subs[over.level].box.Add(m.org)) {
			m.overAt = gtx.Now
		}
		m.from = ptr
	}
	if m.rested || over.level < 0 {
		return
	}
	if at := m.overAt.Add(th.Waits.menu()); gtx.Now.Before(at) {
		gtx.Execute(op.InvalidateCmd{At: at})
		return
	}
	m.rested = true
	all := m.itemsAt(items, over.level)
	switch {
	case m.isOpen(over) || over.item >= len(all):
	case len(all[over.item].Sub) > 0 && !all[over.item].Off:
		m.closeSubs(over.level)
		m.openSub(over)
		*m.hlAt(over.level) = over.item
	default:
		m.closeSubs(over.level)
	}
}

// aims says whether the pointer goes from a place toward box: it stays between
// the lines to the two near corners.
func aims(from, to image.Point, box image.Rectangle) bool {
	x := box.Min.X
	if from.X > x {
		x = box.Max.X
	}
	side := func(a, b image.Point) int { return (b.X-a.X)*(to.Y-a.Y) - (b.Y-a.Y)*(to.X-a.X) }
	top, bottom := image.Pt(x, box.Min.Y), image.Pt(x, box.Max.Y)
	a, b, c := side(from, top), side(top, bottom), side(bottom, from)
	return a >= 0 && b >= 0 && c >= 0 || a <= 0 && b <= 0 && c <= 0
}

// menuHover opens a menu with Hover when the pointer rests on its button, and
// closes it when the pointer left both. Until a click it takes no keys but Esc.
func (th *Theme) menuHover(gtx layout.Context, m *Menu) {
	ptr, button := th.l.ptr, image.Rectangle{Max: m.size}.Add(m.org)
	if m.shut && !ptr.In(button) {
		m.shut = false
	}
	switch {
	case m.Open && !m.loose:
	case !m.Open && (!m.button.Hovered() || m.shut):
		m.restAt = time.Time{}
	case !m.Open && m.restAt.IsZero():
		m.restAt = gtx.Now
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(th.Waits.menu())})
	case !m.Open:
		if at := m.restAt.Add(th.Waits.menu()); gtx.Now.Before(at) {
			gtx.Execute(op.InvalidateCmd{At: at})
			return
		}
		if o := th.l.open; o != nil && o != m && o.Open {
			o.Open = false
			th.closed(gtx, o)
		}
		m.Open, m.loose, m.leftAt = true, true, time.Time{}
		m.start(gtx, th, m.at)
	default:
		for {
			ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				m.Open = false
			}
		}
		on := ptr.In(button) || ptr.In(m.box.Add(m.org)) || slices.ContainsFunc(m.subs, func(s subMenu) bool { return ptr.In(s.box.Add(m.org)) })
		switch {
		case on:
			m.leftAt = time.Time{}
		case m.leftAt.IsZero():
			m.leftAt = gtx.Now
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(th.Waits.leave())})
		case gtx.Now.Before(m.leftAt.Add(th.Waits.leave())):
			gtx.Execute(op.InvalidateCmd{At: m.leftAt.Add(th.Waits.leave())})
		default:
			m.Open = false
		}
		if !m.Open {
			th.closed(gtx, m)
		}
	}
}

// menuSubs draws the open sub menus of m, whose own panel is at box, each
// beside the item it is of.
func (th *Theme) menuSubs(gtx layout.Context, m *Menu, items []MenuItem, box image.Rectangle) {
	gap, left := gtx.Dp(SpaceXS), m.Right
	if m.Beside {
		left = box.Max.X <= 0 // away from the button
	}
	top := m.top
	for i := range m.subs {
		s := &m.subs[i]
		items = bared(items[s.of].Sub)
		open := -1
		if i+1 < len(m.subs) {
			open = m.subs[i+1].of
		}
		rec := op.Record(gtx.Ops)
		g := gtx
		g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(menuWide), gtx.Dp(menuHigh))}
		g.Constraints.Max.X = th.menuWidth(g, items, gtx.Dp(menuLeast), len(items) >= searchFrom)
		d := th.popup(g, func(gtx layout.Context) layout.Dimensions {
			s.high = make([]rowHigh, len(items))
			kids := make([]layout.FlexChild, len(items))
			for j := range items {
				kids[j] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.menuLined(gtx, &s.rows[j], items[j], j == s.hl || j == open, j > 0, &s.high[j])
				})
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		})
		panel := rec.Stop()
		x := [2]int{box.Max.X + gap, box.Min.X - d.Size.X - gap} // right and left of the one before
		if m.placed {
			switch {
			case !left && m.org.X+x[0]+d.Size.X > th.l.win.X-gtx.Dp(edge):
				left = true
			case left && m.org.X+x[1] < gtx.Dp(edge):
				left = false
			}
		}
		at := image.Pt(x[0], box.Min.Y+top)
		if left {
			at.X = x[1]
		}
		if m.placed {
			_, at.Y = th.place(gtx, m.org, at.X, at.Y, at.Y, d.Size)
		}
		box = image.Rectangle{Max: d.Size}.Add(at)
		s.box = box
		func() {
			defer op.Offset(at).Push(gtx.Ops).Pop()
			area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
			event.Op(gtx.Ops, m) // takes the clicks beside its rows
			area.Pop()
			panel.Add(gtx.Ops)
		}()
		if open >= 0 {
			top = topOf(s.high, 0, open)
		}
	}
}

// topOf is how far the row i is under the row from.
func topOf(high []rowHigh, from, i int) int {
	y := 0
	for ; from < i && from < len(high); from++ {
		y += high[from].all
	}
	if i < len(high) {
		y += high[i].all - high[i].row
	}
	return y
}

// menuLined is an item with the line over it, if it has one, and tells high.
func (th *Theme) menuLined(gtx layout.Context, c *widget.Clickable, it MenuItem, hl, lined bool, high *rowHigh) layout.Dimensions {
	row := func(gtx layout.Context) layout.Dimensions {
		d := th.menuItem(gtx, c, it, hl)
		high.row = d.Size.Y
		return d
	}
	var d layout.Dimensions
	if it.Line && lined {
		d = layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(th.menuLine), layout.Rigid(row))
	} else {
		d = row(gtx)
	}
	high.all = d.Size.Y
	return d
}
