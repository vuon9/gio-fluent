package rime

import (
	"image"
	"strings"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/widget"
)

// The parts of a conversation. What the other side writes is plain text on
// the pane; only your own words are in a bubble.

// Message is one of yours, in a bubble, at the right, at most two thirds as wide as
// the conversation.
func (th *Theme) Message(gtx layout.Context, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	return layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = gtx.Constraints.Max.X * 2 / 3
		gtx.Constraints.Min = image.Point{}
		return Panel(gtx, th.Bubble, transparent, min(RadiusC, RadiusL), layout.Inset{Top: SpaceS, Bottom: SpaceS, Left: SpaceL, Right: SpaceL}, w)
	})
}

// Step is a line about what is being done, or was: a spinner or its icon, and
// a chevron when a click on it shows more.
func (th *Theme) Step(gtx layout.Context, c *widget.Clickable, icon, label string, busy, open bool) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	line := func(gtx layout.Context) layout.Dimensions {
		return tall(SmallHeight, layout.Inset{Left: SpaceS, Right: SpaceS}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if busy {
						return th.Spinner(gtx, icon16)
					}
					return Icon(gtx, icon, icon16, th.Fg2)
				}),
				layout.Rigid(layout.Spacer{Width: SpaceS}.Layout),
				layout.Rigid(th.Line(Body, th.Fg2, label).Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if c == nil {
						return layout.Dimensions{}
					}
					way := "chevron_right"
					if open {
						way = "chevron_down"
					}
					return layout.Inset{Left: SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, way, icon12, th.Fg3) })
				}))
		})(gtx)
	}
	if c == nil {
		return line(gtx)
	}
	return th.press(gtx, c, semantic.Button, "", RadiusC, line)
}

// Composer is the box a message is written in: it grows with the text. Enter
// sends it, Shift-Enter starts a line.
type Composer struct {
	Editor widget.Editor
	Hint   string
	Busy   bool // a reply runs: the button stops it
	send   widget.Clickable
}

// Send sends what is written, as its button does.
func (c *Composer) Send() { c.send.Click() }

// Update is the message sent this frame, if any, and whether the reply was
// stopped. A sent message leaves the box.
func (c *Composer) Update(gtx layout.Context) (sent string, stop bool) {
	c.Editor.Submit = true
	for {
		ev, ok := c.Editor.Update(gtx)
		if !ok {
			break
		}
		if e, ok := ev.(widget.SubmitEvent); ok && !c.Busy {
			sent = strings.TrimSpace(e.Text)
		}
	}
	if c.send.Clicked(gtx) {
		if c.Busy {
			return "", true
		}
		sent = strings.TrimSpace(c.Editor.Text())
	}
	if sent != "" {
		c.Editor.SetText("")
	}
	return sent, false
}

// Composer lays out c, with tools, such as an attach button and menus, in the
// line under the text.
func (th *Theme) Composer(gtx layout.Context, c *Composer, tools ...layout.FlexChild) layout.Dimensions {
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	edge, icon, title := th.Stroke2, "arrow_up", "Send"
	if gtx.Focused(&c.Editor) {
		edge = th.Stroke1
	}
	if c.Busy {
		icon, title = "stop", "Stop"
	}
	return th.typeBox(gtx, &c.Editor, func(gtx layout.Context) layout.Dimensions {
		return Panel(gtx, th.Bg1, edge, RadiusL+SpaceXS, layout.Inset{Top: SpaceM, Bottom: SpaceMNudge, Left: SpaceMNudge, Right: SpaceMNudge}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y, gtx.Sp(Body)*10)
					return layout.Inset{Left: SpaceS, Right: SpaceS, Bottom: SpaceMNudge}.Layout(gtx, th.Editor(&c.Editor, c.Hint).Layout)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					kids := append(tools[:len(tools):len(tools)], layout.Flexed(1, layout.Spacer{}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if !c.Busy && strings.TrimSpace(c.Editor.Text()) == "" {
							gtx = gtx.Disabled()
						}
						return th.IconButton(gtx, &c.send, Primary, icon, title, true)
					}))
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
				}))
		})
	})
}
