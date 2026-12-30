package rime

import (
	"image"
	"testing"
	"time"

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

	now time.Time
}

func (b *rowsBench) high(i int) int { return []int{40, 0, 200, 40, 90, 300, 40, 40, 40, 160}[i%10] }

func (b *rowsBench) frame() {
	b.now = b.now.Add(10 * time.Millisecond)
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Now: b.now, Source: b.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, 400))}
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

// The steps of a wheel glide, and a trackpad moves the rows at once, also by less
// than a pixel at a time. It is the same in a list, over its bar, and in an area.
func TestWheel(t *testing.T) {
	list := func(x float32) func(times int, by float32, steps bool) (first, last int) {
		return func(times int, by float32, steps bool) (int, int) {
			b := &rowsBench{th: New(true, NewShaper(), Accent{}), now: time.Unix(1000, 0)}
			b.frame()
			b.frame()
			for range times {
				b.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(x, 300), Scroll: f32.Pt(0, by), Steps: steps})
				b.frame()
			}
			b.frame()
			first := b.top()
			for range 40 {
				b.frame()
			}
			return first, b.top()
		}
	}
	area := func(times int, by float32, steps bool) (int, int) {
		at := newAreaTest(ScrollArea{}, image.Pt(200, 1000))
		at.now = time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
		at.frame()
		step := func() { at.now = at.now.Add(10 * time.Millisecond); at.frame() }
		for range times {
			at.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(50, 50), Scroll: f32.Pt(0, by), Steps: steps})
			step()
		}
		step()
		first := at.s.At.Y
		for range 40 {
			step()
		}
		return first, at.s.At.Y
	}
	for _, over := range []struct {
		name string
		do   func(times int, by float32, steps bool) (first, last int)
	}{{"list", list(100)}, {"its bar", list(394)}, {"area", area}} {
		for _, tt := range []struct {
			name  string
			times int
			by    float32
			steps bool
			want  int
		}{
			{"a step of a wheel", 1, 60, true, 60},
			{"three steps", 3, 60, true, 180},
			{"a trackpad", 1, 60, false, 60},
			{"a slow trackpad", 20, .6, false, 12},
		} {
			t.Run(over.name+"/"+tt.name, func(t *testing.T) {
				first, last := over.do(tt.times, tt.by, tt.steps)
				if glides := first > 0 && first < tt.want; last != tt.want || glides != tt.steps {
					t.Errorf("it was at %d at first, and at %d at the end, want %d", first, last, tt.want)
				}
			})
		}
	}
}
