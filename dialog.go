package rime

import (
	"image"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// Dialog asks one question over the whole window. While it is open nothing
// else takes a click; Esc and a click beside it cancel.
type Dialog struct {
	Title, Text string
	Action      string // the button that does it, a verb: "Delete 3 runs"
	Danger      bool   // it cannot be undone: a red button, and Enter does not press it
	Message     bool   // there is nothing to decide: Action is its only button
	Open        bool

	yes, no, scrim widget.Clickable
	shown          bool // it has the keys
	since          time.Time
}

// Show opens it.
func (d *Dialog) Show() { d.Open, d.shown = true, false }

// Dialog lays out d, last in the window, with w under its text if it is not
// nil. It is true in the frame its action is taken.
func (th *Theme) Dialog(gtx layout.Context, d *Dialog, w layout.Widget) bool {
	if !d.Open {
		return false
	}
	if !d.shown {
		d.shown, d.since = true, gtx.Now
		gtx.Execute(key.FocusCmd{Tag: d})
	}
	did, not := d.yes.Clicked(gtx), d.no.Clicked(gtx) || d.scrim.Clicked(gtx)
	for {
		ev, ok := gtx.Event(key.FocusFilter{Target: d}, key.Filter{Name: key.NameEscape}, key.Filter{Focus: d, Name: key.NameReturn})
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			not = not || e.Name == key.NameEscape
			did = did || e.Name == key.NameReturn && !d.Danger
		}
	}
	if did || not {
		d.Open = false
		if th.Back != nil {
			gtx.Execute(key.FocusCmd{Tag: th.Back})
		}
		return did
	}
	size := gtx.Constraints.Max
	g := gtx
	g.Constraints = layout.Exact(size)
	d.scrim.Layout(g, func(gtx layout.Context) layout.Dimensions {
		th.scrim(gtx)
		return layout.Dimensions{Size: size}
	})
	middle(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(48), gtx.Dp(400))
		return Appear(gtx, d.since, func(gtx layout.Context) layout.Dimensions { return th.dialogCard(gtx, d, w) })
	})
	return false
}

func (th *Theme) dialogCard(gtx layout.Context, d *Dialog, w layout.Widget) layout.Dimensions {
	kind := Primary
	if d.Danger {
		kind = Danger
	}
	m := op.Record(gtx.Ops)
	size := layout.UniformInset(22).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(th.Strong(Subtitle, th.Fg1, d.Title).Layout),
			layout.Rigid(layout.Spacer{Height: 6}.Layout),
			layout.Rigid(th.Text(Body, th.Fg2, d.Text).Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if w == nil {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: 16}.Layout(gtx, w)
			}),
			layout.Rigid(layout.Spacer{Height: 22}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Spacing: layout.SpaceStart}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if d.Message {
							return layout.Dimensions{}
						}
						return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return th.Button(gtx, &d.no, Standard, "", "Cancel")
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &d.yes, kind, "", d.Action) }))
			}))
	}).Size
	call := m.Stop()
	th.Frost(gtx, size, RadiusX)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, d) // takes the clicks beside its buttons, and the keys
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
