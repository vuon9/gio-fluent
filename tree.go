package rime

import (
	"image"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

// TreeItem is one row of a Tree, with the rows in it.
type TreeItem struct {
	ID     string // like no other in the tree, such as a path
	Name   string
	Icon   string // before its name
	End    string // a few quiet words at its right end, such as a count
	Folder bool   // it opens, also with nothing in it yet; one with Items always does
	Items  []TreeItem
}

// Tree is rows in rows that open, such as files in folders. A click picks one,
// and its arrow or a double click opens it. With the keys, Up and Down go to
// another row, and Right and Left open and close. Only the rows in view are
// drawn, so there can be many thousands.
type Tree struct {
	Items  []TreeItem
	Picked string          // the ID of the row picked
	Open   map[string]bool // the IDs of the rows that are open

	list Scroll
	high int // of the rows in view
	flat []treeLine
	rows map[string]*treeRow // those in view
	ring bool                // it shows that it has the keys: they did not come with a click
}

// treeLine is an item that shows, as no row it is in is closed.
type treeLine struct {
	*TreeItem
	deep, in int // how many rows it is in, and the line of the last of them, or -1
}

func (l treeLine) opens() bool { return l.Folder || len(l.Items) > 0 }

type treeRow struct{ click, arrow gesture.Click }

const treeIndent = 18 // dp, for each row it is in

// Tree lays out t, and says whether Picked was changed.
func (th *Theme) Tree(gtx layout.Context, t *Tree) (layout.Dimensions, bool) {
	was := t.Picked
	t.lines()
	t.clicks(gtx)
	t.keys(gtx)
	t.lines() // as they are now

	ring := -1
	if t.ring && gtx.Focused(t) {
		ring = max(t.at(), 0)
	}
	before := t.rows
	t.rows = make(map[string]*treeRow, len(before))
	t.list.Even, t.list.Rows = true, true
	d := th.Scroll(gtx, &t.list, len(t.flat), func(gtx layout.Context, i int) layout.Dimensions {
		l := t.flat[i]
		r := before[l.ID]
		if r == nil {
			r = new(treeRow)
			r.click.Update(gtx.Source) // or it would miss a press before the next frame
			r.arrow.Update(gtx.Source)
		}
		t.rows[l.ID] = r
		return th.treeRow(gtx, r, l, l.ID == t.Picked, t.Open[l.ID], i == ring)
	})
	t.high = d.Size.Y
	defer pointer.PassOp{}.Push(gtx.Ops).Pop() // the clicks go to the rows
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, t)
	return d, t.Picked != was
}

// lines finds the rows that show.
func (t *Tree) lines() {
	t.flat = t.flat[:0]
	var add func(items []TreeItem, deep, in int)
	add = func(items []TreeItem, deep, in int) {
		for i := range items {
			l := treeLine{&items[i], deep, in}
			t.flat = append(t.flat, l)
			if t.Open[l.ID] {
				add(l.Items, deep+1, len(t.flat)-1)
			}
		}
	}
	add(t.Items, 0, -1)
}

// at is the line of the row picked, or -1 when it does not show.
func (t *Tree) at() int {
	for i, l := range t.flat {
		if l.ID == t.Picked {
			return i
		}
	}
	return -1
}

// open opens or closes the row at line i. When the row picked is in one that
// closes, that one is picked.
func (t *Tree) open(i int, on bool) {
	l := t.flat[i]
	if !l.opens() {
		return
	}
	if t.Open == nil {
		t.Open = map[string]bool{}
	}
	if on {
		t.Open[l.ID] = true
		return
	}
	for in := t.at(); in >= 0; in = t.flat[in].in {
		if in == i {
			t.Picked = l.ID
		}
	}
	delete(t.Open, l.ID)
}

func (t *Tree) clicks(gtx layout.Context) {
	for i, l := range t.flat {
		r := t.rows[l.ID]
		if r == nil {
			continue
		}
		turn := tapped(gtx, &r.arrow)
		for {
			e, ok := r.click.Update(gtx.Source)
			if !ok {
				break
			}
			if e.Kind != gesture.KindClick {
				continue
			}
			t.Picked, t.ring = l.ID, false
			turn = turn || e.NumClicks == 2
			gtx.Execute(key.FocusCmd{Tag: t})
		}
		if turn {
			t.open(i, !t.Open[l.ID])
		}
	}
}

func (t *Tree) keys(gtx layout.Context) {
	filters := []event.Filter{key.FocusFilter{Target: t}}
	for _, name := range []key.Name{key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow, key.NamePageUp, key.NamePageDown,
		key.NameHome, key.NameEnd, key.NameReturn, key.NameEnter, key.NameSpace} {
		filters = append(filters, key.Filter{Focus: t, Name: name})
	}
	row := gtx.Dp(RowHeight)
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return
		}
		if e, ok := ev.(key.FocusEvent); ok && !e.Focus {
			t.ring = true // for the next time, unless a click gives it the keys
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || len(t.flat) == 0 {
			continue
		}
		t.ring = true
		at := t.at()
		to := at
		switch e.Name {
		case key.NameUpArrow:
			to--
		case key.NameDownArrow:
			to++
		case key.NamePageUp:
			to -= t.high / row
		case key.NamePageDown:
			to += t.high / row
		case key.NameHome:
			to = 0
		case key.NameEnd:
			to = len(t.flat) - 1
		default:
			if at < 0 {
				continue
			}
			l := t.flat[at]
			switch {
			case e.Name == key.NameLeftArrow && (!t.Open[l.ID] || !l.opens()):
				to = l.in // out to the one it is in
			case e.Name == key.NameRightArrow && t.Open[l.ID] && len(l.Items) > 0:
				to++ // in to the first in it
			default:
				t.open(at, e.Name == key.NameRightArrow || e.Name != key.NameLeftArrow && !t.Open[l.ID])
				t.lines()
			}
			if to < 0 {
				continue
			}
		}
		to = min(max(to, 0), len(t.flat)-1)
		t.Picked = t.flat[to].ID
		reveal(&t.list.Position, to, row, t.high)
	}
}

func (th *Theme) treeRow(gtx layout.Context, r *treeRow, l treeLine, picked, open, ring bool) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(RowHeight))
	th.tap(gtx, &r.click, l.Name, picked, func(gtx layout.Context) layout.Dimensions {
		switch {
		case picked:
			Fill(gtx, size, RadiusM, th.Picked)
		case r.click.Hovered() || r.arrow.Hovered():
			Fill(gtx, size, RadiusM, th.Hover)
		}
		return layout.Dimensions{Size: size}
	})
	if ring {
		th.innerRing(gtx, size, RadiusM)
	}
	const arrow = 24
	at := unit.Dp(4 + treeIndent*l.deep)
	if l.opens() { // it lies over the row, so a click on it does not pick
		icon, name := "chevron_right", "Open "+l.Name
		if open {
			icon, name = "chevron_down", "Close "+l.Name
		}
		c := th.Fg3
		if r.arrow.Hovered() {
			c = th.Fg1
		}
		off := op.Offset(image.Pt(gtx.Dp(at), 0)).Push(gtx.Ops)
		th.tap(gtx, &r.arrow, name, false, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(arrow), size.Y))
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 12, c) })
		})
		off.Pop()
	}
	gtx.Constraints = layout.Exact(size)
	layout.Inset{Left: at + arrow + 2, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return Middle(gtx, func(gtx layout.Context) layout.Dimensions {
			var kids []layout.FlexChild
			if l.Icon != "" {
				kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, l.Icon, 18, th.Fg2) }),
					layout.Rigid(layout.Spacer{Width: 8}.Layout))
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, append(kids,
				layout.Flexed(1, th.Line(Body, th.Fg1, l.Name).Layout),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(th.Line(Caption, th.Fg3, l.End).Layout))...)
		})
	})
	return layout.Dimensions{Size: size}
}
