package rime

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestHex(t *testing.T) {
	for _, tt := range []struct {
		typed, want string // "" for no color
	}{
		{"#3A63D8", "#3A63D8"}, {" 3a63d8 ", "#3A63D8"}, {"#f0c", "#FF00CC"}, {"#f0c8", "#FF00CC88"},
		{"3a63d880", "#3A63D880"}, {"#3a63d8ff", "#3A63D8"},
		{"", ""}, {"#3a63d", ""}, {"#ggg", ""}, {"red", ""}, {"+12345", ""}, {"é1", ""},
	} {
		c, ok := ParseHex(tt.typed)
		if ok != (tt.want != "") || ok && Hex(c) != tt.want {
			t.Errorf("%q: %s, %v", tt.typed, Hex(c), ok)
		}
	}
}

// Every color is the same after a way through hue and saturation, and has
// the numbers CSS gives it.
func TestColorSpaces(t *testing.T) {
	for r := 0; r < 256; r += 5 {
		for g := 0; g < 256; g += 5 {
			for b := 0; b < 256; b += 5 {
				c := color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
				h := hsb{}.to(c)
				s, l := h.hsl()
				if h.rgb() != c || fromHSL(h.h, s, l).rgb() != c {
					t.Fatal(c, h, h.rgb(), fromHSL(h.h, s, l).rgb())
				}
			}
		}
	}
	for _, tt := range []struct {
		hsl  [3]float64
		want string
	}{{[3]float64{0, 1, .5}, "#FF0000"}, {[3]float64{210, .5, .4}, "#336699"}, {[3]float64{120, 1, .25}, "#008000"}, {[3]float64{360, 1, .5}, "#FF0000"}, {[3]float64{90, .3, 1}, "#FFFFFF"}} {
		if got := Hex(fromHSL(tt.hsl[0], tt.hsl[1], tt.hsl[2]).rgb()); got != tt.want {
			t.Errorf("%v: %s, want %s", tt.hsl, got, tt.want)
		}
	}
}

// picking is a window with a color picker in it.
type picking struct {
	th *Theme
	p  *ColorPicker
	r  input.Router
}

func (s *picking) frame() {
	ops := new(op.Ops)
	s.th.ColorPicker(layout.Context{Ops: ops, Source: s.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(400, 600)}}, s.p)
	s.r.Frame(ops)
}

func newPicking(p *ColorPicker) *picking {
	s := &picking{th: New(true, NewShaper(), Accent{}), p: p}
	s.frame()
	return s
}

func (s *picking) drag(from, to f32.Point) {
	for _, e := range []pointer.Event{{Kind: pointer.Press, Position: from}, {Kind: pointer.Move, Position: to}, {Kind: pointer.Release, Position: to}} {
		e.Source, e.Buttons = pointer.Mouse, pointer.ButtonPrimary
		if e.Kind == pointer.Release {
			e.Buttons = 0
		}
		s.r.Queue(e)
		s.frame()
	}
}

// places are the areas named name, from the top of the screen down.
func (s *picking) places(t *testing.T, name string) (out []image.Rectangle) {
	t.Helper()
	for _, n := range s.r.AppendSemantics(nil) {
		if n.Desc.Label == name {
			out = append(out, n.Desc.Bounds)
		}
	}
	if out == nil {
		t.Fatalf("nothing is named %q", name)
	}
	slices.SortFunc(out, func(a, b image.Rectangle) int { return a.Min.Y - b.Min.Y })
	return out
}

func middleOf(r image.Rectangle) f32.Point { return layout.FPt(r.Min.Add(r.Max).Div(2)) }

func (s *picking) typeIn(t *testing.T, name, text string) {
	t.Helper()
	all := s.places(t, name)
	at := middleOf(all[len(all)-2]) // the last is the name under the entry
	s.drag(at, at)
	s.frame()
	s.r.Queue(key.EditEvent{Range: s.r.EditorState().Selection.Range, Text: text})
	s.frame()
}

// A drag goes past the edges to the purest color, and gray and black do not
// lose the hue.
func TestColorDrag(t *testing.T) {
	s := newPicking(&ColorPicker{Value: rgb(0x336699), Opacity: true})
	area := s.places(t, "Saturation and brightness")[0]
	mid := middleOf(area)
	want := func(what, hex string) {
		t.Helper()
		if got := Hex(s.p.Value); got != hex {
			t.Fatalf("%s: %s, want %s", what, got, hex)
		}
	}
	s.drag(mid, f32.Pt(500, -50))
	want("past the top right", "#0080FF")
	s.drag(mid, f32.Pt(float32(area.Min.X), float32(area.Max.Y)))
	want("bottom left", "#000000")
	s.drag(mid, f32.Pt(500, -50))
	want("back again", "#0080FF")
	hue := s.places(t, "Hue")[0]
	s.drag(middleOf(hue), layout.FPt(hue.Min.Add(image.Pt(0, 5))))
	want("the start of the hues", "#FF0000")
	fade := s.places(t, "Opacity")[0]
	s.drag(middleOf(fade), layout.FPt(fade.Min.Add(image.Pt(0, 5))))
	want("clear", "#FF000000")
}

// Typing changes the color as soon as it is one, and Enter tidies it up.
func TestColorTyping(t *testing.T) {
	for _, tt := range []struct {
		mode              ColorMode
		opacity           bool
		entry, typed      string
		want, after, name string
	}{
		{ColorHex, false, "Hex", "f0c", "#FF00CC", "#FF00CC", "short"},
		{ColorHex, false, "Hex", "f0", "#336699", "#336699", "not a color yet"},
		{ColorHex, true, "Hex", "#ff00cc", "#FF00CC80", "#FF00CC", "keeps the opacity"},
		{ColorHex, true, "Hex", "#ff00ccff", "#FF00CC", "#FF00CC", "brings its opacity"},
		{ColorHex, false, "Hex", "#ff00cc11", "#FF00CC", "#FF00CC", "has no opacity"},
		{ColorRGB, false, "Green", "300", "#33FF99", "255", "too much"},
		{ColorHSL, false, "Hue", "0", "#993333", "0", "a hue"},
		{ColorHSL, false, "Lightness", "100%", "#FFFFFF", "100", "with its sign"},
		{ColorHSB, false, "Brightness", "100", "#55AAFF", "100", "brightness"},
		{ColorRGB, true, "Opacity", "50", "#33669980", "50", "half clear"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := rgb(0x336699)
			if tt.opacity {
				v.A = 0x80
			}
			s := newPicking(&ColorPicker{Value: v, Mode: tt.mode, Opacity: tt.opacity})
			s.typeIn(t, tt.entry, tt.typed)
			i := s.p.focused - 1
			if got := Hex(s.p.Value); got != tt.want || s.p.entries[i].Text() != tt.typed {
				t.Fatalf("%s, with %q typed", got, s.p.entries[i].Text())
			}
			s.r.Queue(key.Event{Name: key.NameReturn, State: key.Press})
			s.frame()
			if got := s.p.entries[i].Text(); got != tt.after {
				t.Fatalf("after Enter: %q, want %q", got, tt.after)
			}
		})
	}
}

// The arrows move the hue one step, and ten with Shift.
func TestColorKeys(t *testing.T) {
	s := newPicking(&ColorPicker{Value: rgb(0xff0000), Mode: ColorHSB})
	press := func(name key.Name, mod key.Modifiers) {
		s.r.Queue(key.Event{Name: name, Modifiers: mod, State: key.Press})
		s.frame()
	}
	s.r.MoveFocus(key.FocusForward)
	s.frame()
	press(key.NameLeftArrow, key.ModShift)
	press(key.NameDownArrow, 0)
	if s.p.entries[1].Text() != "90" || s.p.entries[2].Text() != "99" {
		t.Fatal("the shade is", s.p.entries[1].Text(), s.p.entries[2].Text())
	}
	s.r.MoveFocus(key.FocusForward)
	s.frame()
	press(key.NameRightArrow, key.ModShift)
	press(key.NameRightArrow, 0)
	if s.p.entries[0].Text() != "11" {
		t.Fatal("the hue is", s.p.entries[0].Text())
	}
}

// A color is saved, picked again, and removed.
func TestColorSaved(t *testing.T) {
	s := newPicking(&ColorPicker{Value: rgb(0x336699), Swatches: []color.NRGBA{rgb(0xd13438)}, Saves: true})
	click := func(name string) {
		t.Helper()
		at := middleOf(s.places(t, name)[0])
		s.drag(at, at)
		s.frame()
	}
	click("Save this color")
	click("#D13438")
	if Hex(s.p.Value) != "#D13438" || len(s.p.Saved) != 1 {
		t.Fatal(s.p.Value, s.p.Saved)
	}
	click("#336699")
	click("Remove this color")
	if Hex(s.p.Value) != "#336699" || len(s.p.Saved) != 0 {
		t.Fatal(s.p.Value, s.p.Saved)
	}
}
