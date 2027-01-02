// SPDX-License-Identifier: Unlicense OR MIT

package metal

import (
	"image"
	"image/color"

	"gioui.org/internal/f32color"
)

// halve is the next mipmap of an sRGB picture: each pixel is the average, as light,
// of the four it covers.
func halve(pixels []byte, stride int, size image.Point) ([]byte, image.Point) {
	to := image.Pt(max(size.X/2, 1), max(size.Y/2, 1))
	out := make([]byte, 0, to.X*to.Y*4)
	for y := range to.Y {
		for x := range to.X {
			var sum f32color.RGBA
			for i := range 4 {
				at := min(2*y+i/2, size.Y-1)*stride + min(2*x+i%2, size.X-1)*4
				c := f32color.LinearFromSRGB(color.NRGBA{R: pixels[at], G: pixels[at+1], B: pixels[at+2], A: 255})
				sum.R, sum.G, sum.B, sum.A = sum.R+c.R/4, sum.G+c.G/4, sum.B+c.B/4, sum.A+float32(pixels[at+3])/4
			}
			c := f32color.RGBA{R: sum.R, G: sum.G, B: sum.B, A: 1}.SRGB()
			out = append(out, c.R, c.G, c.B, uint8(sum.A+.5))
		}
	}
	return out, to
}
