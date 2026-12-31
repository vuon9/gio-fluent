package rime

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestScale(t *testing.T) {
	for _, tc := range []struct{ lo, hi, from, to, step float64 }{
		{0, 1450, 0, 1500, 500}, {0, 100, 0, 100, 50}, {0, 4, 0, 4, 1}, {180, 450, 100, 500, 100}, {-700, 1150, -1000, 1500, 500},
		{0, 0, 0, 1, .5}, {7, 7, 7, 8, .5}, {0, .03, 0, .03, .01}, {-5, 0, -6, 0, 2}, {0, 3e9, 0, 3e9, 1e9},
	} {
		from, to, step := scale(tc.lo, tc.hi)
		got, want := fmt.Sprintf("%.6g %.6g %.6g", from, to, step), fmt.Sprintf("%.6g %.6g %.6g", tc.from, tc.to, tc.step)
		if got != want {
			t.Errorf("%v to %v: %s, not %s", tc.lo, tc.hi, got, want)
		}
	}
}

func TestChartFormat(t *testing.T) {
	for v, want := range map[float64]string{0: "0", 7: "7", 950: "950", 1200: "1,200", -1200: "-1,200", -950: "-950", 1234567.5: "1,234,567.5", 3 * .1: "0.3", -.25: "-0.25"} {
		if got := new(Chart).format(v); got != want {
			t.Errorf("%v is %q, not %q", v, got, want)
		}
	}
}

// The pointer over a chart shows the label and the values there, and none
// where there is no value.
func TestChartPointer(t *testing.T) {
	none := math.NaN()
	c := &Chart{Labels: []string{"Mon", "Tue", "Wed", "Thu"}, Series: []Series{{Name: "In", Values: []float64{10, 20, none, 41}}, {Name: "Out", Values: []float64{12, 23, 34}}}}
	for _, bars := range []bool{true, false} {
		th, r := New(true, NewShaper(), Accent{}), new(input.Router)
		texts := func(x float32) []string {
			r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(x, 100)})
			var got []string
			for range 2 {
				ops := new(op.Ops)
				gtx := layout.Context{Ops: ops, Now: time.Unix(1000, 0), Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(430, 300))}
				th.Begin(gtx)
				if bars {
					th.BarChart(gtx, c)
				} else {
					th.LineChart(gtx, c)
				}
				th.End(gtx)
				r.Frame(ops)
			}
			var walk func(n input.SemanticNode)
			walk = func(n input.SemanticNode) {
				if n.Desc.Label != "" {
					got = append(got, n.Desc.Label)
				}
				for _, k := range n.Children {
					walk(k)
				}
			}
			walk(r.AppendSemantics(nil)[0])
			return got
		}
		for _, tc := range []struct {
			x        float32
			has, not []string
		}{
			{5, nil, []string{"12", "23", "34", "41"}},
			{80, []string{"12"}, []string{"23", "34", "41"}},
			{180, []string{"23"}, []string{"12", "34", "41"}},
			{280, []string{"34"}, []string{"12", "23", "41"}},
			{420, []string{"41"}, []string{"12", "23", "34"}},
			{600, nil, []string{"12", "23", "34", "41"}},
		} {
			got := texts(tc.x)
			for _, s := range tc.has {
				if !slices.Contains(got, s) {
					t.Errorf("bars %v, at %.0f: no %s in %q", bars, tc.x, s, got)
				}
			}
			for _, s := range tc.not {
				if slices.Contains(got, s) {
					t.Errorf("bars %v, at %.0f: %s is in %q", bars, tc.x, s, got)
				}
			}
		}
	}
}

// A chart draws with little or nothing in it, and in no room.
func TestChartEdges(t *testing.T) {
	none := math.NaN()
	th := New(false, NewShaper(), Accent{})
	for name, c := range map[string]*Chart{
		"nothing":       {},
		"labels only":   {Labels: []string{"a", "b"}},
		"no values":     {Series: []Series{{}}},
		"only missing":  {Series: []Series{{Values: []float64{none, none, math.Inf(1)}}}},
		"one":           {Series: []Series{{Values: []float64{5}}}},
		"all zero":      {Series: []Series{{Values: []float64{0, 0}}}},
		"all below":     {Series: []Series{{Values: []float64{-3, -8}}}},
		"fewer labels":  {Labels: []string{"a"}, Series: []Series{{Values: []float64{1, 2, 3}}}},
		"nine series":   {Series: make([]Series, 9)},
		"tiny values":   {Series: []Series{{Values: []float64{1e-12, 2e-12}}}},
		"large values":  {Series: []Series{{Values: []float64{1e300, -1e300}}}},
		"one far value": {Series: []Series{{Values: []float64{1e9, 1e9 + 1}}}},
	} {
		for _, w := range []int{0, 20, 400} {
			gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(w, 1e6)}}
			for _, d := range []layout.Dimensions{th.BarChart(gtx, c), th.LineChart(gtx, c)} {
				if d.Size != image.Pt(w, 200) {
					t.Errorf("%s in %d: %v", name, w, d.Size)
				}
			}
		}
	}
}

// A chart that moves starts at zero, goes to its values, goes on from where it
// is when they change on the way, and asks for no frame once it is there.
func TestChartAnimate(t *testing.T) {
	th, r := New(true, NewShaper(), Accent{}), new(input.Router)
	c := &Chart{Animate: true, Series: []Series{{Values: []float64{50, 100}}}}
	draw := func(ms int) (float64, bool) {
		ops := new(op.Ops)
		th.BarChart(layout.Context{Ops: ops, Now: time.Unix(1000, 0).Add(time.Duration(ms) * time.Millisecond), Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(430, 300))}, c)
		r.Frame(ops)
		_, more := r.WakeupTime()
		return c.move.now[0], more
	}
	near := func(what string, got, want float64) {
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: %v high, not %v", what, got, want)
		}
	}
	at, more := draw(0)
	near("first shown", at, 0)
	if !more {
		t.Error("it asks for no frame when first shown")
	}
	mid, _ := draw(100)
	if mid <= 0 || mid >= .5 {
		t.Errorf("on the way: %v high", mid)
	}
	c.Series[0].Values = []float64{100, 50}
	at, _ = draw(100)
	near("changed on the way", at, mid)
	at, more = draw(500)
	near("there", at, 1)
	if more {
		t.Error("it asks for frames when it is there")
	}
	c.Series[0].Values = []float64{100, 50, 10}
	at, _ = draw(600)
	near("one more value", at, 0)

	c.Animate = false
	draw(700)
	if r.WakeupTime(); c.move.n != 3 || !slices.Equal(c.move.now, []float64{0, 0, 0}) {
		t.Error("it moves without Animate")
	}
}

func BenchmarkLineChart(b *testing.B) {
	th, c := New(true, NewShaper(), Accent{}), &Chart{Series: []Series{{Values: make([]float64, 1000)}}}
	for i := range c.Series[0].Values {
		c.Series[0].Values[i] = math.Sin(float64(i) / 50)
		c.Labels = append(c.Labels, fmt.Sprint(i))
	}
	ops := new(op.Ops)
	for b.Loop() {
		ops.Reset()
		th.LineChart(layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Constraints: layout.Exact(image.Pt(1600, 900))}, c)
	}
}

// A Badge can be read in each of the 8 colors, on any pane, as its ground is not
// see-through. A number always has the same color, and one for each comes back.
func TestHue(t *testing.T) {
	for _, dark := range []bool{true, false} {
		th, seen := New(dark, NewShaper(), Accent{}), map[color.NRGBA]bool{}
		for n := range 8 {
			c, bg, fg := th.Hue(n)
			seen[c] = true
			if got := ratio(bg, fg); got < 4.5 || bg.A != 255 {
				t.Errorf("dark %v, color %d: %v on %v has a contrast of %.1f", dark, n, fg, bg, got)
			}
			for _, same := range []int{n + 8, n - 8} { // -1 is what slices.Index gives for none
				if again, _, _ := th.Hue(same); again != c {
					t.Errorf("dark %v: color %d is not color %d", dark, same, n)
				}
			}
		}
		if len(seen) != 8 {
			t.Errorf("dark %v: %d colors, want 8", dark, len(seen))
		}
	}
}
