package main

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

// The color schemes: a small app in the colors of each. One that is picked
// colors the whole gallery, to see it on every page.

// sample is the app that the schemes of a kind are shown on.
type sample struct {
	name, icon   string
	pages, icons [3]string
	title, badge string
	says, act    string
	bars         []float64
}

var samples = map[string]sample{
	rime.SchemeMood: {"Journal", "notebook", [3]string{"Today", "Calendar", "Letters"}, [3]string{"compose", "calendar_ltr", "chat"},
		"How you slept", "7 days", "A long walk today", "Write", []float64{.55, .7, .5, .8, .65, .95, .85}},
	rime.SchemeCulture: {"Trips", "folder", [3]string{"Plans", "Pictures", "People"}, [3]string{"calendar_ltr", "image", "chat"},
		"Steps each day", "Day 5", "Market at six?", "Add a stop", []float64{.4, .75, .9, .6, .85, .5, .7}},
	rime.SchemeFamous: {"Builds", "window_console", [3]string{"Runs", "Branches", "Settings"}, [3]string{"play", "branch_fork", "settings"},
		"Runs this week", "Passed", "All tests pass", "Run again", []float64{.6, .8, .7, .95, .5, .3, .25}},
	rime.SchemePop: {"Arcade", "flash", [3]string{"Play", "Scores", "Friends"}, [3]string{"play", "data_bar_vertical", "chat"},
		"Best scores", "Level 9", "One more round?", "Play", []float64{.25, .4, .35, .55, .7, .8, .98}},
}

// schemeNames are the choices of a scheme, first the gallery's own colors.
func schemeNames() []string {
	names := []string{"rime"}
	for _, s := range rime.Schemes {
		names = append(names, s.Name)
	}
	return names
}

// setScheme colors the gallery: 0 is its own colors, and i the one of Schemes
// before i. The accent and the background go with it until they are picked.
func (g *gallery) setScheme(i int) {
	g.look.scheme, g.look.hue, g.look.room = i, 0, 0
	if i > 0 {
		g.look.hue, g.look.room = len(hues), len(rooms)
	}
}

// ofScheme is names with the scheme's own at the end, when there is one.
func (g *gallery) ofScheme(names []string) []string {
	if g.look.scheme == 0 {
		return names
	}
	return append(names[:len(names):len(names)], "From the scheme")
}

// schemeTheme is the theme a small app is drawn with, made when it is first seen.
func (g *gallery) schemeTheme(s rime.Scheme) *rime.Theme {
	key := schemeKey{s.Name, g.th.Dark}
	if g.schemes[key] == nil {
		th := rime.New(key.dark, g.shaper, rime.Accent{})
		th.SetScheme(s)
		g.schemes[key] = th
	}
	return g.schemes[key]
}

type schemeKey struct {
	name string
	dark bool
}

func (g *gallery) schemePage(gtx layout.Context) layout.Dimensions {
	th := g.th
	if g.btn("own colors").Clicked(gtx) {
		g.setScheme(0)
	}
	return g.pane(gtx, "Color schemes", func(gtx layout.Context) layout.Dimensions {
		return g.scrolled(gtx, g.list("schemes"), 960, len(rime.SchemeKinds), func(gtx layout.Context, i int) layout.Dimensions {
			var tiles []layout.Widget
			for at, s := range rime.Schemes {
				if s.Kind == rime.SchemeKinds[i] {
					tiles = append(tiles, func(gtx layout.Context) layout.Dimensions { return g.schemeTile(gtx, at+1, s) })
				}
			}
			return layout.Inset{Top: rime.SpaceS, Bottom: rime.SpaceL}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Gap: gtx.Dp(rime.SpaceM)}.Layout(gtx,
					layout.Rigid(th.Strong(rime.Subtitle, th.Fg1, rime.SchemeKinds[i]).Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gap := gtx.Dp(rime.SpaceM)
						across := max(1, (gtx.Constraints.Max.X+gap)/(gtx.Dp(tileLeast)+gap))
						wide := (gtx.Constraints.Max.X - (across-1)*gap) / across
						for i, tile := range tiles {
							tiles[i] = func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints = layout.Constraints{Min: image.Pt(wide, 0), Max: image.Pt(wide, gtx.Constraints.Max.Y)}
								return tile(gtx)
							}
						}
						return wrap(gtx, rime.SpaceM, layout.Start, tiles...)
					}))
			})
		})
	}, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		if g.look.scheme == 0 {
			return layout.Dimensions{}
		}
		return th.SmallButton(gtx, g.btn("own colors"), rime.Standard, "Back to rime's own")
	}))
}

const (
	tileLeast unit.Dp = 250 // how narrow a tile gets before there is one less in a line
	appWide   unit.Dp = 440 // the small app, before it is drawn smaller
	appHigh   unit.Dp = 270
	appSide   unit.Dp = 124
	appBars   unit.Dp = 64
)

// schemeTile is a small app in the colors of s, which is number at.
func (g *gallery) schemeTile(gtx layout.Context, at int, s rime.Scheme) layout.Dimensions {
	th, c := g.th, g.btn("scheme "+s.Name)
	if c.Clicked(gtx) {
		g.setScheme(at)
		gtx.Execute(op.InvalidateCmd{})
	}
	return th.CardButton(gtx, c, s.Name, g.look.scheme == at, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return g.smallApp(gtx, s) }),
			layout.Rigid(layout.Spacer{Height: rime.SpaceM}.Layout),
			layout.Rigid(th.Strong(rime.Body, th.Fg1, s.Name).Layout),
			layout.Rigid(th.Line(rime.Caption, th.Fg3, s.About).Layout))
	})
}

// smallApp is a window as wide as there is room, with everything in it smaller.
func (g *gallery) smallApp(gtx layout.Context, s rime.Scheme) layout.Dimensions {
	th, app := g.schemeTheme(s), samples[s.Kind]
	by := float32(gtx.Constraints.Max.X) / float32(gtx.Dp(appWide))
	gtx.Metric.PxPerDp *= by
	gtx.Metric.PxPerSp *= by
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(appHigh))
	gtx.Constraints = layout.Exact(size)
	defer rime.Shape(gtx, size, rime.RadiusL).Push(gtx.Ops).Pop()
	th.Backdrop(gtx, false)
	layout.UniformInset(rime.SpaceM).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Gap: gtx.Dp(rime.SpaceM)}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = gtx.Dp(appSide)
				return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(rime.SpaceS).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return appNav(gtx, th, app) })
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(rime.SpaceL).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return appPage(gtx, th, app) })
				})
			}))
	})
	return layout.Dimensions{Size: size}
}

// appNav is the side of the small app: its name, and its pages with the first one open.
func appNav(gtx layout.Context, th *rime.Theme, app sample) layout.Dimensions {
	line := func(icon, name string, fill, tone, fg color.NRGBA) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return rime.Panel(gtx, fill, color.NRGBA{}, rime.RadiusM, layout.UniformInset(rime.SpaceS), func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(rime.SpaceS)}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return rime.Icon(gtx, icon, 18, tone) }),
					layout.Rigid(th.Label(rime.List, fg, name).Layout))
			})
		})
	}
	none := color.NRGBA{}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		line(app.icon, app.name, none, th.BrandFg, th.Fg1),
		layout.Rigid(layout.Spacer{Height: rime.SpaceS}.Layout),
		line(app.icons[0], app.pages[0], th.Picked, th.Fg1, th.Fg1),
		line(app.icons[1], app.pages[1], none, th.Fg2, th.Fg2),
		line(app.icons[2], app.pages[2], none, th.Fg2, th.Fg2))
}

// appPage is the page that is open in it: bars, a message, and the main button.
func appPage(gtx layout.Context, th *rime.Theme, app sample) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, th.Strong(rime.Subtitle, th.Fg1, app.title).Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Badge(gtx, app.badge, th.BrandBg, th.BrandFg)
				}))
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			size, n := image.Pt(gtx.Constraints.Max.X, gtx.Dp(appBars)), len(app.bars)
			step := (size.X + gtx.Dp(rime.SpaceS)) / n
			for i, v := range app.bars {
				high := int(v * float64(size.Y))
				bar := op.Offset(image.Pt(i*step, size.Y-high)).Push(gtx.Ops)
				rime.Fill(gtx, image.Pt(step-gtx.Dp(rime.SpaceS), high), rime.SpaceXS, th.Brand)
				bar.Pop()
			}
			return layout.Dimensions{Size: size}
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Message(gtx, th.Label(rime.List, th.Fg1, app.says).Layout)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			button := func(name string, fill, fg color.NRGBA) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return rime.Panel(gtx, fill, color.NRGBA{}, rime.RadiusC, layout.Inset{Top: rime.SpaceS, Bottom: rime.SpaceS, Left: rime.SpaceL, Right: rime.SpaceL}, th.Label(rime.List, fg, name).Layout)
				})
			}
			return layout.Flex{Gap: gtx.Dp(rime.SpaceS)}.Layout(gtx, button(app.act, th.Brand, th.OnBrand), button("Later", th.Control, th.Fg1))
		}))
}

// schemePicker is a menu of them all.
func (g *gallery) schemePicker(gtx layout.Context) layout.Dimensions {
	picked := g.look.scheme
	d := g.pick("set scheme", &picked, schemeNames())(gtx)
	if picked != g.look.scheme {
		g.setScheme(picked)
	}
	return d
}
