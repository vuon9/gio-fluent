package rime

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// tableBench is a table of n rows with boxes, 400 wide, with room for 10 rows, and
// what a mouse does to it.
type tableBench struct {
	th      *Theme
	t       Table
	n       int
	on      map[int]bool
	cols    []Column
	clicked []int
	asked   int // cells
	r       input.Router
	now     time.Time
}

func newTableBench(n int) *tableBench {
	b := &tableBench{th: New(true, NewShaper(), Accent{}), t: Table{Boxes: true}, n: n, cols: []Column{{Title: "Name"}}, on: map[int]bool{}, now: time.Unix(1000, 0)}
	b.frame()
	return b
}

func (b *tableBench) frame() {
	b.now = b.now.Add(20 * time.Millisecond)
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Now: b.now, Source: b.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, b.top()+10*b.row()))}
	picked := func(row int) bool { return b.on[row] }
	b.t.Sorted(gtx, b.cols)
	if i := b.t.Clicked(gtx, b.n); i >= 0 {
		b.clicked = append(b.clicked, i)
	}
	from, to, on := b.t.Picks(gtx, b.n, picked)
	for i := from; i < to; i++ {
		if b.on[i] = on; !on {
			delete(b.on, i)
		}
	}
	b.t.Picked = len(b.on)
	b.th.Table(gtx, &b.t, b.cols, b.n, picked, func(gtx layout.Context, row, _ int) layout.Dimensions {
		b.asked++
		return b.th.Line(Body, b.th.Fg1, fmt.Sprint("name ", row)).Layout(gtx)
	})
	b.r.Frame(ops)
}

// row is how high a row is.
func (b *tableBench) row() int { h, _ := b.t.heights(); return int(h) }

// top is where the rows start.
func (b *tableBench) top() int { _, h := b.t.heights(); return int(h) + 1 }

// title is where the title of a column takes a click.
func (b *tableBench) title(t *testing.T, name string) image.Rectangle {
	t.Helper()
	nodes := b.r.AppendSemantics(nil)
	for _, n := range nodes {
		if n.Desc.Label == name {
			return nodes[slices.IndexFunc(nodes, func(o input.SemanticNode) bool { return o.ID == n.ParentID })].Desc.Bounds
		}
	}
	t.Fatal("no title", name)
	return image.Rectangle{}
}

// settle waits until nothing glides.
func (b *tableBench) settle() {
	for range 25 {
		b.frame()
	}
}

func (b *tableBench) send(k pointer.Kind, x, y float32, mods key.Modifiers) {
	btn := pointer.ButtonPrimary
	if k == pointer.Release {
		btn = 0
	}
	b.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: btn, Position: f32.Pt(x, y), Modifiers: mods})
	b.frame()
}

// box clicks the box of the row that is place down in the view, or for -1 the
// one over them.
func (b *tableBench) box(place int, mods key.Modifiers) { b.click(20, place, mods) }

func (b *tableBench) click(x float32, place int, mods key.Modifiers) {
	y := float32(b.top()) + float32(b.row())*(float32(place)+.5)
	if place < 0 {
		y = 17
	}
	b.send(pointer.Press, x, y, mods)
	b.send(pointer.Release, x, y, mods)
}

func TestTablePicks(t *testing.T) {
	const shift = key.ModShift
	for _, tc := range []struct {
		name    string
		do      func(b *tableBench)
		picked  string // the rows, from and to
		clicked string
	}{
		{"a box", func(b *tableBench) { b.box(2, 0) }, "2", "[]"},
		{"a box twice", func(b *tableBench) { b.box(2, 0); b.box(2, 0) }, "", "[]"},
		{"a row", func(b *tableBench) { b.click(200, 2, 0) }, "", "[2]"},
		{"all", func(b *tableBench) { b.box(-1, 0) }, "0 to 49999", "[]"},
		{"all, with some picked", func(b *tableBench) { b.box(3, 0); b.box(-1, 0) }, "0 to 49999", "[]"},
		{"all twice", func(b *tableBench) { b.box(-1, 0); b.box(-1, 0) }, "", "[]"},
		{"all but one", func(b *tableBench) { b.box(-1, 0); b.box(0, 0) }, "1 to 49999", "[]"},
		{"a range", func(b *tableBench) { b.box(2, 0); b.box(6, shift) }, "2 to 6", "[]"},
		{"a range upward", func(b *tableBench) { b.box(6, 0); b.box(2, shift) }, "2 to 6", "[]"},
		{"a range to clear", func(b *tableBench) { b.box(-1, 0); b.box(0, 0); b.box(4, shift) }, "5 to 49999", "[]"},
		{"a range over many rows", func(b *tableBench) { b.box(0, 0); b.t.list.Position.First = 30_000; b.frame(); b.box(0, shift) }, "0 to 30000", "[]"},
		{"Shift with no click before", func(b *tableBench) { b.box(4, shift) }, "4", "[]"},
		{"Shift after the rows changed", func(b *tableBench) { b.box(1, 0); b.n = 20; b.frame(); b.box(4, shift) }, "1, 4", "[]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newTableBench(50_000)
			tc.do(b)
			var got []string
			for i := 0; i < 50_000; i++ {
				if from := i; b.on[i] {
					for b.on[i+1] {
						i++
					}
					if got = append(got, fmt.Sprint(from)); i > from {
						got[len(got)-1] += fmt.Sprint(" to ", i)
					}
				}
			}
			if s := strings.Join(got, ", "); s != tc.picked || fmt.Sprint(b.clicked) != tc.clicked {
				t.Fatalf("picked %q, not %q; clicked rows %v, not %s", s, tc.picked, b.clicked, tc.clicked)
			}
		})
	}
}

// A table has the heights of the app's size, or those of its own.
func TestTableSize(t *testing.T) {
	defer SetSize(picked.size)
	for _, tc := range []struct {
		app, own  Size
		head, row int
	}{
		{"", "", 34, 42},
		{"", "compact", 28, 30},
		{"", "dense", 26, 26},
		{"compact", "", 28, 30},
		{"compact", "dense", 26, 26},
		{"dense", "", 26, 26},
		{"dense", "roomy", 34, 42},
	} {
		t.Run(fmt.Sprintf("%q in %q", tc.own, tc.app), func(t *testing.T) {
			SetSize(tc.app)
			b := newTableBench(50)
			b.t.Size = tc.own
			b.frame()
			for _, at := range []struct{ y, row int }{
				{tc.head - 1, -1}, {tc.head + 2, 0}, {tc.head + tc.row, 0}, {tc.head + tc.row + 2, 1}, {tc.head + 9*tc.row, 8}, {tc.head + 9*tc.row + 2, 9},
			} {
				b.clicked = []int{}
				b.send(pointer.Press, 200, float32(at.y), 0)
				b.send(pointer.Release, 200, float32(at.y), 0)
				if want := []int{at.row}[max(-at.row, 0):]; !slices.Equal(b.clicked, want) {
					t.Errorf("a click %d from the top was on %v, want %v", at.y, b.clicked, want)
				}
			}
		})
	}
}

// With Unsorted no title has an arrow, and the first click on any column sorts
// it upward.
func TestTableUnsorted(t *testing.T) {
	b := newTableBench(5)
	b.cols = []Column{{Title: "Name", Sort: true}, {Title: "Size", Sort: true}}
	b.frame()
	arrow := b.title(t, "Name").Dx()
	b.t.SortBy = Unsorted
	b.frame()
	plain := map[string]int{"Name": b.title(t, "Name").Dx(), "Size": b.title(t, "Size").Dx()}
	if plain["Name"] >= arrow {
		t.Error("a title has an arrow before a click")
	}
	for _, tc := range []struct {
		click string
		by    int
		desc  bool
	}{{"Name", 0, false}, {"Name", 0, true}, {"Size", 1, false}} {
		at := b.title(t, tc.click).Min.Add(image.Pt(5, 5))
		b.send(pointer.Press, float32(at.X), float32(at.Y), 0)
		b.send(pointer.Release, float32(at.X), float32(at.Y), 0)
		b.frame()
		if b.t.SortBy != tc.by || b.t.Desc != tc.desc {
			t.Errorf("a click on %s sorts by column %d, down %v, want %d, %v", tc.click, b.t.SortBy, b.t.Desc, tc.by, tc.desc)
		}
		for i, c := range b.cols {
			if has := b.title(t, c.Title).Dx() > plain[c.Title]; has != (i == tc.by) {
				t.Errorf("after a click on %s, the title %s has an arrow: %v", tc.click, c.Title, has)
			}
		}
	}
}

// The bar brings any of many rows into view, and only those are kept.
func TestTableBar(t *testing.T) {
	const x = 394
	b := newTableBench(50_000)
	top := float32(b.top() + 1)
	bottom := top + 10*float32(b.row()) - 2
	at := func(what string, from, to int) {
		t.Helper()
		if f := b.t.list.Position.First; f < from || f > to {
			t.Errorf("%s: row %d is at the top, not %d to %d", what, f, from, to)
		}
		if n := len(b.t.rows); n > 15 {
			t.Errorf("%s: %d rows are kept", what, n)
		}
	}
	b.send(pointer.Press, x, top+5, 0)
	at("a press on the thumb", 0, 0)
	b.send(pointer.Move, x, (top+bottom)/2-9, 0)
	at("dragged to the middle", 24_000, 26_000)
	b.send(pointer.Move, x, bottom+300, 0)
	at("dragged past the end", 49_990, 49_990)
	b.send(pointer.Move, x, top-300, 0)
	at("dragged past the start", 0, 0)
	b.send(pointer.Release, x, top, 0)
	b.send(pointer.Press, x, top+(bottom-top)/4, 0)
	b.send(pointer.Release, x, top+(bottom-top)/4, 0)
	at("a press beside the thumb", 10_000, 13_000)
	first := b.t.list.Position.First
	b.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(x, 200), Scroll: f32.Pt(0, 10*float32(b.row()))})
	b.frame()
	b.frame()
	at("the wheel over the bar", first+10, first+10)
	if len(b.clicked) != 0 || len(b.on) != 0 {
		t.Error("the bar pressed what is under it", b.clicked, b.on)
	}
}

// A fling asks for the cells it stops at, not for those it passes.
func TestTableFling(t *testing.T) {
	b := newTableBench(50_000)
	for _, tc := range []struct {
		by    float32 // rows
		first int     // the row at the top after it
	}{{10, 10}, {1000, 1010}, {10_000, 11_010}, {-1000, 10_010}, {-.5, 10_009}, {23_810, 33_819}, {23_810, 49_990}, {-10, 49_980}, {-23_810, 26_170}, {-23_810, 2_360}, {-23_810, 0}} {
		b.asked = 0
		b.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(200, 200), Scroll: f32.Pt(0, tc.by*float32(b.row()))})
		b.frame()
		if got := b.t.list.Position.First; got != tc.first || b.asked > 40 {
			t.Errorf("scrolled by %v rows: row %d is at the top, not %d, and %d cells were asked for", tc.by, got, tc.first, b.asked)
		}
	}
}

// The arrows go from the row that was clicked to others, and scroll to them.
func TestTableKeys(t *testing.T) {
	const up, down, pageUp, pageDown, home, end = key.NameUpArrow, key.NameDownArrow, key.NamePageUp, key.NamePageDown, key.NameHome, key.NameEnd
	for _, tc := range []struct {
		name  string
		click float32 // where on row 2: 20 is its box
		keys  []key.Name
		on    int  // the row with the keys at the end
		first int  // the row at the top
		fast  bool // the next key comes while the rows still glide
	}{
		{"down", 200, []key.Name{down}, 3, 0, false},
		{"up", 200, []key.Name{up}, 1, 0, false},
		{"up past the first", 200, []key.Name{up, up, up, up}, 0, 0, false},
		{"down to the last in view", 200, []key.Name{down, down, down, down, down, down, down}, 9, 0, false},
		{"down past the view", 200, []key.Name{down, down, down, down, down, down, down, down, down}, 11, 2, false},
		{"a page", 200, []key.Name{pageDown}, 12, 3, false},
		{"a page and back", 200, []key.Name{pageDown, pageDown, pageUp}, 12, 12, false},
		{"the end", 200, []key.Name{end}, 49_999, 49_990, false},
		{"the end and up", 200, []key.Name{end, up, down, down}, 49_999, 49_990, false},
		{"the end and home", 200, []key.Name{end, home}, 0, 0, false},
		{"boxes", 20, []key.Name{down, down}, 4, 0, false},
		{"pages while it glides", 200, []key.Name{pageDown, pageDown, pageDown}, 32, 23, true},
		{"boxes while it glides", 20, []key.Name{pageDown, end, down}, 49_999, 49_990, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newTableBench(50_000)
			b.click(tc.click, 2, 0)
			b.clicked, b.on = nil, map[int]bool{}
			press := func(names ...key.Name) {
				for _, k := range names {
					b.r.Queue(key.Event{Name: k, State: key.Press}, key.Event{Name: k, State: key.Release})
					b.frame()
					if !tc.fast {
						b.settle()
					}
				}
				b.settle()
			}
			press(key.NameSpace) // still the app's
			if len(b.clicked)+len(b.on) > 0 {
				t.Fatal("Space after a click clicked again:", b.clicked, b.on)
			}
			press(tc.keys...)
			if got := b.t.list.Position.First; got != tc.first {
				t.Errorf("row %d is at the top, not %d", got, tc.first)
			}
			press(key.NameSpace)
			got := b.clicked
			if tc.click < 42 {
				for row := range b.on {
					got = append(got, row)
				}
			}
			if fmt.Sprint(got) != fmt.Sprint([]int{tc.on}) {
				t.Errorf("the keys are on %v, not %d", got, tc.on)
			}
		})
	}
}

// A line between two titles drags. The columns beside them stay, and those
// with no width still grow with the window.
func TestTableResize(t *testing.T) {
	cols := []Column{{Title: "Name", Sort: true}, {Title: "Kind"}, {Title: "Size", Width: 80, Sort: true}, {Title: "Date", Width: 60}}
	for _, tc := range []struct {
		name     string
		from, to float32
		want     string // the widths, 400 in all
		wider    string // in 500
	}{
		{"nothing", 300, 300, "130 130 80 60", "180 180 80 60"},
		{"two that share", 130, 160, "160 100 80 60", "221 138 80 60"},
		{"one that shares and one that does not", 260, 240, "130 110 100 60", "184 155 100 60"},
		{"two that do not", 340, 350, "130 130 90 50", "180 180 90 50"},
		{"held beside the line", 134, 164, "160 100 80 60", "221 138 80 60"},
		{"too far to the right", 130, 390, "212 48 80 60", "293 66 80 60"},
		{"too far to the left", 340, 0, "130 130 48 92", "180 180 48 92"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newTableBench(5) // no bar beside them
			b.t.Boxes, b.t.Resize, b.cols = false, true, cols
			b.frame()
			b.send(pointer.Press, tc.from, 17, 0)
			b.send(pointer.Move, (tc.from+tc.to)/2, 17, 0)
			b.send(pointer.Move, tc.to, 100, 0)
			b.send(pointer.Release, tc.to, 100, 0)
			b.send(pointer.Move, 200, 17, 0) // no longer held
			widths := func(w int) string {
				gtx := layout.Context{Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(w, 455))}
				return strings.Trim(fmt.Sprint(columnWidths(gtx, cols, b.t.Widths)), "[]")
			}
			if got := widths(400); got != tc.want {
				t.Errorf("widths %s, not %s", got, tc.want)
			}
			if got := widths(500); got != tc.wider {
				t.Errorf("in a wider window %s, not %s", got, tc.wider)
			}
			if b.t.Sorted(layout.Context{}, cols) {
				t.Error("a drag sorted")
			}
		})
	}
}

// In little room the columns with Goes are not shown, the lowest number first. The
// others keep their titles, their cells and what a click or a drag does.
func TestTableGoes(t *testing.T) {
	cols := []Column{{Title: "Name", Sort: true}, {Title: "Kind", Width: 100, Sort: true, Goes: 2}, {Title: "Date", Width: 100, Sort: true, Goes: 1}, {Title: "Size", Width: 80, Sort: true}}
	var tb Table
	var asked map[int]bool
	wide := 0
	th := New(true, NewShaper(), Accent{})
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(wide, 300))
		tb.Sorted(gtx, cols)
		asked = map[int]bool{}
		return th.Table(gtx, &tb, cols, 3, func(int) bool { return false }, func(gtx layout.Context, _, col int) layout.Dimensions {
			asked[col] = true
			return th.Line(Body, th.Fg1, "a cell").Layout(gtx)
		})
	}}
	drag := func(from, to float32) {
		for i, x := range []float32{from, (from + to) / 2, to, to} {
			k := []pointer.Kind{pointer.Press, pointer.Move, pointer.Move, pointer.Release}[i]
			s.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 17)})
			s.frame()
		}
	}
	is := func(what string, want string) {
		t.Helper()
		s.frame()
		var got []string
		for i, c := range cols {
			titled := false
			for _, n := range s.r.AppendSemantics(nil) {
				titled = titled || n.Desc.Label == c.Title
			}
			if titled != asked[i] {
				t.Errorf("%s: the title of %s shows %v, and its cells %v", what, c.Title, titled, asked[i])
			}
			if titled {
				got = append(got, c.Title)
			}
		}
		if got := strings.Join(got, " "); got != want {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	for _, tt := range []struct {
		wide int
		want string
	}{{800, "Name Kind Date Size"}, {400, "Name Kind Date Size"}, {390, "Name Kind Size"}, {300, "Name Kind Size"}, {290, "Name Size"}, {100, "Name Size"}, {800, "Name Kind Date Size"}} {
		wide = tt.wide
		is(fmt.Sprint(tt.wide), tt.want)
	}

	wide = 290
	s.frame()
	s.press(f32.Pt(230, 17)) // the title of Size
	if tb.SortBy != 3 {
		t.Errorf("a click on Size sorts by column %d", tb.SortBy)
	}
	tb.Resize = true
	s.frame()
	drag(210, 180)
	if got, want := fmt.Sprint(tb.Widths), "[180 100 100 110]"; got != want {
		t.Errorf("after a drag the widths are %s, want %s", got, want)
	}
	wide = 800
	is("wide, after a drag", "Name Kind Date Size")
	wide = 420
	is("with no more room than the dragged one needs", "Name Kind Size")
	drag(210, 40) // as far as it goes, which leaves no column out
	is("after a drag that takes all it can", "Name Kind Size")
	if got, want := fmt.Sprint(tb.Widths), "[48 262 100 110]"; got != want {
		t.Errorf("after the second drag the widths are %s, want %s", got, want)
	}
}

func BenchmarkTable(b *testing.B) {
	t := newTableBench(50_000)
	t.box(-1, 0)
	for b.Loop() {
		t.frame()
	}
}

// A column with Fit is as wide as its text, and stays so.
func TestTableFit(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	long := func(s string) int { // with the room at both sides
		gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(1e6, 50)}}
		return th.Line(Body, th.Fg1, s).Layout(gtx).Size.X + 2*gtx.Dp(SpaceM)
	}
	row := func(texts ...string) func(int) string {
		return func(i int) string { return texts[i%len(texts)] }
	}
	for _, tc := range []struct {
		name string
		n    int
		text func(row int) string
		cols []Column
		had  []unit.Dp // dragged
		want int       // the second column, 0 for half of the 600
	}{
		{"the widest text", 3, row("Dec 1, 2026", "September 30, 2026", "May 1"), []Column{{Title: "What"}, {Title: "Date", Fit: true}}, nil, long("September 30, 2026")},
		{"it instead of a Width", 3, row("September 30, 2026"), []Column{{Title: "What"}, {Title: "Date", Fit: true, Width: 40}}, nil, long("September 30, 2026")},
		{"half of the table at the most", 3, row(strings.Repeat("a long name ", 40)), []Column{{Title: "What"}, {Title: "Name", Fit: true}}, nil, 0},
		{"what was dragged wins", 3, row("September 30, 2026"), []Column{{Title: "What"}, {Title: "Date", Fit: true}}, []unit.Dp{500, 100}, 100},
		{"far more rows than it looks at", 5000, func(i int) string {
			if i >= 100 {
				return "a text that is much longer than the others"
			}
			return "short text here"
		}, []Column{{Title: "What"}, {Title: "Name", Fit: true}}, nil, long("short text here")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb, got := Table{Widths: tc.had}, 0
			var press widget.Clickable
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(600, 400))
				return th.Table(gtx, &tb, tc.cols, tc.n, func(int) bool { return false }, func(gtx layout.Context, row, col int) layout.Dimensions {
					if col == 1 && gtx.Enabled() {
						got = gtx.Constraints.Max.X + 2*gtx.Dp(SpaceM)
					}
					return th.press(gtx, &press, semantic.Button, "", 0, th.Line(Body, th.Fg1, tc.text(row)).Layout)
				})
			}}
			want := tc.want
			if want == 0 {
				want = 300
			}
			for _, at := range []int{0, 40, 3000} { // it does not move while the rows scroll
				tb.list.Position = layout.Position{First: min(at, tc.n-1), BeforeEnd: true}
				if s.frame(); got < want || got > want+2 {
					t.Errorf("from row %d it is %d wide, want %d", at, got, want)
				}
			}
		})
	}
	// A search that leaves only short ones does not move it.
	last, cut, texts := 0, 3, []string{"May 1", "May 2", "September 30, 2026"}
	found := Table{}
	fs := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(600, 400))
		return th.Table(gtx, &found, []Column{{Title: "What"}, {Title: "Date", Fit: true}}, cut, func(int) bool { return false }, func(gtx layout.Context, row, col int) layout.Dimensions {
			if col == 1 && gtx.Enabled() {
				last = gtx.Constraints.Max.X
			}
			return th.Line(Body, th.Fg1, texts[row]).Layout(gtx)
		})
	}}
	fs.frame()
	was := last
	cut = 1
	if fs.frame(); last != was {
		t.Errorf("with fewer rows it is %d wide, was %d", last, was)
	}
	// With no rows, its title has the room.
	tb := Table{}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		return th.Table(gtx, &tb, []Column{{Title: "What"}, {Title: "When it was", Fit: true, Sort: true}}, 0, nil, nil)
	}}
	s.frame()
}

// Many columns with Fit do not have their texts shaped again in every frame.
func TestTableFitKeepsTexts(t *testing.T) {
	th, tb, cols := New(true, NewShaper(), Accent{}), Table{}, make([]Column, 12)
	for i := range cols {
		cols[i] = Column{Title: "Sum", Fit: true}
	}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		return th.Table(gtx, &tb, cols, 5000, func(int) bool { return false }, func(gtx layout.Context, row, col int) layout.Dimensions {
			return th.Line(Body, th.Fg1, strconv.Itoa(row*100+col)).Layout(gtx)
		})
	}}
	s.frame()
	if each := testing.AllocsPerRun(5, s.frame) / float64(100*len(cols)); each > 10 {
		t.Errorf("a frame allocates %.0f times for each text it looks at", each)
	}
}
