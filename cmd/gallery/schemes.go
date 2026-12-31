package main

import (
	"image"
	"image/color"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

// The color schemes: a scene for each, which turns into a window in its colors
// under the pointer. One that is picked colors the whole gallery, to see it on
// every page.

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

// schemeLook is what a tile is drawn with, made when it is first seen.
type schemeLook struct {
	th    *rime.Theme
	scene *scene
}

type schemeKey struct {
	name string
	dark bool
}

func (g *gallery) schemeLook(s rime.Scheme) schemeLook {
	key := schemeKey{s.Name, g.th.Dark}
	look, ok := g.schemes[key]
	if !ok {
		look = schemeLook{rime.New(key.dark, g.shaper, rime.Accent{}), newScene(s, key.dark)}
		look.th.SetScheme(s)
		g.schemes[key] = look
	}
	if g.near[s.Name] == nil {
		g.near[s.Name] = new(rime.Ease)
	}
	return look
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
						gap := gtx.Dp(rime.SpaceL)
						across := max(1, (gtx.Constraints.Max.X+gap)/(gtx.Dp(tileLeast)+gap))
						wide := (gtx.Constraints.Max.X - (across-1)*gap) / across
						for i, tile := range tiles {
							tiles[i] = func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints = layout.Constraints{Min: image.Pt(wide, 0), Max: image.Pt(wide, gtx.Constraints.Max.Y)}
								return tile(gtx)
							}
						}
						return wrap(gtx, rime.SpaceL, layout.Start, tiles...)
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
	tileLeast unit.Dp = 230 // how narrow a tile gets before there is one less in a line
	closeWide unit.Dp = 200 // the close-up, before it is drawn larger
)

// schemeTile is s, which is number at: its scene, and under the pointer or with
// the keys on it a window in its colors, close up.
func (g *gallery) schemeTile(gtx layout.Context, at int, s rime.Scheme) layout.Dimensions {
	th, c, look := g.th, g.btn("scheme "+s.Name), g.schemeLook(s)
	if c.Clicked(gtx) {
		g.setScheme(at)
		gtx.Execute(op.InvalidateCmd{})
	}
	var to float32
	if c.Hovered() || gtx.Focused(c) {
		to = 1
	}
	near := g.near[s.Name].Step(gtx, to, 90*time.Millisecond)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.PictureButton(gtx, c, s.Name, g.look.scheme == at, func(gtx layout.Context) layout.Dimensions {
				wide := gtx.Constraints.Max.X
				gtx.Constraints = layout.Exact(image.Pt(wide, wide*sceneHigh/sceneWide))
				if near > 0 {
					closeUp(gtx, look.th)
				}
				if near < 1 {
					defer paint.PushOpacity(gtx.Ops, 1-near).Pop()
					look.scene.layout(gtx)
				}
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		}),
		layout.Rigid(layout.Spacer{Height: rime.SpaceS}.Layout),
		layout.Rigid(th.Strong(rime.Body, th.Fg1, s.Name).Layout),
		layout.Rigid(th.Line(rime.Caption, th.Fg3, s.About).Layout))
}

// closeUp is the corner of a window, with everything in it larger.
func closeUp(gtx layout.Context, th *rime.Theme) {
	by := float32(gtx.Constraints.Max.X) / float32(gtx.Dp(closeWide))
	gtx.Metric.PxPerDp *= by
	gtx.Metric.PxPerSp *= by
	th.Backdrop(gtx, false)
	defer op.Offset(image.Pt(gtx.Dp(rime.SpaceXL), gtx.Dp(rime.SpaceL))).Push(gtx.Ops).Pop()
	size := gtx.Constraints.Max // it goes on past the edge of the picture
	th.Shadow(gtx, size, rime.RadiusL, rime.SpaceM)
	rime.Fill(gtx, size, rime.RadiusL, th.Page)
	th.Rim(gtx, size, rime.RadiusL)
	gtx.Constraints.Min = image.Point{}
	bar := func(wide unit.Dp, c color.NRGBA) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(wide), gtx.Dp(rime.SpaceSNudge))
			rime.Fill(gtx, size, rime.RadiusC, c)
			return layout.Dimensions{Size: size}
		})
	}
	layout.UniformInset(rime.SpaceL).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Gap: gtx.Dp(rime.SpaceSNudge)}.Layout(gtx,
			layout.Rigid(th.Strong(rime.Title, th.Fg1, "Hello").Layout),
			bar(96, th.Stroke1), bar(68, th.Control),
			layout.Rigid(layout.Spacer{Height: rime.SpaceXXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return rime.Panel(gtx, th.Brand, color.NRGBA{}, rime.RadiusC, layout.Inset{Top: rime.SpaceXS, Bottom: rime.SpaceXS, Left: rime.SpaceM, Right: rime.SpaceM}, th.Label(rime.Caption, th.OnBrand, "Start").Layout)
			}))
	})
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
