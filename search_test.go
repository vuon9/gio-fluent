package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/widget"
)

// searchTest is a window with a Toolbar of a button and a Search, and a button
// under it.
type searchTest struct {
	*barTest
	s    Search
	wide int
	high int // it was at the most, and at the least
	low  int
}

func newSearchTest() *searchTest {
	st := &searchTest{barTest: &barTest{}, low: 100}
	th := New(true, NewShaper(), Accent{})
	st.window = &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.Toolbar(gtx, &st.t, func(gtx layout.Context) layout.Dimensions {
					return th.IconButton(gtx, &st.bold, Subtle, "add", "Bold", false)
				}, func(gtx layout.Context) layout.Dimensions {
					d := th.Search(gtx, &st.s)
					st.wide = d.Size.X
					st.high = max(st.high, d.Size.Y)
					st.low = min(st.low, d.Size.Y)
					return d
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.IconButton(gtx, &st.after, Subtle, "add", "After", false)
			}))
	}}
	st.rest()
	return st
}

// rest lets it glide until it is there.
func (st *searchTest) rest() {
	for range 40 {
		st.now = st.now.Add(20 * time.Millisecond)
		st.frame()
	}
}

func (st *searchTest) is(t *testing.T, what string, open bool, text, focus string) {
	t.Helper()
	st.rest()
	high := int(ControlHeight)
	wide := high
	if open {
		wide = int(searchWide)
	}
	got := st.name(st.r.Source().Focus())
	switch st.r.Source().Focus() {
	case &st.s.Editor:
		got = "field"
	case &st.s.icon:
		got = "icon"
	}
	if st.high != high || st.low != high {
		t.Errorf("%s: it was %d to %d high, and a button is %d", what, st.low, st.high, high)
	}
	if st.s.Open != open || st.wide != wide || st.s.Text() != text || got != focus {
		t.Errorf("%s: open %v, %d wide, %q, the keys are at %s; want %v, %d, %q, %s", what, st.s.Open, st.wide, st.s.Text(), got, open, wide, text, focus)
	}
}

func (st *searchTest) typed(text string) {
	st.r.Queue(key.EditEvent{Text: text})
	st.frame()
}

func TestSearch(t *testing.T) {
	st := newSearchTest()
	st.is(t, "at first", false, "", "none")
	st.click(t, "Search")
	st.is(t, "after a click", true, "", "field")
	st.typed("abc")
	st.is(t, "typed", true, "abc", "field")
	st.press(f32.Pt(600, 500))
	st.is(t, "a click beside it, with a text", true, "abc", "field")
	st.key(key.NameEscape, 0)
	st.is(t, "Esc", false, "", "icon")

	st.pressed(key.NameReturn)
	st.is(t, "Enter on the icon", true, "", "field")
	st.press(f32.Pt(600, 500))
	st.is(t, "a click beside it, empty", false, "", "none")

	st.s.Open = true
	st.is(t, "opened by the app", true, "", "field")
	st.typed("abc")
	st.click(t, "Close the search")
	st.is(t, "its button", false, "", "icon")
}

// In a toolbar it is one of the controls, open and closed.
func TestSearchInToolbar(t *testing.T) {
	st := newSearchTest()
	st.key(key.NameTab, 0)
	st.is(t, "Tab", false, "", "bold")
	st.key(key.NameRightArrow, 0)
	st.is(t, "Right", false, "", "icon")
	st.pressed(key.NameReturn)
	st.is(t, "Enter", true, "", "field")
	st.key(key.NameTab, 0)
	st.is(t, "Tab out of it", false, "", "after")
	st.key(key.NameTab, key.ModShift)
	st.is(t, "and back", false, "", "icon")
	st.pressed(key.NameReturn)
	st.key(key.NameLeftArrow, 0)
	st.is(t, "Left out of it", false, "", "bold")
	st.key(key.NameRightArrow, 0)
	st.pressed(key.NameReturn)
	st.typed("abc")
	st.key(key.NameTab, 0)
	st.is(t, "Tab out of it with a text", true, "abc", "after")
}

// It grows and shrinks step by step.
func TestSearchGlides(t *testing.T) {
	st := newSearchTest()
	st.click(t, "Search")
	was := st.wide
	for range 30 {
		st.now = st.now.Add(16 * time.Millisecond)
		st.frame()
		if st.wide < was || st.wide-was > 80 {
			t.Errorf("from %d to %d wide in one frame", was, st.wide)
		}
		was = st.wide
	}
}

// Esc closes the search first, and then the dialog it is in.
func TestSearchInDialog(t *testing.T) {
	th, s, d := New(true, NewShaper(), Accent{}), &Search{Open: true}, &Dialog{Title: "Files", Open: true}
	w := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		th.Dialog(gtx, d, func(gtx layout.Context) layout.Dimensions { return th.Search(gtx, s) })
		return layout.Dimensions{}
	}}
	for range 3 {
		w.frame()
	}
	w.r.Source().Execute(key.FocusCmd{Tag: &s.Editor})
	w.frame()
	w.frame()
	w.keys(key.NameEscape)
	if s.Open || !d.Open {
		t.Fatalf("Esc once: the search is open %v, and the dialog %v", s.Open, d.Open)
	}
	w.keys(key.NameEscape)
	if d.Open {
		t.Error("Esc twice, and the dialog is still open")
	}
}

// It opens away from the side it is held at. The other end stays, and so does
// what is beside it there.
func TestSearchSides(t *testing.T) {
	for _, tt := range []struct {
		id    string
		first bool // the search is before the button
		side  layout.Direction
		at    func(search, button image.Rectangle) [2]int // what stays
	}{
		{"to the right", false, layout.W, func(s, b image.Rectangle) [2]int { return [2]int{s.Min.X, b.Min.X} }},
		{"to the left", true, layout.E, func(s, b image.Rectangle) [2]int { return [2]int{s.Max.X, b.Min.X} }},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, s := New(true, NewShaper(), Accent{}), &Search{}
			var button widget.Clickable
			var bar Toolbar
			row := []layout.Widget{func(gtx layout.Context) layout.Dimensions {
				return th.IconButton(gtx, &button, Subtle, "add", "New", false)
			},
				func(gtx layout.Context) layout.Dimensions {
					return th.press(gtx, new(widget.Clickable), semantic.Button, "All of it", 0, func(gtx layout.Context) layout.Dimensions { return th.Search(gtx, s) })
				}}
			if tt.first {
				row[0], row[1] = row[1], row[0]
			}
			w := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return tt.side.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.Toolbar(gtx, &bar, row...) })
			}}
			places := func() (search, button image.Rectangle) {
				for _, n := range w.r.AppendSemantics(nil) {
					switch n.Desc.Label {
					case "All of it":
						search = n.Desc.Bounds
					case "New":
						button = n.Desc.Bounds
					}
				}
				return search, button
			}
			w.frame()
			w.frame()
			was := tt.at(places())
			s.Open = true
			for frame := range 40 {
				w.now = w.now.Add(16 * time.Millisecond)
				w.frame()
				if got := tt.at(places()); got != was {
					t.Fatalf("frame %d: it moved from %v to %v", frame, was, got)
				}
			}
			if search, _ := places(); search.Dx() != 200 {
				t.Errorf("it is at %v, and did not open", search)
			}
		})
	}
}
