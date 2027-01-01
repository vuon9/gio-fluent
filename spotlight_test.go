package rime

import (
	"slices"
	"testing"

	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
)

// A Spotlight is a bar until something is typed, and then as high as what it found.
func TestSpotlight(t *testing.T) {
	defer SetSize(picked.size)
	items := []MenuItem{{Label: "Notes", Heading: true}, {Icon: "folder", Label: "Hanoi"}, {Label: "Trip to Hội An", Hint: "4 days"}, {Label: "Old trip", Off: true}, {Label: "Triple", Key: "Word"}}
	const down, enter, esc = key.NameDownArrow, key.NameReturn, key.NameEscape
	for _, tc := range []struct {
		name  string
		typed string
		found bool
		keys  []key.Name
		rows  []string // that it shows at the end
		high  int      // the rows it has room for, or 0 for the bar
		pick  int
		open  bool
	}{
		{"opens as a bar", "", false, nil, nil, 0, -1, true},
		{"typing finds, best first", "trip", false, nil, []string{"Trip to Hội An", "Triple", "Old trip"}, 3, -1, true},
		{"enter picks the first", "hoi an", false, []key.Name{enter}, []string{"Trip to Hội An"}, 1, 2, false},
		{"down goes past what is off", "trip", false, []key.Name{down, down, down, enter}, []string{"Trip to Hội An", "Triple", "Old trip"}, 3, 4, false},
		{"letters in order, when nothing else fits", "hni", false, nil, []string{"Hanoi"}, 1, -1, true},
		{"nothing found", "zzz", false, []key.Name{enter}, nil, 1, -1, true},
		{"down shows all, and esc closes", "", false, []key.Name{down, esc}, []string{"Notes", "Hanoi", "Trip to Hội An", "Old trip", "Triple"}, -1, -1, false},
		{"what the app found stays as it is", "x", true, []key.Name{down, enter}, []string{"Notes", "Hanoi", "Trip to Hội An", "Old trip", "Triple"}, -1, 2, false},
	} {
		for _, size := range AllSizes {
			t.Run(tc.name+" "+string(size), func(t *testing.T) {
				SetSize(size)
				s, high, pick := &Spotlight{Found: tc.found}, 0, -1
				s.Show()
				w := &window{th: New(true, NewShaper(), Accent{})}
				w.w = func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X, gtx.Constraints.Max.X = 640, 640
					d, at := w.th.Spotlight(gtx, s, items)
					high = d.Size.Y
					if at >= 0 {
						pick = at
					}
					return d
				}
				w.frame()
				w.frame()
				if tc.typed != "" {
					w.r.Queue(key.EditEvent{Text: tc.typed})
					w.frame()
					if at, ok := w.r.WakeupTime(); !ok || !at.IsZero() {
						t.Error("no other frame comes at once, for what the app finds")
					}
				}
				for _, k := range tc.keys {
					w.r.Queue(key.Event{Name: k, State: key.Press})
					w.frame()
					w.frame()
				}
				want := int(spotlightBar())
				if tc.high > 0 {
					want += 1 + 2*int(SpaceS) + tc.high*int(RowHeight)
				}
				if tc.high >= 0 && high != want {
					t.Errorf("it is %d high, want %d", high, want)
				}
				if high > int(s.High()) {
					t.Errorf("it is %d high, over its High of %v", high, s.High())
				}
				if pick != tc.pick || s.Open != tc.open {
					t.Errorf("it picked %d and is open %v, want %d and %v", pick, s.Open, tc.pick, tc.open)
				}
				var rows []string
				all := w.r.AppendSemantics(nil)
				slices.SortStableFunc(all, func(a, b input.SemanticNode) int { return a.Desc.Bounds.Min.Y - b.Desc.Bounds.Min.Y })
				for _, n := range all {
					if slices.ContainsFunc(items, func(it MenuItem) bool { return it.Label == n.Desc.Label }) {
						rows = append(rows, n.Desc.Label)
					}
				}
				if !slices.Equal(rows, tc.rows) {
					t.Errorf("it shows %q, want %q", rows, tc.rows)
				}
			})
		}
	}
}

// An Esc that comes before the first frame closes it, as it does after that.
func TestSpotlightEarlyEsc(t *testing.T) {
	s, w := new(Spotlight), &window{th: New(true, NewShaper(), Accent{})}
	w.w = func(gtx layout.Context) layout.Dimensions {
		d, _ := w.th.Spotlight(gtx, s, nil)
		return d
	}
	w.frame() // closed
	w.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	s.Show()
	w.frame()
	if s.Open {
		t.Error("it is still open")
	}
}
