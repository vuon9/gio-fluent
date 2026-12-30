package rime

import (
	"fmt"
	"image"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// valued is a control with a value, as an app has it: it takes the clicks before
// it lays out the control, in the gtx of the window.
type valued struct {
	id  string
	lay func(th *Theme) (w layout.Widget, value func() any)
}

func clicked(cs []*widget.Clickable, on *int, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		for i, c := range cs {
			if c.Clicked(gtx) {
				*on = (*on + i + 1) % (len(cs) + 1)
			}
		}
		return w(gtx)
	}
}

var allValued = []valued{
	{"checkbox", func(th *Theme) (layout.Widget, func() any) {
		c, on := new(widget.Clickable), 1
		return clicked([]*widget.Clickable{c}, &on, func(gtx layout.Context) layout.Dimensions { return th.Checkbox(gtx, c, on > 0, "Email me") }), func() any { return on }
	}},
	{"switch", func(th *Theme) (layout.Widget, func() any) {
		c, on := new(widget.Clickable), 1
		return clicked([]*widget.Clickable{c}, &on, func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, c, on > 0) }), func() any { return on }
	}},
	{"radio", func(th *Theme) (layout.Widget, func() any) {
		c, on := new(widget.Clickable), 1
		return clicked([]*widget.Clickable{c}, &on, func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, c, on > 0, "My team") }), func() any { return on }
	}},
	{"toggle", func(th *Theme) (layout.Widget, func() any) {
		c, on := new(widget.Clickable), 1
		return clicked([]*widget.Clickable{c}, &on, func(gtx layout.Context) layout.Dimensions { return th.Toggle(gtx, c, "", "Bold", on > 0) }), func() any { return on }
	}},
	{"segmented", func(th *Theme) (layout.Widget, func() any) {
		cs, on := []*widget.Clickable{new(widget.Clickable), new(widget.Clickable)}, 0
		return clicked(cs, &on, func(gtx layout.Context) layout.Dimensions {
			return th.Segmented(gtx, cs, []string{"List", "Board"}, nil, 0)
		}), func() any { return on }
	}},
	{"chips", func(th *Theme) (layout.Widget, func() any) {
		cs, on := []*widget.Clickable{new(widget.Clickable), new(widget.Clickable)}, 0
		return clicked(cs, &on, func(gtx layout.Context) layout.Dimensions {
			return th.Chips(gtx, cs, []string{"List", "Board"}, 0, nil)
		}), func() any { return on }
	}},
	{"stepper", func(th *Theme) (layout.Widget, func() any) {
		cs, on := []*widget.Clickable{new(widget.Clickable), new(widget.Clickable)}, 0
		return clicked(cs, &on, func(gtx layout.Context) layout.Dimensions { return th.Stepper(gtx, cs[0], cs[1], "3", "size") }), func() any { return on }
	}},
	{"slider", func(th *Theme) (layout.Widget, func() any) {
		f := &widget.Float{Value: .4}
		return func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, f, 200) }, func() any { return f.Value }
	}},
	{"step slider", func(th *Theme) (layout.Widget, func() any) {
		s := &StepSlider{Value: 40}
		return func(gtx layout.Context) layout.Dimensions { d, _ := th.StepSlider(gtx, s, 200); return d }, func() any { return s.Value }
	}},
	{"range slider", func(th *Theme) (layout.Widget, func() any) {
		s := &RangeSlider{Values: []float64{20, 60}}
		return func(gtx layout.Context) layout.Dimensions { d, _ := th.RangeSlider(gtx, s, 200); return d }, func() any { return fmt.Sprint(s.Values) }
	}},
	{"select", func(th *Theme) (layout.Widget, func() any) {
		m, on := &Menu{Field: true, Title: "Size"}, 0
		return func(gtx layout.Context) layout.Dimensions {
			d, i := th.Menu(gtx, m, "", []string{"Small", "Large"}[on], []MenuItem{{Label: "Small", Checked: on == 0}, {Label: "Large", Checked: on == 1}}, false)
			if i >= 0 {
				on = i
			}
			return d
		}, func() any { return fmt.Sprint(on, m.Open) }
	}},
	{"date", func(th *Theme) (layout.Widget, func() any) {
		p := &DatePicker{Title: "Due", Value: time.Date(2027, 3, 12, 0, 0, 0, 0, time.UTC)}
		return func(gtx layout.Context) layout.Dimensions { d, _ := th.DatePicker(gtx, p); return d }, func() any { return fmt.Sprint(p.Value, p.cal.menu.Open) }
	}},
	{"time", func(th *Theme) (layout.Widget, func() any) {
		p := &TimePicker{Hour: 9, Minute: 30}
		return func(gtx layout.Context) layout.Dimensions { d, _ := th.TimePicker(gtx, p); return d }, func() any { return p.Hour*60 + p.Minute }
	}},
	{"color", func(th *Theme) (layout.Widget, func() any) {
		p := &ColorPicker{Title: "Label", Value: rgb(0xd13438)}
		return func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, p) }, func() any { return fmt.Sprint(p.Value, p.pop.menu.Open) }
	}},
	{"field", func(th *Theme) (layout.Widget, func() any) {
		f := &Field{Label: "Name"}
		f.Editor.SetText("webshop")
		return func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, f) }, func() any { return f.Text() }
	}},
	{"number", func(th *Theme) (layout.Widget, func() any) {
		n := &NumberField{Field: Field{Label: "Price"}, Value: 20}
		return func(gtx layout.Context) layout.Dimensions { d, _ := th.NumberField(gtx, n); return d }, func() any { return fmt.Sprint(n.Value, n.Text()) }
	}},
	{"suggestions", func(th *Theme) (layout.Widget, func() any) {
		a := &Autocomplete{OnClick: true, Clear: true}
		a.Editor.SetText("Os")
		return func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Autocomplete(gtx, a, []MenuItem{{Label: "Oslo"}, {Label: "Osaka"}})
			return d
		}, func() any { return fmt.Sprint(a.Text(), a.open) }
	}},
	{"combobox", func(th *Theme) (layout.Widget, func() any) {
		c := &Combobox{Picked: []string{"Oslo"}}
		c.Clear = true
		return func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Combobox(gtx, c, []MenuItem{{Label: "Oslo"}, {Label: "Osaka"}})
			return d
		}, func() any { return fmt.Sprint(c.Picked, c.Text(), c.open) }
	}},
	{"combobox with chips", func(th *Theme) (layout.Widget, func() any) {
		c := &Combobox{Several: true, Picked: []string{"Oslo", "Osaka"}}
		return func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Combobox(gtx, c, []MenuItem{{Label: "Oslo"}, {Label: "Osaka"}})
			return d
		}, func() any { return fmt.Sprint(c.Picked, c.open) }
	}},
	{"code", func(th *Theme) (layout.Widget, func() any) {
		c := new(CodeField)
		c.Editor.SetText("123456")
		return func(gtx layout.Context) layout.Dimensions { d, _ := th.CodeField(gtx, c); return d }, func() any { return c.Text() }
	}},
}

// Nothing a person does changes a read-only control, wherever they click and
// whatever they type, and Tab goes to it. The same does change one that is not.
func TestReadOnly(t *testing.T) {
	for _, tt := range allValued {
		t.Run(tt.id, func(t *testing.T) {
			for _, fixed := range []bool{true, false} {
				th := New(true, NewShaper(), Accent{})
				w, value := tt.lay(th)
				var size image.Point
				var before widget.Clickable
				s := &window{th: th}
				s.w = func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &before, Standard, "", "Before") }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Max.X = 260
							if fixed {
								size = th.ReadOnly(gtx, w).Size
							} else {
								size = w(gtx).Size
							}
							return layout.Dimensions{Size: size}
						}))
				}
				s.frame()
				s.frame()
				top := int(ControlHeight)
				start, changed := value(), false
				look := func() { changed = changed || value() != start }
				for x := 4; x < size.X; x += 9 {
					for y := 4; y < size.Y; y += 9 {
						s.press(f32.Pt(float32(x), float32(top+y)))
						s.frame()
						look()
					}
				}
				s.drag(f32.Pt(100, float32(top+size.Y/2)), f32.Pt(30, float32(top+size.Y/2)))
				look()
				s.r.Source().Execute(key.FocusCmd{Tag: &before})
				s.frame()
				s.frame()
				s.r.MoveFocus(key.FocusForward)
				s.frame()
				s.frame()
				if at := s.r.Source().Focus(); at == nil || at == &before {
					t.Errorf("read-only %v: Tab does not go to it", fixed)
				}
				for _, k := range []key.Name{key.NameUpArrow, key.NameLeftArrow, key.NameSpace, key.NameReturn, key.NameDeleteBackward, key.NameDownArrow, key.NameHome, key.NameEnd, "7"} {
					s.pressed(k)
					look()
				}
				s.r.Queue(key.EditEvent{Text: "7"})
				s.frame()
				look()
				if changed == fixed {
					t.Errorf("read-only %v: changed %v, from %v to %v", fixed, changed, start, value())
				}
			}
		})
	}
}

func (s *window) drag(from, to f32.Point) {
	for _, e := range []struct {
		k  pointer.Kind
		b  pointer.Buttons
		at f32.Point
	}{{pointer.Move, 0, from}, {pointer.Press, pointer.ButtonPrimary, from}, {pointer.Move, pointer.ButtonPrimary, to}, {pointer.Release, 0, to}} {
		s.r.Queue(pointer.Event{Kind: e.k, Source: pointer.Mouse, Buttons: e.b, Position: e.at})
		s.frame()
	}
}

// A read-only control looks neither as one that works nor as a disabled one.
func TestReadOnlyLooks(t *testing.T) {
	w, err := headless.NewWindow(280, 90)
	if err != nil {
		t.Skip(err)
	}
	defer w.Release()
	for _, dark := range []bool{true, false} {
		for _, tt := range allValued {
			th := New(dark, NewShaper(), NewAccent(rgb(0x3a63d8), dark))
			lay, _ := tt.lay(th)
			var pix [3][]byte
			for i := range pix {
				ops := new(op.Ops)
				var r input.Router
				gtx := layout.Context{Ops: ops, Now: time.Unix(100, 0), Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(280, 90)}}
				paint.Fill(ops, th.Bg2)
				switch i {
				case 0:
					lay(gtx)
				case 1:
					th.ReadOnly(gtx, lay)
				case 2:
					lay(gtx.Disabled())
				}
				if err := w.Frame(ops); err != nil {
					t.Fatal(err)
				}
				img := image.NewRGBA(image.Rect(0, 0, 280, 90))
				if err := w.Screenshot(img); err != nil {
					t.Fatal(err)
				}
				pix[i] = img.Pix
			}
			if slices.Equal(pix[1], pix[0]) {
				t.Errorf("dark %v, %s: it looks as one that works", dark, tt.id)
			}
			if slices.Equal(pix[1], pix[2]) {
				t.Errorf("dark %v, %s: it looks as a disabled one", dark, tt.id)
			}
		}
	}
}

// The text of a read-only field and a code can be copied, but not a hidden one,
// and a button beside them works.
func TestReadOnlyCopies(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		th := New(true, NewShaper(), Accent{})
		f, c, b, clicks := &Field{Password: hidden}, &CodeField{Field: Field{Password: hidden}}, new(widget.Clickable), 0
		f.Editor.SetText("webshop")
		c.Editor.SetText("123456")
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
			if b.Clicked(gtx) {
				clicks++
			}
			return th.ReadOnly(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, b, Standard, "", "Edit") }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, f) }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { d, _ := th.CodeField(gtx, c); return d }))
			})
		}}
		s.frame()
		for _, tt := range []struct {
			tag  *widget.Editor
			want string
		}{{&f.Editor, "webshop"}, {&c.Editor, "123456"}} {
			s.r.Source().Execute(key.FocusCmd{Tag: tt.tag})
			s.frame()
			s.frame()
			for _, name := range []key.Name{"A", "V", "X", "C"} {
				s.r.Queue(key.Event{Name: name, Modifiers: key.ModShortcut, State: key.Press})
				s.frame()
				if s.r.ClipboardRequested() {
					s.r.Queue(transfer.DataEvent{Type: "application/text", Open: func() io.ReadCloser { return io.NopCloser(strings.NewReader("999")) }})
					s.frame()
				}
			}
			want := tt.want
			if hidden {
				want = ""
			}
			if _, got, _ := s.r.WriteClipboard(); string(got) != want || tt.tag.Text() != tt.want {
				t.Errorf("hidden %v: it copies %q and says %q, want %q and %q", hidden, got, tt.tag.Text(), want, tt.want)
			}
			if tt.tag.ReadOnly {
				t.Error("the editor stays read-only for the app")
			}
		}
		s.clickText(t, "Edit")
		s.frame()
		if clicks != 1 {
			t.Errorf("the button took %d clicks", clicks)
		}
	}
}

// Radio buttons are one stop for Tab, at the picked one, and none can be clicked.
// The keys stay at a control that becomes read-only, and that works again.
func TestReadOnlyRadios(t *testing.T) {
	th, cs, on, fixed := New(true, NewShaper(), Accent{}), []*widget.Clickable{new(widget.Clickable), new(widget.Clickable), new(widget.Clickable)}, 2, true
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		for i, c := range cs {
			if c.Clicked(gtx) {
				on = i
			}
		}
		w := func(gtx layout.Context) layout.Dimensions {
			th.Arrows(gtx, cs, on, true)
			var kids []layout.FlexChild
			for i, c := range cs {
				kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, c, i == on, fmt.Sprint("Choice ", i)) }))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		}
		if fixed {
			return th.ReadOnly(gtx, w)
		}
		return w(gtx)
	}}
	s.frame()
	s.frame()
	for i := range cs {
		s.press(f32.Pt(20, float32(i)*float32(SmallHeight)+10))
		s.frame()
		if on != 2 {
			t.Fatalf("a click picked %d", on)
		}
	}
	for range 4 {
		s.r.MoveFocus(key.FocusForward)
		s.frame()
		s.frame()
		if at := s.r.Source().Focus(); at != nil && at != event.Tag(fixedStop{cs[2]}) {
			t.Fatalf("Tab went to %v", at)
		}
	}
	s.r.Source().Execute(key.FocusCmd{Tag: fixedStop{cs[2]}})
	for _, tt := range []struct {
		fixed bool
		at    any
	}{{true, fixedStop{cs[2]}}, {false, cs[2]}, {true, fixedStop{cs[2]}}} {
		fixed = tt.fixed
		for range 3 {
			s.frame()
		}
		if at := s.r.Source().Focus(); at != tt.at {
			t.Errorf("read-only %v: the keys are at %T", tt.fixed, at)
		}
	}
}
