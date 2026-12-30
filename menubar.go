package rime

import (
	"image"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
)

// Menubar is the menus of an app in a row in its window: File, Edit, View. While
// one is open, the pointer on the next title opens that one, and so do Left and
// Right.
//
// It is one stop for Tab. There Left and Right go through the titles, and Down,
// Enter and Space open a menu.
type Menubar struct {
	SubPath []int // the picks in sub menus, as in Menu
	Upright bool  // from the top down. The menus open beside the titles, with Right, and Left closes them
	EscAll  bool  // as in Menu
	F10     bool  // F10 goes to the first title from anywhere in the window, and F10 or Esc there goes back

	bar   Toolbar
	menus []Menu
	sizes []int       // how wide the titles are, or how high when it is Upright
	went  bool        // F10 went to the titles
	back  event.Tag   // from what, or nil
	ptr   image.Point // the pointer in the last frame
	aimed time.Time   // when it last went toward the open menu, over a title of an Upright one
}

// MenubarMenu is one menu of a Menubar.
type MenubarMenu struct {
	Label string
	Items []MenuItem
}

// Menubar lays out b with all in it. It returns the menu and its item that were
// picked, or -1 for both.
func (th *Theme) Menubar(gtx layout.Context, b *Menubar, all []MenubarMenu) (d layout.Dimensions, menu, item int) {
	b.bar.Title, b.bar.Upright = "Menu bar", b.Upright
	for len(b.menus) < len(all) {
		b.menus, b.sizes = append(b.menus, Menu{Bare: true, bar: true}), append(b.sizes, 0)
	}
	b.goOn(gtx, th, all)
	b.f10(gtx, th, len(all))
	wide := 0
	if b.Upright {
		for _, in := range all {
			wide = max(wide, widthOf(gtx, func(gtx layout.Context) layout.Dimensions {
				d, _ := th.Menu(gtx, &Menu{Bare: true, bar: true}, "", in.Label, nil, false)
				return d
			}))
		}
	}
	menu, item = -1, -1
	ws := make([]layout.Widget, len(all))
	for i, in := range all {
		ws[i] = func(gtx layout.Context) layout.Dimensions {
			m := &b.menus[i]
			m.Beside, m.EscAll, m.wide = b.Upright, b.EscAll, wide
			d, picked := th.Menu(gtx, m, "", in.Label, in.Items, false)
			if b.sizes[i] = d.Size.X; b.Upright {
				b.sizes[i] = d.Size.Y
			}
			if picked >= 0 {
				menu, item, b.SubPath = i, picked, m.SubPath
			}
			return d
		}
	}
	return th.Toolbar(gtx, &b.bar, ws...), menu, item
}

// goOn opens the menu that the pointer or the keys went to from the open one.
func (b *Menubar) goOn(gtx layout.Context, th *Theme, all []MenubarMenu) {
	ptr := b.ptr
	moved := th.l.ptr != ptr
	b.ptr = th.l.ptr
	from := -1
	for i := range all {
		if b.menus[i].Open {
			from = i
		}
	}
	if from < 0 {
		return
	}
	was := &b.menus[from]
	to, keys := from, was.step != 0
	at := was.org.Sub(b.start(gtx, from)) // the bar's place in the window
	if keys {
		to = (from + was.step + len(all)) % len(all)
		was.step = 0
	} else if moved || !b.aimed.IsZero() { // else it only rests there, while the keys go on
		for i := range all {
			size := image.Pt(b.sizes[i], was.size.Y)
			if b.Upright {
				size = image.Pt(was.size.X, b.sizes[i])
			}
			if th.l.ptr.In(image.Rectangle{Max: size}.Add(at).Add(b.start(gtx, i))) {
				to = i
			}
		}
		if moved {
			b.aimed = time.Time{}
			if b.Upright && to != from && aims(ptr, th.l.ptr, was.box.Add(was.org)) {
				b.aimed = gtx.Now
			}
		}
		if at := b.aimed.Add(th.Waits.menu()); gtx.Now.Before(at) {
			gtx.Execute(op.InvalidateCmd{At: at})
			return
		}
		b.aimed = time.Time{}
	}
	if to == from {
		return
	}
	m, items := &b.menus[to], all[to].Items
	th.opened(gtx, m, image.Point{}, items)
	m.Open, m.step = true, 0
	m.org = at.Add(b.start(gtx, to))
	m.since = gtx.Now.Add(-appearFor) // the bar is open already
	m.glide = glide{was.box.Add(was.org), gtx.Now}
	if m.back == event.Tag(&was.button) {
		m.back = &m.button
	}
	if keys {
		m.toEnd(items, false)
	}
	gtx.Execute(op.InvalidateCmd{})
}

// start is where a title is in the bar.
func (b *Menubar) start(gtx layout.Context, i int) image.Point {
	at := i * gtx.Dp(SpaceXS)
	for _, long := range b.sizes[:i] {
		at += long
	}
	if b.Upright {
		return image.Pt(0, at)
	}
	return image.Pt(at, 0)
}

// f10 takes F10, and Esc at a title that it went to.
func (b *Menubar) f10(gtx layout.Context, th *Theme, n int) {
	if !b.F10 || n == 0 || th.l.top != nil || th.MenuOpen() {
		return
	}
	filters, there := []event.Filter{key.Filter{Name: key.NameF10}}, false
	for i := range n {
		if title := &b.menus[i].button; gtx.Focused(title) {
			there = true
			if b.went {
				filters = append(filters, key.Filter{Focus: title, Name: key.NameEscape})
			}
		}
	}
	b.went = b.went && there
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		switch {
		case !ok || e.State != key.Press || there && !b.went:
		case there:
			b.went = false
			th.giveBack(gtx, b.back)
		default:
			b.went, b.back = true, th.had(gtx)
			gtx.Execute(key.FocusCmd{Tag: &b.menus[0].button})
		}
	}
}

// barKeys opens a closed menu of a Menubar with Down, or with Up at its last
// item. In one that is Upright it is Right.
func (m *Menu) barKeys(gtx layout.Context, th *Theme, items []MenuItem) {
	filters := []event.Filter{key.Filter{Focus: &m.button, Name: key.NameDownArrow}, key.Filter{Focus: &m.button, Name: key.NameUpArrow}}
	if m.Beside {
		filters = []event.Filter{key.Filter{Focus: &m.button, Name: key.NameRightArrow}}
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			m.Open = true
			th.opened(gtx, m, m.at, items)
			m.toEnd(items, e.Name == key.NameUpArrow)
			return
		}
	}
}
