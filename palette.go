package rime

import (
	"image"
	"slices"
	"strings"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// Palette finds a command by typing a part of its name, over the whole window.
// Up and Down move, Enter runs, and Esc or a click beside it closes.
type Palette struct {
	Hint string // in the empty search box
	Open bool

	finder
	search   widget.Editor
	scrim    widget.Clickable
	shown    bool
	fence    fence
	since    time.Time
	searched string
	back     event.Tag // what had the keys before
}

// finder is a list of the items that were found, and the picked one of them.
type finder struct {
	list widget.List
	rows []widget.Clickable // of all the items
	at   int                // the picked one of those that can be, or -1
	ptr  image.Point
	cols int // how many are in a row, 0 for one
}

// Show opens it, with nothing typed.
func (p *Palette) Show() {
	p.Open, p.shown, p.at, p.searched = true, false, 0, ""
	p.search.SetText("")
	p.list.Position = layout.Position{}
}

// found is the commands that have every word of what is typed, in their name
// or their hint. Headings are only there while nothing is typed.
func (p *Palette) found(cmds []MenuItem) []int {
	typed := p.search.Text()
	var out []int
	for i, c := range cmds {
		if strings.TrimSpace(typed) != "" && c.Heading {
			continue
		}
		if c.has(typed) {
			out = append(out, i)
		}
	}
	return out
}

// Palette lays out p, last in the window. It returns the command run in this
// frame, or -1.
func (th *Theme) Palette(gtx layout.Context, p *Palette, cmds []MenuItem) int {
	if !p.Open {
		return -1
	}
	if !p.shown {
		p.shown, p.since, p.ptr, p.back = true, gtx.Now, th.Pointer(), th.had(gtx)
		gtx.Execute(key.FocusCmd{Tag: &p.search})
	}
	p.search.SingleLine = true
	p.rows = grown(p.rows, len(cmds))
	found := p.found(cmds)
	can := slices.DeleteFunc(slices.Clone(found), func(i int) bool { return cmds[i].Heading || cmds[i].Off })
	run, esc := p.keys(gtx, &p.search, can, th.onTop(p))
	for _, i := range can {
		if p.rows[i].Clicked(gtx) {
			run = i
		}
	}
	if run >= 0 || esc || p.scrim.Clicked(gtx) {
		p.Open = false
		th.giveBack(gtx, p.back)
		gtx.Execute(op.InvalidateCmd{})
		return run
	}
	th.l.last = p
	size := gtx.Constraints.Max
	g := gtx
	g.Constraints = layout.Exact(size)
	p.scrim.Layout(g, func(gtx layout.Context) layout.Dimensions {
		th.scrim(gtx)
		return layout.Dimensions{Size: size}
	})
	defer p.fence.open(gtx, &p.search, &p.search)()
	gtx.Constraints = layout.Constraints{Max: image.Pt(min(size.X-gtx.Dp(2*windowRoom), gtx.Dp(paletteWide)), min(size.Y*3/4, gtx.Dp(paletteHigh)))}
	defer op.Offset(image.Pt((size.X-gtx.Constraints.Max.X)/2, size.Y/8)).Push(gtx.Ops).Pop()
	Appear(gtx, p.since, func(gtx layout.Context) layout.Dimensions { return th.paletteCard(gtx, p, cmds, found, can) })
	if p.search.Text() != p.searched {
		p.searched, p.at = p.search.Text(), 0
		p.list.Position = layout.Position{}
		gtx.Execute(op.InvalidateCmd{})
	}
	return -1
}

// keys takes the keys that the search box at tag does not need. It returns the
// item to run, or -1, and whether to close, with Esc when it is on top.
func (p *finder) keys(gtx layout.Context, tag event.Tag, can []int, top bool) (run int, esc bool) {
	run = -1
	filters := []event.Filter{key.Filter{Focus: tag, Name: key.NameUpArrow}, key.Filter{Focus: tag, Name: key.NameDownArrow},
		key.Filter{Focus: tag, Name: key.NameReturn}, key.Filter{Focus: tag, Name: key.NameEnter}}
	if top {
		filters = append(filters, key.Filter{Name: key.NameEscape})
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return run, esc
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		switch e.Name {
		case key.NameEscape:
			esc = true
		case key.NameUpArrow:
			p.at = max(p.at-1, 0)
		case key.NameDownArrow:
			p.at = max(min(p.at+1, len(can)-1), 0)
		default:
			if p.at < len(can) {
				run = can[p.at]
			}
		}
	}
}

func (th *Theme) paletteCard(gtx layout.Context, p *Palette, cmds []MenuItem, found, can []int) layout.Dimensions {
	m := op.Record(gtx.Ops)
	size := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: SpaceL, Bottom: SpaceL, Left: SpaceXL, Right: SpaceXL}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "search", icon20, th.Fg3) }),
					layout.Rigid(layout.Spacer{Width: SpaceM}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						e := th.Editor(&p.search, p.Hint)
						e.TextSize = Subtitle
						return e.Layout(gtx)
					}))
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			return layout.Inset{Top: SpaceS, Bottom: SpaceS, Left: SpaceS, Right: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if len(found) == 0 {
					return th.Empty(gtx, "search", "Nothing found", "Try another word.")
				}
				return th.found(gtx, &p.finder, cmds, found, can)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: SpaceS, Bottom: SpaceMNudge, Left: SpaceXL}.Layout(gtx, th.Line(Caption, th.Fg3, "Up and Down to move, Enter to run, Esc to close").Layout)
		})).Size
	call := m.Stop()
	th.Frost(gtx, size, RadiusX)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, p) // takes the clicks beside its rows
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

// found lists the items that were found, of which can can be picked.
func (th *Theme) found(gtx layout.Context, p *finder, cmds []MenuItem, found, can []int) layout.Dimensions {
	p.list.Axis = layout.Vertical
	if ptr := th.Pointer(); ptr != p.ptr { // the pointer picks when it moves, not when the list does under it
		p.ptr = ptr
		if i := slices.IndexFunc(can, func(i int) bool { return p.rows[i].Hovered() }); i >= 0 {
			p.at = i
		}
	}
	picked := -1
	if p.at >= 0 && p.at < len(can) {
		picked = can[p.at]
	}
	rows := inRows(cmds, found, p.cols)
	if row := slices.IndexFunc(rows, func(r []int) bool { return slices.Contains(r, picked) }); picked >= 0 && row >= 0 {
		intoView(&p.list.List, row, p.at == 0)
	}
	one := func(gtx layout.Context, i int) layout.Dimensions {
		if cmds[i].Heading {
			return th.menuItem(gtx, &p.rows[i], cmds[i], false)
		}
		if cmds[i].Off {
			gtx = gtx.Disabled()
			defer th.dim(gtx)()
		}
		return th.press(gtx, &p.rows[i], semantic.Button, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
			semantic.SelectedOp(i == picked).Add(gtx.Ops)
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			bg, in := transparent, menuIn(cmds[i])
			if i == picked {
				bg = th.Picked
			}
			in.Left, in.Right = SpaceM, SpaceM
			return Panel(gtx, bg, transparent, RadiusM, layout.Inset{}, tall(RowHeight, in, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, th.menuRow(&p.rows[i], cmds[i], th.Fg1, func(w layout.Widget) layout.FlexChild { return layout.Flexed(1, w) })...)
			}))
		})
	}
	d := th.rowList(gtx, &p.list.List, len(rows), thumbLane, func(gtx layout.Context, row int) layout.Dimensions {
		if p.cols <= 1 || cmds[rows[row][0]].Heading {
			return one(gtx, rows[row][0])
		}
		kids := make([]layout.FlexChild, p.cols)
		for col := range kids {
			kids[col] = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if col >= len(rows[row]) {
					return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
				}
				return one(gtx, rows[row][col])
			})
		}
		return layout.Flex{}.Layout(gtx, kids...)
	})
	d.Size.X = gtx.Constraints.Max.X
	th.scrollThumb(gtx, &p.list.List, len(rows), d.Size)
	return d
}

// inRows puts found in rows of cols, with a Heading in a row of its own.
func inRows(items []MenuItem, found []int, cols int) (rows [][]int) {
	for _, i := range found {
		if last := len(rows) - 1; last >= 0 && len(rows[last]) < cols && !items[i].Heading && !items[rows[last][0]].Heading {
			rows[last] = append(rows[last], i)
			continue
		}
		rows = append(rows, []int{i})
	}
	return rows
}

// intoView scrolls l to a row that is not all in view. The first one that can be
// picked shows what is over it too, such as its heading.
func intoView(l *layout.List, row int, first bool) {
	pos := l.Position
	switch {
	case first:
		l.Position = layout.Position{}
	case row < pos.First || row == pos.First && pos.Offset > 0:
		l.ScrollTo(row)
	case pos.Count > 0 && (row > pos.First+pos.Count-1 || row == pos.First+pos.Count-1 && pos.OffsetLast < 0):
		l.ScrollTo(row)
		l.ScrollBy(-float32(pos.Count - 2))
	}
}
