package rime

import (
	"cmp"
	"image"
	"image/color"
	"slices"
	"strconv"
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
	"gioui.org/unit"
	"gioui.org/widget"
)

// MenuItem is one row of a menu.
type MenuItem struct {
	Icon, Label, Hint string
	ID                string // what it is in Picked of a Combobox and a Listbox, where two have the same Label
	Words             string // other names that typing finds it by: "trash bin" for Delete
	Checked, Danger   bool
	Off               bool       // it cannot be picked now: dim, and the keys go past it
	Stay              bool       // a pick leaves the menu open, for one of a few with a tick
	Heading           bool       // a group's caption, not an item
	Line              bool       // a line over it: it starts a group
	Sub               []MenuItem // a sub menu, which opens beside the item when the pointer rests on it; its items can have one too
	End               string     // an icon at the row's right end, such as copy for a read-only value
	Key               string     // the item's shortcut, at the row's right end ("Cmd-N")
	Seg               []string   // a row of choices instead, the one at SegOn picked; a click returns the item, with the choice in Menu.SubPicked
	SegOn             int
	Foot              bool // kept under the scrolling rows, after a separator (the last items only)

	bare   bool   // no item of its menu has an icon: no room for one
	beside bool   // the hint is after the name, and not under it
	within string // the names of the items that it is inside, before its own
}

// id is what it is picked as.
func (it MenuItem) id() string { return cmp.Or(it.ID, it.Label) }

// Menu is a popup list over everything else, opened by its button. A click
// outside closes it. Up, Down, Home and End go through its items, and so does
// typing the start of a name. Enter or Space picks.
//
// With Field it picks a value of a form, as a select does. It opens over the
// Checked item. With the keys on the closed button, Up and Down open it, and
// typing the start of a name picks. For more than one value, set Stay on the
// items. With no label, the button then says those that are Checked, as many as
// it has room for, and how many more there are: "Monday, Friday +2".
type Menu struct {
	Open   bool
	Right  bool   // the popup lines up with the button's right edge, for buttons at the right
	Beside bool   // the popup is at the right of the button, or at its left with Right. Not for a Field
	EscAll bool   // Esc in a sub menu closes the menu too, and not only the sub menu
	Title  string // shown under the button while the pointer is on it, closed
	Strong bool   // the label is a title: body size, semibold, full color
	Bare   bool   // no chevron
	Hover  bool   // it opens when the pointer rests on the button too, and closes when the pointer leaves
	Field  bool   // the button is a form's field: filled, with arrows up and down
	Hint   string // in a Field with no label, as nothing is picked yet
	After  string // a quieter word after the label
	button widget.Clickable
	scrim  widget.Clickable
	items  []widget.Clickable
	list   widget.List
	// SubPicked is the sub menu item picked, when the item a menu returns
	// has a sub menu.
	SubPicked int
	// SubPath is the same for sub menus in sub menus: the item picked in
	// each, SubPicked first.
	SubPath []int
	subs    []subMenu          // those open, each beside the one before
	level   int                // the one the keys are in, 0 for the menu itself
	over    spot               // what the pointer is on
	overAt  time.Time          // since when
	rested  bool               // it rested there
	from    image.Point        // the pointer in the last frame
	size    image.Point        // of the button
	box     image.Rectangle    // of the menu, from the button
	high    []rowHigh          // of the rows
	top     int                // of the item with the open sub menu
	loose   bool               // the pointer opened it, and it has no keys
	shut    bool               // it was closed with the pointer still on the button
	restAt  time.Time          // since when the pointer rests on the button
	leftAt  time.Time          // since when it is on neither
	segs    []widget.Clickable // the choices of the item with a Seg
	search  widget.Editor      // a long menu's filter, at its top
	org     image.Point        // the button's place in the window
	placed  bool               // org is known
	ctx     bool               // a context menu: it opens at the pointer
	since   time.Time          // when it opened
	back    event.Tag          // what had the keys before
	letters
	hl    int   // the item picked with the keys, -1 for none
	bar   bool  // it is in a Menubar
	wide  int   // the button at the least, in one that is Upright
	glide glide // from the menu that was open before it
	step  int   // Left and Right want the menu before or after it there
}

// menuMark is the room for a row's icon or checkmark.
func menuMark() unit.Dp { return icon16 + SpaceM }

// searchFrom is how many items make a menu long enough for a search box.
const searchFrom = 12

// long says whether it has a search box over items. In a Menubar the keys go to
// the next menu instead.
func (m *Menu) long(items []MenuItem) bool { return !m.bar && len(items) >= searchFrom }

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
		case q == "" || group || strings.Contains(strings.ToLower(it.Label+" "+it.Hint+" "+it.Words), q):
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
	if th.l.fixed && m.Field {
		return th.asFixed(gtx, &m.button, RadiusC, func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Menu(gtx, m, icon, label, items, up)
			return d
		}), -1
	}
	defer th.dim(gtx)()
	picked := m.update(gtx, th, items)
	name, title := "", m.Title
	small := th.barIcon(icon, label) && !m.Field
	if label == "" {
		name = title
	} else if small {
		name, title = label, cmp.Or(title, label)
	}
	r, over := th.barButton(icon, label)
	fill := m.Field && th.l.fill
	d := th.press(gtx, &m.button, semantic.Button, name, r, func(gtx layout.Context) layout.Dimensions {
		if gtx.Constraints.Min.Y = 0; !fill {
			gtx.Constraints.Min.X = m.wide
		}
		bg, fg := th.menuPaint(m, items)
		if over {
			return th.iconOver(gtx, icon, label, bg, fg)
		}
		if small {
			full := label
			th.barLacks(gtx, layout.Dimensions{}, func(gtx layout.Context) layout.Dimensions { return th.menuLabel(gtx, m, full, fg) })
			label = ""
		}
		var several []string // those picked, for the button to say
		if m.Field && label == "" {
			for _, it := range items {
				if it.Stay && it.Checked {
					several = append(several, it.Label)
				}
			}
			if several == nil && m.Hint != "" {
				label, fg = m.Hint, th.hint()
			}
		}
		h, in := SmallHeight, layout.Inset{Left: SpaceMNudge, Right: SpaceSNudge}
		if m.Field {
			h, in = ControlHeight, layout.Inset{Left: SpaceL, Right: SpaceMNudge}
		}
		edge := transparent
		if th.l.still {
			bg, edge = transparent, th.Stroke1
		} else if m.Field && th.l.wrong {
			edge = th.Danger
		}
		return Panel(gtx, bg, edge, RadiusC, layout.Inset{}, tall(h, in, func(gtx layout.Context) layout.Dimensions {
			end := func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "chevron_down", icon16, th.Fg3) }
			if m.Bare {
				end = layout.Spacer{Width: SpaceXXS}.Layout
			}
			if m.Field {
				end = func(gtx layout.Context) layout.Dimensions { return upDown(gtx, th.Fg2) }
			}
			if th.l.still {
				end = layout.Spacer{Width: SpaceSNudge}.Layout
			}
			return th.menuButton(gtx, m, icon, label, several, fg, end)
		}))
	})
	m.placed = locate(gtx, &m.org, d.Size)
	th.menuPopup(gtx, m, d, items, up, icon != "")
	if !m.Open && !th.l.fill { // in a FieldOf the label over it says it
		th.TipFor(gtx, &m.button, d, title, m.Right)
	}
	return d, picked
}

// upDown is the pair of arrows of a field that opens a list.
func upDown(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	defer op.Offset(image.Pt(gtx.Dp(icon10-SpaceXXS), -gtx.Dp(1))).Push(gtx.Ops).Pop()
	Icon(gtx, "chevron_up", icon10, c)
	defer op.Offset(image.Pt(0, gtx.Dp(icon16/2))).Push(gtx.Ops).Pop()
	Icon(gtx, "chevron_down", icon10, c)
	return layout.Dimensions{Size: image.Pt(gtx.Dp(icon20), gtx.Dp(icon16))}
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

// menuButton is what a menu's button shows, on one line: its label, or the
// names of several, and what is after it.
func (th *Theme) menuButton(gtx layout.Context, m *Menu, icon, label string, several []string, fg color.NRGBA, end layout.Widget) layout.Dimensions {
	after := func(gtx layout.Context) layout.Dimensions {
		if m.After == "" {
			return layout.Dimensions{}
		}
		return layout.Inset{Left: SpaceSNudge}.Layout(gtx, th.Text(List, th.Fg3, m.After).Layout)
	}
	rest := widthOf(gtx, after) + widthOf(gtx, end)
	kids := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.menuIcon(gtx, icon, fg) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = max(gtx.Constraints.Max.X-rest, 0)
			if several != nil {
				return th.menuNames(gtx, several, fg)
			}
			says := func(gtx layout.Context) layout.Dimensions { return th.menuLabel(gtx, m, label, fg) }
			d := says(gtx)
			if label != "" {
				th.barLacks(gtx, d, says)
			}
			return d
		}),
		layout.Rigid(after),
	}
	if m.Field && gtx.Constraints.Min.X > 0 {
		kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} }))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, append(kids, layout.Rigid(end))...)
}

// wideOf is gtx with all the width that anything can need.
func wideOf(gtx layout.Context) layout.Context {
	gtx.Constraints = layout.Constraints{Max: image.Pt(1e6, gtx.Constraints.Max.Y)}
	return gtx
}

// widthOf is how wide w is, without drawing it.
func widthOf(gtx layout.Context, w layout.Widget) int {
	defer op.Record(gtx.Ops).Stop()
	return w(gtx).Size.X
}

// menuNames says as many names as there is room for, and how many more there
// are. The first is always there, cut when it has to be.
func (th *Theme) menuNames(gtx layout.Context, names []string, fg color.NRGBA) layout.Dimensions {
	text := func(s string) layout.Widget { return th.Line(List, fg, s).Layout }
	wide := wideOf(gtx)
	more := func(n int) string {
		if n == 0 {
			return ""
		}
		return " +" + strconv.Itoa(n)
	}
	n, says := 1, names[0]
	for i := 2; i <= len(names); i++ {
		longer := strings.Join(names[:i], ", ")
		w := widthOf(wide, text(longer))
		if w > gtx.Constraints.Max.X { // more names only make it longer
			break
		}
		if w+widthOf(wide, text(more(len(names)-i))) <= gtx.Constraints.Max.X {
			n, says = i, longer
		}
	}
	left := more(len(names) - n)
	rest := widthOf(wide, text(left))
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = max(gtx.Constraints.Max.X-rest, 0)
			return text(says)(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if left == "" {
				return layout.Dimensions{}
			}
			return text(left)(gtx)
		}))
}

func (th *Theme) menuIcon(gtx layout.Context, icon string, fg color.NRGBA) layout.Dimensions {
	if icon == "" {
		return layout.Dimensions{}
	}
	return layout.Inset{Right: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon16, fg) })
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
	return th.Line(List, fg, label).Layout(gtx)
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
		return box(gtx, SmallHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon16, fg) })
	})
	m.placed = locate(gtx, &m.org, d.Size)
	th.menuPopup(gtx, m, d, items, false, false)
	if !m.Open {
		th.TipFor(gtx, &m.button, d, m.Title, m.Right)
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
	m.placed = locate(gtx, &m.org, d.Size)
	th.menuPopup(gtx, m, d, items, true, false)
	if !m.Open {
		th.tipFor(gtx, &m.button, d, m.Title, m.Right, true)
	}
	return d, picked
}

// BarItem is one item of a slim bar: w centered in the bar's height with
// room at the sides, and a soft fill when hovered.
func (th *Theme) BarItem(gtx layout.Context, hover bool, w layout.Widget) layout.Dimensions {
	h, pad := gtx.Constraints.Min.Y, gtx.Dp(SpaceS)
	g := gtx
	g.Constraints.Min = image.Point{}
	rec := op.Record(gtx.Ops)
	c := w(g)
	call := rec.Stop()
	size := image.Pt(c.Size.X+2*pad, max(h, c.Size.Y))
	if hover {
		v := gtx.Dp(SpaceXXS)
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
		m.Open, m.loose = false, false
	}
	if m.Hover {
		th.menuHover(gtx, m)
	}
	if m.button.Clicked(gtx) {
		switch {
		case m.Open && m.loose: // it is there already, and stays now
			since := m.since
			m.loose = false
			th.opened(gtx, m, items)
			m.since = since
		case m.Open:
			m.Open = false
			th.closed(gtx, m)
		default:
			m.Open = true
			m.search.SingleLine = true
			m.search.SetText("")
			keys := gtx.Focused(&m.button)
			th.opened(gtx, m, items)
			m.showChecked(items)
			switch {
			case keys && m.Field:
				m.toChecked(items, false)
			case keys && m.bar:
				m.toEnd(items, false)
			}
		}
	}
	if m.scrim.Clicked(gtx) {
		m.Open = false
		th.closed(gtx, m)
	}
	picked := -1
	if m.Field && !m.Open {
		picked = m.closedKeys(gtx, th, items)
	}
	if m.bar && !m.Open {
		m.barKeys(gtx, th, items)
	}
	m.keepSubs(items)
	for level := 0; m.Open && level <= len(m.subs); level++ {
		all := m.itemsAt(items, level)
		for i := range all {
			if m.rowsAt(level)[i].Clicked(gtx) && !all[i].Off {
				if p := m.pick(gtx, th, items, spot{level, i}); p >= 0 {
					picked = p
				}
				m.keepSubs(items) // with one that was opened now
			}
		}
	}
	if m.Open {
		m.hover(gtx, th, items)
		if !m.loose {
			// Before the search box, which takes the arrows and Enter too.
			if p := m.keys(gtx, th, items); p >= 0 {
				picked = p
			}
			if m.Open {
				m.holdKeys(gtx, items)
			}
		}
		m.keepSubs(items)
		m.keepHL(items)
	}
	if !m.Open {
		m.closeSubs(0)
	}
	return m.pickSeg(gtx, th, items, picked)
}

// closedKeys takes the keys on the button of a closed Field: Up and Down open
// it, and letters pick. It returns the item picked, or -1.
func (m *Menu) closedKeys(gtx layout.Context, th *Theme, items []MenuItem) int {
	if !gtx.Focused(&m.button) {
		return -1
	}
	rows := slices.DeleteFunc(m.keyRows(items), func(i int) bool { return len(items[i].Sub) > 0 || items[i].Stay })
	at, picked := slices.IndexFunc(rows, func(i int) bool { return items[i].Checked }), -1
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &m.button, Name: key.NameUpArrow}, key.Filter{Focus: &m.button, Name: key.NameDownArrow},
			key.Filter{Focus: &m.button, Optional: key.ModShift})
		if !ok {
			return picked
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		if e.Name == key.NameUpArrow || e.Name == key.NameDownArrow {
			m.Open = true
			m.search.SetText("")
			th.opened(gtx, m, items)
			m.showChecked(items)
			m.toChecked(items, e.Name == key.NameUpArrow)
			return picked
		}
		if i := m.typeTo(gtx, items, rows, at, e); i >= 0 {
			at = slices.Index(rows, i)
			if !items[i].Checked {
				picked = i
			}
			gtx.Execute(op.InvalidateCmd{})
		}
	}
}

// toChecked puts the keys on the first Checked item, or with none on the first
// or the last.
func (m *Menu) toChecked(items []MenuItem, last bool) {
	m.toEnd(items, last)
	rows := m.keyRows(items)
	if i := slices.IndexFunc(rows, func(i int) bool { return items[i].Checked }); i >= 0 {
		m.hl = rows[i]
	}
}

// toEnd puts the keys on the first item or the last.
func (m *Menu) toEnd(items []MenuItem, last bool) {
	rows := m.keyRows(items)
	if len(rows) == 0 {
		return
	}
	m.hl = rows[0]
	if last {
		m.hl = rows[len(rows)-1]
	}
}

// pick takes a pick of an item: it opens its sub menu, or is the one a menu
// returns, with SubPicked and SubPath. It returns that, or -1.
func (m *Menu) pick(gtx layout.Context, th *Theme, items []MenuItem, at spot) int {
	it := m.itemsAt(items, at.level)[at.item]
	if len(it.Sub) > 0 {
		m.closeSubs(at.level + 1)
		m.openSub(at)
		m.level = at.level + 1
		return -1
	}
	picked := at.item
	m.SubPath = nil
	if at.level > 0 {
		picked = m.subs[0].of
		for _, s := range m.subs[1:at.level] {
			m.SubPath = append(m.SubPath, s.of)
		}
		m.SubPath = append(m.SubPath, at.item)
		m.SubPicked = m.SubPath[0]
	}
	if it.Stay {
		gtx.Execute(op.InvalidateCmd{})
		return picked
	}
	m.Open = false
	th.closed(gtx, m)
	return picked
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

// keys moves the picked row with Up, Down, Home, End and letters, picks it with
// Enter or Space, opens and closes a sub menu with Right and Left, and closes
// the sub menu or the menu with Esc. In a menu with a search box, letters,
// Space, Home and End are for the box.
func (m *Menu) keys(gtx layout.Context, th *Theme, items []MenuItem) int {
	tag, picked := m.keyTag(items), -1
	left, right := key.Filter{Focus: tag, Name: key.NameLeftArrow}, key.Filter{Focus: tag, Name: key.NameRightArrow}
	filters := []event.Filter{key.Filter{Focus: tag, Name: key.NameUpArrow}, key.Filter{Focus: tag, Name: key.NameDownArrow},
		key.Filter{Focus: tag, Name: key.NameReturn}, key.Filter{Focus: tag, Name: key.NameEnter}, key.Filter{Focus: tag, Name: key.NameEscape}}
	if tag == event.Tag(m) {
		filters = append(filters, key.FocusFilter{Target: tag}, left, right, key.Filter{Focus: tag, Optional: key.ModShift}) // any other
	} else { // Left and Right move in the text, but for a sub menu
		if len(m.subs) > 0 {
			filters = append(filters, left)
		}
		if all, hl := m.itemsAt(items, m.level), *m.hlAt(m.level); hl >= 0 && hl < len(all) && len(all[hl].Sub) > 0 {
			filters = append(filters, right)
		}
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return picked
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || !m.Open {
			continue
		}
		if p := m.keyPress(gtx, th, items, e); p >= 0 {
			picked = p
		}
		gtx.Execute(op.InvalidateCmd{})
	}
}

func (m *Menu) keyTag(items []MenuItem) event.Tag {
	if m.long(items) {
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

func menuStep(at, by, n int) int {
	if n == 0 {
		return -1
	}
	return (at + by + n) % n
}

func (m *Menu) keyPress(gtx layout.Context, th *Theme, items []MenuItem, e key.Event) int {
	level := m.level
	all, hl, rows := m.itemsAt(items, level), m.hlAt(level), m.keyRows(items)
	if level > 0 {
		rows = subRows(all)
	}
	at, to := slices.Index(rows, *hl), -1
	switch e.Name {
	case key.NameEscape, key.NameLeftArrow:
		switch {
		case len(m.subs) > 0 && !(m.EscAll && e.Name == key.NameEscape):
			m.closeSubs(max(level-1, 0))
		case e.Name == key.NameEscape || m.bar && m.Beside:
			m.closeSubs(0)
			m.Open = false
			th.closed(gtx, m)
		case m.bar:
			m.step = -1
		}
		return -1
	case key.NameRightArrow:
		if at >= 0 && len(all[*hl].Sub) > 0 {
			m.closeSubs(level + 1)
			m.openSub(spot{level, *hl})
			m.firstSub(items)
		} else if m.bar && !m.Beside {
			m.step = 1
		}
		return -1
	case key.NameHome:
		to = 0
	case key.NameEnd:
		to = len(rows) - 1
	case key.NameUpArrow:
		m.typed = "" // Space picks again
		to = menuStep(max(at, 0), -1, len(rows))
	case key.NameDownArrow:
		m.typed = ""
		to = menuStep(at, 1, len(rows))
	default:
		if m.picks(gtx, e) {
			if at < 0 {
				return -1
			}
			picked := m.pick(gtx, th, items, spot{level, *hl})
			if m.level > level {
				m.firstSub(items)
			}
			return picked
		}
		to = slices.Index(rows, m.typeTo(gtx, all, rows, at, e))
	}
	if to >= 0 && to < len(rows) {
		*hl = rows[to]
		m.closeSubs(level)
	}
	return -1
}

// letters is what was typed to go to a name in a list.
type letters struct {
	typed   string
	typedAt time.Time
}

// typeTo is the row that typing e goes to, or -1: the next one that starts with
// what was typed in the last second. The same letter again goes on to another.
func (m *letters) typeTo(gtx layout.Context, items []MenuItem, rows []int, at int, e key.Event) int {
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
		if row := rows[(from+i)%len(rows)]; items[row].starts(find) {
			return row
		}
	}
	return -1
}

// picks says whether e picks a row. Space is a letter while one types a name.
func (m *letters) picks(gtx layout.Context, e key.Event) bool {
	return e.Name == key.NameReturn || e.Name == key.NameEnter || e.Name == key.NameSpace && (m.typed == "" || gtx.Now.Sub(m.typedAt) > time.Second)
}

// holdKeys keeps the open menu, or its search box, as the key target.
// The popup is drawn later in the frame, so focus is asked for again
// while the menu stays open.
func (m *Menu) holdKeys(gtx layout.Context, items []MenuItem) {
	var tag event.Tag = m
	if m.long(items) {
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

// opened makes m the one open menu, and gives it the keys.
func (th *Theme) opened(gtx layout.Context, m *Menu, items []MenuItem) {
	if o := th.l.open; o != nil && o != m && o.Open && !o.loose {
		o.Open, m.back = false, o.back
		o.closeSubs(0)
	} else {
		m.back = th.had(gtx)
	}
	m.start(gtx, th)
	gtx.Execute(key.FocusCmd{Tag: m.keyTag(items)})
}

// start is what m has when it opens.
func (m *Menu) start(gtx layout.Context, th *Theme) {
	if o := th.l.open; o != nil && o != m && o.loose {
		o.Open, o.loose = false, false
	}
	th.l.open, m.since, m.typed, m.glide = m, gtx.Now, "", glide{}
	m.hl, m.over = -1, spot{level: -1}
	m.closeSubs(0)
}

// MenuOpen says whether a menu is open, or the list of a field or a Search, which
// takes Esc.
func (th *Theme) MenuOpen() bool { return th.l.lists || th.l.open != nil && th.l.open.Open }

// closed gives the keys back after m closed.
func (th *Theme) closed(gtx layout.Context, m *Menu) {
	if th.l.open == m {
		th.l.open = nil
	}
	m.shut = true
	if m.loose { // it never had them
		m.loose = false
		return
	}
	th.giveBack(gtx, m.back)
}

// menuPopup draws an open menu's items next to its button of size d, which has
// an icon or not.
func (th *Theme) menuPopup(gtx layout.Context, m *Menu, d layout.Dimensions, items []MenuItem, up, icon bool) {
	m.size = d.Size
	if !m.Open {
		return
	}
	items = bared(items)
	m.list.Axis = layout.Vertical
	macro := op.Record(gtx.Ops)
	if !m.loose {
		th.menuScrim(gtx, m)
	}
	pm := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(menuWide), gtx.Dp(menuHigh))}
	over := m.overItem(items)
	least := gtx.Dp(menuLeast)
	if over >= 0 { // it covers its button
		least = d.Size.X + gtx.Dp(menuMark())
	}
	g.Constraints.Max.X = th.menuWidth(g, items, least, m.long(items))
	body := menuBody(items)
	card := func(gtx layout.Context) layout.Dimensions {
		return th.popup(gtx, func(gtx layout.Context) layout.Dimensions {
			return th.menuKids(gtx, m, items, body)
		})
	}
	pd := m.glide.draw(g, th, func(size image.Point) image.Point {
		x, y := th.menuAt(gtx, m, d, layout.Dimensions{Size: size}, up)
		return m.org.Add(image.Pt(x, y))
	}, card, func(gtx layout.Context) layout.Dimensions { return Appear(gtx, m.since, card) })
	panel := pm.Stop()
	x, y := th.menuAt(gtx, m, d, pd, up)
	if over >= 0 {
		x, y = th.menuOver(gtx, m, d, pd, icon, m.listTop(m.shown(items, body), over), m.high[over].row)
	}
	func() {
		defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
		area := clip.Rect{Max: pd.Size}.Push(gtx.Ops)
		event.Op(gtx.Ops, m) // the menu takes the keys
		area.Pop()           // before the panel, whose shadow goes past it
		panel.Add(gtx.Ops)
	}()
	m.box = image.Rectangle{Max: pd.Size}.Add(image.Pt(x, y))
	th.menuSubs(gtx, m, items, m.box)
	op.Defer(gtx.Ops, macro.Stop())
}

// overItem is the item a Field opens over: the Checked one, or -1 where there
// are several, or a search box over them.
func (m *Menu) overItem(items []MenuItem) int {
	if !m.Field || len(items) >= searchFrom || slices.ContainsFunc(items, func(it MenuItem) bool { return it.Stay || it.Foot }) {
		return -1
	}
	return slices.IndexFunc(items, func(it MenuItem) bool { return it.Checked })
}

// menuOver is where a menu is whose row, high and top under its first, lies
// over the button of size d, text on text.
func (th *Theme) menuOver(gtx layout.Context, m *Menu, d, pd layout.Dimensions, icon bool, top, high int) (x, y int) {
	text := gtx.Dp(SpaceL)
	if icon {
		text += gtx.Dp(icon16 + SpaceXS)
	}
	x = text - gtx.Dp(SpaceSNudge) - gtx.Dp(SpaceMNudge) - gtx.Dp(menuMark())
	y = (d.Size.Y-high)/2 - gtx.Dp(SpaceSNudge) - top
	if m.placed {
		x, y = th.place(gtx, m.org, x, y, y, pd.Size)
	}
	return x, y
}

// menuWidth is the widest a menu may be, or for a short one what its widest
// row takes, and least at the least.
func (th *Theme) menuWidth(gtx layout.Context, items []MenuItem, least int, long bool) int {
	if long || slices.ContainsFunc(items, func(it MenuItem) bool { return it.Seg != nil }) {
		return gtx.Constraints.Max.X
	}
	defer op.Record(gtx.Ops).Stop() // only measured
	w, high := least, 0
	for _, it := range items {
		d := tall(ControlHeight, menuIn(it), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx, th.menuRow(new(widget.Clickable), it, th.Fg1, layout.Rigid)...)
		})(gtx)
		w = max(w, d.Size.X+gtx.Dp(2*SpaceSNudge))
		high += d.Size.Y
	}
	if high > gtx.Constraints.Max.Y { // it scrolls
		w += gtx.Dp(thumbLane)
	}
	return min(w, gtx.Constraints.Max.X)
}

func (th *Theme) menuAt(gtx layout.Context, m *Menu, d, pd layout.Dimensions, up bool) (x, y int) {
	gap := gtx.Dp(SpaceXS)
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
	if m.Beside {
		var flipX int
		x, flipX, y, flipY = d.Size.X+gap, -pd.Size.X-gap, 0, 0
		if m.Right {
			x, flipX = flipX, x
		}
		if m.placed && !th.across(gtx, m.org.X+x, pd.Size.X) && th.across(gtx, m.org.X+flipX, pd.Size.X) {
			x = flipX
		}
	}
	if m.placed {
		x, y = th.place(gtx, m.org, x, y, flipY, pd.Size)
	}
	return x, y
}

func (th *Theme) menuScrim(gtx layout.Context, m *Menu) { everywhere(gtx, &m.scrim) }

// everywhere takes the clicks on all of the window, from wherever it is laid
// out.
func everywhere(gtx layout.Context, c *widget.Clickable) {
	defer op.Offset(image.Pt(-8000, -8000)).Push(gtx.Ops).Pop()
	g := gtx
	g.Constraints = layout.Exact(image.Pt(16000, 16000))
	c.Layout(g, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} })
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
	m.high = make([]rowHigh, len(items))
	open, over := -1, 0 // over is how high the search box is
	if len(m.subs) > 0 {
		open = m.subs[0].of
	}
	list := func(gtx layout.Context) layout.Dimensions { return th.menuList(gtx, m, items, vis, open) }
	if body == len(items) && !m.long(items) {
		d := list(gtx)
		m.top = m.listTop(vis, open)
		return d
	}
	var kids []layout.FlexChild
	if m.long(items) { // a long menu: a search box over its rows
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d := th.menuSearch(m)(gtx)
			over = d.Size.Y
			return d
		}))
	}
	kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		if !m.long(items) { // no taller than its rows
			gtx.Constraints.Min.Y = 0
		}
		return list(gtx)
	}))
	if body < len(items) {
		kids = append(kids, layout.Rigid(th.menuLine))
	}
	for i := body; i < len(items); i++ {
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if items[i].Seg != nil {
				d := th.menuSeg(gtx, m, items[i])
				m.high[i] = rowHigh{d.Size.Y, d.Size.Y}
				return d
			}
			return th.menuLined(gtx, &m.items[i], items[i], i == m.hl || i == open, false, &m.high[i])
		}))
	}
	d := layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	if open >= body { // from the end
		m.top = d.Size.Y - topOf(m.high, open, len(items))
	} else {
		m.top = over + m.listTop(vis, open)
	}
	return d
}

// listTop is how far the item open is under the top of the rows in view.
func (m *Menu) listTop(vis []int, open int) int {
	at := slices.Index(vis, open)
	if at < 0 {
		return 0
	}
	high := make([]rowHigh, len(vis))
	for i, v := range vis {
		high[i] = m.high[v]
	}
	return max(topOf(high, m.list.Position.First, at)-m.list.Position.Offset, 0)
}

func (th *Theme) menuLine(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: SpaceXS, Bottom: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) })
}

// menuSeg is the row of choices of an item with a Seg.
func (th *Theme) menuSeg(gtx layout.Context, m *Menu, it MenuItem) layout.Dimensions {
	bs := make([]*widget.Clickable, len(it.Seg))
	for j := range bs {
		bs[j] = &m.segs[j]
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Inset{Top: SpaceXXS, Bottom: SpaceSNudge, Left: SpaceS, Right: SpaceS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return th.SegmentedFill(gtx, bs, it.Seg, nil, it.SegOn)
	})
}

func (th *Theme) menuList(gtx layout.Context, m *Menu, items []MenuItem, vis []int, open int) layout.Dimensions {
	if len(vis) == 0 {
		none := "No match"
		if len(items) > 0 && m.search.Text() == "" { // a heading alone says why
			none = items[0].Label
		}
		return layout.Inset{Top: SpaceSNudge, Bottom: SpaceSNudge, Left: SpaceM}.Layout(gtx, th.Line(Body, th.Fg3, none).Layout)
	}
	if m.list.Position.First >= len(vis) { // a narrower search
		m.list.Position = layout.Position{}
	}
	d := th.rowList(gtx, &m.list.List, len(vis), thumbLane, func(gtx layout.Context, i int) layout.Dimensions {
		v := vis[i]
		return th.menuLined(gtx, &m.items[v], items[v], v == m.hl || v == open, i > 0, &m.high[v])
	})
	th.scrollThumb(gtx, &m.list.List, len(vis), d.Size)
	return d
}

func (th *Theme) menuSearch(m *Menu) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Inset{Bottom: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return Panel(gtx, th.Bg1, th.Stroke2, RadiusM, layout.Inset{}, tall(ControlHeight, layout.Inset{Left: SpaceMNudge, Right: SpaceMNudge}, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Right: SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "search", icon14, th.Fg3) })
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						e := th.Editor(&m.search, "Search")
						e.TextSize = List
						return e.Layout(gtx)
					}))
			}))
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
			m.org, m.placed = th.l.ptr.Sub(image.Pt(0, m.click.Y)), true
			th.opened(gtx, &m.Menu, items())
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
	th.menuPopup(gtx, &m.Menu, layout.Dimensions{Size: image.Pt(0, m.click.Y-gtx.Dp(SpaceXS))}, its, false, false)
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
	h := max(size.Y*size.Y/p.Length, gtx.Dp(thumbLeast))
	y := min(max(scrolled*size.Y/p.Length, 0), size.Y-h)
	w := gtx.Dp(thumbThin)
	r := image.Rect(size.X-w-gtx.Dp(1), y, size.X-gtx.Dp(1), y+h)
	paint.FillShape(gtx.Ops, th.Stroke1, shape(gtx, r, w/2))
}

func (th *Theme) popup(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return th.Float(gtx, Clear, layout.UniformInset(SpaceSNudge), w)
}

// Float is a card that floats over the window: w on frosted glass, tinted
// unless Clear.
func (th *Theme) Float(gtx layout.Context, tint color.NRGBA, in layout.Inset, w layout.Widget) layout.Dimensions {
	defer th.inCard()()
	bar := th.l.bar
	th.l.bar = barIn{} // what opens from a Toolbar is not in it
	within := th.l.within
	th.l.within = nil
	glides := th.l.morph
	th.l.morph = nil
	m := op.Record(gtx.Ops)
	d := in.Layout(gtx, w)
	call := m.Stop()
	th.l.bar, th.l.within = bar, within
	if glides != nil {
		glides.drawIn(gtx, th, d.Size, call)
		return d
	}
	th.Frost(gtx, d.Size, RadiusL)
	Fill(gtx, d.Size, RadiusL, tint)
	call.Add(gtx.Ops)
	return d
}

func (th *Theme) menuItem(gtx layout.Context, c *widget.Clickable, it MenuItem, hl bool) layout.Dimensions {
	if it.Heading {
		return layout.Inset{Top: SpaceS, Bottom: SpaceXS, Left: SpaceMNudge}.Layout(gtx, th.Strong(Caption, th.Fg3, it.Label).Layout)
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
		return Panel(gtx, bg, transparent, RadiusM, layout.Inset{}, tall(ControlHeight, menuIn(it), func(gtx layout.Context) layout.Dimensions {
			flex := func(w layout.Widget) layout.FlexChild { return layout.Flexed(1, w) }
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, th.menuRow(c, it, fg, flex)...)
		}))
	})
}

// menuIn is the room around what a row has.
func menuIn(it MenuItem) layout.Inset {
	in := layout.Inset{Left: SpaceMNudge, Right: SpaceMNudge}
	if it.Hint != "" && !it.beside {
		in.Top, in.Bottom = SpaceS, SpaceS
	}
	return in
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
	size := image.Pt(gtx.Dp(menuMark()), gtx.Dp(icon16))
	if it.Checked {
		Icon(gtx, "checkmark", icon16, th.BrandFg)
	} else if it.Icon != "" {
		Icon(gtx, it.Icon, icon16, fg)
	}
	return layout.Dimensions{Size: size}
}

func (th *Theme) menuText(gtx layout.Context, it MenuItem, fg color.NRGBA) layout.Dimensions {
	name := th.Line(Body, fg, it.Label).Layout
	if it.within != "" {
		name = func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx, layout.Rigid(th.Line(Body, th.Fg3, it.within).Layout), layout.Rigid(th.Line(Body, fg, it.Label).Layout))
		}
	}
	if it.beside {
		return layout.Flex{Alignment: layout.Baseline, Gap: gtx.Dp(SpaceS)}.Layout(gtx,
			layout.Rigid(name),
			layout.Rigid(th.Line(Body, th.Fg3, it.Hint).Layout))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(name),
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
	return layout.Inset{Left: SpaceL}.Layout(gtx, th.Line(Caption, th.Fg3, it.Key).Layout)
}

func (th *Theme) menuEnd(gtx layout.Context, c *widget.Clickable, it MenuItem) layout.Dimensions {
	if it.End != "" {
		ic := th.Fg3
		if c.Hovered() {
			ic = th.Fg1
		}
		return layout.Inset{Left: SpaceM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, it.End, icon16, ic) })
	}
	if len(it.Sub) == 0 {
		return layout.Dimensions{}
	}
	return Icon(gtx, "chevron_right", icon16, th.Fg3)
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
		y = -d.Size.Y - gtx.Dp(SpaceXS)
	}
	func() {
		defer op.Offset(image.Pt(0, y)).Push(gtx.Ops).Pop()
		panel.Add(gtx.Ops)
	}()
	op.Defer(gtx.Ops, macro.Stop())
}
