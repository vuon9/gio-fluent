package rime

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/layout"
)

// comboTest is a window with a Combobox at (100, 50), 300 wide, in a form.
type comboTest struct {
	*autoTest
	c       Combobox
	changes int
}

func newComboTest(c Combobox) *comboTest {
	ct := &comboTest{c: c, autoTest: &autoTest{items: places, at: image.Pt(100, 50)}}
	ct.c.Label = "City"
	th := New(true, NewShaper(), Accent{})
	ct.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if sent, _ := (Form{&ct.c.Field}).Sent(gtx, &ct.send); sent {
			ct.sent++
		}
		return offsetBy(gtx, ct.at, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = 300
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					d, changed := th.Combobox(gtx, &ct.c, ct.items)
					if changed {
						ct.changes++
					}
					return d
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &ct.other) }))
		})
	}}
	ct.frame()
	return ct
}

// typed types s in place of what is selected, as a person does.
func (ct *comboTest) typed(s string) {
	for _, r := range s {
		start, end := ct.c.Editor.Selection()
		start, end = min(start, end), max(start, end)
		ct.r.Queue(key.EditEvent{Range: key.Range{Start: start, End: end}, Text: string(r)}, key.SelectionEvent{Start: start + 1, End: start + 1})
		ct.frame()
		ct.frame()
	}
}

func (ct *comboTest) state() string {
	open := "closed"
	if !ct.c.listed.Empty() {
		open = "open"
	}
	return fmt.Sprintf("%s %q %s", strings.Join(ct.c.Picked, ","), ct.c.Text(), open)
}

func TestComboboxKeys(t *testing.T) {
	const (
		up, down, left, right = key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow
		enter, esc            = key.NameReturn, key.NameEscape
		back, del             = key.NameDeleteBackward, key.NameDeleteForward
	)
	one, three := []string{"Hanoi"}, []string{"Hanoi", "Oslo", "Hue"}
	for _, tt := range []struct {
		id      string
		several bool
		picked  []string
		do      []any // text to type, and keys
		want    string
		sent    int
	}{
		{"pick by typing", false, nil, []any{"osl", enter}, `Oslo "Oslo" closed`, 0},
		{"pick with Down", false, nil, []any{down, down, enter}, `Hue "Hue" closed`, 0},
		{"pick another", false, one, []any{"osl", enter}, `Oslo "Oslo" closed`, 0},
		{"it opens at the picked one", false, []string{"Oslo"}, []any{down, enter}, `Oslo "Oslo" closed`, 0},
		{"and goes on from there", false, one, []any{down, down, enter}, `Hue "Hue" closed`, 0},
		{"text that finds nothing is no pick", false, one, []any{"xyz", enter}, `Hanoi "xyz" closed`, 0},
		{"Esc ends the search", false, one, []any{"osl", esc}, `Hanoi "Hanoi" closed`, 0},
		{"Enter after a pick sends the form", false, nil, []any{"osl", enter, enter}, `Oslo "Oslo" closed`, 1},
		{"deleting the text takes the pick back", false, one, []any{back}, ` "" open`, 0},

		{"pick three", true, nil, []any{"han", enter, "osl", enter, "hue", enter}, `Hanoi,Oslo,Hue "" open`, 0},
		{"pick in a row", true, nil, []any{down, enter, down, enter, down, enter}, `Hanoi,Hue,Osaka "" open`, 0},
		{"pick the same again", true, three, []any{"osl", enter}, `Hanoi,Hue "" open`, 0},
		{"Backspace removes the last", true, three, []any{back, back}, `Hanoi "" closed`, 0},
		{"Backspace removes a letter first", true, three, []any{"os", back}, `Hanoi,Oslo,Hue "o" open`, 0},
		{"Left goes to the last", true, three, []any{left, left, back}, `Hanoi,Hue "" closed`, 0},
		{"and stays at the first", true, three, []any{left, left, left, left, del}, `Oslo,Hue "" closed`, 0},
		{"Right goes back to the text", true, three, []any{left, right, back}, `Hanoi,Oslo "" closed`, 0},
		{"remove all", true, three, []any{left, left, left, del, del, del, del}, ` "" closed`, 0},
		{"typing leaves the chips", true, three, []any{left, left, "o", back, back}, `Hanoi,Oslo "" open`, 0},
	} {
		t.Run(tt.id, func(t *testing.T) {
			ct := newComboTest(Combobox{Several: tt.several, Picked: tt.picked})
			ct.focus(&ct.c.Field)
			for _, x := range tt.do {
				switch x := x.(type) {
				case string:
					ct.typed(x)
				case key.Name:
					ct.keys(x)
					ct.frame()
				}
			}
			if got := ct.state(); got != tt.want || ct.sent != tt.sent {
				t.Errorf("%s, sent %d; want %s, sent %d", got, ct.sent, tt.want, tt.sent)
			}
		})
	}
	if !slices.Equal(three, []string{"Hanoi", "Oslo", "Hue"}) {
		t.Errorf("the app's list was changed: %v", three)
	}
}

func TestComboboxPointer(t *testing.T) {
	ct := newComboTest(Combobox{Several: true, Autocomplete: Autocomplete{Clear: true}})
	is := func(what, want string) {
		t.Helper()
		if got := ct.state(); got != want {
			t.Errorf("%s: %s, want %s", what, got, want)
		}
	}
	ct.click(t, "Show the list")
	ct.frame()
	is("the arrow", ` "" open`)
	ct.click(t, "Show the list")
	ct.frame()
	is("the arrow again", ` "" closed`)
	ct.press(layout.FPt(ct.c.box.Min.Add(ct.c.box.Max).Div(2)))
	ct.frame()
	is("in the field", ` "" open`)
	ct.clickText(t, "Hue")
	ct.frame()
	ct.clickText(t, "Oslo")
	ct.frame()
	is("two items", `Hue,Oslo "" open`)
	if ct.changes != 2 {
		t.Errorf("it changed %d times, want 2", ct.changes)
	}
	ct.press(f32.Pt(700, 500))
	ct.frame()
	is("beside it", `Hue,Oslo "" closed`)
	ct.click(t, "Remove Hue")
	ct.frame()
	is("the button of a chip", `Oslo "" closed`)
	ct.click(t, "Clear")
	ct.frame()
	is("Clear", ` "" closed`)
}

// Leaving it ends the search, and the app can set the pick at any time.
func TestComboboxLeave(t *testing.T) {
	ct := newComboTest(Combobox{Picked: []string{"Hanoi"}})
	ct.focus(&ct.c.Field)
	ct.typed("os")
	ct.focus(&ct.other)
	if got, want := ct.state(), `Hanoi "Hanoi" closed`; got != want {
		t.Errorf("after leaving: %s, want %s", got, want)
	}
	ct.focus(&ct.c.Field)
	ct.c.Picked = nil
	ct.frame()
	if got, want := ct.state(), ` "" closed`; got != want {
		t.Errorf("after the app took it back: %s, want %s", got, want)
	}
}

// A form asks for a pick, and not for text.
func TestComboboxRequired(t *testing.T) {
	for picked, want := range map[string]int{"": 0, "Hue": -1} {
		c := &Combobox{Several: true, Autocomplete: Autocomplete{Field: Field{Required: true}}}
		if picked != "" {
			c.Picked = []string{picked}
		}
		th := New(true, NewShaper(), Accent{})
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Combobox(gtx, c, places)
			return d
		}}
		s.frame()
		if got := (Form{&c.Field}).Check(); got != want {
			t.Errorf("picked %q: wrong is %d, want %d", picked, got, want)
		}
	}
}

// The field is as high with one row of chips as with none, and the list stays
// under it as it grows.
func TestComboboxGrows(t *testing.T) {
	ct := newComboTest(Combobox{Several: true})
	ct.focus(&ct.c.Field)
	ct.keys(key.NameDownArrow)
	ct.frame()
	empty := ct.c.box
	for _, n := range []int{1, 2, 6} {
		names := []string{"Hanoi", "Hue", "Osaka", "Hamburg", "Oslo", "Paris"}
		ct.c.Picked = names[:n]
		ct.frame()
		ct.frame()
		box := ct.c.box
		if one := box.Dy() == empty.Dy(); one != (n < 6) || box.Min != empty.Min || box.Dx() != 300 {
			t.Errorf("%d chips: the box is at %v, and was at %v", n, box, empty)
		}
		if ct.c.listed.Min != image.Pt(100, box.Max.Y+int(SpaceXS)) {
			t.Errorf("%d chips: the list is at %v, and the box at %v", n, ct.c.listed, box)
		}
		var x image.Rectangle
		for _, n := range ct.r.AppendSemantics(nil) {
			if n.Desc.Label == "Show the list" {
				x = n.Desc.Bounds
			}
		}
		if x.Empty() || !x.In(image.Rect(box.Max.X-34, box.Min.Y, box.Max.X, box.Min.Y+empty.Dy())) {
			t.Errorf("%d chips: the arrow is at %v, and the box at %v", n, x, box)
		}
		for i, b := range ct.c.chips.boxes {
			for _, o := range ct.c.chips.boxes[:i] {
				if b.Overlaps(o) {
					t.Errorf("%d chips: %v is on %v", n, b, o)
				}
			}
			if b.Max.X > 300 {
				t.Errorf("%d chips: %v is out of the box", n, b)
			}
		}
	}
}

// Ten picks are made and removed with only the keys.
func TestComboboxTen(t *testing.T) {
	ct := newComboTest(Combobox{Several: true})
	ct.items = nil
	for i := range 10 {
		ct.items = append(ct.items, MenuItem{Label: fmt.Sprint("Town ", i)})
	}
	ct.keys(key.NameTab)
	for i := range 10 {
		ct.keys(key.NameDownArrow, key.NameReturn)
		if len(ct.c.Picked) != i+1 {
			t.Fatalf("%d are picked, want %d: %v", len(ct.c.Picked), i+1, ct.c.Picked)
		}
	}
	for i := range 10 {
		ct.keys(key.NameDeleteBackward)
		if len(ct.c.Picked) != 9-i {
			t.Fatalf("%d are picked, want %d: %v", len(ct.c.Picked), 9-i, ct.c.Picked)
		}
	}
}
