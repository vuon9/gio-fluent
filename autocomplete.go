package rime

import (
	"image"
	"slices"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Autocomplete is a Field that suggests what to type. The text is free: a
// suggestion only fills it in. Up and Down go through the suggestions, Enter
// takes one, and Esc closes them.
type Autocomplete struct {
	Field
	Status  string // a quiet line over the suggestions: "3 cities"
	Loading bool   // more may come: a spinner before Status, which is "Loading" when it is empty
	Nothing string // what it says when nothing was found. When it is empty, it closes then
	Limit   int    // how many it shows at the most, or 0 for all
	First   bool   // the first is picked as soon as something is typed, so that Enter takes it
	OnClick bool   // a click in the field opens it too, before anything is typed
	Clear   bool   // a button at the end of the field empties it

	// Fuzzy finds a name by some of its letters in order too, such as Hanoi for
	// "hni", and shows what fits best first. Else every word has to be there as it
	// is typed, and the items keep their order.
	Fuzzy bool

	// Found is for suggestions that you find yourself, such as on a server. The
	// items are then shown as they are, and they can come at any time.
	Found bool

	finder
	open    bool
	had     bool // the keys, in the last frame
	pressed bool // there was a press in the last frame
	drawn   bool
	said    string // the text that was looked at last
	name    string // of the picked one, to find it again among others
	x       widget.Clickable
	since   time.Time
	box     image.Rectangle // the field's box and the list, in the window
	listed  image.Rectangle
	combo   *Combobox // when it is the search of one
}

// Autocomplete lays out a with suggestions from items, whose Headings start a
// group. It returns the one taken in this frame, or -1.
func (th *Theme) Autocomplete(gtx layout.Context, a *Autocomplete, items []MenuItem) (layout.Dimensions, int) {
	if th.l.fixed {
		a.open, a.picks, a.end, a.under = false, false, nil, nil
		return th.Field(gtx, &a.Field), -1
	}
	a.rows = grown(a.rows, len(items))
	if !a.drawn {
		a.drawn, a.said, a.at = true, a.Text(), -1
	}
	var found, can []int
	looked := false
	if gtx.Focused(&a.Editor) {
		found, can = a.find(items)
		looked = true
	}
	was := a.Text()
	taken := a.keys(gtx, th, can) // before the editor, which moves the caret with them
	for {
		if _, ok := a.Editor.Update(gtx); !ok {
			break
		}
	}
	c, focused := a.combo, gtx.Focused(&a.Editor)
	if a.Clear && a.x.Clicked(gtx) {
		if c != nil {
			c.Picked = nil
		}
		a.fill("")
		a.open = false
		gtx.Execute(key.FocusCmd{Tag: &a.Editor})
	}
	if text := a.Text(); text != a.said {
		a.said, a.at, a.name = text, -1, ""
		a.list.Position = layout.Position{}
		if c != nil && !c.Several && text == "" {
			c.Picked, c.wanted = nil, ""
		}
		if a.First || c != nil && text != "" {
			a.at = 0
		}
		if focused {
			a.show(gtx, th)
		}
	}
	if c != nil && !c.Several && focused && !a.had {
		a.Editor.SetCaret(a.Editor.Len(), 0) // typing takes the place of the picked one
	}
	toggle := c != nil && c.toggle.Clicked(gtx)
	switch in := th.l.ptr.In(a.box); {
	case c != nil && c.over():
	case a.OnClick && focused && !a.had && (a.pressed || th.l.press): // by a click in it
		a.show(gtx, th)
	case th.l.press && focused && in && a.OnClick:
		a.show(gtx, th)
	case th.l.press && !in && !th.l.ptr.In(a.listed):
		a.open = false
	}
	if toggle {
		if a.open {
			a.open = false
		} else {
			a.show(gtx, th)
			gtx.Execute(key.FocusCmd{Tag: &a.Editor})
			focused = true
		}
	}
	a.had, a.pressed = focused, th.l.press
	if !focused || !gtx.Enabled() {
		a.open = false
	}
	if a.open && (!looked || a.Text() != was) {
		found, can = a.find(items)
	}
	if a.name != "" && (a.at < 0 || a.at >= len(can) || items[can[a.at]].Label != a.name) { // others came
		a.at = slices.IndexFunc(can, func(i int) bool { return items[i].Label == a.name })
	}
	seen := a.open && (len(found) > 0 || a.Status != "" || a.Loading || a.Nothing != "")
	for _, i := range can {
		if a.rows[i].Clicked(gtx) {
			taken = i
		}
	}
	if taken >= 0 && c != nil {
		c.take(items[taken].Label)
		seen = seen && a.open
	} else if taken >= 0 {
		a.fill(items[taken].Label)
		a.open, a.at, a.name, seen = false, -1, "", false
	}
	a.picks = seen && a.at >= 0 && a.at < len(can) || c != nil && a.query() != ""
	a.end = nil
	if c != nil {
		a.end = func(gtx layout.Context, box image.Point, r unit.Dp) {
			th.fieldButton(gtx, &c.toggle, box, r, "chevron_down", "Show the list", a.open)
		}
	}
	if a.Clear && (a.Text() != "" || c != nil && len(c.Picked) > 0) {
		a.end = func(gtx layout.Context, box image.Point, r unit.Dp) {
			th.fieldButton(gtx, &a.x, box, r, "dismiss", "Clear", false)
		}
	}
	a.under = func(gtx layout.Context, box, org image.Point) {
		if gtx.Focused(&a.Editor) {
			a.box = image.Rectangle{Max: box}.Add(org)
		}
		if !seen {
			a.listed = image.Rectangle{}
			return
		}
		th.l.list = true
		th.suggestions(gtx, a, box, items, found, can)
	}
	d := th.Field(gtx, &a.Field)
	if a.at >= 0 && a.at < len(can) { // the pointer may have picked another
		a.name = items[can[a.at]].Label
	}
	return d, taken
}

// query is what to find.
func (a *Autocomplete) query() string {
	if c := a.combo; c != nil && a.Text() == c.wanted {
		return ""
	}
	return a.Text()
}

// fill sets the text, which is not a search.
func (a *Autocomplete) fill(text string) {
	a.Editor.SetText(text)
	n := a.Editor.Len()
	a.Editor.SetCaret(n, n)
	a.said = text
}

// show opens the suggestions.
func (a *Autocomplete) show(gtx layout.Context, th *Theme) {
	if !a.open {
		a.open, a.since, a.ptr = true, gtx.Now, th.Pointer() // which picks once it moves
		if a.combo != nil && a.query() == "" {
			a.at, a.name = -1, a.combo.name1()
		}
	}
}

// find is the items to show: those that fit what is typed, and the headings over
// them. can is those of them that can be picked.
func (a *Autocomplete) find(items []MenuItem) (out, can []int) {
	type group struct {
		heading, best int
		items, fits   []int
	}
	groups := []group{{heading: -1}}
	for i, it := range items {
		if it.Heading {
			groups = append(groups, group{heading: i})
			continue
		}
		fit := 1
		if !a.Found {
			fit = it.fits(a.query(), a.Fuzzy)
		}
		if fit > 0 {
			g := &groups[len(groups)-1]
			at := len(g.items)
			for a.Fuzzy && at > 0 && g.fits[at-1] < fit { // the best one first
				at--
			}
			g.items, g.fits, g.best = slices.Insert(g.items, at, i), slices.Insert(g.fits, at, fit), max(g.best, fit)
		}
	}
	if a.Fuzzy {
		slices.SortStableFunc(groups, func(a, b group) int { return b.best - a.best })
	}
	n := 0
	for _, g := range groups {
		for k, i := range g.items {
			if n++; a.Limit > 0 && n > a.Limit {
				return out, can
			}
			if k == 0 && g.heading >= 0 {
				out = append(out, g.heading)
			}
			out = append(out, i)
			if !items[i].Off {
				can = append(can, i)
			}
		}
	}
	return out, can
}

// keys takes the keys that go through the suggestions. It returns the one
// taken, or -1.
func (a *Autocomplete) keys(gtx layout.Context, th *Theme, can []int) int {
	for {
		named := func(n key.Name) event.Filter { return key.Filter{Focus: &a.Editor, Name: n} }
		fs := []event.Filter{named(key.NameUpArrow), named(key.NameDownArrow)}
		if a.open {
			fs = append(fs, named(key.NameEscape))
			if a.at >= 0 && a.at < len(can) {
				fs = append(fs, named(key.NameReturn), named(key.NameEnter))
			}
		}
		ev, ok := gtx.Event(fs...)
		if !ok {
			return -1
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		switch e.Name {
		case key.NameEscape:
			a.open = false
		case key.NameReturn, key.NameEnter:
			return can[a.at]
		case key.NameDownArrow, key.NameUpArrow:
			was := a.open
			a.show(gtx, th)
			if !was && a.name != "" { // it opens at the picked one
				continue
			}
			// Past either end is the text itself, and then the other end.
			if a.at++; e.Name == key.NameUpArrow {
				a.at -= 2
			}
			if a.at < -1 {
				a.at = len(can) - 1
			} else if a.at >= len(can) {
				a.at = -1
			}
			a.name = ""
		}
	}
}

// suggestions draws the list under a's box, or over it when there is more room.
// It is never on the box, where the person types: it scrolls when it is longer.
func (th *Theme) suggestions(gtx layout.Context, a *Autocomplete, box image.Point, items []MenuItem, found, can []int) {
	macro := op.Record(gtx.Ops)
	items = bared(items)
	gap, high := gtx.Dp(SpaceXS), gtx.Dp(suggestHigh)
	over, under := a.box.Min.Y-gap-gtx.Dp(edge), th.l.win.Y-a.box.Max.Y-gap-gtx.Dp(edge)
	up := under < min(high, gtx.Dp(suggestLeast)) && over > under
	if up {
		under = over
	}
	g := gtx
	g.Constraints = layout.Constraints{Min: image.Pt(box.X, 0), Max: image.Pt(box.X, max(min(high, under), 0))}
	rec := op.Record(gtx.Ops)
	size := Appear(g, a.since, func(gtx layout.Context) layout.Dimensions {
		return th.popup(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			status, says := a.Status, len(found) == 0
			if status == "" && a.Loading {
				status = "Loading"
			}
			if status == "" && says {
				status = a.Nothing
			}
			var kids []layout.FlexChild
			if status != "" {
				kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.suggestStatus(gtx, status, a.Loading) }))
			}
			if !says {
				kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.Y = 0
					return th.found(gtx, &a.finder, items, found, can)
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		})
	}).Size
	card := rec.Stop()
	y := box.Y + gap
	if up {
		y = -size.Y - gap
	}
	a.listed = image.Rectangle{Max: size}.Add(a.box.Min).Add(image.Pt(0, y))
	off := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &a.listed) // takes the clicks beside the rows
	area.Pop()
	card.Add(gtx.Ops)
	off.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}

func (th *Theme) suggestStatus(gtx layout.Context, says string, busy bool) layout.Dimensions {
	gtx.Constraints.Min.Y = 0
	return layout.Inset{Top: SpaceSNudge, Bottom: SpaceSNudge, Left: SpaceMNudge, Right: SpaceMNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !busy {
					return layout.Dimensions{}
				}
				return layout.Inset{Right: SpaceS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.Spinner(gtx, icon14) })
			}),
			layout.Rigid(th.Line(Caption, th.Fg3, says).Layout))
	})
}
