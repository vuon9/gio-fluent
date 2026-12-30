package rime

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
)

// drawerTest is a window of 800 by 600 with a button and a Drawer over it, which
// has a field in it.
type drawerTest struct {
	*window
	d      Drawer
	behind widget.Clickable
	inside Field
	clicks int
	card   image.Point
	dialog Dialog
}

func newDrawerTest(d Drawer) *drawerTest {
	dt := &drawerTest{d: d}
	th := New(true, NewShaper(), Accent{})
	dt.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if dt.behind.Clicked(gtx) {
			dt.clicks++
		}
		all := gtx
		all.Constraints.Min = image.Point{}
		th.Button(all, &dt.behind, Standard, "", "Behind")
		gtx.Constraints.Min = gtx.Constraints.Max
		th.Drawer(gtx, &dt.d, func(gtx layout.Context) layout.Dimensions {
			dt.card = gtx.Constraints.Max
			return th.Field(gtx, &dt.inside)
		})
		th.Dialog(gtx, &dt.dialog, nil)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}}
	dt.frame()
	dt.r.Source().Execute(key.FocusCmd{Tag: &dt.behind})
	dt.frame()
	dt.open(true)
	return dt
}

// open sets it open or closed and waits until it is there or gone.
func (dt *drawerTest) open(on bool) {
	dt.d.Open = on
	dt.settle()
}

func (dt *drawerTest) settle() {
	for range 30 {
		dt.frame()
	}
}

func (dt *drawerTest) drag(from, to f32.Point) {
	for _, e := range []struct {
		k  pointer.Kind
		b  pointer.Buttons
		at f32.Point
	}{{pointer.Move, 0, from}, {pointer.Press, pointer.ButtonPrimary, from}, {pointer.Move, pointer.ButtonPrimary, to}, {pointer.Release, 0, to}} {
		dt.r.Queue(pointer.Event{Kind: e.k, Source: pointer.Mouse, Buttons: e.b, Position: e.at})
		dt.frame()
	}
	dt.settle()
}

// What closes it, over the window and beside it, and what the window hears.
func TestDrawerCloses(t *testing.T) {
	click := func(x, y float32) func(*drawerTest) {
		return func(dt *drawerTest) { dt.press(f32.Pt(x, y)) }
	}
	esc := func(dt *drawerTest) { dt.keys(key.NameEscape) }
	for _, tt := range []struct {
		id     string
		beside bool
		do     func(*drawerTest)
		open   bool
		clicks int
		back   bool // the keys are at the button behind
	}{
		{"over: a click on the button behind", false, click(20, 15), false, 0, true},
		{"beside: a click on the button behind", true, click(20, 15), true, 1, true},
		{"over: Esc", false, esc, false, 0, true},
		{"beside: Esc in the window", true, esc, true, 0, true},
		{"beside: Esc in the drawer", true, func(dt *drawerTest) {
			dt.r.Source().Execute(key.FocusCmd{Tag: &dt.inside.Editor})
			dt.frame()
			dt.keys(key.NameEscape)
		}, false, 0, true},
		{"over: a click in it", false, click(600, 500), true, 0, false},
		{"beside: a click in it", true, click(600, 500), true, 0, true},
		{"over: the X", false, func(dt *drawerTest) { dt.press(f32.Pt(752, 48)) }, false, 0, true},
		{"beside: the X", true, func(dt *drawerTest) { dt.press(f32.Pt(752, 48)) }, false, 0, true},
		{"over: Esc for a dialog over it", false, func(dt *drawerTest) {
			dt.dialog = Dialog{Title: "Sure?", Action: "Yes"}
			dt.dialog.Show()
			dt.settle()
			dt.keys(key.NameEscape)
		}, true, 0, false},
	} {
		t.Run(tt.id, func(t *testing.T) {
			dt := newDrawerTest(Drawer{Title: "Details", Beside: tt.beside})
			tt.do(dt)
			dt.settle()
			if back := dt.r.Source().Focused(&dt.behind); dt.d.Open != tt.open || dt.clicks != tt.clicks || back != tt.back {
				t.Errorf("open %v, %d clicks behind, keys behind %v; want %v, %d, %v", dt.d.Open, dt.clicks, back, tt.open, tt.clicks, tt.back)
			}
		})
	}
}

// The edge in the window drags from each side, and far out it closes.
func TestDrawerDrags(t *testing.T) {
	const start = 300
	// The place of the edge in the window, and what is away from the side.
	edges := map[Side]struct {
		at, in f32.Point
		most   unit.Dp
	}{
		FromRight:  {f32.Pt(800-12-start+8, 300), f32.Pt(-1, 0), 640},
		FromLeft:   {f32.Pt(12+start-8, 300), f32.Pt(1, 0), 640},
		FromBottom: {f32.Pt(400, 600-12-start+8), f32.Pt(0, -1), 440},
		FromTop:    {f32.Pt(400, 12+start-8), f32.Pt(0, 1), 440},
	}
	for side, e := range edges {
		for _, tt := range []struct {
			by   float32
			want unit.Dp
			open bool
		}{{0, start, true}, {60, 360, true}, {-50, 250, true}, {-140, 220, true}, {2000, e.most, true}, {-280, start, false}} {
			dt := newDrawerTest(Drawer{Title: "Details", From: side, Size: start})
			dt.drag(e.at, e.at.Add(e.in.Mul(tt.by)))
			if dt.d.Size != tt.want || dt.d.Open != tt.open {
				t.Errorf("side %d dragged by %v: %v large and open %v, want %v and %v", side, tt.by, dt.d.Size, dt.d.Open, tt.want, tt.open)
			}
			dt.d.Size = start
			dt.open(true)
			if dt.d.out != 0 || dt.d.in.V != 1 {
				t.Errorf("side %d dragged by %v: opened again, it is %v in and %d out", side, tt.by, dt.d.in.V, dt.d.out)
			}
		}
	}
}

// The room it takes is that of the panel and the gap at the window's side, and
// none once it is closed.
func TestDrawerRoom(t *testing.T) {
	for _, thin := range []bool{false, true} { // the gap is 12, or 1
		size := map[bool]unit.Dp{false: 312, true: 301}[thin]
		for side, want := range map[Side]layout.Inset{FromRight: {Right: size}, FromLeft: {Left: size}, FromBottom: {Bottom: size}, FromTop: {Top: size}} {
			dt := newDrawerTest(Drawer{From: side, Size: 300, Beside: true})
			dt.th.Thin = thin
			dt.settle()
			if got := dt.d.Room(); got != want {
				t.Errorf("side %d, thin %v: %v, want %v", side, thin, got, want)
			}
			dt.open(false)
			if got := dt.d.Room(); got != (layout.Inset{}) {
				t.Errorf("side %d, thin %v, closed: %v, want none", side, thin, got)
			}
		}
	}
}

// Tab stays in one over the window, and goes to the window from one beside it.
func TestDrawerTab(t *testing.T) {
	for _, beside := range []bool{false, true} {
		dt := newDrawerTest(Drawer{Title: "Details", Beside: beside})
		seen := map[string]bool{}
		for range 8 {
			dt.r.MoveFocus(key.FocusForward)
			dt.frame()
			dt.frame()
			src := dt.r.Source()
			seen["behind"] = seen["behind"] || src.Focused(&dt.behind)
			seen["field"] = seen["field"] || src.Focused(&dt.inside.Editor)
			seen["X"] = seen["X"] || src.Focused(&dt.d.x)
		}
		if !seen["field"] || !seen["X"] || seen["behind"] != beside {
			t.Errorf("beside %v: Tab got to %v", beside, seen)
		}
	}
}

// With Stay a click beside it does not close it, and Esc does.
func TestDrawerStays(t *testing.T) {
	dt := newDrawerTest(Drawer{Title: "Details", Stay: true})
	dt.press(f32.Pt(20, 15))
	dt.settle()
	if !dt.d.Open || dt.clicks != 0 {
		t.Errorf("after a click beside it, it is open %v, with %d clicks behind it", dt.d.Open, dt.clicks)
	}
	dt.keys(key.NameEscape)
	if dt.d.Open {
		t.Error("Esc did not close it")
	}
}
