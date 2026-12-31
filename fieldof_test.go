package rime

import (
	"image"
	"slices"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// controlForm is a window with a form of a text field, a select, radio buttons
// and a checkbox, all of them needed.
type controlForm struct {
	*window
	name, plan, who, agree Field
	menu                   Menu
	radios                 [2]widget.Clickable
	box, send              widget.Clickable
	picked, whom           int // from 1, 0 for none
	agreed                 bool
	sent                   int
	off                    bool
}

func newControlForm(at CheckTime) *controlForm {
	c := &controlForm{name: Field{Label: "Name", Required: true}, plan: Field{Label: "Plan", Required: true, CheckAt: at}, who: Field{Label: "Who", Required: true}, menu: Menu{Field: true, Title: "Plan"},
		agree: Field{Check: func(v string) string {
			if v == "" {
				return "You have to agree."
			}
			return ""
		}}}
	c.name.Editor.SetText("shop")
	th := New(true, NewShaper(), Accent{})
	plans := []string{"Free", "Team"}
	c.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if sent, _ := (Form{&c.name, &c.plan, &c.who, &c.agree}).Sent(gtx, &c.send); sent {
			c.sent++
		}
		for i := range c.radios {
			if c.radios[i].Clicked(gtx) {
				c.whom = i + 1
			}
		}
		if c.box.Clicked(gtx) {
			c.agreed = !c.agreed
		}
		if c.off {
			gtx = gtx.Disabled()
		}
		at := func(v []string, i int) string {
			if i == 0 {
				return ""
			}
			return v[i-1]
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &c.name) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.FieldOf(gtx, &c.plan, at(plans, c.picked), func(gtx layout.Context) layout.Dimensions {
					d, i := th.Menu(gtx, &c.menu, "", at(plans, c.picked), []MenuItem{{Label: "Free"}, {Label: "Team"}}, false)
					if i >= 0 {
						c.picked = i + 1
					}
					return d
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.FieldOf(gtx, &c.who, at([]string{"Me", "All"}, c.whom), func(gtx layout.Context) layout.Dimensions {
					bs := []*widget.Clickable{&c.radios[0], &c.radios[1]}
					th.Arrows(gtx, bs, c.whom-1, true)
					return layout.Flex{}.Layout(gtx, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, bs[0], c.whom == 1, "Me") }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, bs[1], c.whom == 2, "All") }))
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.FieldOf(gtx, &c.agree, map[bool]string{true: "yes"}[c.agreed], func(gtx layout.Context) layout.Dimensions {
					return th.Checkbox(gtx, &c.box, c.agreed, "I agree")
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &c.send, Primary, "", "Send") }))
	}}
	c.frame()
	c.frame()
	return c
}

func (c *controlForm) focus(tag event.Tag) {
	c.r.Source().Execute(key.FocusCmd{Tag: tag})
	c.frame()
	c.frame()
}

// A form checks a select, radio buttons and a checkbox as it does its text
// fields, and gives the first wrong one the keys.
func TestFieldOfInForm(t *testing.T) {
	for _, tt := range []struct {
		id               string
		picked, whom     int
		agreed           bool
		plan, who, agree string
		keys             func(c *controlForm) event.Tag
		sent             int
	}{
		{"all is there", 1, 2, true, "", "", "", func(c *controlForm) event.Tag { return nil }, 1},
		{"nothing is picked", 0, 0, false, "This is needed.", "This is needed.", "You have to agree.", func(c *controlForm) event.Tag { return &c.menu.button }, 0},
		{"no radio button", 1, 0, true, "", "This is needed.", "", func(c *controlForm) event.Tag { return &c.radios[0] }, 0},
		{"no tick", 2, 1, false, "", "", "You have to agree.", func(c *controlForm) event.Tag { return &c.box }, 0},
	} {
		t.Run(tt.id, func(t *testing.T) {
			c := newControlForm(CheckOnSend)
			c.picked, c.whom, c.agreed = tt.picked, tt.whom, tt.agreed
			c.frame()
			c.clickText(t, "Send")
			c.frame()
			c.frame()
			if c.plan.Err != tt.plan || c.who.Err != tt.who || c.agree.Err != tt.agree || c.sent != tt.sent {
				t.Errorf("errors %q, %q, %q, sent %d times; want %q, %q, %q, %d", c.plan.Err, c.who.Err, c.agree.Err, c.sent, tt.plan, tt.who, tt.agree, tt.sent)
			}
			if want := tt.keys(c); want != nil && c.r.Source().Focus() != want {
				t.Errorf("the first wrong one does not have the keys, but %T", c.r.Source().Focus())
			}
			c.picked, c.whom, c.agreed = 1, 1, true
			c.frame()
			c.frame()
			if c.plan.Err+c.who.Err+c.agree.Err != "" {
				t.Errorf("after it is fixed it still says %q", c.plan.Err+c.who.Err+c.agree.Err)
			}
		})
	}
}

// With CheckOnLeave it is checked when the keys leave the control, and not when
// its own menu takes them.
func TestFieldOfOnLeave(t *testing.T) {
	c := newControlForm(CheckOnLeave)
	c.picked = 1
	c.focus(&c.menu.button)
	c.picked = 0 // cleared by the app
	c.frame()
	c.frame()
	if c.plan.Err != "" {
		t.Errorf("it says %q while it has the keys", c.plan.Err)
	}
	c.focus(&c.send)
	if c.plan.Err != "This is needed." {
		t.Errorf("it says %q once it is left", c.plan.Err)
	}
}

// With Wait a field checks that long after the last change, and at once when it
// is sent.
func TestFieldWait(t *testing.T) {
	const wait = 500 * time.Millisecond
	ft := newFormTest(CheckOnType)
	ft.email.Wait, ft.now = wait, time.Unix(1000, 0)
	is := func(when, want string) {
		t.Helper()
		if ft.email.Err != want {
			t.Errorf("%s: %q, want %q", when, ft.email.Err, want)
		}
	}
	later := func(d time.Duration) {
		ft.now = ft.now.Add(d)
		ft.frame()
	}
	ft.typed(&ft.email, "a")
	later(wait * 3 / 4)
	ft.typed(&ft.email, "n")
	later(wait * 3 / 4)
	is("while it is typed", "")
	later(wait / 2)
	is("after the wait", needAt)
	ft.typed(&ft.email, "@")
	is("just fixed", needAt)
	later(wait)
	is("fixed", "")

	ft = newFormTest(CheckOnType)
	ft.email.Wait, ft.now = wait, time.Unix(1000, 0)
	ft.typed(&ft.email, "a")
	ft.clickText(t, "Send")
	ft.frame()
	is("sent", needAt)
}

// A disabled control is as dim in a field as on its own.
func TestFieldOfDim(t *testing.T) {
	w, err := headless.NewWindow(200, 40)
	if err != nil {
		t.Skip(err)
	}
	defer w.Release()
	for _, dark := range []bool{true, false} {
		th, box := New(dark, NewShaper(), Accent{}), new(widget.Clickable)
		draw := func(in bool) *image.RGBA {
			ops := new(op.Ops)
			gtx := layout.Context{Ops: ops, Now: time.Unix(100, 0), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(200, 40)}}.Disabled()
			paint.Fill(ops, th.Bg1)
			control := func(gtx layout.Context) layout.Dimensions { return th.Checkbox(gtx, box, true, "I agree") }
			if in {
				th.FieldOf(gtx, new(Field), "", control)
			} else {
				control(gtx)
			}
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			img := image.NewRGBA(image.Rect(0, 0, 200, 40))
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			return img
		}
		if !slices.Equal(draw(true).Pix, draw(false).Pix) {
			t.Errorf("dark %v: it looks different in a field", dark)
		}
	}
}

// A select and a date picker in a field are as wide as a text field. What has a
// size of its own, or is beside something, keeps it.
func TestFieldOfWide(t *testing.T) {
	th, menu, day, box, on := New(true, NewShaper(), Accent{}), &Menu{Field: true}, new(DatePicker), new(widget.Clickable), new(widget.Clickable)
	clock, hue := new(TimePicker), new(ColorPicker)
	pick := func(gtx layout.Context) layout.Dimensions {
		d, _ := th.Menu(gtx, menu, "", "Team", []MenuItem{{Label: "Team"}}, false)
		return d
	}
	date := func(gtx layout.Context) layout.Dimensions { d, _ := th.DatePicker(gtx, day); return d }
	for _, tt := range []struct {
		id   string
		w    layout.Widget
		wide bool
	}{
		{"select", pick, true},
		{"date picker", date, true},
		{"two under each other", func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(pick), layout.Rigid(date))
		}, true},
		{"checkbox", func(gtx layout.Context) layout.Dimensions { return th.Checkbox(gtx, box, true, "I agree") }, false},
		{"radio button", func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, box, true, "Me") }, false},
		{"switch", func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, on, true) }, false},
		{"button", func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, on, Standard, "", "Pick") }, false},
		{"segments", func(gtx layout.Context) layout.Dimensions {
			return th.Segmented(gtx, []*widget.Clickable{box, on}, []string{"Day", "Week"}, nil, 0)
		}, false},
		{"time picker", func(gtx layout.Context) layout.Dimensions { d, _ := th.TimePicker(gtx, clock); return d }, false},
		{"color button", func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, hue) }, false},
	} {
		t.Run(tt.id, func(t *testing.T) {
			const width = 400
			gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(width, 300)}}
			own, in := tt.w(gtx).Size, image.Point{}
			th.FieldOf(gtx, new(Field), "", func(gtx layout.Context) layout.Dimensions {
				d := tt.w(gtx)
				in = d.Size
				return d
			})
			want := own
			if tt.wide {
				want.X = width
			}
			if in != want {
				t.Errorf("it is %v in a field, want %v", in, want)
			}
		})
	}
	t.Run("two side by side", func(t *testing.T) {
		gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(400, 300)}}
		want := pick(gtx).Size
		th.FieldOf(gtx, new(Field), "", func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				d := pick(gtx)
				if d.Size != want {
					t.Errorf("the first is %v, want %v", d.Size, want)
				}
				return d
			}), layout.Rigid(date))
		})
	})
}

// A select and a date picker get the red edge that a text field has, when their
// field has an error.
func TestFieldOfWrong(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	m, p := &Menu{Field: true}, new(DatePicker)
	for name, control := range map[string]layout.Widget{
		"a select": func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Menu(gtx, m, "", "One", nil, false)
			return d
		},
		"a date": func(gtx layout.Context) layout.Dimensions {
			d, _ := th.DatePicker(gtx, p)
			return d
		},
	} {
		for _, err := range []string{"", "This is needed."} {
			size := image.Pt(200, 90)
			w, e := headless.NewWindow(size.X, size.Y)
			if e != nil {
				t.Skip(e)
			}
			ops := new(op.Ops)
			gtx := layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}
			paint.Fill(ops, black)
			th.Begin(gtx)
			th.FieldOf(gtx, &Field{Err: err}, "", control)
			th.End(gtx)
			img := image.NewRGBA(image.Rectangle{Max: size})
			if e := w.Frame(ops); e != nil {
				t.Fatal(e)
			}
			if e := w.Screenshot(img); e != nil {
				t.Fatal(e)
			}
			w.Release()
			if c := img.RGBAAt(size.X/2, 0); (c.R > c.B+50) != (err != "") {
				t.Errorf("%s with the error %q has the edge %v", name, err, c)
			}
		}
	}
}
