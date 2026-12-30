package rime

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
)

// boxTest is a window with a Listbox of places, 300 wide and high.
type boxTest struct {
	*window
	l       Listbox
	items   []MenuItem
	changes int
	high    int
}

func newBoxTest(l Listbox, items []MenuItem) *boxTest {
	l.Title = "Places"
	bt := &boxTest{l: l, items: items, high: 500}
	th := New(true, NewShaper(), Accent{})
	bt.window = &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X, gtx.Constraints.Max.Y = 300, bt.high
		d, changed := th.Listbox(gtx, &bt.l, bt.items)
		if changed {
			bt.changes++
		}
		return d
	}}
	bt.frame()
	bt.frame()
	return bt
}

// tap clicks the row called name, with mods held down.
func (bt *boxTest) tap(t *testing.T, name string, mods key.Modifiers) {
	t.Helper()
	for _, n := range bt.r.AppendSemantics(nil) {
		if n.Desc.Label != name {
			continue
		}
		at := n.Desc.Bounds.Min.Add(n.Desc.Bounds.Max).Div(2)
		for _, k := range []pointer.Kind{pointer.Move, pointer.Press, pointer.Release} {
			bt.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Modifiers: mods, Position: f32.Pt(float32(at.X), float32(at.Y))})
		}
		bt.frame()
		bt.frame()
		return
	}
	t.Fatalf("no row is called %q", name)
}

type held struct {
	mods key.Modifiers
	name key.Name
}

// A click, the keys and letters pick as in Finder. Paris is off.
func TestListboxPicks(t *testing.T) {
	const (
		up, down  = key.NameUpArrow, key.NameDownArrow
		home, end = key.NameHome, key.NameEnd
		space     = key.NameSpace
		shift     = key.ModShift
		cmd       = key.ModShortcut
	)
	type click struct {
		name string
		mods key.Modifiers
	}
	one, several, ticks := Listbox{}, Listbox{Several: true}, Listbox{Several: true, Ticks: true}
	for _, tt := range []struct {
		id   string
		l    Listbox
		do   []any
		want string
	}{
		{"one: a click", one, []any{click{"Hue", 0}, click{"Oslo", 0}}, "Oslo"},
		{"one: Cmd and Shift are as nothing", one, []any{click{"Hue", 0}, click{"Oslo", cmd}, click{"Osaka", shift}}, "Osaka"},
		{"one: the arrows", one, []any{down, down, down, down, up}, "Osaka"},
		{"one: past the headings", one, []any{down, down, down, down}, "Hamburg"},
		{"one: they stop at the ends", one, []any{end, down, down}, "Đà Nẵng"},
		{"one: Home", one, []any{end, home, up}, "Hanoi"},
		{"one: letters", one, []any{key.Name("O"), key.Name("S"), key.Name("L")}, "Oslo"},
		{"one: letters without the accent", one, []any{key.Name("D")}, "Đà Nẵng"},
		{"one: a letter again", one, []any{key.Name("H"), key.Name("H")}, "Hue"},
		{"one: a click on one that is off", one, []any{click{"Hue", 0}, click{"Paris", 0}}, "Hue"},

		{"several: a click takes the place", several, []any{click{"Hue", 0}, click{"Oslo", 0}}, "Oslo"},
		{"several: Cmd adds", several, []any{click{"Oslo", 0}, click{"Hue", cmd}}, "Oslo,Hue"},
		{"several: Cmd takes back", several, []any{click{"Oslo", 0}, click{"Hue", cmd}, click{"Oslo", cmd}}, "Hue"},
		{"several: Shift picks a range", several, []any{click{"Hue", 0}, click{"Oslo", shift}}, "Hue,Osaka,Hamburg,Oslo"},
		{"several: and another from the same start", several, []any{click{"Osaka", 0}, click{"Oslo", shift}, click{"Hanoi", shift}}, "Hanoi,Hue,Osaka"},
		{"several: Shift with nothing picked", several, []any{click{"Osaka", shift}}, "Hanoi,Hue,Osaka"},
		{"several: Shift and the arrows", several, []any{down, down, held{shift, down}, held{shift, down}, held{shift, up}}, "Hue,Osaka"},
		{"several: an arrow takes the place", several, []any{click{"Hanoi", 0}, click{"Osaka", shift}, down}, "Hamburg"},
		{"several: all", several, []any{click{"Hue", 0}, held{cmd, "A"}}, "Hanoi,Hue,Osaka,Hamburg,Oslo,Đà Nẵng"},

		{"ticks: a click turns one on and off", ticks, []any{click{"Hue", 0}, click{"Oslo", 0}, click{"Hue", 0}}, "Oslo"},
		{"ticks: the arrows only move", ticks, []any{down, down, down}, ""},
		{"ticks: Space", ticks, []any{down, space, down, down, space}, "Hanoi,Osaka"},
		{"ticks: Space again", ticks, []any{down, space, space}, ""},
		{"ticks: Shift adds a range", ticks, []any{click{"Oslo", 0}, click{"Hanoi", 0}, click{"Osaka", shift}}, "Oslo,Hanoi,Hue,Osaka"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			bt := newBoxTest(tt.l, slices.Concat(places, []MenuItem{{Label: "Đà Nẵng"}}))
			bt.r.Source().Execute(key.FocusCmd{Tag: &bt.l})
			bt.frame()
			for _, x := range tt.do {
				switch x := x.(type) {
				case click:
					bt.tap(t, x.name, x.mods)
				case key.Name:
					bt.keys(x)
				case held:
					bt.r.Queue(key.Event{Name: x.name, Modifiers: x.mods, State: key.Press})
					bt.frame()
				}
			}
			if got := strings.Join(bt.l.Picked, ","); got != tt.want {
				t.Errorf("picked %s, want %s", got, tt.want)
			}
		})
	}
}

// It is one stop for Tab, and tells the app of a change once. The app's own
// list of picks stays as it is.
func TestListboxStop(t *testing.T) {
	mine := []string{"Oslo", "Hue"}
	bt := newBoxTest(Listbox{Several: true, Ticks: true, Picked: mine}, places)
	bt.keys(key.NameTab)
	if !bt.r.Source().Focused(&bt.l) {
		t.Fatal("Tab did not go to the list")
	}
	var says []string
	for _, n := range bt.r.AppendSemantics(nil) {
		if n.Desc.Selected {
			says = append(says, n.Desc.Label)
		}
	}
	if !slices.Equal(says, []string{"Hue", "Oslo"}) {
		t.Errorf("screen readers hear that %v are picked", says)
	}
	bt.tap(t, "Oslo", 0)
	if bt.changes != 1 || !slices.Equal(mine, []string{"Oslo", "Hue"}) {
		t.Errorf("it changed %d times, want 1, and the app's list is %v", bt.changes, mine)
	}
	bt.keys(key.NameTab)
	if at := bt.r.Source().Focus(); at != nil && at != any(&bt.l) {
		t.Errorf("Tab stopped again, at %T", at)
	}
}

// The row that the keys go to is in view.
func TestListboxScrolls(t *testing.T) {
	var many []MenuItem
	for i := range 60 {
		if i%10 == 0 {
			many = append(many, MenuItem{Label: fmt.Sprint("Part ", i/10), Heading: true})
		}
		many = append(many, MenuItem{Label: fmt.Sprint("Town ", i)})
	}
	bt := newBoxTest(Listbox{}, many)
	bt.high = 200
	bt.r.Source().Execute(key.FocusCmd{Tag: &bt.l})
	bt.frame()
	in := func(what string) {
		t.Helper()
		bt.frame()
		for _, n := range bt.r.AppendSemantics(nil) {
			if b := n.Desc.Bounds; len(bt.l.Picked) == 1 && n.Desc.Label == bt.l.Picked[0] {
				if b.Min.Y < 0 || b.Max.Y > 200 {
					t.Errorf("%s: %s is at %v, in a list 200 high", what, n.Desc.Label, b)
				}
				return
			}
		}
		t.Errorf("%s: %v is not in view", what, bt.l.Picked)
	}
	for i := range 25 {
		bt.keys(key.NameDownArrow)
		in(fmt.Sprint("Down ", i+1))
	}
	for i := range 25 {
		bt.keys(key.NameUpArrow)
		in(fmt.Sprint("Up ", i+1))
	}
	for _, name := range []key.Name{key.NamePageDown, key.NamePageDown, key.NamePageUp, key.NameEnd, key.NamePageUp, key.NameHome} {
		bt.keys(name)
		in(string(name))
	}
	if bt.l.list.Position.First != 0 || bt.l.list.Position.Offset != 0 {
		t.Errorf("Home does not show the first heading: %+v", bt.l.list.Position)
	}
}

// A frame takes hardly longer with many rows ticked.
func BenchmarkListboxTicks(b *testing.B) {
	for _, n := range []int{10, 1000, 10_000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			items, picked := make([]MenuItem, n), make([]string, n)
			for i := range items {
				picked[i] = fmt.Sprint("Town ", i)
				items[i].Label = picked[i]
			}
			bt := newBoxTest(Listbox{Several: true, Ticks: true, Picked: picked}, items)
			for b.Loop() {
				bt.frame()
			}
		})
	}
}
