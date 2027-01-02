// SPDX-License-Identifier: Unlicense OR MIT

package gpu

import (
	"encoding/binary"
	"image"
	"iter"
	"math"
	"slices"

	"gioui.org/internal/f32"
)

// band is the rows of a path that look the same, because all it has there are
// vertical lines: most of a pane, whatever its corners are. The atlas has one row
// for all of them, and what is drawn between the lines needs no cover.
type band struct {
	from, to float32
	lines    []bandLine
}

type bandLine struct {
	x float32
	// turn is what the line adds to the winding number at its right.
	turn int
}

// minBand is how high a band has to be to have one row in the atlas. Each takes two
// more draws.
const minBand = 64

// bandOf finds the highest band of a path by its vertices, or nil.
func bandOf(verts []byte, bounds f32.Rectangle) *band {
	if bounds.Dy() < minBand {
		return nil
	}
	type span struct{ from, to float32 }
	type line struct{ x, from, to float32 }
	var busy []span // where the path has more than vertical lines
	var lines []line
	for ; len(verts) > 0; verts = verts[4*vertStride:] {
		at := func(off int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(verts[off:])) }
		fromX, fromY, ctrlX, ctrlY, toX, toY := at(8), at(12), at(16), at(20), at(24), at(28)
		if fromX == ctrlX && ctrlX == toX {
			lines = append(lines, line{fromX, fromY, toY})
			busy = append(busy, span{fromY, fromY}, span{toY, toY})
		} else {
			busy = append(busy, span{min(fromY, ctrlY, toY), max(fromY, ctrlY, toY)})
		}
	}
	slices.SortFunc(busy, func(a, b span) int {
		switch {
		case a.from < b.from:
			return -1
		case a.from > b.from:
			return 1
		}
		return 0
	})
	b := new(band)
	end := bounds.Min.Y
	for _, s := range busy {
		if s.from-end > b.to-b.from {
			b.from, b.to = end, s.from
		}
		end = max(end, s.to)
	}
	if b.to-b.from < minBand {
		return nil
	}
	for _, l := range lines {
		if min(l.from, l.to) <= b.from && max(l.from, l.to) >= b.to {
			turn := 1
			if l.to < l.from {
				turn = -1
			}
			b.lines = append(b.lines, bandLine{l.x, turn})
		}
	}
	return b
}

// fills reports whether the path covers all of r, which it only knows for its band.
func (p *pathOp) fills(r image.Rectangle) bool {
	if p.band == nil {
		return false
	}
	in := f32.FRect(r).Sub(p.off)
	if in.Min.Y < p.band.from || in.Max.Y > p.band.to {
		return false
	}
	winding := 0
	for _, l := range p.band.lines {
		if l.x <= in.Min.X {
			winding += l.turn
		} else if l.x < in.Max.X {
			return false
		}
	}
	return winding != 0
}

// same is the rows of the clip that share one row of the cover.
func (p *pathOp) same() (from, to int) {
	if p.band == nil {
		return 0, 0
	}
	from = max(int(math.Ceil(float64(p.band.from+p.off.Y))), p.clip.Min.Y)
	to = min(int(math.Floor(float64(p.band.to+p.off.Y))), p.clip.Max.Y)
	if to-from < minBand {
		return 0, 0
	}
	return from, to
}

// coverSize is the room that the cover takes in the atlas.
func (p *pathOp) coverSize() image.Point {
	size := p.clip.Size()
	if from, to := p.same(); from < to {
		size.Y -= to - from - 1
	}
	return size
}

// parts cuts r into what has the same rows and what is over and under them, each
// with its cover in the atlas.
func (p *pathOp) parts(r image.Rectangle) iter.Seq2[image.Rectangle, image.Rectangle] {
	return func(yield func(part, cover image.Rectangle) bool) {
		to := p.place.Pos.Sub(p.clip.Min)
		from, end := p.same()
		if from == end {
			yield(r, r.Add(to))
			return
		}
		rows := func(from, to int) image.Rectangle {
			return r.Intersect(image.Rect(r.Min.X, from, r.Max.X, to))
		}
		if over := rows(r.Min.Y, from); !over.Empty() && !yield(over, over.Add(to)) {
			return
		}
		if same := rows(from, end); !same.Empty() {
			cover := same
			cover.Min.Y, cover.Max.Y = from, from+1
			if !yield(same, cover.Add(to)) {
				return
			}
		}
		if under := rows(end, r.Max.Y); !under.Empty() {
			yield(under, under.Add(to).Sub(image.Pt(0, end-from-1)))
		}
	}
}
