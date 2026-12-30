package rime

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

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
// that can be selected, also in capitals and with accents. Enter goes to the next one
// and Shift-Enter to the one before, and so do Cmd-G and Shift-Cmd-G. What it goes to
// scrolls into view.
//
// Esc closes it, and the one it was at is then selected: to copy it, or to select on
// from there with Shift and the arrow keys.
//
// A Scroll has only the rows that are in view, so in those that are not nothing is
// found.
type Find struct {
	Open bool // the app can open it too, such as from a menu

	field         Field
	next, prev, x widget.Clickable
	was           bool // it was open in the last frame
	since         time.Time
	back          event.Tag // what had the keys before
	at            mark
	n, of         int  // which one it is at, from 1, of how many
	moved         bool // it went to another one, which may not be in view
}

// mark is a place that was found, in runes.
type mark struct {
	s        *Selectable
	from, to int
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
		f.was, f.since, f.back, f.at = true, gtx.Now, th.had(gtx), mark{}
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
	all := f.all(gtx, th)
	f.n, f.of = 0, len(all)
	if f.of == 0 {
		f.at = mark{}
		return
	}
	i := slices.IndexFunc(all, func(m mark) bool { return m.s == f.at.s && m.from == f.at.from })
	if i < 0 { // the text or what is typed is another
		i, f.moved = 0, true
	}
	f.at, f.n = all[i], i+1
	f.show(gtx, th)
}

func (f *Find) all(gtx layout.Context, th *Theme) (all []mark) {
	texts := slices.DeleteFunc(slices.Clone(th.l.reads), func(s *Selectable) bool { return len(s.found) == 0 })
	slices.SortStableFunc(texts, func(a, b *Selectable) int {
		in := 0 // how much of what they scroll in is the same
		for in < min(len(a.within), len(b.within)) && a.within[in] == b.within[in] {
			in++
		}
		p, q := a.place(gtx, in), b.place(gtx, in)
		return cmp.Or(p.Y-q.Y, p.X-q.X)
	})
	for _, s := range texts {
		for _, r := range s.found {
			all = append(all, mark{s, r[0], r[1]})
		}
	}
	return all
}

// place is where s is in the window, or else what it scrolls in, past the first few of
// those. So the order of two texts stays when one of them scrolls.
func (s *Selectable) place(gtx layout.Context, past int) image.Point {
	if past < len(s.within) {
		if b := gtx.Source.Bounds(s.within[past]); !b.Empty() {
			return b.Min
		}
	}
	return gtx.Source.Bounds(&s.in).Min
}

// goTo goes on by so many, and around.
func (f *Find) goTo(gtx layout.Context, th *Theme, by int) {
	all := f.all(gtx, th)
	i := ((f.n-1+by)%len(all) + len(all)) % len(all)
	f.at, f.n, f.moved = all[i], i+1, true
	f.show(gtx, th)
}

// show scrolls the one it is at into view.
func (f *Find) show(gtx layout.Context, th *Theme) {
	if !f.moved {
		return
	}
	gtx.Execute(op.InvalidateCmd{})
	area := gtx.Source.Bounds(&f.at.s.in)
	if area.Empty() { // it is new, and in the next frame its place is known
		return
	}
	f.moved = false
	rs := f.at.s.Regions(f.at.from, f.at.to, nil)
	r := rs[0].Bounds.Add(area.Min)
	for _, in := range slices.Backward(f.at.s.within) {
		r = r.Sub(in.show(gtx, r))
	}
}

func (f *Find) close(gtx layout.Context, th *Theme) {
	f.Open, f.was = false, false
	th.l.find, th.l.finds = nil, false
	if s := f.at.s; s != nil {
		s.SetCaret(f.at.to, f.at.from)
		s.take = true
	} else {
		th.giveBack(gtx, f.back)
	}
	gtx.Execute(op.InvalidateCmd{})
}

func (f *Find) bar(gtx layout.Context, th *Theme) {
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

// marks finds what an open Find looks for in s, and draws a light behind it.
func (th *Theme) marks(gtx layout.Context, s *Selectable, text string) {
	f := th.l.find
	if f == nil {
		s.found, s.all, s.of = nil, nil, [2]string{}
		return
	}
	th.l.reads, s.within = append(th.l.reads, s), slices.Clone(th.l.within)
	if of := [2]string{text, f.field.Text()}; of != s.of {
		s.of, s.all = of, occurs(text, of[1])
	}
	s.found = s.found[:0]
	for _, r := range s.all {
		lit := s.Regions(r[0], r[1], nil)
		if len(lit) > 0 { // else it is cut off, as there is no room
			s.found = append(s.found, r)
		}
		for _, l := range lit {
			box := l.Bounds.Inset(-gtx.Dp(1))
			c := alpha(th.Lit, litOthers)
			if f.at.s == s && f.at.from == r[0] {
				c = th.Lit
			}
			off := op.Offset(box.Min).Push(gtx.Ops)
			Fill(gtx, box.Size(), roundBar, c)
			if c == th.Lit {
				paint.FillShape(gtx.Ops, th.BrandFg, ring(gtx, box.Size(), roundBar, 1))
			}
			off.Pop()
		}
	}
}

// occurs is where what is in text, from and to in runes. Capitals and accents do not
// count.
func occurs(text, what string) (out [][2]int) {
	want := []rune(bareText(what))
	if strings.TrimSpace(what) == "" {
		return nil
	}
	var bare []rune
	var of []int // the rune in text that each is from
	n := 0
	for _, r := range text {
		for _, b := range bareText(string(r)) {
			bare, of = append(bare, b), append(of, n)
		}
		n++
	}
	of = append(of, n)
	for i := 0; i+len(want) <= len(bare); i++ {
		if slices.Equal(bare[i:i+len(want)], want) {
			out = append(out, [2]int{of[i], of[i+len(want)-1] + 1})
			i += len(want) - 1
		}
	}
	return out
}

// shower is what scrolls, and can bring r, a place in the window, into view. It says
// how far that moved what is in it.
type shower interface {
	show(gtx layout.Context, r image.Rectangle) image.Point
}

// scrollsIn says that what is laid out scrolls in s, until the func it returns is
// called.
func (th *Theme) scrollsIn(s shower) func() {
	was := th.l.within
	th.l.within = append(was[:len(was):len(was)], s)
	return func() { th.l.within = was }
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
