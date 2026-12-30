package rime

import (
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
)

// Letters, Home, End and Space go through a menu and its sub menus, past what
// is off.
func TestMenuLetters(t *testing.T) {
	const home, end, down, right, space, enter = key.NameHome, key.NameEnd, key.NameDownArrow, key.NameRightArrow, key.NameSpace, key.NameReturn
	items := []MenuItem{{Label: "File", Heading: true}, {Label: "New"}, {Label: "Open"}, {Label: "Open recent"}, {Label: "Options", Off: true}, {Label: "Quit"},
		{Label: "Share", Sub: []MenuItem{{Label: "Mail"}, {Label: "Notes"}, {Label: "Messages"}}}}
	for _, tt := range []struct {
		id     string
		keys   []key.Name
		slow   bool // more than a second between two keys
		picked int
		sub    int
	}{
		{"a letter", []key.Name{"Q", enter}, false, 5, 0},
		{"the same letter goes on, past one that is off", []key.Name{"O", "O", enter}, false, 3, 0},
		{"and around", []key.Name{"O", "O", "O", enter}, false, 2, 0},
		{"more letters, and a space", []key.Name{"O", "P", "E", "N", space, "R", enter}, false, 3, 0},
		{"letters far apart are not one name", []key.Name{"O", "Q", enter}, true, 5, 0},
		{"no such name stays", []key.Name{"Q", "X", enter}, false, 5, 0},
		{"Delete is no letter", []key.Name{"Q", key.NameDeleteBackward, enter}, false, 5, 0},
		{"Home", []key.Name{"Q", home, enter}, false, 1, 0},
		{"End, and Space picks", []key.Name{home, end, key.NameUpArrow, space}, false, 5, 0},
		{"in a sub menu", []key.Name{end, right, "M", enter}, false, 6, 2},
		{"End of a sub menu, and Space", []key.Name{end, right, end, home, down, space}, false, 6, 1},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, m, picked := New(true, NewShaper(), Accent{}), &Menu{Title: "Menu"}, -1
			now := time.Unix(1000, 0)
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				gtx.Now = now
				d, i := th.Menu(gtx, m, "", "", items, false)
				if i >= 0 {
					picked = i
				}
				return d
			}}
			s.frame()
			s.click(t, "Menu")
			for _, k := range tt.keys {
				now = now.Add(100 * time.Millisecond)
				if tt.slow {
					now = now.Add(2 * time.Second)
				}
				s.keys(k)
			}
			if picked != tt.picked || m.SubPicked != tt.sub || m.Open {
				t.Errorf("picked %d, sub %d, open %v; want %d, %d", picked, m.SubPicked, m.Open, tt.picked, tt.sub)
			}
		})
	}
}

// A pick of an item that stays leaves the menu open, so that several can be
// changed, with the keys, a click, and in a sub menu. Nothing moves when the
// last tick goes.
func TestMenuStay(t *testing.T) {
	th, m, on := New(true, NewShaper(), Accent{}), &Menu{Title: "Columns"}, map[int]bool{0: true}
	subs := map[int]bool{}
	items := func() []MenuItem {
		return []MenuItem{{Label: "Owner", Checked: on[0], Stay: true}, {Label: "Cost", Checked: on[1], Stay: true},
			{Label: "Sort", Sub: []MenuItem{{Label: "Up", Checked: subs[0], Stay: true}, {Label: "Down", Checked: subs[1], Stay: true}}}, {Label: "Reset"}}
	}
	picks := 0
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		d, i := th.Menu(gtx, m, "", "", items(), false)
		switch {
		case i == 2:
			subs[m.SubPicked] = !subs[m.SubPicked]
		case i >= 0:
			on[i] = !on[i]
		}
		if i >= 0 {
			picks++
		}
		return d
	}}
	at := func() int {
		for _, n := range s.r.AppendSemantics(nil) {
			if n.Desc.Label == "Cost" {
				return n.Desc.Bounds.Min.X
			}
		}
		return -1
	}
	s.frame()
	s.click(t, "Columns")
	was := at()
	s.keys(key.NameDownArrow, key.NameReturn, key.NameDownArrow, key.NameSpace)
	if on[0] || !on[1] || !m.Open || picks != 2 {
		t.Fatalf("with the keys: %v, %d picks, open %v", on, picks, m.Open)
	}
	s.clickText(t, "Cost")
	if on[1] || !m.Open {
		t.Fatalf("with a click: %v, open %v", on, m.Open)
	}
	if now := at(); now != was {
		t.Errorf("a name went from %d to %d when no tick was left", was, now)
	}
	s.keys(key.NameDownArrow, key.NameRightArrow, key.NameReturn, key.NameDownArrow, key.NameReturn)
	if !subs[0] || !subs[1] || !m.Open || len(m.subs) != 1 {
		t.Fatalf("in a sub menu: %v, open %v, %d sub menus", subs, m.Open, len(m.subs))
	}
	s.keys(key.NameLeftArrow, "R", key.NameReturn)
	if m.Open || picks != 6 {
		t.Errorf("an item that does not stay left it open: %v, %d picks", m.Open, picks)
	}
}
