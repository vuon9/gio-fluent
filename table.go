package rime

import (
	"cmp"
	"fmt"
	"image"
	"slices"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Column is a column of a Table. One with no Width and no Fit shares what the
// others leave.
type Column struct {
	Title string
	Width unit.Dp
	Fit   bool // as wide as its text, for dates, sums and states: the widest in the first 100 rows, and no more than half of the table
	End   bool // its cells line up at the right, as numbers do
	Sort  bool // a click on its title sorts by it
	Goes  int  // with too little room for all columns, those with a number are not shown, the lowest one first; 0 stays
}

// Unsorted is the SortBy of a Table whose rows are in an order of their own. No
// title has an arrow until one is clicked.
const Unsorted = -1

// Table keeps a table's clicks, its scroll and how it is sorted. Its rows are
// the app's: it asks for each cell in view, so there can be many thousands.
// The arrows, Page Up, Page Down, Home and End go to another row from the one
// that has the keys or was clicked.
type Table struct {
	SortBy int // the column the rows are sorted by, or Unsorted
	Desc   bool
	Size   Size      // how high its rows and titles are, such as "compact" for many rows in an app that is roomy; "" goes with the app
	Boxes  bool      // a box before each row, to pick it, and one over them for all
	Picked int       // how many of the rows are picked, for the box over them
	Resize bool      // the lines between the titles drag, to make a column wider and the next one narrower
	Widths []unit.Dp // of the columns once a line was dragged, for the app to keep; nil for those of the Columns

	list  widget.List
	bar   scroller
	high  int // of the rows in view
	heads []widget.Clickable
	grips []grip
	rows  map[int]*tableRow // those in view
	all   widget.Clickable
	last  int // the row whose box was clicked last, from 1, for a range; 0 for none
	n     int

	fits  []unit.Dp // of the columns with Fit, the widest so far
	fitAs unit.Sp   // the size of the text then

	at    int  // the row clicked last while the arrows start there, from 1; 0 for none
	atBox bool // the click was on its box
	going bool // the keys go to that row once it is in view
}

type tableRow struct{ click, box widget.Clickable }

// tag is what has the keys, the row or its box.
func (r *tableRow) tag(box bool) event.Tag {
	if box {
		return &r.box
	}
	return &r.click
}

// grip is the line at the end of a column, which drags.
type grip struct {
	hover, held bool
	by          float32 // from the line to where the pointer holds it
}

// heights are those of a row and of the titles.
func (t *Table) heights() (row, head unit.Dp) {
	s := sizes[cmp.Or(t.Size, picked.size)]
	return s.tableRow, s.tableHead
}

func grown(cs []widget.Clickable, n int) []widget.Clickable {
	return append(cs, make([]widget.Clickable, max(n-len(cs), 0))...)
}

// Clicked is the row clicked this frame of n, or -1. A click on its box is
// not one on the row: see Picks.
func (t *Table) Clicked(gtx layout.Context, n int) int {
	for i, r := range t.rows {
		if r.click.Clicked(gtx) && i < n {
			t.from(gtx, i, false)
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
		t.from(gtx, i, true)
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
	defer th.tight()()
	rowHeight, headHeight := t.heights()
	t.heads = grown(t.heads, len(cols))
	t.list.Axis, t.list.Even = layout.Vertical, true
	left := 0
	if t.Boxes {
		left = gtx.Dp(markSize + 2*SpaceM)
	}
	room := gtx
	room.Constraints.Max.X -= left
	bar := 0 // the room for it, beside the rows
	if n*gtx.Dp(rowHeight) > gtx.Constraints.Max.Y-gtx.Dp(headHeight)-gtx.Dp(1) {
		bar = gtx.Dp(barLane)
	}
	room.Constraints.Max.X -= bar
	cols = th.fitted(room, t, cols, n, cell)
	in := t.fit(room, cols)
	ws := t.widths(room, cols, in)
	cols = pick(cols, in)
	was := t.rows
	t.keys(gtx, n)
	t.rows = make(map[int]*tableRow, len(was))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if t.Boxes {
				th.tableBox(gtx, &t.all, "All rows", headHeight, n > 0 && t.Picked >= n, t.Picked > 0 && t.Picked < n)
			}
			defer op.Offset(image.Pt(left, 0)).Push(gtx.Ops).Pop()
			d := cells(gtx, cols, ws, headHeight, func(gtx layout.Context, i int) layout.Dimensions { return th.tableHead(gtx, t, cols[i], in[i]) })
			th.tableGrips(gtx, t, ws, d.Size.Y)
			d.Size.X += left
			return d
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			t.bar.update(gtx, &t.list.List, n)
			m := op.Record(gtx.Ops)
			d := t.list.Layout(gtx, n, func(gtx layout.Context, row int) layout.Dimensions {
				gtx.Constraints.Max.X -= bar
				gtx.Constraints.Min.X = min(gtx.Constraints.Min.X, gtx.Constraints.Max.X)
				r := was[row]
				if r == nil {
					r = new(tableRow)
				}
				t.rows[row] = r
				if row == t.at-1 && !t.going {
					t.keep(gtx)
				}
				on := picked(row)
				d := th.press(gtx, &r.click, semantic.Button, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
					semantic.SelectedOp(on).Add(gtx.Ops)
					size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(rowHeight))
					switch {
					case on:
						fill := th.BrandBg
						if t.Boxes { // the ticks say it, and there may be many
							fill = th.Bg4
						}
						pickedRow(gtx, size, fill, row > 0 && picked(row-1), row < n-1 && picked(row+1))
					case r.click.Hovered() || r.box.Hovered():
						Fill(gtx, size, RadiusM, th.Hover)
					}
					defer op.Offset(image.Pt(left, 0)).Push(gtx.Ops).Pop()
					cells(gtx, cols, ws, rowHeight, func(gtx layout.Context, i int) layout.Dimensions { return cell(gtx, row, in[i]) })
					return layout.Dimensions{Size: size}
				})
				if t.Boxes {
					th.tableBox(gtx, &r.box, fmt.Sprint("Row ", row+1), rowHeight, on, false)
				}
				return d
			})
			call := m.Stop()
			if bar > 0 {
				// The rows go under the line at the top, and are cut round at the end.
				r := gtx.Dp(RadiusM)
				ends := shape(gtx, image.Rect(0, -2*r, gtx.Constraints.Max.X-bar, d.Size.Y), r).Push(gtx.Ops)
				call.Add(gtx.Ops)
				ends.Pop()
				d.Size.X = gtx.Constraints.Max.X
			} else {
				call.Add(gtx.Ops)
			}
			if t.going {
				t.keep(gtx)
			}
			t.bar.layout(gtx, th, &t.list.List, n, d.Size)
			t.high = d.Size.Y
			return d
		}))
}

// inView says that a row was in view in the last frame, and not only laid out.
func (t *Table) inView(row int) bool {
	p := t.list.Position
	return row >= p.First && row < p.First+p.Count
}

// keep lets t have the keys, and takes no clicks from the rows.
func (t *Table) keep(gtx layout.Context) {
	defer clip.Rect{}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, t)
}

// from lets the arrows start at a row that was clicked. The row itself does
// not get the keys, so it shows no ring, and Space and Enter stay the app's.
func (t *Table) from(gtx layout.Context, row int, box bool) {
	if r := t.rows[row]; !gtx.Focused(&r.click) && !gtx.Focused(&r.box) { // a click with the keys
		t.at, t.atBox, t.going = row+1, box, false
		gtx.Execute(key.FocusCmd{Tag: t})
	}
}

// keys moves the keys from a row to another, or from its box to another box,
// and scrolls there.
func (t *Table) keys(gtx layout.Context, n int) {
	for t.at > 0 {
		if _, ok := gtx.Event(key.FocusFilter{Target: t}); ok {
			continue
		}
		if !gtx.Focused(t) {
			t.at, t.going = 0, false
		}
		break
	}
	at, box, on := t.at-1, t.atBox, event.Tag(t)
	if r := t.rows[at]; t.going && r != nil && t.inView(at) {
		t.going, on = false, r.tag(box)
		gtx.Execute(key.FocusCmd{Tag: on})
	}
	for i, r := range t.rows {
		if gtx.Focused(&r.click) {
			at, box, on = i, false, &r.click
		} else if gtx.Focused(&r.box) {
			at, box, on = i, true, &r.box
		}
	}
	if at < 0 || at >= n {
		return
	}
	rowHeight, _ := t.heights()
	was, row, glide := at, gtx.Dp(rowHeight), false
	for {
		ev, ok := gtx.Event(rowKeys(on)...)
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			at += map[key.Name]int{key.NameUpArrow: -1, key.NameDownArrow: 1, key.NamePageUp: -t.high / row, key.NamePageDown: t.high / row,
				key.NameHome: -n, key.NameEnd: n}[e.Name]
			at = min(max(at, 0), n-1)
			glide = jumps(e.Name)
		}
	}
	if at == was {
		return
	}
	later := glide && !t.inView(at)
	reveal(gtx, &t.list.List, at, row, t.high, glide)
	r := t.rows[at]
	if later { // it comes into view later
		t.at, t.atBox, t.going = at+1, box, true
		gtx.Execute(key.FocusCmd{Tag: t})
		gtx.Event(append(rowKeys(t), key.FocusFilter{Target: t})...)
		return
	}
	if r == nil { // it comes into view now
		r = new(tableRow)
		t.rows[at] = r
	}
	on, t.going = r.tag(box), false
	gtx.Execute(key.FocusCmd{Tag: on})
	gtx.Event(rowKeys(on)...) // or it would miss a key pressed before the next frame
}

func rowKeys(on event.Tag) []event.Filter {
	var fs []event.Filter
	for _, name := range []key.Name{key.NameUpArrow, key.NameDownArrow, key.NamePageUp, key.NamePageDown, key.NameHome, key.NameEnd} {
		fs = append(fs, key.Filter{Focus: on, Name: name})
	}
	return fs
}

// fit is the places in cols of those that are shown.
func (t *Table) fit(gtx layout.Context, cols []Column) []int {
	in := make([]int, len(cols))
	for i := range in {
		in[i] = i
	}
	for {
		needs, next := 0, -1
		for at, i := range in {
			wide := cmp.Or(cols[i].Width, fillLeast)
			if len(t.Widths) == len(cols) {
				if wide = t.Widths[i]; cols[i].Width == 0 {
					wide = min(wide, fillLeast)
				}
			}
			needs += gtx.Dp(wide)
			if goes := cols[i].Goes; goes > 0 && (next < 0 || goes < cols[in[next]].Goes) {
				next = at
			}
		}
		if next < 0 || needs <= gtx.Constraints.Max.X+len(in) { // the widths may be rounded up
			return in
		}
		in = slices.Delete(in, next, next+1)
	}
}

// pick is those of all at the places in.
func pick[T any](all []T, in []int) []T {
	out := make([]T, len(in))
	for at, i := range in {
		out[at] = all[i]
	}
	return out
}

// widths is how wide each of the columns that are in is, after what was dragged.
func (t *Table) widths(gtx layout.Context, cols []Column, in []int) []int {
	var had []unit.Dp
	if len(t.Widths) == len(cols) {
		had = pick(t.Widths, in)
	}
	ws := columnWidths(gtx, pick(cols, in), had)
	if !t.Resize {
		return ws
	}
	if len(t.grips) != len(in)-1 {
		t.grips = make([]grip, max(len(in)-1, 0))
	}
	least, end, dragged := gtx.Dp(narrowest), 0, false
	for i := range t.grips {
		g := &t.grips[i]
		end += ws[i]
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: g, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Enter | pointer.Leave})
			if !ok {
				break
			}
			e, ok := ev.(pointer.Event)
			if !ok {
				continue
			}
			switch e.Kind {
			case pointer.Enter:
				g.hover = true
			case pointer.Leave:
				g.hover = false
			case pointer.Press:
				g.held, g.by = true, e.Position.X-float32(end)
			case pointer.Release, pointer.Cancel:
				g.held = false
			case pointer.Drag:
				if !g.held {
					continue
				}
				by := int(e.Position.X-g.by) - end
				by = min(max(by, min(least-ws[i], 0)), max(ws[i+1]-least, 0))
				ws[i], ws[i+1], end, dragged = ws[i]+by, ws[i+1]-by, end+by, true
			}
		}
	}
	if dragged {
		wide := make([]unit.Dp, len(cols))
		for i, c := range cols { // those that are not in keep theirs
			if wide[i] = cmp.Or(c.Width, fillLeast); had != nil {
				wide[i] = t.Widths[i]
			}
		}
		for at, i := range in {
			wide[i] = gtx.Metric.PxToDp(ws[at])
		}
		t.Widths = wide
	}
	return ws
}

// tableGrips draws the lines between the titles, over them.
func (th *Theme) tableGrips(gtx layout.Context, t *Table, ws []int, h int) {
	if !t.Resize {
		return
	}
	x, near, long, thin := 0, gtx.Dp(gripNear), gtx.Dp(gripLong), gtx.Dp(1)
	for i := range t.grips {
		g := &t.grips[i]
		x += ws[i]
		c := th.Stroke1
		if g.hover || g.held {
			c = th.Fg3
		}
		paint.FillShape(gtx.Ops, c, clip.Rect{Min: image.Pt(x-thin, (h-long)/2), Max: image.Pt(x, (h+long)/2)}.Op())
		in := clip.Rect{Min: image.Pt(x-near, 0), Max: image.Pt(x+near, h)}.Push(gtx.Ops)
		pointer.CursorColResize.Add(gtx.Ops)
		event.Op(gtx.Ops, g)
		in.Pop()
	}
}

// tableBox is a box to pick with, in the middle of all the room a click on it
// has. It has a line in it when some of its rows are picked.
func (th *Theme) tableBox(gtx layout.Context, c *widget.Clickable, name string, h unit.Dp, on, some bool) {
	th.press(gtx, c, semantic.CheckBox, name, RadiusM, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(markSize+2*SpaceM), gtx.Dp(h)))
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.check(gtx, on, some) })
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
	return th.press(gtx, c, semantic.Button, "", min(RadiusC, roundMark), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(l.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if t.SortBy != i {
					return layout.Dimensions{}
				}
				icon := "chevron_up"
				if t.Desc {
					icon = "chevron_down"
				}
				return layout.Inset{Left: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon10, fg) })
			}))
	})
}

// fitted is cols, where those with Fit have the Width of their text. It looks at
// the same rows in every frame, and no column gets narrower again, so that none
// moves while the rows scroll, or while a search leaves fewer of them.
func (th *Theme) fitted(gtx layout.Context, t *Table, cols []Column, n int, cell func(gtx layout.Context, row, col int) layout.Dimensions) []Column {
	const rows = 100
	defer func(was bool) { th.l.still = was }(th.l.still)
	th.l.still = true // the controls in the cells are only looked at
	if len(t.fits) != len(cols) || t.fitAs != Body {
		t.fits, t.fitAs = make([]unit.Dp, len(cols)), Body
	}
	cols, look, most := slices.Clone(cols), wideOf(gtx.Disabled()), gtx.Metric.PxToDp(gtx.Constraints.Max.X/2)
	for i, c := range cols {
		if !c.Fit {
			continue
		}
		wide := widthOf(look, th.Label(Caption, th.Fg3, c.Title).Layout)
		if c.Sort {
			wide += gtx.Dp(SpaceXS) + gtx.Dp(icon10)
		}
		for row := range min(n, rows) {
			wide = max(wide, widthOf(look, func(gtx layout.Context) layout.Dimensions { return cell(gtx, row, i) }))
		}
		t.fits[i] = max(t.fits[i], gtx.Metric.PxToDp(wide+2*gtx.Dp(SpaceM)+1)) // 1: the way back to pixels rounds
		cols[i].Width = min(t.fits[i], most)
	}
	return cols
}

// squeeze makes ws narrower by lacks in all, each by its share of what it has over
// least, and returns by how much it could.
func squeeze(ws []int, lacks, least int) (by int) {
	over := 0
	for _, w := range ws {
		over += max(w-least, 0)
	}
	lacks = min(lacks, over)
	for i, w := range ws {
		if w > least {
			ws[i] -= lacks * (w - least) / over
			by += w - ws[i]
		}
	}
	return by
}

// columnWidths is how wide each column is. dragged are the widths a person
// gave them, or nil: columns with no Width of their own then share what is
// left as they did, so they still grow with the window. In little room the
// others get narrower, and leave them some.
func columnWidths(gtx layout.Context, cols []Column, dragged []unit.Dp) []int {
	ws, left, share := make([]int, len(cols)), gtx.Constraints.Max.X, float64(0)
	part := func(i int) float64 { return 1 }
	if len(dragged) == len(cols) {
		part = func(i int) float64 { return max(float64(dragged[i]), 1) }
	}
	for i, c := range cols {
		if c.Width == 0 {
			share += part(i)
			continue
		}
		if ws[i] = gtx.Dp(c.Width); len(dragged) == len(cols) {
			ws[i] = gtx.Dp(dragged[i])
		}
		left -= ws[i]
	}
	if lacks := int(share)*gtx.Dp(fillLeast) - left; lacks > 0 && len(dragged) != len(cols) {
		left += squeeze(ws, lacks, gtx.Dp(narrowest))
	}
	for i, c := range cols {
		if c.Width == 0 {
			ws[i] = max(int(float64(left)*part(i)/share+.01), 0) // .01: a drag moves no other line by rounding
		}
	}
	return ws
}

// cells lays out one line of a table h high, each cell in the middle of it.
func cells(gtx layout.Context, cols []Column, ws []int, h unit.Dp, cell func(gtx layout.Context, i int) layout.Dimensions) layout.Dimensions {
	size, pad, x := image.Pt(gtx.Constraints.Max.X, gtx.Dp(h)), gtx.Dp(SpaceM), 0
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
