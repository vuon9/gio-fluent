package rime

import (
	"slices"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
)

// An item with a list inside opens it, in the Palette and in the Spotlight. Each
// way back leads to what was typed and picked there.
func TestLookInside(t *testing.T) {
	items := []MenuItem{{Label: "Settings"}, {Label: "Gone", Off: true, Sub: []MenuItem{{Label: "Lost"}}},
		{Label: "Look", Sub: []MenuItem{{Label: "Light"}, {Label: "Dark"}, {Label: "Accent", Sub: []MenuItem{{Label: "Rose"}, {Label: "Blue"}}}}},
		{Label: "Language", Sub: []MenuItem{{Label: "Tiếng Việt"}, {Label: "English"}}}}
	const enter, down, back, esc = key.NameReturn, key.NameDownArrow, key.NameDeleteBackward, key.NameEscape
	for _, tc := range []struct {
		name   string
		does   []any // what is typed, as a string, the keys, and a click on what has a label
		path   []int // that is picked
		typed  string
		picked string // the label of the lit one, while it is open
		closed bool
	}{
		{"a list opens", []any{"look", enter}, nil, "", "Light", false},
		{"one in a list", []any{"look", enter, down, enter}, []int{2, 1}, "", "", true},
		{"typing finds only what is in it", []any{"look", enter, "ish"}, nil, "ish", "", false},
		{"a list in a list", []any{"look", enter, "acc", enter, down, enter}, []int{2, 2, 1}, "", "", true},
		{"found from outside", []any{"rose", enter}, []int{2, 2, 0}, "rose", "", true},
		{"found from outside, with the list's name", []any{"look dark", enter}, []int{2, 1}, "look dark", "", true},
		{"a list found from outside", []any{"accent", enter, enter}, []int{2, 2, 0}, "", "", true},
		{"backspace goes back", []any{"la", enter, back}, nil, "la", "Language", false},
		{"backspace deletes first", []any{"look", enter, "d", back}, nil, "", "Light", false},
		{"esc goes back, then closes", []any{"look", enter, esc, esc}, nil, "look", "", true},
		{"back from a list found from outside", []any{"accent", enter, esc}, nil, "accent", "Accent", false},
		{"a click on a name goes back", []any{"look", enter, "acc", enter, click("Look")}, nil, "look", "Look", false},
		{"a click on the last name goes back one list", []any{"look", enter, "acc", enter, click("Accent")}, nil, "acc", "Accent", false},
		{"a click opens a list, and the keys stay", []any{"look", click("Look"), "dark", enter}, []int{2, 1}, "dark", "", true},
		{"what is off has nothing inside", []any{"lost", enter}, nil, "lost", "", false},
		{"none is picked with no list", []any{"sett", enter}, []int{0}, "sett", "", true},
	} {
		for _, part := range []string{"Palette", "Spotlight"} {
			t.Run(part+" "+tc.name, func(t *testing.T) {
				p, s := new(Palette), new(Spotlight)
				w := &window{th: New(true, NewShaper(), Accent{})}
				var path []int
				l, open := &p.lookup, func() bool { return p.Open }
				w.w = func(gtx layout.Context) layout.Dimensions {
					if at := w.th.Palette(gtx, p, items); at >= 0 {
						path = append([]int{at}, p.SubPath...)
					}
					return layout.Dimensions{}
				}
				p.Show()
				if part == "Spotlight" {
					l, open = &s.lookup, func() bool { return s.Open }
					w.w = func(gtx layout.Context) layout.Dimensions {
						d, at := w.th.Spotlight(gtx, s, items)
						if at >= 0 {
							path = append([]int{at}, s.SubPath...)
						}
						return d
					}
					s.Show()
				}
				w.frame()
				w.frame()
				for _, do := range tc.does {
					switch do := do.(type) {
					case string:
						end := key.Range{Start: l.search.Len(), End: l.search.Len()}
						w.r.Queue(key.EditEvent{Range: end, Text: do})
						end.Start, end.End = end.End+len([]rune(do)), end.End+len([]rune(do))
						w.r.Queue(key.SelectionEvent(end))
						w.frame()
						w.frame()
					case key.Name:
						w.keys(do)
					case click:
						i := slices.IndexFunc(w.r.AppendSemantics(nil), func(n input.SemanticNode) bool { return n.Desc.Label == string(do) })
						if i < 0 {
							t.Fatalf("nothing says %q", do)
						}
						w.press(layout.FPt(w.r.AppendSemantics(nil)[i].Desc.Bounds.Min).Add(f32.Pt(3, 8))) // the room of a text is higher than the text
						w.frame()
					}
				}
				if !slices.Equal(path, tc.path) {
					t.Errorf("it picked %v, want %v", path, tc.path)
				}
				if open() == tc.closed {
					t.Errorf("it is open %v", open())
				}
				if got := l.search.Text(); got != tc.typed {
					t.Errorf("%q is typed, want %q", got, tc.typed)
				}
				if tc.picked != "" {
					now := l.look(items, false, false)
					if got := now.all[now.can[l.at]].Label; got != tc.picked {
						t.Errorf("%q is picked, want %q", got, tc.picked)
					}
				}
				if open() && !w.r.Source().Focused(&l.search) {
					t.Error("the search box does not have the keys")
				}
			})
		}
	}
}

type click string

// With Flat all lists are in one, and a pick in them returns the same path.
func TestLookFlat(t *testing.T) {
	items := []MenuItem{{Label: "Do", Heading: true}, {Label: "Settings"},
		{Label: "Look", Sub: []MenuItem{{Label: "Light"}, {Label: "Accent", Sub: []MenuItem{{Label: "Rose"}, {Label: "Blue"}}}}}, {Label: "Quit"}}
	for _, tc := range []struct {
		typed string
		down  int
		want  []string // that it lists
		path  []int
	}{
		{"", 3, []string{"Do", "Settings", "Look › Light", "Look › Accent › Rose", "Look › Accent › Blue", "Quit"}, []int{2, 1, 1}},
		{"rose", 0, []string{"Look › Accent › Rose"}, []int{2, 1, 0}},
		{"qu", 0, []string{"Quit"}, []int{3}},
	} {
		p := &Palette{Flat: true}
		p.Show()
		var path []int
		w := &window{th: New(true, NewShaper(), Accent{})}
		w.w = func(gtx layout.Context) layout.Dimensions {
			if at := w.th.Palette(gtx, p, items); at >= 0 {
				path = append([]int{at}, p.SubPath...)
			}
			return layout.Dimensions{}
		}
		w.frame()
		w.r.Queue(key.EditEvent{Text: tc.typed})
		w.frame()
		w.frame()
		now := p.look(items, false, true)
		var got []string
		for _, i := range now.found {
			got = append(got, now.all[i].within+now.all[i].Label)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%q lists %q, want %q", tc.typed, got, tc.want)
		}
		for range tc.down {
			w.keys(key.NameDownArrow)
		}
		w.keys(key.NameReturn)
		if !slices.Equal(path, tc.path) || p.Open {
			t.Errorf("%q picks %v, want %v, and it is open %v", tc.typed, path, tc.path, p.Open)
		}
	}
}
