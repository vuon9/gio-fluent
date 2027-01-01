package rime

import (
	"image"
	"image/color"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"golang.org/x/image/math/fixed"
)

// Code keeps some code to read, in colors and with line numbers. Its text can
// be selected and copied, and a click on a number selects that line. Long
// lines wrap. Your app gives the colors, from a highlighter of its choice.
type Code struct {
	Colors  [][]CodeToken // the tokens of each line; set them when they are ready, the text shows plain until then
	Numbers bool          // the number of each line, before it
	Fold    bool          // a block can be closed to its first line, by the arrow before it, or by Left and Right. A block is a line and those after it that are further in, in any language
	Pane    bool          // a CodeView that fills a pane, for its focus ring to take the pane's corners; else it takes a card's

	text   string
	lines  []string
	starts []int // where each line starts in text
	list   layout.List
	bar    scroller

	lo, hi   int    // the selected text
	anchor   [2]int // what the press that began it selected
	clicks   int
	pressAt  time.Duration
	pointer  f32.Point // the last press or drag
	drag     bool
	scrolled time.Time // the last time a drag past the edge scrolled
	pressed  bool      // it got the keys by a press, so it shows no ring

	look codeLook
	laid map[int][]codeRow
	hunt hunt
	folding
}

// CodeToken is a part of a line, or of the text of a Field or a Selectable, Len
// bytes long.
type CodeToken struct {
	Len  int
	Kind CodeKind
}

// CodeKind is what a token is. CodeColors of the theme has a color for each.
type CodeKind uint8

const (
	CodePlain CodeKind = iota
	CodeComment
	CodeKeyword
	CodeString
	CodeConstant // numbers, true and false, attributes
	CodeFunction
	CodeType
	CodeTag
	CodeAdded // of a diff
	CodeRemoved
	CodeVariable
	CodeBuiltin // a type of the language itself, such as string
	codeKinds
)

func (th *Theme) codeColor(k CodeKind) color.NRGBA {
	if k < codeKinds && th.CodeColors[k].A > 0 {
		return th.CodeColors[k]
	}
	return th.Fg1
}

// SetText shows other text, plain and with nothing selected. The same text
// again changes nothing.
func (c *Code) SetText(s string) {
	if s == c.text && c.lines != nil {
		return
	}
	c.text, c.lines, c.starts, c.Colors = s, strings.Split(s, "\n"), nil, nil
	at := 0
	for i, l := range c.lines {
		c.starts = append(c.starts, at)
		at += len(l) + 1
		c.lines[i] = strings.TrimSuffix(l, "\r")
	}
	c.lo, c.hi, c.anchor, c.clicks, c.drag, c.laid = 0, 0, [2]int{}, 0, false, nil
	c.list.Position = layout.Position{}
	c.folding = folding{last: blocks(c.lines), lit: -1}
	c.fold()
}

// Text is all of the text.
func (c *Code) Text() string { return c.text }

// Selected is the selected text, or "".
func (c *Code) Selected() string { return c.text[c.lo:c.hi] }

// Copy puts the selected text on the clipboard, or all of it when none is.
func (c *Code) Copy(gtx layout.Context) {
	s := c.Selected()
	if s == "" {
		s = c.text
	}
	gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(s))})
}

// Code shows c as a block, for example in a chat, with a title and buttons
// over it. It is as high as its text, and scrolls when there is less room.
func (th *Theme) Code(gtx layout.Context, title string, c *Code, acts ...layout.FlexChild) layout.Dimensions {
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	d := Panel(gtx, th.Bg3, transparent, RadiusL, layout.Inset{Top: SpaceS, Bottom: SpaceM, Left: SpaceL, Right: SpaceS}, func(gtx layout.Context) layout.Dimensions {
		head := append([]layout.FlexChild{layout.Flexed(1, th.Line(Caption, th.Fg3, title).Layout)}, acts...)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return atLeast(gtx, SmallHeight, layout.Inset{}, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, head...)
				})
			}),
			layout.Rigid(layout.Spacer{Height: SpaceXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.code(gtx, c, 0, SpaceS, 0) }))
	})
	if c.keyed(gtx) {
		th.innerRing(gtx, d.Size, RadiusL)
	}
	return d
}

// CodeView shows c as a whole file, over all the room there is. The file can
// be long: only the lines in view are laid out.
func (th *Theme) CodeView(gtx layout.Context, c *Code) layout.Dimensions {
	size := gtx.Constraints.Max
	th.code(gtx, c, SpaceL, SpaceL, SpaceMNudge)
	if c.keyed(gtx) {
		r := RadiusL
		if c.Pane {
			r = RadiusX
			if th.square() {
				r = 0
			}
		}
		th.innerRing(gtx, size, r)
	}
	return layout.Dimensions{Size: size}
}

// keyed says c has the keys, and not from a press.
func (c *Code) keyed(gtx layout.Context) bool { return gtx.Focused(c) && !c.pressed }

const (

	// Of a line with more bytes, such as one of a minified file, only these
	// show. The "…" after them is the rest.
	codeMost = 100000

	tab = "    "
)

// codeLook is what the rows of a line depend on, beside its text.
type codeLook struct {
	shaper *text.Shaper
	font   font.Font
	px     int
	number int // where the numbers end
	arrow  int // where the arrows of the blocks start
	left   int // and the text
	wide   int // the room for it
	height int // of a row
	end    int // the room over the first line and under the last
}

// codeRow is a row of a line: glyphs, and the bytes of the line each stands for.
type codeRow struct {
	glyphs []text.Glyph
	from   []int
	to     int
}

func (r codeRow) start() int { return r.from[0] }

func (th *Theme) code(gtx layout.Context, c *Code, left, right, end unit.Dp) layout.Dimensions {
	if c.lines == nil {
		c.SetText("")
	}
	look := codeLook{shaper: th.Shaper, font: th.Mono, px: gtx.Sp(List), left: gtx.Dp(left), height: gtx.Sp(codeHeight), end: gtx.Dp(end)}
	if c.Numbers {
		look.number = look.left + look.width(strings.Repeat("0", len(strconv.Itoa(len(c.lines)))))
		look.left = look.number + gtx.Dp(SpaceL)
	}
	if c.Fold {
		if c.Numbers {
			look.left = look.number + gtx.Dp(SpaceS)
		}
		look.arrow = look.left
		look.left += gtx.Dp(icon16 + SpaceS)
	}
	if c.on != c.Fold {
		c.fold()
	}
	look.wide = max(gtx.Constraints.Max.X-look.left-gtx.Dp(right), look.px)
	if look != c.look || len(c.laid) > 2000 {
		c.look, c.laid = look, nil
	}
	c.update(gtx)
	if th.l.find != nil {
		th.lays(c)
	}
	c.bar.update(gtx, &c.list, len(c.shown))

	m := op.Record(gtx.Ops)
	c.list.Axis, c.list.Even = layout.Vertical, true
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	d := c.list.Layout(gtx, len(c.shown), func(gtx layout.Context, row int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, c.tall(c.shown[row]))}
	})
	// The lines are drawn once it is known where they are: of a long one, only the rows in view.
	y := -c.list.Position.Offset
	for row := c.list.Position.First; row < len(c.shown) && y < d.Size.Y; row++ {
		i := c.shown[row]
		th.codeLine(gtx, c, i, y, d.Size.Y)
		y += c.tall(i)
	}
	call := m.Stop()

	area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, c)
	text := clip.Rect{Min: image.Pt(look.left, 0), Max: d.Size}.Push(gtx.Ops)
	pointer.CursorText.Add(gtx.Ops)
	text.Pop()
	call.Add(gtx.Ops)
	area.Pop()
	c.bar.layout(gtx, th, &c.list, len(c.shown), d.Size)
	return d
}

// codeLine draws the rows of line i that are in a view high. Its top is at y.
func (th *Theme) codeLine(gtx layout.Context, c *Code, i, y, high int) {
	look, rows := c.look, c.rows(i)
	top := y + c.over(i)
	if c.Numbers {
		n := look.rows(strconv.Itoa(i+1), 1<<20)[0]
		look.ink(gtx, n, image.Pt(look.number-n.x(n.to).Ceil(), top), func(int) color.NRGBA { return th.Fg3 })
	}
	marked := th.Picked
	if gtx.Focused(c) {
		marked = th.Select
	}
	lo, hi := c.lo-c.starts[i], c.hi-c.starts[i]
	found := c.found(th, i)
	var tokens []CodeToken
	if i < len(c.Colors) {
		tokens = c.Colors[i]
	}
	inkAt := th.codeInk(tokens)
	first := min(max(-top/look.height, 0), len(rows))
	for j := first; j < len(rows) && top+j*look.height < high; j++ {
		r, at := rows[j], image.Pt(look.left, top+j*look.height)
		for _, f := range found {
			if box, ok := c.span(r, f[0]-c.starts[i], f[1]-c.starts[i]); ok {
				th.light(gtx, box.Add(at), th.l.find.at == Findable(c) && th.l.find.from == f[0])
			}
		}
		if a, b := max(lo, r.start()), min(hi, r.to); lo < hi && (a < b || a == b && hi > b && j == len(rows)-1) {
			x0, x1 := r.x(a).Floor(), r.x(b).Ceil()
			if hi > r.to && j == len(rows)-1 { // the end of the line too
				x1 += look.px / 2
			}
			paint.FillShape(gtx.Ops, marked, clip.Rect{Min: at.Add(image.Pt(x0, 0)), Max: at.Add(image.Pt(x1, look.height))}.Op())
		}
		look.ink(gtx, r, at, inkAt)
	}
	if c.folds(i) {
		th.foldMarks(gtx, c, i, y)
	}
	if s := c.lines[i]; s != "" {
		area := clip.Rect{Min: image.Pt(look.left, top), Max: image.Pt(gtx.Constraints.Max.X, top+len(rows)*look.height)}.Push(gtx.Ops)
		semantic.LabelOp(s[:runeStart(s, codeMost)]).Add(gtx.Ops)
		area.Pop()
	}
}

// codeInk is the color at each byte of a line, asked for from its start on: that of
// the token there, and else that of plain code.
func (th *Theme) codeInk(tokens []CodeToken) func(from int) color.NRGBA {
	plain := th.codeColor(CodePlain)
	next, col := 0, plain // the token col is of ends at next
	return func(from int) color.NRGBA {
		for next <= from {
			if len(tokens) == 0 {
				return plain
			}
			next += tokens[0].Len
			col = th.codeColor(tokens[0].Kind)
			tokens = tokens[1:]
		}
		return col
	}
}

// spans are the colors of s for a text of Gio, which counts in runes.
func (th *Theme) spans(s string, tokens []CodeToken) (all []widget.Span) {
	if len(tokens) == 0 {
		return nil
	}
	inkAt := th.codeInk(tokens)
	for i := range s {
		if c := inkAt(i); len(all) == 0 || c != all[len(all)-1].Color {
			all = append(all, widget.Span{Color: c})
		}
		all[len(all)-1].Runes++
	}
	return all
}

// ink draws a row at a place.
func (l codeLook) ink(gtx layout.Context, r codeRow, at image.Point, colorAt func(from int) color.NRGBA) {
	for i := 0; i < len(r.glyphs); {
		c, j := colorAt(r.from[i]), i+1
		for j < len(r.glyphs) && colorAt(r.from[j]) == c {
			j++
		}
		g := r.glyphs[i:j]
		base := (l.height-(g[0].Ascent+g[0].Descent).Ceil())/2 + g[0].Ascent.Ceil()
		off := op.Affine(f32.AffineId().Offset(f32.Pt(float32(at.X)+float32(g[0].X)/64, float32(at.Y+base)))).Push(gtx.Ops)
		ink(gtx, c, clip.Outline{Path: l.shaper.Shape(g)}.Op())
		if call := l.shaper.Bitmaps(g); call != (op.CallOp{}) {
			call.Add(gtx.Ops)
		}
		off.Pop()
		i = j
	}
}

// rows lays s out in rows at most wide.
func (l codeLook) rows(s string, wide int) []codeRow {
	most := runeStart(s, codeMost)
	shown := strings.ReplaceAll(s[:most], "\t", tab)
	if most < len(s) {
		shown += "…"
	}
	l.shaper.LayoutString(text.Parameters{Font: l.font, PxPerEm: fixed.I(l.px), MaxWidth: wide, DisableSpaceTrim: true}, shown)
	var out []codeRow
	var row codeRow
	at, tabbed := 0, 0
	for g, ok := l.shaper.NextGlyph(); ok; g, ok = l.shaper.NextGlyph() {
		row.glyphs, row.from = append(row.glyphs, g), append(row.from, at)
		for range g.Runes {
			switch {
			case at >= most: // the "…"
				at = len(s)
			case s[at] == '\t' && tabbed < len(tab)-1:
				tabbed++
			default:
				_, n := utf8.DecodeRuneInString(s[at:])
				at, tabbed = at+n, 0
			}
		}
		if g.Flags&text.FlagLineBreak != 0 {
			row.to = at
			out, row = append(out, row), codeRow{}
		}
	}
	return out
}

func (l codeLook) width(s string) int {
	r := l.rows(s, 1<<20)[0]
	return r.x(r.to).Ceil()
}

// x is where byte at of the line is in the row.
func (r codeRow) x(at int) fixed.Int26_6 {
	for i, from := range r.from {
		if from >= at {
			return r.glyphs[i].X
		}
	}
	g := r.glyphs[len(r.glyphs)-1]
	return g.X + g.Advance
}

// near is the byte of the line whose start is nearest to x or, with on, the
// one x is on.
func (r codeRow) near(x float32, on bool) int {
	for i, g := range r.glyphs {
		end := g.X + g.Advance/2
		if on {
			end = g.X + g.Advance
		}
		if x < float32(end)/64 {
			return r.from[i]
		}
	}
	return r.to
}

// rows are those of line i, and one of no text for an empty line.
func (c *Code) rows(i int) []codeRow {
	if c.laid == nil {
		c.laid = make(map[int][]codeRow)
	}
	r, ok := c.laid[i]
	if !ok {
		r = c.look.rows(c.lines[i], c.look.wide)
		c.laid[i] = r
	}
	return r
}

// over is the room over line i, and tall its height with that and what is
// under it.
func (c *Code) over(i int) int {
	if i == 0 {
		return c.look.end
	}
	return 0
}

func (c *Code) tall(i int) int {
	h := c.over(i) + len(c.rows(i))*c.look.height
	if i == c.shown[len(c.shown)-1] {
		h += c.look.end
	}
	return h
}

// at is the place in the text nearest to a point in the view or, after more
// than one click, of the character it is on.
func (c *Code) at(p f32.Point) int {
	row, y := min(c.list.Position.First, len(c.shown)-1), int(p.Y)+c.list.Position.Offset
	for row < len(c.shown)-1 && y >= c.tall(c.shown[row]) {
		y -= c.tall(c.shown[row])
		row++
	}
	i := c.shown[row]
	rows := c.rows(i)
	r := rows[min(max((y-c.over(i))/c.look.height, 0), len(rows)-1)]
	return c.starts[i] + r.near(p.X-float32(c.look.left), c.clicks > 1)
}

// scrolls says the text is higher than its room.
func (c *Code) scrolls() bool {
	p := c.list.Position
	return p.First > 0 || p.Offset > 0 || p.Count < len(c.shown) || p.OffsetLast < 0
}

func (c *Code) update(gtx layout.Context) {
	filters := []event.Filter{
		key.FocusFilter{Target: c},
		key.Filter{Focus: c, Name: "C", Required: key.ModShortcut},
		key.Filter{Focus: c, Name: "A", Required: key.ModShortcut},
		pointer.Filter{Target: c, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel},
	}
	if c.scrolls() {
		for _, n := range []key.Name{key.NameUpArrow, key.NameDownArrow, key.NamePageUp, key.NamePageDown, key.NameHome, key.NameEnd} {
			filters = append(filters, key.Filter{Focus: c, Name: n})
		}
	}
	if c.Fold {
		filters = append(filters, key.Filter{Focus: c, Name: key.NameLeftArrow}, key.Filter{Focus: c, Name: key.NameRightArrow},
			pointer.Filter{Target: c, Kinds: pointer.Move | pointer.Leave})
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case key.FocusEvent:
			c.pressed = c.pressed && e.Focus
		case key.Event:
			if e.State == key.Press {
				c.key(gtx, e.Name)
			}
		case pointer.Event:
			c.point(gtx, e)
		}
	}
	c.dragOn(gtx)
}

func (c *Code) key(gtx layout.Context, name key.Name) {
	row, page := c.look.height, gtx.Constraints.Max.Y-c.look.height
	switch name {
	case "C":
		if c.lo < c.hi {
			c.Copy(gtx)
		}
	case "A":
		c.lo, c.hi = 0, len(c.text)
	case key.NameLeftArrow, key.NameRightArrow:
		c.turnNear(name == key.NameLeftArrow)
	case key.NameUpArrow:
		c.list.Position.Offset -= row
	case key.NameDownArrow:
		c.list.Position.Offset += row
	case key.NamePageUp:
		c.list.Glide(gtx.Now, -page)
	case key.NamePageDown:
		c.list.Glide(gtx.Now, page)
	case key.NameHome:
		glideToEnd(gtx, &c.list, len(c.shown), row, page+row, false)
	case key.NameEnd:
		glideToEnd(gtx, &c.list, len(c.shown), row, page+row, true)
	}
}

func (c *Code) point(gtx layout.Context, e pointer.Event) {
	switch e.Kind {
	case pointer.Press:
		if e.Source != pointer.Mouse || e.Buttons != pointer.ButtonPrimary {
			return
		}
		if i := c.foldAt(gtx, e.Position); i >= 0 {
			c.turn(i)
			c.pressed = true
			gtx.Execute(key.FocusCmd{Tag: c})
			return
		}
		moved := e.Position.Sub(c.pointer)
		if e.Time-c.pressAt > 300*time.Millisecond || max(moved.X, -moved.X, moved.Y, -moved.Y) > float32(gtx.Dp(pressSlop)) {
			c.clicks = 0
		}
		c.clicks, c.pressAt, c.pointer = c.clicks%3+1, e.Time, e.Position
		if c.Numbers && e.Position.X < float32(c.look.number+gtx.Dp(SpaceL)/2) {
			c.clicks = 3
		}
		c.drag, c.pressed = true, true
		if !e.Modifiers.Contain(key.ModShift) {
			c.anchor[0], c.anchor[1] = c.around(c.at(e.Position))
		}
		gtx.Execute(key.FocusCmd{Tag: c})
	case pointer.Drag:
		c.pointer = e.Position
	case pointer.Move:
		c.lit = c.foldAt(gtx, e.Position)
	case pointer.Leave:
		c.lit = -1
	default:
		c.drag = false
	}
	if c.drag {
		c.reach()
	}
}

// reach selects from the anchor to the pointer.
func (c *Code) reach() {
	a, b := c.around(c.at(c.pointer))
	c.lo, c.hi = min(a, c.anchor[0]), max(b, c.anchor[1])
}

// dragOn scrolls while a drag is held past the edge, faster further out.
func (c *Code) dragOn(gtx layout.Context) {
	y := c.pointer.Y
	past := min(y, 0) + max(y-float32(gtx.Constraints.Max.Y), 0)
	if !c.drag || past == 0 || !c.scrolls() {
		c.scrolled = gtx.Now
		return
	}
	by := past * 10 * float32(min(gtx.Now.Sub(c.scrolled), time.Second/20).Seconds())
	if n := int(by); n != 0 {
		c.scrolled = gtx.Now
		c.list.Position.Offset += n
		c.reach()
	}
	gtx.Execute(op.InvalidateCmd{})
}

// around is what a click at a place selects: nothing, with a second click the
// word there, and with a third the line.
func (c *Code) around(at int) (int, int) {
	if c.clicks == 1 {
		return at, at
	}
	i := 0
	for i < len(c.lines)-1 && c.starts[i+1] <= at {
		i++
	}
	if c.clicks == 3 {
		last := i
		if c.Fold && c.shut[i] {
			last = c.last[i]
		}
		if last == len(c.lines)-1 {
			return c.starts[i], len(c.text)
		}
		return c.starts[i], c.starts[last+1]
	}
	s, col := c.lines[i], at-c.starts[i]
	other := func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	on, n := utf8.DecodeRuneInString(s[col:])
	if n == 0 || other(on) {
		return at, at + n
	}
	from, to := strings.LastIndexFunc(s[:col], other), strings.IndexFunc(s[col:], other)
	if from >= 0 {
		_, n = utf8.DecodeRuneInString(s[from:])
		from += n
	}
	if to < 0 {
		to = len(s) - col
	}
	return c.starts[i] + max(from, 0), at + to
}

// runeStart is n, or less to not cut a rune of s.
func runeStart(s string, n int) int {
	if n >= len(s) {
		return len(s)
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return n
}

func (c *Code) hunted() *hunt  { return &c.hunt }
func (c *Code) tag() event.Tag { return c }

func (c *Code) search(_ *Theme, what string) [][2]int { return c.hunt.look(c.text, what, true) }

// found is what an open Find finds in line i.
func (c *Code) found(th *Theme, i int) [][2]int {
	if th.l.find == nil {
		return nil
	}
	all := c.search(th, th.l.find.field.Text())
	from, _ := slices.BinarySearchFunc(all, c.starts[i], func(h [2]int, at int) int { return h[0] - at })
	to := from
	for to < len(all) && all[to][0] <= c.starts[i]+len(c.lines[i]) {
		to++
	}
	return all[from:to]
}

// span is where the bytes from and to of a line are in one of its rows, if there.
func (c *Code) span(r codeRow, from, to int) (image.Rectangle, bool) {
	a, b := max(from, r.start()), min(to, r.to)
	if a >= b {
		return image.Rectangle{}, false
	}
	return image.Rect(r.x(a).Floor(), 0, r.x(b).Ceil(), c.look.height), true
}

// line is the one that a place in the text is in.
func (c *Code) line(at int) int {
	i, ok := slices.BinarySearch(c.starts, at)
	if !ok {
		i--
	}
	return i
}

func (c *Code) box(gtx layout.Context, from, to int) (image.Rectangle, bool) {
	area, p, i := gtx.Source.Bounds(c), c.list.Position, c.line(from)
	row := c.row(i)
	if area.Empty() || row < p.First || row >= p.First+p.Count || c.shown[row] != i {
		return image.Rectangle{}, false
	}
	y := c.over(i) - p.Offset
	for _, j := range c.shown[p.First:row] {
		y += c.tall(j)
	}
	for j, r := range c.rows(i) {
		if box, ok := c.span(r, from-c.starts[i], to-c.starts[i]); ok {
			return box.Add(area.Min).Add(image.Pt(c.look.left, y+j*c.look.height)), true
		}
	}
	return image.Rectangle{}, false
}

func (c *Code) pick(gtx layout.Context, _ *Theme, from, to int) {
	c.lo, c.hi, c.anchor, c.pressed = from, to, [2]int{from, to}, true
	gtx.Execute(key.FocusCmd{Tag: c})
}

// toRow is for a place in the text, whose line is the row.
func (c *Code) toRow(at int) {
	c.reveal(c.line(at))
	if row, p := c.row(c.line(at)), c.list.Position; c.scrolls() && (row < p.First || row >= p.First+p.Count) {
		c.list.Stop()
		c.list.ScrollTo(row)
	}
}

func (c *Code) show(gtx layout.Context, r image.Rectangle) image.Point {
	if !c.scrolls() {
		return image.Point{}
	}
	by := into(gtx, r, gtx.Source.Bounds(c))
	by.X = 0
	if by.Y != 0 {
		c.list.Stop()
		c.list.Position.Offset, c.list.Position.BeforeEnd = c.list.Position.Offset+by.Y, true
	}
	return by
}
