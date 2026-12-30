package rime

import (
	"image"
	"image/color"
	"slices"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Check draws a checkbox's box, for a row that is itself what is clicked.
func (th *Theme) Check(gtx layout.Context, on bool) layout.Dimensions {
	return th.check(gtx, on, false)
}

// check is a checkbox's box, with a line in it when only some of what it is
// for is on.
func (th *Theme) check(gtx layout.Context, on, some bool) layout.Dimensions {
	icon := "checkmark"
	if some {
		icon = "subtract"
	}
	return th.mark(gtx, on || some, min(RadiusM, roundMark), func(gtx layout.Context) { Icon(gtx, icon, icon14, th.OnBrand) })
}

func (th *Theme) mark(gtx layout.Context, on bool, r unit.Dp, in func(gtx layout.Context)) layout.Dimensions {
	size := image.Pt(gtx.Dp(markSize), gtx.Dp(markSize))
	if !on {
		Fill(gtx, size, r, th.Bg1)
		Border(gtx, size, r, th.Fg3)
		return layout.Dimensions{Size: size}
	}
	Fill(gtx, size, r, th.onFill())
	defer op.Offset(image.Pt(gtx.Dp(markIn), gtx.Dp(markIn))).Push(gtx.Ops).Pop()
	in(gtx)
	return layout.Dimensions{Size: size}
}

// Checkbox is a choice of its own, on or off. In a disabled gtx it is dim.
func (th *Theme) Checkbox(gtx layout.Context, c *widget.Clickable, on bool, label string) layout.Dimensions {
	return th.choice(gtx, c, semantic.CheckBox, on, label, func(gtx layout.Context) layout.Dimensions { return th.Check(gtx, on) })
}

// CheckAll is the checkbox over a group of others: on when all of them are,
// with a line in it when some are. on is how many are, of those that can be
// changed. After a click on it, set each of them to on < of. Take the clicks on
// the others before this one is drawn, so that it counts what is on now. For a
// group in a group, count what is in both. With a CheckGroup, more clicks bring back
// those that were on.
func (th *Theme) CheckAll(gtx layout.Context, c *widget.Clickable, on, of int, label string) layout.Dimensions {
	all := on > 0 && on == of
	return th.choice(gtx, c, semantic.CheckBox, all, label, func(gtx layout.Context) layout.Dimensions {
		return th.check(gtx, all, on > 0 && !all)
	})
}

// CheckGroup is for a CheckAll that remembers. Each click on it goes on from some to
// all, to none, and back to the same some.
type CheckGroup struct {
	some []bool // those that were on, when it was only some
	left []bool // what the last click left
}

// Click changes on, which is whether each of the group is on, for a click on its
// CheckAll.
func (g *CheckGroup) Click(on []bool) {
	n := 0
	for _, o := range on {
		if o {
			n++
		}
	}
	if !slices.Equal(on, g.left) { // someone changed them one by one since
		g.some = nil
	}
	switch {
	case n > 0 && n < len(on):
		g.some = slices.Clone(on)
	case n == 0 && g.some != nil:
		copy(on, g.some)
		g.left = slices.Clone(on)
		return
	}
	for i := range on {
		on[i] = n < len(on)
	}
	g.left = slices.Clone(on)
}

// Radio is one choice of a few, of which one is picked. Call Arrows before
// them, so that the arrow keys pick the next. In a disabled gtx it is dim.
func (th *Theme) Radio(gtx layout.Context, c *widget.Clickable, on bool, label string) layout.Dimensions {
	return th.choice(gtx, c, semantic.RadioButton, on, label, func(gtx layout.Context) layout.Dimensions {
		return th.mark(gtx, on, pill, func(gtx layout.Context) {
			defer op.Offset(image.Pt(gtx.Dp((markSize-dotSize)/2-markIn), gtx.Dp((markSize-dotSize)/2-markIn))).Push(gtx.Ops).Pop()
			Fill(gtx, image.Pt(gtx.Dp(dotSize), gtx.Dp(dotSize)), pill, th.OnBrand)
		})
	})
}

func (th *Theme) choice(gtx layout.Context, c *widget.Clickable, class semantic.ClassOp, on bool, label string, box layout.Widget) layout.Dimensions {
	if th.l.fixed {
		return th.asFixed(gtx, c, RadiusC, func(gtx layout.Context) layout.Dimensions { return th.choice(gtx, c, class, on, label, box) })
	}
	defer th.dim(gtx)()
	gtx.Constraints.Min = image.Point{}
	return th.press(gtx, c, class, "", RadiusC, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		return tall(SmallHeight, layout.Inset{Left: SpaceSNudge, Right: SpaceMNudge}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(box),
				layout.Rigid(layout.Spacer{Width: SpaceS}.Layout), layout.Rigid(th.Text(Body, th.Fg1, label).Layout))
		})(gtx)
	})
}

// Stepper changes a value a step at a time: less, the value, more. In what
// it counts, what names the buttons for screen readers. In a disabled gtx it is
// dim.
func (th *Theme) Stepper(gtx layout.Context, less, more *widget.Clickable, value, what string) layout.Dimensions {
	if th.l.fixed {
		return th.asFixed(gtx, less, RadiusC, func(gtx layout.Context) layout.Dimensions { return th.Stepper(gtx, less, more, value, what) })
	}
	track, text := th.Control, th.Fg1
	if th.off(gtx) {
		track, text = th.Hover, th.Disabled
	}
	side := func(c *widget.Clickable, icon, name string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.press(gtx, c, semantic.Button, name+" "+what, RadiusC, func(gtx layout.Context) layout.Dimensions {
				bg, fg := th.buttonPaint(gtx, c, Subtle)
				return box(gtx, ControlHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon14, fg) })
			})
		})
	}
	return th.shell(gtx, track, func(bg color.NRGBA) layout.Dimensions {
		return box(gtx, ControlHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				side(less, "subtract", "Less"),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(stepperWide)
					return layout.Center.Layout(gtx, th.Line(Body, text, value).Layout)
				}),
				side(more, "add", "More"))
		})
	})
}
