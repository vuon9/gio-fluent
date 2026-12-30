package rime

import (
	"slices"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget"
)

// mouseAt is on a slider that is 226 long. Its knob is 26, so that a knob's
// middle is at 0 to 200 of it.
func mouseAt(kind pointer.Kind, at float32, upright bool) event.Event {
	pos := f32.Pt(at+13, 10)
	if upright {
		pos = f32.Pt(10, 213-at)
	}
	return pointer.Event{Kind: kind, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos}
}

// Tab reaches a slider, the keys move it, and it stops at its ends.
func TestSliderKeys(t *testing.T) {
	th, r, f := New(false, NewShaper(), Accent{}), new(input.Router), &widget.Float{Value: .92}
	frame := func() {
		routed(r, func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, f, 200) })
	}
	frame()
	r.MoveFocus(key.FocusForward)
	for _, tt := range []struct {
		press key.Name
		mods  key.Modifiers
		want  float32
	}{
		{key.NameRightArrow, 0, .97}, {key.NameRightArrow, 0, 1}, {key.NameLeftArrow, 0, .95}, {key.NameDownArrow, 0, .9}, {key.NameUpArrow, 0, .95},
		{key.NameLeftArrow, key.ModShift, .75}, {key.NamePageDown, 0, .55}, {key.NamePageUp, 0, .75}, {key.NameHome, 0, 0}, {key.NameEnd, 0, 1},
	} {
		frame()
		r.Queue(key.Event{Name: tt.press, Modifiers: tt.mods, State: key.Press})
		frame()
		if d := f.Value - tt.want; d > .001 || d < -.001 {
			t.Fatalf("%s: %v, want %v", tt.press, f.Value, tt.want)
		}
	}
}

// A StepSlider lands on its steps only, with the keys and the mouse.
func TestStepSlider(t *testing.T) {
	const left, right, shift = key.NameLeftArrow, key.NameRightArrow, key.ModShift
	press := func(n key.Name, m key.Modifiers) event.Event {
		return key.Event{Name: n, Modifiers: m, State: key.Press}
	}
	// The slider is 226 wide with a knob of 26, so its middle is on x-13 of 200.
	at := func(kinds pointer.Kind, x float32) event.Event {
		return pointer.Event{Kind: kinds, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x+13, 10)}
	}
	click := func(x float32) []event.Event { return []event.Event{at(pointer.Press, x), at(pointer.Release, x)} }
	for _, tt := range []struct {
		id      string
		s       StepSlider
		do      []event.Event
		want    float64
		changed bool
	}{
		{"a step", StepSlider{Value: 60, Max: 200, Step: 5}, []event.Event{press(right, 0)}, 65, true},
		{"a click between steps", StepSlider{Max: 200, Step: 5}, click(63), 65, true},
		{"a drag between steps", StepSlider{Max: 200, Step: 5}, []event.Event{at(pointer.Press, 0), at(pointer.Move, 50), at(pointer.Move, 122)}, 120, true},
		{"a click on where it is", StepSlider{Value: 65, Max: 200, Step: 5}, click(63), 65, false},
		{"nothing done", StepSlider{Value: 63, Max: 200, Step: 5}, nil, 63, false},
		{"from between steps", StepSlider{Value: 63, Max: 200, Step: 5}, []event.Event{press(right, 0)}, 70, true},
		{"a big step is 10", StepSlider{Value: 60, Max: 200, Step: 5}, []event.Event{press(right, shift)}, 110, true},
		{"a big step of its own", StepSlider{Value: 60, Max: 200, Step: 5, Big: 20}, []event.Event{press(key.NamePageDown, 0)}, 40, true},
		{"past the end", StepSlider{Value: 195, Max: 200, Step: 5}, []event.Event{press(right, shift)}, 200, true},
		{"at the end", StepSlider{Value: 200, Max: 200, Step: 5}, []event.Event{press(right, 0)}, 200, false},
		{"Home", StepSlider{Value: 5, Min: -20, Max: 20}, []event.Event{press(key.NameHome, 0)}, -20, true},
		{"End", StepSlider{Value: 5, Min: -20, Max: 20}, []event.Event{press(key.NameEnd, 0)}, 20, true},
		{"steps that do not end at Max", StepSlider{Max: 100, Step: 40}, []event.Event{press(key.NameEnd, 0)}, 80, true},
		{"a click at the end of those", StepSlider{Max: 100, Step: 40}, click(200), 80, true},
		{"steps from Min", StepSlider{Value: 3, Min: 3, Max: 23, Step: 10}, []event.Event{press(right, 0)}, 13, true},
		{"steps of a tenth", StepSlider{Value: .2, Max: 1, Step: .1}, []event.Event{press(right, 0)}, .3, true},
		{"the zero value", StepSlider{}, []event.Event{press(right, 0), press(key.NamePageUp, 0)}, 11, true},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, r, s, changed := New(false, NewShaper(), Accent{}), new(input.Router), tt.s, false
			frame := func() {
				routed(r, func(gtx layout.Context) layout.Dimensions {
					d, c := th.StepSlider(gtx, &s, 226)
					changed = changed || c
					return d
				})
			}
			frame()
			r.MoveFocus(key.FocusForward)
			frame()
			for _, e := range tt.do {
				r.Queue(e)
				frame()
			}
			if s.Value != tt.want || changed != tt.changed {
				t.Errorf("%v, changed %v; want %v, %v", s.Value, changed, tt.want, tt.changed)
			}
		})
	}
}

// A press at the very ends of a slider takes it all the way.
func TestSliderEnds(t *testing.T) {
	th, r, f := New(false, NewShaper(), Accent{}), new(input.Router), &widget.Float{Value: .5}
	frame := func() {
		routed(r, func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, f, 200) })
	}
	for _, tt := range []struct{ x, want float32 }{{199, 1}, {1, 0}} {
		frame()
		for _, k := range []pointer.Kind{pointer.Press, pointer.Release} {
			r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(tt.x, 10)})
		}
		frame()
		if f.Value != tt.want {
			t.Errorf("a press at %v: %v, want %v", tt.x, f.Value, tt.want)
		}
	}
}

// The knobs of a RangeSlider stay in order and apart. The mouse takes the
// nearest one, which pushes the others, and the keys stop at the next one.
func TestRangeSlider(t *testing.T) {
	const left, right, tab = key.NameLeftArrow, key.NameRightArrow, key.NameTab
	drag := func(at ...float32) (out []event.Event) {
		out = append(out, mouseAt(pointer.Press, at[0], false))
		for _, x := range at[1:] {
			out = append(out, mouseAt(pointer.Move, x, false))
		}
		return append(out, mouseAt(pointer.Release, at[len(at)-1], false))
	}
	keys := func(names ...key.Name) (out []event.Event) {
		for _, n := range names {
			out = append(out, key.Event{Name: n, State: key.Press})
		}
		return out
	}
	price := func(gap int, vs ...float64) RangeSlider {
		return RangeSlider{Values: vs, Max: 200, Step: 5, Gap: gap}
	}
	held := func(gap int, vs ...float64) RangeSlider { // at the first value
		s := price(gap, vs...)
		s.Fixed = []bool{true}
		return s
	}
	for _, tt := range []struct {
		id      string
		s       RangeSlider
		do      []event.Event
		want    []float64
		changed bool
	}{
		{"a press near the low one", price(0, 40, 120), drag(58), []float64{60, 120}, true},
		{"a press near the high one", price(0, 40, 120), drag(103), []float64{40, 105}, true},
		{"a drag between steps", price(0, 40, 120), drag(40, 50, 72), []float64{70, 120}, true},
		{"a drag pushes the next", price(0, 40, 120), drag(40, 80, 150), []float64{150, 150}, true},
		{"and keeps apart", price(4, 40, 120), drag(40, 80, 150), []float64{150, 170}, true},
		{"up to where there is room", price(4, 40, 120), drag(40, 80, 200), []float64{180, 200}, true},
		{"down too", price(4, 40, 120), drag(120, 80, 0), []float64{0, 20}, true},
		{"a push does not go back", price(0, 40, 120), drag(40, 150, 60), []float64{60, 150}, true},
		{"three, pushed", price(2, 20, 50, 80), drag(20, 60, 75), []float64{75, 85, 95}, true},
		{"on each other, up", price(0, 60, 60), drag(60, 90), []float64{60, 90}, true},
		{"on each other, down", price(0, 60, 60), drag(60, 30), []float64{30, 60}, true},
		{"on each other, a press before", price(0, 60, 60), drag(30), []float64{30, 60}, true},
		{"on each other at the end", price(0, 200, 200), drag(200, 150), []float64{150, 200}, true},
		{"a press on a knob", price(0, 40, 120), drag(40), []float64{40, 120}, false},
		{"the keys, on the first", price(0, 40, 120), keys(right), []float64{45, 120}, true},
		{"Tab goes to the next", price(0, 40, 120), keys(tab, left), []float64{40, 115}, true},
		{"the keys stop at the next", price(4, 90, 120), keys(right, right, right, key.NameEnd), []float64{100, 120}, true},
		{"and at the one before", price(4, 90, 120), keys(tab, key.NameHome), []float64{90, 110}, true},
		{"a fixed low end, a press beside it", held(0, 40, 120), drag(45), []float64{40, 45}, true},
		{"nothing goes past it", held(0, 40, 120), drag(120, 80, 0), []float64{40, 40}, true},
		{"and it keeps the gap", held(4, 40, 120), drag(120, 80, 0), []float64{40, 60}, true},
		{"the other one on it, up", held(0, 40, 40), drag(40, 90), []float64{40, 90}, true},
		{"the other one on it, down", held(0, 40, 40), drag(40, 10), []float64{40, 40}, false},
		{"Tab skips it", held(0, 40, 120), keys(left), []float64{40, 115}, true},
		{"a push stops at a fixed high end", RangeSlider{Values: []float64{20, 50, 80}, Gap: 5, Fixed: []bool{false, false, true}}, drag(40, 100, 190), []float64{70, 75, 80}, true},
		{"all fixed", RangeSlider{Values: []float64{20, 80}, Fixed: []bool{true, true}}, append(drag(20, 100), keys(right)...), []float64{20, 80}, false},
		{"nothing done, between steps", price(0, 41, 118), nil, []float64{41, 118}, false},
		{"the zero value", RangeSlider{}, nil, []float64{0, 100}, false},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, r, s, changed := New(false, NewShaper(), Accent{}), new(input.Router), tt.s, false
			frame := func() {
				routed(r, func(gtx layout.Context) layout.Dimensions {
					d, c := th.RangeSlider(gtx, &s, 226)
					changed = changed || c
					return d
				})
			}
			frame()
			r.MoveFocus(key.FocusForward)
			frame()
			for _, e := range tt.do {
				if k, ok := e.(key.Event); ok && k.Name == tab {
					r.MoveFocus(key.FocusForward)
				} else {
					r.Queue(e)
				}
				frame()
			}
			if !slices.Equal(s.Values, tt.want) || changed != tt.changed {
				t.Errorf("%v, changed %v; want %v, %v", s.Values, changed, tt.want, tt.changed)
			}
		})
	}
}

// An upright slider goes from the bottom up.
func TestUprightSliders(t *testing.T) {
	th, r := New(false, NewShaper(), Accent{}), new(input.Router)
	one, two := StepSlider{Max: 200, Step: 5, Upright: true}, RangeSlider{Values: []float64{40, 120}, Max: 200, Step: 5, Upright: true}
	for id, w := range map[string]layout.Widget{
		"one": func(gtx layout.Context) layout.Dimensions { d, _ := th.StepSlider(gtx, &one, 226); return d },
		"two": func(gtx layout.Context) layout.Dimensions { d, _ := th.RangeSlider(gtx, &two, 226); return d },
	} {
		r = new(input.Router)
		routed(r, w)
		for _, k := range []pointer.Kind{pointer.Press, pointer.Release} {
			r.Queue(mouseAt(k, 162, true))
		}
		routed(r, w)
		if id == "one" && one.Value != 160 || id == "two" && !slices.Equal(two.Values, []float64{40, 160}) {
			t.Errorf("%s: a press at 162 of 200 from the bottom: %v, %v", id, one.Value, two.Values)
		}
	}
}
