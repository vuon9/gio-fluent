package rime

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// Shape is a rounded rectangle of size, to fill or to clip to. Where there
// is room its sides ease into the corners, as on macOS; a radius of half
// its height or more makes a pill.
func Shape(gtx layout.Context, size image.Point, r unit.Dp) clip.Op {
	return shape(gtx, image.Rectangle{Max: size}, gtx.Dp(r))
}

func shape(gtx layout.Context, r image.Rectangle, radius int) clip.Op {
	if radius <= 0 || r.Empty() {
		return clip.Rect(r).Op()
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	contour(&p, r, radius, false)
	return clip.Outline{Path: p.End()}.Op()
}

// Fill paints a rounded rectangle of size.
func Fill(gtx layout.Context, size image.Point, r unit.Dp, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, Shape(gtx, size, r))
}

// ink paints a text or an icon, as strong on light as on dark.
func ink(gtx layout.Context, c color.NRGBA, shape clip.Op) {
	defer shape.Push(gtx.Ops).Pop()
	paint.InkOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// Border draws a rounded rectangle's edge, 1dp wide, inside size.
func Border(gtx layout.Context, size image.Point, r unit.Dp, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, ring(gtx, size, r, 1))
}

// ring is the edge of a rounded rectangle of size, w wide.
func ring(gtx layout.Context, size image.Point, r, w unit.Dp) clip.Op {
	outer, px := image.Rectangle{Max: size}, gtx.Dp(w)
	radius := min(gtx.Dp(r), size.X/2, size.Y/2)
	var p clip.Path
	p.Begin(gtx.Ops)
	contour(&p, outer, radius, false)
	contour(&p, outer.Inset(px), max(radius-px, 0), true)
	return clip.Outline{Path: p.End()}.Op()
}

// corner is a quarter turn as three curves: how far each of their points is
// from the corner's tip along its two sides, as shares of the radius. eased
// starts well before the radius does and turns gradually, plain is an arc.
type corner [10]f32.Point

var (
	eased = corner{{X: 1.52866}, {X: 1.08849}, {X: .86841}, {X: .63149, Y: .07491}, {X: .37282, Y: .16906},
		{X: .16906, Y: .37282}, {X: .07491, Y: .63149}, {Y: .86841}, {Y: 1.08849}, {Y: 1.52866}}
	plain = corner{{X: 1}, {X: .8736}, {X: .7477, Y: .0242}, {X: .6303, Y: .0709}, {X: .3749, Y: .1725},
		{X: .1725, Y: .3749}, {X: .0709, Y: .6303}, {X: .0242, Y: .7477}, {Y: .8736}, {Y: 1}}
)

// cornerFor is eased as far as a side of length room for each corner lets it.
func cornerFor(radius, room float32) corner {
	t := min(max((room/radius-1)/(eased[0].X-1), 0), 1)
	c := plain
	for i := range c {
		c[i] = c[i].Add(eased[i].Sub(plain[i]).Mul(t))
	}
	return c
}

// contour adds a rounded rectangle to p, the other way round for a hole.
func contour(p *clip.Path, r image.Rectangle, radius int, hole bool) {
	room := float32(min(r.Dx(), r.Dy())) / 2
	c := min(float32(radius), room)
	lo, hi := layout.FPt(r.Min), layout.FPt(r.Max)
	corners := [4]struct{ at, in, out f32.Point }{ // where it is, and the ways along the edges to it and from it
		{lo, f32.Pt(0, c), f32.Pt(c, 0)},
		{f32.Pt(hi.X, lo.Y), f32.Pt(-c, 0), f32.Pt(0, c)},
		{hi, f32.Pt(0, -c), f32.Pt(-c, 0)},
		{f32.Pt(lo.X, hi.Y), f32.Pt(c, 0), f32.Pt(0, -c)},
	}
	var curve corner
	if c > 0 {
		curve = cornerFor(c, room)
	}
	for i := range corners {
		k := corners[i]
		if hole {
			k = corners[3-i]
			k.in, k.out = k.out, k.in
		}
		pt := func(j int) f32.Point { return k.at.Add(k.in.Mul(curve[j].X)).Add(k.out.Mul(curve[j].Y)) }
		if i == 0 {
			p.MoveTo(pt(0))
		} else {
			p.LineTo(pt(0))
		}
		if c > 0 {
			p.CubeTo(pt(1), pt(2), pt(3))
			p.CubeTo(pt(4), pt(5), pt(6))
			p.CubeTo(pt(7), pt(8), pt(9))
		}
	}
	p.Close()
}
