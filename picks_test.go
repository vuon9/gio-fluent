package rime

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
)

// people has two with the same name.
var people = []MenuItem{{Label: "Mia Lund", Hint: "Sales", ID: "7"}, {Label: "Sam Okafor", ID: "8"}, {Label: "Mia Lund", Hint: "Design", ID: "9"}}

// Two items with one name are two picks, by their IDs, and are shown by name.
func TestSameName(t *testing.T) {
	down, enter := key.NameDownArrow, key.NameReturn
	ct := newComboTest(Combobox{Several: true})
	ct.items = people
	ct.focus(&ct.c.Field)
	ct.keys(down, enter, down, down, enter)
	if want := []string{"7", "9"}; !slices.Equal(ct.c.Picked, want) || !slices.Equal(ct.c.chips.names, []string{"Mia Lund", "Mia Lund"}) || ct.changes != 2 {
		t.Errorf("several: %q picked, shown as %q, after %d changes; want %q", ct.c.Picked, ct.c.chips.names, ct.changes, want)
	}
	ct.items = []MenuItem{{Label: "Loading"}} // others come from a server
	ct.frame()
	if !slices.Equal(ct.c.chips.names, []string{"Mia Lund", "Mia Lund"}) {
		t.Errorf("without its items it says %q", ct.c.chips.names)
	}

	ct = newComboTest(Combobox{Picked: []string{"9"}})
	ct.items = people
	ct.frame()
	ct.frame()
	ct.focus(&ct.c.Field)
	if ct.c.Text() != "Mia Lund" {
		t.Errorf("one: it says %q", ct.c.Text())
	}
	ct.keys(down) // opens at the picked one
	if ct.c.at != 2 {
		t.Errorf("it opens at %d", ct.c.at)
	}

	bt := newBoxTest(Listbox{}, people)
	bt.r.Source().Execute(key.FocusCmd{Tag: &bt.l})
	bt.frame()
	for _, want := range []string{"7", "8", "9", "9"} {
		bt.keys(down)
		if len(bt.l.Picked) != 1 || bt.l.Picked[0] != want {
			t.Errorf("in a list: %q picked, want %q", bt.l.Picked, want)
		}
	}
}

func TestComboboxCloses(t *testing.T) {
	for _, closes := range []bool{false, true} {
		ct := newComboTest(Combobox{Several: true, Closes: closes})
		ct.focus(&ct.c.Field)
		ct.typed("osl")
		ct.keys(key.NameReturn)
		ct.frame()
		if want := map[bool]string{false: `Oslo "" open`, true: `Oslo "" closed`}[closes]; ct.state() != want {
			t.Errorf("closes %v: %s, want %s", closes, ct.state(), want)
		}
		ct.keys(key.NameDownArrow, key.NameReturn)
		if closes && len(ct.c.Picked) != 2 {
			t.Errorf("closes %v: it does not open again, and has %q", closes, ct.c.Picked)
		}
	}
}

// The arrow keys only move with Moves, and go across with Across.
func TestListboxOptions(t *testing.T) {
	const up, down, left, right, space = key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow, key.NameSpace
	items := []MenuItem{{Label: "Red"}, {Label: "Green"}, {Label: "Gray", Off: true}, {Label: "Blue"}}
	for _, tt := range []struct {
		id   string
		l    Listbox
		keys []key.Name
		want string // picked, and where the keys are
	}{
		{"an arrow picks", Listbox{}, []key.Name{down, down}, "Green at Green"},
		{"moves: an arrow does not", Listbox{Moves: true, Picked: []string{"Red"}}, []key.Name{down, down}, "Red at Blue"},
		{"moves: Space picks", Listbox{Moves: true, Picked: []string{"Red"}}, []key.Name{down, space}, "Green at Green"},
		{"moves: Enter picks", Listbox{Moves: true}, []key.Name{down, down, down, key.NameReturn}, "Blue at Blue"},
		{"across: Right", Listbox{Across: true}, []key.Name{right, right, right}, "Blue at Blue"},
		{"across: Left", Listbox{Across: true}, []key.Name{right, right, left}, "Red at Red"},
		{"across: Up and Down do nothing", Listbox{Across: true, Picked: []string{"Green"}}, []key.Name{up, down}, "Green at "},
		{"across: End and Home", Listbox{Across: true}, []key.Name{key.NameEnd, key.NameHome}, "Red at Red"},
	} {
		bt := newBoxTest(tt.l, items)
		bt.r.Source().Execute(key.FocusCmd{Tag: &bt.l})
		bt.frame()
		bt.keys(tt.keys...)
		if got := strings.Join(bt.l.Picked, ",") + " at " + bt.l.at; got != tt.want {
			t.Errorf("%s: %s, want %s", tt.id, got, tt.want)
		}
	}

	bt := newBoxTest(Listbox{Across: true}, items)
	size := layout.Dimensions{}
	w := bt.w
	bt.w = func(gtx layout.Context) layout.Dimensions { size = w(gtx); return size }
	bt.frame()
	bt.tap(t, "Blue", 0)
	if !slices.Equal(bt.l.Picked, []string{"Blue"}) || size.Size.Y > int(ControlHeight) {
		t.Errorf("a click on Blue picks %q, in a list %v large", bt.l.Picked, size.Size)
	}
}

// With Fill the field shows the suggestion that the arrow keys are at.
func TestAutocompleteFill(t *testing.T) {
	const up, down, enter, esc = key.NameUpArrow, key.NameDownArrow, key.NameReturn, key.NameEscape
	for _, tt := range []struct {
		id   string
		fill bool
		keys []key.Name
		then string // typed after them
		want string // the text and how many are shown
	}{
		{"not asked for", false, []key.Name{down}, "", `"o" 3`},
		{"the first", true, []key.Name{down}, "", `"Osaka" 3`},
		{"the next", true, []key.Name{down, down}, "", `"Hanoi" 3`},
		{"back at the text", true, []key.Name{down, up}, "", `"o" 3`},
		{"Esc", true, []key.Name{down, down, esc}, "", `"o" 0`},
		{"Enter", true, []key.Name{down, enter}, "", `"Osaka" 0`},
		{"typing goes on from it", true, []key.Name{down}, "!", `"Osaka!" 0`},
	} {
		at := newAutoTest(Autocomplete{Fill: tt.fill})
		at.items = []MenuItem{{Label: "Osaka"}, {Label: "Hanoi"}, {Label: "Oslo"}, {Label: "Hue"}}
		at.typed("o")
		at.keys(tt.keys...)
		if tt.then != "" {
			at.typed(tt.then)
		}
		at.frame()
		n := 0
		if !at.a.listed.Empty() {
			found, _ := at.a.find(at.items)
			n = len(found)
		}
		if got := fmt.Sprintf("%q %d", at.a.Text(), n); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.id, got, tt.want)
		}
	}
}

// With Always the list is in the page, before the field has the keys, and what is
// after it moves down.
func TestAutocompleteAlways(t *testing.T) {
	at := newAutoTest(Autocomplete{Always: true, Nothing: "No such city"})
	at.items = []MenuItem{{Label: "Osaka"}, {Label: "Hanoi"}, {Label: "Oslo"}}
	at.frame()
	at.frame()
	high := func() int {
		for _, n := range at.r.AppendSemantics(nil) {
			if n.Desc.Label == "Oslo" {
				return n.Desc.Bounds.Min.Y
			}
		}
		return 0
	}
	if high() == 0 {
		t.Fatal("the list is not there")
	}
	at.clickText(t, "Oslo")
	at.frame()
	if at.taken != 2 || at.a.Text() != "Oslo" {
		t.Errorf("a click takes %d, and it says %q", at.taken, at.a.Text())
	}
	at.a.Editor.SetText("")
	at.focus(&at.a.Field)
	at.keys(key.NameEscape, key.NameDownArrow, key.NameReturn)
	if at.taken != 0 {
		t.Errorf("after Esc, Down and Enter take %d", at.taken)
	}
	at.a.Editor.SetText("xyz")
	at.frame()
	at.frame()
	if !slices.ContainsFunc(at.r.AppendSemantics(nil), func(n input.SemanticNode) bool { return n.Desc.Label == "No such city" }) {
		t.Error("it does not say that nothing was found")
	}

	th, a, tall := New(true, NewShaper(), Accent{}), &Autocomplete{Always: true}, 0
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		d, _ := th.Autocomplete(gtx, a, []MenuItem{{Label: "Osaka"}})
		tall = d.Size.Y
		return d
	}}
	s.frame()
	if tall <= int(ControlHeight) {
		t.Errorf("with its list it is %d high", tall)
	}
	a.Editor.SetText("xyz")
	s.frame()
	s.frame()
	if tall != int(ControlHeight) {
		t.Errorf("with nothing to show it is %d high, want that of a field", tall)
	}
}

// In columns the arrow keys go through the rows and along them.
func TestAutocompleteColumns(t *testing.T) {
	const up, down, left, right = key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow
	// Fruit: a b c / d e, Trees: f g(off) h / i
	items := []MenuItem{{Label: "Fruit", Heading: true}, {Label: "a1"}, {Label: "b1"}, {Label: "c1"}, {Label: "d1"}, {Label: "e1"},
		{Label: "Trees", Heading: true}, {Label: "f1"}, {Label: "g1", Off: true}, {Label: "h1"}, {Label: "i1"}}
	for _, tt := range []struct {
		keys []key.Name
		want string
	}{
		{[]key.Name{down}, "a1"}, {[]key.Name{down, right, right}, "c1"}, {[]key.Name{down, right, right, right}, "d1"}, {[]key.Name{down, left}, "a1"},
		{[]key.Name{down, right, right, down}, "e1"}, {[]key.Name{down, right, down, down}, "f1"}, {[]key.Name{down, down, down, down}, "i1"},
		{[]key.Name{down, down, down, down, down}, ""}, {[]key.Name{up}, "i1"}, {[]key.Name{up, up, right}, "h1"}, {[]key.Name{down, up}, ""},
	} {
		at := newAutoTest(Autocomplete{Columns: 3})
		at.items = items
		at.typed("1")
		at.keys(tt.keys...)
		_, can := at.a.find(items)
		got := ""
		if at.a.at >= 0 {
			got = items[can[at.a.at]].Label
		}
		if got != tt.want {
			t.Errorf("%v: at %q, want %q", tt.keys, got, tt.want)
		}
	}
	at := newAutoTest(Autocomplete{Columns: 3})
	at.items = items
	at.typed("1")
	place := map[string]f32.Point{}
	for _, n := range at.r.AppendSemantics(nil) {
		place[n.Desc.Label] = layout.FPt(n.Desc.Bounds.Min)
	}
	if a, b, d := place["a1"], place["b1"], place["d1"]; b.X <= a.X || b.Y != a.Y || d.X != a.X || d.Y <= a.Y {
		t.Errorf("a is at %v, b at %v and d at %v", a, b, d)
	}
}
