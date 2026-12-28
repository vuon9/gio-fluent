// SPDX-License-Identifier: Unlicense OR MIT

package input

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// With many handlers, a nil tag is not looked up among them. That crashes in a
// browser, so this test fails only with GOOS=js GOARCH=wasm.
func TestManyHandlers(t *testing.T) {
	var ops op.Ops
	var r Router
	root := clip.Rect{Max: image.Pt(100, 100)}.Push(&ops)
	tags := make([]int, 5000)
	for i := range tags {
		r.Event(pointer.Filter{Target: &tags[i], Kinds: pointer.Press})
		area := clip.Rect{Max: image.Pt(100, 100)}.Push(&ops)
		event.Op(&ops, &tags[i])
		area.Pop()
	}
	root.Pop()
	r.Frame(&ops)
	for _, k := range []pointer.Kind{pointer.Move, pointer.Scroll, pointer.Press, pointer.Release} {
		r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Position: f32.Pt(50, 50), Scroll: f32.Pt(0, 1)})
	}
	r.TextInputHint()
	if _, ok := r.Event(pointer.Filter{Target: &tags[len(tags)-1], Kinds: pointer.Press}); !ok {
		t.Error("the topmost handler got no press")
	}
}
