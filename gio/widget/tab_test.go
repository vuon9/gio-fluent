package widget

import (
	"image"
	"strings"
	"testing"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
)

func TestExpandTabs(t *testing.T) {
	got, m := expandTabs("a\tb")
	want := "a    b"
	if got != want {
		t.Fatalf("expanded %q, want %q", got, want)
	}
	if len(m) != 7 || m[0] != 0 || m[1] != 1 || m[2] != 1 || m[3] != 1 || m[4] != 1 || m[5] != 2 || m[6] != 3 {
		t.Fatalf("map %v", m)
	}
}

// A tab is one step for the caret, as wide as four spaces, and a selection
// over it can be painted. Two equal caret positions made that loop forever.
func TestTabPositions(t *testing.T) {
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	lay := func(txt string, width int) (*Editor, layout.Context) {
		ed := new(Editor)
		ed.SetText(txt)
		gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}, Constraints: layout.Constraints{Max: image.Pt(width, 300)}}
		ed.Layout(gtx, shaper, font.Font{}, 14, op.CallOp{}, op.CallOp{})
		return ed, gtx
	}
	for _, tc := range []struct {
		name, txt string
		width     int
		spaces    bool // the caret is where it is with four spaces for each tab
	}{
		{"two scripts", "\t\tfmt.Println(\"日本語\", 1)", 400, true},
		{"one script", "a\tb\t\tc", 400, true},
		{"right to left", "\tשלום\t\tab", 400, true},
		{"lines", "\ta日\n\t\tb日\n\t", 400, true},
		{"wrapped", "\t日\tab日\t\tcd日", 60, false},
		{"wrapped in a tab", "\t\t\t\t日\t\t\t", 40, false},
		{"mark on a tab", "\t\u0301a日", 400, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ed, gtx := lay(tc.txt, tc.width)
			seen := map[combinedPos]bool{}
			for _, p := range ed.text.index.positions {
				if seen[p] {
					t.Fatalf("the position %+v is there twice", p)
				}
				seen[p] = true
			}
			ed.SetCaret(ed.Len(), 0)
			ed.text.PaintSelection(gtx, op.CallOp{})

			if !tc.spaces {
				return
			}
			spaces, _ := lay(strings.ReplaceAll(tc.txt, "\t", "    "), tc.width)
			at := 0
			for i, r := range []rune(tc.txt + "\n") {
				got, want := ed.text.closestToRune(i), spaces.text.closestToRune(at)
				if got.x != want.x || got.y != want.y {
					t.Errorf("the caret before rune %d is at %v,%d, and with spaces at %v,%d", i, got.x, got.y, want.x, want.y)
				}
				if at++; r == '\t' {
					at += 3
				}
			}
		})
	}
}
