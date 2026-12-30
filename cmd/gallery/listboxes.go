package main

import (
	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// boxes is the state of the lists to pick from.
type boxes struct{ one, several, ticks rime.Listbox }

func newBoxes() boxes {
	return boxes{
		one:     rime.Listbox{Title: "City", Picked: []string{"Hanoi"}},
		several: rime.Listbox{Title: "Cities", Several: true, Picked: []string{"Hanoi", "Hue"}},
		ticks:   rime.Listbox{Title: "Toppings", Several: true, Ticks: true, Picked: []string{"Basil"}},
	}
}

var toppings = []rime.MenuItem{{Label: "Basil"}, {Label: "Mushrooms"}, {Label: "Olives"}, {Label: "Pineapple", Off: true}, {Label: "Tomatoes"}}

func (g *gallery) listboxes() []row {
	box := func(l *rime.Listbox, items []rime.MenuItem) layout.Widget {
		return wide(260, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.Y = gtx.Dp(196)
			return rime.Panel(gtx, g.th.Bg2, g.th.Stroke2, rime.RadiusL, layout.UniformInset(rime.SpaceSNudge), func(gtx layout.Context) layout.Dimensions {
				d, _ := g.th.Listbox(gtx, l, items)
				return d
			})
		})
	}
	return []row{
		{name: "Listbox", states: []layout.Widget{box(&g.boxes.one, cities)}},
		{name: "Several, as in Finder", under: true, states: []layout.Widget{box(&g.boxes.several, cities)}},
		{name: "Several, with ticks", under: true, states: []layout.Widget{box(&g.boxes.ticks, toppings)}},
	}
}
