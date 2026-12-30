package rime

import (
	"cmp"
	"image"
	"slices"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
)

var places = []MenuItem{
	{Label: "Asia", Heading: true}, {Label: "Hanoi", Hint: "Vietnam"}, {Label: "Hue", Hint: "Vietnam"}, {Label: "Osaka", Hint: "Japan"},
	{Label: "Europe", Heading: true}, {Label: "Hamburg", Hint: "Germany"}, {Label: "Oslo", Hint: "Norway"}, {Label: "Paris", Hint: "France", Off: true},
}

// autoTest is a window with an Autocomplete at (100, 50), 300 wide, in a form.
type autoTest struct {
	*window
	a     Autocomplete
	items []MenuItem
	other Field
	send  widget.Clickable
	taken int
	sent  int
	at    image.Point
}

func newAutoTest(a Autocomplete) *autoTest {
	at := &autoTest{a: a, items: places, taken: -1, at: image.Pt(100, 50)}
	at.a.Label, at.a.Icon = "City", "search"
	th := New(true, NewShaper(), Accent{})
	at.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if sent, _ := (Form{&at.a.Field}).Sent(gtx, &at.send); sent {
			at.sent++
		}
		return offsetBy(gtx, at.at, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = 300
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					d, i := th.Autocomplete(gtx, &at.a, at.items)
					if i >= 0 {
						at.taken = i
					}
					return d
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &at.other) }))
		})
	}}
	at.frame()
	return at
}

func (at *autoTest) focus(f *Field) {
	at.r.Source().Execute(key.FocusCmd{Tag: &f.Editor})
	at.frame()
	at.frame()
}

func (at *autoTest) typed(s string) {
	at.focus(&at.a.Field)
	n := at.a.Editor.Len()
	at.r.Queue(key.EditEvent{Range: key.Range{Start: n, End: n}, Text: s}, key.SelectionEvent{Start: n + len(s), End: n + len(s)})
	at.frame()
	at.frame()
}

// shows is what the list says, from the top down, with > before the picked one.
func (at *autoTest) shows() string {
	if at.a.listed.Empty() {
		return ""
	}
	var says []string
	if at.a.Loading {
		says = append(says, "Loading")
	} else if found, _ := at.a.find(at.items); at.a.Status != "" || len(found) == 0 {
		says = append(says, cmp.Or(at.a.Status, at.a.Nothing))
	}
	for _, s := range says { // these are drawn
		if !slices.ContainsFunc(at.r.AppendSemantics(nil), func(n input.SemanticNode) bool { return n.Desc.Label == s }) {
			return "no " + s
		}
	}
	found, can := at.a.find(at.items)
	for _, i := range found {
		name := at.items[i].Label
		drawn, picked := false, false
		for _, n := range at.r.AppendSemantics(nil) {
			drawn = drawn || n.Desc.Label == name
			for _, k := range n.Children {
				picked = picked || k.Desc.Label == name && n.Desc.Selected
			}
		}
		if !drawn {
			return "no " + name
		}
		if want := at.a.at >= 0 && at.a.at < len(can) && can[at.a.at] == i; picked != want {
			return "the wrong one is picked: " + name
		}
		if picked {
			name = ">" + name
		}
		says = append(says, name)
	}
	return strings.Join(says, " ")
}

func (at *autoTest) is(t *testing.T, what, want string) {
	t.Helper()
	if got := at.shows(); got != want {
		t.Errorf("%s: %q, want %q", what, got, want)
	}
}

// What is typed is found in names and hints, with the headings over it.
func TestAutocompleteFinds(t *testing.T) {
	for _, tt := range []struct {
		id, typed string
		a         Autocomplete
		want      string
	}{
		{"nothing typed", "", Autocomplete{}, ""},
		{"in two groups", "h", Autocomplete{Limit: 3}, "Asia Hanoi Hue Europe Hamburg"},
		{"in one", "osl", Autocomplete{}, "Europe Oslo"},
		{"in the hint", "vietnam", Autocomplete{}, "Asia Hanoi Hue"},
		{"every word", "ha viet", Autocomplete{}, "Asia Hanoi"},
		{"two at the most", "h", Autocomplete{Limit: 2}, "Asia Hanoi Hue"},
		{"nothing found", "xyz", Autocomplete{}, ""},
		{"nothing found, and it says so", "xyz", Autocomplete{Nothing: "No such city"}, "No such city"},
		{"the first is picked", "h", Autocomplete{Limit: 2, First: true}, "Asia >Hanoi Hue"},
		{"loading", "xyz", Autocomplete{Loading: true}, "Loading"},
		{"with a status", "osl", Autocomplete{Status: "1 city"}, "1 city Europe Oslo"},
		{"as they are given", "xyz", Autocomplete{Found: true, Limit: 1}, "Asia Hanoi"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			at := newAutoTest(tt.a)
			at.typed(tt.typed)
			at.is(t, "typed "+tt.typed, tt.want)
		})
	}
}

func TestAutocompleteKeys(t *testing.T) {
	const up, down, enter, esc = key.NameUpArrow, key.NameDownArrow, key.NameReturn, key.NameEscape
	for _, tt := range []struct {
		id, typed string
		keys      []key.Name
		text      string
		taken     int
		sent      int
		want      string // what the list shows after
	}{
		{"down", "os", []key.Name{down}, "os", -1, 0, "Asia >Osaka Europe Oslo"},
		{"down to the next group", "os", []key.Name{down, down}, "os", -1, 0, "Asia Osaka Europe >Oslo"},
		{"down past the end", "os", []key.Name{down, down, down}, "os", -1, 0, "Asia Osaka Europe Oslo"},
		{"up from the text", "os", []key.Name{up}, "os", -1, 0, "Asia Osaka Europe >Oslo"},
		{"Enter takes it", "os", []key.Name{down, down, enter}, "Oslo", 6, 0, ""},
		{"Enter with none picked sends the form", "os", []key.Name{enter}, "os", -1, 1, "Asia Osaka Europe Oslo"},
		{"Enter twice", "os", []key.Name{down, enter, enter}, "Osaka", 3, 1, ""},
		{"Esc", "os", []key.Name{down, esc}, "os", -1, 0, ""},
		{"Down opens it again", "os", []key.Name{esc, down}, "os", -1, 0, "Asia >Osaka Europe Oslo"},
		{"Down opens it with nothing typed", "", []key.Name{down}, "", -1, 0, "Asia >Hanoi Hue Osaka Europe Hamburg Oslo Paris"},
		{"past one that is off", "pari", []key.Name{down, enter}, "pari", -1, 1, "Europe Paris"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			at := newAutoTest(Autocomplete{})
			at.typed(tt.typed)
			at.keys(tt.keys...)
			if at.a.Text() != tt.text || at.taken != tt.taken || at.sent != tt.sent {
				t.Errorf("%q, taken %d, sent %d; want %q, %d, %d", at.a.Text(), at.taken, at.sent, tt.text, tt.taken, tt.sent)
			}
			at.is(t, "after", tt.want)
		})
	}
}

// A click takes a suggestion, and one elsewhere closes them.
func TestAutocompletePointer(t *testing.T) {
	at := newAutoTest(Autocomplete{Clear: true})
	at.typed("os")
	if want := image.Pt(100, 50+24); at.a.box.Min.X != want.X || at.a.box.Dx() != 300 || at.a.listed.Min != image.Pt(100, at.a.box.Max.Y+4) || at.a.listed.Dx() != 300 {
		t.Errorf("the box is at %v and the list at %v, for a field at %v", at.a.box, at.a.listed, at.at)
	}
	at.clickText(t, "Oslo")
	if at.taken != 6 || at.a.Text() != "Oslo" {
		t.Errorf("a click took %d, %q", at.taken, at.a.Text())
	}
	at.is(t, "after the click", "")
	at.click(t, "Clear")
	if at.a.Text() != "" || !at.r.Source().Focused(&at.a.Editor) {
		t.Errorf("after Clear: %q, and the field has the keys: %v", at.a.Text(), at.r.Source().Focused(&at.a.Editor))
	}
	at.typed("os")
	at.press(f32.Pt(700, 500))
	at.is(t, "after a click elsewhere", "")
	at.typed("l")
	at.is(t, "typing on", "Europe Oslo")
	at.focus(&at.other)
	at.is(t, "in another field", "")

	at = newAutoTest(Autocomplete{OnClick: true, Limit: 1})
	at.press(f32.Pt(200, 90))
	at.frame()
	at.is(t, "the first click in the field", "Asia Hanoi")
	at.keys(key.NameEscape)
	at.is(t, "Esc", "")
	at.press(f32.Pt(200, 90))
	at.is(t, "another click", "Asia Hanoi")
}

// Suggestions that come late take their place, and the picked one stays picked.
func TestAutocompleteLate(t *testing.T) {
	at := newAutoTest(Autocomplete{Found: true, Loading: true})
	at.items = nil
	at.typed("o")
	at.is(t, "while it looks", "Loading")
	at.items = []MenuItem{{Label: "Oslo"}}
	at.frame()
	at.frame()
	at.is(t, "the first came", "Loading Oslo")
	at.keys(key.NameDownArrow)
	at.items, at.a.Loading = []MenuItem{{Label: "Osaka"}, {Label: "Oslo"}}, false
	at.frame()
	at.frame()
	at.is(t, "all came", "Osaka >Oslo")
	at.keys(key.NameReturn)
	if at.taken != 1 || at.a.Text() != "Oslo" {
		t.Errorf("took %d, %q", at.taken, at.a.Text())
	}
}

// Esc closes the suggestions first, and then the dialog the field is in.
func TestAutocompleteInDialog(t *testing.T) {
	th, a, d := New(true, NewShaper(), Accent{}), new(Autocomplete), &Dialog{Title: "Travel", Open: true}
	d.Focus = &a.Editor
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		th.Dialog(gtx, d, func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Autocomplete(gtx, a, places)
			return d
		})
		return layout.Dimensions{}
	}}
	s.frame()
	s.frame()
	s.r.Queue(key.EditEvent{Text: "h"})
	s.frame()
	s.frame()
	if a.listed.Empty() {
		t.Fatal("nothing is suggested")
	}
	s.keys(key.NameEscape)
	if !a.listed.Empty() || !d.Open {
		t.Fatalf("Esc once: the list is at %v, and the dialog is open: %v", a.listed, d.Open)
	}
	s.keys(key.NameEscape)
	if d.Open {
		t.Error("Esc twice, and the dialog is still open")
	}
}

// The list goes where there is room, and never on the field. The window is 800
// by 600.
func TestAutocompletePlace(t *testing.T) {
	many := make([]MenuItem, 40)
	for i := range many {
		many[i].Label = "Town " + strings.Repeat("o", i)
	}
	for _, tt := range []struct {
		id    string
		y     int
		above bool
	}{{"at the top", 10, false}, {"in the middle", 250, false}, {"low, with some room", 350, false}, {"at the bottom", 500, true}} {
		t.Run(tt.id, func(t *testing.T) {
			at := newAutoTest(Autocomplete{})
			at.at.Y, at.items = tt.y, many
			at.frame()
			at.typed("t")
			box, list := at.a.box, at.a.listed
			if list.Empty() || !list.Intersect(box).Empty() || !list.In(image.Rect(0, edge, 800, 600-edge)) || list.Max.Y < box.Min.Y != tt.above {
				t.Errorf("the box is at %v and the list at %v", box, list)
			}
		})
	}
}
