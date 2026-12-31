package main

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vuon9/rime"
	"github.com/vuon9/rime/internal/gocode"
)

// The code colors: the same few lines in each code theme. One that is picked
// colors all code of the gallery, in any color scheme.

var codeSample = gocode.Of(`// Greet says hello to all.
func Greet(names []string) error {
	for _, name := range names {
		send("Hello", name, 3)
	}
	return nil
}`)

const codeLeast unit.Dp = 320 // how narrow a tile gets before there is one less in a line

// codeThemeNames are the choices of code colors, first rime's own.
func codeThemeNames() []string {
	names := []string{"rime"}
	for _, t := range rime.CodeThemes {
		names = append(names, t.Name)
	}
	return names
}

// codeRetheme finds the colors of every code theme on the glass there is now,
// and gives code those that are picked.
func (g *gallery) codeRetheme() {
	g.codeColors = []rime.CodeColors{g.th.CodeColors}
	for _, t := range rime.CodeThemes {
		g.th.SetCodeTheme(t)
		g.codeColors = append(g.codeColors, g.th.CodeColors)
	}
	g.th.CodeColors = g.codeColors[g.look.code]
}

func (g *gallery) codeThemePage(gtx layout.Context) layout.Dimensions {
	names := codeThemeNames()
	return g.pane(gtx, "Code colors", func(gtx layout.Context) layout.Dimensions {
		return g.scrolled(gtx, g.list("code themes"), 1080, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			gap := gtx.Dp(rime.SpaceL)
			across := max(1, (gtx.Constraints.Max.X+gap)/(gtx.Dp(codeLeast)+gap))
			wide := (gtx.Constraints.Max.X - (across-1)*gap) / across
			tiles := make([]layout.Widget, len(names))
			for i, name := range names {
				tiles[i] = func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints = layout.Constraints{Min: image.Pt(wide, 0), Max: image.Pt(wide, gtx.Constraints.Max.Y)}
					return g.codeTile(gtx, i, name)
				}
			}
			return layout.Inset{Top: rime.SpaceS, Bottom: rime.SpaceL}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return wrap(gtx, rime.SpaceL, layout.Start, tiles...)
			})
		})
	})
}

// codeTile is some code in the colors that are number i.
func (g *gallery) codeTile(gtx layout.Context, i int, name string) layout.Dimensions {
	th, c := g.th, g.btn("code theme "+name)
	if c.Clicked(gtx) {
		g.look.code = i
		gtx.Execute(op.InvalidateCmd{})
	}
	title := name
	if i > 0 && !th.Dark && rime.CodeThemes[i-1].Day == (rime.CodeColors{}) {
		title += ", from its dark colors"
	}
	return th.PictureButton(gtx, c, name, g.look.code == i, func(gtx layout.Context) layout.Dimensions {
		was := th.CodeColors
		th.CodeColors = g.codeColors[i]
		defer func() { th.CodeColors = was }()
		return th.Code(gtx.Disabled(), title, codeSample)
	})
}
