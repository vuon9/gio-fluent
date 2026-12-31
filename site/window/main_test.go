package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

type screen struct {
	u    *ui
	r    input.Router
	ops  op.Ops
	now  time.Time
	size image.Point
}

const scale = 2 // pixels to a point, as on a Mac

func newScreen(size image.Point, dark bool) *screen {
	s := &screen{u: newUI(rime.NewShaper(), dark), now: time.Unix(1000, 0), size: size}
	s.frame()
	return s
}

func (s *screen) frame() {
	s.now = s.now.Add(100 * time.Millisecond)
	s.ops.Reset()
	gtx := layout.Context{Ops: &s.ops, Now: s.now, Source: s.r.Source(), Metric: unit.Metric{PxPerDp: scale, PxPerSp: scale}, Constraints: layout.Exact(s.size.Mul(scale))}
	s.u.update(gtx)
	s.u.layout(gtx)
	s.r.Frame(&s.ops)
}

// says tells whether label is in the window, and where the topmost control is
// that says it, or the text when it is on none.
func (s *screen) says(label string) (at image.Rectangle, ok bool) {
	var walk func(n input.SemanticNode, on image.Rectangle)
	walk = func(n input.SemanticNode, on image.Rectangle) {
		if n.Desc.Gestures&input.ClickGesture != 0 && n.Desc.Class != 0 { // a list takes presses too, but is no control
			on = n.Desc.Bounds
		}
		if n.Desc.Label == label {
			if at, ok = on, true; on.Empty() {
				at = n.Desc.Bounds
			}
		}
		for _, k := range n.Children {
			walk(k, on)
		}
	}
	walk(s.r.AppendSemantics(nil)[0], image.Rectangle{})
	return at, ok
}

func (s *screen) click(t *testing.T, label string) {
	t.Helper()
	at, ok := s.says(label)
	if !ok {
		t.Fatalf("nothing says %q", label)
	}
	p := at.Min.Add(at.Max).Div(2)
	if !p.In(image.Rectangle{Max: s.size.Mul(scale)}) {
		t.Fatalf("%q is outside the window, at %v", label, p.Div(scale))
	}
	for _, k := range []pointer.Kind{pointer.Move, pointer.Press, pointer.Release} {
		s.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: layout.FPt(p)})
	}
	for range 20 { // until what slides in is there
		s.frame()
	}
}

// What the docs say about it is so: a run opens in the drawer, it is deleted
// after a question, and Undo brings it back.
func TestWindow(t *testing.T) {
	const task = "Check the links"
	s := newScreen(image.Pt(1100, 700), true)
	s.click(t, task)
	if s.u.open != task || !s.u.details.Open {
		t.Fatalf("a click on a run opened %q", s.u.open)
	}
	s.click(t, "Delete")
	s.click(t, "Delete")
	if len(s.u.runs) != 5 || s.u.details.Open {
		t.Fatalf("%d runs are left, and the drawer is open: %v", len(s.u.runs), s.u.details.Open)
	}
	s.click(t, "Undo")
	if len(s.u.runs) != 6 {
		t.Errorf("%d runs after Undo", len(s.u.runs))
	}
}

func TestNarrow(t *testing.T) {
	s := newScreen(image.Pt(500, 600), true)
	if _, ok := s.says("Failed runs"); ok || !s.u.column.Folded() {
		t.Fatal("the column is not folded")
	}
	s.click(t, "Views")
	if !s.u.column.Open {
		t.Fatal("its button does not open it")
	}
	s.click(t, "All runs")
	if s.u.column.Open {
		t.Error("a pick does not close it")
	}
}

// TestPicture draws the window to the folder PICTURES names, for pictures.sh.
func TestPicture(t *testing.T) {
	dir := os.Getenv("PICTURES")
	if dir == "" {
		t.Skip("PICTURES names no folder")
	}
	for name, dark := range map[string]bool{"window-dark.png": true, "window-light.png": false} {
		s := newScreen(image.Pt(1100, 560), dark)
		s.click(t, "Check the links")
		size := s.size.Mul(scale)
		w, err := headless.NewWindow(size.X, size.Y)
		if err != nil {
			t.Fatal(err)
		}
		defer w.Release()
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := w.Frame(&s.ops); err != nil {
			t.Fatal(err)
		}
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
}
