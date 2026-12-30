package rime

import (
	"fmt"
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget"
)

// menubarTest is a window with a button and a Menubar under it, and what was
// picked last, as "Edit/Cut".
type menubarTest struct {
	*window
	b      Menubar
	before widget.Clickable
	picked string
}

func newMenubarTest() *menubarTest {
	mt := new(menubarTest)
	th := New(true, NewShaper(), Accent{})
	many := []MenuItem{{Label: "Left", Off: true}}
	for i := range 14 { // so many that another menu has a search box
		many = append(many, MenuItem{Label: fmt.Sprint("Row ", i)})
	}
	all := []MenubarMenu{
		{"File", []MenuItem{{Label: "New"}, {Label: "Recent", Sub: []MenuItem{{Label: "a.go"}, {Label: "b.go"}}}, {Label: "Quit"}}},
		{"Edit", []MenuItem{{Label: "Undo", Off: true}, {Label: "Cut"}, {Label: "Paste"}}},
		{"View", many},
	}
	mt.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &mt.before, Standard, "", "Before") }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				d, menu, item := th.Menubar(gtx, &mt.b, all)
				if menu >= 0 {
					mt.picked = all[menu].Label + "/" + all[menu].Items[item].Label
					if sub := all[menu].Items[item].Sub; sub != nil {
						mt.picked += "/" + sub[mt.b.SubPath[0]].Label
					}
				}
				return d
			}))
	}}
	mt.frame()
	mt.frame()
	return mt
}

// at is the middle of a title.
func (mt *menubarTest) at(i int) f32.Point {
	x := 0
	for _, w := range mt.b.sizes[:i] {
		x += w + int(SpaceXS)
	}
	if mt.b.Upright {
		return f32.Pt(float32(SpaceL), float32(int(ControlHeight)+x+mt.b.sizes[i]/2))
	}
	return f32.Pt(float32(x+mt.b.sizes[i]/2), float32(ControlHeight+SmallHeight/2))
}

func (mt *menubarTest) click(i int) {
	mt.move(mt.at(i))
	mt.press(mt.at(i))
	mt.frame()
}

func (mt *menubarTest) move(at f32.Point) {
	mt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at})
	for range 3 {
		mt.frame()
	}
}

// open is the menus that are open, and hl the item with the keys in the last.
func (mt *menubarTest) open() (open string, hl int) {
	hl = -1
	for i := range mt.b.menus {
		if mt.b.menus[i].Open {
			open, hl = open+[]string{"File", "Edit", "View"}[i], mt.b.menus[i].hl
		}
	}
	return open, hl
}

func TestMenubar(t *testing.T) {
	const down, up, left, right, enter, esc = key.NameDownArrow, key.NameUpArrow, key.NameLeftArrow, key.NameRightArrow, key.NameReturn, key.NameEscape
	click := func(i int) func(*menubarTest) { return func(mt *menubarTest) { mt.click(i) } }
	move := func(i int) func(*menubarTest) { return func(mt *menubarTest) { mt.move(mt.at(i)) } }
	focus := func(i int) func(*menubarTest) {
		return func(mt *menubarTest) {
			mt.r.Source().Execute(key.FocusCmd{Tag: &mt.b.menus[i].button})
			mt.frame()
			mt.frame()
		}
	}
	for _, tt := range []struct {
		id     string
		do     []any // a func, or keys
		open   string
		hl     int
		picked string
		title  int // the one with the keys, -1 for none
	}{
		{"a click opens", []any{click(0)}, "File", -1, "", -1},
		{"the pointer on a title opens nothing", []any{move(1)}, "", -1, "", -1},
		{"and goes on from an open one", []any{click(0), move(1)}, "Edit", -1, "", -1},
		{"and back", []any{click(0), move(2), move(0)}, "File", -1, "", -1},
		{"a click on the open one closes", []any{click(0), move(1), click(1)}, "", -1, "", -1},
		{"Down opens at the first that can be picked", []any{focus(1), down}, "Edit", 1, "", -1},
		{"Up opens at the last", []any{focus(1), up}, "Edit", 2, "", -1},
		{"Enter opens too", []any{focus(1), func(mt *menubarTest) { mt.pressed(enter); mt.frame() }}, "Edit", 1, "", -1},
		{"Right goes to the next menu", []any{focus(0), down, right}, "Edit", 1, "", -1},
		{"and around", []any{focus(0), down, right, right, right}, "File", 0, "", -1},
		{"Left goes around", []any{focus(0), down, left}, "View", 1, "", -1},
		{"on from a long menu", []any{focus(2), down, left}, "Edit", 1, "", -1},
		{"with the pointer on another title", []any{click(0), right, right}, "View", 1, "", -1},
		{"Right opens a sub menu first", []any{focus(0), down, down, right}, "File", 1, "", -1},
		{"and goes on from in it", []any{focus(0), down, down, right, right}, "Edit", 1, "", -1},
		{"Left closes the sub menu", []any{focus(0), down, down, right, left}, "File", 1, "", -1},
		{"Enter picks", []any{focus(0), down, right, enter}, "", -1, "Edit/Cut", 1},
		{"Enter picks in a sub menu", []any{focus(0), down, down, right, down, enter}, "", -1, "File/Recent/b.go", 0},
		{"Esc gives the keys to the title", []any{focus(0), down, right, esc}, "", -1, "", 1},
		{"Left and Right with all closed", []any{focus(0), right, right}, "", -1, "", 2},
	} {
		t.Run(tt.id, func(t *testing.T) {
			mt := newMenubarTest()
			for _, x := range tt.do {
				switch x := x.(type) {
				case func(*menubarTest):
					x(mt)
				case key.Name:
					mt.keys(x)
					mt.frame()
					mt.frame()
				}
			}
			title := -1
			for i := range mt.b.menus {
				if mt.r.Source().Focused(&mt.b.menus[i].button) {
					title = i
				}
			}
			if open, hl := mt.open(); open != tt.open || hl != tt.hl || mt.picked != tt.picked || title != tt.title {
				t.Errorf("open %q at %d, picked %q, keys on title %d; want %q at %d, %q, %d", open, hl, mt.picked, title, tt.open, tt.hl, tt.picked, tt.title)
			}
		})
	}
}

// A menu opens under its own title, also when it was gone on to.
func TestMenubarPlaces(t *testing.T) {
	for i := range 3 {
		direct, on := newMenubarTest(), newMenubarTest()
		direct.click(i)
		on.click((i + 1) % 3)
		on.move(on.at(i))
		a, b := &direct.b.menus[i], &on.b.menus[i]
		if want := int(direct.at(i).X) - direct.b.sizes[i]/2; a.org.X != want || a.org != b.org || a.box != b.box {
			t.Errorf("menu %d opens at %v with %v, and gone on to at %v with %v; its title is at %d", i, a.org, a.box, b.org, b.box, want)
		}
	}
}

// In one that is Upright the menus are beside the titles, and the arrow keys are
// turned. F10 goes to the first title, and back.
func TestMenubarOptions(t *testing.T) {
	const down, up, left, right, enter, esc, f10 = key.NameDownArrow, key.NameUpArrow, key.NameLeftArrow, key.NameRightArrow, key.NameReturn, key.NameEscape, key.NameF10
	upright, withF10 := Menubar{Upright: true}, Menubar{F10: true}
	click := func(i int) func(*menubarTest) { return func(mt *menubarTest) { mt.click(i) } }
	move := func(i int) func(*menubarTest) { return func(mt *menubarTest) { mt.move(mt.at(i)) } }
	focus := func(i int) func(*menubarTest) {
		return func(mt *menubarTest) {
			tag := &mt.before
			if i >= 0 {
				tag = &mt.b.menus[i].button
			}
			mt.r.Source().Execute(key.FocusCmd{Tag: tag})
			mt.frame()
			mt.frame()
		}
	}
	for _, tt := range []struct {
		id     string
		b      Menubar
		do     []any // a func, or keys
		open   string
		picked string
		keys   string // the title with the keys, "before", or "" for neither
	}{
		{"upright: Right opens, Enter picks", upright, []any{focus(1), right, enter}, "", "Edit/Cut", "Edit"},
		{"upright: Down goes to the next title", upright, []any{focus(0), down}, "", "", "Edit"},
		{"upright: Left closes", upright, []any{focus(1), right, left}, "", "", "Edit"},
		{"upright: Right stays in a menu", upright, []any{focus(1), right, right}, "Edit", "", ""},
		{"upright: a pick in a sub menu", upright, []any{focus(0), right, down, right, down, enter}, "", "File/Recent/b.go", "File"},
		{"upright: Left closes the sub menu first", upright, []any{focus(0), right, down, right, left}, "File", "", ""},
		{"upright: a click", upright, []any{click(1)}, "Edit", "", ""},
		{"upright: the pointer goes on", upright, []any{click(0), move(2)}, "View", "", ""},

		{"F10 goes to the first title", withF10, []any{focus(-1), f10}, "", "", "File"},
		{"F10 goes back", withF10, []any{focus(-1), f10, right, f10}, "", "", "before"},
		{"Esc goes back", withF10, []any{focus(-1), f10, right, esc}, "", "", "before"},
		{"also after a menu", withF10, []any{focus(-1), f10, down, esc, esc}, "", "", "before"},
		{"back to nothing", withF10, []any{f10, esc}, "", "", ""},
		{"again", withF10, []any{f10, esc, f10}, "", "", "File"},
		{"not from a title it did not go to", withF10, []any{focus(1), f10, esc}, "", "", "Edit"},
		{"nor after the keys were elsewhere", withF10, []any{f10, focus(-1), focus(1), esc}, "", "", "Edit"},
		{"not asked for", Menubar{}, []any{focus(-1), f10}, "", "", "before"},

		{"Esc closes the sub menu", Menubar{}, []any{focus(0), down, down, right, esc}, "File", "", ""},
		{"EscAll closes all", Menubar{EscAll: true}, []any{focus(0), down, down, right, esc}, "", "", "File"},
		{"EscAll: Left closes the sub menu", Menubar{EscAll: true}, []any{focus(0), down, down, right, left}, "File", "", ""},
	} {
		t.Run(tt.id, func(t *testing.T) {
			mt := newMenubarTest()
			mt.b.Upright, mt.b.F10, mt.b.EscAll = tt.b.Upright, tt.b.F10, tt.b.EscAll
			mt.frame()
			mt.frame()
			for _, x := range tt.do {
				switch x := x.(type) {
				case func(*menubarTest):
					x(mt)
				case key.Name:
					mt.keys(x)
					mt.frame()
					mt.frame()
				}
			}
			keys := ""
			if mt.r.Source().Focused(&mt.before) {
				keys = "before"
			}
			for i := range mt.b.menus {
				if mt.r.Source().Focused(&mt.b.menus[i].button) {
					keys = []string{"File", "Edit", "View"}[i]
				}
			}
			if open, _ := mt.open(); open != tt.open || mt.picked != tt.picked || keys != tt.keys {
				t.Errorf("open %q, picked %q, keys on %q; want %q, %q, %q", open, mt.picked, keys, tt.open, tt.picked, tt.keys)
			}
		})
	}

	mt := newMenubarTest()
	mt.b.F10 = true
	d := &Dialog{Open: true}
	w := mt.w
	mt.w = func(gtx layout.Context) layout.Dimensions {
		size := w(gtx)
		mt.th.Dialog(gtx, d, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} })
		return size
	}
	for range 3 {
		mt.frame()
	}
	mt.keys(f10)
	mt.frame()
	if mt.r.Source().Focused(&mt.b.menus[0].button) {
		t.Error("F10 goes to a title behind a dialog")
	}

	mt = newMenubarTest()
	mt.b.Upright = true
	mt.frame()
	mt.click(0)
	file := mt.b.menus[0].size.X
	mt.move(mt.at(1))
	if m := &mt.b.menus[1]; m.size.X != file || m.box.Min != image.Pt(file+int(SpaceXS), 0) || m.org != image.Pt(0, int(ControlHeight)+mt.b.sizes[0]+int(SpaceXS)) {
		t.Errorf("Edit is %d wide and File %d, and its menu is at %v from %v", m.size.X, file, m.box.Min, m.org)
	}
}

// On its way to the menu beside an Upright one, the pointer crosses other titles
// and the menu stays, until it rests on one.
func TestMenubarAim(t *testing.T) {
	for _, tt := range []struct {
		id   string
		way  f32.Point // to the height of the next title
		rest time.Duration
		want string
	}{
		{"toward the menu", f32.Pt(1, 1), 0, "File"},
		{"and a rest on the way", f32.Pt(1, 1), hoverDelay, "Edit"},
		{"down", f32.Pt(0, 1), 0, "Edit"},
	} {
		mt := newMenubarTest()
		mt.b.Upright, mt.now = true, time.Unix(1000, 0)
		mt.frame()
		mt.click(0)
		at := mt.at(0)
		step := tt.way.Mul((mt.at(1).Y - at.Y) / 6)
		for range 6 {
			at = at.Add(step)
			mt.move(at)
		}
		mt.now = mt.now.Add(tt.rest)
		mt.frame()
		if open, _ := mt.open(); open != tt.want {
			t.Errorf("%s: %q is open, want %q", tt.id, open, tt.want)
		}
	}
}
