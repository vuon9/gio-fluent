package rime

import (
	"cmp"
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

func TestToastBellPointer(t *testing.T) {
	th := New(false, NewShaper(), Accent{})
	var ts Toasts
	ts.Add(Toast{Text: "A notification"})

	size := layout.Context{Ops: new(op.Ops), Constraints: layout.Constraints{Max: image.Pt(300, 32)},
		Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
	d := th.ToastBell(size, &ts)

	var r input.Router
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Constraints: layout.Constraints{Max: image.Pt(300, 32)},
		Source: r.Source(), Now: time.Now(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
	th.ToastBell(gtx, &ts)
	r.Frame(ops)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(d.Size.X)/2, float32(d.Size.Y)/2)})
	r.Frame(ops)
	if got := r.Cursor(); got != pointer.CursorDefault {
		t.Fatalf("toast bell cursor = %v, want the arrow, as on macOS", got)
	}
}

// toastTest is a window with a button and a stack of toasts.
type toastTest struct {
	*window
	ts     Toasts
	button widget.Clickable
}

func newToastTest() *toastTest {
	tt := new(toastTest)
	th := New(true, NewShaper(), Accent{})
	tt.window = &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
		th.IconButton(gtx, &tt.button, Standard, "add", "New", false)
		gtx.Constraints.Min = gtx.Constraints.Max
		return layout.NE.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.ToastStack(gtx, &tt.ts) })
	}}
	tt.frame()
	return tt
}

func (tt *toastTest) wait(d time.Duration) {
	for range 4 {
		tt.now = tt.now.Add(d / 4)
		tt.frame()
	}
}

func (tt *toastTest) says() string {
	var out []string
	for _, t := range tt.ts.List {
		out = append(out, t.Text)
	}
	return strings.Join(out, ", ")
}

func (tt *toastTest) is(t *testing.T, what, want string) {
	t.Helper()
	if got := tt.says(); got != want {
		t.Errorf("%s: %q, want %q", what, got, want)
	}
}

// One toast follows a task from start to end.
func TestToastChange(t *testing.T) {
	tt := newToastTest()
	id := tt.ts.Add(Toast{Busy: true, Text: "Uploading"})
	tt.ts.Add(Toast{Text: "Another"})
	tt.wait(time.Minute)
	tt.is(t, "while it is busy", "Uploading, Another")
	var again func()
	again = func() { tt.ts.Change(id, Toast{Busy: true, Text: "Uploading again"}) }
	tt.ts.Change(id, Toast{Tone: Error, Text: "Failed", Action: "Try again", Do: again})
	tt.wait(time.Second)
	tt.is(t, "it failed", "Failed, Another")
	tt.clickText(t, "Try again")
	tt.is(t, "Try again", "Uploading again, Another")
	tt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(100, 500)}) // off the stack, or its time stands still
	tt.ts.Change(id, Toast{Tone: Success, Text: "Uploaded", For: 4 * time.Second})
	tt.wait(3 * time.Second)
	tt.is(t, "it is done", "Uploaded, Another")
	tt.wait(2 * time.Second)
	tt.is(t, "its time is over", "Another")
	if got := tt.ts.Change(id, Toast{Text: "Late news"}); got == id {
		t.Error("one that was closed has its ID again")
	}
	tt.is(t, "after it was closed", "Another, Late news")
}

// A short text has its button beside it, and a long one or two of them over it.
func TestToastLine(t *testing.T) {
	for _, tc := range []struct {
		name   string
		toast  Toast
		beside bool
		short  bool // it takes no more room than it needs
	}{
		{"a text", Toast{Text: "Deleted 2 files"}, true, true},
		{"a title", Toast{Title: "Deleted 2 files"}, true, true},
		{"both", Toast{Title: "Deleted", Text: "2 files"}, false, true},
		{"a text that needs the room", Toast{Text: "Deleted 2 files from the shared folder of the team"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := newToastTest()
			tc.toast.Action, tc.toast.Do = "Undo", func() {}
			tt.ts.Add(tc.toast)
			tt.wait(time.Second)
			text, undo := tt.where(cmp.Or(tc.toast.Text, tc.toast.Title)), tt.where("Undo")
			if beside := undo.Y-text.Y < 6; beside != tc.beside {
				t.Errorf("the text is at %v and the button at %v", text, undo)
			}
			if short := text.X > 800-300; short != tc.short {
				t.Errorf("the text is at %v, in a window 800 wide", text)
			}
		})
	}
}

// The time stands still while the pointer or the keys are on the stack.
func TestToastWaits(t *testing.T) {
	for _, by := range []string{"the pointer", "the keys"} {
		tt := newToastTest()
		tt.ts.Add(Toast{Text: "Saved", For: 4 * time.Second})
		tt.wait(time.Second)
		if by == "the pointer" {
			tt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: tt.where("Saved")})
			tt.frame()
		} else {
			tt.keys(key.NameF6)
		}
		tt.wait(time.Minute)
		tt.is(t, by+" on it", "Saved")
		if by == "the pointer" {
			tt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(100, 500)})
			tt.frame()
		} else {
			tt.keys(key.NameF6)
		}
		tt.wait(2 * time.Second)
		tt.is(t, by+" gone", "Saved")
		tt.wait(2 * time.Second)
		tt.is(t, by+" gone for its time", "")
	}
}

// F6 goes to the newest toast and back.
func TestToastKeys(t *testing.T) {
	tt := newToastTest()
	is := func(what string, want event.Tag) {
		t.Helper()
		if got := tt.r.Source().Focus(); got != want {
			t.Errorf("%s: the keys are at %v, want %v", what, got, want)
		}
	}
	tt.r.Source().Execute(key.FocusCmd{Tag: &tt.button})
	tt.frame()
	tt.keys(key.NameF6)
	is("F6 with no toast", &tt.button)
	first := tt.ts.Add(Toast{Text: "One"})
	did := false
	second := tt.ts.Add(Toast{Text: "Two", Action: "Undo", Do: func() { did = true }})
	tt.frame()
	x, undo := tt.ts.btn(fmt.Sprint("x", first)), tt.ts.btn(fmt.Sprint("a", second))
	tt.keys(key.NameF6)
	is("F6", undo)
	tt.keys(key.NameF6)
	is("F6 again", &tt.button)
	tt.ts.Off = true
	tt.keys(key.NameF6)
	if tt.ts.Off {
		t.Error("F6 did not show the stack")
	}
	tt.pressed(key.NameReturn)
	if !did {
		t.Error("Enter did not do it")
	}
	is("the next one after its action", x)
	tt.pressed(key.NameReturn)
	is("after the last one", &tt.button)
	tt.ts.Add(Toast{Text: "Three"})
	tt.frame()
	tt.keys(key.NameF6)
	tt.ts.List = nil
	tt.frame()
	is("after the app took it away", &tt.button)
}

// However a toast goes, nothing of it is kept, and the buttons of the others and
// of the stack are the same ones as before.
func TestToastForgets(t *testing.T) {
	for _, tt := range []struct {
		id   string
		gone func(*toastTest)
		want string
	}{
		{"its time is over", func(s *toastTest) { s.wait(time.Minute) }, "Stays"},
		{"its X", func(s *toastTest) {
			s.press(f32.Pt(100, 500)) // off the last X, which has a tip that says the same
			s.click(t, "Dismiss")
		}, "Stays"},
		{"Clear all", func(s *toastTest) {
			s.ts.Add(Toast{Text: "Goes too"})
			s.frame()
			s.click(t, "Clear all")
		}, ""},
		{"the app takes it away", func(s *toastTest) { s.ts.List = s.ts.List[:1] }, "Stays"},
		{"the same text again", func(s *toastTest) {
			s.ts.Add(Toast{Text: "Goes"})
			s.frame()
			s.ts.List = s.ts.List[:1]
		}, "Stays"},
	} {
		s := newToastTest()
		s.ts.Corner = ToastBottomRight // the newest is the last one that click finds
		draw := s.w
		s.w = func(gtx layout.Context) layout.Dimensions {
			s.th.ToastBell(gtx, &s.ts)
			return draw(gtx)
		}
		stays := s.ts.Add(Toast{Text: "Stays"})
		names := []string{"bell", "hide", "clear"}
		if tt.want != "" {
			names = append(names, fmt.Sprint("x", stays), fmt.Sprint("a", stays))
		}
		s.frame()
		var before []*widget.Clickable
		for _, name := range names {
			before = append(before, s.ts.btn(name))
		}
		for range 3 {
			s.ts.Add(Toast{Text: "Goes", For: 4 * time.Second})
			s.wait(time.Second)
			tt.gone(s)
			s.wait(time.Second)
			s.is(t, tt.id, tt.want)
		}
		for i, name := range names {
			if s.ts.btn(name) != before[i] {
				t.Errorf("%s: %q is another button than before", tt.id, name)
			}
		}
		if len(s.ts.btns) != len(names) || len(s.ts.drags) != len(s.ts.List) {
			t.Errorf("%s: %d buttons and %d drags are kept, want %d and %d", tt.id, len(s.ts.btns), len(s.ts.drags), len(names), len(s.ts.List))
		}
	}
}

// A note is over its control for a moment, and stays in the window.
func TestNote(t *testing.T) {
	for id, x := range map[string]int{"in the middle": 400, "at the edge": 760} {
		half := int(ControlHeight) / 2 // of the control
		th, n, c := New(true, NewShaper(), Accent{}), new(Note), new(widget.Clickable)
		s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
			return offsetBy(gtx, image.Pt(x, 300), func(gtx layout.Context) layout.Dimensions {
				if c.Clicked(gtx) {
					n.Say("Copied to the clipboard")
				}
				d := th.IconButton(gtx, c, Standard, "copy", "Copy", false)
				th.NoteFor(gtx, n, c, d)
				return d
			})
		}}
		at := func() (r image.Rectangle) {
			s.frame()
			for _, k := range s.r.AppendSemantics(nil) {
				if k.Desc.Label == "Copied to the clipboard" && r.Empty() {
					r = k.Desc.Bounds
				}
			}
			return r
		}
		s.frame()
		if got := at(); !got.Empty() {
			t.Errorf("%s: it is there before a click, at %v", id, got)
		}
		s.press(f32.Pt(float32(x+half), float32(300+half)))
		s.now = s.now.Add(time.Second)
		if got := at(); got.Empty() || got.Max.Y > 300 || !got.In(image.Rect(0, 0, 800-edge, 600)) || got.Min.X > x+half || got.Max.X < x+half {
			t.Errorf("%s: it is at %v, for a control at %d, 300", id, got, x)
		}
		if mid := (at().Min.X + at().Max.X) / 2; id == "in the middle" && (mid < x+half-1 || mid > x+half+1) {
			t.Errorf("its middle is at %d, want it over the control's, at %d", mid, x+half)
		}
		s.now = s.now.Add(time.Second)
		if got := at(); !got.Empty() {
			t.Errorf("%s: it is still there after its time, at %v", id, got)
		}
	}
}

// where is the middle of the text on the stack.
func (tt *toastTest) where(text string) f32.Point {
	for _, n := range tt.r.AppendSemantics(nil) {
		if n.Desc.Label == text {
			return layout.FPt(n.Desc.Bounds.Min.Add(image.Pt(5, 5)))
		}
	}
	return f32.Point{}
}

// In each corner the stack is at the edges, with the newest one nearest to that
// corner, and no more than Most of them.
func TestToastCorners(t *testing.T) {
	for _, tt := range []struct {
		corner       ToastCorner
		left, bottom bool
	}{{ToastTopRight, false, false}, {ToastTopLeft, true, false}, {ToastBottomRight, false, true}, {ToastBottomLeft, true, true}} {
		s := newToastTest()
		s.ts.Corner, s.ts.Most = tt.corner, 2
		for _, text := range []string{"One", "Two", "Three"} {
			s.ts.Add(Toast{Text: text})
		}
		s.wait(time.Second)
		new, old, head := s.where("Three"), s.where("Two"), s.where("3 notifications, 1 older hidden")
		if s.where("One") != (f32.Point{}) || new == old || head == (f32.Point{}) {
			t.Fatalf("corner %d: the oldest is at %v, and the others at %v and %v under %v", tt.corner, s.where("One"), new, old, head)
		}
		// The window is 800 by 600, and a toast 380 wide.
		if left := new.X < 100; left != tt.left || new.X < 10 || !left && new.X < 800-380-int2f(toastsSide()) {
			t.Errorf("corner %d: across it is at %v", tt.corner, new.X)
		}
		if bottom := new.Y > old.Y && head.Y > new.Y; bottom != tt.bottom || bottom && (head.Y < 540 || head.Y > 590) || !bottom && head.Y > 100 {
			t.Errorf("corner %d: from the top down they are at %v, %v and %v", tt.corner, head.Y, new.Y, old.Y)
		}
	}
}

func int2f(d unit.Dp) float32 { return float32(int(d)) }

// A toast that is dragged far enough to its side goes, and else it comes back.
func TestToastDrag(t *testing.T) {
	for _, tt := range []struct {
		id     string
		corner ToastCorner
		by     []float32 // from where it was pressed
		cancel bool
		want   string
	}{
		{"away", ToastTopRight, []float32{60, 150}, false, "One"},
		{"not far enough", ToastTopRight, []float32{60}, false, "One, Two"},
		{"back before it is let go", ToastTopRight, []float32{150, 20}, false, "One, Two"},
		{"the wrong way", ToastTopRight, []float32{-60, -150}, false, "One, Two"},
		{"to the left from there", ToastTopLeft, []float32{-60, -150}, false, "One"},
		{"to the right from there", ToastBottomLeft, []float32{60, 150}, false, "One, Two"},
		{"it was taken away", ToastTopRight, []float32{60, 150}, true, "One, Two"},
	} {
		s := newToastTest()
		s.ts.Corner = tt.corner
		s.ts.Add(Toast{Text: "One"})
		s.ts.Add(Toast{Text: "Two", For: time.Minute})
		s.wait(time.Second)
		at := s.where("Two")
		event := func(k pointer.Kind, by float32, b pointer.Buttons) {
			s.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: b, Position: at.Add(f32.Pt(by, 0))})
			s.frame()
			s.frame()
		}
		event(pointer.Move, 0, 0)
		event(pointer.Press, 0, pointer.ButtonPrimary)
		for _, by := range tt.by {
			event(pointer.Move, by, pointer.ButtonPrimary)
		}
		s.wait(2 * time.Minute)
		s.is(t, tt.id+": while it is held", "One, Two")
		last, side := tt.by[len(tt.by)-1], float32(1)
		if tt.corner.left() {
			side = -1
		}
		if got, want := s.where("Two").X, at.X+max(last*side, 0)*side; got != want {
			t.Errorf("%s: it is at %v under the pointer, want %v", tt.id, got, want)
		}
		if tt.cancel {
			s.r.Queue(pointer.Event{Kind: pointer.Cancel})
			s.frame()
		} else {
			event(pointer.Release, last, 0)
		}
		s.now = s.now.Add(toastGo / 2)
		s.frame()
		if x := s.where("Two").X * side; tt.want == "One" && x <= (at.X+last)*side {
			t.Errorf("%s: let go, it does not go on from %v, but is at %v", tt.id, at.X+last, x)
		}
		s.wait(time.Second)
		s.is(t, tt.id, tt.want)
		if tt.want != "One" && s.where("Two") != at {
			t.Errorf("%s: it did not come back to %v, but is at %v", tt.id, at, s.where("Two"))
		}
	}
}
