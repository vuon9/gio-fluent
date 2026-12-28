package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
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
