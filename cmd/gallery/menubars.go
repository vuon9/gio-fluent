package main

import (
	"time"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// menubar is the state of the menu bar: what its View menu has set.
type menubar struct {
	bar     rime.Menubar // F10 goes to it
	tall    rime.Menubar // from the top down
	side    bool
	zoom    int
	compact bool
}

// menubarRow is a menu bar as an app has it at the top of its window, or one at a
// side of it. Both are for the same menus.
func (g *gallery) menubarRow(name string, bar *rime.Menubar, upright bool) row {
	th, b := g.th, &g.menubar
	tick := func(label, key string, on bool) rime.MenuItem {
		return rime.MenuItem{Label: label, Key: key, Checked: on}
	}
	all := []rime.MenubarMenu{
		{Label: "File", Items: []rime.MenuItem{
			{Label: "New file", Key: "Cmd-N"}, {Label: "Open...", Key: "Cmd-O"},
			{Label: "Open recent", Sub: []rime.MenuItem{{Label: "signin.go"}, {Label: "server.go"}, {Label: "notes.md"}}},
			{Label: "Save", Key: "Cmd-S", Line: true}, {Label: "Save as..."}, {Label: "Close window", Words: "quit", Key: "Cmd-W", Line: true}}},
		{Label: "Edit", Items: []rime.MenuItem{
			{Label: "Undo", Key: "Cmd-Z"}, {Label: "Redo", Key: "Shift-Cmd-Z", Off: true},
			{Label: "Cut", Key: "Cmd-X", Line: true}, {Label: "Copy", Key: "Cmd-C"}, {Label: "Paste", Key: "Cmd-V"}}},
		{Label: "View", Items: []rime.MenuItem{
			tick("Side column", "", b.side), tick("Compact rows", "", b.compact),
			{Label: "Zoom", Line: true, Sub: []rime.MenuItem{tick("100%", "", b.zoom == 0), tick("125%", "", b.zoom == 1), tick("150%", "", b.zoom == 2)}}}},
		{Label: "Help", Items: []rime.MenuItem{{Label: "Keyboard shortcuts"}, {Label: "About this app"}}},
	}
	bar.Upright, bar.F10 = upright, !upright
	return row{name: name, under: upright, states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
		return rime.Panel(gtx, th.Bg2, th.Stroke2, rime.RadiusL, layout.UniformInset(6), func(gtx layout.Context) layout.Dimensions {
			d, menu, item := th.Menubar(gtx, bar, all)
			switch {
			case menu < 0:
			case menu == 2 && item == 0:
				b.side = !b.side
			case menu == 2 && item == 1:
				b.compact = !b.compact
			case menu == 2:
				b.zoom = bar.SubPath[0]
			default:
				picked := all[menu].Items[item]
				if picked.Sub != nil {
					picked = picked.Sub[bar.SubPath[0]]
				}
				g.toasts.Add(rime.Toast{Text: "You picked " + picked.Label, For: 3 * time.Second})
			}
			return d
		})
	}}}
}
