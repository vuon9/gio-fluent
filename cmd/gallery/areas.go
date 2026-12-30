package main

import (
	"image"
	"strings"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// areas is the state of the parts that show a part of something larger.
type areas struct{ picture, text, quiet rime.ScrollArea }

func newAreas() areas {
	return areas{picture: rime.ScrollArea{Sideways: true, Fade: true, At: image.Pt(90, 110)}, text: rime.ScrollArea{Fade: true}, quiet: rime.ScrollArea{Hide: true}}
}

var story = strings.Repeat("Rime is the frost that grows when fog meets something cold. It covers the side that faces the wind, "+
	"so a tree on a hill is white on one side and dark on the other. ", 4)

func (g *gallery) scrollAreas() []row {
	th := g.th
	picture := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(gtx.Dp(300), gtx.Dp(180))
		defer rime.Shape(gtx, gtx.Constraints.Max, rime.RadiusL).Push(gtx.Ops).Pop()
		return th.ScrollArea(gtx, &g.areas.picture, func(gtx layout.Context) layout.Dimensions { return logo(gtx, 520) })
	}
	text := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(gtx.Dp(300), gtx.Dp(130))
		return th.ScrollArea(gtx, &g.areas.text, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: rime.SpaceL}.Layout(gtx, th.Text(rime.Body, th.Fg1, story).Layout)
		})
	}
	quiet := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(gtx.Dp(300), gtx.Dp(130))
		return th.ScrollArea(gtx, &g.areas.quiet, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: rime.SpaceL}.Layout(gtx, th.Text(rime.Body, th.Fg1, story).Layout)
		})
	}
	return []row{
		{name: "ScrollArea", states: []layout.Widget{picture}},
		{name: "Up and down only", under: true, states: []layout.Widget{text}},
		{name: "Bars that hide", under: true, states: []layout.Widget{quiet}},
	}
}
