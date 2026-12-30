package rime

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// treeBench is a tree 300 wide, with room for 5 rows.
type treeBench struct {
	th      *Theme
	t       Tree
	r       input.Router
	now     time.Time
	changed int
}

func newTreeBench() *treeBench {
	b := &treeBench{th: New(true, NewShaper(), Accent{}), now: time.Unix(1000, 0)}
	b.t.Items = []TreeItem{
		{ID: "a", Name: "a", Items: []TreeItem{{ID: "a/b", Name: "b", Items: []TreeItem{{ID: "a/b/c", Name: "c"}}}, {ID: "a/d", Name: "d"}}},
		{ID: "e", Name: "e", Folder: true},
		{ID: "f", Name: "f"},
	}
	b.frame()
	return b
}

func (b *treeBench) frame() {
	b.now = b.now.Add(20 * time.Millisecond)
	ops := new(op.Ops)
	_, changed := b.th.Tree(layout.Context{Ops: ops, Now: b.now, Source: b.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 5*int(RowHeight)))}, &b.t)
	if changed {
		b.changed++
	}
	b.r.Frame(ops)
}

// click presses the row that is place down in the view, times times.
func (b *treeBench) click(x float32, place, times int) {
	b.now = b.now.Add(time.Second)
	at := f32.Pt(x, float32(RowHeight)*(float32(place)+.5))
	for range times {
		for _, k := range []pointer.Kind{pointer.Press, pointer.Release} {
			b.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at, Time: time.Duration(b.now.UnixNano())})
			b.frame()
		}
	}
}

func (b *treeBench) press(names ...key.Name) {
	for _, k := range names {
		b.r.Queue(key.Event{Name: k, State: key.Press}, key.Event{Name: k, State: key.Release})
		b.frame()
	}
}

// String is the rows that show, the picked one in brackets.
func (b *treeBench) String() string {
	b.t.lines()
	var out []string
	for _, l := range b.t.flat {
		s := l.ID
		if s == b.t.Picked {
			s = "[" + s + "]"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func TestTree(t *testing.T) {
	const up, down, left, right, enter = key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow, key.NameReturn
	arrow := func(b *treeBench, deep, place int) { b.click(float32(16+18*deep), place, 1) }
	for _, tc := range []struct {
		name    string
		do      func(b *treeBench)
		want    string
		changed int
	}{
		{"nothing", func(b *treeBench) {}, "a e f", 0},
		{"a click picks", func(b *treeBench) { b.click(150, 2, 1) }, "a e [f]", 1},
		{"a click on the same row", func(b *treeBench) { b.click(150, 2, 1); b.click(150, 2, 1) }, "a e [f]", 1},
		{"an arrow opens and does not pick", func(b *treeBench) { arrow(b, 0, 0) }, "a a/b a/d e f", 0},
		{"and closes", func(b *treeBench) { arrow(b, 0, 0); arrow(b, 0, 0) }, "a e f", 0},
		{"an arrow further in", func(b *treeBench) { arrow(b, 0, 0); arrow(b, 1, 1) }, "a a/b a/b/c a/d e f", 0},
		{"a double click opens", func(b *treeBench) { b.click(150, 0, 2) }, "[a] a/b a/d e f", 1},
		{"a double click on a file", func(b *treeBench) { b.click(150, 2, 2) }, "a e [f]", 1},
		{"closed around what is picked", func(b *treeBench) { arrow(b, 0, 0); arrow(b, 1, 1); b.click(150, 2, 1); arrow(b, 0, 0) }, "[a] e f", 2},
		{"closed beside what is picked", func(b *treeBench) { b.click(150, 2, 1); arrow(b, 0, 0); arrow(b, 0, 0) }, "a e [f]", 1},
		{"down and up", func(b *treeBench) { b.click(150, 0, 1); b.press(down, down, down, up) }, "a [e] f", 4},
		{"up past the first", func(b *treeBench) { b.click(150, 0, 1); b.press(up) }, "[a] e f", 1},
		{"right opens, then goes in", func(b *treeBench) { b.click(150, 0, 1); b.press(right, right) }, "a [a/b] a/d e f", 2},
		{"right on what has nothing in it", func(b *treeBench) { b.click(150, 1, 1); b.press(right, right) }, "a [e] f", 1},
		{"left goes out, then closes", func(b *treeBench) { b.click(150, 0, 1); b.press(right, right, right, right, left, left, left) }, "[a] a/b a/d e f", 5},
		{"left all the way", func(b *treeBench) { b.click(150, 0, 1); b.press(right, right, left, left, left, left) }, "[a] e f", 3},
		{"Enter opens and closes", func(b *treeBench) { b.click(150, 0, 1); b.press(enter, enter, enter) }, "[a] a/b a/d e f", 1},
		{"Tab, then down", func(b *treeBench) { b.r.MoveFocus(key.FocusForward); b.frame(); b.press(down, down) }, "a [e] f", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newTreeBench()
			tc.do(b)
			if got := b.String(); got != tc.want || b.changed != tc.changed {
				t.Fatalf("%s, changed %d times; not %s and %d", got, b.changed, tc.want, tc.changed)
			}
		})
	}
}

// The keys scroll to where they go, and only the rows in view are kept.
func TestTreeLong(t *testing.T) {
	b := newTreeBench()
	b.t.Items = make([]TreeItem, 10_000)
	for i := range b.t.Items {
		b.t.Items[i] = TreeItem{ID: fmt.Sprint(i), Name: fmt.Sprint(i)}
	}
	b.frame()
	b.click(150, 1, 1)
	for _, tc := range []struct {
		key    key.Name
		picked string
		first  int
	}{{key.NamePageDown, "6", 2}, {key.NameUpArrow, "5", 2}, {key.NameEnd, "9999", 9995}, {key.NamePageUp, "9994", 9994}, {key.NameHome, "0", 0}} {
		b.press(tc.key)
		for range 25 { // it glides there
			b.frame()
		}
		if first := b.t.list.Position.First; b.t.Picked != tc.picked || first != tc.first || len(b.t.rows) > 7 {
			t.Errorf("%s: picked %s, not %s; %d is at the top, not %d; %d rows are kept", tc.key, b.t.Picked, tc.picked, first, tc.first, len(b.t.rows))
		}
	}
}

// Clicks do not show the ring of the keys, and keys do.
func TestTreeRing(t *testing.T) {
	b := newTreeBench()
	b.click(150, 0, 1)
	if b.t.ring || !b.r.Source().Focused(&b.t) {
		t.Error("after a click: ring", b.t.ring)
	}
	if b.press(key.NameDownArrow); !b.t.ring {
		t.Error("no ring after a key")
	}
}

func BenchmarkTree(b *testing.B) {
	t := newTreeBench()
	t.t.Items = make([]TreeItem, 10_000)
	for i := range t.t.Items {
		t.t.Items[i] = TreeItem{ID: fmt.Sprint(i), Name: fmt.Sprint(i)}
	}
	for b.Loop() {
		t.frame()
	}
}
