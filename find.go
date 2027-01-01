package rime

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
)

// Find finds text in the window. Cmd-F, or Ctrl-F on Windows and Linux, opens a small
// bar at the top right. What is typed there lights up in every text of the window
// that can be selected, and in a Code, also in capitals and with accents. Enter goes to
// the next one
// and Shift-Enter to the one before, and so do Cmd-G and Shift-Cmd-G. What it goes to
// scrolls into view.
//
// Esc closes it, and the one it was at is then selected: to copy it, or to select on
// from there with Shift and the arrow keys.
//
// A Scroll lays out only the rows that are in view. For the others, set its Texts.
type Find struct {
	Open bool // the app can open it too, such as from a menu

	field         Field
	next, prev, x widget.Clickable
	was           bool // it was open in the last frame
	since         time.Time
	back          event.Tag // what had the keys before
	list          []finds   // what has some, from the top down
	at            Findable
	from, to      int  // the one it is at, in at
	n, of         int  // which one that is, from 1, of how many
	moved         bool // it went to another one, which may not be in view
	tries         int  // for how many frames
}

// Findable is what a Find finds in: a Selectable, or a Code.
type Findable interface {
	hunted() *hunt
	tag() event.Tag                                                       // of its area
	search(th *Theme, what string) [][2]int                               // where it is, from and to
	box(gtx layout.Context, from, to int) (r image.Rectangle, there bool) // where that is in the window
	pick(gtx layout.Context, th *Theme, from, to int)                     // selects it, and takes the keys
}

// finds is a Findable, and where in it what is looked for is.
type finds struct {
	in   Findable
	hits [][2]int
}

// hunt is what a Findable keeps for a Find.
type hunt struct {
	of     [2]string // the text, and what was looked for in it last
	all    [][2]int
	within []step // what it scrolls in, from the outside in, for its place among others
	path   []step // the same, with what is in its row too, once it is laid out
	idx    int    // its place in the Texts of its row, or -1
	frame  int    // the last one it was in, and the last it was laid out in
	laid   int
}

func (h *hunt) hunted() *hunt { return h }

// step is something that scrolls, and the row of it that something is in.
type step struct {
	in  shower
	row int
}

// finds adds it to what an open Find looks in, once a frame.
func (th *Theme) finds(it Findable, within []step, idx int) {
	if h := it.hunted(); h.frame != th.l.frame {
		h.frame, h.within, h.idx = th.l.frame, slices.Clone(within), idx
		th.l.reads = append(th.l.reads, it)
	}
}

// lays is finds for one that is laid out now.
func (th *Theme) lays(it Findable) {
	th.finds(it, th.l.within, -1)
	h := it.hunted()
	h.laid, h.path = th.l.frame, slices.Clone(th.l.within)
}

// look is where what is in text. It looks again only when one of them is another.
func (h *hunt) look(text, what string, bytes bool) [][2]int {
	if of := [2]string{text, what}; of != h.of {
		h.of, h.all = of, occurs(text, what, bytes)
	}
	return h.all
}

// Find lays out f. It goes after what is in the window, and before its dialogs.
func (th *Theme) Find(gtx layout.Context, f *Find) {
	f.opens(gtx, th)
	if !f.Open {
		f.was = false
		return
	}
	th.l.find, th.l.finds = f, true
	by, shut := f.keys(gtx)
	f.find(gtx, th)
	if by != 0 && f.of > 0 {
		f.goTo(gtx, th, by)
	}
	if shut {
		f.close(gtx, th)
		return
	}
	if gtx.Focused(&f.field.Editor) {
		th.l.list = true // it takes Esc
	}
	f.bar(gtx, th)
}

// opens takes the shortcut, and gives the bar the keys.
func (f *Find) opens(gtx layout.Context, th *Theme) {
	for th.l.top == nil { // not behind a dialog
		ev, ok := gtx.Event(key.Filter{Name: "F", Required: key.ModShortcut})
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			f.Open = true
			f.field.Editor.SetCaret(f.field.Editor.Len(), 0) // to type over
			if f.was {
				gtx.Execute(key.FocusCmd{Tag: &f.field.Editor})
			}
		}
	}
	if f.Open && !f.was {
		f.was, f.since, f.back, f.at = true, gtx.Now, th.had(gtx), nil
		gtx.Execute(key.FocusCmd{Tag: &f.field.Editor})
		gtx.Execute(op.InvalidateCmd{}) // the texts were laid out before it was open
	}
}

// keys is by how many to go on, and whether to close it.
func (f *Find) keys(gtx layout.Context) (by int, shut bool) {
	tag := &f.field.Editor
	filters := []event.Filter{key.Filter{Focus: tag, Name: key.NameReturn, Optional: key.ModShift}, key.Filter{Focus: tag, Name: key.NameEnter, Optional: key.ModShift},
		key.Filter{Name: "G", Required: key.ModShortcut, Optional: key.ModShift}}
	if keysIn(gtx, f) {
		filters = append(filters, key.Filter{Name: key.NameEscape})
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		switch {
		case !ok || e.State != key.Press:
		case e.Name == key.NameEscape:
			shut = true
		case e.Modifiers.Contain(key.ModShift):
			by--
		default:
			by++
		}
	}
	if f.next.Clicked(gtx) {
		by++
	}
	if f.prev.Clicked(gtx) {
		by--
	}
	return by, shut || f.x.Clicked(gtx)
}

// find is what there is in the texts of this frame, from the top down.
func (f *Find) find(gtx layout.Context, th *Theme) {
	f.list, f.n, f.of = f.list[:0], 0, 0
	for _, it := range th.l.reads {
		if hits := it.search(th, f.field.Text()); len(hits) > 0 {
			f.list = append(f.list, finds{it, hits})
		}
	}
	slices.SortStableFunc(f.list, func(a, b finds) int { return order(gtx, a.in, b.in) })
	for _, l := range f.list {
		if l.in == f.at {
			if i, ok := slices.BinarySearchFunc(l.hits, f.from, func(h [2]int, from int) int { return h[0] - from }); ok {
				f.n, f.to = f.of+i+1, l.hits[i][1]
			}
		}
		f.of += len(l.hits)
	}
	switch {
	case f.of == 0:
		f.at = nil
	case f.n == 0: // the text or what is typed is another
		f.goTo(gtx, th, 0)
	default:
		f.show(gtx, th)
	}
}

// order is which of two comes first: by the row of a list that both are in, and else by
// where they are in the window. So it stays when something scrolls.
func order(gtx layout.Context, a, b Findable) int {
	p, q := a.hunted(), b.hunted()
	for i := 0; ; i++ {
		inA, inB := i < len(p.within), i < len(q.within)
		if inA && inB && p.within[i].in == q.within[i].in {
			if by := p.within[i].row - q.within[i].row; by != 0 {
				return by
			}
			continue
		}
		if !inA && !inB && p.idx >= 0 && q.idx >= 0 {
			return p.idx - q.idx
		}
		x, y := place(gtx, a, i), place(gtx, b, i)
		return cmp.Or(x.Y-y.Y, x.X-y.X)
	}
}

// place is where it is in the window, or else what it scrolls in, past the first few of
// those.
func place(gtx layout.Context, it Findable, past int) image.Point {
	if in := it.hunted().within; past < len(in) {
		if b := gtx.Source.Bounds(in[past].in); !b.Empty() {
			return b.Min
		}
	}
	return gtx.Source.Bounds(it.tag()).Min
}

// goTo goes on by so many, and around.
func (f *Find) goTo(gtx layout.Context, th *Theme, by int) {
	i := ((max(f.n-1, 0)+by)%f.of + f.of) % f.of
	f.n, f.moved, f.tries = i+1, true, 0
	for _, l := range f.list {
		if i < len(l.hits) {
			f.at, f.from, f.to = l.in, l.hits[i][0], l.hits[i][1]
			break
		}
		i -= len(l.hits)
	}
	f.show(gtx, th)
}

// showTries is for how many frames it waits for one to be laid out, whose row it went to.
const showTries = 10

// show scrolls the one it is at into view.
func (f *Find) show(gtx layout.Context, th *Theme) {
	if !f.moved {
		return
	}
	gtx.Execute(op.InvalidateCmd{})
	h := f.at.hunted()
	own, scrolls := f.at.(shower)
	r, there := f.at.box(gtx, f.from, f.to)
	if !there || h.laid != th.l.frame {
		for _, s := range h.within {
			s.in.toRow(s.row)
		}
		if scrolls {
			own.toRow(f.from)
		}
		f.tries++
		f.moved = f.tries < showTries
		return
	}
	f.moved = false
	if scrolls {
		r = r.Sub(own.show(gtx, r))
	}
	for _, s := range slices.Backward(h.path) {
		r = r.Sub(s.in.show(gtx, r))
	}
}

func (f *Find) close(gtx layout.Context, th *Theme) {
	f.Open, f.was = false, false
	th.l.find, th.l.finds = nil, false
	if f.at != nil && f.at.hunted().laid == th.l.frame {
		f.at.pick(gtx, th, f.from, f.to)
	} else {
		th.giveBack(gtx, f.back)
	}
	gtx.Execute(op.InvalidateCmd{})
}

func (f *Find) bar(gtx layout.Context, th *Theme) {
	defer th.inCard()()
	f.field.Icon, f.field.Hint, f.field.Small, f.field.Note = "search", "Find in this window", true, ""
	switch {
	case f.of > 0:
		f.field.Note = fmt.Sprintf("%d of %d", f.n, f.of)
	case strings.TrimSpace(f.field.Text()) != "":
		f.field.Note = "Not found"
	}
	win := gtx.Constraints.Max
	gtx.Constraints = layout.Constraints{Max: image.Pt(min(gtx.Dp(findWide), win.X-gtx.Dp(2*toastsSide())), win.Y)}
	m := op.Record(gtx.Ops)
	size := Appear(gtx, f.since, func(gtx layout.Context) layout.Dimensions {
		m := op.Record(gtx.Ops)
		d := layout.UniformInset(SpaceSNudge).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			button := func(c *widget.Clickable, icon, title string) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if f.of == 0 && c != &f.x {
						gtx = gtx.Disabled()
					}
					return th.SmallIconButton(gtx, c, icon, title, true)
				})
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &f.field) }),
				layout.Rigid(layout.Spacer{Width: SpaceXS}.Layout),
				button(&f.prev, "chevron_up", "The one before"), button(&f.next, "chevron_down", "The next one"), button(&f.x, "dismiss", "Close"))
		})
		call := m.Stop()
		th.Frost(gtx, d.Size, RadiusL) // before the area, which would cut its shadow
		defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, f)
		call.Add(gtx.Ops)
		return d
	}).Size
	card := m.Stop()
	th.l.findHigh = size.Y + gtx.Dp(SpaceS)
	defer op.Offset(image.Pt(win.X-size.X-gtx.Dp(toastsSide()), gtx.Dp(toastsTop()))).Push(gtx.Ops).Pop()
	card.Add(gtx.Ops)
}

// litOthers is how strong the light is behind those that it is not at.
const litOthers = 0x70

// marks draws a light behind what an open Find finds in s, once its text is laid out.
func (th *Theme) marks(gtx layout.Context, s *Selectable, text string) {
	f := th.l.find
	if s.text = text; f == nil {
		s.hunt, s.found = hunt{}, nil
		return
	}
	th.lays(s)
	s.found = s.found[:0]
	for _, r := range s.look(text, f.field.Text(), false) {
		lit := s.Regions(r[0], r[1], nil)
		if len(lit) > 0 { // else it is cut off, as there is no room
			s.found = append(s.found, r)
		}
		for _, l := range lit {
			th.light(gtx, l.Bounds, f.at == Findable(s) && f.from == r[0])
		}
	}
}

// light is behind something that was found, which can be the one that a Find is at.
func (th *Theme) light(gtx layout.Context, box image.Rectangle, at bool) {
	box = box.Inset(-gtx.Dp(1))
	defer op.Offset(box.Min).Push(gtx.Ops).Pop()
	if !at {
		Fill(gtx, box.Size(), roundBar, alpha(th.Lit, litOthers))
		return
	}
	Fill(gtx, box.Size(), roundBar, th.Lit)
	paint.FillShape(gtx.Ops, th.BrandFg, ring(gtx, box.Size(), roundBar, 1))
}

// occurs is where what is in text, from and to in runes, or in bytes. Capitals and
// accents do not count.
func occurs(text, what string, bytes bool) (out [][2]int) {
	want := []rune(bareText(what))
	if strings.TrimSpace(what) == "" || len(want) == 0 {
		return nil
	}
	bare, at := make([]rune, 0, len(text)), make([]int, 0, len(text)) // and the rune in text that each is from
	size := func(rune) int { return 1 }
	if bytes {
		size = utf8.RuneLen
	}
	n := 0
	for i, r := range text {
		if r < utf8.RuneSelf {
			bare, at = append(bare, unicode.ToLower(r)), append(at, n)
		} else {
			for _, b := range bareText(string(r)) {
				bare, at = append(bare, b), append(at, n)
			}
		}
		if n += size(r); bytes && r == utf8.RuneError {
			_, long := utf8.DecodeRuneInString(text[i:])
			n = i + long
		}
	}
	end := func(i int) int { // after the rune that bare[i] is from
		if !bytes {
			return at[i] + 1
		}
		_, long := utf8.DecodeRuneInString(text[at[i]:])
		return at[i] + long
	}
	for i := 0; i+len(want) <= len(bare); i++ {
		if bare[i] == want[0] && slices.Equal(bare[i:i+len(want)], want) {
			out = append(out, [2]int{at[i], end(i + len(want) - 1)})
			i += len(want) - 1
		}
	}
	return out
}

// shower is what scrolls, and can bring r, a place in the window, into view. It says
// how far that moved what is in it.
type shower interface {
	show(gtx layout.Context, r image.Rectangle) image.Point
	toRow(i int) // scrolls a row there that is not laid out
}

// scrollsIn says that what is laid out scrolls in s, until the func it returns is
// called. The other one sets the row.
func (th *Theme) scrollsIn(s shower) (row func(i int), done func()) {
	was := th.l.within
	in := append(was[:len(was):len(was)], step{in: s})
	th.l.within = in
	return func(i int) { in[len(in)-1].row = i }, func() { th.l.within = was }
}

// into is how far to scroll to have r in view, with some room around it.
func into(gtx layout.Context, r, view image.Rectangle) image.Point {
	if view.Empty() {
		return image.Point{}
	}
	by := func(from, to, lo, hi int) int {
		room := min(gtx.Dp(findRoom), max(hi-lo-(to-from), 0)/2)
		before, past := from-room-lo, to+room-hi
		switch {
		case before < 0:
			return before
		case past > 0:
			return min(past, before)
		}
		return 0
	}
	return image.Pt(by(r.Min.X, r.Max.X, view.Min.X, view.Max.X), by(r.Min.Y, r.Max.Y, view.Min.Y, view.Max.Y))
}
