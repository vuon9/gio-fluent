package rime

import (
	"image"
	"slices"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
)

// menuTest is a window with a menu and a field, whose clock the test moves.
type menuTest struct {
	*window
	m      *Menu
	field  Field
	now    time.Time
	picked int
	path   []int
}

func newMenuTest(m *Menu, items []MenuItem) *menuTest {
	th := New(true, NewShaper(), Accent{})
	mt := &menuTest{m: m, now: time.Unix(1000, 0), picked: -1}
	mt.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Now = mt.now
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				d, i := th.Menu(gtx, m, "", "", items, false)
				if i >= 0 {
					mt.picked, mt.path = i, slices.Clone(m.SubPath)
				}
				return d
			}),
			layout.Rigid(layout.Spacer{Height: 400}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &mt.field) }))
	}}
	mt.frame()
	return mt
}

// to moves the pointer there, and waits.
func (mt *menuTest) to(at image.Point, wait time.Duration) {
	mt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(at.X), float32(at.Y))})
	mt.frame()
	mt.frame()
	mt.now = mt.now.Add(wait)
	mt.frame()
	mt.frame()
}

// on is a place on the text that says label.
func (mt *menuTest) on(t *testing.T, label string) image.Point {
	t.Helper()
	for _, n := range mt.r.AppendSemantics(nil) {
		if n.Desc.Label == label {
			return n.Desc.Bounds.Min.Add(image.Pt(4, 4))
		}
	}
	t.Fatalf("nothing says %q", label)
	return image.Point{}
}

func (mt *menuTest) says(label string) bool {
	for _, n := range mt.r.AppendSemantics(nil) {
		if n.Desc.Label == label {
			return true
		}
	}
	return false
}

var deep = []MenuItem{{Label: "New"}, {Label: "Move", Sub: []MenuItem{{Label: "Home"}, {Label: "Work", Sub: []MenuItem{{Label: "Clients"}, {Label: "Team"}}}}}, {Label: "Share", Sub: []MenuItem{{Label: "Mail"}}}, {Label: "Quit"}}

const rest = 2 * hoverDelay

// A sub menu opens when the pointer rests on its item, and closes when it rests
// on another one.
func TestSubMenuHover(t *testing.T) {
	mt := newMenuTest(&Menu{Title: "Menu"}, deep)
	mt.click(t, "Menu")
	mt.to(mt.on(t, "Move"), hoverDelay/2)
	if mt.says("Home") {
		t.Error("it opened at once")
	}
	mt.to(mt.on(t, "Move").Add(image.Pt(1, 0)), rest)
	if !mt.says("Home") {
		t.Fatal("it did not open")
	}
	if a, b := mt.on(t, "Move").Y, mt.on(t, "Home").Y; a != b {
		t.Errorf("its first item is at %d, and the item it is of at %d", b, a)
	}
	mt.to(mt.on(t, "Work"), rest)
	if !mt.says("Team") || !mt.says("Home") {
		t.Fatal("the one in it did not open beside it")
	}
	mt.press(f32.Pt(float32(mt.on(t, "Team").X), float32(mt.on(t, "Team").Y)))
	if mt.picked != 1 || !slices.Equal(mt.path, []int{1, 1}) || mt.m.SubPicked != 1 || mt.m.Open {
		t.Fatalf("picked %d, path %v, sub %d, open %v", mt.picked, mt.path, mt.m.SubPicked, mt.m.Open)
	}

	mt.click(t, "Menu")
	mt.to(mt.on(t, "Move"), rest)
	mt.to(mt.on(t, "Share"), rest)
	if mt.says("Home") || !mt.says("Mail") {
		t.Error("the sub menu of the other item did not take its place")
	}
	mt.to(mt.on(t, "Quit"), rest)
	if mt.says("Mail") {
		t.Error("it is still open, with the pointer on an item without one")
	}
}

// On its way to a sub menu, the pointer crosses another item and the sub menu
// stays. When it stops there, or goes elsewhere, it does not.
func TestSubMenuAim(t *testing.T) {
	for _, tt := range []struct {
		id   string
		step image.Point
		want bool
	}{{"toward it", image.Pt(9, 4), true}, {"down", image.Pt(0, 6), false}} {
		mt := newMenuTest(&Menu{Title: "Menu"}, []MenuItem{{Label: "Move", Sub: []MenuItem{{Label: "A"}, {Label: "B"}, {Label: "C"}, {Label: "D"}}}, {Label: "New"}, {Label: "Open"}, {Label: "Quit"}})
		mt.click(t, "Menu")
		at := mt.on(t, "Move").Add(image.Pt(40, 8))
		mt.to(at, rest)
		if !mt.says("A") {
			t.Fatal("it did not open")
		}
		for range 8 {
			at = at.Add(tt.step)
			mt.to(at, hoverDelay*3/4)
		}
		if got := mt.says("A"); got != tt.want {
			t.Errorf("%s: open %v", tt.id, got)
		}
	}
}

// Right goes into each sub menu, and Left and Esc come out one at a time.
func TestSubMenuKeys(t *testing.T) {
	const down, right, left, enter, esc = key.NameDownArrow, key.NameRightArrow, key.NameLeftArrow, key.NameReturn, key.NameEscape
	for _, tt := range []struct {
		id     string
		keys   []key.Name
		subs   int
		picked int
		path   []int
	}{
		{"in, in", []key.Name{down, down, right, down, right}, 2, -1, nil},
		{"and a pick", []key.Name{down, down, right, down, right, down, enter}, 0, 1, []int{1, 1}},
		{"Enter goes in too", []key.Name{"M", enter, "W", enter, "T", enter}, 0, 1, []int{1, 1}},
		{"out once", []key.Name{down, down, right, down, right, left}, 1, -1, nil},
		{"out twice", []key.Name{down, down, right, down, right, esc, esc}, 0, -1, nil},
		{"out, and another", []key.Name{down, down, right, left, down, right, enter}, 0, 2, []int{0}},
	} {
		t.Run(tt.id, func(t *testing.T) {
			mt := newMenuTest(&Menu{Title: "Menu"}, deep)
			mt.click(t, "Menu")
			for _, k := range tt.keys {
				mt.now = mt.now.Add(2 * time.Second)
				mt.keys(k)
			}
			if mt.picked != tt.picked || !slices.Equal(mt.path, tt.path) || len(mt.m.subs) != tt.subs || mt.m.Open != (tt.picked < 0) {
				t.Errorf("picked %d, path %v, %d sub menus, open %v", mt.picked, mt.path, len(mt.m.subs), mt.m.Open)
			}
		})
	}
}

// With Hover, a menu opens under the pointer and takes no keys from what has
// them. It goes when the pointer leaves, and stays after a click.
func TestMenuHover(t *testing.T) {
	button, away := image.Pt(8, 8), image.Pt(700, 300)
	open := func() *menuTest {
		mt := newMenuTest(&Menu{Title: "Menu", Hover: true}, deep)
		mt.r.Source().Execute(key.FocusCmd{Tag: &mt.field.Editor})
		mt.to(button, rest)
		if !mt.m.Open {
			t.Fatal("it did not open")
		}
		return mt
	}
	typing := func(mt *menuTest) bool { return mt.r.Source().Focused(&mt.field.Editor) }

	mt := open()
	if !typing(mt) {
		t.Error("it took the keys from the field")
	}
	mt.to(mt.on(t, "Move"), rest)
	mt.to(mt.on(t, "Work"), rest)
	if !mt.m.Open || !mt.says("Team") {
		t.Error("it closed under the pointer")
	}
	mt.to(away, hoverLeave/2)
	if !mt.m.Open {
		t.Error("it closed at once")
	}
	mt.to(away.Add(image.Pt(1, 0)), 2*hoverLeave)
	if mt.m.Open || !typing(mt) {
		t.Errorf("the pointer left: open %v, the field has the keys: %v", mt.m.Open, typing(mt))
	}

	mt = open()
	mt.press(f32.Pt(8, 8))
	mt.to(away, 2*hoverLeave)
	if !mt.m.Open || typing(mt) {
		t.Error("after a click it did not stay with the keys")
	}
	mt.keys(key.NameEscape)
	if mt.m.Open || !typing(mt) {
		t.Error("Esc did not give the keys back to the field")
	}

	mt = open()
	at := mt.on(t, "New")
	mt.press(f32.Pt(float32(at.X), float32(at.Y)))
	if mt.picked != 0 || mt.m.Open || !typing(mt) {
		t.Errorf("a pick: %d, open %v", mt.picked, mt.m.Open)
	}

	mt = open()
	mt.keys(key.NameEscape)
	mt.to(button.Add(image.Pt(1, 0)), rest)
	if mt.m.Open {
		t.Error("it is open after Esc, with the pointer still there")
	}
	mt.to(away, rest)
	mt.to(button, rest)
	if !mt.m.Open {
		t.Error("it did not open again")
	}
}
