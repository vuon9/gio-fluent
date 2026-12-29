package main

import (
	"fmt"
	"math"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// The charts: bars for one and for two series, below zero too, and lines, one
// of them with a gap.

func newCharts() []*rime.Chart {
	dollars := func(v float64) string {
		if v < 0 {
			return "-$" + number(int(-v))
		}
		return "$" + number(int(v))
	}
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	days := rime.Chart{Title: "Runs a day", Series: []rime.Series{{Name: "Done"}, {Name: "Failed"}, {Name: "Stopped"}}}
	for i := range 30 {
		days.Labels = append(days.Labels, fmt.Sprint("Dec ", i+1))
		wave := math.Sin(float64(i) / 3)
		for s, v := range []float64{52 + 14*wave + float64(i*7%11), 14 - 5*wave + float64(i*5%7), 5 + float64(i*3%5)} {
			if s == 0 && (i == 12 || i == 13) {
				v = math.NaN() // the runner was off
			}
			days.Series[s].Values = append(days.Series[s].Values, math.Round(v))
		}
	}
	return []*rime.Chart{
		{Title: "Spending by category", Labels: []string{"Rent", "Food", "Travel", "Health", "Fun", "Other"}, Format: dollars,
			Series: []rime.Series{{Values: []float64{1450, 620, 340, 180, 260, 95}}}},
		&days,
		{Title: "Money in and out", Labels: months, Format: dollars, Series: []rime.Series{
			{Name: "In", Values: []float64{3200, 3200, 3450, 3200, 3200, 3900, 3200, 3200, 3300, 3200, 3200, 4800}},
			{Name: "Out", Values: []float64{2700, 2450, 2900, 3350, 2600, 2750, 3900, 3100, 2500, 2650, 2900, 4100}}}},
		{Title: "Saved each month", Labels: months, Format: dollars,
			Series: []rime.Series{{Values: []float64{500, 750, 550, -150, 600, 1150, -700, 100, 800, 550, 300, 700}}}},
	}
}

func (g *gallery) chartPage(gtx layout.Context) layout.Dimensions {
	th := g.th
	return g.pane(gtx, "Charts", func(gtx layout.Context) layout.Dimensions {
		return g.scrolled(gtx, g.list("charts"), 780, len(g.charts), func(gtx layout.Context, i int) layout.Dimensions {
			c := g.charts[i]
			return layout.Inset{Top: 20, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(th.Strong(rime.Body, th.Fg1, c.Title).Layout),
					layout.Rigid(layout.Spacer{Height: 12}.Layout),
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
