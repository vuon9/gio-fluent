// SPDX-License-Identifier: Unlicense OR MIT

package gpu

import (
	"fmt"
	"image"
	"slices"

	"gioui.org/internal/f32"
)

// covers are the paths drawn in the atlas, which stay there from frame to
// frame: a frame draws only the ones it has and the frame before had not.
// When the atlas is full it starts over with the ones of that frame.
type covers struct {
	maxDims image.Point
	places  map[coverKey]placement
	// fresh are this frame's paths to draw, and again is set when the atlas
	// started over.
	fresh []*pathOp
	again bool
}

// coverKey is all a cover depends on: its path, where the path is in it,
// and its size.
type coverKey struct {
	path opKey
	off  f32.Point
	size image.Point
}

func (c *covers) pack(atlas *packer, ops []*pathOp) {
	if c.again = c.places == nil || !c.place(ops, atlas.tryAdd); !c.again {
		return
	}
	atlas.clear()
	atlas.maxDims = c.maxDims
	c.places = make(map[coverKey]placement)
	if !c.place(ops, atlas.add) {
		// The clip area is at most the entire screen. Hopefully no
		// screen is larger than GL_MAX_TEXTURE_SIZE.
		panic(fmt.Errorf("a clip area is larger than the maximum texture size %v", c.maxDims))
	}
}

func (c *covers) place(ops []*pathOp, add func(image.Point) (placement, bool)) bool {
	c.fresh = c.fresh[:0]
	for _, p := range ops {
		k := coverKey{p.pathKey, p.off.Sub(f32.FPt(p.clip.Min)), p.clip.Size()}
		place, ok := c.places[k]
		if !ok {
			if place, ok = add(p.coverSize()); !ok {
				return false
			}
			c.places[k] = place
			c.fresh = append(c.fresh, p)
		}
		p.place = place
	}
	return true
}

// atlas is the sizes of the textures of an atlas that starts over, the last
// with room for the covers of the next frames.
func (c *covers) atlas(p *packer) []image.Point {
	sizes := slices.Clone(p.sizes)
	if n := len(sizes); n > 0 {
		sizes[n-1].Y = min(2*sizes[n-1].Y, c.maxDims.Y)
	}
	return sizes
}

// fit keeps the next covers in the last texture there is.
func (c *covers) fit(p *packer, fbos []FBO) {
	if n := len(fbos); n > 0 {
		p.maxDims = fbos[n-1].size
	}
}
