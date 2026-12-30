package rime

import (
	"image"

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

	bar   Toolbar
	menus []Menu
	sizes []int       // how wide the titles are
	ptr   image.Point // the pointer in the last frame
}

// MenubarMenu is one menu of a Menubar.
type MenubarMenu struct {
	Label string
	Items []MenuItem
}

// Menubar lays out b with all in it. It returns the menu and its item that were
// picked, or -1 for both.
func (th *Theme) Menubar(gtx layout.Context, b *Menubar, all []MenubarMenu) (d layout.Dimensions, menu, item int) {
	b.bar.Title = "Menu bar"
	for len(b.menus) < len(all) {
		b.menus, b.sizes = append(b.menus, Menu{Bare: true, bar: true}), append(b.sizes, 0)
	}
	b.goOn(gtx, th, all)
	menu, item = -1, -1
	ws := make([]layout.Widget, len(all))
	for i, in := range all {
		ws[i] = func(gtx layout.Context) layout.Dimensions {
			m := &b.menus[i]
			d, picked := th.Menu(gtx, m, "", in.Label, in.Items, false)
			if b.sizes[i] = d.Size.X; picked >= 0 {
				menu, item, b.SubPath = i, picked, m.SubPath
			}
			return d
		}
	}
	return th.Toolbar(gtx, &b.bar, ws...), menu, item
}

// goOn opens the menu that the pointer or the keys went to from the open one.
func (b *Menubar) goOn(gtx layout.Context, th *Theme, all []MenubarMenu) {
	moved := th.l.ptr != b.ptr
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
	at := was.org.Sub(image.Pt(b.left(gtx, from), 0)) // the bar's place in the window
	if keys {
		to = (from + was.step + len(all)) % len(all)
		was.step = 0
	} else if moved { // else it only rests there, while the keys go on
		for i := range all {
			if th.l.ptr.In(image.Rect(0, 0, b.sizes[i], was.size.Y).Add(at).Add(image.Pt(b.left(gtx, i), 0))) {
				to = i
			}
		}
	}
	if to == from {
		return
	}
	m, items := &b.menus[to], all[to].Items
	th.opened(gtx, m, image.Point{}, items)
	m.Open, m.step = true, 0
	m.org = at.Add(image.Pt(b.left(gtx, to), 0))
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

// left is where a title starts in the bar.
func (b *Menubar) left(gtx layout.Context, i int) int {
	x := i * gtx.Dp(SpaceXS)
	for _, w := range b.sizes[:i] {
		x += w
	}
	return x
}

// barKeys opens a closed menu of a Menubar with Down, or with Up at its last
// item.
func (m *Menu) barKeys(gtx layout.Context, th *Theme, items []MenuItem) {
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &m.button, Name: key.NameDownArrow}, key.Filter{Focus: &m.button, Name: key.NameUpArrow})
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
