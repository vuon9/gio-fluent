package main

import (
	"image"
	"strconv"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// runFilters is what is set on the card of the first popover.
type runFilters struct {
	pop, help rime.Popover
	look      rime.Popover
	sides     [4]rime.Popover
	arrows    [4]rime.Popover
	through   rime.Popover
	answer    rime.Selectable
	state     int
	since     rime.DatePicker
	mine      bool
}

func newFilters() runFilters {
	f := runFilters{help: rime.Popover{Hover: true, Side: rime.PopoverRight, Align: layout.Middle, Width: 240}, look: rime.Popover{Preview: true}, since: rime.DatePicker{Title: "Since", Hint: "Any day"}}
	f.through = rime.Popover{Through: true, Width: 240}
	for i := range f.sides {
		f.arrows[i] = rime.Popover{Side: rime.PopoverSide(i), Align: layout.Middle, Arrow: true, Hover: true}
		f.sides[i] = rime.Popover{Side: rime.PopoverSide(i), Align: layout.Middle}
	}
	return f
}

var runStates = []string{"Any state", "Running", "Done", "Failed"}

func (g *gallery) popovers() []row {
	th, f := g.th, &g.pops
	set := 0
	for _, on := range []bool{f.state > 0, !f.since.Value.IsZero(), f.mine} {
		if on {
			set++
		}
	}
	label := "Filters"
	if set > 0 {
		label += ", " + strconv.Itoa(set) + " set"
	}
	first := func(gtx layout.Context) layout.Dimensions {
		return th.Popover(gtx, &f.pop, func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &f.pop.Button, rime.Standard, "filter", label)
		}, g.filterCard)
	}
	help := func(gtx layout.Context) layout.Dimensions {
		return th.Popover(gtx, &f.help, func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &f.help.Button, rime.Subtle, "info", "What is a run?")
		}, g.reads(&f.answer, th.Text(rime.Body, th.Fg2, "One time that an agent works on a task, from your message to its answer.")))
	}
	four := func(ps *[4]rime.Popover, text string) []layout.Widget {
		ws := make([]layout.Widget, len(ps))
		for i, name := range []string{"Below", "Above", "Left", "Right"} {
			ws[i] = func(gtx layout.Context) layout.Dimensions {
				p := &ps[i]
				return th.Popover(gtx, p, func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, &p.Button, rime.Standard, "", name)
				}, th.Text(rime.Body, th.Fg2, text).Layout)
			}
		}
		return ws
	}
	through := func(gtx layout.Context) layout.Dimensions {
		return th.Popover(gtx, &f.through, func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &f.through.Button, rime.Standard, "", "Open it")
		}, th.Text(rime.Body, th.Fg2, "Click any other button now. This closes, and that button is pressed too.").Layout)
	}
	tip := func(icon, title string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, g.btn("tip "+icon), rime.Standard, icon, title, false)
		}
	}
	tipAt := func(at rime.TipPlace, icon, title string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return th.Tips(gtx, at, tip(icon, title)) }
	}
	return []row{
		{name: "Popover", states: []layout.Widget{first}},
		{name: "Opens on hover", under: true, states: []layout.Widget{help}},
		{name: "On any side", under: true, states: four(&f.sides, "Here, if there is room")},
		{name: "With an arrow", under: true, states: four(&f.arrows, "The arrow points at the button")},
		{name: "The click goes through", under: true, states: []layout.Widget{through}},
		{name: "Cards glide", under: true, states: []layout.Widget{g.flip("glide"), th.Text(rime.Caption, th.Fg3, "From one button to the next, in all of the gallery").Layout}},
		{name: "Preview", under: true, states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			if f.look.Button.Clicked(gtx) {
				g.toasts.Add(rime.Toast{Text: "Your app would open vuon9/rime now."})
			}
			return th.Popover(gtx, &f.look, func(gtx layout.Context) layout.Dimensions {
				return th.Button(gtx, &f.look.Button, rime.Subtle, "", "vuon9/rime")
			}, g.previewCard)
		}}},
		{name: "Tooltip", states: []layout.Widget{tip("copy", "Copy"), tip("rename", "Rename"), tip("pin", "Pin to the top"), tip("delete", "Delete")}},
		{name: "At another side", under: true, states: []layout.Widget{
			tipAt(rime.TipOver, "add", "Over it"), tipAt(rime.TipLeft, "folder", "At its left"), tipAt(rime.TipRight, "archive", "At its right")}},
		{name: "At the pointer", under: true, states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			return th.Tips(gtx, rime.TipPointer, func(gtx layout.Context) layout.Dimensions {
				b := g.btn("tip picture")
				d := b.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return logo(gtx, 120) })
				th.TipFor(gtx, b, d, "It goes where the pointer goes", false)
				return d
			})
		}}},
		g.navigationRow(),
	}
}

// previewCard is a look at a project, with its picture.
func (g *gallery) previewCard(gtx layout.Context) layout.Dimensions {
	th := g.th
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return logo(gtx, 64) }),
		layout.Rigid(layout.Spacer{Width: rime.SpaceM}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(th.Strong(rime.Body, th.Fg1, "rime").Layout),
				layout.Rigid(layout.Spacer{Height: rime.SpaceXXS}.Layout),
				layout.Rigid(th.Text(rime.Caption, th.Fg2, "Parts for desktop apps in Go, with frosted glass").Layout),
				layout.Rigid(layout.Spacer{Height: rime.SpaceS}.Layout),
				layout.Rigid(th.Status(rime.Success, "All checks pass")))
		}))
}

// filterCard is a small form: a popover can hold menus and pickers too.
func (g *gallery) filterCard(gtx layout.Context) layout.Dimensions {
	th, f := g.th, &g.pops
	if g.btn("mine").Clicked(gtx) {
		f.mine = !f.mine
	}
	if g.btn("clear filters").Clicked(gtx) {
		f.state, f.mine, f.since.Value = 0, false, newFilters().since.Value
	}
	if g.btn("filters done").Clicked(gtx) {
		f.pop.Open = false
	}
	line := func(label string, w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: rime.SpaceMNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, th.Line(rime.Body, th.Fg1, label).Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return w(gtx)
					}))
			})
		})
	}
	gtx.Constraints.Min.X = min(gtx.Dp(280), gtx.Constraints.Max.X)
	gtx.Constraints.Max.X = gtx.Constraints.Min.X
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		line("State", g.pick("run state", &f.state, runStates)),
		line("Since", func(gtx layout.Context) layout.Dimensions {
			d, _ := th.DatePicker(gtx, &f.since)
			return d
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Checkbox(gtx, g.btn("mine"), f.mine, "Only mine")
		}),
		layout.Rigid(layout.Spacer{Height: rime.SpaceM}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Spacing: layout.SpaceStart}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, g.btn("clear filters"), rime.Subtle, "", "Clear")
				}),
				layout.Rigid(layout.Spacer{Width: rime.SpaceS}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, g.btn("filters done"), rime.Primary, "", "Done")
				}))
		}))
}
