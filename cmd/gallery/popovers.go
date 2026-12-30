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
	sides     [4]rime.Popover
	state     int
	since     rime.DatePicker
	mine      bool
}

func newFilters() runFilters {
	f := runFilters{help: rime.Popover{Hover: true, Side: rime.PopoverRight, Align: layout.Middle, Width: 240}, since: rime.DatePicker{Title: "Since", Hint: "Any day"}}
	for i := range f.sides {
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
		}, th.Text(rime.Body, th.Fg2, "One time that an agent works on a task, from your message to its answer.").Layout)
	}
	sides := make([]layout.Widget, len(f.sides))
	for i, name := range []string{"Below", "Above", "Left", "Right"} {
		sides[i] = func(gtx layout.Context) layout.Dimensions {
			p := &f.sides[i]
			return th.Popover(gtx, p, func(gtx layout.Context) layout.Dimensions {
				return th.Button(gtx, &p.Button, rime.Standard, "", name)
			}, th.Text(rime.Body, th.Fg2, "Here, if there is room").Layout)
		}
	}
	return []row{
		{name: "Popover", states: []layout.Widget{first}},
		{name: "Opens on hover", under: true, states: []layout.Widget{help}},
		{name: "On any side", under: true, states: sides},
	}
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
			return layout.Inset{Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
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
		layout.Rigid(layout.Spacer{Height: 12}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Spacing: layout.SpaceStart}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, g.btn("clear filters"), rime.Subtle, "", "Clear")
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, g.btn("filters done"), rime.Primary, "", "Done")
				}))
		}))
}
