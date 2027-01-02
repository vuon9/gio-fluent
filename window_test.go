package rime

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// clearTheme is that of a window the app colors itself, so solid, over what makes
// its text the hardest to read: white in the dark theme, and black in the light one.
func clearTheme(dark bool, solid float64) *Theme {
	th := New(dark, NewShaper(), NewAccent(rgb(0x3a63d8), dark))
	window, under := th.Pane, black
	if dark {
		under = white
	}
	th.Nav, th.Page, th.Pane = transparent, transparent, transparent
	th.Window = mix(alpha(window, 255), under, uint8(255*(1-solid)))
	return th
}

func TestHintOnClearWindow(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, solid := range []float64{1, .9, .8} {
			th := clearTheme(dark, solid)
			hint := th.Editor(new(widget.Editor), "").HintColor
			if got := contrast(hint, th.Window); got < readContrast {
				t.Errorf("dark %v, %v solid: a hint has a contrast of %.2f, want %v", dark, solid, got, readContrast)
			}
		}
	}
}

// What is off is about as strong on a clear window as on an opaque one of its color.
// What floats over the window has a glass of its own, and looks as in any window.
func TestOffOnClearWindow(t *testing.T) {
	size := image.Pt(500, 300)
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skip("nothing to draw with: ", err)
	}
	defer w.Release()
	draw := func(th *Theme, in func(gtx layout.Context)) *image.RGBA {
		r, ops := new(input.Router), new(op.Ops)
		for i := range 3 { // it is there after two
			ops.Reset()
			gtx := layout.Context{Ops: ops, Now: time.Unix(int64(1000+i), 0), Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}
			th.Begin(gtx)
			in(gtx)
			th.End(gtx)
			r.Frame(ops)
		}
		if err := w.Frame(ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img
	}
	icon := func(th *Theme) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx = gtx.Disabled()
			gtx.Constraints.Min = image.Point{}
			d, _ := th.IconMenu(gtx, new(Menu), "history", false, nil)
			return d
		}
	}
	for _, dark := range []bool{true, false} {
		for _, solid := range []float64{1, .8} {
			strong := func(clear bool) float64 {
				th := clearTheme(dark, solid)
				bg, most := th.Window, 0.0
				if !clear {
					th.Window = color.NRGBA{}
				}
				img := draw(th, func(gtx layout.Context) {
					if !clear {
						paint.Fill(gtx.Ops, bg)
					}
					icon(th)(gtx)
				})
				for i := 0; i < len(img.Pix); i += 4 {
					if p := img.Pix[i : i+4]; p[3] > 0 {
						most = max(most, contrast(shown(p, bg), bg))
					}
				}
				return most
			}
			if got, want := strong(true), strong(false); got < want*.8 || got > want*1.25 {
				t.Errorf("dark %v, %v solid: an icon that is off has a contrast of %.2f, and %.2f in an opaque window", dark, solid, got, want)
			}
		}
		for name, in := range map[string]func(th *Theme) func(gtx layout.Context){
			"card": func(th *Theme) func(gtx layout.Context) {
				return func(gtx layout.Context) { th.Float(gtx, Clear, layout.Inset{}, icon(th)) }
			},
			"dialog": func(th *Theme) func(gtx layout.Context) {
				d := &Dialog{Title: "Name", Action: "Save", Open: true}
				return func(gtx layout.Context) { th.Dialog(gtx, d, icon(th)) }
			},
			"drawer": func(th *Theme) func(gtx layout.Context) {
				d := &Drawer{Title: "Name", Open: true}
				return func(gtx layout.Context) { th.Drawer(gtx, d, icon(th)) }
			},
			"palette": func(th *Theme) func(gtx layout.Context) {
				p := &Palette{Open: true}
				return func(gtx layout.Context) { th.Palette(gtx, p, []MenuItem{{Label: "Undo", Off: true}}) }
			},
		} {
			t.Run(fmt.Sprintf("%s, dark %v", name, dark), func(t *testing.T) {
				th, other := clearTheme(dark, 1), clearTheme(dark, 1)
				other.Window = color.NRGBA{}
				if got, want := draw(th, in(th)), draw(other, in(other)); !alike(got.Pix, want.Pix) {
					t.Error("it looks different on a clear window")
				}
			})
		}
	}
}

// alike reports whether two pictures look the same. Where the GPU keeps a shape rounds
// its edge, so those of a second shaper can be off by a few steps: 2 on a Mac, and 5
// with Vulkan on Linux.
func alike(a, b []byte) bool {
	for i := range a {
		if d := int(a[i]) - int(b[i]); d < -6 || d > 6 {
			return false
		}
	}
	return len(a) == len(b)
}

// shown is a pixel that Gio drew on a clear window as macOS shows it over behind:
// mixed by the numbers of the colors.
func shown(p []uint8, behind color.NRGBA) color.NRGBA {
	a := float64(p[3]) / 255
	f := func(v, under uint8) uint8 {
		own := math.Pow(min(math.Pow(float64(v)/255, 2.2)/a, 1), 1/2.2)
		return uint8(math.Round(255*own*a + float64(under)*(1-a)))
	}
	return color.NRGBA{R: f(p[0], behind.R), G: f(p[1], behind.G), B: f(p[2], behind.B), A: 255}
}
