// SPDX-License-Identifier: Unlicense OR MIT

package widget

import (
	"image"
	"math/rand"
	"testing"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
)

// TestEditorUnshaped edits a shaped and an unshaped editor alike and wants
// the same text and caret.
func TestEditorUnshaped(t *testing.T) {
	gtx := layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(image.Pt(1<<20, 100)), Locale: system.Locale{Direction: system.LTR}}
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	var shaped, plain Editor
	plain.Unshaped = true
	both := []*Editor{&shaped, &plain}
	for _, e := range both {
		e.SetText("func main() {\n\tprintln(\"e\u0301 \U0001F468\u200D\U0001F469\u200D\U0001F467 ch\u00e0o\")\n}\n\nlast line")
	}
	rnd := rand.New(rand.NewSource(1))
	for i := range 3000 {
		do, a, b := rnd.Intn(12), rnd.Intn(80), rnd.Intn(80)
		for _, e := range both {
			act := selectionAction(a % 2)
			switch do {
			case 0:
				e.SetCaret(a, b)
			case 1:
				e.Insert([]string{"x", "\n", "word ", "e\u0301", ""}[a%5])
			case 2:
				e.Delete(a%3 - 1)
			case 3:
				e.deleteWord(a%3 - 1)
			case 4:
				e.undo()
			case 5:
				e.redo()
			case 6:
				e.text.MoveLineStart(act)
			case 7:
				e.text.MoveLineEnd(act)
			case 8:
				e.text.MoveTextStart(act)
			case 9:
				e.text.MoveTextEnd(act)
			case 10:
				e.text.MoveWord(a%3-1, act)
			case 11:
				e.MoveCaret(a%3-1, b%3-1)
			}
			e.Layout(gtx, shaper, font.Font{}, 10, op.CallOp{}, op.CallOp{})
		}
		a1, b1 := shaped.Selection()
		a2, b2 := plain.Selection()
		if a1 != a2 || b1 != b2 || shaped.Text() != plain.Text() || shaped.Len() != plain.Len() || shaped.SelectedText() != plain.SelectedText() {
			t.Fatalf("step %d, action %d: caret %d,%d and %d,%d in %q and %q", i, do, a1, b1, a2, b2, shaped.Text(), plain.Text())
		}
	}
}
