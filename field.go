package rime

import (
	"cmp"
	"image"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Field is a text field with its label over it and a line of help under it,
// which an error takes the place of.
type Field struct {
	Editor           widget.Editor
	Label, Hint      string
	Help, Err        string
	Icon             string // in the box, before the text
	Before           string // a few quiet words in the box, before the text: "$"
	Note             string // and after it: "3 of 12"
	Lines            int    // the height of a field for more than one line of text, 0 for one line
	MaxLines         int    // it grows with the text from Lines to this
	Small            bool   // SmallHeight high, for slim bars and rows; only without Lines
	Mono             bool   // what is typed is in the theme's font for code: JSON, a key, a path
	Inline           bool   // the Label is in the box, before the text, with a thin line after it: for a slim bar of options. The Hint is in its font, also with Mono
	Submit, Required bool   // Enter submits (widget.SubmitEvent); the label says it is needed
	Password         bool   // dots in place of the text, which can not be copied, and an eye button to show it: "Show" and the Label
	Shown            bool   // the text of a Password is shown. A Form that is sent hides it again

	// Colors gives the text the colors of code, such as a pattern or a query: it
	// returns the tokens of all of it, line breaks too. What is after the last one
	// is plain. It is asked in every frame, so keep what takes long to find. A
	// Password has none.
	Colors func(text string) []CodeToken

	Check   func(text string) string // what is wrong with the text, or "". It is for Err, at CheckAt
	CheckAt CheckTime                // CheckOnSend, by the Form it is in, unless set
	Wait    time.Duration            // with CheckOnType, how long after the last change it checks

	was                                string // the text at the last frame
	known, focused, typed, tried, take bool   // take is whether to take the keys
	eye                                widget.Clickable
	drag                               *gesture.Drag                                        // takes a drag of the label
	end                                func(gtx layout.Context, box image.Point, r unit.Dp) // draws over the end of the box: a fieldButton, unless endWide is set
	endWide                            unit.Dp                                              // how much of the box end takes, with the room before it
	lead                               unit.Dp                                              // from the edge of the box to the icon, 0 for the usual
	face                               func(gtx layout.Context) layout.Dimensions           // the box, when it is not the usual one
	whole                              int                                                  // how long the text has to be, 0 for any length
	past                               func() string                                        // what is wrong with its number, or ""
	tags                               *chips                                               // before what is typed
	textAt                             image.Point                                          // where the text was in the box, in the last frame
	value                              func() string                                        // what is checked, when it is not the text
	under                              func(gtx layout.Context, box, org image.Point)       // draws what opens under the box, which is at org in the window
	picks                              bool                                                 // Enter picks from that list, and does not send the form
	other                              bool                                                 // it is around another control
	due                                time.Time                                            // when it checks, after a Wait
}

// inline says that the label is in the box. Around another control it stays over it.
func (f *Field) inline() bool { return f.Inline && f.Label != "" && f.face == nil }

// Text is what is typed in it.
func (f *Field) Text() string { return f.Editor.Text() }

// Field lays out f as wide as it can be. Its baseline is that of what is typed,
// so fields side by side line up (layout.Baseline) when one has an error. In a
// disabled gtx it is dim.
func (th *Theme) Field(gtx layout.Context, f *Field) layout.Dimensions {
	defer th.dim(gtx)()
	if th.l.fixed {
		defer func(was bool) { f.Editor.ReadOnly = was }(f.Editor.ReadOnly)
		f.Editor.ReadOnly = true
	}
	f.Editor.SingleLine, f.Editor.Submit = f.Lines == 0, f.Submit
	for {
		ev, ok := f.Editor.Update(gtx)
		if !ok {
			break
		}
		if _, is := ev.(widget.ChangeEvent); is {
			gtx.Execute(op.InvalidateCmd{}) // what the text changes may be drawn already, such as the list it searches
		}
	}
	f.checked(gtx)
	if f.Password {
		if f.eye.Clicked(gtx) {
			f.Shown = !f.Shown
		}
		f.Editor.InputHint, f.Editor.Mask = key.HintPassword, '•'
		if f.Shown {
			f.Editor.Mask = 0
		}
		f.end = func(gtx layout.Context, box image.Point, r unit.Dp) { th.fieldEye(gtx, f, box, r) }
	}
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	var kids []layout.FlexChild
	var over, box layout.Dimensions
	if f.Label != "" && !f.inline() {
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			over = layout.Inset{Left: SpaceXS, Bottom: SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				need := ""
				if f.Required && !th.l.fixed {
					need = "Required"
				}
				return layout.Flex{Alignment: layout.Baseline}.Layout(gtx, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return th.fieldLabel(gtx, f, th.Label(Body, th.Fg1, f.Label))
				}),
					layout.Rigid(th.Line(Caption, th.Fg3, need).Layout), layout.Rigid(layout.Spacer{Width: SpaceXS}.Layout))
			})
			return over
		}))
	}
	kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		if f.face != nil {
			box = f.face(gtx)
		} else {
			box = th.fieldBox(gtx, f)
		}
		return box
	}))
	if say, c, icon := f.Help, th.Fg3, ""; say != "" || f.Err != "" {
		if f.Err != "" {
			say, c, icon = f.Err, th.Danger, "warning"
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = 0
			return layout.Inset{Left: SpaceXS, Top: SpaceSNudge}.Layout(gtx, th.iconLabel(icon, icon14, th.Text(Caption, c, say), c))
		}))
	}
	d := layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	d.Baseline = d.Size.Y - over.Size.Y - box.Size.Y + box.Baseline
	return d
}

// FieldOf is a Field around another control, such as a select, radio buttons or a
// checkbox, for its Label, Help, Err, Required and Check. value is what is picked
// in it, or "" for nothing. In a Form, f is checked as the others are. A select and
// a date picker are as wide as a Field is.
func (th *Theme) FieldOf(gtx layout.Context, f *Field, value string, control layout.Widget) layout.Dimensions {
	f.other, f.value = true, func() string { return value }
	f.face = func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
		m := op.Record(gtx.Ops)
		fill, wrong := th.l.fill, th.l.wrong
		th.l.fill, th.l.wrong = true, f.Err != ""
		d := control(gtx)
		th.l.fill, th.l.wrong = fill, wrong
		call := m.Stop()
		ring := gtx.Dp(ringOut)
		defer clip.Rect(image.Rectangle{Max: d.Size}.Inset(-ring)).Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, f) // to find what takes the keys in it
		call.Add(gtx.Ops)
		return d
	}
	return th.Field(gtx, f)
}

func (th *Theme) fieldLabel(gtx layout.Context, f *Field, l material.LabelStyle) layout.Dimensions {
	size := gtx.Constraints.Min
	gtx.Constraints.Min = image.Point{}
	d := l.Layout(gtx)
	if f.drag != nil {
		in := clip.Rect{Max: d.Size}.Push(gtx.Ops)
		pointer.CursorColResize.Add(gtx.Ops)
		f.drag.Add(gtx.Ops)
		in.Pop()
	}
	d.Size = gtx.Constraints.Constrain(image.Pt(max(d.Size.X, size.X), d.Size.Y))
	return d
}

// fieldEye is the button that shows a password.
func (th *Theme) fieldEye(gtx layout.Context, f *Field, box image.Point, r unit.Dp) {
	icon, title := "eye", "Show "
	if f.Shown {
		icon, title = "eye_off", "Hide "
	}
	title += cmp.Or(f.Label, "password")
	at, d := th.fieldButton(gtx, &f.eye, box, r, icon, title, false)
	defer op.Offset(at).Push(gtx.Ops).Pop()
	th.TipFor(gtx, &f.eye, d, title, true)
}

// fieldButton is a button over the end of a field's box. It returns where it is.
func (th *Theme) fieldButton(gtx layout.Context, c *widget.Clickable, box image.Point, r unit.Dp, icon, name string, on bool) (image.Point, layout.Dimensions) {
	defer th.tight()()
	gap := gtx.Dp(SpaceXXS)
	side := box.Y - 2*gap
	round := max(min(r, gtx.Metric.PxToDp(box.Y/2))-SpaceXXS, 0)
	at := image.Pt(box.X-gap-side, gap)
	defer op.Offset(at).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(side, side))
	return at, th.press(gtx, c, semantic.Button, name, round, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		bg, fg := th.buttonPaint(gtx, c, Subtle)
		Fill(gtx, gtx.Constraints.Max, round, bg)
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon16, fg) })
	})
}

func (th *Theme) fieldBox(gtx layout.Context, f *Field) layout.Dimensions {
	r, in := RadiusC, layout.Inset{Top: SpaceSNudge, Bottom: SpaceSNudge, Left: SpaceL, Right: SpaceL}
	least := ControlHeight
	switch {
	case f.Lines > 1:
		r, in = RadiusL, layout.Inset{Top: SpaceMNudge, Bottom: SpaceMNudge, Left: SpaceL, Right: SpaceL}
	case f.Lines == 1: // as high as one line's field until it grows
		r = RadiusL
	case f.Small:
		least = SmallHeight
		in = layout.Inset{Top: SpaceXS, Bottom: SpaceXS, Left: SpaceMNudge, Right: SpaceMNudge}
	}
	if f.end != nil {
		in.Right = cmp.Or(f.endWide, least-SpaceXXS+SpaceS) // the button is as high as the box less SpaceXXS at each side
	}
	if f.lead > 0 {
		in.Left = f.lead
	}
	inline, note := f.inline(), f.Note
	if inline && f.Required && !th.l.fixed {
		note = cmp.Or(note, "Required")
	}
	if f.tags != nil {
		r = min(r, ControlHeight/2) // as with one row
		in.Top, in.Bottom, in.Left = SpaceXS, SpaceXS, SpaceXS
		if f.Icon != "" || f.Before != "" || inline {
			in.Left = SpaceL
		}
	}
	lead := gtx.Dp(in.Left) // what is before the text
	var tagText, tagSize image.Point
	edge, w, bg := th.Stroke1, unit.Dp(1), th.Bg1
	if th.l.fixed {
		bg = transparent
	}
	switch {
	case f.Err != "":
		edge = th.Danger
	case gtx.Focused(&f.Editor):
		edge = th.BrandFg
	}
	if gtx.Focused(&f.Editor) {
		w = focusLine
	}
	d := th.typeBox(gtx, &f.Editor, func(gtx layout.Context) layout.Dimensions {
		if f.Label != "" {
			semantic.LabelOp(f.Label).Add(gtx.Ops)
		}
		d := Panel(gtx, bg, transparent, r, layout.Inset{}, tall(least, in, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if f.Icon == "" {
						return layout.Dimensions{}
					}
					d := layout.Inset{Right: SpaceS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, f.Icon, icon16, th.Fg3) })
					lead += d.Size.X
					return d
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !inline {
						return layout.Dimensions{}
					}
					d := layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.fieldLabel(gtx, f, th.Line(Body, th.Fg2, f.Label))
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: SpaceMNudge, Right: SpaceMNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								size := image.Pt(gtx.Dp(1), gtx.Dp(least/2))
								paint.FillShape(gtx.Ops, th.Stroke1, clip.Rect{Max: size}.Op())
								return layout.Dimensions{Size: size}
							})
						}))
					lead += d.Size.X
					return d
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if f.Before == "" {
						return layout.Dimensions{}
					}
					d := layout.Inset{Right: SpaceS}.Layout(gtx, th.Line(Caption, th.Fg3, f.Before).Layout)
					lead += d.Size.X
					return d
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if f.Lines > 0 {
						line := gtx.Sp(Body) * 5 / 4
						gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = line*f.Lines, line*max(f.Lines, f.MaxLines)
					}
					e := th.Editor(&f.Editor, f.Hint)
					if f.Mono && (!inline || f.Editor.Len() > 0) { // the hint goes with the name beside it
						e.Font = th.Mono
					}
					f.Editor.Spans = nil
					if f.Colors != nil && f.Editor.Mask == 0 {
						f.Editor.Spans = th.spans(f.Text(), f.Colors(f.Text()))
					}
					if f.tags != nil {
						e.Hint = ""
						var d layout.Dimensions
						d, tagText = f.tags.flow(gtx, th, e.Layout)
						tagSize = d.Size
						return d
					}
					return e.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if note == "" {
						return layout.Dimensions{}
					}
					return layout.Inset{Left: SpaceS}.Layout(gtx, th.Line(Caption, th.Fg3, note).Layout)
				}))
		}))
		paint.FillShape(gtx.Ops, edge, ring(gtx, d.Size, r, w))
		return d
	})
	if f.tags != nil {
		at := image.Pt(lead, (d.Size.Y-tagSize.Y)/2)
		off := op.Offset(at).Push(gtx.Ops)
		f.tags.draw(gtx, th, r)
		off.Pop()
		tagText = tagText.Add(at)
	}
	if f.under != nil {
		// The place of the text in the last frame is known while the field has the
		// keys, and the box is around it.
		text, was := gtx.Source.FocusBounds(), f.textAt
		f.textAt = image.Pt(lead, (d.Size.Y-text.Dy())/2)
		if f.tags != nil {
			f.textAt = tagText
		}
		f.under(gtx, d.Size, text.Min.Sub(was))
	}
	if f.end != nil { // over the box and not in it, where the cursor is the one for text
		box := d.Size
		if f.tags != nil { // beside the first row
			box.Y = f.tags.boxes[0].Dy() + 2*gtx.Dp(SpaceXS)
		}
		f.end(gtx, box, r)
	}
	return d
}

// typeBox lays out w, a box around ed: a press anywhere in it starts typing.
func (th *Theme) typeBox(gtx layout.Context, ed *widget.Editor, w layout.Widget) layout.Dimensions {
	tag := &ed.Alignment // any address of the editor's but its own, which takes its events
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press}); !ok {
			break
		}
		gtx.Execute(key.FocusCmd{Tag: ed})
	}
	m := op.Record(gtx.Ops)
	d := w(gtx)
	call := m.Stop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	pointer.CursorText.Add(gtx.Ops)
	event.Op(gtx.Ops, tag)
	call.Add(gtx.Ops)
	return d
}
