package rime

import (
	"slices"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/layout"
)

func TestBlocks(t *testing.T) {
	for _, tt := range []struct {
		id, text string
		want     [][2]int // the first and the last line of each
	}{
		{"go", "func a() {\n\tif b {\n\t\tc()\n\t}\n}\n\nvar d int", [][2]int{{0, 3}, {1, 2}}},
		{"python, where empty lines end a block", "def a():\n    b()\n\n    c()\n\n\ndef d():\n    pass\n", [][2]int{{0, 3}, {6, 7}}},
		{"tabs and spaces", "a\n\tb\n    c\n\t\td", [][2]int{{0, 3}, {2, 3}}},
		{"all further in", "  a\n    b\nc", [][2]int{{0, 1}}},
		{"flat", "a\nb\nc", nil},
		{"nothing", "", nil},
	} {
		t.Run(tt.id, func(t *testing.T) {
			var got [][2]int
			for i, last := range blocks(strings.Split(tt.text, "\n")) {
				if last > i {
					got = append(got, [2]int{i, last})
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// shows is the lines in view, but for the empty ones.
func (b *codeBench) shows() string {
	var out []string
	for _, n := range b.r.AppendSemantics(nil) {
		if l := n.Desc.Label; l != "" && slices.Contains(b.c.lines, l) {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return strings.Join(out, "|")
}

func (b *codeBench) press(t *testing.T, label string) {
	t.Helper()
	for _, n := range b.r.AppendSemantics(nil) {
		if n.Desc.Label == label {
			r := n.Desc.Bounds
			b.click(layout.FPt(r.Min.Add(r.Max).Div(2)), 1, 0)
			return
		}
	}
	t.Fatalf("nothing says %q", label)
}

// A block closes to its first line and opens again, by the mouse and by the keys. What
// is hidden is still in the text, to select, to copy and to find.
func TestCodeFold(t *testing.T) {
	const src = "func a() {\n\tif b {\n\t\tc()\n\t}\n}\n\nfunc d() {\n\te()\n}"
	const all, first = "func a() {|if b {|c()|}|}|func d() {|e()|}", "func a() {|}|func d() {|e()|}"
	left, right := key.NameLeftArrow, key.NameRightArrow
	text := func(b *codeBench, row, col int) f32.Point { // in the code, which starts after the arrows
		p := b.spot(row, col)
		p.X += float32(icon16 + 2*SpaceS - SpaceL)
		return p
	}
	for _, tt := range []struct {
		id              string
		do              func(t *testing.T, b *codeBench)
		shows, selected string
	}{
		{id: "the arrow closes it", do: func(t *testing.T, b *codeBench) { b.press(t, "Close lines 2 to 4") }, shows: first},
		{id: "and opens it", do: func(t *testing.T, b *codeBench) { b.press(t, "Close lines 2 to 4"); b.press(t, "Open lines 2 to 4") }, shows: all},
		{id: "the … opens it too", do: func(t *testing.T, b *codeBench) { b.press(t, "Close lines 2 to 4"); b.click(text(b, 0, 11), 1, 0) }, shows: all},
		{id: "one inside stays closed", do: func(t *testing.T, b *codeBench) {
			b.press(t, "Close lines 3 to 3")
			b.press(t, "Close lines 2 to 4")
			b.press(t, "Open lines 2 to 4")
		}, shows: "func a() {|if b {|}|}|func d() {|e()|}"},
		{id: "the last one", do: func(t *testing.T, b *codeBench) { b.press(t, "Close lines 8 to 8") }, shows: "func a() {|if b {|c()|}|}|func d() {|}"},
		{id: "Left closes the first in view", do: func(t *testing.T, b *codeBench) { b.c.keys(b); b.key(left, 0) }, shows: first},
		{id: "and then the next", do: func(t *testing.T, b *codeBench) { b.c.keys(b); b.key(left, 0); b.key(left, 0) }, shows: "func a() {|}|func d() {|}"},
		{id: "Right opens it", do: func(t *testing.T, b *codeBench) { b.c.keys(b); b.key(left, 0); b.key(right, 0) }, shows: all},
		{id: "Left closes the one around a click", do: func(t *testing.T, b *codeBench) { b.click(text(b, 2, 9), 1, 0); b.key(left, 0) }, shows: "func a() {|if b {|}|}|func d() {|e()|}"},
		{id: "and then the one around that", do: func(t *testing.T, b *codeBench) { b.click(text(b, 2, 9), 1, 0); b.key(left, 0); b.key(left, 0) }, shows: first},
		{id: "a drag over it", do: func(t *testing.T, b *codeBench) {
			b.press(t, "Close lines 2 to 4")
			b.dragTo(text(b, 0, 0), text(b, 1, 1))
		},
			shows: first, selected: "func a() {\n\tif b {\n\t\tc()\n\t}\n}"},
		{id: "its number", do: func(t *testing.T, b *codeBench) { b.press(t, "Close lines 2 to 4"); b.click(b.spot(0, -1), 1, 0) },
			shows: first, selected: "func a() {\n\tif b {\n\t\tc()\n\t}\n"},
		{id: "a place under it", do: func(t *testing.T, b *codeBench) { b.press(t, "Close lines 2 to 4"); b.click(text(b, 3, 5), 2, 0) }, shows: first, selected: "d"},
		{id: "turned off", do: func(t *testing.T, b *codeBench) {
			b.press(t, "Close lines 2 to 4")
			b.c.Fold = false
			b.frame()
			b.frame()
		}, shows: all},
		{id: "another text", do: func(t *testing.T, b *codeBench) {
			b.press(t, "Close lines 2 to 4")
			b.c.SetText("x\n\ty")
			b.frame()
			b.frame()
		}, shows: "x|y"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			b := newCodeBench(src)
			b.c.Fold = true
			b.frame()
			tt.do(t, b)
			if got := b.shows(); got != tt.shows {
				t.Errorf("shows %s, want %s", got, tt.shows)
			}
			if got := b.c.Selected(); got != tt.selected {
				t.Errorf("selected %q, want %q", got, tt.selected)
			}
		})
	}
}

func (c *Code) keys(b *codeBench) {
	b.r.Source().Execute(key.FocusCmd{Tag: c})
	b.frame()
}

// The first line in view stays there when a block around it, or after it, closes.
func TestCodeFoldStays(t *testing.T) {
	b := newCodeBench("a\n" + strings.Repeat("\tb\n", 100) + "c\n" + strings.Repeat("\td\n", 100))
	b.c.Fold = true
	b.frame()
	b.c.list.ScrollTo(101)
	b.frame()
	b.press(t, "Close lines 103 to 202")
	if got := b.shows(); !strings.HasPrefix(got, "c") && !strings.HasSuffix(got, "|c") {
		t.Errorf("shows %s, want c in it", got)
	}
	b.c.turn(0)
	b.frame()
	if got := b.shows(); got != "a|c" {
		t.Errorf("shows %s, want a and c", got)
	}
}

// Find opens the blocks that what it goes to is hidden in, and only those.
func TestFindInFold(t *testing.T) {
	c := &Code{Numbers: true, Fold: true}
	c.SetText("a\n\tb\n\t\tneedle\nc\n\td" + strings.Repeat("\nx", 3000))
	th, f := New(true, NewShaper(), Accent{}), new(Find)
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		th.CodeView(gtx, c)
		th.Find(gtx, f)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}}
	s.settle()
	c.turn(1)
	c.turn(0)
	c.turn(3)
	s.searches(f, "needle")
	if _, there := c.box(layout.Context{Source: s.r.Source()}, f.from, f.to); f.of != 1 || !there || c.shut[0] || c.shut[1] || !c.shut[3] {
		t.Errorf("of %d found, it shows one: %v. Closed are %v", f.of, there, c.shut)
	}
}
