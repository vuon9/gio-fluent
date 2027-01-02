package main

import (
	"cmp"
	"runtime"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// The command palette: everything the gallery can do, found by typing. It
// opens from every page.

type command struct {
	rime.MenuItem
	do func()
}

func (g *gallery) commands() []command {
	head := func(s string) command { return command{MenuItem: rime.MenuItem{Label: s, Heading: true}} }
	cmds := []command{head("Go to")}
	for _, p := range g.pages() {
		cmds = append(cmds, command{rime.MenuItem{Icon: p.icon, Label: p.name}, func() { g.open(p.name) }})
	}
	cmds = append(cmds, head("Do"),
		command{rime.MenuItem{Icon: "compose", Label: "New agent session"}, func() { g.newSession(); g.open("Agent chat") }},
		command{rime.MenuItem{Icon: "branch_fork", Label: "New project"}, func() { g.form = newForm(); g.open("Form") }},
		command{rime.MenuItem{Icon: "warning", Label: "Show the failed runs"}, func() { g.runs = newRuns(); g.runs.only = 3; g.open("Table") }},
		command{rime.MenuItem{Icon: "alert", Label: "Send a test notification"}, func() {
			g.toasts.Add(rime.Toast{Tone: rime.Success, Title: "It works", Text: "Sent from the command palette.", For: 5 * time.Second})
		}}, head("Look"))
	// Each of these has its choices in a list of its own.
	choose := func(name, icon string, names []string, at int, do func(i int)) {
		it := rime.MenuItem{Icon: icon, Label: name}
		for i, n := range names {
			it.Sub = append(it.Sub, rime.MenuItem{Label: n, Checked: i == at})
		}
		cmds = append(cmds, command{it, func() { do(g.palette.SubPath[0]) }})
	}
	choose("Theme", "settings", themes, g.look.dark, func(i int) { g.look.dark = i })
	accents := make([]string, len(hues))
	for i, h := range hues {
		accents[i] = h.name
	}
	choose("Accent", "image", accents, g.look.hue, func(i int) { g.look.hue = i })
	choose("Color scheme", "image", schemeNames(), g.look.scheme, g.setScheme)
	choose("Code theme", "document_text", codeThemeNames(), g.look.code, func(i int) { g.look.code = i })
	return cmds
}

// paletteKey is how the shortcut that opens it is written.
func paletteKey() string {
	if runtime.GOOS == "darwin" || key.ModShortcut == key.ModCommand {
		return "⌘K"
	}
	return "Ctrl+K"
}

func (g *gallery) paletteLayer(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(key.Filter{Required: key.ModShortcut, Name: "K"})
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press && !g.dialog.Open {
			g.palette.Show()
		}
	}
	if !g.palette.Open {
		return
	}
	cmds := g.commands()
	items := make([]rime.MenuItem, len(cmds))
	for i, c := range cmds {
		items[i] = c.MenuItem
	}
	g.palette.Flat = g.on["flat"]
	if i := g.th.Palette(gtx, &g.palette, items); i >= 0 {
		cmds[i].do()
		gtx.Execute(op.InvalidateCmd{})
	}
}

func (g *gallery) palettePage(gtx layout.Context) layout.Dimensions {
	th := g.th
	if g.btn("open palette").Clicked(gtx) {
		g.palette.Show()
		gtx.Execute(op.InvalidateCmd{})
	}
	return g.pane(gtx, "Command palette", func(gtx layout.Context) layout.Dimensions {
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(th.Strong(rime.Subtitle, th.Fg1, "Everything here, a few letters away").Layout),
				layout.Rigid(layout.Spacer{Height: rime.SpaceSNudge}.Layout),
				layout.Rigid(th.Text(rime.Body, th.Fg2, "Press "+paletteKey()+" on any page, then type what you want, such as \"failed\" or \"rose\".").Layout),
				layout.Rigid(layout.Spacer{Height: rime.SpaceL}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, g.btn("open palette"), rime.Primary, "search", "Open the palette")
				}),
				layout.Rigid(layout.Spacer{Height: rime.SpaceXL}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(rime.SpaceM)}.Layout(gtx,
						layout.Rigid(th.Text(rime.Body, th.Fg2, "All lists in one").Layout), layout.Rigid(g.flip("flat")))
				}))
		})
	})
}

// spotlightPage has the Spotlight in the page. Command spotlight has it in a window
// of its own, as an app would.
func (g *gallery) spotlightPage(gtx layout.Context) layout.Dimensions {
	th := g.th
	return g.pane(gtx, "Spotlight", func(gtx layout.Context) layout.Dimensions {
		return layout.N.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-2*gtx.Dp(rime.SpaceXL), gtx.Dp(640))
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(layout.Spacer{Height: rime.SpaceXL}.Layout),
				layout.Rigid(th.Text(rime.Body, th.Fg2, "Type the name of a page, or press Down to see all of them. On macOS, go run ./cmd/spotlight opens one over any app.").Layout),
				layout.Rigid(layout.Spacer{Height: rime.SpaceL}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					pages := g.pages()
					items := make([]rime.MenuItem, len(pages))
					group := ""
					for i, p := range pages {
						group = cmp.Or(p.group, group)
						items[i] = rime.MenuItem{Icon: p.icon, Label: p.name, Key: group}
					}
					return th.Float(gtx, th.Frosted, layout.Inset{}, func(gtx layout.Context) layout.Dimensions {
						d, at := th.Spotlight(gtx, &g.spot, items)
						if at >= 0 {
							g.open(pages[at].name)
						}
						if !g.spot.Open {
							g.spot.Show()
							gtx.Execute(op.InvalidateCmd{})
						}
						return d
					})
				}))
		})
	})
}
