package rime

import (
	"image"
	"slices"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// Palette finds a command by typing a part of its name, or some of its letters in
// order, over the whole window. It is as high as what it found. Up and Down move,
// Enter runs, and Esc or a click beside it closes.
//
// A command with a Sub opens the list of those instead, in the same card. Its name
// then stands before what is typed. Backspace with nothing typed, Esc, or a click
// on that name goes back. Typing finds what is in those lists from outside too.
type Palette struct {
	Hint string // in the empty search box
	Open bool

	// Flat shows the items in all lists as one long list, with the names of the lists
	// before them. Without it, each list opens on its own.
	Flat bool

	// SubPath is the item picked in the list inside the returned one, its Sub, then
	// the one in the list inside that, and so on. It is empty for one with no list.
	SubPath []int

	lookup
	scrim widget.Clickable
	shown bool
	fence fence
	since time.Time
	back  event.Tag // what had the keys before
	high  Ease      // of the card, which glides to what was found
}

// finder is a list of the items that were found, and the picked one of them.
type finder struct {
	list widget.List
	rows []widget.Clickable // of all the items
	at   int                // the picked one of those that can be, or -1
	ptr  image.Point
	cols int // how many are in a row, 0 for one

	// As the last frame left it. After a turn of the wheel the picked one is that
	// under the pointer, and it does not hold the list where it is.
	was    int
	pos    layout.Position
	turned bool
}

// Show opens it, with nothing typed.
func (p *Palette) Show() {
	p.Open, p.shown = true, false
	p.clear()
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
	path, closes := p.take(gtx, p.look(cmds, false, p.Flat), th.onTop(p))
	if closes || p.scrim.Clicked(gtx) {
		p.Open = false
		th.giveBack(gtx, p.back)
		gtx.Execute(op.InvalidateCmd{})
		if path == nil {
			return -1
		}
		p.SubPath = path[1:]
		return path[0]
	}
	s := p.look(cmds, false, p.Flat)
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
	Appear(gtx, p.since, func(gtx layout.Context) layout.Dimensions { return th.paletteCard(gtx, p, s) })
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

func (th *Theme) paletteCard(gtx layout.Context, p *Palette, s sight) layout.Dimensions {
	defer th.inCard()()
	esc := "Esc to close"
	if len(p.steps) > 0 {
		esc = "Esc to go back"
	}
	m := op.Record(gtx.Ops)
	g := gtx
	g.Constraints.Min = image.Point{}
	foot := layout.Flex{Axis: layout.Vertical}.Layout(g,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: SpaceS, Bottom: SpaceMNudge, Left: SpaceXL}.Layout(gtx, th.Line(Caption, th.Fg3, "Up and Down to move, Enter to run, "+esc).Layout)
		})).Size.Y
	drawFoot := m.Stop()
	m = op.Record(gtx.Ops)
	g.Constraints.Max.Y -= foot
	size := layout.Flex{Axis: layout.Vertical}.Layout(g,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: SpaceL, Bottom: SpaceL, Left: SpaceXL, Right: SpaceXL}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "search", icon20, th.Fg3) }),
					layout.Rigid(layout.Spacer{Width: SpaceM}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return th.box(gtx, &p.lookup, s, p.Hint, Subtitle) }))
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			return layout.Inset{Top: SpaceS, Bottom: SpaceS, Left: SpaceS, Right: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if len(s.found) == 0 {
					gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y, 4*gtx.Dp(RowHeight))
					return th.Empty(gtx, "search", "Nothing found", "Try another word.")
				}
				return th.found(gtx, &p.finder, s.all, s.found, s.can)
			})
		})).Size
	call := m.Stop()
	if p.since == gtx.Now { // it opens as high as it is
		p.high.From(float32(size.Y+foot), gtx.Now)
	}
	size.Y = int(p.high.Step(gtx, float32(size.Y+foot), appearFor/3) + .5)
	th.Frost(gtx, size, RadiusX)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, p) // takes the clicks beside its rows
	rows := clip.Rect{Max: image.Pt(size.X, size.Y-foot)}.Push(gtx.Ops)
	call.Add(gtx.Ops)
	rows.Pop()
	defer op.Offset(image.Pt(0, size.Y-foot)).Push(gtx.Ops).Pop()
	drawFoot.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

// found lists the items that were found, of which can can be picked.
func (th *Theme) found(gtx layout.Context, p *finder, cmds []MenuItem, found, can []int) layout.Dimensions {
	p.list.Axis = layout.Vertical
	if p.at != p.was || p.list.Position != p.pos { // by a key, or as it opened or what is typed changed
		p.turned = false
	}
	if ptr := th.Pointer(); ptr != p.ptr || p.turned { // not when a key moves the list under it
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
	if row := slices.IndexFunc(rows, func(r []int) bool { return slices.Contains(r, picked) }); picked >= 0 && row >= 0 && !p.turned {
		intoView(&p.list.List, row, p.at == 0)
	}
	was := p.list.Position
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
	if now := p.list.Position; was.First == p.pos.First && was.Offset == p.pos.Offset && (now.First != was.First || now.Offset != was.Offset) {
		p.turned = true
	}
	p.was, p.pos = p.at, p.list.Position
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
