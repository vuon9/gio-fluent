// SPDX-License-Identifier: Unlicense OR MIT

package text

import (
	"encoding/binary"
	"hash/maphash"
	"math"
	"slices"
	"sync/atomic"
	"weak"

	"github.com/go-text/typesetting/font"
	gotextot "github.com/go-text/typesetting/font/opentype"

	"gioui.org/f32"
	f32internal "gioui.org/internal/f32"
	"gioui.org/internal/ops"
	"gioui.org/internal/scene"
	"gioui.org/op/clip"
)

// glyphShape is what a font has to draw a glyph at any size: an outline or a
// bitmap. Reading it from a variable font takes as long as laying out a line of
// text, so each is read once, and all lines that show the glyph share it.
type glyphShape struct {
	id       uint64 // unique among all shapers
	segments []gotextot.Segment
	bounds   f32internal.Rectangle // of the segments
	upem     float32
	bitmap   *font.GlyphBitmap
}

type glyphKey struct {
	face int
	gid  font.GID
}

var (
	lastShape atomic.Uint64
	lineSeed  = maphash.MakeSeed()
)

// glyphShape returns the shape of a glyph, or nil when there is no such face. The
// lines that are kept hold it, and when none shows the glyph any more, it goes.
func (s *shaperImpl) glyphShape(id GlyphID) *glyphShape {
	_, face, gid := splitGlyphID(id)
	if face >= len(s.faces) || s.faces[face] == nil {
		return nil
	}
	key := glyphKey{face, gid}
	if shape := s.shapes[key].Value(); shape != nil {
		return shape
	}
	shape := &glyphShape{id: lastShape.Add(1), upem: float32(s.faces[face].Upem())}
	switch data := s.faces[face].GlyphData(gid).(type) {
	case font.GlyphOutline:
		shape.segments = data.Segments
	case font.GlyphSVG:
		shape.segments = data.Outline.Segments
	case font.GlyphBitmap:
		shape.bitmap = &data
	}
	if !slices.ContainsFunc(shape.segments, func(s gotextot.Segment) bool { return s.Op != gotextot.SegmentOpMoveTo }) {
		shape.segments = nil // it draws nothing
	}
	shape.segments = slices.Clip(shape.segments)
	for i, seg := range shape.segments {
		for j, a := range seg.ArgsSlice() {
			p := f32.Pt(a.X, -a.Y)
			if i == 0 && j == 0 {
				shape.bounds = f32internal.Rectangle{Min: p, Max: p}
			}
			b := &shape.bounds
			b.Min = f32.Pt(min(b.Min.X, p.X), min(b.Min.Y, p.Y))
			b.Max = f32.Pt(max(b.Max.X, p.X), max(b.Max.Y, p.Y))
		}
	}
	if s.shapes == nil {
		s.shapes = make(map[glyphKey]weak.Pointer[glyphShape])
	}
	s.shapes[key] = weak.Make(shape)
	return shape
}

// glyphLine is the path of a line of text: the shapes of its glyphs and where
// they are. The points are only worked out for the GPU, which keeps what it drew.
type glyphLine []placedGlyph

type placedGlyph struct {
	shape *glyphShape
	at    f32.Point
	scale float32
}

// Shape converts the provided glyphs into a path. The path will enclose the forms
// of all vector glyphs.
func (s *shaperImpl) Shape(gs []Glyph) clip.PathSpec {
	line := make(glyphLine, 0, len(gs))
	var bounds f32internal.Rectangle
	var hash maphash.Hash
	hash.SetSeed(lineSeed)
	for _, g := range gs {
		shape := s.glyphShape(g.ID)
		if shape == nil || len(shape.segments) == 0 {
			continue
		}
		ppem, _, _ := splitGlyphID(g.ID)
		if ppem == 0 { // stands for a new line or an empty text, and has the ID of a letter
			continue
		}
		p := placedGlyph{
			shape: shape,
			at:    f32.Pt(fixedToFloat(g.X-gs[0].X-g.Offset.X), -fixedToFloat(g.Offset.Y)),
			scale: fixedToFloat(ppem) / shape.upem,
		}
		b := f32internal.Rectangle{Min: p.at.Add(shape.bounds.Min.Mul(p.scale)), Max: p.at.Add(shape.bounds.Max.Mul(p.scale))}
		if len(line) == 0 {
			bounds = b
		}
		bounds = bounds.Union(b)
		line = append(line, p)

		var key [20]byte
		bo := binary.LittleEndian
		bo.PutUint64(key[:], shape.id)
		bo.PutUint32(key[8:], math.Float32bits(p.at.X))
		bo.PutUint32(key[12:], math.Float32bits(p.at.Y))
		bo.PutUint32(key[16:], math.Float32bits(p.scale))
		hash.Write(key[:])
	}
	if len(line) == 0 {
		return clip.PathSpec{}
	}
	return clip.OutlineSpec(line, bounds.Round(), hash.Sum64())
}

// AppendPath implements ops.Outline.
func (l glyphLine) AppendPath(data []byte) []byte {
	contour := uint32(1)
	add := func(c scene.Command) {
		n := len(data)
		data = slices.Grow(data, 4+scene.CommandSize)[:n+4+scene.CommandSize]
		binary.LittleEndian.PutUint32(data[n:], contour)
		ops.EncodeCommand(data[n+4:], c)
	}
	var pen, start f32.Point
	// An open contour is closed by a gap.
	gap := func() {
		if pen != start {
			add(scene.Gap(pen, start))
		}
	}
	for _, g := range l {
		point := func(p gotextot.SegmentPoint) f32.Point {
			return f32.Pt(g.at.X+p.X*g.scale, g.at.Y-p.Y*g.scale)
		}
		for _, seg := range g.shape.segments {
			a := seg.Args
			switch seg.Op {
			case gotextot.SegmentOpMoveTo:
				gap()
				contour++
				pen = point(a[0])
				start = pen
			case gotextot.SegmentOpLineTo:
				if to := point(a[0]); to != pen {
					add(scene.Line(pen, to))
					pen = to
				}
			case gotextot.SegmentOpQuadTo:
				to := point(a[1])
				add(scene.Quad(pen, point(a[0]), to))
				pen = to
			case gotextot.SegmentOpCubeTo:
				to := point(a[2])
				add(scene.Cubic(pen, point(a[0]), point(a[1]), to))
				pen = to
			}
		}
	}
	gap()
	return data
}
