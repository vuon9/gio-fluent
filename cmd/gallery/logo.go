package main

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

// flake is the lines of images/rime.svg, in a box of 24 by 24.
var flake = rime.ParsePath("M12 4.500v15M5.500 8.250l13 7.500M18.500 8.250l-13 7.500M10 5.750l2 2 2-2M10 18.250l2-2 2 2" +
	"M5.500 11.100l2.700-.75-.7-2.700M18.500 12.900l-2.700.75.7 2.700M18.500 11.100l-2.700-.75.7-2.700M5.500 12.900l2.700.75-.7 2.700")

// logo is images/rime.svg, size dp square.
func logo(gtx layout.Context, size unit.Dp) layout.Dimensions {
	px := gtx.Dp(size)
	s := float32(px)
	blue, violet, green := color.NRGBA{R: 0x6f, G: 0x8f, B: 0xd0, A: 0xff}, color.NRGBA{R: 0x7a, G: 0x6f, B: 0xc4, A: 0xff}, color.NRGBA{R: 0x4f, G: 0xa7, B: 0xa0, A: 0xff}
	mid := f32.Pt(s*.55, s*.55)
	defer clip.UniformRRect(image.Rect(0, 0, px, px), px/4).Push(gtx.Ops).Pop()
	paint.LinearGradientOp{Stop2: mid, Color1: blue, Color2: violet}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)

	// A gradient has two colors, so the second half is one of its own.
	var half clip.Path
	half.Begin(gtx.Ops)
	half.MoveTo(f32.Pt(s, s*.1))
	half.LineTo(f32.Pt(s, s))
	half.LineTo(f32.Pt(s*.1, s))
	half.Close()
	rest := clip.Outline{Path: half.End()}.Op().Push(gtx.Ops)
	paint.LinearGradientOp{Stop1: mid, Stop2: f32.Pt(s, s), Color1: violet, Color2: green}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	rest.Pop()

	paint.FillShape(gtx.Ops, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, clip.Stroke{Path: flake.Spec(gtx, s/24), Width: s / 24 * 1.3}.Op())
	return layout.Dimensions{Size: image.Pt(px, px)}
}
