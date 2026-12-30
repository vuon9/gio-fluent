package rime

import (
	"fmt"
	"image"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
)

// The keys on the closed button of a Field pick by letter, and open it on the
// picked item.
func TestSelectKeys(t *testing.T) {
	const down, up, enter, space, esc = key.NameDownArrow, key.NameUpArrow, key.NameReturn, key.NameSpace, key.NameEscape
	for _, tt := range []struct {
		id    string
		start int // what is picked, -1 for nothing
		stay  bool
		keys  []key.Name
		want  int
		open  bool
	}{
		{"a letter picks", -1, false, []key.Name{"S"}, 2, false},
		{"the same letter goes on", 2, false, []key.Name{"S"}, 3, false},
		{"more letters", -1, false, []key.Name{"S", "W", "I"}, 3, false},
		{"no such name", 1, false, []key.Name{"X"}, 1, false},
		{"past one that is off", 0, false, []key.Name{"D"}, 0, false},
		{"Down opens on the picked one", 1, false, []key.Name{down, down, enter}, 2, false},
		{"Enter does too", 1, false, []key.Name{enter, up, enter}, 0, false},
		{"Down with none starts at the first", -1, false, []key.Name{down, enter}, 0, false},
		{"Up with none starts at the last", -1, false, []key.Name{up, enter}, 3, false},
		{"Esc picks nothing", 1, false, []key.Name{down, down, esc}, 1, false},
		{"with several, a letter picks none", -1, true, []key.Name{"S"}, -1, false},
		{"and Down opens it", -1, true, []key.Name{down, down, space}, 1, true},
	} {
		t.Run(tt.id, func(t *testing.T) {
			picked := tt.start
			th, m, now := New(true, NewShaper(), Accent{}), &Menu{Title: "Country", Field: true, Hint: "Pick one"}, time.Unix(1000, 0)
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				gtx.Now = now
				items := []MenuItem{{Label: "Denmark"}, {Label: "Norway"}, {Label: "Sweden"}, {Label: "Switzerland"}, {Label: "Dominica", Off: true}}
				label := ""
				for i := range items {
					items[i].Stay = tt.stay
					if items[i].Checked = i == picked; items[i].Checked {
						label = items[i].Label
					}
				}
				d, i := th.Menu(gtx, m, "", label, items, false)
				if i >= 0 {
					picked = i
				}
				return d
			}}
			s.frame()
			s.r.Source().Execute(key.FocusCmd{Tag: &m.button})
			s.frame()
			s.frame()
			for _, k := range tt.keys {
				now = now.Add(100 * time.Millisecond)
				s.pressed(k)
			}
			if picked != tt.want || m.Open != tt.open {
				t.Errorf("picked %d, open %v; want %d, %v", picked, m.Open, tt.want, tt.open)
			}
		})
	}
}

// A Field opens with the picked item over its text, wherever that is in the
// list, but inside the window.
func TestSelectOver(t *testing.T) {
	th, m, picked := New(true, NewShaper(), Accent{}), &Menu{Title: "Size", Field: true}, 0
	names := []string{"Small", "Medium", "Large", "Huge"}
	top := 300
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		items := make([]MenuItem, len(names))
		for i, n := range names {
			items[i] = MenuItem{Label: n, Checked: i == picked}
		}
		return layout.Inset{Top: 0, Left: 100}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(1, top)} }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					d, _ := th.Menu(gtx, m, "", names[picked], items, false)
					return d
				}))
		})
	}}
	texts := func() (out []image.Point) { // the button's, then the item's
		for _, n := range s.r.AppendSemantics(nil) {
			if n.Desc.Label == names[picked] {
				out = append(out, n.Desc.Bounds.Min)
			}
		}
		return out
	}
	for picked = range names {
		m.Open = false
		s.frame()
		s.frame()
		s.clickText(t, names[picked])
		at := texts()
		if len(at) != 2 {
			t.Fatalf("%s is there %d times", names[picked], len(at))
		}
		if d := at[1].Sub(at[0]); d.X != 0 || d.Y < -2 || d.Y > 2 {
			t.Errorf("%s in the list is %v from the button's", names[picked], d)
		}
		s.keys(key.NameEscape)
	}
	top, picked = 4, 3
	s.frame()
	s.clickText(t, names[picked])
	if m.box.Min.Add(m.org).Y < edge {
		t.Errorf("it is at %v, out of the window", m.box.Add(m.org))
	}
}

// The button of a Field with several picks says as many as it has room for and
// how many more there are, always on one line.
func TestSelectSeveral(t *testing.T) {
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday"}
	for _, tt := range []struct {
		id    string
		width int
		label string
		on    []int
		want  string
	}{
		{"one", 400, "", []int{1}, "Tuesday"},
		{"all fit", 500, "", []int{0, 1, 2, 3, 4}, "Monday, Tuesday, Wednesday, Thursday, Friday"},
		{"some fit", 200, "", []int{0, 1, 2, 3, 4}, "Monday, Tuesday +3"},
		{"one fits", 130, "", []int{0, 1, 2, 3, 4}, "Monday +4"},
		{"not even one", 90, "", []int{2, 3}, "Wednesday +1"},
		{"none", 220, "", nil, "Any day"},
		{"the app's own words", 220, "5 days", []int{0, 1, 2, 3, 4}, "5 days"},
		{"and too many of them", 160, "Every day of the week but Sunday", []int{0}, "Every day of the week but Sunday"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, m := New(true, NewShaper(), Accent{}), &Menu{Field: true, Hint: "Any day"}
			items := make([]MenuItem, len(days))
			for i, d := range days {
				items[i] = MenuItem{Label: d, Stay: true}
			}
			for _, i := range tt.on {
				items[i].Checked = true
			}
			var d layout.Dimensions
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = tt.width
				d, _ = th.Menu(gtx, m, "", tt.label, items, false)
				return d
			}}
			s.frame()
			got := ""
			for _, n := range s.r.AppendSemantics(nil) {
				got += n.Desc.Label
			}
			if got != tt.want {
				t.Errorf("it says %q, want %q", got, tt.want)
			}
			if d.Size.X > tt.width || d.Size.Y > int(ControlHeight) {
				t.Errorf("it is %v, in a width of %d", d.Size, tt.width)
			}
		})
	}
}

// A closed Field takes hardly longer with many items.
func BenchmarkSelectClosed(b *testing.B) {
	for _, n := range []int{10, 1000, 10_000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			th, m := New(true, NewShaper(), Accent{}), &Menu{Field: true}
			items := make([]MenuItem, n)
			for i := range items {
				items[i].Label = fmt.Sprint("Item ", i)
			}
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				d, _ := th.Menu(gtx, m, "", "Item 1", items, false)
				return d
			}}
			for b.Loop() {
				s.frame()
			}
		})
	}
}
