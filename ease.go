package rime

import (
	"image"
	"math"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
)

// Ease moves a value toward a target over time, for effects that glide
// or fade: step it every frame, and it asks for frames until it settles.
type Ease struct {
	V  float32   // the value now
	at time.Time // the frame it last stepped in
}

// Step moves the value toward to and returns it. tau is how quickly: in
// tau it covers about two thirds of the way, in 3 tau about all of it.
func (e *Ease) Step(gtx layout.Context, to float32, tau time.Duration) float32 {
	dt := min(max(gtx.Now.Sub(e.at), 0), 50*time.Millisecond) // a first step, or one after a pause, moves one short frame
	e.at = gtx.Now
	e.V += (to - e.V) * (1 - float32(math.Exp(-float64(dt)/float64(tau))))
	if math.Abs(float64(to-e.V)) < 0.001*max(1, math.Abs(float64(to))) {
		e.V = to
		return e.V
	}
	gtx.Execute(op.InvalidateCmd{})
	return e.V
}

// From puts the value at v at now, to step on from there.
func (e *Ease) From(v float32, now time.Time) { e.V, e.at = v, now }

// appearFor is how long something that opens over the window takes to
// show: long enough to see where it came from, too short to wait for.
const appearFor = 140 * time.Millisecond

// Appear draws w, which opened at at: it fades in while it rises a little
// into its place.
func Appear(gtx layout.Context, at time.Time, w layout.Widget) layout.Dimensions {
	left := 1 - float32(gtx.Now.Sub(at))/float32(appearFor)
	if left <= 0 {
		return w(gtx)
	}
	gtx.Execute(op.InvalidateCmd{})
	left = min(left, 1)
	left *= left * left // quick at first, then slow
	defer paint.PushOpacity(gtx.Ops, 1-left).Pop()
	defer op.Offset(image.Pt(0, int(left*float32(gtx.Dp(rise))))).Push(gtx.Ops).Pop()
	return w(gtx)
}
