package main

import (
	"fmt"
	"math"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// The charts: bars for one and for two series, below zero too, and lines, one
// of them with a gap. The first two move when their filter changes.

func newCharts() []*rime.Chart {
	dollars := func(v float64) string {
		if v < 0 {
			return "-$" + number(int(-v))
		}
		return "$" + number(int(v))
	}
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	days := rime.Chart{Title: "Runs a day", Animate: true, Series: []rime.Series{{Name: "Done"}, {Name: "Failed"}, {Name: "Stopped"}}}
	for i := range 30 {
		days.Labels = append(days.Labels, fmt.Sprint("Dec ", i+1))
		wave := math.Sin(float64(i) / 3)
		for s, v := range []float64{52 + 14*wave + float64(i*7%11), 14 - 5*wave + float64(i*5%7), 5 + float64(i*3%5)} {
			if i == 12 || i == 13 {
				v = math.NaN() // the runner was off
			}
			days.Series[s].Values = append(days.Series[s].Values, math.Round(v))
		}
	}
	return []*rime.Chart{
		{Title: "Spending by category", Labels: []string{"Rent", "Food", "Travel", "Health", "Fun", "Other"}, Format: dollars, Animate: true,
			Series: []rime.Series{{Values: spending[0]}}},
		&days,
		{Title: "Money in and out", Labels: months, Format: dollars, Series: []rime.Series{
			{Name: "In", Values: []float64{3200, 3200, 3450, 3200, 3200, 3900, 3200, 3200, 3300, 3200, 3200, 4800}},
			{Name: "Out", Values: []float64{2700, 2450, 2900, 3350, 2600, 2750, 3900, 3100, 2500, 2650, 2900, 4100}}}},
		{Title: "Saved each month", Labels: months, Format: dollars,
			Series: []rime.Series{{Values: []float64{500, 750, 550, -150, 600, 1150, -700, 100, 800, 550, 300, 700}}}},
	}
}

// chartFilters are the choices over the first two charts.
var chartFilters = [][]string{{"This month", "Last month", "This year"}, {"30 days", "14 days", "7 days"}}

// spending is by category, for each choice over it.
var spending = [][]float64{{1450, 620, 340, 180, 260, 95}, {1450, 540, 0, 310, 390, 120}, {17400, 7100, 4300, 2600, 3900, 1300}}

// filtered is chart i with what its filter leaves.
func (g *gallery) filtered(i int) *rime.Chart {
	c := g.charts[i]
	switch i {
	case 0:
		c.Series[0].Values = spending[g.filters[0]]
	case 1:
		all := newCharts()[1]
		from := []int{0, 16, 23}[g.filters[1]]
		c.Labels = all.Labels[from:]
		for s := range c.Series {
			c.Series[s].Values = all.Series[s].Values[from:]
		}
	}
	return c
}

func (g *gallery) chartPage(gtx layout.Context) layout.Dimensions {
	th := g.th
	return g.pane(gtx, "Charts", func(gtx layout.Context) layout.Dimensions {
		return g.scrolled(gtx, g.list("charts"), 780, len(g.charts), func(gtx layout.Context, i int) layout.Dimensions {
			filter := layout.Spacer{}.Layout
			if i < len(chartFilters) {
				names := chartFilters[i]
				bs := g.choice(gtx, "chart", &g.filters[i], names)
				filter = func(gtx layout.Context) layout.Dimensions {
					return g.th.Segmented(gtx, bs, names, names, g.filters[i])
				}
			}
			c := g.filtered(i)
			return layout.Inset{Top: rime.SpaceXL, Bottom: rime.SpaceM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, th.Strong(rime.Body, th.Fg1, c.Title).Layout),
							layout.Rigid(filter))
					}),
					layout.Rigid(layout.Spacer{Height: rime.SpaceM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if i == 1 {
							return th.LineChart(gtx, c)
						}
						return th.BarChart(gtx, c)
					}))
			})
		})
	})
}
