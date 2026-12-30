package rime

import (
	"cmp"
	"image"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// CodeField is a Field for a code that was sent to the person, such as the six
// digits to sign in with, with a box for each character. A code that is pasted
// goes over all boxes, also when it has spaces or dashes in it. Typing goes on to
// the next box, and in a box that has a character, over it.
//
// Of the options of Field it has Label, Help, Err, Required, Password and Check.
type CodeField struct {
	Field
	Long    int  // how many characters it has, 6 when it is 0
	Letters bool // the code has letters too, which show as capitals. Else it has only digits
	// Char is an own rule for the characters, in place of digits or Letters: it
	// returns what a typed one becomes, or -1 when a code cannot have it. A code has
	// only letters, digits and signs of ASCII.
	Char  func(r rune) rune
	Group int // so many boxes stand together, 0 for all: 3 for "123 456"

	// Refused is what was typed or pasted in this frame that the code cannot have, to
	// say so. Spaces and dashes are left out without a word.
	Refused string

	at    int // the box with the keys
	was   string
	boxes []gesture.Click
	paste bool // a whole code came in this frame, maybe the same as before
}

// CodeField lays out c. It says whether the code became complete in this frame, to
// send it without a button.
func (th *Theme) CodeField(gtx layout.Context, c *CodeField) (d layout.Dimensions, done bool) {
	c.Long = cmp.Or(c.Long, 6)
	for len(c.boxes) < c.Long {
		c.boxes = append(c.boxes, gesture.Click{})
	}
	c.whole, c.Editor.SingleLine, c.Editor.MaxLen, c.Editor.InputHint = c.Long, true, c.Long, key.HintNumeric
	if c.Letters || c.Char != nil {
		c.Editor.InputHint = key.HintAny
	}
	c.paste, c.Refused = false, ""
	if c.Editor.Mask = 0; th.l.fixed {
		c.show()
	} else {
		c.update(gtx)
	}
	text := c.Text()
	done = len(text) == c.Long && (len(c.was) < c.Long || c.paste)
	c.was = text
	secret := c.Password
	c.face = func(gtx layout.Context) layout.Dimensions {
		return th.codeBoxes(gtx, c, secret)
	}
	c.Password = false // Field has an eye to show a password, and this has none
	d = th.Field(gtx, &c.Field)
	c.Password = secret
	return d, done
}

// char is what r becomes in the code, or -1.
func (c *CodeField) char(r rune) rune {
	switch {
	case c.Char != nil:
		r = c.Char(r)
	case c.Letters && r < utf8.RuneSelf:
		r = unicode.ToUpper(r)
	}
	switch {
	case r <= ' ' || r > '~': // a box is for one byte
		return -1
	case c.Char != nil, r >= '0' && r <= '9', c.Letters && r >= 'A' && r <= 'Z':
		return r
	}
	return -1
}

// sort is what of text can be in the code, and what cannot.
func (c *CodeField) sort(text string) (code, refused string) {
	for _, r := range text {
		if to := c.char(r); to >= 0 {
			code += string(to)
		} else if !unicode.IsSpace(r) && !unicode.Is(unicode.Pd, r) {
			refused += string(r)
		}
	}
	return code, refused
}

// show is the update of a read-only one: all of it is selected, to copy it.
func (c *CodeField) show() {
	if c.at = -1; c.Password {
		c.Editor.Mask = '•' // which does not copy
	}
	c.Editor.SetCaret(c.Editor.Len(), 0)
}

func (c *CodeField) update(gtx layout.Context) {
	for i := range c.Long {
		for {
			e, ok := c.boxes[i].Update(gtx.Source)
			if !ok {
				break
			}
			if e.Kind == gesture.KindPress {
				c.at = i
				gtx.Execute(key.FocusCmd{Tag: &c.Editor})
			}
		}
	}
	c.keys(gtx)
	c.put(gtx)
	c.pick()
	before, at := c.Text(), c.at
	for { // typed characters
		if _, ok := c.Editor.Update(gtx); !ok {
			break
		}
		text := c.Text()
		code, refused := c.sort(text)
		c.Refused += refused
		if len(code) < len(text) && len(code) <= len(before) { // one that is not for a code may have taken the place of one that is
			c.Editor.SetText(before)
			at = -1
		}
		if at < 0 {
			continue
		}
		caret, _ := c.Editor.Selection()
		c.at = caret - utf8.RuneCountInString(text) + len(code)
		if code != text {
			c.Editor.SetText(code)
		}
		c.pick()
	}
	c.pick()
}

// pick selects the character in the box with the keys, so that typing goes over
// it. The boxes are filled from the left, so the last one it can be is the first
// that is empty.
func (c *CodeField) pick() {
	n := len(c.Text())
	c.at = min(max(c.at, 0), n, c.Long-1)
	c.Editor.SetCaret(c.at, min(c.at+1, n))
}

func (c *CodeField) keys(gtx layout.Context) {
	named := func(n key.Name) event.Filter { return key.Filter{Focus: &c.Editor, Name: n} }
	for {
		ev, ok := gtx.Event(named(key.NameLeftArrow), named(key.NameRightArrow), named(key.NameHome), named(key.NameEnd), named(key.NameDeleteBackward), named(key.NameDeleteForward),
			key.Filter{Focus: &c.Editor, Name: "V", Required: key.ModShortcut}, key.Filter{Focus: &c.Editor, Name: "C", Required: key.ModShortcut},
			key.Filter{Focus: &c.Editor, Name: "X", Required: key.ModShortcut})
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		text := c.Text()
		switch e.Name {
		case key.NameLeftArrow:
			c.at--
		case key.NameRightArrow:
			c.at++
		case key.NameHome:
			c.at = 0
		case key.NameEnd:
			c.at = c.Long
		case key.NameDeleteBackward: // the one in the box, or before an empty one
			if c.at >= len(text) {
				c.at--
			}
			fallthrough
		case key.NameDeleteForward:
			if c.at >= 0 && c.at < len(text) {
				c.Editor.SetText(text[:c.at] + text[c.at+1:])
			}
		case "V":
			gtx.Execute(clipboard.ReadCmd{Tag: c})
		case "C", "X": // all of it
			if c.Password || text == "" {
				break
			}
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(text))})
			if e.Name == "X" {
				c.Editor.SetText("")
			}
		}
		c.pick()
	}
}

// put takes what was pasted: a whole code from the first box on, and a part of
// one from the box with the keys on.
func (c *CodeField) put(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(transfer.TargetFilter{Target: c, Type: "application/text"})
		if !ok {
			return
		}
		e, ok := ev.(transfer.DataEvent)
		if !ok {
			continue
		}
		data := e.Open()
		all, err := io.ReadAll(io.LimitReader(data, 1000))
		data.Close()
		if err != nil {
			continue
		}
		code, refused := c.sort(string(all))
		text := c.Text()
		if len(code) >= c.Long {
			text, c.at, c.paste = "", 0, true
		} else {
			c.Refused += refused
		}
		next := text[:c.at] + code
		if len(next) < len(text) {
			next += text[len(next):]
		}
		c.at += len(code)
		c.Editor.SetText(next[:min(len(next), c.Long)])
	}
}

func (th *Theme) codeBoxes(gtx layout.Context, c *CodeField, secret bool) layout.Dimensions {
	high := ControlHeight + SpaceM
	size, at := image.Pt(gtx.Dp(high-SpaceSNudge), gtx.Dp(high)), make([]int, c.Long)
	x := 0
	for i := range at {
		switch {
		case i == 0:
		case c.Group > 0 && i%c.Group == 0:
			x += gtx.Dp(SpaceXL)
			line := image.Rect(x-gtx.Dp(SpaceXL)/2-gtx.Dp(dotSize)/2, size.Y/2-gtx.Dp(1), x-gtx.Dp(SpaceXL)/2+gtx.Dp(dotSize)/2, size.Y/2+gtx.Dp(1))
			paint.FillShape(gtx.Ops, th.Stroke1, clip.Rect(line).Op())
		default:
			x += gtx.Dp(SpaceS)
		}
		at[i] = x
		x += size.X
	}
	// The text itself takes the typing, and is not seen.
	hidden := op.Record(gtx.Ops)
	paint.ColorOp{}.Add(gtx.Ops)
	none := hidden.Stop()
	g := gtx
	g.Constraints = layout.Exact(image.Pt(x, size.Y))
	c.Editor.Layout(g, th.Shaper, font.Font{}, Body, none, none)

	text, focused := c.Text(), gtx.Focused(&c.Editor)
	for i, x := range at {
		off := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)
		th.codeBox(gtx, c, i, size, text, focused, secret)
		off.Pop()
	}
	area := clip.Rect{Max: image.Pt(x, size.Y)}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, c)
	pass.Pop()
	area.Pop()
	return layout.Dimensions{Size: image.Pt(x, size.Y)}
}

func (th *Theme) codeBox(gtx layout.Context, c *CodeField, i int, size image.Point, text string, focused, secret bool) {
	on := focused && i == c.at
	line, wide := th.Stroke1, unit.Dp(1)
	switch {
	case on: // with an error too: in red it would look as if only this one is wrong
		line, wide = th.BrandFg, focusLine
	case c.Err != "":
		line = th.Danger
	}
	switch {
	case !th.l.fixed:
		Fill(gtx, size, RadiusM, th.Bg1)
	case focused: // there is no box to type in
		line = th.BrandFg
	}
	paint.FillShape(gtx.Ops, line, ring(gtx, size, RadiusM, wide))
	gtx.Constraints = layout.Exact(size)
	switch {
	case i < len(text):
		s := text[i : i+1]
		if secret {
			s = "•"
		}
		layout.Center.Layout(gtx, th.Strong(Title, th.Fg1, s).Layout)
	case on && gtx.Now.UnixMilli()%1060 < 530: // the caret
		w, h := float32(gtx.Dp(caretWide)), float32(gtx.Sp(Title))
		mid := layout.FPt(size).Div(2)
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(mid.Add(f32.Pt(-w/2, -h/2)))
		p.Line(f32.Pt(w, 0))
		p.Line(f32.Pt(0, h))
		p.Line(f32.Pt(-w, 0))
		p.Close()
		paint.FillShape(gtx.Ops, th.Fg1, clip.Outline{Path: p.End()}.Op())
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	pointer.CursorText.Add(gtx.Ops)
	c.boxes[i].Add(gtx.Ops)
}
