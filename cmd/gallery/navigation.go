package main

import (
	"image"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// navigation is a navigation menu as at the top of a website: a Toolbar with
// links, and with a Popover for each group of links.
type navigation struct {
	bar          rime.Toolbar
	parts, learn rime.Popover
	at           string // the page that is shown
}

func newNavigation() navigation {
	return navigation{bar: rime.Toolbar{Title: "Pages"}, parts: rime.Popover{Hover: true, Width: 520}, learn: rime.Popover{Hover: true, Width: 300}, at: "Overview"}
}

func (g *gallery) navigationRow() row {
	th, n := g.th, &g.navigation
	link := func(name string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			b := g.btn("go to " + name)
			if b.Clicked(gtx) {
				n.at = name
			}
			return th.Button(gtx, b, rime.Subtle, "", name)
		}
	}
	// group is a button with a card of links, in columns.
	group := func(p *rime.Popover, name string, columns int, pages []rime.Item) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			for i := range pages {
				pages[i].Click = g.btn("go to " + pages[i].Name)
				if pages[i].Click.Clicked(gtx) {
					n.at, p.Open = pages[i].Name, false
				}
			}
			return th.Popover(gtx, p, func(gtx layout.Context) layout.Dimensions {
				return th.Button(gtx, &p.Button, rime.Subtle, "chevron_down", name)
			}, func(gtx layout.Context) layout.Dimensions {
				cols := make([]layout.FlexChild, columns)
				for c := range cols {
					cols[c] = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						var rows []layout.FlexChild
						for i := c; i < len(pages); i += columns {
							rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.ListItem(gtx, pages[i], pages[i].Name == n.at)
							}))
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
					})
				}
				return layout.Flex{}.Layout(gtx, cols...)
			})
		}
	}
	parts := group(&n.parts, "Parts", 2, []rime.Item{
		{Icon: "play", Name: "Buttons", About: "With text, an icon or both"}, {Icon: "rename", Name: "Text fields", About: "Also for a sign-in code"},
		{Icon: "more_horizontal", Name: "Menus", About: "With sub menus and ticks"}, {Icon: "alert", Name: "Notifications", About: "They follow a task"},
		{Icon: "list", Name: "Lists", About: "Fast with 500,000 rows"}, {Icon: "data_bar_vertical", Name: "Charts", About: "Lines and bars"}})
	learn := group(&n.learn, "Learn", 1, []rime.Item{
		{Icon: "notebook", Name: "First window", About: "What every app starts with"}, {Icon: "settings", Name: "Colors and glass", About: "Make it look like your app"}})
	return row{name: "Navigation menu", states: []layout.Widget{wide(480, func(gtx layout.Context) layout.Dimensions {
		return rime.Panel(gtx, th.Bg2, th.Stroke2, rime.RadiusL, layout.UniformInset(6), func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return th.Toolbar(gtx, &n.bar, link("Overview"), parts, learn, link("Contact"))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: rime.SpaceM, Bottom: rime.SpaceMNudge, Left: rime.SpaceM}.Layout(gtx, th.Text(rime.Body, th.Fg2, "You are at "+n.at+".").Layout)
				}))
		})
	})}}
}
