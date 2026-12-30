package rime

import (
	"image"
	"strings"
	"testing"

	"gioui.org/io/input"
	"gioui.org/io/key"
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
	line := th.Line(Body, th.Fg1, "a").Layout(layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(300, 100)}}).Size.Y
	three, four, fixed := 3*line+2*int(SpaceSNudge), 4*line+2*int(SpaceSNudge), 3*line+2*int(SpaceMNudge)
	lines := func(n int) string { return strings.TrimSuffix(strings.Repeat("a\n", n), "\n") }
	for _, tc := range []struct {
		name     string
		got      int
		min, max int
	}{
		{"one line", height(Field{}, "a"), int(ControlHeight) - 1, int(ControlHeight) + 1},
		{"small", height(Field{Small: true, Icon: "search", Note: "1 of 2"}, "a"), int(SmallHeight) - 1, int(SmallHeight) + 1},
		{"growing, empty", height(grow, ""), int(ControlHeight) - 1, int(ControlHeight) + 1},
		{"growing, three lines", height(grow, lines(3)), three - 1, three + 1},
		{"growing, more than it can", height(grow, lines(9)), four - 1, four + 1},
		{"fixed, one line in it", height(Field{Lines: 3}, "a"), fixed - 1, fixed + 1},
	} {
		if tc.got < tc.min || tc.got > tc.max {
			t.Errorf("%s: %d high, not %d to %d", tc.name, tc.got, tc.min, tc.max)
		}
	}
}

// The eye shows a password and hides it again. The text, the caret and the
// keys stay where they are.
func TestPasswordField(t *testing.T) {
	th, f := New(true, NewShaper(), Accent{}), &Field{Password: true}
	f.Editor.SetText("open sesame")
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = 200
		return th.Field(gtx, f)
	}}
	s.frame()
	s.r.Source().Execute(key.FocusCmd{Tag: &f.Editor})
	s.frame()
	f.Editor.SetCaret(3, 6)
	s.frame()
	is := func(what string, shown bool) {
		t.Helper()
		if f.Shown != shown || (f.Editor.Mask == 0) != shown {
			t.Errorf("%s: shown %v, with the mask %q", what, f.Shown, f.Editor.Mask)
		}
		if a, b := f.Editor.Selection(); f.Text() != "open sesame" || a != 3 || b != 6 {
			t.Errorf("%s: %q, with %d to %d selected", what, f.Text(), a, b)
		}
		if !s.r.Source().Focused(&f.Editor) {
			t.Errorf("%s: the text does not have the keys", what)
		}
	}
	is("at first", false)
	s.click(t, "Show password")
	is("after a click", true)
	s.click(t, "Show password")
	is("after another", false)
	s.keys(key.NameTab, key.NameSpace)
	s.r.Queue(key.Event{Name: key.NameSpace, State: key.Release})
	s.frame()
	s.frame()
	if !f.Shown {
		t.Error("Tab and Space did not show it")
	}
}
