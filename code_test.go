package rime

import (
	"fmt"
	"image"
	"image/color"
	"math"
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
)

// codeBench is a CodeView 400 wide, with room for 9 rows, and what a mouse and
// keys do to it.
type codeBench struct {
	th   *Theme
	c    *Code
	r    input.Router
	now  time.Time
	at   time.Duration
	cell float32 // the width of a character
}

func newCodeBench(text string) *codeBench {
	b := &codeBench{th: New(true, NewShaper(), Accent{}), c: &Code{Numbers: true}, now: time.Unix(1000, 0)}
	b.c.SetText(text)
	l := b.th.Text(List, b.th.Fg1, strings.Repeat("0", 100))
	l.Font = b.th.Mono
	b.cell = float32(l.Layout(layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(1e6, 100)}}).Size.X) / 100
	b.frame()
	return b
}

func (b *codeBench) frame() {
	b.now = b.now.Add(20 * time.Millisecond)
	ops := new(op.Ops)
	b.th.CodeView(layout.Context{Ops: ops, Now: b.now, Source: b.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, 2*int(SpaceMNudge)+9*int(codeHeight)))}, b.c)
	b.r.Frame(ops)
}

// spot is the left edge of a character: row and col from 0, on the grid of
// a fixed-width font. A col of -1 is on the row's number.
func (b *codeBench) spot(row, col int) f32.Point {
	digits := len(fmt.Sprint(len(b.c.lines)))
	left := 2*float32(SpaceL) + float32(math.Ceil(float64(b.cell)*float64(digits)))
	y := float32(SpaceMNudge) + float32(codeHeight)*(float32(row)+.5)
	if col < 0 {
		return f32.Pt(float32(SpaceL)+2, y)
	}
	return f32.Pt(left+b.cell*float32(col)+3, y)
}

func (b *codeBench) send(k pointer.Kind, at f32.Point, mods key.Modifiers) {
	btn := pointer.ButtonPrimary
	if k == pointer.Release {
		btn = 0
	}
	b.at += 50 * time.Millisecond
	b.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: btn, Position: at, Modifiers: mods, Time: b.at})
	b.frame()
}

func (b *codeBench) click(at f32.Point, times int, mods key.Modifiers) {
	b.at += time.Second
	for range times {
		b.send(pointer.Press, at, mods)
		b.send(pointer.Release, at, mods)
	}
}

func (b *codeBench) dragTo(from, to f32.Point) {
	b.at += time.Second
	b.send(pointer.Press, from, 0)
	b.send(pointer.Move, to, 0)
	b.send(pointer.Release, to, 0)
}

func (b *codeBench) key(n key.Name, mods key.Modifiers) {
	b.r.Queue(key.Event{Name: n, Modifiers: mods, State: key.Press})
	b.frame()
	b.frame()
}

func TestCodeSelect(t *testing.T) {
	const src = "func add(a, b int) int {\n\treturn a_1 + b\n}\n\nvar last = 1"
	long := strings.Repeat("abcdefghi ", 12) // three rows
	for _, tc := range []struct {
		name, text string
		do         func(b *codeBench)
		want       string
	}{
		{"drag", src, func(b *codeBench) { b.dragTo(b.spot(0, 5), b.spot(0, 8)) }, "add"},
		{"drag over lines", src, func(b *codeBench) { b.dragTo(b.spot(0, 23), b.spot(2, 1)) }, "{\n\treturn a_1 + b\n}"},
		{"drag back", src, func(b *codeBench) { b.dragTo(b.spot(0, 8), b.spot(0, 5)) }, "add"},
		{"past the end of a line", src, func(b *codeBench) { b.dragTo(b.spot(2, 0), b.spot(2, 30)) }, "}"},
		{"under the last line", src, func(b *codeBench) { b.dragTo(b.spot(4, 11), b.spot(8, 30)) }, "1"},
		{"a click selects nothing", src, func(b *codeBench) { b.dragTo(b.spot(0, 0), b.spot(1, 9)); b.click(b.spot(0, 3), 1, 0) }, ""},
		{"a tab is four wide", src, func(b *codeBench) { b.dragTo(b.spot(1, 4), b.spot(1, 10)) }, "return"},
		{"double-click", src, func(b *codeBench) { b.click(b.spot(1, 12), 2, 0) }, "a_1"},
		{"double-click on a sign", src, func(b *codeBench) { b.click(b.spot(0, 8), 2, 0) }, "("},
		{"double-click on an empty line", src, func(b *codeBench) { b.click(b.spot(3, 4), 2, 0) }, ""},
		{"double-click on a tab", src, func(b *codeBench) { b.click(b.spot(1, 2), 2, 0) }, "\t"},
		{"double-click and drag", src, func(b *codeBench) {
			b.click(b.spot(0, 6), 1, 0)
			b.send(pointer.Press, b.spot(0, 6), 0)
			b.send(pointer.Move, b.spot(0, 15), 0)
		}, "add(a, b int"},
		{"triple-click", src, func(b *codeBench) { b.click(b.spot(2, 0), 3, 0) }, "}\n"},
		{"triple-click on the last line", src, func(b *codeBench) { b.click(b.spot(4, 2), 3, 0) }, "var last = 1"},
		{"shift-click", src, func(b *codeBench) { b.click(b.spot(0, 0), 1, 0); b.click(b.spot(0, 4), 1, key.ModShift) }, "func"},
		{"a number", src, func(b *codeBench) { b.click(b.spot(1, -1), 1, 0) }, "\treturn a_1 + b\n"},
		{"numbers", src, func(b *codeBench) { b.dragTo(b.spot(1, -1), b.spot(2, -1)) }, "\treturn a_1 + b\n}\n"},
		{"all", src, func(b *codeBench) { b.click(b.spot(0, 0), 1, 0); b.key("A", key.ModShortcut) }, src},
		{"no keys without a click", src, func(b *codeBench) { b.key("A", key.ModShortcut) }, ""},
		{"a wrapped line is one line", long + "\nz", func(b *codeBench) { b.click(b.spot(1, 3), 3, 0) }, long + "\n"},
		{"Windows line ends", "a\r\nbc\r\n", func(b *codeBench) { b.dragTo(b.spot(0, 0), b.spot(1, 1)) }, "a\r\nb"},
		{"other scripts", "日本 = 1\nñandú 🙂", func(b *codeBench) { b.click(b.spot(0, 0), 2, 0) }, "日本"},
		{"broken text", "a\xff\xfeb", func(b *codeBench) { b.click(b.spot(0, 0), 3, 0) }, "a\xff\xfeb"},
		{"no text", "", func(b *codeBench) { b.dragTo(b.spot(0, 0), b.spot(3, 9)) }, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newCodeBench(tc.text)
			tc.do(b)
			if got := b.c.Selected(); got != tc.want {
				t.Fatalf("selected %q, not %q", got, tc.want)
			}
		})
	}
}

func TestCodeCopy(t *testing.T) {
	b := newCodeBench("one two\nthree")
	b.click(b.spot(0, 5), 2, 0)
	b.key("C", key.ModShortcut)
	mime, got, ok := b.r.WriteClipboard()
	if !ok || mime != "application/text" || string(got) != "two" {
		t.Fatalf("copied %q as %q, %v", got, mime, ok)
	}
}

// A long file lays out what is in view, and scrolls by keys and by a drag
// held past the edge.
func TestCodeLong(t *testing.T) {
	b := newCodeBench(strings.Repeat("some code here\n", 20000))
	if n := len(b.c.laid); n > 15 {
		t.Fatalf("laid out %d lines", n)
	}
	b.click(b.spot(0, 0), 1, 0)
	for _, tc := range []struct {
		key   key.Name
		first int
	}{{key.NameDownArrow, 0}, {key.NamePageDown, 9}, {key.NamePageUp, 0}, {key.NameEnd, 19991}, {key.NameHome, 0}} {
		b.key(tc.key, 0)
		for range 25 { // it glides there
			b.frame()
		}
		if got := b.c.list.Position.First; got < tc.first || got > tc.first+1 {
			t.Fatalf("%s: the first line in view is %d, not %d", tc.key, got, tc.first)
		}
	}
	b.at += time.Second
	b.send(pointer.Press, b.spot(0, 0), 0)
	b.send(pointer.Move, f32.Pt(60, b.spot(14, 0).Y), 0)
	for range 50 { // a second
		b.frame()
	}
	lines := strings.Count(b.c.Selected(), "\n")
	if lines < 30 || lines > 80 {
		t.Fatalf("a drag held under the view for a second selected %d lines", lines)
	}
}

// Of a line too long to show, the rest is still copied.
func TestCodeLongLine(t *testing.T) {
	text := strings.Repeat("é", codeMost) + "\nnext"
	b := newCodeBench(text)
	b.click(b.spot(0, 0), 3, 0)
	if got := b.c.Selected(); got != text[:len(text)-4] {
		t.Fatalf("selected %d bytes of %d", len(got), len(text)-4)
	}
	rows := b.c.rows(0)
	if last := rows[len(rows)-1]; last.to != len(text)-5 || last.start() > codeMost {
		t.Fatalf("the last row is %d to %d", last.start(), last.to)
	}
}

// A line of a minified file shows to its end. Anywhere in it, it looks as its rows
// do as lines of their own.
func TestCodeLongLineShows(t *testing.T) {
	size := image.Pt(400, 2*int(SpaceMNudge)+9*int(codeHeight))
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip(err)
	}
	defer w.Release()
	item, kinds := `{"id":12,"name":"Item","on":true},`, []CodeToken{{1, CodePlain}, {4, CodeTag}, {1, CodePlain}, {2, CodeConstant}, {1, CodePlain}, {6, CodeTag}, {1, CodePlain}, {6, CodeString}, {12, CodePlain}}
	text := strings.Repeat(item, 1500) // 51,000 bytes
	one := newCodeBench(text)
	one.c.Colors = [][]CodeToken{slices.Repeat(kinds, 1500)}
	rows := one.c.rows(0)
	if last := rows[len(rows)-1]; last.to != len(text) || last.start() < len(text)-100 {
		t.Fatalf("the last of %d rows is %d to %d, of %d bytes", len(rows), last.start(), last.to, len(text))
	}
	var lines []string
	var colors [][]CodeToken
	for _, r := range rows {
		lines = append(lines, text[r.start():r.to])
		var line []CodeToken
		at := 0
		for _, k := range one.c.Colors[0] {
			if n := min(at+k.Len, r.to) - max(at, r.start()); n > 0 {
				line = append(line, CodeToken{n, k.Kind})
			}
			at += k.Len
		}
		colors = append(colors, line)
	}
	many := newCodeBench(strings.Join(lines, "\n"))
	many.c.Colors = colors
	draw := func(b *codeBench, row int) []byte {
		b.c.Numbers = false
		if b == one {
			b.c.list.Position = layout.Position{BeforeEnd: true, Offset: row*b.c.look.height + 5}
		} else {
			b.c.list.Position = layout.Position{BeforeEnd: true, First: row, Offset: 5}
			if row > 0 { // the first line has room over it
				b.c.list.Position = layout.Position{BeforeEnd: true, First: row, Offset: 5 - b.c.look.end}
			}
		}
		ops := new(op.Ops)
		paint.Fill(ops, b.th.Bg1)
		b.th.CodeView(layout.Context{Ops: ops, Now: b.now, Source: b.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}, b.c)
		if err := w.Frame(ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img.Pix[:len(img.Pix)/9*8] // the bar at the side is the same too
	}
	for _, row := range []int{0, 1, 300, len(rows) - 12} {
		if !slices.Equal(draw(one, row), draw(many, row)) {
			t.Errorf("scrolled to row %d of %d, it looks different", row, len(rows))
		}
	}
	one.click(one.spot(0, 0), 1, 0)
	for _, tc := range []struct {
		key  key.Name
		want bool // whether the last row is in view
	}{{key.NameHome, false}, {key.NameEnd, true}, {key.NameHome, false}} {
		one.key(tc.key, 0)
		for range 40 {
			one.frame()
		}
		p := one.c.list.Position
		if got := p.OffsetLast == 0; got != tc.want || !got && p.Offset != 0 {
			t.Errorf("after %s, the text is scrolled by %d with %d under the view", tc.key, p.Offset, -p.OffsetLast)
		}
	}
}

// Colors of another text, or too few, change nothing but the colors.
func TestCodeColors(t *testing.T) {
	for _, colors := range [][][]CodeToken{nil, {{}}, {{{Len: 400, Kind: CodeString}}}, {{{Len: 1, Kind: 200}}, {{Len: 0}, {Len: 1, Kind: CodeType}}, nil, nil, nil}} {
		b := newCodeBench("héllo\nyou")
		b.c.Colors = colors
		b.frame()
		b.click(b.spot(0, 0), 3, 0)
		if got := b.c.Selected(); got != "héllo\n" {
			t.Errorf("%v: selected %q", colors, got)
		}
	}
}

func TestCodeContrast(t *testing.T) {
	light := func(c color.NRGBA) float64 {
		f := func(v uint8) float64 {
			if x := float64(v) / 255; x > .04045 {
				return math.Pow((x+.055)/1.055, 2.4)
			} else {
				return x / 12.92
			}
		}
		return .2126*f(c.R) + .7152*f(c.G) + .0722*f(c.B)
	}
	for _, dark := range []bool{true, false} {
		th := New(dark, NewShaper(), Accent{})
		for k := range codeKinds {
			a, b := light(th.codeColor(k)), light(th.Nav)
			if r := (max(a, b) + .05) / (min(a, b) + .05); r < 5 {
				t.Errorf("dark %v: kind %d has a contrast of %.1f", dark, k, r)
			}
		}
	}
}

func BenchmarkCodeView(b *testing.B) {
	c := newCodeBench(strings.Repeat("\tif x := find(name); x != nil { return x }\n", 20000))
	for b.Loop() {
		c.frame()
	}
}

func BenchmarkCodeLongLine(b *testing.B) {
	c := newCodeBench(strings.Repeat(`{"id":12,"name":"Item","on":true},`, codeMost/34))
	for b.Loop() {
		c.frame()
	}
}

// The focus ring runs along the corner of what a CodeView fills: all of it is
// inside, and nothing of the corner is left outside of it.
func TestCodeRingFits(t *testing.T) {
	defer SetGap(picked.gap)
	for _, tc := range []struct {
		name string
		pane bool
		gap  PaneGap
		r    func() unit.Dp
	}{
		{"card", false, "wide", func() unit.Dp { return RadiusL }},
		{"pane", true, "wide", func() unit.Dp { return RadiusX }},
		{"pane with no gap around", true, "none", func() unit.Dp { return 0 }},
	} {
		SetGap(tc.gap)
		size := image.Pt(400, 200)
		w, err := headless.NewWindow(size.X, size.Y)
		if err != nil {
			t.Skip(err)
		}
		b := newCodeBench("")
		b.c.Numbers, b.c.Pane = false, tc.pane
		draw := func(body func(gtx layout.Context)) *image.RGBA {
			ops := new(op.Ops)
			paint.Fill(ops, black)
			body(layout.Context{Ops: ops, Now: b.now, Source: b.r.Source(), Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Constraints: layout.Exact(size)})
			b.r.Frame(ops)
			img := image.NewRGBA(image.Rectangle{Max: size})
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			return img
		}
		box := draw(func(gtx layout.Context) { Fill(gtx, size, tc.r(), white) })
		draw(func(gtx layout.Context) { gtx.Execute(key.FocusCmd{Tag: b.c}); b.th.CodeView(gtx, b.c) })
		ring := draw(func(gtx layout.Context) { b.th.CodeView(gtx, b.c) })
		in := false
		for i := range 60 { // from the corner inward
			filled, ringed := box.RGBAAt(i, i).R, ring.RGBAAt(i, i) != color.RGBA{A: 255}
			if filled == 0 && ringed {
				t.Errorf("%s: the ring is outside, %d px from the corner", tc.name, i)
			}
			if filled == 255 && !in {
				in = true
				if !ringed {
					t.Errorf("%s: no ring at the edge, %d px from the corner", tc.name, i)
				}
			}
		}
		w.Release()
	}
}
