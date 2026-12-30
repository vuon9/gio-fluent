// SPDX-License-Identifier: Unlicense OR MIT

package gesture

import (
	"math"
	"time"
)

// Glide moves a distance over a few frames, quick at first and then slower.
type Glide struct {
	left float32
	at   time.Time
}

const (
	// glideTime is how long a glide takes for about two thirds of its
	// way. In three times as long it is there.
	glideTime = 70 * time.Millisecond
	// glideStart is how far into the glide its first frame is, so that
	// it shows at once.
	glideStart = 8 * time.Millisecond
)

// Smooth is whether a Glide takes its time. Without it, it is there in its
// first frame.
var Smooth = true

// Add makes the way longer by d. The other way around, it starts again.
func (g *Glide) Add(now time.Time, d float32) {
	if g.left*d <= 0 {
		g.left, g.at = 0, now.Add(-glideStart)
	}
	g.left += d
}

// Left is how far there is still to go.
func (g *Glide) Left() float32 { return g.left }

// Tick is how far to go in this frame.
func (g *Glide) Tick(now time.Time) float32 {
	d := g.left * float32(1-math.Exp(-float64(now.Sub(g.at))/float64(glideTime)))
	g.at = now
	if !Smooth || math.Abs(float64(g.left-d)) < 1 {
		d = g.left
	}
	g.left -= d
	return d
}
