package rime

import (
	"image"
	"image/color"
	"unicode/utf8"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/image/math/fixed"
)

// Selectable is a text that can be selected with the mouse and copied: a drag
// selects, two clicks a word, three a line, and Shift with a click up to there. Tab
// goes past it. Its SelectedText is what is selected.
//
// It is for what people read, such as a chat reply, and not for the label of a
// control. A Dialog and an Alert have it for their own text. A selection stays in one
// text.
type Selectable struct {
	widget.Selectable
	Colors []CodeToken      // the colors of code for its text, such as some JSON, line breaks too; what is after the last one is plain
	Styles []TextStyle      // parts of its text in a look of their own, such as bold words in a sentence; what is after the last one is plain. They go without Colors
	in     struct{ _ byte } // the tag of a press on it

	hunt
	text  string
	found [][2]int // those of a Find that show
	take  int      // the frame it gets the keys in
}

// TextStyle is a part of the text of a Selectable, Len bytes long, in a look of its
// own. A part can have more than one, such as Bold and Italic.
type TextStyle struct {
	Len       int
	Bold      bool
	Italic    bool
	Code      bool // in the font of code, on a tint
	Strike    bool // with a line through it
	Underline bool
	Color     color.NRGBA // such as BrandFg. Without one it has the color of the text
}

// Says is s for the Texts of a Scroll, with its text.
func (s *Selectable) Says(text string) Findable {
	s.text = text
	return s
}

func (s *Selectable) tag() event.Tag { return &s.in }

func (s *Selectable) search(th *Theme, what string) [][2]int {
	if s.laid == th.l.frame {
		return s.found
	}
	return s.look(s.text, what, false)
}

func (s *Selectable) box(gtx layout.Context, from, to int) (r image.Rectangle, there bool) {
	area, rs := gtx.Source.Bounds(&s.in), s.Regions(from, to, nil)
	if area.Empty() || len(rs) == 0 {
		return r, false
	}
	return rs[0].Bounds.Add(area.Min), true
}

func (s *Selectable) pick(gtx layout.Context, th *Theme, from, to int) {
	s.SetCaret(to, from)
	s.take = th.l.frame + 1
}

// Selectable lays out l, such as a Text, so that it can be selected.
func (th *Theme) Selectable(gtx layout.Context, s *Selectable, l material.LabelStyle) layout.Dimensions {
	in := false
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &s.in, Kinds: pointer.Press}); !ok {
			break
		}
		in = true
	}
	if th.l.press && !in {
		s.ClearSelection()
	}
	s.SkipTab, s.Spans, s.Fonts, l.State = true, th.spans(l.Text, s.Colors), nil, &s.Selectable
	if len(s.Styles) > 0 {
		s.Spans, s.Fonts = th.styles(gtx, s.Styles, l)
	}
	if s.take == th.l.frame && s.take > 0 {
		gtx.Execute(key.FocusCmd{Tag: &s.Selectable})
	}
	m := op.Record(gtx.Ops)
	d := l.Layout(gtx)
	words := m.Stop()
	th.codeTints(gtx, s)
	th.marks(gtx, s, l.Text)
	words.Add(gtx.Ops)
	s.lines(gtx)
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	semantic.LabelOp(l.Text).Add(gtx.Ops)
	event.Op(gtx.Ops, &s.in)
	return d
}

// styles is what Gio needs to know of them for the text of l.
func (th *Theme) styles(gtx layout.Context, all []TextStyle, l material.LabelStyle) (colors []widget.Span, fonts []text.FontSpan) {
	rest := l.Text
	for _, t := range all {
		part := rest[:min(t.Len, len(rest))]
		rest = rest[len(part):]
		f, size, c := l.Font, l.TextSize, l.Color
		if t.Code {
			f.Typeface, size = th.Mono.Typeface, size-1 // it looks larger than text
		}
		if t.Bold {
			f.Weight = max(f.Weight, font.SemiBold)
		}
		if t.Italic {
			f.Style = font.Italic
		}
		if t.Color != (color.NRGBA{}) {
			c = t.Color
		}
		n := utf8.RuneCountInString(part)
		colors = append(colors, widget.Span{Runes: n, Color: c})
		fonts = append(fonts, text.FontSpan{Runes: n, Font: f, PxPerEm: fixed.I(gtx.Sp(size))})
	}
	return colors, fonts
}

// styled calls f for each line of each part of s that has a style, with its color.
func (s *Selectable) styled(f func(t TextStyle, r widget.Region, c color.NRGBA)) {
	at := 0
	for i, t := range s.Styles {
		to := at + s.Spans[i].Runes
		if t.Code || t.Strike || t.Underline {
			for _, r := range s.Regions(at, to, nil) {
				if !r.Bounds.Empty() { // else it is cut off, as there is no room
					f(t, r, s.Spans[i].Color)
				}
			}
		}
		at = to
	}
}

// codeTints draws what is behind the code in s.
func (th *Theme) codeTints(gtx layout.Context, s *Selectable) {
	s.styled(func(t TextStyle, r widget.Region, _ color.NRGBA) {
		if t.Code {
			box := r.Bounds.Inset(-gtx.Dp(1))
			box.Min.X, box.Max.X = box.Min.X-gtx.Dp(1), box.Max.X+gtx.Dp(1)
			off := op.Offset(box.Min).Push(gtx.Ops)
			Fill(gtx, box.Size(), roundBar, th.Bg4)
			off.Pop()
		}
	})
}

// lines draws those under and through the text of s.
func (s *Selectable) lines(gtx layout.Context) {
	s.styled(func(t TextStyle, r widget.Region, c color.NRGBA) {
		base := r.Bounds.Max.Y - r.Baseline
		line := func(y int) {
			paint.FillShape(gtx.Ops, c, clip.Rect{Min: image.Pt(r.Bounds.Min.X, y), Max: image.Pt(r.Bounds.Max.X, y+gtx.Dp(1))}.Op())
		}
		if t.Underline {
			line(base + gtx.Dp(lineLow))
		}
		if t.Strike {
			line(base - (base-r.Bounds.Min.Y)*3/10)
		}
	})
}

// wording is the title and the text of a Dialog or an Alert.
type wording struct{ title, text Selectable }

// enters is Enter while the keys are at one of them.
func (t *wording) enters() []event.Filter {
	return []event.Filter{key.Filter{Focus: &t.title.Selectable, Name: key.NameReturn}, key.Filter{Focus: &t.text.Selectable, Name: key.NameReturn}}
}

// read is l, which can be selected when there is an s.
func (th *Theme) read(s *Selectable, l material.LabelStyle) layout.Widget {
	if s == nil {
		return l.Layout
	}
	return func(gtx layout.Context) layout.Dimensions { return th.Selectable(gtx, s, l) }
}
