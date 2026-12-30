package rime

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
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
	x := float32(paneGap + SpaceXL + SmallHeight/2) // from the corner of the window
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
		{"over: the X", false, click(800-x, x), false, 0, true},
		{"beside: the X", true, click(800-x, x), false, 0, true},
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
	for _, thin := range []bool{false, true} { // the gap is that of the size, or 1
		size := map[bool]unit.Dp{false: 300 + paneGap, true: 301}[thin]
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

// With Stops it is at one of them, goes to the nearest when its edge is let go, and
// closes when it is dragged far below the smallest.
func TestDrawerStops(t *testing.T) {
	// The window is 800 by 600. An edge is 8 in from where the drawer ends, which has a
	// gap of 12 to the side.
	for _, tt := range []struct {
		id   string
		from Side
		stop int
		by   float32 // how far its edge is dragged into the window
		want int
		size unit.Dp
		open bool
	}{
		{"it opens at the first", FromBottom, 0, 0, 0, 180, true},
		{"or at another one", FromBottom, 1, 0, 1, 300, true},
		{"all of it leaves some of the window", FromBottom, 2, 0, 2, 440, true},
		{"a short drag comes back", FromBottom, 0, 40, 0, 180, true},
		{"a longer one goes on", FromBottom, 0, 70, 1, 300, true},
		{"past one", FromBottom, 0, 250, 2, 440, true},
		{"and down", FromBottom, 2, -180, 1, 300, true},
		{"a little below the first", FromBottom, 0, -60, 0, 180, true},
		{"far below it", FromBottom, 0, -120, 0, 180, false},
		{"far below it from a larger one", FromBottom, 1, -230, 0, 180, false},
		{"from the right", FromRight, 0, 150, 1, 400, true},
	} {
		dt := newDrawerTest(Drawer{Title: "Details", From: tt.from, Stops: []float32{.3, .5, 1}, Stop: tt.stop})
		if tt.by != 0 {
			end := float32(dt.d.Size) + 12 - 8
			from, to := f32.Pt(400, 600-end), f32.Pt(400, 600-end-tt.by)
			if tt.from == FromRight {
				from, to = f32.Pt(800-end, 300), f32.Pt(800-end-tt.by, 300)
			}
			dt.drag(from, to)
		}
		if dt.d.Stop != tt.want || dt.d.Size != tt.size || dt.d.Open != tt.open {
			t.Errorf("%s: at stop %d, %v large, open %v; want %d, %v, %v", tt.id, dt.d.Stop, dt.d.Size, dt.d.Open, tt.want, tt.size, tt.open)
		}
	}
	dt := newDrawerTest(Drawer{From: FromBottom, Stops: []float32{.3, .5}})
	dt.d.Stop = 1 // by the app
	dt.frame()
	if dt.d.Size <= 180 || dt.d.Size >= 300 {
		t.Errorf("the app sets another stop: it is %v large in the next frame, and not on its way", dt.d.Size)
	}
	dt.settle()
	if dt.d.Size != 300 {
		t.Errorf("and then %v", dt.d.Size)
	}
}

// The window gets smaller behind a drawer that lies over it, and comes back. So does
// a drawer under another one from the same side, whose edge stays in view.
func TestDrawerStack(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	one, two := &Drawer{Title: "One"}, &Drawer{Title: "Two"}
	var behind widget.Clickable
	clicks := 0
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if behind.Clicked(gtx) {
			clicks++
		}
		gtx.Constraints.Min = gtx.Constraints.Max
		th.Behind(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return th.Button(gtx, &behind, Standard, "", "Behind")
		})
		for _, d := range []*Drawer{one, two} {
			th.Drawer(gtx, d, func(gtx layout.Context) layout.Dimensions { return th.Text(Body, th.Fg1, "In "+d.Title).Layout(gtx) })
		}
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}}
	left := func(text string) int {
		for _, n := range s.r.AppendSemantics(nil) {
			if n.Desc.Label == text {
				return n.Desc.Bounds.Min.X
			}
		}
		return -1
	}
	settle := func() { // for as long as it asks for frames, as a window does
		for range 200 {
			s.frame()
			if _, more := s.r.WakeupTime(); !more {
				return
			}
		}
		t.Fatal("it does not settle")
	}
	settle()
	place, alone := left("Behind"), 0
	for _, tt := range []struct {
		id       string
		one, two bool
	}{{"one", true, false}, {"two on it", true, true}, {"one again", true, false}, {"none", false, false}} {
		one.Open, two.Open = tt.one, tt.two
		settle()
		if smaller := left("Behind") > place; smaller != tt.one {
			t.Errorf("%s: the window behind is smaller: %v", tt.id, smaller)
		}
		switch at := left("In One"); {
		case !tt.one:
		case alone == 0:
			alone = at
		case tt.two && (at >= left("In Two")-10 || at < left("In Two")-40):
			t.Errorf("%s: the lower one is at %d, and the upper one at %d", tt.id, at, left("In Two"))
		case !tt.two && at != alone:
			t.Errorf("%s: it is at %d, and was at %d before", tt.id, at, alone)
		}
	}
	s.clickText(t, "Behind")
	if clicks != 1 {
		t.Errorf("the button behind took %d clicks after all, want 1", clicks)
	}

	one.Open, two.Open, two.From = true, true, FromLeft
	settle()
	if at := left("In One"); at != alone {
		t.Errorf("one from the other side moves it from %d to %d", alone, at)
	}
	one.Open, two.Open = false, false
	settle()

	one.Beside, one.Open = true, true
	settle()
	if left("Behind") != place {
		t.Error("the window behind is smaller for one beside it")
	}
}

// A pane that is drawn smaller has no lines where its parts meet between pixels.
func TestSmallerPane(t *testing.T) {
	th, size := New(true, NewShaper(), Accent{}), image.Pt(200, 200)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip(err)
	}
	defer w.Release()
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}
	paint.Fill(ops, white)
	back := th.smaller(gtx, f32.Pt(100, 100), .953)
	th.Sheet(gtx, size, th.Pane)
	back()
	if err := w.Frame(ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := w.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	for i := 10; i < 190; i++ {
		for _, at := range []image.Point{{X: i, Y: 100}, {X: 100, Y: i}} {
			if got, want := img.RGBAAt(at.X, at.Y), img.RGBAAt(100, 100); got != want {
				t.Fatalf("at %v it is %v, and in the middle %v", at, got, want)
			}
		}
	}
}
