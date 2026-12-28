// SPDX-License-Identifier: Unlicense OR MIT

package headless

import (
	"image"
	"image/color"
	"math/rand"
	"testing"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// TestCovers draws frames one after the other in one window, where shapes
// move, change and leave, and wants each as a new window draws it.
func TestCovers(t *testing.T) {
	draw := func(w *Window, frame int64) []byte {
		rnd, ops := rand.New(rand.NewSource(frame/3)), new(op.Ops)
		paint.Fill(ops, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		for i := range 60 {
			at := f32.Pt(float32(rnd.Intn(700))+float32(rnd.Intn(4))/4, float32(rnd.Intn(500))-float32(frame*7))
			size := image.Pt(8+rnd.Intn(9)*20, 8+rnd.Intn(9)*20)
			o := op.Affine(f32.AffineId().Offset(at)).Push(ops)
			c := clip.UniformRRect(image.Rectangle{Max: size}, 2+i%7).Push(ops)
			paint.Fill(ops, color.NRGBA{R: uint8(i * 4), G: uint8(255 - i*3), B: 128, A: 200})
			c.Pop()
			o.Pop()
		}
		if err := w.Frame(ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rectangle{Max: w.Size()})
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img.Pix
	}
	var want [][]byte
	for i := range int64(24) {
		w, release := newTestWindow(t)
		want = append(want, draw(w, i))
		release()
	}
	w, release := newTestWindow(t)
	defer release()
	for i, pix := range want {
		for k, got := range draw(w, int64(i)) {
			if d := int(got) - int(pix[k]); d < -1 || d > 1 { // where a cover is in the atlas rounds it
				t.Fatalf("frame %d differs at %d: %d, want %d", i, k/4, got, pix[k])
			}
		}
	}
}
