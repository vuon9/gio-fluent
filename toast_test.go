package rime

import (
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

// The time stands still while the pointer or the keys are on the stack.
func TestToastWaits(t *testing.T) {
	for _, by := range []string{"the pointer", "the keys"} {
		tt := newToastTest()
		tt.ts.Add(Toast{Text: "Saved", For: 4 * time.Second})
		tt.wait(time.Second)
		if by == "the pointer" {
			tt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(600, 90)})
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
}

// A note is over its control for a moment, and stays in the window.
func TestNote(t *testing.T) {
	for id, x := range map[string]int{"in the middle": 400, "at the edge": 760} {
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
		s.press(f32.Pt(float32(x+16), 316))
		s.now = s.now.Add(time.Second)
		if got := at(); got.Empty() || got.Max.Y > 300 || !got.In(image.Rect(0, 0, 800-edge, 600)) || got.Min.X > x+16 || got.Max.X < x+16 {
			t.Errorf("%s: it is at %v, for a control at %d, 300", id, got, x)
		}
		if mid := (at().Min.X + at().Max.X) / 2; id == "in the middle" && (mid < x+15 || mid > x+17) {
			t.Errorf("its middle is at %d, want it over the control's, at %d", mid, x+16)
		}
		s.now = s.now.Add(time.Second)
		if got := at(); !got.Empty() {
			t.Errorf("%s: it is still there after its time, at %v", id, got)
		}
	}
}
