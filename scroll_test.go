package rime

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// rowsBench is 40 rows of many heights, in a view of 400.
type rowsBench struct {
	r  input.Router
	th *Theme
	s  Scroll
}

func (b *rowsBench) high(i int) int { return []int{40, 0, 200, 40, 90, 300, 40, 40, 40, 160}[i%10] }

func (b *rowsBench) frame() {
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Source: b.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, 400))}
	b.th.Scroll(gtx, &b.s, 40, func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(400, b.high(i))}
	})
	b.r.Frame(ops)
}

func (b *rowsBench) send(k pointer.Kind, y, wheel float32) {
	b.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(394, y), Scroll: f32.Pt(0, wheel)})
	b.frame()
	b.frame()
}

// top is how far the rows are scrolled.
func (b *rowsBench) top() int {
	y := b.s.Position.Offset
	for i := range b.s.Position.First {
		y += b.high(i)
	}
	return y
}

// Rows of many heights go by evenly once they were seen: under the thumb as it
// is dragged, and the thumb as they are scrolled.
func TestScroll(t *testing.T) {
	const end = 4*950 - 400
	for _, toEnd := range []bool{false, true} {
		b := &rowsBench{th: New(true, NewShaper(), NewAccent(white, true)), s: Scroll{List: layout.List{ScrollToEnd: toEnd}}}
		b.frame()
		if start := map[bool]int{false: 0, true: end}[toEnd]; b.top() != start {
			t.Fatalf("it starts at %d, not %d", b.top(), start)
		}
		b.send(pointer.Scroll, 200, 1e5) // past every row
		b.send(pointer.Scroll, 200, -1e5)
		for range end / 40 {
			was := b.s.bar
			b.send(pointer.Scroll, 200, 40)
			if by := b.s.bar.y - was.y; by < 3 || by > 5 || b.s.bar.h != was.h {
				t.Errorf("at %d the wheel moves the thumb by %d, and it is %d high, not %d", b.top(), by, b.s.bar.h, was.h)
			}
		}
		if b.top() != end {
			t.Fatalf("the wheel ends at %d, not %d", b.top(), end)
		}
		b.send(pointer.Press, 390, 0)
		for y := float32(380); y > 30; y -= 10 {
			was := b.top()
			b.send(pointer.Move, y, 0)
			if by := was - b.top(); by < 85 || by > 105 {
				t.Errorf("at %.0f a drag of 10 moves the rows by %d", y, by)
			}
		}
	}
}

// Rows leave room for the bar while there is one, from the first frame on.
func TestScrollRows(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	for _, tt := range []struct {
		id         string
		rows, wide int
	}{
		{"few rows", 5, 300},
		{"just as many as fit", 10, 300},
		{"one more", 11, 300 - int(barLane)},
		{"many", 500, 300 - int(barLane)},
	} {
		for _, even := range []bool{false, true} {
			s, r, wide := &Scroll{Rows: true}, new(input.Router), 0
			s.Even = even
			for frame := range 3 {
				ops := new(op.Ops)
				gtx := layout.Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(300, 400)}}
				d := th.Scroll(gtx, s, tt.rows, func(gtx layout.Context, i int) layout.Dimensions {
					wide = gtx.Constraints.Max.X
					return layout.Dimensions{Size: image.Pt(wide, 40)}
				})
				r.Frame(ops)
				if wide != tt.wide || d.Size != image.Pt(300, min(tt.rows*40, 400)) {
					t.Errorf("%s, even %v, frame %d: rows are %d wide, want %d, in a list of %v", tt.id, even, frame, wide, tt.wide, d.Size)
				}
			}
		}
	}
}
