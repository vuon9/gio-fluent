package rime

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// tipTest is a window with a bar of three buttons that show only an icon, 8
// apart, and a menu after them. Its clock is the test's.
type tipTest struct {
	*window
	bs   [3]widget.Clickable
	menu Menu
}

func newTipTest() *tipTest {
	tt := &tipTest{menu: Menu{Title: "More"}}
	th := New(true, NewShaper(), Accent{})
	tt.window = &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
		var kids []layout.FlexChild
		for i, name := range []string{"Bold", "Italic", "Link"} {
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.IconButton(gtx, &tt.bs[i], Standard, "add", name, false)
			}), layout.Rigid(layout.Spacer{Width: 8}.Layout))
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, _ := th.IconMenu(gtx, &tt.menu, "add", false, []MenuItem{{Label: "One"}})
			return d
		}))
		return layout.Flex{}.Layout(gtx, kids...)
	}}
	tt.frame()
	return tt
}

// shows is the titles that are drawn as text, not only told to screen readers.
func (tt *tipTest) shows() string {
	var out []string
	for _, n := range tt.r.AppendSemantics(nil) {
		if n.Desc.Class == 0 && strings.Contains("Bold Italic Link More", n.Desc.Label) && n.Desc.Label != "" {
			out = append(out, n.Desc.Label)
		}
	}
	return strings.Join(out, " ")
}

// at is the middle of a button.
func (tt *tipTest) at(i int) image.Point {
	size := int(ControlHeight)
	return image.Pt(size/2+i*(size+8), size/2)
}

func (tt *tipTest) to(at image.Point, wait time.Duration) {
	tt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(at.X), float32(at.Y))})
	tt.wait(0)
	tt.wait(wait)
}

func (tt *tipTest) wait(d time.Duration) {
	tt.now = tt.now.Add(d)
	tt.frame()
	tt.frame()
}

func (tt *tipTest) is(t *testing.T, what, want string) {
	t.Helper()
	if got := tt.shows(); got != want {
		t.Errorf("%s: %q shows, want %q", what, got, want)
	}
}

const tipRest = tipDelay + time.Millisecond

// The first title waits for the pointer to rest, and the next ones do not.
func TestTipPointer(t *testing.T) {
	tt := newTipTest()
	bold, italic, away := tt.at(0), tt.at(1), image.Pt(600, 400)
	tt.to(bold, tipDelay/2)
	tt.is(t, "at first", "")
	tt.wait(tipRest / 2)
	tt.is(t, "after a rest", "Bold")
	tt.to(italic, 0)
	tt.is(t, "on the next", "Italic")
	tt.to(away, tipWarm/2)
	tt.is(t, "away", "")
	tt.to(bold, 0)
	tt.is(t, "soon back", "Bold")
	tt.to(away, 2*tipWarm)
	tt.to(bold, 0)
	tt.is(t, "later back", "")
	tt.wait(tipRest)
	tt.is(t, "and after a rest", "Bold")
	tt.press(f32.Pt(16, 16))
	tt.wait(tipRest)
	tt.is(t, "after a click", "")
	tt.to(away, 0)
	tt.to(bold, tipRest)
	tt.is(t, "back after the click", "Bold")
}

// Tab shows the title of each, at once.
func TestTipKeys(t *testing.T) {
	tt := newTipTest()
	tt.is(t, "at first", "")
	for _, want := range []string{"Bold", "Italic", "Link", "More"} {
		tt.keys(key.NameTab)
		tt.is(t, "Tab", want)
	}
	tt.pressed(key.NameReturn)
	if !tt.menu.Open {
		t.Fatal("the menu did not open")
	}
	tt.is(t, "with its menu open", "")
	tt.keys(key.NameEscape)
	if !tt.r.Source().Focused(&tt.menu.button) {
		t.Fatal("the keys are not back at the menu's button")
	}
	tt.is(t, "after its menu closed", "")
	tt.r.MoveFocus(key.FocusBackward)
	tt.wait(0)
	tt.is(t, "back to the one before", "Link")
	tt.to(image.Pt(16, 16), tipRest)
	tt.is(t, "with the pointer on another", "Bold")
	tt.to(image.Pt(600, 400), 0)
	tt.is(t, "and gone again", "Link")
}

// The pointer can go onto a title, which then stays, and is not on what is under
// it. A little beside it the title goes.
func TestTipStays(t *testing.T) {
	tt := newTipTest()
	tt.to(image.Pt(16, 16), tipRest)
	box := tt.th.l.tipBox
	on := box.Min.Add(box.Max).Div(2)
	under := new(widget.Clickable) // as large as the window, under it
	w := tt.w
	tt.w = func(gtx layout.Context) layout.Dimensions {
		g := gtx
		g.Constraints = layout.Exact(image.Pt(800, 600))
		under.Layout(g, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Max} })
		return w(gtx)
	}
	for _, at := range []image.Point{{16, 34}, on, on.Add(image.Pt(3, 2))} { // over the gap to it
		tt.to(at, tipWarm*2)
		tt.is(t, "on the way to it and on it", "Bold")
		if tt.th.l.tipBox != box {
			t.Fatalf("it moved from %v to %v", box, tt.th.l.tipBox)
		}
	}
	if under.Hovered() {
		t.Error("the pointer is on what is under it too")
	}
	tt.to(image.Pt(box.Max.X+2, box.Max.Y+2), 0)
	tt.is(t, "beside it", "")
	if !under.Hovered() {
		t.Error("the pointer is not on what was under it")
	}
}

// Esc, and Enter on the control, send a title away until the pointer or the keys
// come again. For a dialog over the window, Esc closes that.
func TestTipGoes(t *testing.T) {
	tt := newTipTest()
	tt.to(image.Pt(16, 16), tipRest)
	tt.keys(key.NameEscape)
	tt.is(t, "Esc with the pointer on it", "")
	tt.to(image.Pt(600, 400), 0)
	tt.to(image.Pt(16, 16), tipRest)
	tt.is(t, "the pointer is back", "Bold")
	tt.to(image.Pt(600, 400), 0)

	for _, k := range []key.Name{key.NameEscape, key.NameReturn, key.NameSpace} {
		tt = newTipTest()
		tt.keys(key.NameTab)
		tt.is(t, "Tab", "Bold")
		tt.pressed(k)
		tt.is(t, string(k), "")
		tt.keys(key.NameTab)
		tt.is(t, "Tab after "+string(k), "Italic")
	}

	tt = newTipTest()
	in := new(widget.Clickable)
	d, w := &Dialog{Title: "Sure?", Action: "Yes", Focus: in}, tt.w
	tt.w = func(gtx layout.Context) layout.Dimensions {
		dims := w(gtx)
		gtx.Constraints = layout.Exact(image.Pt(800, 600))
		tt.th.Dialog(gtx, d, func(gtx layout.Context) layout.Dimensions {
			return tt.th.IconButton(gtx, in, Subtle, "add", "Italic", false)
		})
		return dims
	}
	d.Show()
	tt.wait(0)
	tt.is(t, "in a dialog", "Italic")
	tt.keys(key.NameEscape)
	if d.Open {
		t.Error("Esc did not close the dialog")
	}
}

// The titles go where Tips says, and to the other side where there is no room. In
// an upright Toolbar they are at the right.
func TestTipPlaces(t *testing.T) {
	size := int(ControlHeight)
	for _, tt := range []struct {
		id    string
		place TipPlace
		at    image.Point // of the control
		bar   bool
		ok    func(tip, control image.Rectangle) bool
	}{
		{"under", TipUnder, image.Pt(300, 300), false, func(tip, c image.Rectangle) bool { return tip.Min.Y > c.Max.Y && tip.Min.X == c.Min.X }},
		{"over", TipOver, image.Pt(300, 300), false, func(tip, c image.Rectangle) bool { return tip.Max.Y < c.Min.Y && tip.Min.X == c.Min.X }},
		{"right", TipRight, image.Pt(300, 300), false, func(tip, c image.Rectangle) bool { return tip.Min.X > c.Max.X && tip.Min.Y < c.Max.Y }},
		{"left", TipLeft, image.Pt(300, 300), false, func(tip, c image.Rectangle) bool { return tip.Max.X < c.Min.X && tip.Min.Y < c.Max.Y }},
		{"right, with no room", TipRight, image.Pt(760, 300), false, func(tip, c image.Rectangle) bool { return tip.Max.X < c.Min.X }},
		{"over, with no room", TipOver, image.Pt(300, 0), false, func(tip, c image.Rectangle) bool { return tip.Min.Y > c.Max.Y }},
		{"at the pointer", TipPointer, image.Pt(300, 300), false, func(tip, c image.Rectangle) bool { return tip.Min == image.Pt(310+int(tipFromX), 310+int(tipFromY)) }},
		{"in an upright Toolbar", TipUnder, image.Pt(300, 300), true, func(tip, c image.Rectangle) bool { return tip.Min.X > c.Max.X }},
	} {
		th, c, bar := New(true, NewShaper(), Accent{}), new(widget.Clickable), &Toolbar{Upright: true}
		s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
			defer op.Offset(tt.at).Push(gtx.Ops).Pop()
			button := func(gtx layout.Context) layout.Dimensions {
				return th.IconButton(gtx, c, Standard, "add", "Add a row", false)
			}
			return th.Tips(gtx, tt.place, func(gtx layout.Context) layout.Dimensions {
				if tt.bar {
					return th.Toolbar(gtx, bar, button)
				}
				return button(gtx)
			})
		}}
		s.frame()
		s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: layout.FPt(tt.at.Add(image.Pt(10, 10)))})
		s.frame()
		s.now = s.now.Add(tipRest)
		s.frame()
		s.frame()
		tip, control := th.l.tipBox.Inset(int(SpaceXS)), image.Rectangle{Max: image.Pt(size, size)}.Add(tt.at)
		if !th.l.tipSeen || !tt.ok(tip, control) {
			t.Errorf("%s: it is at %v, of a control at %v", tt.id, tip, control)
		}
	}
}

// One that follows the pointer moves with it.
func TestTipFollows(t *testing.T) {
	th, c := New(true, NewShaper(), Accent{}), new(widget.Clickable)
	s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
		return th.Tips(gtx, TipPointer, func(gtx layout.Context) layout.Dimensions {
			d := c.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(400, 300)} })
			th.TipFor(gtx, c, d, "A large picture", false)
			return d
		})
	}}
	s.frame()
	for i, at := range []image.Point{{50, 50}, {120, 90}, {300, 200}} {
		s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: layout.FPt(at)})
		s.frame()
		s.now = s.now.Add(tipRest)
		s.frame()
		if got := th.l.tipBox.Inset(int(SpaceXS)).Min; got != at.Add(image.Pt(int(tipFromX), int(tipFromY))) {
			t.Errorf("move %d to %v: it is at %v", i, at, got)
		}
	}
}

// In a FieldOf the label says what a select and a date picker are for, so no tip
// covers the next field.
func TestTipInField(t *testing.T) {
	for _, tc := range []struct {
		name    string
		labeled bool
		control func(th *Theme) layout.Widget
	}{
		{"a select", true, func(th *Theme) layout.Widget {
			m := &Menu{Title: "Kind", Field: true}
			return func(gtx layout.Context) layout.Dimensions {
				d, _ := th.Menu(gtx, m, "", "One", []MenuItem{{Label: "One"}}, false)
				return d
			}
		}},
		{"a date", true, func(th *Theme) layout.Widget {
			p := &DatePicker{Title: "Day"}
			return func(gtx layout.Context) layout.Dimensions {
				d, _ := th.DatePicker(gtx, p)
				return d
			}
		}},
		{"a date with no label over it", false, func(th *Theme) layout.Widget {
			p := &DatePicker{Title: "Day"}
			return func(gtx layout.Context) layout.Dimensions {
				d, _ := th.DatePicker(gtx, p)
				return d
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th, f := New(true, NewShaper(), Accent{}), &Field{Label: "What"}
			control := tc.control(th)
			s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
				if tc.labeled {
					return th.FieldOf(gtx, f, "", control)
				}
				return control(gtx)
			}}
			s.frame()
			at := f32.Pt(40, 12)
			if tc.labeled {
				at.Y = 40
			}
			s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at})
			s.frame()
			s.now = s.now.Add(tipRest)
			s.frame()
			s.frame()
			if th.l.tipSeen == tc.labeled {
				t.Errorf("a tip shows: %v", th.l.tipSeen)
			}
		})
	}
}

// What is at the right of a title bar is in the middle of its height, also what
// is as high as it is told to be, such as a text.
func TestTitleBarMiddle(t *testing.T) {
	th, at := New(true, NewShaper(), Accent{}), image.Rectangle{}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		return th.TitleBar(gtx, th.PaneTitle("Files"), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			defer clip.Rect{Max: image.Pt(40, 10)}.Push(gtx.Ops).Pop()
			semantic.LabelOp("Today").Add(gtx.Ops)
			return layout.Dimensions{Size: gtx.Constraints.Constrain(image.Pt(40, 10))}
		}))
	}}
	s.frame()
	for _, n := range s.r.AppendSemantics(nil) {
		if n.Desc.Label == "Today" {
			at = n.Desc.Bounds
		}
	}
	if want := (int(TitleBarHeight) - 10) / 2; at.Min.Y != want && at.Min.Y != want-1 { // each half is rounded
		t.Errorf("it is at %v, want %d from the top", at, want)
	}
}
