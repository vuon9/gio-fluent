package rime

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Slider picks a value: a track filled up to a knob that drags. While the keys
// are on it, the arrow keys move it a step, and with Shift, or Page Up and Page
// Down, a big one. Home and End go to its ends. In a disabled gtx it is dim.
// For a value in steps, such as 0 to 200 by 5, use StepSlider.
func (th *Theme) Slider(gtx layout.Context, f *widget.Float, width unit.Dp) layout.Dimensions {
	if th.l.fixed {
		return th.asFixed(gtx, f, pill, func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, f, width) })
	}
	f.Update(gtx)
	f.Value = float32(sliderKeys(gtx, f, float64(f.Value), 0, 1, .05, .2))
	return th.slider(gtx, f, width, layout.Horizontal, nil)
}

// slider is a Slider or a StepSlider, at the Value of f.
func (th *Theme) slider(gtx layout.Context, f *widget.Float, long unit.Dp, axis layout.Axis, marks []float32) layout.Dimensions {
	defer th.dim(gtx)()
	size := axis.Convert(th.track(gtx, []float32{f.Value}, marks, long, axis, false, -1, nil))
	if gtx.Focused(f) {
		th.focusRing(gtx, axis.Convert(size), pill)
	}
	defer clip.Rect{Max: axis.Convert(size)}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, f)
	knob := gtx.Dp(knobLong)
	defer op.Offset(axis.Convert(image.Pt(knob/2, 0))).Push(gtx.Ops).Pop() // the knob's middle follows the pointer
	gtx.Constraints = layout.Exact(axis.Convert(size.Sub(image.Pt(knob, 0))))
	f.Layout(gtx, axis, knobLong/2) // to take a press at the very ends
	return layout.Dimensions{Size: axis.Convert(size)}
}

// track draws a slider's line and a knob at each of at, 0 to 1, from the bottom
// up when it is upright. It is filled up to the knob, or between them. The
// knob ringed has the keys. One that is fixed is a thin bar, as there is
// nothing to take hold of. There is a mark at each of marks.
func (th *Theme) track(gtx layout.Context, at, marks []float32, long unit.Dp, axis layout.Axis, between bool, ringed int, fixed []bool) image.Point {
	size, knob := image.Pt(gtx.Dp(long), gtx.Dp(switchHigh)), gtx.Dp(knobLong)
	put := func(x, w, h int, draw func(size image.Point)) {
		defer op.Offset(axis.Convert(image.Pt(x, (size.Y-h)/2))).Push(gtx.Ops).Pop()
		draw(axis.Convert(image.Pt(w, h)))
	}
	line := func(x, w int, c color.NRGBA) {
		put(x, w, gtx.Dp(barHigh), func(size image.Point) { Fill(gtx, size, barHigh/2, c) })
	}
	fill := th.Brand
	if th.l.still {
		fill = th.Fg3
	}
	line(0, size.X, th.Pressed)
	from, to := 0, knobAt(at[len(at)-1], size.X, knob, axis)+knob/2
	if between {
		from = knobAt(at[0], size.X, knob, axis) + knob/2
	} else if axis == layout.Vertical {
		from = size.X
	}
	from, to = min(from, to), max(from, to)
	line(from, to-from, fill)
	for _, v := range marks {
		x, c := knobAt(v, size.X, knob, axis)+knob/2, th.Fg3
		if x >= from && x <= to {
			c = fill
		}
		wide := gtx.Dp(markLine)
		put(x-wide/2, wide, gtx.Dp(markHigh), func(size image.Point) { Fill(gtx, size, markLine/2, c) })
	}
	for i, v := range at {
		if isOn(fixed, i) || th.l.still {
			bar := gtx.Dp(barHigh)
			put(knobAt(v, size.X, knob, axis)+(knob-bar)/2, bar, gtx.Dp(knobHigh), func(size image.Point) { Fill(gtx, size, barHigh/2, fill) })
			continue
		}
		put(knobAt(v, size.X, knob, axis), knob, gtx.Dp(knobHigh), func(size image.Point) {
			th.knob(gtx, size)
			if i == ringed {
				th.focusRing(gtx, size, knobHigh/2)
			}
		})
	}
	return axis.Convert(size)
}

// isOn is whether on has a true at i. It may be shorter than what it is about.
func isOn(on []bool, i int) bool { return i < len(on) && on[i] }

// knobAt is where the knob for v starts, on a slider so long.
func knobAt(v float32, long, knob int, axis layout.Axis) int {
	if axis == layout.Vertical {
		v = 1 - v
	}
	return int(v * float32(long-knob))
}

// sliderKeys is v after the keys pressed on the slider or knob f, from lo to hi.
func sliderKeys(gtx layout.Context, f event.Tag, v, lo, hi, step, big float64) float64 {
	named := func(n key.Name) key.Filter { return key.Filter{Focus: f, Name: n, Optional: key.ModShift} }
	for {
		ev, ok := gtx.Event(key.FocusFilter{Target: f}, named(key.NameLeftArrow), named(key.NameRightArrow), named(key.NameUpArrow), named(key.NameDownArrow),
			named(key.NamePageUp), named(key.NamePageDown), named(key.NameHome), named(key.NameEnd))
		if !ok {
			return v
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		by := step
		if e.Modifiers.Contain(key.ModShift) {
			by = big
		}
		switch e.Name {
		case key.NameRightArrow, key.NameUpArrow:
			v += by
		case key.NameLeftArrow, key.NameDownArrow:
			v -= by
		case key.NamePageUp:
			v += big
		case key.NamePageDown:
			v -= big
		case key.NameHome:
			v = lo
		case key.NameEnd:
			v = hi
		}
		v = min(max(v, lo), hi)
	}
}

// StepSlider is a Slider for a value from Min to Max, in steps from Min on. The
// zero value goes from 0 to 100 by 1.
type StepSlider struct {
	Value    float64
	Min, Max float64   // 0 and 100 when both are 0
	Step     float64   // 1 when 0
	Big      float64   // what Shift, Page Up and Page Down move it by: 10 steps when 0
	Upright  bool      // from the bottom up
	Marks    []float64 // the values with a mark on the line, such as the middle

	f widget.Float
}

// StepSlider draws s so long, and says whether a person changed its Value now.
func (th *Theme) StepSlider(gtx layout.Context, s *StepSlider, long unit.Dp) (layout.Dimensions, bool) {
	if th.l.fixed {
		return th.asFixed(gtx, &s.f, pill, func(gtx layout.Context) layout.Dimensions {
			d, _ := th.StepSlider(gtx, s, long)
			return d
		}), false
	}
	lo, hi, step, big := sliderSteps(s.Min, s.Max, s.Step, s.Big)
	v := s.Value
	if s.f.Update(gtx) {
		v = lo + float64(s.f.Value)*(hi-lo)
	}
	v = sliderKeys(gtx, &s.f, v, lo, hi, step, big)
	changed := false
	if v != s.Value {
		v = onStep(v, lo, hi, step)
		changed = v != s.Value
		s.Value = v
	}
	s.f.Value = part(s.Value, lo, hi)
	return th.slider(gtx, &s.f, long, sliderAxis(s.Upright), parts(s.Marks, lo, hi)), changed
}

// RangeSlider is a StepSlider with a knob for each of a few values, such as the
// lowest and the highest price. A knob that is dragged pushes the others along, or
// does what Meet says, and one that is moved with the keys stops at them. Tab goes
// from knob to knob.
type RangeSlider struct {
	Values   []float64 // lowest first: Min and Max when there are none
	Min, Max float64   // as in a StepSlider, as are Step, Big, Upright and Marks
	Step     float64
	Big      float64
	Gap      int       // how many steps there are between two knobs, at the least
	Fixed    []bool    // the knobs that stay where they are: {true} for the first one only
	Meet     KnobsMeet // what a dragged knob does at the next one
	Upright  bool
	Marks    []float64

	drag  gesture.Drag
	held  int  // the knob that is dragged
	still bool // it did not move since the press
	knobs []struct{ _ byte }
}

// KnobsMeet is what a knob of a RangeSlider does when it is dragged to the next one.
type KnobsMeet int

const (
	KnobsPush KnobsMeet = iota // it pushes that one along
	KnobsStop                  // it stops there
	KnobsSwap                  // it goes past it. The Values are still lowest first
)

// RangeSlider draws s so long, and says whether a person changed its Values now.
func (th *Theme) RangeSlider(gtx layout.Context, s *RangeSlider, long unit.Dp) (layout.Dimensions, bool) {
	if th.l.fixed {
		return th.asFixed(gtx, s, pill, func(gtx layout.Context) layout.Dimensions {
			d, _ := th.RangeSlider(gtx, s, long)
			return d
		}), false
	}
	defer th.dim(gtx)()
	lo, hi, step, big := sliderSteps(s.Min, s.Max, s.Step, s.Big)
	if len(s.Values) == 0 {
		s.Values = []float64{lo, onStep(hi, lo, hi, step)}
	}
	if len(s.knobs) != len(s.Values) {
		s.knobs, s.held = make([]struct{ _ byte }, len(s.Values)), 0
	}
	axis, changed := sliderAxis(s.Upright), false
	gap, last := float64(s.Gap)*step, len(s.Values)-1
	set := func(i int, v float64) {
		if v == s.Values[i] { // one between steps stays there
			return
		}
		if v = onStep(v, lo, hi, step); v != s.Values[i] {
			s.Values[i], changed = v, true
		}
	}

	size, knob := gtx.Dp(long), gtx.Dp(knobLong)
	for {
		e, ok := s.drag.Update(gtx.Metric, gtx.Source, gesture.Axis(axis))
		if !ok {
			break
		}
		if e.Kind != pointer.Press && e.Kind != pointer.Drag {
			continue
		}
		at := axis.FConvert(e.Position).X - float32(knob/2)
		if e.Kind == pointer.Press {
			s.still = true
			near := float32(math.Inf(1))
			s.held = -1
			for i, v := range s.Values {
				if isOn(s.Fixed, i) {
					continue
				}
				x := float32(knobAt(part(v, lo, hi), size, knob, axis))
				if d := max(at-x, x-at); d < near {
					s.held, near = i, d
				}
			}
		}
		if s.held < 0 {
			continue
		}
		at /= float32(size - knob)
		if s.Upright {
			at = 1 - at
		}
		v := onStep(lo+float64(at)*(hi-lo), lo, hi, step)
		if was := s.Values[s.held]; s.still && v != was {
			// Of knobs at one place, the one on the side it goes to.
			for v > was && s.held < last && s.Values[s.held+1] == was && !isOn(s.Fixed, s.held+1) {
				s.held++
			}
			for v < was && s.held > 0 && s.Values[s.held-1] == was && !isOn(s.Fixed, s.held-1) {
				s.held--
			}
			s.still = false
		}
		top := onStep(hi, lo, hi, step)
		// between is the room of knob i when the others stay.
		between := func(i int) (from, to float64) {
			from, to = lo, top
			if i > 0 {
				from = s.Values[i-1] + gap
			}
			if i < last {
				to = s.Values[i+1] - gap
			}
			return from, to
		}
		if s.Meet == KnobsSwap {
			for _, by := range []int{1, -1} {
				for next := s.held + by; next >= 0 && next <= last && !isOn(s.Fixed, next); next = s.held + by {
					past := s.Values[next] + float64(by)*gap
					from, to := between(next)
					if by > 0 && (v <= s.Values[next] || past > to) || by < 0 && (v >= s.Values[next] || past < from) {
						break
					}
					set(s.held, s.Values[next])
					s.held = next
				}
			}
		}
		// There is room on both sides for the knobs it pushes, up to a fixed one.
		from, to := lo+float64(s.held)*gap, top-float64(last-s.held)*gap
		if s.Meet != KnobsPush {
			from, to = between(s.held)
		}
		for i, fixed := range s.Values {
			if isOn(s.Fixed, i) && i < s.held {
				from = max(from, fixed+float64(s.held-i)*gap)
			} else if isOn(s.Fixed, i) {
				to = min(to, fixed-float64(i-s.held)*gap)
			}
		}
		v = min(max(v, from), to)
		set(s.held, v)
		for i := s.held + 1; i <= last; i++ {
			set(i, max(s.Values[i], s.Values[i-1]+gap))
		}
		for i := s.held - 1; i >= 0; i-- {
			set(i, min(s.Values[i], s.Values[i+1]-gap))
		}
	}

	ringed, at := -1, make([]float32, len(s.Values))
	for i := range s.Values {
		at[i] = part(s.Values[i], lo, hi)
		if isOn(s.Fixed, i) {
			continue
		}
		from, to := lo, hi
		if i > 0 {
			from = s.Values[i-1] + gap
		}
		if i < last {
			to = s.Values[i+1] - gap
		}
		if v := sliderKeys(gtx, &s.knobs[i], s.Values[i], from, to, step, big); v != s.Values[i] {
			set(i, v)
		}
		if gtx.Focused(&s.knobs[i]) {
			ringed = i
		}
		at[i] = part(s.Values[i], lo, hi)
	}
	area := th.track(gtx, at, parts(s.Marks, lo, hi), long, axis, len(at) > 1, ringed, s.Fixed)
	defer clip.Rect{Max: area}.Push(gtx.Ops).Pop()
	s.drag.Add(gtx.Ops)
	for i := range at {
		if isOn(s.Fixed, i) {
			continue
		}
		x := knobAt(at[i], size, knob, axis)
		in := clip.Rect{Min: axis.Convert(image.Pt(x, 0)), Max: axis.Convert(image.Pt(x+knob, gtx.Dp(switchHigh)))}.Push(gtx.Ops)
		event.Op(gtx.Ops, &s.knobs[i])
		in.Pop()
	}
	return layout.Dimensions{Size: area}, changed
}

func sliderAxis(upright bool) layout.Axis {
	if upright {
		return layout.Vertical
	}
	return layout.Horizontal
}

// sliderSteps is where a slider goes from and to and by what, for the zeros too.
func sliderSteps(lo, hi, step, big float64) (_, _, _, _ float64) {
	if lo == 0 && hi == 0 {
		hi = 100
	}
	if step == 0 {
		step = 1
	}
	if big == 0 {
		big = 10 * step
	}
	return lo, hi, step, big
}

// part is how far v is from lo to hi, 0 to 1.
func part(v, lo, hi float64) float32 { return float32(min(max((v-lo)/(hi-lo), 0), 1)) }

func parts(vs []float64, lo, hi float64) []float32 {
	out := make([]float32, len(vs))
	for i, v := range vs {
		out[i] = part(v, lo, hi)
	}
	return out
}

// onStep is the step nearest to v, of those from lo that are not over hi.
func onStep(v, lo, hi, step float64) float64 {
	n := min(math.Round((v-lo)/step), math.Floor((hi-lo)/step+1e-9))
	// 15 digits, as 3 steps of 0.1 are 0.30000000000000004.
	v, _ = strconv.ParseFloat(strconv.FormatFloat(lo+n*step, 'g', 15, 64), 64)
	return v
}
