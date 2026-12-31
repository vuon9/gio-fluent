package rime

import (
	"image"
	"io"
	"strings"
	"testing"
	"time"
	"unicode"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/key"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// codeTest is a window with a CodeField in a form.
type codeTest struct {
	*window
	c          CodeField
	send       widget.Clickable
	done, sent int
	pasted     string
}

func newCodeTest(c CodeField) *codeTest {
	ct := &codeTest{c: c}
	th := New(true, NewShaper(), Accent{})
	ct.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if sent, _ := (Form{&ct.c.Field}).Sent(gtx, &ct.send); sent {
			ct.sent++
		}
		d, done := th.CodeField(gtx, &ct.c)
		if done {
			ct.done++
		}
		return d
	}}
	ct.frame()
	ct.r.Source().Execute(key.FocusCmd{Tag: &ct.c.Editor})
	ct.frame()
	ct.frame()
	return ct
}

func (ct *codeTest) typed(text string) {
	for _, r := range text {
		a, b := ct.c.Editor.Selection()
		a, b = min(a, b), max(a, b)
		ct.r.Queue(key.EditEvent{Range: key.Range{Start: a, End: b}, Text: string(r)}, key.SelectionEvent{Start: a + 1, End: a + 1}) // as the window does
		ct.frame()
		ct.frame()
	}
}

func (ct *codeTest) paste(text string) {
	ct.r.Queue(key.Event{Name: "V", Modifiers: key.ModShortcut, State: key.Press})
	ct.frame()
	if !ct.r.ClipboardRequested() {
		return
	}
	ct.r.Queue(transfer.DataEvent{Type: "application/text", Open: func() io.ReadCloser { return io.NopCloser(strings.NewReader(text)) }})
	ct.frame()
	ct.frame()
}

type pasted string

type atOnce string // in one edit, as from an input method

func TestCodeField(t *testing.T) {
	const (
		left, right, home, end = key.NameLeftArrow, key.NameRightArrow, key.NameHome, key.NameEnd
		back, del, enter       = key.NameDeleteBackward, key.NameDeleteForward, key.NameReturn
	)
	six, letters := CodeField{}, CodeField{Letters: true, Long: 4}
	for _, tt := range []struct {
		id   string
		c    CodeField
		do   []any // typed text, pasted text, keys
		want string
		at   int
		done int
	}{
		{"typed", six, []any{"123"}, "123", 3, 0},
		{"typed to the end", six, []any{"123456"}, "123456", 5, 1},
		{"a letter is not taken", six, []any{"1a2"}, "12", 2, 0},
		{"pasted", six, []any{pasted("123456")}, "123456", 5, 1},
		{"pasted with a space and a line", six, []any{pasted(" 123-456\n")}, "123456", 5, 1},
		{"pasted, too long", six, []any{pasted("1234567890")}, "123456", 5, 1},
		{"pasted over a started one", six, []any{"99", pasted("123456")}, "123456", 5, 1},
		{"a part of it pasted", six, []any{"12", pasted("34")}, "1234", 4, 0},
		{"the same pasted again", six, []any{pasted("123456"), pasted("123456")}, "123456", 5, 2},
		{"typed over", six, []any{"123456", home, "9"}, "923456", 1, 1},
		{"a letter typed over a digit", six, []any{"123456", home, "a"}, "123456", 0, 1},
		{"typed over the last", six, []any{"123456", "9"}, "123459", 5, 1},
		{"Backspace", six, []any{"123", back, back}, "1", 1, 0},
		{"Backspace when it is full", six, []any{"123456", back}, "12345", 5, 1},
		{"Delete in the middle", six, []any{"1234", left, left, del}, "124", 2, 0},
		{"Left stops at the first", six, []any{"12", left, left, left, left}, "12", 0, 0},
		{"Right stops at the first empty one", six, []any{"12", home, right, right, right, right}, "12", 2, 0},
		{"End", six, []any{"12", home, end}, "12", 2, 0},
		{"full again after a change", six, []any{"123456", back, "7"}, "123457", 5, 2},
		{"several at once, not all of them good", six, []any{"99", home, atOnce("1x2")}, "129", 2, 0},
		{"letters", letters, []any{"a7bX"}, "A7BX", 3, 1},
		{"letters pasted", letters, []any{pasted("a7-bx")}, "A7BX", 3, 1},
	} {
		t.Run(tt.id, func(t *testing.T) {
			ct := newCodeTest(tt.c)
			for _, x := range tt.do {
				switch x := x.(type) {
				case string:
					ct.typed(x)
				case pasted:
					ct.paste(string(x))
				case atOnce:
					a, b := ct.c.Editor.Selection()
					end := min(a, b) + len(x)
					ct.r.Queue(key.EditEvent{Range: key.Range{Start: min(a, b), End: max(a, b)}, Text: string(x)}, key.SelectionEvent{Start: end, End: end})
					ct.frame()
				case key.Name:
					ct.keys(x)
				}
			}
			if ct.c.Text() != tt.want || ct.c.at != tt.at || ct.done != tt.done {
				t.Errorf("%q, in box %d, complete %d times; want %q, %d, %d", ct.c.Text(), ct.c.at, ct.done, tt.want, tt.at, tt.done)
			}
		})
	}
}

// Char is an own rule, and Refused says what a code cannot have.
func TestCodeFieldRefused(t *testing.T) {
	hex := func(r rune) rune {
		if strings.ContainsRune("0123456789abcdef", unicode.ToLower(r)) {
			return unicode.ToLower(r)
		}
		return -1
	}
	for _, tt := range []struct {
		id      string
		c       CodeField
		do      []any
		want    string
		refused string // in all frames
	}{
		{"a letter", CodeField{}, []any{"1a2"}, "12", "a"},
		{"over a digit", CodeField{}, []any{"123456", key.NameHome, "x"}, "123456", "x"},
		{"none", CodeField{}, []any{"12"}, "12", ""},
		{"spaces and dashes are fine", CodeField{}, []any{"1 2-3", pasted("4 5")}, "12345", ""},
		{"a paste with some", CodeField{}, []any{pasted("12ab")}, "12", "ab"},
		{"a text with the whole code", CodeField{}, []any{pasted("Code: 123456")}, "123456", ""},
		{"letters, one with an accent", CodeField{Letters: true}, []any{"aé1"}, "A1", "é"},
		{"an own rule changes it", CodeField{Char: hex}, []any{"1Fa"}, "1fa", ""},
		{"and refuses", CodeField{Char: hex}, []any{"1g", pasted("Cz")}, "1c", "gz"},
		{"but only ASCII", CodeField{Char: func(r rune) rune { return r }}, []any{"é!"}, "!", "é"},
	} {
		ct := newCodeTest(tt.c)
		refused, w := "", ct.w
		ct.w = func(gtx layout.Context) layout.Dimensions {
			d := w(gtx)
			refused += ct.c.Refused
			return d
		}
		for _, x := range tt.do {
			switch x := x.(type) {
			case string:
				ct.typed(x)
			case pasted:
				ct.paste(string(x))
			case key.Name:
				ct.keys(x)
			}
		}
		if ct.c.Text() != tt.want || refused != tt.refused {
			t.Errorf("%s: %q, refused %q; want %q and %q", tt.id, ct.c.Text(), refused, tt.want, tt.refused)
		}
	}
}

// codeBox is how large a box is.
func codeBox() (w, h float32) {
	h = float32(ControlHeight + SpaceM)
	return h - float32(SpaceSNudge), h
}

// A click goes to its box, or to the first that is empty.
func TestCodeFieldClick(t *testing.T) {
	ct := newCodeTest(CodeField{Group: 3})
	ct.typed("1234")
	for box, want := range map[int]int{1: 1, 3: 3, 5: 4} {
		w, h := codeBox()
		x := float32(box)*(w+float32(SpaceS)) + w/2
		if box >= 3 {
			x += float32(SpaceXL - SpaceS)
		}
		ct.press(f32.Pt(x, h/2))
		if ct.c.at != want || !ct.r.Source().Focused(&ct.c.Editor) {
			t.Errorf("a click in box %d went to %d, want %d", box, ct.c.at, want)
		}
	}
}

// A form asks for all of the code.
func TestCodeFieldForm(t *testing.T) {
	for text, want := range map[string]string{"": "This is needed.", "123": "Enter all 6 characters.", "123456": ""} {
		ct := newCodeTest(CodeField{Field: Field{Required: true}})
		ct.typed(text)
		ct.keys(key.NameReturn)
		if ct.c.Err != want || (ct.sent == 1) != (want == "") {
			t.Errorf("%q: %q, sent %d times; want %q", text, ct.c.Err, ct.sent, want)
		}
	}
}

// A hidden code is nowhere to read, and does not copy or cut.
func TestCodeFieldHidden(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		ct := newCodeTest(CodeField{Field: Field{Password: hidden}})
		ct.typed("987654")
		read := ""
		for _, n := range ct.r.AppendSemantics(nil) {
			if strings.ContainsAny(n.Desc.Label+n.Desc.Description, "987654") {
				read = n.Desc.Label + n.Desc.Description
			}
		}
		if (read == "") != hidden {
			t.Errorf("hidden %v: it says %q", hidden, read)
		}
		for _, name := range []key.Name{"C", "X"} {
			ct.keys(key.NameHome)
			ct.r.Queue(key.Event{Name: name, Modifiers: key.ModShortcut, State: key.Press})
			ct.frame()
			want, left := "987654", "987654"
			if hidden {
				want = ""
			} else if name == "X" {
				left = ""
			}
			if _, got, _ := ct.r.WriteClipboard(); string(got) != want || ct.c.Text() != left {
				t.Errorf("hidden %v, %s: it copies %q and leaves %q, want %q and %q", hidden, name, got, ct.c.Text(), want, left)
			}
		}
		if ct.c.Password != hidden {
			t.Errorf("hidden %v: Password is %v after a frame", hidden, ct.c.Password)
		}
	}
}

// With an error all boxes are red, but for the one with the keys.
func TestCodeFieldErrorColors(t *testing.T) {
	ct := newCodeTest(CodeField{Field: Field{Err: "That is not the code."}})
	w, err := headless.NewWindow(300, 60)
	if err != nil {
		t.Skip(err)
	}
	defer w.Release()
	ct.c.Editor.SetText("123456")
	ct.keys(key.NameHome, key.NameRightArrow)
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Now: time.Unix(100, 0), Source: ct.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 60))}
	ct.th.codeBoxes(gtx, &ct.c, false)
	if err := w.Frame(ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 300, 60))
	if err := w.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	wide, high := codeBox()
	for box := range 6 {
		want := ct.th.Danger
		if box == 1 {
			want = ct.th.BrandFg
		}
		if got := img.RGBAAt(box*int(wide+float32(SpaceS)), int(high/2)); !near(got, want) {
			t.Errorf("the border of box %d is %v, want %v", box, got, want)
		}
	}
}
