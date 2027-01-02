// SPDX-License-Identifier: Unlicense OR MIT

package headless

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// TestBand draws shapes whose sides are vertical for long, of which the atlas has one
// row, and wants each to look as with sides that lean by far less than a pixel, of
// which it has all rows.
func TestBand(t *testing.T) {
	type side func(p *clip.Path, to f32.Point)
	// pane adds a shape with slanted corners, the other way round for a hole.
	pane := func(p *clip.Path, lo, hi f32.Point, cut float32, hole bool, line side) {
		pts := []f32.Point{{X: lo.X + cut, Y: lo.Y}, {X: hi.X - cut, Y: lo.Y}, {X: hi.X, Y: lo.Y + cut}, {X: hi.X, Y: hi.Y - cut},
			{X: hi.X - cut, Y: hi.Y}, {X: lo.X + cut, Y: hi.Y}, {X: lo.X, Y: hi.Y - cut}, {X: lo.X, Y: lo.Y + cut}}
		if hole {
			for i := range len(pts) / 2 {
				pts[i], pts[len(pts)-1-i] = pts[len(pts)-1-i], pts[i]
			}
		}
		p.MoveTo(pts[0])
		for _, to := range pts[1:] {
			line(p, to)
		}
		p.Close()
	}
	full := func(p *clip.Path, line side) { pane(p, f32.Pt(0, 0), f32.Pt(300, 400), 20, false, line) }
	ring := func(p *clip.Path, line side) {
		full(p, line)
		pane(p, f32.Pt(3, 3), f32.Pt(297, 397), 20, true, line)
	}
	steps := func(p *clip.Path, line side) { // whose widest part is not its highest
		for i, to := range []f32.Point{{X: 50}, {X: 250}, {X: 250, Y: 90}, {X: 300, Y: 90}, {X: 300, Y: 400}, {X: 0, Y: 400}, {X: 0, Y: 90}, {X: 50, Y: 90}} {
			if i == 0 {
				p.MoveTo(to)
			} else {
				line(p, to)
			}
		}
		p.Close()
	}
	red, blue := color.NRGBA{R: 200, G: 60, B: 60, A: 255}, color.NRGBA{R: 60, G: 90, B: 250, A: 255}
	plain := func(ops *op.Ops) { paint.Fill(ops, red) }
	picture := image.NewRGBA(image.Rect(0, 0, 30, 40))
	for i := range picture.Pix {
		picture.Pix[i] = uint8(i * 7)
		if i%4 == 3 {
			picture.Pix[i] = 255
		}
	}
	fills := map[string]func(ops *op.Ops){
		"color": plain,
		"gradient": func(ops *op.Ops) {
			paint.LinearGradientOp{Stop2: f32.Pt(300, 400), Color1: red, Color2: blue}.Add(ops)
			paint.PaintOp{}.Add(ops)
		},
		"picture": func(ops *op.Ops) {
			defer op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(10, 10))).Push(ops).Pop()
			paint.NewImageOp(picture).Add(ops)
			paint.PaintOp{}.Add(ops)
		},
		"shapes in it": func(ops *op.Ops) {
			for y := -10; y < 400; y += 45 {
				for x := -15; x < 300; x += 60 { // in the middle, over the sides and in the corners
					paint.FillShape(ops, blue, clip.Ellipse(image.Rect(x, y, x+50, y+40)).Op(ops))
				}
			}
		},
		"glass": func(ops *op.Ops) {
			paint.BackdropOp{Sigma: 6}.Add(ops)
			paint.PaintOp{}.Add(ops)
		},
	}
	for shape, path := range map[string]func(p *clip.Path, line side){"pane": full, "ring": ring, "steps": steps} {
		for name, fill := range fills {
			t.Run(shape+" with "+name, func(t *testing.T) {
				draw := func(line side) *image.RGBA {
					w, release := newTestWindow(t)
					defer release()
					ops := new(op.Ops)
					paint.Fill(ops, color.NRGBA{R: 240, G: 240, B: 240, A: 255})
					paint.FillShape(ops, blue, clip.Rect(image.Rect(100, 0, 160, 600)).Op())
					op.Affine(f32.AffineId().Offset(f32.Pt(30.25, 40.5))).Add(ops)
					var p clip.Path
					p.Begin(ops)
					path(&p, line)
					defer clip.Outline{Path: p.End()}.Op().Push(ops).Pop()
					fill(ops)
					if err := w.Frame(ops); err != nil {
						t.Fatal(err)
					}
					img := image.NewRGBA(image.Rectangle{Max: w.Size()})
					if err := w.Screenshot(img); err != nil {
						t.Fatal(err)
					}
					return img
				}
				got := draw((*clip.Path).LineTo)
				want := draw(func(p *clip.Path, to f32.Point) {
					mid := p.Pos().Add(to).Mul(.5)
					p.QuadTo(mid.Add(f32.Pt(.001, 0)), to)
				})
				for i := range want.Pix {
					if d := int(got.Pix[i]) - int(want.Pix[i]); d < -3 || d > 3 {
						t.Fatalf("at %d,%d: %v, want %v", i/4%want.Rect.Dx(), i/4/want.Rect.Dx(), got.Pix[i/4*4:i/4*4+4], want.Pix[i/4*4:i/4*4+4])
					}
				}
			})
		}
	}
}
