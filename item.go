package rime

import (
	"image"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Item is one thing in a list: a row of a Group (th.Item), or a row of a
// list to pick from (th.ListItem). In a disabled gtx it is dim.
type Item struct {
	Icon string        // before its name
	Lead layout.Widget // in place of Icon: a Spinner, or nothing drawn, to line up with the row above
	Name string
	// About is a few quieter words under the name. Err is what is wrong, in
	// red, and takes the place of About.
	About, Err string
	Ends       []layout.Widget   // at the right end: controls, a Status
	Click      *widget.Clickable // a press anywhere beside Ends, nil for none
	Open       bool              // in a Group: what the press shows is there, under it
}

// Item is it as a row of a Group. With Click it has an arrow, which points
// down while it is Open; the app puts what it opens in the next row.
func (th *Theme) Item(it Item) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		m := op.Record(gtx.Ops)
		d := atLeast(gtx, 50, layout.Inset{Left: 16, Right: 12}, func(gtx layout.Context) layout.Dimensions {
			return th.itemFace(gtx, it, false)
		})
		call := m.Stop()
		const gap = 4 // off the edge of the group, with corners that follow it
		th.itemPress(gtx, it, d.Size, gap, max(RadiusL-gap, 0), false)
		call.Add(gtx.Ops)
		return d
	}
}

// twoLines is the height of a ListItem with something under its name.
const twoLines unit.Dp = 50

// ListItem lays out it as a row of a list, as wide as the list, each text on
// one line.
func (th *Theme) ListItem(gtx layout.Context, it Item, picked bool) layout.Dimensions {
	h := RowHeight
	if it.About != "" || it.Err != "" {
		h = twoLines
	}
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(h))
	th.itemPress(gtx, it, size, 0, RadiusM, picked)
	in, g := gtx.Dp(12), gtx
	defer op.Offset(image.Pt(in, 0)).Push(gtx.Ops).Pop()
	g.Constraints = layout.Exact(image.Pt(size.X-in-gtx.Dp(8), size.Y))
	Middle(g, func(gtx layout.Context) layout.Dimensions { return th.itemFace(gtx, it, true) })
	return layout.Dimensions{Size: size}
}

// itemPress is what takes the press on an item, under all that is on it, so
// the controls there take their own.
func (th *Theme) itemPress(gtx layout.Context, it Item, size image.Point, gap, r unit.Dp, picked bool) {
	defer th.dim(gtx)()
	in := gtx.Dp(gap)
	size = size.Sub(image.Pt(2*in, 2*in))
	defer op.Offset(image.Pt(in, in)).Push(gtx.Ops).Pop()
	if picked {
		Fill(gtx, size, r, th.Picked)
	} else if it.Click != nil && it.Click.Hovered() && gtx.Enabled() {
		Fill(gtx, size, r, th.Hover)
	}
	if it.Click == nil {
		return
	}
	gtx.Constraints = layout.Exact(size)
	th.press(gtx, it.Click, semantic.Button, it.Name, r, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(picked).Add(gtx.Ops)
		return layout.Dimensions{Size: size}
	})
}

// leadWidth is the room for an item's icon, so the names under each other
// line up.
const leadWidth unit.Dp = 18

// itemFace is what an item shows. In a list each text is one line. In a Group
// they wrap, and the controls go under them where the text would get too
// narrow beside them. Each part is dim by itself, as the controls are.
func (th *Theme) itemFace(gtx layout.Context, it Item, list bool) layout.Dimensions {
	full := gtx.Constraints.Max.X
	gtx.Constraints.Min = image.Point{}
	var lead, arrow, gap layout.Widget
	if it.Lead != nil || it.Icon != "" {
		lead = func(gtx layout.Context) layout.Dimensions {
			defer th.dim(gtx)()
			gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(leadWidth), gtx.Dp(leadWidth)))
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if it.Lead != nil {
					return it.Lead(gtx)
				}
				return Icon(gtx, it.Icon, leadWidth, th.Fg2)
			})
		}
		gap = layout.Spacer{Width: 12}.Layout
	}
	if it.Click != nil && !list {
		icon := "chevron_right"
		if it.Open {
			icon = "chevron_down"
		}
		arrow = func(gtx layout.Context) layout.Dimensions {
			defer th.dim(gtx)()
			return layout.Inset{Left: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 16, th.Fg3) })
		}
	}
	room := full
	if lead != nil {
		room -= gtx.Dp(leadWidth) + gtx.Dp(12)
	}
	if arrow != nil {
		room -= gtx.Dp(26)
	}
	text := func(gtx layout.Context) layout.Dimensions { return th.itemText(gtx, it, list) }
	ctl := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
	if len(it.Ends) > 0 {
		g := gtx
		g.Constraints.Max.X = room
		m := op.Record(gtx.Ops)
		d := ends(it.Ends)(g)
		call := m.Stop()
		ctl = func(gtx layout.Context) layout.Dimensions {
			call.Add(gtx.Ops)
			return d
		}
		if beside := room - d.Size.X - gtx.Dp(16); !list && beside < gtx.Dp(160) && th.itemWidth(gtx, it) > beside {
			text = func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.itemText(gtx, it, list) }),
					layout.Rigid(ctl),
					layout.Rigid(layout.Spacer{Height: 10}.Layout))
			}
			return line(gtx, full, lead, gap, text, arrow)
		}
	}
	return line(gtx, full, lead, gap, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Right: 16}.Layout(gtx, text)
	}, ctl, arrow)
}

// line lays out ws in a line of the width given, all of it that is left for
// the third, and nothing for a nil one.
func line(gtx layout.Context, width int, ws ...layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
	var kids []layout.FlexChild
	for i, w := range ws {
		switch {
		case w == nil:
		case i == 2:
			kids = append(kids, layout.Flexed(1, w))
		default:
			kids = append(kids, layout.Rigid(w))
		}
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
}

func (th *Theme) itemText(gtx layout.Context, it Item, list bool) layout.Dimensions {
	defer th.dim(gtx)()
	name, about := th.Text(Body, th.Fg1, it.Name), th.Text(Caption, th.Fg3, it.About)
	if it.Err != "" {
		about = th.Text(Caption, th.Danger, it.Err)
	}
	var in layout.Inset
	if list {
		name.MaxLines, about.MaxLines = 1, 1
	} else {
		in = layout.Inset{Top: 7, Bottom: 8}
	}
	return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		kids := []layout.FlexChild{layout.Rigid(name.Layout)}
		if about.Text != "" {
			kids = append(kids, layout.Rigid(about.Layout))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	})
}

// itemWidth is how wide an item's texts are when they do not wrap.
func (th *Theme) itemWidth(gtx layout.Context, it Item) int {
	m := op.Record(gtx.Ops)
	defer m.Stop()
	gtx.Constraints = layout.Constraints{Max: image.Pt(1e6, 1e6)}
	return th.itemText(gtx, it, true).Size.X
}

// ends lays out ws in a line, with room between them.
func ends(ws []layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		kids := make([]layout.FlexChild, 0, 2*len(ws))
		for i, w := range ws {
			if i > 0 {
				kids = append(kids, layout.Rigid(layout.Spacer{Width: 10}.Layout))
			}
			kids = append(kids, layout.Rigid(w))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	}
}

// Status is how something is, in a word after a dot in the color of t.
func (th *Theme) Status(t Tone, label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		defer th.dim(gtx)()
		_, fg, _ := th.tone(t)
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Dp(8), gtx.Dp(8))
				Fill(gtx, size, pill, fg)
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(layout.Spacer{Width: 7}.Layout),
			layout.Rigid(th.Line(Caption, th.Fg2, label).Layout))
	}
}

// Heading is the title over a Group, with a few words about it under the
// title and actions at its right end. The Group under it gets no title.
func (th *Theme) Heading(gtx layout.Context, title, about string, acts ...layout.Widget) layout.Dimensions {
	return layout.Inset{Left: 4, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				defer th.dim(gtx)()
				kids := []layout.FlexChild{layout.Rigid(th.Strong(Body, th.Fg1, title).Layout)}
				if about != "" {
					kids = append(kids, layout.Rigid(th.Text(Caption, th.Fg3, about).Layout))
				}
				return layout.Inset{Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
				})
			}),
			layout.Rigid(ends(acts)))
	})
}
