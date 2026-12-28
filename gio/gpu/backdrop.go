// SPDX-License-Identifier: Unlicense OR MIT

package gpu

import (
	"image"
	"math"
	"slices"

	"gioui.org/gpu/internal/driver"
	"gioui.org/internal/f32"
	"gioui.org/internal/f32color"
)

// Backdrops (paint.BackdropOp) need the pixels under them, which cannot be
// read from the window. A frame with any is drawn to the scene texture in
// parts: up to each backdrop, then what is under that one is blurred, and
// the drawing goes on over it. The scene is copied to the window last. A
// frame with none is drawn straight to the window.
//
// The blur is made of the shaders there already are: halve the area until
// the blur is a few pixels wide, then a few times average four copies of
// it moved apart (a Kawase blur).

// blurSpread are how far apart each round moves the copies.
var blurSpread = [...]float32{.5, 1.5, 2.5}

// brush draws with one way of blending, over whole rectangles and through
// clips.
type brush struct {
	*blitter
	*coverer
}

type backdrops struct {
	erase  brush // takes away what is there
	add    brush // adds to what is there
	scene  FBO
	levels [4][2]FBO // the scene at a half, a quarter and so on
	out    [1]imageOp
}

// underLayers puts a backdrop drawn inside opacity layers right under the
// outermost one, with less blur the clearer they are, and none when unseen.
func (d *drawOps) underLayers(img imageOp) {
	for _, l := range d.opacityStack {
		img.material.blur *= d.layers[l].opacity
	}
	if img.material.blur == 0 {
		return
	}
	root := d.opacityStack[0]
	at := d.layers[root].opStart
	d.imageOps = slices.Insert(d.imageOps, at, img)
	for i := root; i < len(d.layers); i++ {
		d.layers[i].opStart++
		d.layers[i].opEnd++
	}
}

// drawBackdrops draws ops to the scene and returns the operation that
// draws it, nil when there is no backdrop.
func (r *renderer) drawBackdrops(ops []imageOp, viewport image.Point, clear driver.LoadDesc) []imageOp {
	next := func(from int) int {
		i := slices.IndexFunc(ops[from:], func(o imageOp) bool { return o.material.blur > 0 })
		if i < 0 {
			return len(ops)
		}
		return from + i
	}
	n := next(0)
	if n == len(ops) {
		return nil
	}
	b := &r.backdrops
	if b.add.blitter == nil {
		erase := driver.BlendDesc{SrcFactor: driver.BlendFactorZero, DstFactor: driver.BlendFactorOneMinusSrcAlpha}
		add := driver.BlendDesc{SrcFactor: driver.BlendFactorOne, DstFactor: driver.BlendFactorOne}
		b.erase = brush{newBlitter(r.ctx, erase), newCoverer(r.ctx, erase)}
		b.add = brush{newBlitter(r.ctx, add), newCoverer(r.ctx, add)}
	}
	r.fitFBO(&b.scene, viewport)
	load := driver.LoadDesc{Action: driver.LoadActionClear, ClearColor: clear.ClearColor}
	for from := 0; ; {
		r.ctx.BeginRenderPass(b.scene.tex, load)
		r.ctx.Viewport(0, 0, viewport.X, viewport.Y)
		r.drawOps(true, image.Point{}, viewport, ops[from:n])
		r.ctx.EndRenderPass()
		r.ctx.PrepareTexture(b.scene.tex)
		if n == len(ops) {
			break
		}
		m := &ops[n].material
		m.tex, m.uvTrans = r.blur(ops[n].clip, m.blur, viewport)
		load.Action = driver.LoadActionKeep
		from, n = n, next(n+1)
	}
	b.out[0] = imageOp{
		clip:     image.Rectangle{Max: viewport},
		material: material{material: materialTexture, tex: b.scene.tex, uvTrans: f32.AffineId(), opacity: 1},
	}
	return b.out[:]
}

// blur is the scene blurred by sigma pixels, right inside area, and where
// area is in it.
func (r *renderer) blur(area image.Rectangle, sigma float32, viewport image.Point) (driver.Texture, f32.Affine2D) {
	b, clip := &r.backdrops, area
	top, scale := 0, 2
	for top < len(b.levels)-1 && sigma/float32(scale) > 3.6 {
		top, scale = top+1, scale*2
	}
	// The spread that gives sigma, less what the halving and the smooth
	// enlarging blur by themselves.
	var sum, reach float32
	for _, s := range blurSpread {
		sum, reach = sum+s*s, reach+s
	}
	want := sigma / float32(scale)
	spread := float32(math.Sqrt(float64(max(want*want-.6, 0) / sum)))

	// The area at every level, with the pixels around it that blur into it.
	pad := int(reach*spread+2) * scale
	area = image.Rect((area.Min.X-pad)/scale*scale, (area.Min.Y-pad)/scale*scale, area.Max.X+pad+scale, area.Max.Y+pad+scale)
	area = area.Intersect(image.Rectangle{Max: viewport.Add(image.Pt(scale-1, scale-1)).Div(scale).Mul(scale)})

	from, fromSize := b.scene.tex, viewport
	for i := range top + 1 {
		s := 2 << i
		size := viewport.Add(image.Pt(s-1, s-1)).Div(s)
		r.fitFBO(&b.levels[i][0], size)
		size = size.Mul(s)
		r.spread(b.levels[i][0], from, size, fromSize, area, 0)
		from, fromSize = b.levels[i][0].tex, size
	}
	l := &b.levels[top]
	r.fitFBO(&l[1], l[0].size)
	at := 0
	for _, s := range blurSpread {
		r.spread(l[1-at], l[at].tex, fromSize, fromSize, area, s*spread*float32(scale))
		at = 1 - at
	}
	uvScale, uvOff := texSpaceTransform(f32.FRect(clip), fromSize)
	return l[at].tex, f32.AffineId().Scale(f32.Point{}, uvScale).Offset(uvOff)
}

// spread draws area of the texture from to the texture to: four copies by
// pixels apart, averaged, or with 0 one. The sizes are the scene's pixels
// that each covers.
func (r *renderer) spread(to FBO, from driver.Texture, toSize, fromSize image.Point, area image.Rectangle, by float32) {
	corners := []f32.Point{{X: -by, Y: -by}, {X: by, Y: -by}, {X: -by, Y: by}, {X: by, Y: by}}
	if by == 0 {
		corners = corners[:1]
	}
	r.ctx.BeginRenderPass(to.tex, driver.LoadDesc{Action: driver.LoadActionClear})
	r.ctx.Viewport(0, 0, to.size.X, to.size.Y)
	r.ctx.BindVertexBuffer(r.blitter.quadVerts, 0)
	r.ctx.BindTexture(0, from)
	scale, off := clipSpaceTransform(area, toSize)
	none := f32color.RGBA{}
	for _, c := range corners {
		uvScale, uvOff := texSpaceTransform(f32.FRect(area).Add(c), fromSize)
		uv := f32.AffineId().Scale(f32.Point{}, uvScale).Offset(uvOff)
		r.backdrops.add.blit(materialTexture, true, none, none, none, scale, off, 1/float32(len(corners)), uv)
	}
	r.ctx.EndRenderPass()
	r.ctx.PrepareTexture(to.tex)
}

// fitFBO makes f a texture of size.
func (r *renderer) fitFBO(f *FBO, size image.Point) {
	if f.size == size {
		return
	}
	if f.tex != nil {
		f.tex.Release()
	}
	tex, err := r.ctx.NewTexture(driver.TextureFormatSRGBA, size.X, size.Y, driver.FilterLinear, driver.FilterLinear,
		driver.BufferBindingTexture|driver.BufferBindingFramebuffer)
	if err != nil {
		panic(err)
	}
	f.size, f.tex = size, tex
}

func (b *backdrops) release() {
	if b.add.blitter == nil {
		return
	}
	for _, with := range []brush{b.erase, b.add} {
		with.blitter.release()
		with.coverer.release()
	}
	b.scene.tex.Release()
	for _, l := range b.levels {
		for _, f := range l {
			if f.tex != nil {
				f.tex.Release()
			}
		}
	}
}
