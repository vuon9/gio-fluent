package rime

import (
	"image"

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
)

// Field is a text field with its label over it and a line of help under it,
// which an error takes the place of.
type Field struct {
	Editor           widget.Editor
	Label, Hint      string
	Help, Err        string
	Icon             string // in the box, before the text
	Note             string // a few quiet words in the box, after the text: "3 of 12"
	Lines            int    // the height of a field for more than one line of text, 0 for one line
	MaxLines         int    // it grows with the text from Lines to this
	Small            bool   // SmallHeight high, for slim bars and rows; only without Lines
	Mono             bool   // what is typed is in the theme's font for code: JSON, a key, a path
	Submit, Required bool   // Enter submits (widget.SubmitEvent); the label says it is needed
}

// Text is what is typed in it.
func (f *Field) Text() string { return f.Editor.Text() }

// Field lays out f as wide as it can be. Its baseline is that of what is typed,
// so fields side by side line up (layout.Baseline) when one has an error. In a
// disabled gtx it is dim.
func (th *Theme) Field(gtx layout.Context, f *Field) layout.Dimensions {
	defer th.dim(gtx)()
	f.Editor.SingleLine, f.Editor.Submit = f.Lines == 0, f.Submit
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	var kids []layout.FlexChild
	var over, box layout.Dimensions
	if f.Label != "" {
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			over = layout.Inset{Left: 4, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				need := ""
				if f.Required {
					need = "Required"
				}
				return layout.Flex{Alignment: layout.Baseline}.Layout(gtx, layout.Flexed(1, th.Label(Body, th.Fg1, f.Label).Layout),
					layout.Rigid(th.Line(Caption, th.Fg3, need).Layout), layout.Rigid(layout.Spacer{Width: 4}.Layout))
			})
			return over
		}))
	}
	kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		box = th.fieldBox(gtx, f)
		return box
	}))
	if say, c, icon := f.Help, th.Fg3, ""; say != "" || f.Err != "" {
		if f.Err != "" {
			say, c, icon = f.Err, th.Danger, "warning"
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = 0
			return layout.Inset{Left: 4, Top: 6}.Layout(gtx, th.iconLabel(icon, 14, th.Text(Caption, c, say), c))
		}))
	}
	d := layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	d.Baseline = d.Size.Y - over.Size.Y - box.Size.Y + box.Baseline
	return d
}

func (th *Theme) fieldBox(gtx layout.Context, f *Field) layout.Dimensions {
	r, in := RadiusC, layout.Inset{Top: 7, Bottom: 7, Left: 14, Right: 14}
	switch {
	case f.Lines > 1:
		r, in = RadiusL, layout.Inset{Top: 11, Bottom: 11, Left: 14, Right: 14}
	case f.Lines == 1: // as high as one line's field until it grows
		r = RadiusL
	case f.Small:
		in = layout.Inset{Top: 5, Bottom: 5, Left: 11, Right: 11}
	}
	edge, w := th.Stroke1, unit.Dp(1)
	switch {
	case f.Err != "":
		edge = th.Danger
	case gtx.Focused(&f.Editor):
		edge = th.BrandFg
	}
	if gtx.Focused(&f.Editor) {
		w = 2
	}
	return th.typeBox(gtx, &f.Editor, func(gtx layout.Context) layout.Dimensions {
		if f.Label != "" {
			semantic.LabelOp(f.Label).Add(gtx.Ops)
		}
		d := Panel(gtx, th.Bg1, transparent, r, in, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if f.Icon == "" {
						return layout.Dimensions{}
					}
					return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, f.Icon, 16, th.Fg3) })
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if f.Lines > 0 {
						line := gtx.Sp(Body) * 5 / 4
						gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = line*f.Lines, line*max(f.Lines, f.MaxLines)
					}
					e := th.Editor(&f.Editor, f.Hint)
					if f.Mono {
						e.Font = th.Mono
					}
					return e.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if f.Note == "" {
						return layout.Dimensions{}
					}
					return layout.Inset{Left: 8}.Layout(gtx, th.Line(Caption, th.Fg3, f.Note).Layout)
				}))
		})
		paint.FillShape(gtx.Ops, edge, ring(gtx, d.Size, r, w))
		return d
	})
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
