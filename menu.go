package rime

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/font"
	"gioui.org/io/key"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
)

// MenuItem is one row of a menu.
type MenuItem struct {
	Icon, Label, Hint string
	Checked, Danger   bool
	Off               bool       // it cannot be picked now: dim, and the keys go past it
	Stay              bool       // a pick leaves the menu open, for one of a few with a tick
	Heading           bool       // a group's caption, not an item
	Line              bool       // a line over it: it starts a group
	Sub               []MenuItem // a sub menu: a click opens it beside the menu
	End               string     // an icon at the row's right end, such as copy for a read-only value
	Key               string     // the item's shortcut, at the row's right end ("Cmd-N")
	Seg               []string   // a row of choices instead, the one at SegOn picked; a click returns the item, with the choice in Menu.SubPicked
	SegOn             int
	Foot              bool // kept under the scrolling rows, after a separator (the last items only)

	bare bool // no item of its menu has an icon: no room for one
}

// Menu is a popup list over everything else, opened by its button. A click
// outside closes it. Up, Down, Home and End go through its items, and so does
// typing the start of a name. Enter or Space picks.
type Menu struct {
	Open   bool
	Right  bool   // the popup lines up with the button's right edge, for buttons at the right
	Title  string // shown under the button while the pointer is on it, closed
	Strong bool   // the label is a title: body size, semibold, full color
	Bare   bool   // no chevron
	Field  bool   // the button is a form's field: filled, with arrows up and down
	After  string // a quieter word after the label
	button widget.Clickable
	scrim  widget.Clickable
	items  []widget.Clickable
	list   widget.List
	// SubPicked is the sub menu item picked, when the item a menu returns
	// has a sub menu.
	SubPicked int
	sub       int // the item whose sub menu is open, plus one; 0 for none
	subItems  []widget.Clickable
	segs      []widget.Clickable // the choices of the item with a Seg
	search    widget.Editor      // a long menu's filter, at its top
	at        image.Point        // the pointer on the button, in its coordinates
	org       image.Point        // the button's place in the window when it opened
	placed    bool               // org is known
	ctx       bool               // a context menu: it opens at the pointer
	since     time.Time          // when it opened
	back      event.Tag          // what had the keys before
	typed     string             // the letters typed to go to an item
	typedAt   time.Time
	hl, shl   int // the item and sub item picked with the keys, -1 for none
}

const (
	menuPad  = 10 // beside a row's content
	menuEdge = 6  // around the rows
)

// searchFrom is how many items make a menu long enough for a search box.
const searchFrom = 12

// shown is the items i < body the search lets through, with the headings
// of the groups that keep one.
func (m *Menu) shown(items []MenuItem, body int) []int {
	q := strings.ToLower(strings.TrimSpace(m.search.Text()))
	var out []int
	head, group := -1, false // group: the heading matched, so all its items do
	for i := range body {
		it := items[i]
		switch {
		case it.Heading:
			head, group = i, q != "" && strings.Contains(strings.ToLower(it.Label), q)
		case q == "" || group || strings.Contains(strings.ToLower(it.Label+" "+it.Hint), q):
			if head >= 0 {
				out, head = append(out, head), -1
			}
			out = append(out, i)
		}
	}
	return out
}

// Menu draws a menu button (icon, label, a chevron) and, when open, its
// items above it (up) or below it. It returns the item picked, or -1. In a
// disabled gtx the button is dim.
func (th *Theme) Menu(gtx layout.Context, m *Menu, icon, label string, items []MenuItem, up bool) (layout.Dimensions, int) {
	defer th.dim(gtx)()
	picked := m.update(gtx, th, items)
	name := ""
	if label == "" {
		name = m.Title
	}
	d := th.press(gtx, &m.button, semantic.Button, name, RadiusC, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		bg, fg := th.menuPaint(m, items)
		in := layout.Inset{Top: 5, Bottom: 6, Left: 10, Right: 7}
		if m.Field {
			in = layout.Inset{Top: 7, Bottom: 8, Left: 16, Right: 10}
		}
		return Panel(gtx, bg, transparent, RadiusC, in, func(gtx layout.Context) layout.Dimensions {
			end := func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "chevron_down", 16, th.Fg3) }
			if m.Bare {
				end = layout.Spacer{Width: 2}.Layout
			}
			if m.Field {
				end = func(gtx layout.Context) layout.Dimensions { return upDown(gtx, th.Fg2) }
			}
			return th.menuButton(gtx, m, icon, label, fg, end)
		})
	})
	track(gtx, &m.at, d.Size)
	th.menuPopup(gtx, m, d, items, up)
	if m.button.Hovered() && !m.Open {
		th.Tip(gtx, d, m.Title, m.Right)
	}
	return d, picked
}

// upDown is the pair of arrows of a field that opens a list.
func upDown(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	defer op.Offset(image.Pt(gtx.Dp(8), -gtx.Dp(1))).Push(gtx.Ops).Pop()
	Icon(gtx, "chevron_up", 10, c)
	defer op.Offset(image.Pt(0, gtx.Dp(8))).Push(gtx.Ops).Pop()
	Icon(gtx, "chevron_down", 10, c)
	return layout.Dimensions{Size: image.Pt(gtx.Dp(20), gtx.Dp(16))}
}

// menuPaint is the fill and the text color of a menu's button.
func (th *Theme) menuPaint(m *Menu, items []MenuItem) (bg, fg color.NRGBA) {
	bg, fg = transparent, th.Fg2
	if m.Field {
		bg, fg = th.Control, th.Fg1
	}
	if m.button.Hovered() || m.Open {
		bg = th.Hover
		if m.Field {
			bg = th.Picked
		}
	}
	if slices.ContainsFunc(items, func(it MenuItem) bool { return it.Checked && it.Danger }) {
		fg = th.Danger
	}
	return bg, fg
}

func (th *Theme) menuButton(gtx layout.Context, m *Menu, icon, label string, fg color.NRGBA, end layout.Widget) layout.Dimensions {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.menuIcon(gtx, icon, fg) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.menuLabel(gtx, m, label, fg) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if m.After == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Left: 5}.Layout(gtx, th.Text(Caption+1, th.Fg3, m.After).Layout)
		}),
		layout.Rigid(end),
	)
}

func (th *Theme) menuIcon(gtx layout.Context, icon string, fg color.NRGBA) layout.Dimensions {
	if icon == "" {
		return layout.Dimensions{}
	}
	return layout.Inset{Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 16, fg) })
}

func (th *Theme) menuLabel(gtx layout.Context, m *Menu, label string, fg color.NRGBA) layout.Dimensions {
	if label == "" { // an empty line is taller than the icons: the button keeps its height
		return layout.Dimensions{}
	}
	if m.Strong {
		l := th.Line(Body, th.Fg1, label)
		l.Font.Weight = font.SemiBold
		return l.Layout(gtx)
	}
	return th.Text(Caption+1, fg, label).Layout(gtx)
}

// IconMenu is a Menu whose button is an icon alone, in the accent color
// when on (a filter that hides something).
func (th *Theme) IconMenu(gtx layout.Context, m *Menu, icon string, on bool, items []MenuItem) (layout.Dimensions, int) {
	defer th.dim(gtx)()
	picked := m.update(gtx, th, items)
	d := th.press(gtx, &m.button, semantic.Button, m.Title, RadiusC, func(gtx layout.Context) layout.Dimensions {
		bg, fg := transparent, th.Fg2
		if m.button.Hovered() || m.Open {
			bg = th.Hover
		}
		if on {
			fg = th.BrandFg
		}
		return box(gtx, SmallHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 16, fg) })
	})
	track(gtx, &m.at, d.Size)
	th.menuPopup(gtx, m, d, items, false)
	if m.button.Hovered() && !m.Open && m.Title != "" {
		th.Tip(gtx, d, m.Title, m.Right)
	}
	return d, picked
}

// BarMenu is a Menu whose button is a slim bar item showing w. It opens
// upward, lined up with the button's right edge when m.Right is set.
func (th *Theme) BarMenu(gtx layout.Context, m *Menu, items []MenuItem, w layout.Widget) (layout.Dimensions, int) {
	defer th.dim(gtx)()
	picked := m.update(gtx, th, items)
	d := th.press(gtx, &m.button, semantic.Button, m.Title, RadiusC, func(gtx layout.Context) layout.Dimensions {
		return th.BarItem(gtx, m.button.Hovered() || m.Open, w)
	})
	track(gtx, &m.at, d.Size)
	th.menuPopup(gtx, m, d, items, true)
	if m.button.Hovered() && !m.Open {
		th.TipAbove(gtx, d, m.Title, m.Right)
	}
	return d, picked
}

// BarItem is one item of a slim bar: w centered in the bar's height with
// room at the sides, and a soft fill when hovered.
func (th *Theme) BarItem(gtx layout.Context, hover bool, w layout.Widget) layout.Dimensions {
	h, pad := gtx.Constraints.Min.Y, gtx.Dp(8)
	g := gtx
	g.Constraints.Min = image.Point{}
	rec := op.Record(gtx.Ops)
	c := w(g)
	call := rec.Stop()
	size := image.Pt(c.Size.X+2*pad, max(h, c.Size.Y))
	if hover {
		v := gtx.Dp(3)
		off := op.Offset(image.Pt(0, v)).Push(gtx.Ops)
		Fill(gtx, image.Pt(size.X, size.Y-2*v), RadiusC, th.Hover)
		off.Pop()
	}
	defer op.Offset(image.Pt(pad, (size.Y-c.Size.Y)/2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

// update takes the button's and the items' clicks and keys, and returns
// the item picked, or -1.
func (m *Menu) update(gtx layout.Context, th *Theme, items []MenuItem) int {
	if !gtx.Enabled() { // nothing could close it
		m.Open = false
	}
	if m.button.Clicked(gtx) {
		m.Open, m.sub = !m.Open, 0
		m.search.SingleLine = true
		m.search.SetText("")
		if m.Open {
			th.opened(gtx, m, m.at, len(items))
		} else {
			th.closed(gtx, m)
		}
		m.showChecked(items)
	}
	if m.scrim.Clicked(gtx) {
		m.Open = false
		th.closed(gtx, m)
	}
	picked := -1
	for len(m.items) < len(items) {
		m.items = append(m.items, widget.Clickable{})
	}
	pick := func(i int) {
		switch {
		case len(items[i].Sub) > 0 && m.sub == i+1:
			m.sub = 0
		case len(items[i].Sub) > 0:
			m.sub, m.shl = i+1, -1
		case items[i].Stay:
			picked = i
			gtx.Execute(op.InvalidateCmd{})
		default:
			picked, m.Open = i, false
			th.closed(gtx, m)
		}
	}
	for i := range items {
		if m.items[i].Clicked(gtx) && !items[i].Off {
			pick(i)
		}
	}
	if m.sub > len(items) {
		m.sub = 0
	}
	if m.Open {
		m.holdKeys(gtx, items)
		m.keys(gtx, th, items, pick)
		m.keepHL(items)
	}
	return m.pickSubs(gtx, th, items, m.pickSeg(gtx, th, items, picked))
}

// pickSeg takes the clicks on the item with a Seg.
func (m *Menu) pickSeg(gtx layout.Context, th *Theme, items []MenuItem, picked int) int {
	i := slices.IndexFunc(items, func(it MenuItem) bool { return it.Seg != nil })
	if i < 0 {
		return picked
	}
	for len(m.segs) < len(items[i].Seg) {
		m.segs = append(m.segs, widget.Clickable{})
	}
	for j := range items[i].Seg {
		if m.segs[j].Clicked(gtx) {
			picked, m.SubPicked, m.Open = i, j, false
			th.closed(gtx, m)
		}
	}
	return picked
}

func (m *Menu) pickSubs(gtx layout.Context, th *Theme, items []MenuItem, picked int) int {
	if m.sub == 0 {
		return picked
	}
	sub := bared(items[m.sub-1].Sub)
	for len(m.subItems) < len(sub) {
		m.subItems = append(m.subItems, widget.Clickable{})
	}
	for j := range sub {
		if m.subItems[j].Clicked(gtx) && !sub[j].Off {
			picked, m.SubPicked = m.sub-1, j
			if sub[j].Stay {
				gtx.Execute(op.InvalidateCmd{})
				continue
			}
			m.Open = false
			th.closed(gtx, m)
		}
	}
	if !m.Open {
		m.sub = 0
	}
	return picked
}

// keys moves the picked row with Up, Down, Home, End and letters, picks it with
// Enter or Space, opens and closes a sub menu with Right and Left, and closes
// the sub menu or the menu with Esc. In a menu with a search box, letters,
// Space, Home and End are for the box.
func (m *Menu) keys(gtx layout.Context, th *Theme, items []MenuItem, pick func(int)) {
	tag := m.keyTag(items)
	rows := m.keyRows(items)
	filters := []event.Filter{key.FocusFilter{Target: tag}, key.Filter{Focus: tag, Name: key.NameUpArrow}, key.Filter{Focus: tag, Name: key.NameDownArrow},
		key.Filter{Focus: tag, Name: key.NameReturn}, key.Filter{Focus: tag, Name: key.NameEnter},
		key.Filter{Focus: tag, Name: key.NameEscape}, key.Filter{Focus: tag, Name: key.NameLeftArrow}, key.Filter{Focus: tag, Name: key.NameRightArrow}}
	if tag == event.Tag(m) {
		filters = append(filters, key.Filter{Focus: tag, Optional: key.ModShift}) // any other
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		m.keyPress(gtx, th, items, rows, e, pick)
		gtx.Execute(op.InvalidateCmd{})
	}
}

func (m *Menu) keyTag(items []MenuItem) event.Tag {
	if len(items) >= searchFrom {
		return &m.search
	}
	return m
}

func (m *Menu) keyRows(items []MenuItem) []int {
	body := len(items)
	for body > 0 && items[body-1].Foot {
		body--
	}
	rows := m.shown(items, body)
	for i := body; i < len(items); i++ {
		rows = append(rows, i)
	}
	return slices.DeleteFunc(rows, func(i int) bool { return items[i].Heading || items[i].Off || items[i].Seg != nil })
}

// subRows are the rows of a sub menu the keys go to.
func subRows(sub []MenuItem) []int {
	var out []int
	for i, it := range sub {
		if !it.Off {
			out = append(out, i)
		}
	}
	return out
}

func menuStep(at, by, n int) int {
	if n == 0 {
		return -1
	}
	return (at + by + n) % n
}

func (m *Menu) keyPress(gtx layout.Context, th *Theme, items []MenuItem, rows []int, e key.Event, pick func(int)) {
	if e.Name == key.NameUpArrow || e.Name == key.NameDownArrow {
		m.typed = "" // Space picks again
	}
	if e.Name == key.NameEscape && m.sub > 0 || e.Name == key.NameLeftArrow && m.sub > 0 {
		m.sub = 0
		return
	}
	if e.Name == key.NameEscape {
		m.Open = false
		th.closed(gtx, m)
		return
	}
	if m.sub > 0 {
		m.keySub(gtx, items, e)
		return
	}
	m.keyMain(gtx, items, rows, e, pick)
}

// typeTo is the row that typing e goes to, or -1: the next one that starts with
// what was typed in the last second. The same letter again goes on to another.
func (m *Menu) typeTo(gtx layout.Context, items []MenuItem, rows []int, at int, e key.Event) int {
	letter := strings.ToLower(string(e.Name))
	if e.Name == key.NameSpace {
		letter = " "
	} else if r, n := utf8.DecodeRuneInString(letter); n != len(letter) || !unicode.In(r, unicode.L, unicode.N, unicode.P) {
		return -1 // such as Delete, whose name is a sign
	}
	if gtx.Now.Sub(m.typedAt) > time.Second {
		m.typed = ""
	}
	m.typed, m.typedAt = m.typed+letter, gtx.Now
	find, from := m.typed, max(at, 0)
	if strings.Trim(m.typed, letter) == "" { // one letter, maybe again
		find, from = letter, at+1
	}
	for i := range rows {
		if row := rows[(from+i)%len(rows)]; strings.HasPrefix(strings.ToLower(items[row].Label), find) {
			return row
		}
	}
	return -1
}

// picks says whether e picks a row. Space is a letter while one types a name.
func (m *Menu) picks(gtx layout.Context, e key.Event) bool {
	return e.Name == key.NameReturn || e.Name == key.NameEnter || e.Name == key.NameSpace && (m.typed == "" || gtx.Now.Sub(m.typedAt) > time.Second)
}

func (m *Menu) keySub(gtx layout.Context, items []MenuItem, e key.Event) {
	sub := items[m.sub-1].Sub
	rows := subRows(sub)
	at := slices.Index(rows, m.shl)
	switch {
	case e.Name == key.NameHome && len(rows) > 0:
		m.shl = rows[0]
	case e.Name == key.NameEnd && len(rows) > 0:
		m.shl = rows[len(rows)-1]
	case e.Name == key.NameUpArrow && len(rows) > 0:
		m.shl = rows[menuStep(max(at, 0), -1, len(rows))]
	case e.Name == key.NameDownArrow && len(rows) > 0:
		m.shl = rows[menuStep(at, 1, len(rows))]
	case m.picks(gtx, e):
		if at >= 0 {
			m.subItems[m.shl].Click()
		}
	default:
		if row := m.typeTo(gtx, sub, rows, at, e); row >= 0 {
			m.shl = row
		}
	}
}

func (m *Menu) keyMain(gtx layout.Context, items []MenuItem, rows []int, e key.Event, pick func(int)) {
	at := slices.Index(rows, m.hl)
	switch {
	case e.Name == key.NameHome && len(rows) > 0:
		m.hl = rows[0]
	case e.Name == key.NameEnd && len(rows) > 0:
		m.hl = rows[len(rows)-1]
	case e.Name == key.NameUpArrow && len(rows) > 0:
		if at < 0 {
			at = 0
		}
		m.hl = rows[max(menuStep(at, -1, len(rows)), 0)]
	case e.Name == key.NameDownArrow && len(rows) > 0:
		m.hl = rows[menuStep(at, 1, len(rows))]
	case at >= 0 && e.Name == key.NameRightArrow && len(items[m.hl].Sub) > 0:
		m.sub = m.hl + 1
		m.firstSub(items)
	case m.picks(gtx, e):
		if at < 0 {
			return
		}
		pick(m.hl)
		if m.sub > 0 {
			m.firstSub(items)
		}
	default:
		if row := m.typeTo(gtx, items, rows, at, e); row >= 0 {
			m.hl = row
		}
	}
}

// firstSub puts the keys on the first row of the open sub menu they can go to.
func (m *Menu) firstSub(items []MenuItem) {
	m.shl = -1
	if rows := subRows(items[m.sub-1].Sub); len(rows) > 0 {
		m.shl = rows[0]
	}
}

// holdKeys keeps the open menu, or its search box, as the key target.
// The popup is drawn later in the frame, so focus is asked for again
// while the menu stays open.
func (m *Menu) holdKeys(gtx layout.Context, items []MenuItem) {
	var tag event.Tag = m
	if len(items) >= searchFrom {
		tag = &m.search
		m.search.SingleLine = true
		// Read typed text here: the search box is drawn later, in the
		// deferred popup, and would otherwise miss the frame's edits.
		for {
			if _, ok := m.search.Update(gtx); !ok {
				break
			}
		}
	}
	if !gtx.Focused(tag) {
		gtx.Execute(key.FocusCmd{Tag: tag})
	}
}

// showChecked puts the checked item near the top of the list.
func (m *Menu) showChecked(items []MenuItem) {
	for i, it := range items {
		if it.Checked {
			m.list.Position = layout.Position{First: max(0, i-2)}
			return
		}
	}
}

// keepHL scrolls the list so the keyboard's row stays in view.
func (m *Menu) keepHL(items []MenuItem) {
	if m.hl < 0 {
		return
	}
	body := len(items)
	for body > 0 && items[body-1].Foot {
		body--
	}
	vis := m.shown(items, body)
	i := slices.Index(vis, m.hl)
	if i < 0 {
		return
	}
	p := m.list.Position
	if p.Count == 0 || i >= p.First && i < p.First+p.Count {
		return
	}
	m.list.Position = layout.Position{First: max(0, i-1)}
}

// opened makes m the one open menu, at a button whose origin is where
// the pointer at is on it, and gives it the keys.
func (th *Theme) opened(gtx layout.Context, m *Menu, at image.Point, n int) {
	if o := th.l.open; o != nil && o != m && o.Open {
		o.Open, o.sub, m.back = false, 0, o.back
	} else {
		m.back = th.had(gtx)
	}
	th.l.open, m.since, m.typed = m, gtx.Now, ""
	m.org, m.placed, m.hl, m.shl = th.l.ptr.Sub(at), true, -1, -1
	var tag event.Tag = m
	if n >= searchFrom {
		tag = &m.search
	}
	gtx.Execute(key.FocusCmd{Tag: tag})
}

// MenuOpen says whether a menu is open, which takes Esc.
func (th *Theme) MenuOpen() bool { return th.l.open != nil && th.l.open.Open }

// closed gives the keys back after m closed.
func (th *Theme) closed(gtx layout.Context, m *Menu) {
	if th.l.open == m {
		th.l.open = nil
	}
	th.giveBack(gtx, m.back)
}

// menuPopup draws an open menu's items next to its button of size d.
func (th *Theme) menuPopup(gtx layout.Context, m *Menu, d layout.Dimensions, items []MenuItem, up bool) {
	if !m.Open {
		return
	}
	items = bared(items)
	m.list.Axis = layout.Vertical
	macro := op.Record(gtx.Ops)
	th.menuScrim(gtx, m)
	pm := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(360), gtx.Dp(440))}
	g.Constraints.Max.X = th.menuWidth(g, items)
	body := menuBody(items)
	pd := Appear(g, m.since, func(gtx layout.Context) layout.Dimensions {
		return th.popup(gtx, func(gtx layout.Context) layout.Dimensions {
			return th.menuKids(gtx, m, items, body)
		})
	})
	panel := pm.Stop()
	x, y := th.menuAt(gtx, m, d, pd, up)
	func() {
		defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
		area := clip.Rect{Max: pd.Size}.Push(gtx.Ops)
		event.Op(gtx.Ops, m) // the menu takes the keys
		area.Pop()           // before the panel, whose shadow goes past it
		panel.Add(gtx.Ops)
	}()
	th.menuSub(gtx, m, items, g, pd, x, y, up)
	op.Defer(gtx.Ops, macro.Stop())
}

// menuWidth is the widest a menu may be, or for a short one what its widest
// row takes.
func (th *Theme) menuWidth(gtx layout.Context, items []MenuItem) int {
	if len(items) >= searchFrom || slices.ContainsFunc(items, func(it MenuItem) bool { return it.Seg != nil }) {
		return gtx.Constraints.Max.X
	}
	defer op.Record(gtx.Ops).Stop() // only measured
	w := gtx.Dp(160)
	for _, it := range items {
		d := layout.Flex{}.Layout(gtx, th.menuRow(new(widget.Clickable), it, th.Fg1, layout.Rigid)...)
		w = max(w, d.Size.X+gtx.Dp(2*menuPad+2*menuEdge))
	}
	return min(w, gtx.Constraints.Max.X)
}

func (th *Theme) menuAt(gtx layout.Context, m *Menu, d, pd layout.Dimensions, up bool) (x, y int) {
	gap := gtx.Dp(4)
	y, flipY := d.Size.Y+gap, -pd.Size.Y-gap // below the button, else above it
	if up {
		y, flipY = flipY, y
	}
	if m.ctx { // at the pointer, else ending at it
		flipY = d.Size.Y + gap - pd.Size.Y
	}
	if m.Right {
		x = d.Size.X - pd.Size.X
	}
	if m.placed {
		x, y = th.place(gtx, m.org, x, y, flipY, pd.Size)
	}
	return x, y
}

func (th *Theme) menuSub(gtx layout.Context, m *Menu, items []MenuItem, g layout.Context, pd layout.Dimensions, x, y int, up bool) {
	if m.sub == 0 {
		return
	}
	gap := gtx.Dp(4)
	sub := items[m.sub-1].Sub
	sm := op.Record(gtx.Ops)
	g.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(140), 0), Max: image.Pt(gtx.Dp(140), gtx.Dp(320))}
	sd := th.popup(g, func(gtx layout.Context) layout.Dimensions {
		var rows []layout.FlexChild
		for j := range sub {
			rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.menuItem(gtx, &m.subItems[j], sub[j], j == m.shl)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	})
	sp := sm.Stop()
	right, left := x+pd.Size.X+gap, x-sd.Size.X-gap
	sx, sy := right, y
	if m.Right {
		sx = left
	}
	if up {
		sy = y + pd.Size.Y - sd.Size.Y
	}
	if m.placed {
		if w := th.l.win.X - gtx.Dp(edge); m.org.X+sx+sd.Size.X > w {
			sx = left
		} else if m.org.X+sx < gtx.Dp(edge) {
			sx = right
		}
		_, sy = th.place(gtx, m.org, sx, sy, sy, sd.Size)
	}
	defer op.Offset(image.Pt(sx, sy)).Push(gtx.Ops).Pop()
	sp.Add(gtx.Ops)
}

func (th *Theme) menuScrim(gtx layout.Context, m *Menu) {
	defer op.Offset(image.Pt(-8000, -8000)).Push(gtx.Ops).Pop()
	g := gtx
	g.Constraints = layout.Exact(image.Pt(16000, 16000))
	m.scrim.Layout(g, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} })
}

func menuBody(items []MenuItem) int {
	body := len(items) // the foot items stay under the list, which scrolls
	for body > 0 && items[body-1].Foot {
		body--
	}
	return body
}

func (th *Theme) menuKids(gtx layout.Context, m *Menu, items []MenuItem, body int) layout.Dimensions {
	vis := m.shown(items, body)
	list := func(gtx layout.Context) layout.Dimensions { return th.menuList(gtx, m, items, vis) }
	if body == len(items) && len(items) < searchFrom {
		return list(gtx)
	}
	var kids []layout.FlexChild
	if len(items) >= searchFrom { // a long menu: a search box over its rows
		kids = append(kids, layout.Rigid(th.menuSearch(m)))
	}
	if body == len(items) {
		kids = append(kids, layout.Flexed(1, list))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	}
	kids = append(kids,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if len(items) < searchFrom { // no taller than its rows
				gtx.Constraints.Min.Y = 0
			}
			return list(gtx)
		}),
		layout.Rigid(th.menuLine))
	for i := body; i < len(items); i++ {
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if items[i].Seg != nil {
				return th.menuSeg(gtx, m, items[i])
			}
			return th.menuItem(gtx, &m.items[i], items[i], i == m.hl)
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

func (th *Theme) menuLine(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) })
}

// menuSeg is the row of choices of an item with a Seg.
func (th *Theme) menuSeg(gtx layout.Context, m *Menu, it MenuItem) layout.Dimensions {
	bs := make([]*widget.Clickable, len(it.Seg))
	for j := range bs {
		bs[j] = &m.segs[j]
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Inset{Top: 2, Bottom: 6, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return th.SegmentedFill(gtx, bs, it.Seg, nil, it.SegOn)
	})
}

func (th *Theme) menuList(gtx layout.Context, m *Menu, items []MenuItem, vis []int) layout.Dimensions {
	if len(vis) == 0 {
		none := "No match"
		if len(items) > 0 && m.search.Text() == "" { // a heading alone says why
			none = items[0].Label
		}
		return layout.Inset{Top: 6, Bottom: 6, Left: 12}.Layout(gtx, th.Line(Body, th.Fg3, none).Layout)
	}
	if m.list.Position.First >= len(vis) { // a narrower search
		m.list.Position = layout.Position{}
	}
	d := m.list.Layout(gtx, len(vis), func(gtx layout.Context, i int) layout.Dimensions {
		it := items[vis[i]]
		row := func(gtx layout.Context) layout.Dimensions {
			return th.menuItem(gtx, &m.items[vis[i]], it, vis[i] == m.hl)
		}
		if !it.Line || i == 0 {
			return row(gtx)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(th.menuLine), layout.Rigid(row))
	})
	th.scrollThumb(gtx, &m.list.List, len(vis), d.Size)
	return d
}

func (th *Theme) menuSearch(m *Menu) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Inset{Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return Panel(gtx, th.Bg1, th.Stroke2, RadiusM, layout.Inset{Top: 7, Bottom: 7, Left: 10, Right: 10}, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "search", 14, th.Fg3) })
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						e := th.Editor(&m.search, "Search")
						e.TextSize = Caption + 1
						return e.Layout(gtx)
					}))
			})
		})
	}
}

// ContextMenu is a menu a right-click opens where it clicked, on one of
// many rows, each named by a key. One is open at a time.
type ContextMenu struct {
	Menu
	Key   string      // the row it is open on
	click image.Point // where the right-click was, in the row
	tags  map[string]*int
}

// Context lays out w, the row named key, opens m on a right-click in it,
// and while it is open there draws the items items gives. It returns the
// item picked, or -1. Items are made only while the menu is open.
func (th *Theme) Context(gtx layout.Context, m *ContextMenu, key string, items func() []MenuItem, w layout.Widget) (layout.Dimensions, int) {
	if m.tags == nil {
		m.tags = map[string]*int{}
	}
	tag := m.tags[key]
	if tag == nil {
		tag = new(int)
		m.tags[key] = tag
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e := ev.(pointer.Event); e.Buttons.Contain(pointer.ButtonSecondary) {
			m.Key, m.click, m.Open, m.ctx = key, e.Position.Round(), true, true
			th.opened(gtx, &m.Menu, image.Pt(0, m.click.Y), len(items()))
		}
	}
	rec := op.Record(gtx.Ops)
	d := w(gtx)
	call := rec.Stop()
	area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, tag)
	call.Add(gtx.Ops)
	area.Pop()
	if m.Key != key || !m.Open {
		return d, -1
	}
	its := items()
	picked := m.update(gtx, th, its)
	off := op.Offset(image.Pt(m.click.X, 0)).Push(gtx.Ops)
	th.menuPopup(gtx, &m.Menu, layout.Dimensions{Size: image.Pt(0, m.click.Y-gtx.Dp(4))}, its, false)
	off.Pop()
	return d, picked
}

var transparent color.NRGBA

// popup is a floating surface: a soft shadow, the page color, a border.
// scrollThumb draws a thin thumb at the right edge of a list of n rows
// and size that does not fit, so a long menu shows that it scrolls.
func (th *Theme) scrollThumb(gtx layout.Context, l *layout.List, n int, size image.Point) {
	p := l.Position
	if n == 0 || p.Length <= size.Y {
		return
	}
	scrolled := p.First*p.Length/n + p.Offset // rows above at the average row height
	h := max(size.Y*size.Y/p.Length, gtx.Dp(16))
	y := min(max(scrolled*size.Y/p.Length, 0), size.Y-h)
	w := gtx.Dp(3)
	r := image.Rect(size.X-w-gtx.Dp(1), y, size.X-gtx.Dp(1), y+h)
	paint.FillShape(gtx.Ops, th.Stroke1, shape(gtx, r, w/2))
}

func (th *Theme) popup(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return th.Float(gtx, Clear, layout.UniformInset(menuEdge), w)
}

// Float is a card that floats over the window: w on frosted glass, tinted
// unless Clear.
func (th *Theme) Float(gtx layout.Context, tint color.NRGBA, in layout.Inset, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	d := in.Layout(gtx, w)
	call := m.Stop()
	th.Frost(gtx, d.Size, RadiusL)
	Fill(gtx, d.Size, RadiusL, tint)
	call.Add(gtx.Ops)
	return d
}

func (th *Theme) menuItem(gtx layout.Context, c *widget.Clickable, it MenuItem, hl bool) layout.Dimensions {
	if it.Heading {
		return layout.Inset{Top: 8, Bottom: 4, Left: menuPad}.Layout(gtx, th.Strong(Caption, th.Fg3, it.Label).Layout)
	}
	if it.Off {
		gtx = gtx.Disabled()
		defer th.dim(gtx)()
	}
	class := semantic.Button
	if it.Stay {
		class = semantic.CheckBox
	}
	return th.press(gtx, c, class, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(it.Checked).Add(gtx.Ops)
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		bg := transparent
		if c.Hovered() && !it.Off || hl {
			bg = th.Hover
		}
		fg := th.Fg1
		if it.Danger {
			fg = th.Danger
		}
		in := layout.Inset{Top: 7, Bottom: 8, Left: menuPad, Right: menuPad}
		if it.Hint != "" {
			in.Top, in.Bottom = 7, 8
		}
		return Panel(gtx, bg, transparent, RadiusM, in, func(gtx layout.Context) layout.Dimensions {
			flex := func(w layout.Widget) layout.FlexChild { return layout.Flexed(1, w) }
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, th.menuRow(c, it, fg, flex)...)
		})
	})
}

// menuRow is what a row has: its icon, its text, laid out by text, its
// shortcut and its end.
func (th *Theme) menuRow(c *widget.Clickable, it MenuItem, fg color.NRGBA, text func(layout.Widget) layout.FlexChild) []layout.FlexChild {
	return []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.menuLead(gtx, it, fg) }),
		text(func(gtx layout.Context) layout.Dimensions { return th.menuText(gtx, it, fg) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.menuKey(gtx, it) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.menuEnd(gtx, c, it) }),
	}
}

// bared marks the items of a menu with no icon and no checkmark, now or after
// a pick.
func bared(items []MenuItem) []MenuItem {
	if slices.ContainsFunc(items, func(it MenuItem) bool { return it.Icon != "" || it.Checked || it.Stay }) {
		return items
	}
	items = slices.Clone(items)
	for i := range items {
		items[i].bare = true
	}
	return items
}

func (th *Theme) menuLead(gtx layout.Context, it MenuItem, fg color.NRGBA) layout.Dimensions {
	if it.bare {
		return layout.Dimensions{}
	}
	size := image.Pt(gtx.Dp(28), gtx.Dp(16))
	if it.Checked {
		Icon(gtx, "checkmark", 16, th.BrandFg)
	} else if it.Icon != "" {
		Icon(gtx, it.Icon, 16, fg)
	}
	return layout.Dimensions{Size: size}
}

func (th *Theme) menuText(gtx layout.Context, it MenuItem, fg color.NRGBA) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(th.Line(Body, fg, it.Label).Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if it.Hint == "" {
				return layout.Dimensions{}
			}
			l := th.Text(Caption, th.Fg3, it.Hint)
			l.MaxLines = 2
			return l.Layout(gtx)
		}),
	)
}

func (th *Theme) menuKey(gtx layout.Context, it MenuItem) layout.Dimensions {
	if it.Key == "" {
		return layout.Dimensions{}
	}
	return layout.Inset{Left: 16}.Layout(gtx, th.Line(Caption, th.Fg3, it.Key).Layout)
}

func (th *Theme) menuEnd(gtx layout.Context, c *widget.Clickable, it MenuItem) layout.Dimensions {
	if it.End != "" {
		ic := th.Fg3
		if c.Hovered() {
			ic = th.Fg1
		}
		return layout.Inset{Left: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, it.End, 16, ic) })
	}
	if len(it.Sub) == 0 {
		return layout.Dimensions{}
	}
	return Icon(gtx, "chevron_right", 16, th.Fg3)
}

// Popup draws w floating above (up) or below the point it is laid out at,
// over everything else, with no scrim.
func (th *Theme) Popup(gtx layout.Context, up bool, w layout.Widget) {
	macro := op.Record(gtx.Ops)
	pm := op.Record(gtx.Ops)
	d := th.popup(gtx, w)
	panel := pm.Stop()
	y := 0
	if up {
		y = -d.Size.Y - gtx.Dp(4)
	}
	func() {
		defer op.Offset(image.Pt(0, y)).Push(gtx.Ops).Pop()
		panel.Add(gtx.Ops)
	}()
	op.Defer(gtx.Ops, macro.Stop())
}
