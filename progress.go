package rime

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// Progress is a bar with a name and a value over it: how far some work is, or
// how full something is. For the bar alone use a Meter, and for work in a small
// place a Spinner.
type Progress struct {
	Label string
	Value string  // at the right end, such as "3 of 12 files". When it is empty, it is Done in percent
	Done  float32 // from 0 to 1. The bar glides there, and a light runs along it until it is done

	// Unknown is for work that does not say how far it is: a piece of the bar
	// goes along it.
	Unknown bool
	// Full is for how full something is, such as a disk: the bar has the warning
	// color from 0.8 on.
	Full bool

	bar   Ease
	shown bool
}

// Progress lays out p, as wide as there is room.
func (th *Theme) Progress(gtx layout.Context, p *Progress) layout.Dimensions {
	value := p.Value
	if value == "" && !p.Unknown {
		value = fmt.Sprintf("%.0f%%", math.Floor(float64(min(max(p.Done, 0), 1))*100+.001)) // 100% only when it is done
	}
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	m := op.Record(gtx.Ops)
	d := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if p.Label == "" && p.Value == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Bottom: SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
					layout.Flexed(1, th.Line(Body, th.Fg1, p.Label).Layout),
					layout.Rigid(layout.Spacer{Width: SpaceM}.Layout),
					layout.Rigid(th.Line(Caption, th.Fg3, value).Layout))
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.progressBar(gtx, p) }))
	call := m.Stop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	semantic.LabelOp(p.Label).Add(gtx.Ops)
	semantic.DescriptionOp(cmp.Or(value, "Working")).Add(gtx.Ops)
	call.Add(gtx.Ops)
	return d
}

func (th *Theme) progressBar(gtx layout.Context, p *Progress) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(progressHigh))
	d := layout.Dimensions{Size: size}
	if p.Unknown {
		p.shown, p.bar.V = true, 0 // once it is known, it starts at the left
		from, to := unknownPiece(gtx.Now, size.X)
		defer shape(gtx, image.Rectangle{Max: size}, size.Y/2).Push(gtx.Ops).Pop()
		th.bar(gtx, size, from, to, th.BrandFg)
		gtx.Execute(op.InvalidateCmd{})
		return d
	}
	if !p.shown {
		p.shown = true
		p.bar.From(p.Done, gtx.Now)
	}
	c := th.BrandFg
	if p.Full {
		c = th.meterFill(p.Done)
	}
	to := int(float32(size.X) * min(max(p.bar.Step(gtx, p.Done, 90*time.Millisecond), 0), 1))
	th.bar(gtx, size, 0, to, c)
	if p.Done > 0 && p.Done < 1 && !p.Full {
		th.shine(gtx, size, to)
	}
	return d
}

// shine is a soft light that runs along a bar of size, over its part up to to,
// while the work is going on.
func (th *Theme) shine(gtx layout.Context, size image.Point, to int) {
	defer shape(gtx, image.Rect(0, 0, to, size.Y), size.Y/2).Push(gtx.Ops).Pop()
	const round = 1600
	half := gtx.Dp(progressGlow)
	at := int(float32(gtx.Now.UnixMilli()%round)/round*float32(size.X+2*half)) - half // its middle
	light := color.NRGBA{R: 255, G: 255, B: 255, A: 85}
	if th.Dark { // where the bar is light itself
		light.A = 150
	}
	clear := light
	clear.A = 0
	for _, side := range []int{at - half, at + half} {
		part := clip.Rect(image.Rect(min(at, side), 0, max(at, side), size.Y)).Push(gtx.Ops)
		paint.LinearGradientOp{Stop1: f32.Pt(float32(at), 0), Stop2: f32.Pt(float32(side), 0), Color1: light, Color2: clear}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		part.Pop()
	}
	gtx.Execute(op.InvalidateCmd{})
}

// unknownPiece is where the piece of a bar of this width is at now: it comes in
// at the left and goes out at the right, a little slower at both ends.
func unknownPiece(now time.Time, width int) (from, to int) {
	const round = 1500
	t := float64(now.UnixMilli()%round) / round
	t = (1 - math.Cos(math.Pi*t)) / 2
	long := width * 2 / 5
	from = int(t*float64(width+long)) - long
	return from, from + long
}
