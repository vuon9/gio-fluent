package rime

import (
	"image"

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
// the app's: it asks for each cell in view.
type Table struct {
	SortBy int
	Desc   bool
	list   widget.List
	heads  []widget.Clickable
	rows   []widget.Clickable
}

const cellPad unit.Dp = 12

func grown(cs []widget.Clickable, n int) []widget.Clickable {
	return append(cs, make([]widget.Clickable, max(n-len(cs), 0))...)
}

// Clicked is the row clicked this frame of n, or -1.
func (t *Table) Clicked(gtx layout.Context, n int) int {
	t.rows = grown(t.rows, n)
	for i := range n {
		if t.rows[i].Clicked(gtx) {
			return i
		}
	}
	return -1
}

// Sorted takes the clicks on the titles. It is true when they changed SortBy
// or Desc.
func (t *Table) Sorted(gtx layout.Context, cols []Column) bool {
	t.heads = grown(t.heads, len(cols))
	for i, c := range cols {
		if c.Sort && t.heads[i].Clicked(gtx) {
			t.Desc = t.SortBy == i && !t.Desc
			t.SortBy = i
			return true
		}
	}
	return false
}

// Table lays out n rows under the titles, which stay when the rows scroll.
// picked says which rows are, and cell draws one.
func (th *Theme) Table(gtx layout.Context, t *Table, cols []Column, n int, picked func(row int) bool, cell func(gtx layout.Context, row, col int) layout.Dimensions) layout.Dimensions {
	t.rows, t.heads = grown(t.rows, n), grown(t.heads, len(cols))
	t.list.Axis = layout.Vertical
	ws := columnWidths(gtx, cols)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return cells(gtx, cols, ws, 34, func(gtx layout.Context, i int) layout.Dimensions { return th.tableHead(gtx, t, cols[i], i) })
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			d := t.list.Layout(gtx, n, func(gtx layout.Context, row int) layout.Dimensions {
				c, on := &t.rows[row], picked(row)
				return th.press(gtx, c, semantic.Button, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
					semantic.SelectedOp(on).Add(gtx.Ops)
					size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(42))
					switch {
					case on:
						Fill(gtx, size, RadiusM, th.BrandBg)
					case c.Hovered():
						Fill(gtx, size, RadiusM, th.Hover)
					}
					return cells(gtx, cols, ws, 42, func(gtx layout.Context, i int) layout.Dimensions { return cell(gtx, row, i) })
				})
			})
			th.scrollThumb(gtx, &t.list.List, n, d.Size)
			return d
		}))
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
