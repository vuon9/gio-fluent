package rime

import (
	"image"
	"strings"
	"testing"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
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
		{"its label in it, empty", height(Field{Label: "Key", Hint: "to sign in", Inline: true, Mono: true}, ""), int(ControlHeight), int(ControlHeight)},
		{"its label in it, typed in", height(Field{Label: "Key", Hint: "to sign in", Inline: true, Mono: true}, "a"), int(ControlHeight), int(ControlHeight)},
		{"small, its label in it", height(Field{Label: "Key", Inline: true, Small: true}, "a"), int(SmallHeight), int(SmallHeight)},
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

// A label in the box is all that an app needs there: a press on it starts
// typing, a screen reader says it, and it says that the field is needed.
func TestFieldInline(t *testing.T) {
	f := &Field{Label: "Key", Hint: "to sign in", Inline: true, Mono: true, Required: true}
	s := &window{th: New(true, NewShaper(), Accent{})}
	s.w = func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = 300
		return s.th.Field(gtx, f)
	}
	s.frame()
	s.bounds(t, "Required")
	if b := s.bounds(t, "Key"); b.Dy() != int(ControlHeight) {
		t.Errorf("a screen reader has the label at %v, want all of the box", b)
	}
	s.press(f32.Pt(float32(SpaceL)+5, float32(ControlHeight)/2))
	if !s.r.Source().Focused(&f.Editor) {
		t.Error("a press on the label does not start typing")
	}
	s.r.Queue(key.EditEvent{Text: "abc"})
	s.frame()
	if f.Text() != "abc" {
		t.Errorf("it has %q", f.Text())
	}
}

// What is typed has its colors in the same frame, and a password has none. The
// caret, the selection and the text are as without them.
func TestColors(t *testing.T) {
	size := image.Pt(300, 60)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip("nothing to draw with: ", err)
	}
	defer w.Release()
	th := New(true, NewShaper(), Accent{})
	red := rgb(0xff0000)
	th.CodeColors[CodeString] = red
	from := func(n int) func(string) []CodeToken { // all after the first n bytes is a string
		return func(text string) []CodeToken {
			return []CodeToken{{Len: n}, {Len: max(len(text)-n, 0), Kind: CodeString}}
		}
	}
	for _, tt := range []struct {
		name  string
		f     *Field
		s     *Selectable
		text  string
		color bool
	}{
		{"a field", &Field{Colors: from(3)}, nil, "ab “c”", true},
		{"only what is plain", &Field{Colors: from(30)}, nil, "ab “c”", false},
		{"of more lines", &Field{Lines: 2, Colors: from(3)}, nil, "ab\ncd", true},
		{"a password", &Field{Password: true, Colors: from(0)}, nil, "abcd", false},
		{"a password that shows", &Field{Password: true, Shown: true, Colors: from(0)}, nil, "abcd", true},
		{"a text", nil, &Selectable{Colors: from(3)("ab “c”")}, "ab “c”", true},
		{"a text with none", nil, new(Selectable), "ab “c”", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := new(input.Router)
			reds := func() (n int) {
				ops := new(op.Ops)
				gtx := layout.Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: size}}
				paint.Fill(ops, rgb(0))
				if tt.f != nil {
					th.Field(gtx, tt.f)
				} else {
					th.Selectable(gtx, tt.s, th.Text(Body, th.Fg1, tt.text))
				}
				r.Frame(ops)
				img := image.NewRGBA(image.Rectangle{Max: size})
				if err := w.Frame(ops); err != nil {
					t.Fatal(err)
				}
				if err := w.Screenshot(img); err != nil {
					t.Fatal(err)
				}
				for i := 0; i < len(img.Pix); i += 4 {
					if p := img.Pix[i:]; p[0] > 150 && p[1] < 60 && p[2] < 60 {
						n++
					}
				}
				return n
			}
			if tt.f != nil {
				r.Source().Execute(key.FocusCmd{Tag: &tt.f.Editor})
				if n := reds(); n > 0 {
					t.Errorf("%d points are red with no text", n)
				}
				end := utf8.RuneCountInString(tt.text)
				r.Queue(key.EditEvent{Text: tt.text}, key.SelectionEvent{Start: end, End: end})
			}
			if n := reds(); n > 0 != tt.color {
				t.Errorf("%d points are red, want some: %v", n, tt.color)
			}
			if tt.f != nil {
				if a, b := tt.f.Editor.Selection(); tt.f.Text() != tt.text || a != b || a != utf8.RuneCountInString(tt.text) {
					t.Errorf("it has %q, with the caret at %d and %d", tt.f.Text(), a, b)
				}
			}
		})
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
