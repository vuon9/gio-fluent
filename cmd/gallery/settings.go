package main

import (
	"fmt"
	"image"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// The settings: groups of rows with a control each. Those under Look change
// the gallery itself.
func (g *gallery) settingsPage(gtx layout.Context) layout.Dimensions {
	th := g.th
	names := make([]string, len(hues))
	for i, h := range hues {
		names[i] = h.name
	}
	const lo, room = rime.MinOpacity, rime.MaxOpacity - rime.MinOpacity
	if g.opacity.Update(gtx) {
		g.look.opacity = lo + int(g.opacity.Value*room+.5)
	}
	g.opacity.Value = float32(g.look.opacity-lo) / room
	groups := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return th.Group(gtx, "Look",
				th.Setting("Theme", "", g.pick("set theme", &g.look.dark, themes)),
				th.Setting("Color scheme", "The accent, the glass and what is behind it", g.schemePicker),
				th.Setting("Accent", "The main button, and what is on", func(gtx layout.Context) layout.Dimensions {
					return g.pick("set accent", &g.look.hue, g.ofScheme(names))(gtx) // after a pick of the row above
				}),
				th.Setting("Code colors", "Of all code, in any color scheme", g.pick("set code", &g.look.code, codeThemeNames())),
				th.Setting("Corners", "Of the panes and all controls", func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: rime.SpaceM, Bottom: rime.SpaceMNudge}.Layout(gtx, g.corners)
				}),
				th.Setting("Size", "How much room everything takes", g.pick("set size", &g.look.size, rime.SizeNames)),
				th.Setting("Gap", "Between the panes", g.pick("set gap", &g.look.gap, rime.GapNames)),
				th.Setting("Smooth scrolling", "With a mouse wheel, and Page Up and Page Down", g.flip("smooth")))
		},
		g.linkGroup,
		func(gtx layout.Context) layout.Dimensions {
			return th.Group(gtx, "Window",
				th.Setting("Background", "What shows through the glass", g.pick("set room", &g.look.room, g.ofScheme(walls))),
				th.Setting("Opacity", "How solid the glass is", func(gtx layout.Context) layout.Dimensions {
					before := g.opacity.Value
					d := layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, &g.opacity, 180) }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Pt(gtx.Dp(50), 0)
							return layout.E.Layout(gtx, th.Line(rime.Body, th.Fg2, fmt.Sprintf("%d%%", g.look.opacity)).Layout)
						}))
					if g.opacity.Value != before {
						g.look.opacity = lo + int(g.opacity.Value*room+.5)
					}
					return d
				}))
		},
		func(gtx layout.Context) layout.Dimensions {
			if g.btn("smaller").Clicked(gtx) {
				g.textSize = max(g.textSize-1, 11)
			}
			if g.btn("larger").Clicked(gtx) {
				g.textSize = min(g.textSize+1, 20)
			}
			return th.Group(gtx, "Chat",
				th.Setting("Show thinking", "", g.flip("thinking")),
				th.Setting("Notify me when a session waits", "While the window is in the background", g.flip("notify")),
				th.Setting("Text size", "", func(gtx layout.Context) layout.Dimensions {
					return th.Stepper(gtx, g.btn("smaller"), g.btn("larger"), fmt.Sprint(g.textSize), "text size")
				}))
		},
	}
	return g.pane(gtx, "Settings", func(gtx layout.Context) layout.Dimensions {
		return g.scrolled(gtx, g.list("settings"), 600, len(groups), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Inset{Top: rime.SpaceXL, Bottom: rime.SpaceSNudge}.Layout(gtx, groups[i])
		})
	})
}
