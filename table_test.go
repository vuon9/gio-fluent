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

// tableBench is a table of n rows with boxes, 400 by 455, so that 10 rows are
// in view, and what a mouse does to it.
type tableBench struct {
	th      *Theme
	t       Table
	n       int
	on      map[int]bool
	clicked []int
	asked   int // cells
	r       input.Router
	now     time.Time
}

func newTableBench(n int) *tableBench {
	b := &tableBench{th: New(true, NewShaper(), Accent{}), t: Table{Boxes: true}, n: n, on: map[int]bool{}, now: time.Unix(1000, 0)}
	b.frame()
	return b
}

func (b *tableBench) frame() {
	b.now = b.now.Add(20 * time.Millisecond)
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Now: b.now, Source: b.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, 455))}
	picked := func(row int) bool { return b.on[row] }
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
	b.th.Table(gtx, &b.t, []Column{{Title: "Name"}}, b.n, picked, func(gtx layout.Context, row, _ int) layout.Dimensions {
		b.asked++
		return b.th.Line(Body, b.th.Fg1, fmt.Sprint("name ", row)).Layout(gtx)
	})
	b.r.Frame(ops)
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
	y := 35 + 42*float32(place) + 21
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

// The bar brings any of many rows into view, and only those are kept.
func TestTableBar(t *testing.T) {
	const x, top, bottom = 394, 36, 454
	b := newTableBench(50_000)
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
	b.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(x, 200), Scroll: f32.Pt(0, 420)})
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
		by    float32
		first int // the row at the top after it
	}{{420, 10}, {42_000, 1010}, {420_000, 11_010}, {-42_000, 10_010}, {-21, 10_009}, {1e6, 33_819}, {1e6, 49_990}, {-420, 49_980}, {-1e6, 26_170}, {-1e6, 2_360}, {-1e6, 0}} {
		b.asked = 0
		b.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(200, 200), Scroll: f32.Pt(0, tc.by)})
		b.frame()
		if got := b.t.list.Position.First; got != tc.first || b.asked > 40 {
			t.Errorf("scrolled by %.0f: row %d is at the top, not %d, and %d cells were asked for", tc.by, got, tc.first, b.asked)
		}
	}
}

func BenchmarkTable(b *testing.B) {
	t := newTableBench(50_000)
	t.box(-1, 0)
	for b.Loop() {
		t.frame()
	}
}
