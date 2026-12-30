package main

import (
	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// bars is the state of the toolbars.
type bars struct {
	across, named, upright rime.Toolbar
	sort, filter           rime.Menu
	by, view               int
	find                   rime.Field
	look, left             rime.Search
	right                  rime.Toolbar
	slim                   rime.Toolbar
	side                   rime.Toolbar
}

func newBars() bars {
	return bars{
		across:  rime.Toolbar{Title: "Files", OffToo: true},
		named:   rime.Toolbar{Title: "Project", Icons: true},
		slim:    rime.Toolbar{Title: "Notes"},
		right:   rime.Toolbar{Title: "Note"},
		side:    rime.Toolbar{Title: "Note", Upright: true},
		upright: rime.Toolbar{Title: "Tools", Upright: true},
		sort:    rime.Menu{Title: "Sort by"},
		filter:  rime.Menu{Title: "Filter"},
		find:    rime.Field{Hint: "Find", Icon: "search", Small: true},
	}
}

func (g *gallery) toolbars() []row {
	th, b := g.th, &g.bars
	tool := func(icon, title string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, g.btn("bar "+icon), rime.Subtle, icon, title, false)
		}
	}
	views := func(gtx layout.Context) layout.Dimensions {
		labels := []string{"List", "Grid"}
		return th.Segmented(gtx, g.choice(gtx, "bar view", &b.view, labels), labels, nil, b.view)
	}
	sort := func(gtx layout.Context) layout.Dimensions {
		var items []rime.MenuItem
		for i, name := range []string{"Name", "Date", "Size"} {
			items = append(items, rime.MenuItem{Label: name, Checked: i == b.by})
		}
		d, i := th.Menu(gtx, &b.sort, "", "Sort", items, false)
		if i >= 0 {
			b.by = i
		}
		return d
	}
	across := func(gtx layout.Context) layout.Dimensions {
		return th.Toolbar(gtx, &b.across, tool("add", "New"), tool("copy", "Copy"), off(tool("delete", "Delete")), nil, views, nil, sort,
			wide(120, func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &b.find) }))
	}
	button := func(icon, label string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, g.btn("bar named "+icon), rime.Subtle, icon, label)
		}
	}
	filter := func(gtx layout.Context) layout.Dimensions {
		d, _ := th.Menu(gtx, &b.filter, "filter", "Filter", []rime.MenuItem{{Label: "All files", Checked: true}, {Label: "Only mine"}}, false)
		return d
	}
	named := func(gtx layout.Context) layout.Dimensions {
		return th.Toolbar(gtx, &b.named, button("add", "New"), button("copy", "Copy"), nil, filter, button("settings", "Settings"))
	}
	slim := func(gtx layout.Context) layout.Dimensions {
		return th.Toolbar(gtx, &b.slim, tool("compose", "Write"), tool("archive", "Archive"), nil, func(gtx layout.Context) layout.Dimensions { return th.Search(gtx, &b.look) })
	}
	// At the right side it opens to the left, and what is beside it stays.
	right := wide(400, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(layout.Spacer{Width: rime.SpaceMNudge}.Layout),
			layout.Flexed(1, th.Strong(rime.Body, th.Fg1, "Notes").Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.Toolbar(gtx, &b.right, func(gtx layout.Context) layout.Dimensions { return th.Search(gtx, &b.left) }, nil,
					tool("copy", "Copy"), tool("settings", "Settings"))
			}))
	})
	upright := func(gtx layout.Context) layout.Dimensions {
		return th.Toolbar(gtx, &b.upright, tool("rename", "Rename"), tool("pin", "Pin to the top"), nil, tool("settings", "Settings"))
	}
	side := func(gtx layout.Context) layout.Dimensions {
		return th.Toolbar(gtx, &b.side, button("folder", "Open"), button("compose", "Write"), button("archive", "Archive"), nil, button("delete", "Delete"))
	}
	card := func(w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return rime.Panel(gtx, th.Bg2, th.Stroke2, rime.RadiusL, layout.UniformInset(rime.SpaceSNudge), w)
		}
	}
	return []row{
		{name: "Toolbar", states: []layout.Widget{card(across)}},
		{name: "Stops at the ends", under: true, states: []layout.Widget{g.flip("noloop"), th.Text(rime.Caption, th.Fg3, "The arrow keys do not go around, in all of the gallery").Layout}},
		{name: "With text", under: true, states: []layout.Widget{card(named)}},
		{name: "A search that opens", under: true, states: []layout.Widget{card(slim)}},
		{name: "And to the left", under: true, states: []layout.Widget{card(right)}},
		{name: "Upright", under: true, states: []layout.Widget{card(upright), card(side)}},
	}
}
