package rime

import (
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"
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
	in struct{ _ byte } // the tag of a press on it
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
	s.SkipTab, l.State = true, &s.Selectable
	d := l.Layout(gtx)
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	semantic.LabelOp(l.Text).Add(gtx.Ops)
	event.Op(gtx.Ops, &s.in)
	return d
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
