package rime

import (
	"fmt"
	"image"

	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Column is a column of a Table. One with no Width shares what the others
// leave.
type Column struct {
	Title string
	Width unit.Dp
	End   bool // its cells line up at the right, as numbers do
	Sort  bool // a click on its title sorts by it
}

// Table keeps a table's clicks, its scroll and how it is sorted. Its rows are
// the app's: it asks for each cell in view, so there can be many thousands.
type Table struct {
	SortBy int
	Desc   bool
	Boxes  bool // a box before each row, to pick it, and one over them for all
	Picked int  // how many of the rows are picked, for the box over them

	list  widget.List
	bar   scroller
	heads []widget.Clickable
	rows  map[int]*tableRow // those in view
	all   widget.Clickable
	last  int // the row whose box was clicked last, from 1, for a range; 0 for none
	n     int
}

type tableRow struct{ click, box widget.Clickable }

const (
	cellPad   unit.Dp = 12
	rowHeight unit.Dp = 42
	boxWidth  unit.Dp = 42
)

func grown(cs []widget.Clickable, n int) []widget.Clickable {
	return append(cs, make([]widget.Clickable, max(n-len(cs), 0))...)
}

// Clicked is the row clicked this frame of n, or -1. A click on its box is
// not one on the row: see Picks.
func (t *Table) Clicked(gtx layout.Context, n int) int {
	for i, r := range t.rows {
		if r.click.Clicked(gtx) && i < n {
			return i
		}
	}
	return -1
}

// Picks takes the clicks on the boxes of n rows. All rows from the first
// number up to the one before the second are now picked, or not picked when on
// is false. A click changes one row, a Shift-click all rows since the last
// click, and a click on the box over them every row. With no click, the two
// numbers are the same.
func (t *Table) Picks(gtx layout.Context, n int, picked func(row int) bool) (from, to int, on bool) {
	if n != t.n { // other rows: the last click was on one of the old
		t.n, t.last = n, 0
	}
	if t.all.Clicked(gtx) {
		t.last = 0
		return 0, n, t.Picked < n
	}
	for i, r := range t.rows {
		c, ok := r.box.Update(gtx)
		if !ok || i >= n {
			continue
		}
		from, to, on = i, i+1, !picked(i)
		if c.Modifiers.Contain(key.ModShift) && t.last > 0 {
			from, to = min(i, t.last-1), max(i, t.last-1)+1
		}
		t.last = i + 1
		return from, to, on
	}
	return 0, 0, false
}

// Sorted takes the clicks on the titles. It is true when they changed SortBy
// or Desc.
func (t *Table) Sorted(gtx layout.Context, cols []Column) bool {
	t.heads = grown(t.heads, len(cols))
	for i, c := range cols {
		if c.Sort && t.heads[i].Clicked(gtx) {
			t.Desc = t.SortBy == i && !t.Desc
			t.SortBy, t.last = i, 0
			return true
		}
	}
	return false
}

// Table lays out n rows under the titles, which stay when the rows scroll.
// picked says which rows are, and cell draws one.
func (th *Theme) Table(gtx layout.Context, t *Table, cols []Column, n int, picked func(row int) bool, cell func(gtx layout.Context, row, col int) layout.Dimensions) layout.Dimensions {
	t.heads = grown(t.heads, len(cols))
	t.list.Axis, t.list.Even = layout.Vertical, true
	left := 0
	if t.Boxes {
		left = gtx.Dp(boxWidth)
	}
	room := gtx
	room.Constraints.Max.X -= left
	ws := columnWidths(room, cols)
	was := t.rows
	t.rows = make(map[int]*tableRow, len(was))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if t.Boxes {
				th.tableBox(gtx, &t.all, "All rows", 34, n > 0 && t.Picked >= n, t.Picked > 0 && t.Picked < n)
			}
			defer op.Offset(image.Pt(left, 0)).Push(gtx.Ops).Pop()
			d := cells(gtx, cols, ws, 34, func(gtx layout.Context, i int) layout.Dimensions { return th.tableHead(gtx, t, cols[i], i) })
			d.Size.X += left
			return d
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			t.bar.update(gtx, &t.list.List, n)
			d := t.list.Layout(gtx, n, func(gtx layout.Context, row int) layout.Dimensions {
				r := was[row]
				if r == nil {
					r = new(tableRow)
				}
				t.rows[row] = r
				on := picked(row)
				d := th.press(gtx, &r.click, semantic.Button, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
					semantic.SelectedOp(on).Add(gtx.Ops)
					size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(rowHeight))
					switch {
					case on:
						Fill(gtx, size, RadiusM, th.BrandBg)
					case r.click.Hovered() || r.box.Hovered():
						Fill(gtx, size, RadiusM, th.Hover)
					}
					defer op.Offset(image.Pt(left, 0)).Push(gtx.Ops).Pop()
					cells(gtx, cols, ws, rowHeight, func(gtx layout.Context, i int) layout.Dimensions { return cell(gtx, row, i) })
					return layout.Dimensions{Size: size}
				})
				if t.Boxes {
					th.tableBox(gtx, &r.box, fmt.Sprint("Row ", row+1), rowHeight, on, false)
				}
				return d
			})
			t.bar.layout(gtx, th, &t.list.List, n, d.Size)
			return d
		}))
}

// tableBox is a box to pick with, in the middle of all the room a click on it
// has. It has a line in it when some of its rows are picked.
func (th *Theme) tableBox(gtx layout.Context, c *widget.Clickable, name string, h unit.Dp, on, some bool) {
	th.press(gtx, c, semantic.CheckBox, name, RadiusM, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(boxWidth), gtx.Dp(h)))
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			icon := "checkmark"
			if some {
				icon = "subtract"
			}
			return th.mark(gtx, on || some, min(RadiusM, 6), func(gtx layout.Context) { Icon(gtx, icon, 14, th.OnBrand) })
		})
	})
}

func (th *Theme) tableHead(gtx layout.Context, t *Table, col Column, i int) layout.Dimensions {
	c := &t.heads[i]
	fg := th.Fg3
	if t.SortBy == i && col.Sort || c.Hovered() {
		fg = th.Fg1
	}
	l := th.Label(Caption, fg, col.Title)
	if !col.Sort {
		return l.Layout(gtx)
	}
	return th.press(gtx, c, semantic.Button, "", min(RadiusC, 6), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(l.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if t.SortBy != i {
					return layout.Dimensions{}
				}
				icon := "chevron_up"
				if t.Desc {
					icon = "chevron_down"
				}
				return layout.Inset{Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 10, fg) })
			}))
	})
}

func columnWidths(gtx layout.Context, cols []Column) []int {
	ws, left, share := make([]int, len(cols)), gtx.Constraints.Max.X, 0
	for i, c := range cols {
		ws[i] = gtx.Dp(c.Width)
		left -= ws[i]
		if c.Width == 0 {
			share++
		}
	}
	for i, c := range cols {
		if c.Width == 0 {
			ws[i] = max(left/share, 0)
		}
	}
	return ws
}

// cells lays out one line of a table h high, each cell in the middle of it.
func cells(gtx layout.Context, cols []Column, ws []int, h unit.Dp, cell func(gtx layout.Context, i int) layout.Dimensions) layout.Dimensions {
	size, pad, x := image.Pt(gtx.Constraints.Max.X, gtx.Dp(h)), gtx.Dp(cellPad), 0
	for i, c := range cols {
		g := gtx
		g.Constraints = layout.Constraints{Max: image.Pt(max(ws[i]-2*pad, 0), size.Y)}
		m := op.Record(gtx.Ops)
		d := cell(g, i)
		call := m.Stop()
		at := image.Pt(x+pad, (size.Y-d.Size.Y)/2)
		if c.End {
			at.X = x + ws[i] - pad - d.Size.X
		}
		in := clip.Rect(image.Rect(x, 0, x+ws[i], size.Y)).Push(gtx.Ops)
		off := op.Offset(at).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		in.Pop()
		x += ws[i]
	}
	return layout.Dimensions{Size: size}
}
