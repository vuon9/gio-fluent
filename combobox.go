package rime

import (
	"image"
	"maps"
	"slices"
	"strings"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Combobox is a Field that picks from a list, found by typing. Unlike the text
// of an Autocomplete, what is typed is only the search: Picked is the value. A
// long list is easier to pick from here than in a Select.
//
// The options are those of Autocomplete. The first one found is always the one
// that Enter takes, and a click always opens the list.
type Combobox struct {
	Autocomplete
	Several bool     // more than one can be picked, and each shows as a chip in the field
	Closes  bool     // with Several, the list closes after each pick
	Picked  []string // the names of the picked items, or their IDs, in the order they were picked

	wanted string // the text when nothing is searched
	opened bool   // in the last frame
	toggle widget.Clickable
	chips  chips
	labels map[string]string // of the picked IDs
}

// Combobox lays out c with items, whose Headings start a group. It says whether
// c.Picked changed in this frame.
func (th *Theme) Combobox(gtx layout.Context, c *Combobox, items []MenuItem) (layout.Dimensions, bool) {
	was := slices.Clone(c.Picked)
	if !c.Several && len(c.Picked) > 1 {
		c.Picked = c.Picked[:1]
	}
	picked := among(c.Picked)
	for _, it := range items {
		if it.ID != "" && picked[it.ID] {
			c.keep(it)
		}
	}
	c.combo, c.OnClick, c.toggle.SkipTab = c, true, true
	c.Submit = true // Enter is not text
	c.value = func() string { return strings.Join(c.names(), ", ") }
	focused := gtx.Focused(&c.Editor)
	if want := c.name1(); want != c.wanted || !focused && c.Text() != want {
		c.search(want)
	}
	if !focused {
		c.chips.on = -1
	}
	c.chips.names = nil
	if c.Several {
		if !th.l.fixed {
			c.chips.keys(gtx, c)
			c.chips.taps(gtx, c)
		}
		c.chips.names = c.names()
	}
	c.tags = nil
	if len(c.chips.names) > 0 {
		c.tags = &c.chips
	}
	items, picked = slices.Clone(items), among(c.Picked) // the keys and the chips may have changed them
	for i := range items {
		items[i].Checked = picked[items[i].id()]
		items[i].Stay = !items[i].Heading // room for the tick
	}
	at, text := c.at, c.Text()
	d, _ := th.Autocomplete(gtx, &c.Autocomplete, items)
	if c.at != at || c.Text() != text {
		c.chips.on = -1
	}
	if c.opened && !c.open { // the search is over
		c.search(c.name1())
	}
	c.opened = c.open
	changed := !slices.Equal(was, c.Picked)
	if changed {
		gtx.Execute(op.InvalidateCmd{})
	}
	return d, changed
}

// name1 is what the field says when nothing is searched.
func (c *Combobox) name1() string {
	if c.Several || len(c.Picked) == 0 {
		return ""
	}
	return c.names()[0]
}

// keep remembers the name of an item for its ID, for when items does not have it.
func (c *Combobox) keep(it MenuItem) {
	if c.labels == nil {
		c.labels = map[string]string{}
	}
	c.labels[it.ID] = it.Label
}

// names is what the picked ones are called.
func (c *Combobox) names() []string {
	out := slices.Clone(c.Picked)
	for i, id := range out {
		if label, ok := c.labels[id]; ok {
			out[i] = label
		}
	}
	return out
}

func (c *Combobox) search(text string) {
	c.fill(text)
	c.wanted = c.name1()
}

// take picks it, or takes it back when it is one of several.
func (c *Combobox) take(it MenuItem) {
	name := it.id()
	if it.ID != "" {
		c.keep(it)
	}
	if !c.Several {
		c.Picked = []string{name}
		c.search(it.Label)
		c.open, c.at, c.name = false, -1, ""
		return
	}
	if i := slices.Index(c.Picked, name); i >= 0 {
		c.Picked = slices.Delete(slices.Clone(c.Picked), i, i+1)
	} else {
		c.Picked = append(slices.Clone(c.Picked), name)
	}
	c.search("")
	c.name = name // for the next one from here
	if c.Closes {
		c.open, c.at, c.name = false, -1, ""
	}
}

// chips is the picked names in the box of a Field, before what is typed.
type chips struct {
	names []string
	xs    []gesture.Click
	on    int               // the one that the keys are at, or -1
	boxes []image.Rectangle // of each, from the start of the first
	base  int               // from the top of a chip to the line its name is on, as that of the text
	texts []chipText        // of each
	drawn map[string]chipText
	look  chipLook // of those in drawn
}

// chipText is a name as it is drawn.
type chipText struct {
	layout.Dimensions
	call op.CallOp
}

// chipLook is what the text of a chip depends on, besides its name.
type chipLook struct {
	style  material.LabelStyle
	metric unit.Metric
	locale system.Locale
}

// keys lets Left go from the text to the chips, and Backspace remove one.
func (cs *chips) keys(gtx layout.Context, c *Combobox) {
	for len(c.Picked) > 0 {
		named := func(n key.Name) event.Filter { return key.Filter{Focus: &c.Editor, Name: n} }
		var fs []event.Filter
		start, end := c.Editor.Selection()
		if cs.on >= 0 {
			fs = append(fs, named(key.NameRightArrow), named(key.NameDeleteForward))
		}
		if cs.on >= 0 || start == 0 && end == 0 {
			fs = append(fs, named(key.NameLeftArrow))
		}
		if cs.on >= 0 || c.Text() == "" {
			fs = append(fs, named(key.NameDeleteBackward))
		}
		if len(fs) == 0 {
			return
		}
		ev, ok := gtx.Event(fs...)
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		last := len(c.Picked) - 1
		switch e.Name {
		case key.NameLeftArrow:
			if cs.on < 0 {
				cs.on = last + 1
			}
			cs.on = max(cs.on-1, 0)
		case key.NameRightArrow:
			if cs.on++; cs.on > last {
				cs.on = -1
			}
		default:
			if cs.on < 0 {
				cs.remove(c, last)
				continue
			}
			cs.remove(c, cs.on)
			cs.on = min(cs.on, last-1) // the next one, and none when it was the only one
		}
	}
}

func (cs *chips) taps(gtx layout.Context, c *Combobox) {
	for len(cs.xs) < len(c.Picked) {
		cs.xs = append(cs.xs, gesture.Click{})
	}
	for i := range c.Picked {
		if tapped(gtx, &cs.xs[i]) {
			cs.remove(c, i)
			return
		}
	}
}

func (cs *chips) remove(c *Combobox, i int) {
	c.Picked = slices.Delete(slices.Clone(c.Picked), i, i+1)
}

// flow puts the chips in rows with the text after the last one, which draw lays
// out. at is where the text is.
func (cs *chips) flow(gtx layout.Context, th *Theme, text layout.Widget) (d layout.Dimensions, at image.Point) {
	wide, gap := gtx.Constraints.Max.X, gtx.Dp(SpaceXS)
	room := gtx.Dp(SpaceS) + gtx.Dp(ControlHeight-2*SpaceXS) // the X is as wide as the chip is high
	if th.l.fixed {
		room = 2 * gtx.Dp(SpaceS)
	}
	cs.write(gtx, th, max(wide-room, 0))
	cs.boxes = cs.boxes[:0]
	x, row := 0, 0
	for _, t := range cs.texts {
		w := t.Size.X + room
		if x > 0 && x+w > wide {
			x, row = 0, row+1
		}
		cs.boxes = append(cs.boxes, image.Rect(x, row, x+w, row))
		x += w + gap
	}
	x += gap
	if wide-x < gtx.Dp(typeLeast) { // too little to type in
		x, row = gtx.Dp(SpaceXS), row+1
	}
	m := op.Record(gtx.Ops)
	g := gtx
	g.Constraints.Min.X, g.Constraints.Max.X = wide-x, wide-x
	td := text(g)
	call := m.Stop()
	high := max(gtx.Dp(ControlHeight)-2*gtx.Dp(SpaceXS), td.Size.Y) // so that a field with one row is as high as one with none
	for i, b := range cs.boxes {
		y := b.Min.Y * (high + gap)
		cs.boxes[i] = image.Rect(b.Min.X, y, b.Max.X, y+high)
	}
	at = image.Pt(x, row*(high+gap)+(high-td.Size.Y)/2)
	cs.base = (high-td.Size.Y)/2 + td.Size.Y - td.Baseline
	defer op.Offset(at).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: image.Pt(wide, row*(high+gap)+high)}, at
}

// write lays out the names, each at most wide. It keeps them from frame to frame:
// the cache of Gio has room for 1,000 texts, and with more than that every one
// would be laid out again in each frame.
func (cs *chips) write(gtx layout.Context, th *Theme, wide int) {
	if look := (chipLook{th.Line(List, th.Fg1, ""), gtx.Metric, gtx.Locale}); cs.drawn == nil || look != cs.look {
		cs.look, cs.drawn = look, map[string]chipText{}
	}
	text := func(ops *op.Ops, name string, wide int) chipText {
		g := gtx
		g.Ops, g.Constraints = ops, layout.Constraints{Max: image.Pt(wide, 1e6)}
		m := op.Record(ops)
		d := th.Line(List, th.Fg1, name).Layout(g)
		return chipText{d, m.Stop()}
	}
	cs.texts = cs.texts[:0]
	for _, name := range cs.names {
		t, ok := cs.drawn[name]
		if !ok {
			t = text(new(op.Ops), name, 1e6)
			cs.drawn[name] = t
		}
		if t.Size.X > wide { // cut off
			t = text(gtx.Ops, name, wide)
		}
		cs.texts = append(cs.texts, t)
	}
	if len(cs.drawn) > len(cs.names) { // some are not picked any more
		in := among(cs.names)
		maps.DeleteFunc(cs.drawn, func(name string, _ chipText) bool { return !in[name] })
	}
}

// draw draws the chips where flow put them, over the box and not in it, where
// the cursor is the one for text.
func (cs *chips) draw(gtx layout.Context, th *Theme, r unit.Dp) {
	defer th.tight()()
	for i, b := range cs.boxes {
		size := b.Size()
		round := max(min(r, gtx.Metric.PxToDp(size.Y/2)+SpaceXS)-SpaceXS, 0)
		off := op.Offset(b.Min).Push(gtx.Ops)
		Fill(gtx, size, round, th.Picked)
		t := cs.texts[i]
		line := op.Offset(image.Pt(gtx.Dp(SpaceS), cs.base-t.Size.Y+t.Baseline)).Push(gtx.Ops)
		t.call.Add(gtx.Ops)
		line.Pop()
		if i == cs.on {
			paint.FillShape(gtx.Ops, th.BrandFg, ring(gtx, size, round, focusLine))
		}
		if th.l.fixed { // with no X
			off.Pop()
			continue
		}
		x := op.Offset(image.Pt(size.X-size.Y, 0)).Push(gtx.Ops)
		g := gtx
		g.Constraints = layout.Exact(image.Pt(size.Y, size.Y))
		th.tap(g, &cs.xs[i], "Remove "+cs.names[i], false, func(gtx layout.Context) layout.Dimensions {
			fg := th.Fg3
			if cs.xs[i].Hovered() {
				fg = th.Fg1
				Fill(gtx, gtx.Constraints.Max, round, th.Hover)
			}
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "dismiss", icon10, fg) })
		})
		x.Pop()
		off.Pop()
	}
}

// over says whether the pointer is on a button in the box, where a press does
// not open the list.
func (c *Combobox) over() bool {
	return c.toggle.Hovered() || c.x.Hovered() || slices.ContainsFunc(c.chips.xs, func(x gesture.Click) bool { return x.Hovered() })
}
