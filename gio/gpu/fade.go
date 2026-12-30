// SPDX-License-Identifier: Unlicense OR MIT

package gpu

import (
	"image"
	"iter"
	"math"

	"gioui.org/internal/f32"
	"gioui.org/internal/ops"
)

// fade is the see-through ends of a layer, from a paint.PushFade: it is drawn in
// strips a pixel wide there, each with its own opacity.
type fade struct {
	vertical              bool
	from, to, lead, trail float32
	// at and size are where the layer is in its texture, and the texture's size.
	at, size image.Point
}

func decodeFade(data []byte, t f32.Affine2D) *fade {
	f := new(fade)
	f.vertical, f.from, f.to, f.lead, f.trail = ops.DecodeFade(data)
	on := func(v float32) float32 {
		if f.vertical {
			return t.Transform(f32.Pt(0, v)).Y
		}
		return t.Transform(f32.Pt(v, 0)).X
	}
	zero := on(0)
	f.lead, f.trail = on(f.lead)-zero, on(f.trail)-zero
	f.from, f.to = on(f.from), on(f.to)
	return f
}

// opacity is that of the pixel at p.
func (f *fade) opacity(p int) float32 {
	mid, o := float32(p)+.5, float32(1)
	for _, end := range [][2]float32{{mid - f.from, f.lead}, {f.to - mid, f.trail}} {
		switch in, long := end[0], end[1]; {
		case in < 0:
			return 0
		case in < long:
			o *= in / long
		}
	}
	return o * o * (3 - 2*o) // soft at both ends of the fade
}

// parts cuts the layer img into its strips, and what is between them.
func (f *fade) parts(img imageOp) iter.Seq[imageOp] {
	return func(yield func(imageOp) bool) {
		first, last := img.clip.Min.X, img.clip.Max.X
		if f.vertical {
			first, last = img.clip.Min.Y, img.clip.Max.Y
		}
		for p := first; p < last; {
			end, o := p+1, f.opacity(p)
			if o == 1 { // up to where the end fades
				end = min(max(end, int(math.Floor(float64(f.to-f.trail)))), last)
			}
			clip := img.clip
			if f.vertical {
				clip.Min.Y, clip.Max.Y = p, end
			} else {
				clip.Min.X, clip.Max.X = p, end
			}
			p = end
			if o == 0 {
				continue
			}
			part := img
			part.fade, part.clip = nil, clip
			part.material.opacity = img.material.opacity * o
			scale, off := texSpaceTransform(f32.FRect(clip.Sub(img.clip.Min).Add(f.at)), f.size)
			part.material.uvTrans = f32.AffineId().Scale(f32.Point{}, scale).Offset(off)
			if !yield(part) {
				return
			}
		}
	}
}
