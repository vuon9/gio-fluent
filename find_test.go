package rime

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

func TestOccurs(t *testing.T) {
	for _, tt := range []struct {
		text, what string
		want       [][2]int // in runes
	}{
		{"An error, and an Error", "error", [][2]int{{3, 8}, {17, 22}}},
		{"Đà Nẵng and Da Nang", "da nang", [][2]int{{0, 7}, {12, 19}}},
		{"Da Nang", "ĐÀ N", [][2]int{{0, 4}}},
		{"cafe\u0301s", "cafes", [][2]int{{0, 6}}}, // the accent is a rune of its own
		{"aaaa", "aa", [][2]int{{0, 2}, {2, 4}}},
		{"a b", " ", nil},
		{"a b", "", nil},
		{"a b", "a b c", nil},
		{"", "a", nil},
	} {
		if got := occurs(tt.text, tt.what); !slices.Equal(got, tt.want) {
			t.Errorf("%q in %q: %v, want %v", tt.what, tt.text, got, tt.want)
		}
	}
}

// findTest is a window with a button, two texts side by side, one far down in a
// ScrollArea, one in a list, and a Find.
type findTest struct {
	*window
	f      Find
	button widget.Clickable
	texts  [4]Selectable
	area   ScrollArea
	list   Scroll
	dialog Dialog
}

var findTexts = [4]string{"One error here", "No fault, one Error and an error", "An error far down", "The last ERROR of all"}

func newFindTest() *findTest {
	ft := new(findTest)
	th := New(true, NewShaper(), Accent{})
	read := func(i int) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return th.Selectable(gtx, &ft.texts[i], th.Text(Body, th.Fg1, findTexts[i]))
		}
	}
	at := func(gtx layout.Context, x, y int, size image.Point, w layout.Widget) {
		offsetBy(gtx, image.Pt(x, y), func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Constraints{Max: size}
			return w(gtx)
		})
	}
	ft.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		// The one at the right is laid out first, and still comes second.
		at(gtx, 400, 200, image.Pt(300, 100), read(1))
		at(gtx, 10, 200, image.Pt(300, 100), read(0))
		at(gtx, 10, 10, image.Pt(100, 40), func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &ft.button, Standard, "", "Button") })
		at(gtx, 10, 300, image.Pt(300, 100), func(gtx layout.Context) layout.Dimensions {
			return th.ScrollArea(gtx, &ft.area, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 500, Bottom: 200}.Layout(gtx, read(2))
			})
		})
		at(gtx, 400, 450, image.Pt(300, 100), func(gtx layout.Context) layout.Dimensions {
			return th.Scroll(gtx, &ft.list, 3, func(gtx layout.Context, i int) layout.Dimensions {
				if i != 1 {
					return layout.Dimensions{Size: image.Pt(300, 90)}
				}
				return read(3)(gtx)
			})
		})
		all := gtx
		all.Constraints.Min = all.Constraints.Max
		th.Find(gtx, &ft.f)
		th.Dialog(all, &ft.dialog, nil)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}}
	ft.r.Source().Execute(key.FocusCmd{Tag: &ft.button})
	ft.settle()
	return ft
}

func (ft *findTest) settle() {
	for range 6 {
		ft.frame()
	}
}

func (ft *findTest) key(name key.Name, mods key.Modifiers) {
	ft.r.Queue(key.Event{Name: name, Modifiers: mods, State: key.Press})
	ft.settle()
}

func (ft *findTest) search(text string) {
	ft.key("F", key.ModShortcut)
	ft.r.Queue(key.EditEvent{Range: key.Range{End: ft.f.field.Editor.Len()}, Text: text})
	ft.settle()
}

// is what it is at: "2 of 5, text 1 from 14".
func (ft *findTest) is() string {
	if ft.f.of == 0 {
		return "none"
	}
	text := -1
	for i := range ft.texts {
		if ft.f.at.s == &ft.texts[i] {
			text = i
		}
	}
	return fmt.Sprintf("%d of %d, text %d from %d", ft.f.n, ft.f.of, text, ft.f.at.from)
}

func TestFindKeys(t *testing.T) {
	const enter, shift = key.NameReturn, key.ModShift
	type press struct {
		name key.Name
		mods key.Modifiers
	}
	next, prev := press{enter, 0}, press{enter, shift}
	for _, tt := range []struct {
		id   string
		text string
		do   []press
		want string
	}{
		{"the first, from the top", "error", nil, "1 of 5, text 0 from 4"},
		{"Enter goes to the one beside it", "error", []press{next}, "2 of 5, text 1 from 14"},
		{"and in the same text", "error", []press{next, next}, "3 of 5, text 1 from 27"},
		{"Shift with Enter goes back", "error", []press{next, next, prev}, "2 of 5, text 1 from 14"},
		{"and around", "error", []press{prev}, "5 of 5, text 3 from 9"},
		{"around at the end", "error", []press{next, next, next, next, next}, "1 of 5, text 0 from 4"},
		{"Cmd-G", "error", []press{{"G", key.ModShortcut}}, "2 of 5, text 1 from 14"},
		{"Shift-Cmd-G", "error", []press{next, {"G", key.ModShortcut | shift}}, "1 of 5, text 0 from 4"},
		{"nothing", "missing", []press{next}, "none"},
		{"no text", "", []press{next}, "none"},
	} {
		ft := newFindTest()
		ft.search(tt.text)
		for _, p := range tt.do {
			ft.key(p.name, p.mods)
		}
		if got := ft.is(); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.id, got, tt.want)
		}
	}

	ft := newFindTest()
	ft.search("err")
	ft.key(enter, 0)
	n := ft.f.field.Editor.Len()
	ft.r.Queue(key.EditEvent{Range: key.Range{Start: n, End: n}, Text: "or"})
	ft.settle()
	if got := ft.is(); got != "2 of 5, text 1 from 14" {
		t.Errorf("typing on stays where it is: %s", got)
	}
}

// What it goes to scrolls into view, in an area and in a list.
func TestFindScrolls(t *testing.T) {
	ft := newFindTest()
	inView := func(i int, view image.Rectangle) {
		t.Helper()
		if got := ft.r.Source().Bounds(&ft.texts[i].in); !got.In(view) {
			t.Errorf("text %d is at %v, and the view at %v", i, got, view)
		}
	}
	ft.search("error")
	if ft.area.At != (image.Point{}) {
		t.Errorf("it scrolled to %v for one that is in view", ft.area.At)
	}
	for range 3 {
		ft.key(key.NameReturn, 0)
	}
	inView(2, image.Rect(10, 300, 310, 400))
	ft.key(key.NameReturn, 0)
	inView(3, image.Rect(400, 450, 700, 550))
	ft.key(key.NameReturn, 0)
	ft.wheelAway()
	ft.settle()
	if ft.area.At.Y != 0 {
		t.Errorf("it holds the area at %v while the person scrolls", ft.area.At)
	}
}

// wheelAway scrolls the area back to its top.
func (ft *findTest) wheelAway() {
	ft.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(50, 350), Scroll: f32.Pt(0, -2000)})
}

// Esc leaves the one it was at selected, with the keys, and else gives them back.
func TestFindCloses(t *testing.T) {
	for _, tt := range []struct {
		id, text, selected string
		close              func(ft *findTest)
	}{
		{"Esc", "ERROR", "error", func(ft *findTest) { ft.key(key.NameEscape, 0) }},
		{"the X", "error", "error", func(ft *findTest) { ft.click(t, "Close") }},
		{"Esc with nothing found", "missing", "", func(ft *findTest) { ft.key(key.NameEscape, 0) }},
	} {
		ft := newFindTest()
		ft.search(tt.text)
		tt.close(ft)
		ft.settle()
		if ft.f.Open || ft.th.l.find != nil || len(ft.texts[0].found) > 0 {
			t.Errorf("%s: it is open %v, and %d are lit", tt.id, ft.f.Open, len(ft.texts[0].found))
		}
		if got := ft.copied(); got != tt.selected {
			t.Errorf("%s: %q was copied, want %q", tt.id, got, tt.selected)
		}
		if got := ft.r.Source().Focused(&ft.button); got != (tt.selected == "") {
			t.Errorf("%s: the keys are back at the button: %v", tt.id, got)
		}
		if tt.selected == "" {
			continue
		}
		for range len(" here") {
			ft.key(key.NameRightArrow, key.ModShift)
		}
		if got := ft.copied(); got != "error here" {
			t.Errorf("%s: with Shift and Right %q was copied", tt.id, got)
		}
		ft.search("")
		if ft.f.field.Text() != "" || ft.is() != "none" {
			t.Errorf("%s: opened again, what is typed does not replace the text: %q", tt.id, ft.f.field.Text())
		}
	}
}

// It finds in a dialog too, and does not open behind one.
func TestFindDialog(t *testing.T) {
	ft := newFindTest()
	ft.dialog = Dialog{Title: "An error", Action: "OK"}
	ft.dialog.Show()
	ft.settle()
	ft.key("F", key.ModShortcut)
	if ft.f.Open {
		t.Error("it opens behind a dialog")
	}
}

// Notifications at the top right go under the bar, and come back.
func TestFindToasts(t *testing.T) {
	th, f, ts := New(true, NewShaper(), Accent{}), new(Find), new(Toasts)
	ts.Add(Toast{Text: "Saved"})
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		th.Find(gtx, f)
		return layout.NE.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.ToastStack(gtx, ts) })
	}}
	top := func() int {
		for range 6 {
			s.frame()
		}
		return s.bounds(t, "Saved").Min.Y
	}
	was := top()
	f.Open = true
	if at, bar := top(), s.r.Source().Bounds(f); at <= bar.Max.Y || bar.Empty() {
		t.Errorf("the notification is at %d, and the bar at %v", at, bar)
	}
	f.Open = false
	if at := top(); at != was {
		t.Errorf("the notification is at %d after all, and was at %d", at, was)
	}
}

// The shadow of the bar goes on past its box, and is not cut at the corners.
func TestFindShadow(t *testing.T) {
	size := image.Pt(500, 160)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip(err)
	}
	defer w.Release()
	th, f, r := New(false, NewShaper(), Accent{}), &Find{Open: true}, new(input.Router)
	img := image.NewRGBA(image.Rectangle{Max: size})
	for i := range 4 {
		ops := new(op.Ops)
		gtx := layout.Context{Ops: ops, Now: time.Unix(int64(1000+i), 0), Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}
		th.Begin(gtx)
		paint.Fill(ops, white)
		th.Find(gtx, f)
		th.End(gtx)
		r.Frame(ops)
		if err := w.Frame(ops); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	box := r.Source().Bounds(f)
	for _, at := range []image.Point{{box.Min.X, box.Max.Y - 1}, {box.Max.X - 1, box.Max.Y - 1}} {
		in, out := img.RGBAAt(at.X, at.Y), img.RGBAAt(at.X, at.Y+1)
		if d := int(out.R) - int(in.R); d > 4 || d < -4 {
			t.Errorf("at the corner %v the shadow goes from %d to %d in one step", at, in.R, out.R)
		}
	}
}
