package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/vuon9/rime"
)

// The scenes: a small drawing of what each color scheme is about, in its colors.
// They are drawn in a box of sceneWide by sceneHigh.

const sceneWide, sceneHigh = 400, 250

// mark is one shape of a scene: filled, from color a at y0 to b at y1, or with
// line a line that wide.
type mark struct {
	path   rime.VectorPath
	a, b   color.NRGBA
	y0, y1 float32
	line   float32
	glow   *paint.ImageOp // or a soft light in box
	box    f32.Point      // its top left
	wide   float32
}

// scene is drawn from its first mark to its last. It has the colors of its scheme.
type scene struct {
	rime.Shades
	dark  bool
	marks []mark
}

func (s *scene) shade(d string, y0, y1 float32, a, b color.NRGBA) {
	s.marks = append(s.marks, mark{path: rime.ParsePath(d), a: a, b: b, y0: y0, y1: y1})
}
func (s *scene) fill(c color.NRGBA, d string) { s.shade(d, 0, 1, c, c) }
func (s *scene) sky(a, b color.NRGBA)         { s.shade(box(0, 0, sceneWide, sceneHigh), 0, sceneHigh, a, b) }
func (s *scene) line(c color.NRGBA, wide float32, d string) {
	s.marks = append(s.marks, mark{path: rime.ParsePath(d), a: c, line: wide})
}

// glow is a light at x and y that is gone at r.
func (s *scene) glow(c color.NRGBA, x, y, r float32) {
	const n = 48
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for i := range n * n {
		far := math.Hypot(float64(i%n)-(n-1)/2., float64(i/n)-(n-1)/2.) / (n / 2)
		a := math.Pow(max(0, 1-far), 1.6) * float64(c.A) / 255
		k := math.Pow(a, 1/2.2) // Gio blends light itself
		img.SetRGBA(i%n, i/n, color.RGBA{uint8(float64(c.R) * k), uint8(float64(c.G) * k), uint8(float64(c.B) * k), uint8(255 * a)})
	}
	op := paint.NewImageOp(img)
	s.marks = append(s.marks, mark{glow: &op, box: f32.Pt(x-r, y-r), wide: 2 * r})
}

// by is night in the dark theme and day in the light one.
func (s *scene) by(night, day color.NRGBA) color.NRGBA {
	if s.dark {
		return night
	}
	return day
}

func (s *scene) share(night, day float64) float64 {
	if s.dark {
		return night
	}
	return day
}

func (s *scene) layout(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	k := float32(size.X) / sceneWide
	for _, m := range s.marks {
		if m.glow != nil {
			at := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(m.wide, m.wide).Mul(k/float32(m.glow.Size().X))).Offset(m.box.Mul(k))).Push(gtx.Ops)
			m.glow.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			at.Pop()
			continue
		}
		shape := clip.Outline{Path: m.path.Spec(gtx, k)}.Op()
		if m.line > 0 {
			shape = clip.Stroke{Path: m.path.Spec(gtx, k), Width: m.line * k}.Op()
		}
		if m.line > 0 || m.a == m.b {
			paint.FillShape(gtx.Ops, m.a, shape)
			continue
		}
		in := shape.Push(gtx.Ops)
		paint.LinearGradientOp{Stop1: f32.Pt(0, m.y0*k), Stop2: f32.Pt(0, m.y1*k), Color1: m.a, Color2: m.b}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		in.Pop()
	}
	return layout.Dimensions{Size: size}
}

// hex is a color as people write it, and see is c with that share of it left.
func hex(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}
func see(c color.NRGBA, share float64) color.NRGBA { c.A = uint8(share * 255); return c }

// mix is a with that share of b in it.
func mix(a, b color.NRGBA, share float64) color.NRGBA {
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*share + .5) }
	return color.NRGBA{R: f(a.R, b.R), G: f(a.G, b.G), B: f(a.B, b.B), A: 255}
}

// Shapes, as SVG paths.
func box(x, y, w, h float64) string { return fmt.Sprintf("M%g %gh%gv%gh%gZ", x, y, w, h, -w) }
func disc(x, y, r float64) string   { return oval(x, y, r, r) }
func oval(x, y, rx, ry float64) string {
	return fmt.Sprintf("M%g %ga%g %g 0 1 1 %g 0a%g %g 0 1 1 %g 0Z", x-rx, y, rx, ry, 2*rx, rx, ry, -2*rx)
}

// slice is the part of a disc from y0 to y1.
func slice(x, y, r, y0, y1 float64) string {
	half := func(at float64) float64 { return math.Sqrt(max(0, r*r-(at-y)*(at-y))) }
	a, b := half(y0), half(y1)
	return fmt.Sprintf("M%g %gL%g %gA%g %g 0 0 1 %g %gL%g %gA%g %g 0 0 1 %g %gZ", x-a, y0, x+a, y0, r, r, x+b, y1, x-b, y1, r, r, x-a, y0)
}

// around is n points on a circle, the first at the top.
func around(x, y, r float64, n int) [][2]float64 {
	out := make([][2]float64, n)
	for i := range out {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(n))
		out[i] = [2]float64{x + r*sin, y - r*cos}
	}
	return out
}

// marigold is a flower, seen from the front.
func (s *scene) marigold(x, y, r float64, c color.NRGBA) {
	outer, inner := "", ""
	for _, p := range around(x, y, r*.68, 9) {
		outer += disc(p[0], p[1], r*.34)
	}
	for _, p := range around(x, y, r*.34, 6) {
		inner += disc(p[0], p[1], r*.26)
	}
	s.fill(c, outer)
	s.fill(c, disc(x, y, r*.7))
	s.fill(mix(c, hex(0xffe08a), .45), inner)
	s.fill(mix(c, hex(0x7a2c00), .35), disc(x, y, r*.17))
}

// scenes are the drawings, by the name of their scheme.
var scenes = map[string]func(s *scene){
	"Calm": func(s *scene) {
		s.sky(mix(s.Lights[1], s.Room, .3), mix(s.Lights[0], s.Glass, .35))
		s.fill(s.by(mix(s.Accent, s.Text, .55), hex(0xfffdf2)), disc(262, 112, 40))
		s.fill(mix(s.Lights[2], s.Accent, .3), "M0 128Q70 92 150 124T400 108V160H0Z")
		s.shade(box(0, 146, 400, 104), 146, 250, mix(s.Lights[0], s.Accent, .35), s.Lights[3])
		for i, r := range []float64{34, 66, 104, 150} {
			s.line(see(s.by(s.Text, hex(0xffffff)), []float64{.7, .4, .22, .12}[i]), 2.5, oval(262, 196, r, r/5))
		}
	},
	"Focus": func(s *scene) {
		metal := s.by(hex(0xd8d4cb), s.Accent)
		s.sky(s.by(hex(0x1d1d1c), hex(0xdedbd5)), s.by(hex(0x30302e), hex(0xf0eeea)))
		s.fill(see(hex(0xffc65c), s.share(.2, .6)), "M206 112L268 76L376 204H196Z")
		s.fill(s.by(hex(0x4a4742), hex(0xb9b4ab)), box(0, 204, 400, 46))
		s.fill(see(hex(0xffd27a), s.share(.5, .75)), oval(286, 212, 98, 8))
		s.fill(s.by(hex(0xf1efea), hex(0xffffff)), "M252 196H326L338 206H242Z")
		s.line(metal, 7, "M92 200L124 118L210 48")
		s.fill(metal, disc(124, 118, 8)+"M58 204Q58 192 92 192T126 204Z")
		s.fill(s.by(s.Accent, hex(0xf0b04a)), "M199 54L221 41L268 76L206 112Z")
	},
	"Cozy": func(s *scene) {
		s.sky(s.by(hex(0x4a2a1f), hex(0xe9b994)), s.by(hex(0x351d16), hex(0xf0cfa9)))
		s.fill(s.by(hex(0x6e3f2c), hex(0xb8745a)), box(34, 40, 226, 176)+box(20, 28, 254, 18))
		s.fill(hex(0x1c0f0b), "M68 216V128Q68 76 147 76T226 128V216Z")
		s.glow(hex(0xff8a2b), 147, 178, 96)
		s.fill(hex(0xe2571f), "M92 212Q82 168 112 148Q112 164 124 166Q118 124 152 100Q150 130 172 144Q176 134 174 126Q208 160 200 212Z")
		s.fill(hex(0xffb13d), "M116 212Q108 180 132 164Q134 176 142 176Q142 150 158 138Q158 158 172 168Q184 186 176 212Z")
		s.fill(hex(0xffe9a8), "M134 212Q130 194 148 178Q164 194 160 212Z")
		s.fill(s.by(hex(0x241410), hex(0xc98d68)), box(0, 212, 400, 38))
		s.line(s.by(hex(0xf5e9df), hex(0xfffaf3)), 9, "M344 164Q372 160 368 182T338 200")
		s.fill(s.by(hex(0xf5e9df), hex(0xfffaf3)), "M276 152H346V204Q346 224 326 224H296Q276 224 276 204Z")
		s.fill(hex(0x7a4024), oval(311, 153, 35, 8))
		s.line(see(s.by(s.Text, hex(0xffffff)), s.share(.3, .8)), 5, "M298 136Q286 118 300 104T298 74M324 136Q312 118 326 104T324 74")
	},
	"Joyful": func(s *scene) {
		s.sky(s.by(hex(0x4a1f14), hex(0xffe9b8)), s.by(hex(0x6b2f12), hex(0xffd3a1)))
		for i := range 8 {
			x, c := float64(i*50), hex(0xfff6e6)
			if i%2 == 0 {
				c = hex(0xf0503c)
			}
			s.fill(c, box(x, 0, 50, 52)+fmt.Sprintf("M%g 51h50a25 22 0 0 1 -50 0Z", x))
		}
		s.fill(hex(0xff9a2e), disc(92, 172, 40)+disc(150, 178, 34))
		s.fill(hex(0xffd23c), oval(214, 176, 42, 32)+oval(256, 176, 8, 7))
		s.fill(hex(0xa9d63f), disc(120, 126, 30)+disc(184, 130, 28))
		s.fill(hex(0x3f8f35), slice(312, 122, 78, 122, 200))
		s.fill(hex(0xf6f3c9), slice(312, 122, 69, 122, 191))
		s.fill(hex(0xf2465a), slice(312, 122, 62, 122, 184))
		for _, p := range [][2]float64{{284, 138}, {312, 146}, {340, 138}, {298, 160}, {326, 160}} {
			s.fill(hex(0x3a1220), oval(p[0], p[1], 3.5, 5.5))
		}
		s.fill(s.by(hex(0x9a5a2a), hex(0xc98645)), box(0, 200, 400, 50))
		s.fill(see(hex(0), .12), box(0, 222, 400, 4)+box(0, 200, 400, 4))
	},
	"Dreamy": func(s *scene) {
		s.sky(s.by(hex(0x2a2168), hex(0xb9a6f6)), s.by(hex(0xb8607c), hex(0xffd9b8)))
		s.glow(s.by(hex(0xffb087), hex(0xfff0c2)), 120, 236, 150)
		s.fill(s.by(hex(0xf4ecff), hex(0xffffff)), "M318 40A34 34 0 1 0 338 98A38 38 0 0 1 318 40Z")
		for _, p := range [][3]float64{{60, 40, 2.6}, {118, 74, 1.8}, {176, 32, 2.2}, {232, 66, 1.8}, {252, 24, 2.4}, {372, 128, 2}, {30, 98, 1.8}} {
			s.fill(see(hex(0xffffff), .8), disc(p[0], p[1], p[2]))
		}
		cloud := func(x, y, k float64, c color.NRGBA) {
			s.fill(c, disc(x, y, 24*k)+disc(x+34*k, y-14*k, 32*k)+disc(x+76*k, y-4*k, 26*k)+disc(x+106*k, y+6*k, 18*k)+box(x-14*k, y, 128*k, 24*k))
		}
		cloud(230, 168, 1.1, s.by(hex(0x7a4f96), hex(0xe9d3f7)))
		cloud(18, 196, 1.3, s.by(hex(0x9c5b8f), hex(0xfbe3ec)))
		cloud(170, 226, 1.7, s.by(hex(0xc97b92), hex(0xfff4ee)))
	},
	"Hoi An": func(s *scene) {
		s.sky(mix(s.Lights[3], s.Room, s.share(.35, .1)), mix(s.Lights[1], s.Room, .25))
		s.fill(mix(s.Room, s.Lights[2], .55), box(0, 200, 400, 50))
		thread := see(s.Text, .45)
		s.line(thread, 2, "M0 26Q200 66 400 20")
		for i, l := range []struct {
			x, y, r float64
			c       color.NRGBA
		}{{78, 38, 30, hex(0xf7bb3f)}, {186, 45, 42, mix(s.by(s.Lights[0], s.Accent), hex(0xe2402a), .55)}, {300, 38, 34, mix(s.Lights[2], hex(0x1d8a7d), .6)}} {
			y, r := l.y+l.r*1.05+20, l.r
			s.line(thread, 2, fmt.Sprintf("M%g %gV%g", l.x, l.y, y-r*.8))
			s.glow(see(l.c, .8), float32(l.x), float32(y), float32(r*2.1))
			s.line(l.c, 5, fmt.Sprintf("M%g %gv%g", l.x, y+r*.9, r*.62))
			s.fill(l.c, oval(l.x, y, r, r*.84))
			s.line(see(hex(0xfff4d6), .45), 1.6, oval(l.x, y, r*.33, r*.82)+oval(l.x, y, r*.7, r*.82))
			s.fill(hex(0x5b2a16), box(l.x-r*.36, y-r*.93, r*.72, r*.17)+box(l.x-r*.36, y+r*.77, r*.72, r*.17))
			for j, w := range []float64{.9, .6, .75} {
				s.fill(see(l.c, []float64{.75, .5, .3}[j]), box(l.x-r*w, float64(211+11*j)+float64(i%2), 2*r*w, 5))
			}
		}
	},
	"Kyoto": func(s *scene) {
		s.sky(s.by(s.Room, s.Glass), s.by(s.Lights[0], s.Lights[1]))
		s.fill(s.by(s.Accent, hex(0x8aa84a)), disc(292, 82, 48))
		cloth, thread := s.by(s.Lights[0], s.Accent), s.by(s.Text, s.Glass)
		thread = mix(thread, cloth, .18)
		for row := range 6 {
			for i, r := range []float64{40, 36.8, 26.4, 23.2, 12.8, 9.6} {
				d := ""
				for x := -80 + 40*(row%2); x <= 440; x += 80 {
					d += disc(float64(x), float64(178+20*row), r)
				}
				s.fill([]color.NRGBA{thread, cloth}[i%2], d)
			}
		}
	},
	"Jaipur": func(s *scene) {
		s.sky(s.by(hex(0x3c1530), hex(0xfbd39a)), s.by(hex(0x8c2f4c), hex(0xf9b8a8)))
		wall, trim, deep := s.by(hex(0xc24f63), hex(0xe98a80)), s.by(hex(0xf6c6b4), hex(0xfff1e6)), s.by(hex(0x4a1530), hex(0xa8405a))
		for i := range 5 {
			x := float64(20 + i*72)
			s.fill(wall, fmt.Sprintf("M%g 98Q%g 56 %g 48Q%g 56 %g 98Z", x+6, x+8, x+36, x+64, x+66)+box(x+34.5, 34, 3, 18))
		}
		s.fill(wall, box(0, 96, 400, 154))
		s.fill(trim, box(0, 96, 400, 6)+box(0, 176, 400, 5))
		arch := func(x, y, w, h float64) string {
			return fmt.Sprintf("M%g %gV%gQ%g %g %g %gQ%g %g %g %gV%gZ", x-w, y, y-h*.55, x-w, y-h*.86, x, y-h, x+w, y-h*.86, x+w, y-h*.55, y)
		}
		for i := range 5 {
			x := float64(56 + i*72)
			s.fill(trim, arch(x, 170, 25, 62)+arch(x, 254, 25, 66))
			s.fill(deep, arch(x, 170, 19, 54)+arch(x, 254, 19, 58))
		}
		for i := range 15 {
			t := float64(i) / 14
			s.marigold(400*t, 12+4*26*t*(1-t), 14, []color.NRGBA{hex(0xff9d1c), hex(0xffc22e)}[i%2])
		}
	},
	"Marrakech": func(s *scene) {
		s.sky(s.by(hex(0x2430a6), hex(0x3b4ad6)), s.by(hex(0x1b2480), hex(0x5566e6)))
		clay := s.by(hex(0xb5623a), hex(0xdc8a5c))
		s.fill(clay, "M98 226V130A72 72 0 1 1 222 130V226Z")
		s.shade("M116 226V136A56 56 0 1 1 204 136V226Z", 40, 226, s.by(hex(0x6a2f52), hex(0xffe2a8)), s.by(hex(0xf0a24e), hex(0xf7b46c)))
		s.fill(s.by(hex(0xffd98a), hex(0xfff6df)), disc(160, 116, 22))
		s.fill(s.by(hex(0x8a4a2c), hex(0xc9764a)), box(0, 222, 400, 28))
		for i := range 10 {
			s.fill(s.by(hex(0xe9b483), hex(0xf6d9b0)), fmt.Sprintf("M%d 236l10 -8l10 8l-10 8Z", 10+i*40))
		}
		leaf := s.by(hex(0x3f8f6b), hex(0x2f8f63))
		for _, a := range []float64{-62, -36, -12, 12, 36, 62} {
			sin, cos := math.Sincos(a * math.Pi / 180)
			s.fill(leaf, fmt.Sprintf("M%g 170Q%g %g %g %gQ%g %g %g 170Z", 306-7*cos, 306+50*sin-12*cos, 170-50*cos-8*sin, 306+98*sin, 170-98*cos, 306+50*sin+12*cos, 170-50*cos+8*sin, 306+7*cos))
		}
		s.fill(s.by(hex(0xf2c14e), hex(0xf7cf5e)), "M272 164H340L330 224H282Z"+box(266, 158, 80, 13))
	},
	"Oaxaca": func(s *scene) {
		s.sky(s.by(hex(0x24123a), hex(0xffe2a6)), s.by(hex(0x4a1746), hex(0xffc27d)))
		s.line(s.by(hex(0xfdf1e6), hex(0x6a3b2a)), 2.5, "M0 26Q200 44 400 26")
		bg := s.by(hex(0x34143f), hex(0xffd595))
		for i, c := range []color.NRGBA{hex(0xe8348c), hex(0x14a39a), hex(0xff8a1f), hex(0x8a3fc0)} {
			x, d := float64(14+i*96), "M%g 34H%gV132"
			d = fmt.Sprintf(d, x, x+84)
			for j := range 6 {
				d += fmt.Sprintf("a7 9 0 0 1 -14 0%s", map[bool]string{true: "Z", false: ""}[j == 5])
			}
			s.fill(c, d)
			mx, holes := x+42, ""
			for _, p := range around(mx, 84, 21, 8) {
				holes += oval(p[0], p[1], 5.5, 5.5)
			}
			for j := range 5 {
				holes += fmt.Sprintf("M%g 46l5 -5l5 5l-5 5Z", x+11+float64(j)*13) + fmt.Sprintf("M%g 122l5 -5l5 5l-5 5Z", x+11+float64(j)*13)
			}
			s.fill(bg, holes+disc(mx, 84, 9))
		}
		for i := range 8 {
			s.marigold(float64(i*58), 206+float64(i%2)*14, 34, []color.NRGBA{hex(0xff8a14), hex(0xffb020)}[i%2])
		}
		for i := range 7 {
			s.marigold(float64(28+i*58), 244, 28, []color.NRGBA{hex(0xffa51f), hex(0xf47a12)}[i%2])
		}
	},
	"Nord": func(s *scene) {
		s.sky(s.by(s.Room, s.Glass), mix(s.Lights[0], s.Glass, .35))
		share := s.share(.32, .55)
		s.fill(see(hex(0xa3be8c), share), "M-10 92C80 20 150 120 240 50S380 40 420 10V52C360 90 300 76 240 100S90 96 -10 140Z")
		s.fill(see(hex(0x88c0d0), share), "M-10 62C90 0 170 90 260 24S380 20 420 -10V20C340 60 300 40 250 66S90 60 -10 104Z")
		s.fill(see(hex(0xb48ead), share*.8), "M-10 128C120 70 220 130 420 60V84C300 130 160 124 -10 164Z")
		s.fill(s.by(hex(0x4c566a), hex(0x81a1c1)), "M0 190L70 128L120 168L196 96L262 164L318 122L400 186V250H0Z")
		s.fill(hex(0xeceff4), "M196 96L224 125L207 122L196 134L184 121L168 122.500Z"+"M70 128L89 143L74 147L62 143L53 143Z"+"M318 122L342 141L322 144L308 138L296 138.700Z")
		s.fill(s.by(hex(0x2e3440), hex(0x5e81ac)), "M0 226L92 176L170 216L262 170L400 222V250H0Z")
	},
	"Dracula": func(s *scene) {
		s.sky(s.by(hex(0x21222c), hex(0xd9cff7)), s.by(hex(0x4b3f78), hex(0xffe3ef)))
		s.glow(see(s.by(hex(0xbd93f9), hex(0xffffff)), .7), 256, 98, 130)
		s.fill(s.by(hex(0xf8f8f2), hex(0xfffbeb)), disc(256, 98, 58))
		castle := s.by(hex(0x15151d), hex(0x644ac9))
		s.fill(s.by(hex(0x343746), hex(0xb3a2ee)), "M0 214Q90 168 200 196T400 178V250H0Z")
		s.fill(castle, "M0 236Q80 190 176 200T400 222V250H0Z"+
			box(78, 120, 92, 90)+box(64, 92, 30, 118)+box(154, 78, 32, 132)+box(108, 98, 32, 40)+
			"M58 94L79 48L100 94ZM148 80L170 26L192 80ZM102 100L124 66L146 100Z")
		s.fill(s.by(hex(0xffb86c), hex(0xffe08a)), "M73 118q6 -12 12 0v14h-12ZM164 106q6 -12 12 0v14h-12ZM118 118q6 -12 12 0v12h-12ZM98 160q6 -12 12 0v14h-12ZM136 160q6 -12 12 0v14h-12Z")
		bat := func(x, y, k float64) string {
			at := func(px, py float64) string { return fmt.Sprintf("%g %g", x+px*k, y+py*k) }
			return "M" + at(-30, -8) + "Q" + at(-14, -14) + " " + at(-5, -3) + "L" + at(-4, -9) + "L" + at(0, -5) + "L" + at(4, -9) + "L" + at(5, -3) + "Q" + at(14, -14) + " " + at(30, -8) +
				"Q" + at(22, -4) + " " + at(20, 5) + "Q" + at(13, 0) + " " + at(8, 6) + "Q" + at(4, 3) + " " + at(0, 10) + "Q" + at(-4, 3) + " " + at(-8, 6) + "Q" + at(-13, 0) + " " + at(-20, 5) + "Q" + at(-22, -4) + " " + at(-30, -8) + "Z"
		}
		s.fill(s.by(hex(0x15151d), hex(0x3b2a86)), bat(262, 84, 1.1)+bat(330, 46, .8)+bat(298, 134, .6))
	},
	"Solarized": func(s *scene) {
		s.sky(s.by(hex(0x002b36), hex(0xfdf6e3)), s.by(hex(0x073642), hex(0xeee8d5)))
		quiet := s.by(hex(0x586e75), hex(0x93a1a1))
		for _, r := range []float64{66, 92, 118} {
			s.line(see(quiet, .4), 1.6, disc(200, 125, r))
		}
		for i, c := range []uint32{0xb58900, 0xcb4b16, 0xdc322f, 0xd33682, 0x6c71c4, 0x268bd2, 0x2aa198, 0x859900} {
			sin, cos := math.Sincos(float64(i) * math.Pi / 4)
			at := func(along, side float64) string {
				return fmt.Sprintf("%g %g", 200+along*sin+side*cos, 125-along*cos+side*sin)
			}
			s.fill(hex(c), "M"+at(52, 0)+"Q"+at(78, -26)+" "+at(108, 0)+"Q"+at(78, 26)+" "+at(52, 0)+"Z")
			s.fill(hex(c), disc(200+118*sin, 125-118*cos, 4.5))
		}
		s.fill(hex(0xb58900), disc(200, 125, 36))
		s.fill(s.by(hex(0xeee8d5), hex(0xfdf6e3)), disc(200, 125, 24))
		s.fill(s.by(hex(0x002b36), hex(0x073642)), disc(200, 125, 11))
	},
	"Catppuccin": func(s *scene) {
		s.sky(s.by(hex(0x181825), hex(0xdce0e8)), s.by(hex(0x45406a), hex(0xf5e3ee)))
		for i, p := range [][3]float64{{52, 70, 20}, {96, 32, 11}, {330, 52, 24}, {370, 112, 13}, {38, 152, 12}, {300, 20, 9}} {
			s.fill(hex([]uint32{0xf5c2e7, 0xf9e2af, 0x94e2d5, 0xfab387, 0x89b4fa, 0xa6e3a1}[i]), disc(p[0], p[1], p[2]))
		}
		cup, ink := s.by(hex(0xcba6f7), hex(0x8839ef)), s.by(hex(0x1e1e2e), hex(0xeff1f5))
		s.fill(s.by(hex(0x11111b), hex(0xbcc0cc)), oval(200, 226, 122, 12))
		s.line(cup, 13, "M264 128Q318 118 308 156T252 190")
		s.fill(cup, "M126 104L132 56L170 92ZM274 104L268 56L230 92Z")
		s.fill(cup, "M126 98H274V170Q274 224 220 224H180Q126 224 126 170Z")
		s.fill(s.by(hex(0xf5e0dc), hex(0xffffff)), oval(200, 99, 74, 15))
		s.fill(hex(0xf5c2e7), disc(150, 172, 9)+disc(250, 172, 9))
		s.fill(ink, disc(168, 156, 7)+disc(232, 156, 7))
		s.line(ink, 4, "M186 168Q193 178 200 168Q207 178 214 168")
	},
	"Synthwave": func(s *scene) {
		s.sky(s.by(s.Room, s.Lights[1]), mix(s.Lights[1], s.Lights[0], .5))
		for i, y := range []float64{32, 100, 118, 137, 157} {
			end := []float64{96, 112, 129, 147, 162}[i]
			s.shade(slice(200, 106, 74, y, end), 32, 176, hex(0xffd166), s.Accent)
		}
		s.fill(s.by(s.Glass, mix(s.Accent, hex(0x4b1a7a), .55)), box(0, 162, 400, 88))
		line := s.by(s.Accent, hex(0xffc6ec))
		for k := -10; k <= 10; k++ {
			s.line(line, 2, fmt.Sprintf("M%d 162L%d 250", 200+k*22, 200+k*92))
		}
		for _, l := range [][2]float32{{162, 3}, {170, 1.5}, {182, 1.8}, {199, 2}, {223, 2.4}} {
			s.line(line, l[1], fmt.Sprintf("M0 %gH400", l[0]))
		}
	},
	"Handheld": func(s *scene) {
		one, two, three, four := hex(0x9bbc0f), hex(0x8bac0f), hex(0x306230), hex(0x0f380f)
		if s.dark {
			one, two, three, four = four, hex(0x1d4a1d), hex(0x5b7a12), hex(0x9bbc0f)
		}
		// one letter a block of ten: the sky, a hill, the ground and what stands on it
		picture := []string{
			"........................................",
			"........................................",
			".....bbbb...............................",
			"...bbbbbbbb....................bbbb.....",
			"..bbbbbbbbbb..................bbbbbbb...",
			"..............dd.dd.dd..................",
			"..............dd.dd.dd..................",
			"................................dcccc...",
			"................................dccccc..",
			"..............cccccccc..........dcccc...",
			"..............cdcccdcc..........d.......",
			"................................d.......",
			".......dd............bbb........d.......",
			"......dddd..........bbbbb.......d.......",
			"......dcdc.........bbbbbbb......d.......",
			".....dddddd.......bbbbbbbbb.....d.......",
			"......d..d.......bbbbbbbbbbb....d.......",
			"dddddddddddddddddddd....dddddddddddddddd",
			"cccccccccccccccccccc....cccccccccccccccc",
			"ccdcccccdccccccdcccc....ccccdccccccdcccc",
			"cccccdccccccdccccccc....cdccccccdccccccc",
			"cccccccccccccccccccc....cccccccccccccccc",
			"ccdccccccccdccccccdc....ccccccdccccccdcc",
			"cccccccccccccccccccc....cccccccccccccccc",
			"cccccccccccccccccccc....cccccccccccccccc",
		}
		s.sky(one, one)
		for i, c := range []color.NRGBA{two, three, four} {
			d := ""
			for y, row := range picture {
				for x := 0; x < len(row); x++ {
					n := 0
					for x+n < len(row) && row[x+n] == "bcd"[i] {
						n++
					}
					if n > 0 {
						d += box(float64(x*10), float64(y*10), float64(n*10), 10.3)
						x += n
					}
				}
			}
			s.fill(c, d)
		}
	},
	"Desert Planet": func(s *scene) {
		s.sky(s.by(s.Lights[2], s.Lights[3]), s.by(s.Lights[0], s.Lights[1]))
		moon := mix(s.Accent, hex(0xffffff), s.share(.25, .1))
		s.fill(moon, disc(286, 66, 30))
		s.fill(mix(moon, s.by(s.Text, hex(0xffffff)), .35), disc(342, 38, 13))
		s.fill(mix(s.Lights[1], s.Lights[0], .5), "M0 150Q110 92 210 142T400 120V250H0Z")
		s.fill(s.Lights[0], "M0 190Q90 176 170 140Q236 190 400 168V250H0Z")
		s.fill(mix(s.by(s.Lights[3], s.Lights[2]), hex(0), s.share(.28, .12)), "M170 140Q236 190 400 168V250H250Q190 200 170 140Z")
		s.fill(mix(s.by(s.Room, s.Lights[2]), s.Lights[0], .25), "M0 226Q150 176 270 222T400 230V250H0Z")
	},
	"Grand Hotel": func(s *scene) {
		s.sky(s.by(hex(0x3a1f4a), hex(0xfbdde2)), s.by(hex(0x7a3557), hex(0xf6c0cc)))
		front, lid, side := s.by(hex(0xf2a3b8), hex(0xf08aa2)), s.by(hex(0xf9c3d0), hex(0xf7a9bb)), s.by(hex(0xc9748f), hex(0xd96a86))
		ribbon, light := s.by(hex(0x5fa3c4), hex(0x2c6b8f)), s.by(hex(0x8cc4de), hex(0x4f92b8))
		s.fill(s.by(hex(0x2b1331), hex(0xe59cae)), box(0, 214, 400, 36))
		s.fill(front, box(104, 118, 192, 104))
		s.fill(side, box(104, 118, 192, 8))
		s.fill(lid, box(94, 88, 212, 32))
		s.fill(ribbon, box(184, 88, 32, 134))
		s.fill(light, box(184, 88, 32, 32))
		s.fill(ribbon, "M196 86L158 116L170 120L180 130L206 90Z")
		s.fill(ribbon, "M204 86L242 116L230 120L220 130L194 90Z")
		s.fill(light, "M200 82Q150 34 132 58T200 90Z")
		s.fill(light, "M200 82Q250 34 268 58T200 90Z")
		s.fill(ribbon, "M196 82Q162 56 148 64T196 87Z")
		s.fill(ribbon, "M204 82Q238 56 252 64T204 87Z")
		s.fill(ribbon, oval(200, 85, 13, 11))
		s.line(see(hex(0xffffff), .6), 2, box(112, 134, 62, 78)+box(226, 134, 62, 78))
	},
}

// newScene is the drawing of s, for the dark or the light theme.
func newScene(s rime.Scheme, dark bool) *scene {
	sc := &scene{Shades: s.Day, dark: dark}
	if dark {
		sc.Shades = s.Night
	}
	scenes[s.Name](sc)
	return sc
}
