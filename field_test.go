package rime

import (
	"image"
	"strings"
	"testing"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// A field is as high as the controls beside it, and one that grows does so
// with its text, up to its most lines.
func TestFieldHeight(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	height := func(f Field, text string) int {
		f.Editor.SetText(text)
		r, ops := new(input.Router), new(op.Ops)
		gtx := layout.Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(300, 1000)}}
		return th.Field(gtx, &f).Size.Y
	}
	grow := Field{Lines: 1, MaxLines: 4}
	lines := func(n int) string { return strings.TrimSuffix(strings.Repeat("a\n", n), "\n") }
	for _, tc := range []struct {
		name     string
		got      int
		min, max int
	}{
		{"one line", height(Field{}, "a"), int(ControlHeight) - 1, int(ControlHeight) + 1},
		{"small", height(Field{Small: true, Icon: "search", Note: "1 of 2"}, "a"), int(SmallHeight) - 1, int(SmallHeight) + 1},
		{"growing, empty", height(grow, ""), int(ControlHeight) - 1, int(ControlHeight) + 1},
		{"growing, three lines", height(grow, lines(3)), 60, 70},
		{"growing, more than it can", height(grow, lines(9)), 80, 90},
		{"fixed, one line in it", height(Field{Lines: 3}, "a"), 70, 80},
	} {
		if tc.got < tc.min || tc.got > tc.max {
			t.Errorf("%s: %d high, not %d to %d", tc.name, tc.got, tc.min, tc.max)
		}
	}
}
