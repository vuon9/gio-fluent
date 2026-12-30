package rime

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

func routed(r *input.Router, w layout.Widget) {
	ops := new(op.Ops)
	w(layout.Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(400, 200)}})
	r.Frame(ops)
}

// What a screen reader gets of each control: its class, name and state, and
// the names of what is in it.
func TestSemantics(t *testing.T) {
	th := New(false, NewShaper(), Accent{})
	c, x := new(widget.Clickable), new(widget.Clickable)
	one, two := []*widget.Clickable{c, x}, []string{"List", "Board"}
	checked := []MenuItem{{Label: "Small", Checked: true}}
	for _, tt := range []struct {
		id   string
		w    layout.Widget
		want string
	}{
		{"button", func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, c, Primary, "", "Save") }, "Button Save"},
		{"icon button", func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, c, Subtle, "copy", "Copy", false)
		}, "Button Copy"},
		{"switch on", func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, c, true) }, "Switch selected"},
		{"switch off", func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, c, false) }, "Switch"},
		{"segmented", func(gtx layout.Context) layout.Dimensions { return th.Segmented(gtx, one, two, two, 1) }, "RadioButton List, RadioButton Board selected"},
		{"chips", func(gtx layout.Context) layout.Dimensions { return th.Chips(gtx, one, two, 0, nil) }, "RadioButton List selected, RadioButton Board"},
		{"icon toggle on", func(gtx layout.Context) layout.Dimensions {
			return th.SmallIconToggle(gtx, c, "pin", "Unpin", false, true)
		}, "Button Unpin selected"},
		{"toggle on", func(gtx layout.Context) layout.Dimensions { return th.Toggle(gtx, c, "", "Bold", true) }, "Button Bold selected"},
		{"small button", func(gtx layout.Context) layout.Dimensions { return th.SmallButton(gtx, c, Standard, "Undo") }, "Button Undo"},
		{"nav item", func(gtx layout.Context) layout.Dimensions {
			return th.NavItem(gtx, c, "chat", "Sessions", "", false, true)
		}, "Button Sessions selected"},
		{"tabs", func(gtx layout.Context) layout.Dimensions {
			return th.TabRow(gtx, new(Tabs), []Tab{{Label: "a.go", Close: true}}, 0)
		}, "Button a.go selected, Button Close a.go"},
		{"section", func(gtx layout.Context) layout.Dimensions { return th.Section(gtx, c, "Details", false) }, "Button Details"},
		{"confirm", func(gtx layout.Context) layout.Dimensions { return th.Confirm(gtx, "Sure?", "Remove", c, x) }, "Button Cancel, Button Remove"},
		{"menu", func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Menu(gtx, new(Menu), "", "Size", checked, false)
			return d
		}, "Button Size"},
		{"checkbox", func(gtx layout.Context) layout.Dimensions { return th.Checkbox(gtx, c, true, "Email me") }, "CheckBox Email me selected"},
		{"check all, all on", func(gtx layout.Context) layout.Dimensions { return th.CheckAll(gtx, c, 3, 3, "All") }, "CheckBox All selected"},
		{"check all, some on", func(gtx layout.Context) layout.Dimensions { return th.CheckAll(gtx, c, 2, 3, "All") }, "CheckBox All"},
		{"check all, none on", func(gtx layout.Context) layout.Dimensions { return th.CheckAll(gtx, c, 0, 3, "All") }, "CheckBox All"},
		{"check all of nothing", func(gtx layout.Context) layout.Dimensions { return th.CheckAll(gtx, c, 0, 0, "All") }, "CheckBox All"},
		{"radio", func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, c, false, "My team") }, "RadioButton My team"},
		{"stepper", func(gtx layout.Context) layout.Dimensions { return th.Stepper(gtx, c, x, "3", "text size") }, "Button Less text size, Button More text size"},
		{"time", func(gtx layout.Context) layout.Dimensions {
			d, _ := th.TimePicker(gtx, &TimePicker{Hour: 9, Title: "Alarm"})
			return d
		}, "Button Alarm hour 09, Button Alarm minute 00, Button Alarm Later, Button Alarm Earlier"},
		{"date", func(gtx layout.Context) layout.Dimensions {
			d, _ := th.DatePicker(gtx, &DatePicker{Title: "Due date"})
			return d
		}, "Button Due date Pick a date"},
		{"color", func(gtx layout.Context) layout.Dimensions {
			return th.ColorButton(gtx, &ColorPicker{Title: "Accent", Value: rgb(0x336699)})
		}, "Button Accent #336699"},
		{"colors", func(gtx layout.Context) layout.Dimensions {
			return th.ColorPicker(gtx, &ColorPicker{Value: white, Swatches: []color.NRGBA{white, black}, Basic: true})
		}, "RadioButton #FFFFFF selected, RadioButton #000000"},
		{"item", th.Item(Item{Name: "Calendar", About: "Signed in", Click: c}), "Button Calendar"},
		{"item, no press", th.Item(Item{Name: "Calendar"}), ""},
		{"icon menu", func(gtx layout.Context) layout.Dimensions {
			d, _ := th.IconMenu(gtx, &Menu{Title: "More"}, "more_horizontal", false, checked)
			return d
		}, "Button More"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			r := new(input.Router)
			routed(r, tt.w)
			if got := said(r); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// said lists the controls a screen reader finds in r.
func said(r *input.Router) string {
	var out []string
	for _, n := range r.AppendSemantics(nil) {
		if n.Desc.Class == semantic.Unknown {
			continue
		}
		words := []string{n.Desc.Class.String()}
		if n.Desc.Label != "" {
			words = append(words, n.Desc.Label)
		}
		words = append(words, texts(n)...)
		if n.Desc.Selected {
			words = append(words, "selected")
		}
		out = append(out, strings.Join(words, " "))
	}
	return strings.Join(out, ", ")
}

func texts(n input.SemanticNode) []string {
	var out []string
	for _, k := range n.Children {
		if k.Desc.Class != semantic.Unknown {
			continue
		}
		if k.Desc.Label != "" {
			out = append(out, k.Desc.Label)
		}
		out = append(out, texts(k)...)
	}
	return out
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

// Hover titles are for some choices, or none: the pointer goes over each all
// the same.
func TestNoTips(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	bs, labels := []*widget.Clickable{new(widget.Clickable), new(widget.Clickable)}, []string{"List", "Board"}
	for _, tips := range [][]string{nil, {}, {"As a list"}} {
		for name, w := range map[string]layout.Widget{
			"Segmented":     func(gtx layout.Context) layout.Dimensions { return th.Segmented(gtx, bs, labels, tips, 0) },
			"SegmentedFill": func(gtx layout.Context) layout.Dimensions { return th.SegmentedFill(gtx, bs, labels, tips, 0) },
			"Chips": func(gtx layout.Context) layout.Dimensions {
				return th.Chips(gtx, bs, labels, 0, make([]bool, len(tips)))
			},
		} {
			t.Run(fmt.Sprint(name, len(tips)), func(t *testing.T) {
				defer func() {
					if err := recover(); err != nil {
						t.Error(tips, err)
					}
				}()
				r := new(input.Router)
				routed(r, w)
				over := 0
				for x := float32(5); x < 400; x += 10 {
					r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(x, 15)})
					routed(r, w)
					if bs[1].Hovered() {
						over++
					}
				}
				if over == 0 {
					t.Error("the pointer was never over the second choice")
				}
			})
		}
	}
}
