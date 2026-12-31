package rime

import (
	"bytes"
	"image"
	"slices"
	"testing"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// A control in a disabled gtx does not look like one that works.
func TestDisabledLooks(t *testing.T) {
	size := image.Pt(300, 80)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip("nothing to draw with: ", err)
	}
	defer w.Release()
	for _, dark := range []bool{true, false} {
		th := New(dark, NewShaper(), NewAccent(rgb(0x3a63d8), dark))
		c, x := new(widget.Clickable), new(widget.Clickable)
		two, labels := []*widget.Clickable{c, x}, []string{"List", "Board"}
		filled := &Field{Label: "Name", Icon: "search"}
		filled.Editor.SetText("webshop")
		for _, tt := range []struct {
			id string
			w  layout.Widget
		}{
			{"button", func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, c, Standard, "", "Save") }},
			{"checkbox on", func(gtx layout.Context) layout.Dimensions { return th.Checkbox(gtx, c, true, "Email me") }},
			{"check all, some on", func(gtx layout.Context) layout.Dimensions { return th.CheckAll(gtx, c, 1, 2, "All") }},
			{"checkbox off", func(gtx layout.Context) layout.Dimensions { return th.Checkbox(gtx, c, false, "Email me") }},
			{"radio on", func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, c, true, "My team") }},
			{"radio off", func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, c, false, "My team") }},
			{"switch on", func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, c, true) }},
			{"switch off", func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, c, false) }},
			{"slider", func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, &widget.Float{Value: .4}, 200) }},
			{"range slider", func(gtx layout.Context) layout.Dimensions {
				d, _ := th.RangeSlider(gtx, &RangeSlider{Values: []float64{20, 60}}, 200)
				return d
			}},
			{"number field", func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = 200
				d, _ := th.NumberField(gtx, &NumberField{Field: Field{Label: "Price", Before: "$"}, Value: 20})
				return d
			}},
			{"step slider", func(gtx layout.Context) layout.Dimensions {
				d, _ := th.StepSlider(gtx, &StepSlider{Value: 40}, 200)
				return d
			}},
			{"stepper", func(gtx layout.Context) layout.Dimensions { return th.Stepper(gtx, c, x, "3", "size") }},
			{"segmented", func(gtx layout.Context) layout.Dimensions { return th.Segmented(gtx, two, labels, nil, 0) }},
			{"chips", func(gtx layout.Context) layout.Dimensions { return th.Chips(gtx, two, labels, 0, nil) }},
			{"field", func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, filled) }},
			{"empty field", func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &Field{Hint: "https://"}) }},
			{"menu", func(gtx layout.Context) layout.Dimensions {
				d, _ := th.Menu(gtx, &Menu{Field: true}, "", "Medium", nil, false)
				return d
			}},
			{"icon menu", func(gtx layout.Context) layout.Dimensions {
				d, _ := th.IconMenu(gtx, new(Menu), "settings", true, nil)
				return d
			}},
			{"icon toggle", func(gtx layout.Context) layout.Dimensions {
				return th.SmallIconToggle(gtx, c, "pin", "Pin", false, true)
			}},
			{"toggle on", func(gtx layout.Context) layout.Dimensions { return th.Toggle(gtx, c, "", "Bold", true) }},
			{"toggle off", func(gtx layout.Context) layout.Dimensions { return th.Toggle(gtx, c, "", "Bold", false) }},
			{"date", func(gtx layout.Context) layout.Dimensions { d, _ := th.DatePicker(gtx, new(DatePicker)); return d }},
			{"time", func(gtx layout.Context) layout.Dimensions { d, _ := th.TimePicker(gtx, new(TimePicker)); return d }},
			{"color", func(gtx layout.Context) layout.Dimensions {
				return th.ColorButton(gtx, &ColorPicker{Value: rgb(0x336699)})
			}},
			{"nav item", func(gtx layout.Context) layout.Dimensions {
				return th.NavItem(gtx, c, "chat", "Sessions", "", false, false)
			}},
			{"card button", func(gtx layout.Context) layout.Dimensions {
				return th.CardButton(gtx, c, "x", true, th.Text(Body, th.Fg1, "Card").Layout)
			}},
			{"picture button", func(gtx layout.Context) layout.Dimensions {
				return th.PictureButton(gtx, c, "x", true, th.Text(Body, th.Fg1, "Picture").Layout)
			}},
			{"tabs", func(gtx layout.Context) layout.Dimensions {
				return th.TabRow(gtx, new(Tabs), []Tab{{Label: "a.go"}, {Label: "b.go"}}, 0)
			}},
			{"section", func(gtx layout.Context) layout.Dimensions { return th.Section(gtx, c, "Details", false) }},
			{"item", th.Item(Item{Icon: "calendar_ltr", Name: "Calendar", About: "Signed in"})},
			{"list item", func(gtx layout.Context) layout.Dimensions {
				return th.ListItem(gtx, Item{Icon: "branch_fork", Name: "main", Click: c}, false)
			}},
			{"status", th.Status(Success, "Connected")},
			{"group title", func(gtx layout.Context) layout.Dimensions { return th.Group(gtx, "Window") }},
		} {
			shot := func(off bool) []byte {
				r, ops := new(input.Router), new(op.Ops)
				gtx := layout.Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: size}}
				if off {
					gtx = gtx.Disabled()
				}
				tt.w(gtx)
				if err := w.Frame(ops); err != nil {
					t.Fatal(err)
				}
				img := image.NewRGBA(image.Rectangle{Max: size})
				if err := w.Screenshot(img); err != nil {
					t.Fatal(err)
				}
				return img.Pix
			}
			if bytes.Equal(shot(false), shot(true)) {
				t.Errorf("%s, dark %v: it looks the same disabled", tt.id, dark)
			}
		}
	}
}

// clickText presses the start of a text, which is as high as the room it had.
func (s *window) clickText(t *testing.T, text string) {
	t.Helper()
	for _, n := range s.r.AppendSemantics(nil) {
		if n.Desc.Label == text {
			s.press(f32.Pt(float32(n.Desc.Bounds.Min.X+4), float32(n.Desc.Bounds.Min.Y+4)))
			return
		}
	}
	t.Fatalf("nothing says %q", text)
}

// A menu item that is off cannot be picked: a click on it leaves the menu
// open, and the keys go past it, in a sub menu and the palette too.
func TestMenuItemOff(t *testing.T) {
	items := []MenuItem{{Label: "Undo", Off: true}, {Label: "Cut"}, {Label: "Paste", Off: true}, {Label: "Copy"},
		{Label: "Move to", Sub: []MenuItem{{Label: "Work", Off: true}, {Label: "Personal"}, {Label: "Archive", Off: true}}}}
	down, up, enter := key.NameDownArrow, key.NameUpArrow, key.NameReturn
	for _, tt := range []struct {
		id     string
		click  string
		keys   []key.Name
		picked int
		sub    int
		open   bool
	}{
		{id: "click on one that is off", click: "Paste", picked: -1, open: true},
		{id: "click on another", click: "Copy", picked: 3},
		{id: "down goes to the first that is on", keys: []key.Name{down, enter}, picked: 1},
		{id: "down goes past one", keys: []key.Name{down, down, enter}, picked: 3},
		{id: "up goes around", keys: []key.Name{down, up, up, enter}, picked: 3},
		{id: "a sub menu starts at the first that is on", keys: []key.Name{up, enter, enter}, picked: 4, sub: 1},
		{id: "a sub menu goes past one", keys: []key.Name{up, enter, down, down, up, enter}, picked: 4, sub: 1},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, m, picked := New(true, NewShaper(), Accent{}), &Menu{Title: "Edit"}, -1
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				d, i := th.Menu(gtx, m, "", "", items, false)
				if i >= 0 {
					picked = i
				}
				return d
			}}
			s.frame()
			s.click(t, "Edit")
			if tt.click != "" {
				s.clickText(t, tt.click)
			}
			for _, k := range tt.keys {
				s.keys(k)
			}
			if picked != tt.picked || m.Open != tt.open || m.SubPicked != tt.sub {
				t.Errorf("picked %d, sub %d, open %v; want %d, %d, %v", picked, m.SubPicked, m.Open, tt.picked, tt.sub, tt.open)
			}
		})
	}
	t.Run("palette", func(t *testing.T) {
		th, p, ran := New(true, NewShaper(), Accent{}), new(Palette), -1
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
			if i := th.Palette(gtx, p, items); i >= 0 {
				ran = i
			}
			return layout.Dimensions{}
		}}
		p.Show()
		s.frame()
		s.frame()
		s.clickText(t, "Undo")
		if ran != -1 || !p.Open {
			t.Fatalf("a click on one that is off ran %d, open %v", ran, p.Open)
		}
		s.keys(enter)
		if ran != 1 {
			t.Errorf("Enter ran %d, want the first that is on", ran)
		}
	})
}

// What is open closes when its button is disabled. Nothing else could close
// it, and it takes every click in the window.
func TestDisabledCloses(t *testing.T) {
	th, off := New(true, NewShaper(), Accent{}), false
	m, p := &Menu{Title: "Size"}, &DatePicker{Title: "Due"}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if off {
			gtx = gtx.Disabled()
		}
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				d, _ := th.Menu(gtx, m, "", "", []MenuItem{{Label: "Small"}}, false)
				return d
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { d, _ := th.DatePicker(gtx, p); return d }))
	}}
	for title, open := range map[string]*bool{"Size": &m.Open, "Due": &p.cal.menu.Open} {
		off = false
		s.frame()
		s.frame()
		s.click(t, title)
		if !*open {
			t.Fatal(title, "did not open")
		}
		off = true
		s.frame()
		if *open {
			t.Error(title, "is still open")
		}
	}
}

// The title of a button goes when the button is disabled under the pointer,
// which nothing tells it has left.
func TestDisabledTip(t *testing.T) {
	th, c, off := New(true, NewShaper(), Accent{}), new(widget.Clickable), false
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if off {
			gtx = gtx.Disabled()
		}
		return th.IconButton(gtx, c, Subtle, "copy", "Copy", false)
	}}
	title := func() bool {
		return slices.ContainsFunc(s.r.AppendSemantics(nil), func(n input.SemanticNode) bool {
			return n.Desc.Label == "Copy" && n.Desc.Class == semantic.Unknown // the button is a Button
		})
	}
	s.frame()
	s.click(t, "Copy")
	s.frame()
	if !title() {
		t.Fatal("no title under the pointer")
	}
	off = true
	s.frame()
	s.frame()
	if title() {
		t.Error("the title is still there")
	}
}

// A tab that is off cannot be picked or closed, and Tab goes past it.
func TestTabOff(t *testing.T) {
	th, ts, picked, closed := New(true, NewShaper(), Accent{}), new(Tabs), 0, -1
	tabs := []Tab{{Label: "a.go"}, {Label: "b.go", Close: true, Off: true}, {Label: "c.go", Close: true}}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if i := ts.Clicked(gtx, len(tabs)); i >= 0 {
			picked = i
		}
		if i := ts.Closed(gtx, len(tabs)); i >= 0 {
			closed = i
		}
		return th.TabRow(gtx, ts, tabs, picked)
	}}
	s.frame()
	s.frame()
	s.clickText(t, "b.go")
	if picked != 0 {
		t.Error("it was picked with a click")
	}
	x := ts.xs[3] - 12 // the X at the end of the second tab
	s.press(f32.Pt(float32(x), 14))
	if closed != -1 {
		t.Error("it was closed")
	}
	for range 6 {
		s.keys(key.NameTab)
		if s.r.Source().Focused(&ts.tabs[1]) || s.r.Source().Focused(&ts.closes[1]) {
			t.Fatal("Tab went to it")
		}
	}
	s.clickText(t, "c.go")
	if picked != 2 {
		t.Error("another tab was not picked")
	}
	s.press(f32.Pt(float32(ts.xs[5]-12), 14))
	if closed != 2 {
		t.Error("another tab was not closed")
	}
}

// A control in a disabled row is as dim as one on its own, not dim twice.
func TestDimOnce(t *testing.T) {
	size := image.Pt(300, 60)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip("nothing to draw with: ", err)
	}
	defer w.Release()
	th, c := New(true, NewShaper(), NewAccent(rgb(0x3a63d8), true)), new(widget.Clickable)
	shot := func(row bool) image.Image {
		r, ops := new(input.Router), new(op.Ops)
		gtx := layout.Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: size}}
		if row {
			gtx = gtx.Disabled()
		}
		th.Setting("Wi-Fi", "", func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx.Disabled(), c, true) })(gtx)
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := w.Frame(ops); err != nil {
			t.Fatal(err)
		}
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img.SubImage(image.Rect(200, 0, 300, 60)) // the switch
	}
	alone, inRow := shot(false), shot(true)
	for y := range 60 {
		for x := 200; x < 300; x++ {
			if alone.At(x, y) != inRow.At(x, y) {
				t.Fatalf("at %d, %d: %v in a disabled row, %v alone", x, y, inRow.At(x, y), alone.At(x, y))
			}
		}
	}
}

// A disabled control takes no click and no key, also when the app asks for its
// clicks in the gtx of the window, and what is behind it does not get them.
func TestDisabledTakesNothing(t *testing.T) {
	for _, off := range []bool{true, false} {
		th, c, row, clicks, behind := New(true, NewShaper(), Accent{}), new(widget.Clickable), new(widget.Clickable), 0, 0
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
			if c.Clicked(gtx) {
				clicks++
			}
			if row.Clicked(gtx) {
				behind++
			}
			row.SkipTab = true
			row.Layout(gtx, func(layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(200, 30)} })
			if off {
				gtx = gtx.Disabled()
			}
			return th.Checkbox(gtx, c, true, "Email me") // over the row
		}}
		s.frame()
		s.frame()
		s.press(f32.Pt(20, 12))
		s.frame()
		s.r.MoveFocus(key.FocusForward)
		s.frame()
		s.frame()
		s.pressed(key.NameSpace)
		want := 2
		if off {
			want = 0
		}
		if tab := s.r.Source().Focused(c); clicks != want || behind != 0 || tab == off {
			t.Errorf("disabled %v: %d clicks, %d behind it, and Tab goes to it %v; want %d, 0, %v", off, clicks, behind, tab, want, !off)
		}
	}
}
