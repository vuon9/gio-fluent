package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
)

// barTest is a window with a button, a Toolbar and another button. In the bar
// are Bold and Italic, two views to choose from, a menu, one that is disabled, a
// slider when it is asked for, and a field.
type barTest struct {
	*window
	t                                Toolbar
	before, after, bold, italic, off widget.Clickable
	views                            [2]widget.Clickable
	menu                             Menu
	level                            StepSlider
	find                             Field
	slider                           bool
}

func newBarTest(t Toolbar) *barTest {
	bt := &barTest{t: t, menu: Menu{Title: "More"}, level: StepSlider{Max: 10, Step: 1, Value: 5}}
	th := New(true, NewShaper(), Accent{})
	button := func(c *widget.Clickable, name string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return th.IconButton(gtx, c, Subtle, "add", name, false) }
	}
	bt.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		ws := []layout.Widget{button(&bt.bold, "Bold"), button(&bt.italic, "Italic"), nil,
			func(gtx layout.Context) layout.Dimensions {
				return th.Segmented(gtx, []*widget.Clickable{&bt.views[0], &bt.views[1]}, []string{"List", "Grid"}, nil, 0)
			},
			func(gtx layout.Context) layout.Dimensions {
				d, _ := th.IconMenu(gtx, &bt.menu, "add", false, []MenuItem{{Label: "One"}, {Label: "Two"}})
				return d
			},
			func(gtx layout.Context) layout.Dimensions { return button(&bt.off, "Off")(gtx.Disabled()) },
		}
		if bt.slider {
			ws = append(ws, func(gtx layout.Context) layout.Dimensions {
				d, _ := th.StepSlider(gtx, &bt.level, 100)
				return d
			})
		}
		ws = append(ws, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = 100
			return th.Field(gtx, &bt.find)
		})
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(button(&bt.before, "Before")),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Toolbar(gtx, &bt.t, ws...) }),
			layout.Rigid(button(&bt.after, "After")))
	}}
	bt.frame()
	bt.frame()
	return bt
}

func (bt *barTest) name(tag event.Tag) string {
	for name, at := range map[string]event.Tag{"before": &bt.before, "bold": &bt.bold, "italic": &bt.italic, "list": &bt.views[0], "grid": &bt.views[1],
		"menu": &bt.menu.button, "off": &bt.off, "off, disabled": fixedStop{&bt.off}, "find": &bt.find.Editor, "after": &bt.after, "none": nil} {
		if at == tag {
			return name
		}
	}
	return "another"
}

// key sends a key as the window does, which moves on with Tab when nothing takes
// it.
func (bt *barTest) key(name key.Name, mods key.Modifiers) {
	e := key.Event{Name: name, Modifiers: mods, State: key.Press}
	bt.r.WakeupTime() // the window has asked after its frame
	if name != key.NameTab {
		bt.r.Queue(e)
	} else if bt.r.Queue(input.SystemEvent{Event: e}); !bt.took() {
		dir := key.FocusForward
		if mods == key.ModShift {
			dir = key.FocusBackward
		}
		bt.r.MoveFocus(dir)
	}
	bt.frame()
	bt.frame()
}

func (bt *barTest) took() bool {
	_, took := bt.r.WakeupTime()
	return took
}

func TestToolbarKeys(t *testing.T) {
	const (
		left, right, up, down = key.NameLeftArrow, key.NameRightArrow, key.NameUpArrow, key.NameDownArrow
		tab, home, end        = key.NameTab, key.NameHome, key.NameEnd
	)
	type shift key.Name
	for _, tt := range []struct {
		id      string
		upright bool
		do      []any
		want    string
	}{
		{"Tab goes in", false, []any{tab, tab}, "bold"},
		{"and out", false, []any{tab, tab, tab}, "after"},
		{"and back to the one it left", false, []any{tab, tab, right, right, tab, shift(tab)}, "list"},
		{"from the other side too", false, []any{tab, tab, right, shift(tab), tab}, "italic"},
		{"Shift and Tab goes out", false, []any{tab, tab, right, shift(tab)}, "before"},
		{"Right goes to each", false, []any{tab, tab, right, right, right, right}, "menu"},
		{"past one that is off, to the field", false, []any{tab, tab, right, right, right, right, right}, "find"},
		{"and around", false, []any{tab, tab, right, right, right, right, right, right}, "bold"},
		{"Left goes around", false, []any{tab, tab, left}, "find"},
		{"out of the field", false, []any{tab, tab, left, left}, "menu"},
		{"End", false, []any{tab, tab, end}, "find"},
		{"Home", false, []any{tab, tab, right, right, home}, "bold"},
		{"Down does nothing", false, []any{tab, tab, down}, "bold"},
		{"Tab leaves the field", false, []any{tab, tab, end, tab}, "after"},
		{"upright: Down", true, []any{tab, tab, down, down}, "list"},
		{"upright: Up", true, []any{tab, tab, down, up}, "bold"},
		{"upright: Right does nothing", true, []any{tab, tab, right}, "bold"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			bt := newBarTest(Toolbar{Title: "Format", Upright: tt.upright})
			for _, x := range tt.do {
				switch x := x.(type) {
				case key.Name:
					bt.key(x, 0)
				case shift:
					bt.key(key.Name(x), key.ModShift)
				}
			}
			if got := bt.name(bt.r.Source().Focus()); got != tt.want {
				t.Errorf("the keys are at %s, want %s", got, tt.want)
			}
		})
	}
}

// With NoLoop the arrow keys stop at the ends, and with OffToo they go to a button
// that is disabled, whose title shows.
func TestToolbarOptions(t *testing.T) {
	const left, right, tab, end = key.NameLeftArrow, key.NameRightArrow, key.NameTab, key.NameEnd
	for _, tt := range []struct {
		id             string
		noLoop, offToo bool
		keys           []key.Name
		want           string
	}{
		{"NoLoop: Left at the first", true, false, []key.Name{tab, tab, left}, "bold"},
		{"NoLoop: Right at the last", true, false, []key.Name{tab, tab, end, right}, "find"},
		{"NoLoop: between", true, false, []key.Name{tab, tab, right, right, left}, "italic"},
		{"OffToo: to the disabled one", false, true, []key.Name{tab, tab, right, right, right, right, right}, "off, disabled"},
		{"OffToo: and on", false, true, []key.Name{tab, tab, right, right, right, right, right, right}, "find"},
		{"OffToo: and back", false, true, []key.Name{tab, tab, end, left}, "off, disabled"},
		{"OffToo: Tab goes out from it", false, true, []key.Name{tab, tab, end, left, tab}, "after"},
	} {
		bt := newBarTest(Toolbar{OffToo: tt.offToo})
		bt.th.NoLoop = tt.noLoop
		bt.frame()
		bt.frame()
		for _, k := range tt.keys {
			bt.key(k, 0)
		}
		if got := bt.name(bt.r.Source().Focus()); got != tt.want {
			t.Errorf("%s: the keys are at %s, want %s", tt.id, got, tt.want)
		}
		if got := bt.th.l.tipOn && bt.th.l.tip == "Off"; got != (tt.want == "off, disabled") {
			t.Errorf("%s: the title of the disabled one shows: %v", tt.id, got)
		} else if got && bt.th.l.tipOrg.X < 100 {
			t.Errorf("%s: its title is of a place at %v", tt.id, bt.th.l.tipOrg)
		}
	}
}

// Controls keep the keys they need.
func TestToolbarControls(t *testing.T) {
	is := func(bt *barTest, what, want string) {
		t.Helper()
		if got := bt.name(bt.r.Source().Focus()); got != want {
			t.Errorf("%s: the keys are at %s, want %s", what, got, want)
		}
	}
	bt := newBarTest(Toolbar{})
	bt.find.Editor.SetText("ab")
	bt.focus(&bt.find.Editor)
	bt.find.Editor.SetCaret(1, 1)
	bt.key(key.NameLeftArrow, 0)
	is(bt, "Left in the text", "find")
	bt.key(key.NameLeftArrow, 0)
	is(bt, "Left at its start", "menu")

	bt.pressed(key.NameReturn)
	if !bt.menu.Open {
		t.Fatal("Enter did not open the menu")
	}
	bt.key(key.NameDownArrow, 0)
	bt.key(key.NameEscape, 0)
	is(bt, "after the menu", "menu")
	bt.key(key.NameRightArrow, 0)
	is(bt, "Right after the menu", "find")

	bt = newBarTest(Toolbar{})
	bt.slider = true
	bt.focus(&bt.menu.button)
	bt.key(key.NameRightArrow, 0)
	bt.key(key.NameRightArrow, 0)
	bt.key(key.NameRightArrow, 0)
	if bt.level.Value != 7 {
		t.Errorf("the slider is at %v, want 7", bt.level.Value)
	}
	bt.key(key.NameTab, 0)
	is(bt, "Tab from the slider", "after")
}

// The app gives the keys to any control, whatever had them last.
func TestToolbarFocus(t *testing.T) {
	bt := newBarTest(Toolbar{})
	bt.focus(&bt.italic)
	bt.focus(&bt.after)
	bt.focus(&bt.find.Editor)
	if got := bt.name(bt.r.Source().Focus()); got != "find" {
		t.Errorf("the app gave the keys to the field, and they are at %s", got)
	}
}

func (bt *barTest) focus(tag event.Tag) {
	bt.r.Source().Execute(key.FocusCmd{Tag: tag})
	bt.frame()
	bt.frame()
}

// Upright, a button has its text under its icon. They are all as wide as the
// widest, from the first frame on, and follow it when its text changes.
func TestToolbarUprightText(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	// sizes is those of a bar of buttons with names, a toggle and a menu.
	sizes := func(bar *Toolbar, menu *Menu, cs []widget.Clickable, names ...string) (all []image.Point) {
		add := func(w layout.Widget) layout.Widget {
			i := len(all)
			all = append(all, image.Point{})
			return func(gtx layout.Context) layout.Dimensions {
				d := w(gtx)
				all[i] = d.Size
				return d
			}
		}
		var ws []layout.Widget
		for i, name := range names {
			ws = append(ws, add(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &cs[i], Subtle, "add", name) }))
		}
		if menu != nil {
			ws = append(ws, nil, add(func(gtx layout.Context) layout.Dimensions { return th.Toggle(gtx, &cs[len(names)], "pin", "Pin", true) }),
				add(func(gtx layout.Context) layout.Dimensions {
					d, _ := th.Menu(gtx, menu, "filter", "Sort", []MenuItem{{Label: "Name"}}, false)
					return d
				}))
		}
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions { return th.Toolbar(gtx, bar, ws...) }}
		s.frame()
		return all
	}
	bar, menu, cs := &Toolbar{Upright: true}, &Menu{Title: "More"}, make([]widget.Clickable, 3)
	for _, longest := range []string{"Write a note", "Hi", "Write a much longer note"} {
		want := sizes(&Toolbar{Upright: true}, nil, make([]widget.Clickable, 1), longest)[0]
		if want.Y < 40 {
			t.Errorf("a button with %q is %v, which is too low for a text under an icon", longest, want)
		}
		for _, got := range sizes(bar, menu, cs, "Open", longest) {
			if got != want {
				t.Errorf("with %q one is %v, want %v", longest, got, want)
			}
		}
	}
	if across := sizes(&Toolbar{}, nil, cs, "Open")[0]; across.Y != int(ControlHeight) {
		t.Errorf("across, a button is %v, want %v high", across, ControlHeight)
	}
}

// What opens from a bar is not in it: its buttons are as wide as they are, and
// its arrow keys are its own.
func TestToolbarPopover(t *testing.T) {
	th, bar, pop := New(true, NewShaper(), Accent{}), &Toolbar{Upright: true}, &Popover{}
	var ok widget.Clickable
	var radios [2]widget.Clickable
	wide := map[string]int{}
	button := func(c *widget.Clickable, name string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			d := th.Button(gtx, c, Subtle, "", name)
			wide[name] = d.Size.X
			return d
		}
	}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		return th.Toolbar(gtx, bar, func(gtx layout.Context) layout.Dimensions {
			return th.Popover(gtx, pop, button(&pop.Button, "A button with a long name"), func(gtx layout.Context) layout.Dimensions {
				th.Arrows(gtx, []*widget.Clickable{&radios[0], &radios[1]}, 0, false)
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(button(&ok, "OK")),
					layout.Rigid(button(&radios[0], "One")), layout.Rigid(button(&radios[1], "Two")))
			})
		})
	}}
	s.frame()
	pop.Open = true
	s.frame()
	s.frame()
	if wide["OK"] == 0 || wide["OK"] >= wide["A button with a long name"] {
		t.Errorf("the buttons are %v wide", wide)
	}
	if radios[0].SkipTab || !radios[1].SkipTab {
		t.Error("the arrow keys in the popover are not its own")
	}
}

// A Toolbar with Icons shows all of its texts, or with too little room for them only
// the icons of what has one. The names, the clicks and the keys stay.
func TestToolbarIcons(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	bar, menu := Toolbar{Icons: true}, Menu{}
	var add, bold, plain widget.Clickable
	label, wide, clicks := "New file", 800, 0
	var got []image.Point
	var d layout.Dimensions
	part := func(w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			d := w(gtx)
			got = append(got, d.Size)
			return d
		}
	}
	s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
		if add.Clicked(gtx) {
			clicks++
		}
		gtx.Constraints.Max.X = wide
		d = th.Toolbar(gtx, &bar,
			func(gtx layout.Context) layout.Dimensions {
				got = nil // of the last time it is laid out
				return part(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &add, Subtle, "add", label) })(gtx)
			},
			part(func(gtx layout.Context) layout.Dimensions { return th.Toggle(gtx, &bold, "pin", "Pinned", true) }), nil,
			part(func(gtx layout.Context) layout.Dimensions {
				d, _ := th.Menu(gtx, &menu, "filter", "Filter", []MenuItem{{Label: "All"}}, false)
				return d
			}),
			part(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &plain, Subtle, "", "Done") }))
		return d
	}}
	at := func(w int) []image.Point {
		wide = w
		s.frame()
		return got
	}
	full := at(800)
	all := d.Size.X // what it needs with its texts
	is := func(what string, small bool) {
		t.Helper()
		for i, size := range got {
			icon := size.X < full[i].X
			if want := small && i < 3; icon != want {
				t.Errorf("%s: part %d is %v, and with its text %v", what, i, size, full[i])
			}
		}
		names := map[string]bool{}
		for _, n := range s.r.AppendSemantics(nil) {
			names[n.Desc.Label] = true
		}
		for _, name := range []string{label, "Pinned", "Filter", "Done"} {
			if !names[name] {
				t.Errorf("%s: nothing is called %q", what, name)
			}
		}
	}
	is("a lot of room", false)
	at(all)
	is("just enough room", false)
	at(all - 1)
	is("too little by one", true)
	if got[0] != image.Pt(int(ControlHeight), int(ControlHeight)) {
		t.Errorf("a button with only its icon is %v", got[0])
	}
	for range 5 { // it stays so
		s.frame()
		is("some frames later", true)
	}
	s.click(t, label)
	if clicks != 1 {
		t.Errorf("%d clicks on the icon, want 1", clicks)
	}
	s.r.Source().Execute(key.FocusCmd{Tag: &add})
	s.frame()
	at(all)
	is("enough again", false)
	if !s.r.Source().Focused(&add) {
		t.Error("the button lost the keys")
	}
	at(all - 1)
	label = "New" // with the same room
	s.frame()
	full[0] = image.Pt(1e6, 0) // it is narrower than it was
	for i, size := range got[1:] {
		if size != full[i+1] {
			t.Errorf("a shorter text: part %d is %v, want %v", i+1, size, full[i+1])
		}
	}
	bar.Icons, label = false, "New file"
	at(all - 40)
	if got[0] != at(800)[0] {
		t.Errorf("without Icons the first button is %v", got[0])
	}
}
