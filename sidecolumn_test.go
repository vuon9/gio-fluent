package rime

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// columnTest is a window of some width with a SideColumn, a button in it, and a
// page with a title or none.
type columnTest struct {
	*window
	s          SideColumn
	wide       int
	untitled   bool
	inside     widget.Clickable
	picked     int
	side, page image.Point // how large they were laid out
}

func newColumnTest(wide int) *columnTest {
	ct := &columnTest{wide: wide, s: SideColumn{Title: "Pages"}}
	th := New(true, NewShaper(), Accent{})
	ct.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		ct.side = image.Point{}
		if ct.inside.Clicked(gtx) {
			ct.picked++
			ct.s.Open = false
		}
		gtx.Constraints = layout.Exact(image.Pt(ct.wide, 600))
		return th.SideColumn(gtx, &ct.s, func(gtx layout.Context) layout.Dimensions {
			ct.side = gtx.Constraints.Max
			gtx.Constraints.Min = image.Point{}
			th.NavItem(gtx, &ct.inside, "chat", "Inside", "", false, false)
			return layout.Dimensions{Size: ct.side}
		}, func(gtx layout.Context) layout.Dimensions {
			ct.page = gtx.Constraints.Max
			if !ct.untitled {
				th.TitleBar(gtx, th.PaneTitle("Home"))
			}
			return layout.Dimensions{Size: ct.page}
		})
	}}
	ct.settle()
	return ct
}

func (ct *columnTest) settle() {
	for range 20 {
		ct.frame()
	}
}

// The column gives way to the page, and folds when there is no room for both.
func TestSideColumnFolds(t *testing.T) {
	gap := int(paneGap) // at both sides, and between the two
	for _, tt := range []struct {
		name       string
		wide       int
		set        func(s *SideColumn)
		side, page int
	}{
		{"roomy", 800, nil, 216, 584 - 3*gap},
		{"it gives way", 684 + 3*gap, nil, 204, 480},
		{"as narrow as it gets", 660 + 3*gap, nil, 180, 480},
		{"folded", 659 + 3*gap, nil, 0, 659 + gap},
		{"a page that needs less", 464 + 3*gap, func(s *SideColumn) { s.Page = 280 }, 184, 280},
		{"a wide one", 800, func(s *SideColumn) { s.Size = 260 }, 260, 540 - 3*gap},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ct := newColumnTest(tt.wide)
			if tt.set != nil {
				tt.set(&ct.s)
				ct.settle()
			}
			if ct.side.X != tt.side || ct.page.X != tt.page || ct.s.Folded() != (tt.side == 0) {
				t.Errorf("the column is %d wide, the page %d, folded %v; want %d and %d", ct.side.X, ct.page.X, ct.s.Folded(), tt.side, tt.page)
			}
		})
	}
}

// A folded column opens with its button, also over a page with no title, and
// closes in every way.
func TestSideColumnOpens(t *testing.T) {
	for _, untitled := range []bool{false, true} {
		for _, tt := range []struct {
			name   string
			close  func(ct *columnTest, t *testing.T)
			picked int
		}{
			{"a pick in it", func(ct *columnTest, t *testing.T) { ct.click(t, "Inside") }, 1},
			{"a click beside it", func(ct *columnTest, _ *testing.T) { ct.press(f32.Pt(550, 300)) }, 0},
			{"Esc", func(ct *columnTest, _ *testing.T) {
				ct.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
				ct.frame()
			}, 0},
			{"a larger window", func(ct *columnTest, _ *testing.T) { ct.wide = 790 }, 0},
		} {
			t.Run(tt.name, func(t *testing.T) {
				ct := newColumnTest(600)
				ct.untitled = untitled
				ct.settle()
				ct.click(t, "Pages")
				ct.settle()
				if !ct.s.Open || ct.side.X != 216 {
					t.Fatalf("open %v, and %d wide", ct.s.Open, ct.side.X)
				}
				tt.close(ct, t)
				ct.settle()
				if ct.s.Open || ct.picked != tt.picked {
					t.Errorf("open %v, and picked %d times, want %d", ct.s.Open, ct.picked, tt.picked)
				}
			})
		}
	}
}

// Its button closes it in a window with room for both, and opens it again. In a
// narrow window the button still opens it over the page.
func TestSideColumnCloses(t *testing.T) {
	gap := int(paneGap)
	beside, whole := 584-3*gap, 800-2*gap // the page with the column, and without
	ct := newColumnTest(800)
	is := func(what string, side, page int, button string) {
		t.Helper()
		ct.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(500, 400)}) // or its title shows
		ct.settle()
		if ct.side.X != side || ct.page.X != page {
			t.Errorf("%s: the column is %d wide and the page %d, want %d and %d", what, ct.side.X, ct.page.X, side, page)
		}
		var got []string
		for _, n := range ct.r.AppendSemantics(nil) {
			if l := n.Desc.Label; l == "Pages" || l == "Hide pages" {
				got = append(got, l)
			}
		}
		if s := strings.Join(got, ", "); s != button {
			t.Errorf("%s: its button is %q, want %q", what, s, button)
		}
	}
	is("at first", 216, beside, "Hide pages")
	ct.click(t, "Hide pages")
	if ct.side.X != 216 || ct.page.X <= beside || ct.page.X >= whole {
		t.Errorf("it does not glide: in the next frame the page is %d wide", ct.page.X)
	}
	is("closed", 0, whole, "Pages")
	if ct.s.Folded() || !ct.s.Closed {
		t.Errorf("folded %v and closed %v", ct.s.Folded(), ct.s.Closed)
	}
	ct.wide = 600
	is("closed, in a narrow window", 0, 600-2*gap, "Pages")
	ct.click(t, "Pages")
	is("opened there", 216, 600-2*gap, "Pages")
	ct.wide = 800
	is("and in a wide one again", 0, whole, "Pages")
	ct.click(t, "Pages")
	is("opened", 216, beside, "Hide pages")

	ct.untitled = true
	is("a page with no title", 216, beside, "")
	ct.s.Closed = true
	is("and closed by the app", 0, whole, "Pages")

	for closed, page := range map[bool]int{false: beside, true: whole} { // it does not glide in as the app starts
		ct = newColumnTest(800)
		ct.s = SideColumn{Title: "FAQ", Closed: closed}
		ct.frame()
		if ct.page.X != page {
			t.Errorf("closed %v from the start, the page is %d wide in the first frame, want %d", closed, ct.page.X, page)
		}
	}
	ct.s.Closed = false
	ct.settle()
	ct.click(t, "Hide FAQ")
}

// The gap drags, within what the page leaves, also when there is none.
func TestSideColumnDrags(t *testing.T) {
	defer SetGap("")
	for _, tt := range []struct {
		name string
		gap  PaneGap
		by   float32
		want unit.Dp
	}{
		{"wider", "", 30, 246},
		{"narrower", "", -20, 196},
		{"no narrower than it can be", "", -150, 180},
		{"no wider than the page leaves", "", 300, 320 - 3*paneGap},
		{"with no gap", "none", 30, 246},
	} {
		t.Run(tt.name, func(t *testing.T) {
			SetGap(tt.gap)
			ct := newColumnTest(800)
			from := f32.Pt(216+float32(ct.th.Gap())*1.5+1, 300)
			for _, e := range []struct {
				k  pointer.Kind
				b  pointer.Buttons
				at f32.Point
			}{{pointer.Move, 0, from}, {pointer.Press, pointer.ButtonPrimary, from}, {pointer.Move, pointer.ButtonPrimary, from.Add(f32.Pt(tt.by, 0))}, {pointer.Release, 0, from.Add(f32.Pt(tt.by, 0))}} {
				ct.r.Queue(pointer.Event{Kind: e.k, Source: pointer.Mouse, Buttons: e.b, Position: e.at})
				ct.frame()
			}
			if ct.s.Size != tt.want {
				t.Errorf("it is %v wide, want %v", ct.s.Size, tt.want)
			}
		})
	}
}

// In little room every column of a table keeps some, and a title and the choices
// of a switch stay on one line.
func TestLittleRoom(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	in := func(wide int) layout.Context {
		return layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(wide, 400)}}
	}
	cols := []Column{{Title: "Task"}, {Title: "Status", Width: 120}, {Title: "Started", Width: 170}, {Title: "Time", Width: 90}, {Title: "Cost", Width: 90}}
	for _, tt := range []struct {
		wide int
		want string
	}{
		{800, "[330 120 170 90 90]"},
		{590, "[120 120 170 90 90]"},
		{450, "[119 84 109 69 69]"},
		{250, "[58 48 48 48 48]"},
	} {
		if got := fmt.Sprint(columnWidths(in(tt.wide), cols, nil)); got != tt.want {
			t.Errorf("in %d the columns are %s, want %s", tt.wide, got, tt.want)
		}
	}
	bs := []*widget.Clickable{{}, {}, {}, {}}
	for name, w := range map[string]layout.Widget{
		"PaneTitle": th.PaneTitle("Fix the sign-in redirect"),
		"Segmented": func(gtx layout.Context) layout.Dimensions {
			return th.Segmented(gtx, bs, []string{"All", "Running", "Done", "Failed"}, nil, 0)
		},
	} {
		if d := w(in(120)); d.Size.X > 120 || d.Size.Y > int(ControlHeight) {
			t.Errorf("%s is %v", name, d.Size)
		}
	}
}
