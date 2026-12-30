package rime

import (
	"image"
	"math"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
)

func TestParseNumber(t *testing.T) {
	for _, tt := range []struct {
		s    string
		want float64
		ok   bool
	}{
		{"12", 12, true}, {"-3.5", -3.5, true}, {"3,5", 3.5, true}, {"0,125", .125, true}, {",5", .5, true}, {"5.", 5, true},
		{"1,234", 1234, true}, {"1,234.5", 1234.5, true}, {"1.234,5", 1234.5, true}, {"1.234,567", 1234.567, true},
		{"1,234,567", 1234567, true}, {"1.234.567", 1234567, true}, {"-", 0, false}, {".", 0, false}, {"1-2", 0, false},
	} {
		if v, ok := parseNumber(tt.s); ok != tt.ok || ok && v != tt.want {
			t.Errorf("%q: %v, %v; want %v, %v", tt.s, v, ok, tt.want, tt.ok)
		}
	}
}

// numberTest is a window with a NumberField and a field under it, whose clock
// the test moves.
type numberTest struct {
	*window
	n       NumberField
	other   Field
	now     time.Time
	changed int
}

func newNumberTest(n NumberField) *numberTest {
	th := New(true, NewShaper(), Accent{})
	nt := &numberTest{n: n, now: time.Unix(1000, 0)}
	nt.n.Label = "Price"
	nt.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Now = nt.now
		gtx.Constraints.Max.X = 200
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				d, changed := th.NumberField(gtx, &nt.n)
				if changed {
					nt.changed++
				}
				return d
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &nt.other) }))
	}}
	nt.frame()
	nt.focus(&nt.n.Field)
	return nt
}

func (nt *numberTest) focus(f *Field) {
	nt.r.Source().Execute(key.FocusCmd{Tag: &f.Editor})
	nt.frame()
	nt.frame()
}

func (nt *numberTest) send(evs ...event.Event) {
	for _, e := range evs {
		nt.r.Queue(e)
		nt.frame()
	}
}

// write takes the place of all that is in the field.
func (nt *numberTest) write(s string) {
	nt.n.Editor.SetCaret(nt.n.Editor.Len(), 0)
	nt.frame()
	nt.send(key.EditEvent{Range: key.Range{Start: 0, End: nt.n.Editor.Len()}, Text: s})
}

// on is the middle of the control or text that says label.
func (nt *numberTest) on(t *testing.T, label string) f32.Point {
	t.Helper()
	for _, n := range nt.r.AppendSemantics(nil) {
		if n.Desc.Label == label {
			b := n.Desc.Bounds.Intersect(image.Rect(0, 0, 200, 1000))
			return f32.Pt(float32(b.Min.X+4), float32(b.Min.Y+4))
		}
	}
	t.Fatalf("nothing says %q", label)
	return f32.Point{}
}

func mouse(kind pointer.Kind, at f32.Point, m key.Modifiers) event.Event {
	return pointer.Event{Kind: kind, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at, Modifiers: m}
}

// What is typed is the number at once, within the limits, and is written as it
// is when the person leaves.
func TestNumberTyping(t *testing.T) {
	for _, tt := range []struct {
		id, typed string
		n         NumberField
		value     float64
		empty     bool
		left      string // what it says after
	}{
		{"a number", "42", NumberField{}, 42, false, "42"},
		{"a comma", "1,5", NumberField{}, 1.5, false, "1.5"},
		{"with thousands", "$1,234.50", NumberField{}, 1234.5, false, "1234.5"},
		{"over the limit", "250", NumberField{Max: 100}, 100, false, "100"},
		{"under it", "2", NumberField{Value: 20, Min: 10, Max: 100}, 10, false, "10"},
		{"one limit only", "9000", NumberField{Max: math.Inf(1)}, 9000, false, "9000"},
		{"no minus from 0 on", "-7", NumberField{Max: 100}, 7, false, "7"},
		{"a minus", "-7", NumberField{Min: -10, Max: 10}, -7, false, "-7"},
		{"not a number yet", "-", NumberField{Value: 3}, 3, false, "3"},
		{"letters", "abc", NumberField{Value: 3}, 3, true, ""},
		{"nothing", "", NumberField{Value: 3}, 3, true, ""},
		{"two digits", "3.14159", NumberField{Digits: 2}, 3.14, false, "3.14"},
		{"two digits, always", "3", NumberField{Digits: 2}, 3, false, "3.00"},
		{"whole", "25", NumberField{Digits: -1}, 25, false, "25"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			nt := newNumberTest(tt.n)
			nt.write(tt.typed)
			if nt.n.Value != tt.value || nt.n.Empty != tt.empty {
				t.Errorf("%v, empty %v; want %v, %v", nt.n.Value, nt.n.Empty, tt.value, tt.empty)
			}
			nt.focus(&nt.other)
			if got := nt.n.Text(); got != tt.left || nt.n.Value != tt.value {
				t.Errorf("after: %q, %v; want %q, %v", got, nt.n.Value, tt.left, tt.value)
			}
		})
	}
}

func TestNumberKeys(t *testing.T) {
	const up, down = key.NameUpArrow, key.NameDownArrow
	press := func(n key.Name, m key.Modifiers) key.Event { return key.Event{Name: n, Modifiers: m, State: key.Press} }
	for _, tt := range []struct {
		id    string
		n     NumberField
		typed string
		keys  []key.Event
		want  string
	}{
		{"a step", NumberField{Value: 5}, "", []key.Event{press(up, 0)}, "6"},
		{"steps of its own", NumberField{Value: .1, Step: .1}, "", []key.Event{press(up, 0), press(up, 0)}, "0.3"},
		{"Shift", NumberField{Value: 5}, "", []key.Event{press(up, key.ModShift)}, "15"},
		{"Alt", NumberField{Value: 5}, "", []key.Event{press(down, key.ModAlt)}, "4.9"},
		{"at the limit", NumberField{Value: 98, Max: 100}, "", []key.Event{press(up, key.ModShift)}, "100"},
		{"Home", NumberField{Value: 5, Min: -3, Max: 100}, "", []key.Event{press(key.NameHome, 0)}, "-3"},
		{"End", NumberField{Value: 5, Max: 100}, "", []key.Event{press(key.NameEnd, 0)}, "100"},
		{"End with no limit", NumberField{Value: 5}, "", []key.Event{press(key.NameEnd, 0)}, "5"},
		{"from nothing", NumberField{Empty: true}, "", []key.Event{press(up, 0)}, "1"},
		{"from what is typed", NumberField{Max: 100}, "250", []key.Event{press(down, 0)}, "99"},
		{"Enter writes it", NumberField{Max: 100}, "250", []key.Event{press(key.NameReturn, 0)}, "100"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			nt := newNumberTest(tt.n)
			if tt.typed != "" {
				nt.write(tt.typed)
			}
			for _, k := range tt.keys {
				nt.send(k)
			}
			if got := nt.n.Text(); got != tt.want {
				t.Errorf("%q, want %q", got, tt.want)
			}
		})
	}
}

// An arrow steps when it is pressed, and goes on while it is held.
func TestNumberArrows(t *testing.T) {
	nt := newNumberTest(NumberField{Value: 5, Max: 9})
	nt.focus(&nt.other)
	more, less := nt.on(t, "More Price"), nt.on(t, "Less Price")
	is := func(what string, want float64) {
		t.Helper()
		if nt.n.Value != want {
			t.Fatalf("%s: %v, want %v", what, nt.n.Value, want)
		}
	}
	nt.send(mouse(pointer.Move, more.Sub(f32.Pt(40, 0)), 0))
	if c := nt.r.Cursor(); c != pointer.CursorText {
		t.Errorf("the cursor over the number is %v", c)
	}
	nt.send(mouse(pointer.Move, more, 0))
	if c := nt.r.Cursor(); c != pointer.CursorDefault {
		t.Errorf("the cursor over an arrow is %v", c)
	}
	nt.send(mouse(pointer.Press, more, 0))
	is("pressed", 6)
	if !nt.r.Source().Focused(&nt.n.Editor) {
		t.Error("a press on an arrow did not give the field the keys")
	}
	nt.now = nt.now.Add(holdWait / 2)
	nt.frame()
	is("held a little", 6)
	nt.now = nt.now.Add(holdWait / 2)
	nt.frame()
	is("held", 7)
	for range 5 {
		nt.now = nt.now.Add(holdEach)
		nt.frame()
	}
	is("held up to the limit", 9)
	nt.send(mouse(pointer.Release, more, 0))
	nt.now = nt.now.Add(time.Second)
	nt.frame()
	is("let go", 9)
	nt.send(mouse(pointer.Press, less, key.ModShift), mouse(pointer.Release, less, 0))
	is("down with Shift", 0)
	edge := f32.Pt(198, more.Y+10)
	nt.send(mouse(pointer.Press, edge, 0), mouse(pointer.Release, edge, 0))
	is("up, at the very edge of the field", 1)
	if nt.changed != 6 {
		t.Errorf("it said %d times that it changed, want 6", nt.changed)
	}
}

// A drag of the label steps it, and the app can set it at any time.
func TestNumberDrag(t *testing.T) {
	nt := newNumberTest(NumberField{Value: 5, Max: 100})
	at := nt.on(t, "Price")
	right := func(x float32) f32.Point { return at.Add(f32.Pt(x, 0)) }
	nt.send(mouse(pointer.Press, at, 0), mouse(pointer.Move, right(21), 0))
	if nt.n.Value != 15 {
		t.Errorf("a drag of 21: %v, want 15", nt.n.Value)
	}
	nt.send(mouse(pointer.Move, right(9), 0), mouse(pointer.Release, right(9), 0), mouse(pointer.Move, right(60), 0))
	if nt.n.Value != 10 {
		t.Errorf("and 12 back: %v, want 10", nt.n.Value)
	}
	nt.changed, nt.n.Value = 0, 50
	nt.frame()
	if nt.n.Text() != "50" || nt.changed != 0 {
		t.Errorf("the app set 50: it says %q, changed %d times", nt.n.Text(), nt.changed)
	}
}
