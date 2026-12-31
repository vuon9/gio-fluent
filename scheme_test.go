package rime

import (
	"fmt"
	"image/color"
	"math"
	"testing"
)

// blend is c over on as Gio draws it, in linear light.
func blend(c, on color.NRGBA) color.NRGBA {
	a := float64(c.A) / 255
	f := func(x, y uint8) uint8 {
		light := func(v uint8) float64 { return math.Pow(float64(v)/255, 2.2) }
		return uint8(math.Round(255 * math.Pow(light(x)*a+light(y)*(1-a), 1/2.2)))
	}
	return color.NRGBA{R: f(c.R, on.R), G: f(c.G, on.G), B: f(c.B, on.B), A: 255}
}

// All text can be read on every pane, over each light of the room, in each scheme.
func TestSchemesAreReadable(t *testing.T) {
	for _, s := range Schemes {
		for _, tt := range []struct {
			name string
			dark bool
			c    Shades
		}{{"day", false, s.Day}, {"night", true, s.Night}} {
			t.Run(s.Name+" "+tt.name, func(t *testing.T) {
				th := New(tt.dark, NewShaper(), Accent{})
				th.SetScheme(s)
				check := func(what string, fg, bg color.NRGBA) {
					t.Helper()
					if got := contrast(fg, bg); got < readContrast {
						t.Errorf("%s has a contrast of %.2f, want %v", what, got, readContrast)
					}
				}
				check("the main button", th.OnBrand, th.Brand)
				check("the main button under the pointer", th.OnBrand, th.BrandHover)
				check("your message", th.Fg1, th.Bubble)
				check("selected text", th.Fg1, th.Select)
				check("an accent badge", th.BrandFg, th.BrandBg)
				for _, light := range append(tt.c.Lights[:], tt.c.Room) {
					for k := CodePlain; k < codeKinds; k++ {
						check(fmt.Sprintf("code of kind %d over %s", k, Hex(light)), th.codeColor(k), blend(th.Page, light))
					}
				}
				texts := map[string]color.NRGBA{"a hint": th.hint(), "Fg1": th.Fg1, "Fg2": th.Fg2, "Fg3": th.Fg3, "BrandFg": th.BrandFg,
					"Danger": th.Danger, "Success": th.Success, "Warning": th.Warning, "Info": th.Info}
				for pane, glass := range map[string]color.NRGBA{"Pane": th.Pane, "Page": th.Page, "Frosted": th.Frosted} {
					for _, light := range append(tt.c.Lights[:], tt.c.Room) {
						on := blend(glass, light)
						for name, fg := range texts {
							check(name+" on "+pane+" over "+Hex(light), fg, on)
						}
						check("a warning on "+pane, th.Warning, blend(th.WarnBg, on))
						check("an error on "+pane, th.Danger, blend(th.DangerBg, on))
					}
				}
			})
		}
	}
}
