package rime

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// folding is the blocks of a Code: a line, and those after it that are further in.
type folding struct {
	last  []int        // of the block that each line starts, or the line itself
	shut  map[int]bool // the lines whose block is closed
	shown []int        // the lines that are not in a closed block
	on    bool         // Fold, in the last frame
	lit   int          // the line whose arrow is under the pointer, or -1
}

// blocks is where the block of each line ends. Empty lines are part of it, but for
// those at its end.
func blocks(lines []string) []int {
	last := make([]int, len(lines))
	type start struct{ line, in int }
	var open []start
	before := 0 // the last line that is not empty
	for i, l := range lines {
		last[i] = i
		code := strings.TrimLeft(l, " \t")
		if code == "" {
			continue
		}
		in := 0
		for _, r := range l[:len(l)-len(code)] {
			if in++; r == '\t' {
				in += len(tab) - 1
			}
		}
		for len(open) > 0 && open[len(open)-1].in >= in {
			last[open[len(open)-1].line] = before
			open = open[:len(open)-1]
		}
		open, before = append(open, start{i, in}), i
	}
	for _, s := range open {
		last[s.line] = before
	}
	return last
}

// fold works out which lines show. The first one in view stays there.
func (c *Code) fold() {
	at := 0
	if p := c.list.Position; p.First < len(c.shown) {
		at = c.shown[p.First]
	}
	c.on, c.shown = c.Fold, make([]int, 0, len(c.lines))
	for i := 0; i < len(c.lines); i++ {
		c.shown = append(c.shown, i)
		if c.Fold && c.shut[i] {
			i = c.last[i]
		}
	}
	if row := c.row(at); row < len(c.shown) && c.shown[row] != at {
		c.list.Position = layout.Position{First: row, BeforeEnd: true}
	} else {
		c.list.Position.First = row
	}
}

// row is that of line i in what shows, or of the closed block it is in.
func (c *Code) row(i int) int {
	row, ok := slices.BinarySearch(c.shown, i)
	if !ok {
		row--
	}
	return row
}

// folds says whether a block starts at line i.
func (c *Code) folds(i int) bool { return c.Fold && c.last[i] > i }

// turn closes or opens the block that starts at line i.
func (c *Code) turn(i int) {
	if c.shut == nil {
		c.shut = map[int]bool{}
	}
	c.shut[i] = !c.shut[i]
	c.fold()
}

// reveal opens the blocks that line i is hidden in.
func (c *Code) reveal(i int) {
	for c.shown[c.row(i)] != i {
		c.turn(c.shown[c.row(i)])
	}
}

// turnNear closes or opens a block for the keys: the one around what is selected,
// or else the first that it can in view.
func (c *Code) turnNear(shut bool) {
	p := c.list.Position
	from, to := min(p.First, len(c.shown)-1), min(p.First+p.Count, len(c.shown))
	if at := c.row(c.line(c.lo)); at >= from && at < to && (c.lo > 0 || c.hi > 0) {
		line := c.shown[at]
		for i := line; i >= 0; i-- {
			if c.folds(i) && c.last[i] >= line && c.shut[i] != shut {
				c.turn(i)
				return
			}
		}
	}
	for _, i := range c.shown[from:to] {
		if c.folds(i) && c.shut[i] != shut {
			c.turn(i)
			return
		}
	}
}

// foldAt is the line whose arrow, or "…" after it when it is closed, is at a point
// in the view, or -1.
func (c *Code) foldAt(gtx layout.Context, p f32.Point) int {
	if !c.Fold {
		return -1
	}
	y := -c.list.Position.Offset
	for _, i := range c.shown[min(c.list.Position.First, len(c.shown)-1):] {
		if y > int(p.Y) {
			break
		}
		if c.folds(i) {
			for _, r := range c.foldBoxes(gtx, i, y) {
				if p.Round().In(r) {
					return i
				}
			}
		}
		y += c.tall(i)
	}
	return -1
}

// foldBoxes are where line i, whose top is at y, has its arrow, and its "…" when it
// is closed.
func (c *Code) foldBoxes(gtx layout.Context, i, y int) []image.Rectangle {
	look, rows := c.look, c.rows(i)
	top, side := y+c.over(i), gtx.Dp(icon16)
	boxes := []image.Rectangle{image.Rect(look.arrow, top, look.arrow+side, top+look.height)}
	if c.shut[i] {
		r, in := rows[len(rows)-1], gtx.Dp(SpaceXXS)
		wide := gtx.Dp(foldWide)
		x := look.left + min(r.x(r.to).Ceil()+gtx.Dp(SpaceXS), look.wide-wide)
		bottom := top + len(rows)*look.height
		boxes = append(boxes, image.Rect(x, bottom-look.height+in, x+wide, bottom-in))
	}
	return boxes
}

// foldMarks draws what closes and opens the block at line i.
func (th *Theme) foldMarks(gtx layout.Context, c *Code, i, y int) {
	icon, name := "chevron_down", "Close"
	if c.shut[i] {
		icon, name = "chevron_right", "Open"
	}
	for n, r := range c.foldBoxes(gtx, i, y) {
		fg := th.Fg3
		if c.lit == i {
			fg = th.Fg1
		}
		off := op.Offset(r.Min).Push(gtx.Ops)
		area := clip.Rect{Max: r.Size()}.Push(gtx.Ops)
		pointer.CursorDefault.Add(gtx.Ops)
		gtx := gtx
		gtx.Constraints = layout.Exact(r.Size())
		if n == 0 {
			semantic.Button.Add(gtx.Ops)
			semantic.LabelOp(fmt.Sprintf("%s lines %d to %d", name, i+2, c.last[i]+1)).Add(gtx.Ops)
		} else {
			Fill(gtx, r.Size(), RadiusC, th.Control)
			icon = "more_horizontal"
		}
		layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon12, fg) })
		area.Pop()
		off.Pop()
	}
}
