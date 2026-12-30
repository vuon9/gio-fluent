package rime

import (
	"fmt"
	"image"
	"slices"
	"strings"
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
		{"a\xffbc", "bc", [][2]int{{2, 4}}}, // not UTF-8
	} {
		if got := occurs(tt.text, tt.what, false); !slices.Equal(got, tt.want) {
			t.Errorf("%q in %q: %v, want %v", tt.what, tt.text, got, tt.want)
		}
		inBytes := occurs(tt.text, tt.what, true)
		if len(inBytes) != len(tt.want) {
			t.Fatalf("%q in %q in bytes: %v", tt.what, tt.text, inBytes)
		}
		for i, r := range tt.want {
			if got, want := tt.text[inBytes[i][0]:inBytes[i][1]], string([]rune(tt.text)[r[0]:r[1]]); got != want {
				t.Errorf("%q in %q in bytes is %q, want %q", tt.what, tt.text, got, want)
			}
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
		if ft.f.at == Findable(&ft.texts[i]) {
			text = i
		}
	}
	return fmt.Sprintf("%d of %d, text %d from %d", ft.f.n, ft.f.of, text, ft.f.from)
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

// chatTest is a window with a list of 400 rows, which the app gives the Texts of, and a
// Find. Each row says "row" and its number, row 300 is code, and row 350 has two texts.
type chatTest struct {
	*window
	f     Find
	list  Scroll
	rows  [400]Selectable
	more  Selectable
	code  Code
	drawn map[int]bool
	other widget.Clickable // over the list
}

const chatMore = "and more of row 350"

func chatText(i int) string {
	if i%100 == 50 {
		return fmt.Sprint("Row ", i, " has the needle")
	}
	return fmt.Sprint("Row ", i)
}

func newChatTest(texts bool) *chatTest {
	ct := new(chatTest)
	ct.code.SetText(strings.Repeat("line\n", 60) + "the needle in code\n" + strings.Repeat("line\n", 60))
	th := New(true, NewShaper(), Accent{})
	if texts {
		ct.list.Texts = func(i int) []Findable {
			switch i {
			case 300:
				return []Findable{&ct.code}
			case 350:
				return []Findable{ct.rows[i].Says(chatText(i)), ct.more.Says(chatMore)}
			}
			return []Findable{ct.rows[i].Says(chatText(i))}
		}
	}
	ct.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		ct.drawn = map[int]bool{}
		gtx.Constraints.Min = gtx.Constraints.Max
		th.Scroll(gtx, &ct.list, len(ct.rows), func(gtx layout.Context, i int) layout.Dimensions {
			ct.drawn[i] = true
			gtx.Constraints.Min.Y = 0
			if i == 300 {
				return th.Code(gtx, "a.go", &ct.code)
			}
			d := layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.Selectable(gtx, &ct.rows[i], th.Text(Body, th.Fg1, chatText(i)))
			})
			if i == 350 {
				off := op.Offset(image.Pt(10, d.Size.Y)).Push(gtx.Ops)
				d.Size.Y += th.Selectable(gtx, &ct.more, th.Text(Body, th.Fg1, chatMore)).Size.Y
				off.Pop()
			}
			return d
		})
		offsetBy(gtx, image.Pt(700, 560), func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return th.Button(gtx, &ct.other, Standard, "", "Other")
		})
		th.Find(gtx, &ct.f)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}}
	ct.settle()
	return ct
}

func (s *window) settle() {
	for range 12 {
		s.frame()
	}
}

func (s *window) shortcut(name key.Name, mods key.Modifiers) {
	s.r.Queue(key.Event{Name: name, Modifiers: mods, State: key.Press})
	s.settle()
}

// searches opens the Find of a window and types text over what is there.
func (s *window) searches(f *Find, text string) {
	s.shortcut("F", key.ModShortcut)
	s.r.Queue(key.EditEvent{Range: key.Range{End: f.field.Editor.Len()}, Text: text})
	s.settle()
}

// With Texts it finds in rows that are not in view, in their order, goes there, and Esc
// selects it.
func TestFindRows(t *testing.T) {
	ct := newChatTest(true)
	ct.searches(&ct.f, "needle")
	if ct.f.of != 5 {
		t.Fatalf("it finds %d, want 5", ct.f.of)
	}
	view := image.Rect(0, 0, 800, 600)
	for n, row := range []int{50, 150, 250, 300, 350, 50} {
		if ct.f.n != n%5+1 || !ct.drawn[row] {
			t.Errorf("number %d is %d, and row %d is laid out: %v", n+1, ct.f.n, row, ct.drawn[row])
		}
		gtx := layout.Context{Source: ct.r.Source(), Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		if r, there := ct.f.at.box(gtx, ct.f.from, ct.f.to); !there || !r.In(view) || r.Min.Y < 50 {
			t.Errorf("number %d is at %v: %v", n+1, r, there)
		}
		ct.shortcut(key.NameReturn, 0)
	}
	ct.shortcut(key.NameReturn, key.ModShift)
	ct.shortcut(key.NameReturn, key.ModShift)
	ct.shortcut(key.NameEscape, 0)
	if got := ct.copied(); got != "needle" || !ct.r.Source().Focused(&ct.rows[350].Selectable) {
		t.Errorf("Esc at the last one, and %q was copied from row 350: %v", got, ct.r.Source().Focused(&ct.rows[350].Selectable))
	}

	ct = newChatTest(true)
	ct.searches(&ct.f, "row 350")
	if ct.f.of != 2 || ct.f.at != Findable(&ct.rows[350]) {
		t.Errorf("of two texts in a row it is at %T, one of %d", ct.f.at, ct.f.of)
	}
	ct.shortcut(key.NameReturn, 0)
	if ct.f.at != Findable(&ct.more) {
		t.Error("the second text of the row does not come second")
	}
	ct.searches(&ct.f, "row 35") // it stays at that one, as it has this too
	ct.shortcut(key.NameReturn, 0)
	if ct.f.n != 4 || ct.f.at != Findable(&ct.rows[351]) {
		t.Errorf("number %d is in %q, and row 351 comes after both texts of row 350", ct.f.n, ct.f.at.(*Selectable).text)
	}

	ct = newChatTest(false)
	ct.searches(&ct.f, "needle")
	if ct.f.of != 0 {
		t.Errorf("without Texts it finds %d in rows that are not in view", ct.f.of)
	}
}

// When the app says a text that it does not lay out, it gives up, and does not ask for
// frames for ever. The person can scroll away from one, too.
func TestFindGivesUp(t *testing.T) {
	ct := newChatTest(true)
	ghost := new(Selectable)
	texts := ct.list.Texts
	ct.list.Texts = func(i int) []Findable {
		if i == 200 {
			return []Findable{ghost.Says("a ghost")}
		}
		return texts(i)
	}
	ct.searches(&ct.f, "ghost")
	ct.settle()
	if ct.f.of != 1 || ct.f.moved {
		t.Errorf("it finds %d, and still looks for it: %v", ct.f.of, ct.f.moved)
	}
	ct.shortcut(key.NameEscape, 0)
	ct.r.Source().Execute(key.FocusCmd{Tag: &ct.other})
	ct.settle()
	ct.searches(&ct.f, "needle")
	ct.list.ScrollTo(200)
	ct.settle()
	if ct.drawn[50] {
		t.Error("it holds the list where it is")
	}
	ct.shortcut(key.NameEscape, 0)
	ct.list.ScrollTo(50)
	ct.settle()
	if !ct.r.Source().Focused(&ct.other) {
		t.Errorf("after Esc away from it, the keys do not go back, but are at %T", ct.r.Source().Focus())
	}
}

// In a file it goes to the line, also far down, and selects it with Esc.
func TestFindCode(t *testing.T) {
	c := &Code{Numbers: true}
	c.SetText("func first() {}\n" + strings.Repeat("\tx := 1 // đường\n", 3000) + "func Last() {}")
	th, f := New(true, NewShaper(), Accent{}), new(Find)
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		th.CodeView(gtx, c)
		th.Find(gtx, f)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}}
	s.settle()
	s.searches(f, "FUNC")
	if f.of != 2 || f.n != 1 || c.list.Position.First != 0 {
		t.Errorf("it is at %d of %d, and scrolled to line %d", f.n, f.of, c.list.Position.First)
	}
	s.shortcut(key.NameReturn, 0)
	gtx := layout.Context{Source: s.r.Source()}
	r, there := c.box(gtx, f.from, f.to)
	if f.n != 2 || !there || !r.In(image.Rect(0, 0, 800, 600)) {
		t.Errorf("the last one is at %v: %v", r, there)
	}
	c.list.ScrollTo(2950)
	c.list.Position.Offset = 15 // of a line that is 20 high
	s.settle()
	if r, there = c.box(gtx, f.from, f.to); there {
		t.Errorf("it is at %v, and its line is not in view", r)
	}
	c.list.ScrollTo(0)
	c.list.Position.Offset = 15
	s.settle()
	r, there = c.box(gtx, 0, len("func"))
	if at := c.at(layout.FPt(r.Min.Add(r.Max).Div(2))); !there || at > len("func") || c.list.Position.Offset != 15 {
		t.Errorf("in the middle of %v is the text at %d, scrolled by %d", r, at, c.list.Position.Offset)
	}
	s.shortcut(key.NameEscape, 0)
	if got := s.copied(); got != "func" || c.lo != strings.LastIndex(c.text, "func") {
		t.Errorf("Esc selects %q at %d", got, c.lo)
	}
	s.searches(f, "duong")
	if f.of != 3000 {
		t.Errorf("without accents it finds %d", f.of)
	}
	s.shortcut(key.NameEscape, 0)
	if got := s.copied(); got != "đường" {
		t.Errorf("Esc selects %q", got)
	}
}

// A frame of a large file with nothing typed and with 100,000 found, and what each typed
// letter costs before that.
func BenchmarkFindCode(b *testing.B) {
	c, th, f := new(Code), New(true, NewShaper(), Accent{}), new(Find)
	c.SetText(strings.Repeat("\tif err != nil { return err }\n", 50000))
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		th.CodeView(gtx, c)
		th.Find(gtx, f)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}}
	for _, what := range []string{"", "err"} {
		b.Run("finds "+what, func(b *testing.B) {
			s.searches(f, what)
			for b.Loop() {
				s.frame()
			}
		})
	}
	b.Run("a letter", func(b *testing.B) {
		for b.Loop() {
			occurs(c.text, "err", true)
		}
	})
}
