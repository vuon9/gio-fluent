package rime

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// The app's surfaces are glass. Behind everything is the room: the desktop
// blurred, or soft light in a few colors. The side sheets are clear panes
// that let the room through, and what floats over other content (menus,
// the chat box, a header) is frosted: that content shows through it blurred.

// Room is the light behind the glass.
type Room string

// The rooms.
const (
	RoomDesktop Room = ""       // the desktop, blurred (macOS; elsewhere Aurora)
	RoomAurora  Room = "aurora" // green and blue
	RoomDusk    Room = "dusk"   // violet and rose
	RoomSky     Room = "sky"    // clear blue, violet and teal, as bright by night
	RoomPlain   Room = "plain"  // the page color

	roomScheme Room = "scheme" // the one of the Scheme that is set
)

// light is one soft light of a room: where it is and how far it reaches, as
// shares of the window, and its color in the light and the dark theme.
type light struct {
	x, y, r    float64
	day, night uint32
}

var rooms = map[Room]struct {
	day, night uint32
	lights     []light
}{
	RoomAurora: {0xe6efec, 0x0b1114, []light{
		{0.05, 0.05, .55, 0x9fe3c0, 0x12503f},
		{0.95, 0.10, .50, 0xa9d4f7, 0x173f66},
		{0.75, 0.95, .55, 0xb9e8df, 0x11434f},
		{0.20, 0.98, .45, 0xd4ecb4, 0x1c3c2c},
	}},
	RoomSky: {0xb9c6ee, 0x46558c, []light{
		{0.10, 0.06, .55, 0x9dbcf7, 0x6f8fd0},
		{0.94, 0.18, .50, 0xcdb4f5, 0x9a7ad0},
		{0.70, 1.00, .55, 0x9fe0d6, 0x4fa7a0},
	}},
	RoomDusk: {0xf0ebf3, 0x120f18, []light{
		{0.04, 0.08, .55, 0xc5b6fb, 0x3d2f78},
		{0.92, 0.04, .50, 0xfbc4c8, 0x5e2a4a},
		{0.85, 0.95, .55, 0xaed0fb, 0x1e3d70},
		{0.15, 0.98, .45, 0xfbdcb6, 0x4a3230},
	}},
}

// glow is where a light of a room is and how far it reaches.
type glow struct{ x, y, r float64 }

// schemeLights are where those of a Scheme are.
var schemeLights = [4]glow{{0.05, 0.05, .55}, {0.95, 0.10, .50}, {0.75, 0.95, .55}, {0.20, 0.98, .45}}

// roomImage is the picture of one of rooms.
func roomImage(r Room, dark bool) paint.ImageOp {
	room := rooms[r]
	pick := func(day, night uint32) color.NRGBA {
		if dark {
			return rgb(night)
		}
		return rgb(day)
	}
	var lights []color.NRGBA
	var at []glow
	for _, l := range room.lights {
		lights, at = append(lights, pick(l.day, l.night)), append(at, glow{l.x, l.y, l.r})
	}
	return paintRoom(pick(room.day, room.night), lights, at)
}

// paintRoom paints a room and its lights small; the GPU enlarges it smoothly.
func paintRoom(room color.NRGBA, lights []color.NRGBA, at []glow) paint.ImageOp {
	const w, h = 240, 150
	noise := rand.New(rand.NewPCG(1, 2)) // between two shades, so no steps show
	parts := func(c color.NRGBA) [3]float64 { return [3]float64{float64(c.R), float64(c.G), float64(c.B)} }
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := parts(room)
			for i, l := range at {
				dx, dy := (float64(x)+.5)/w-l.x, ((float64(y)+.5)/h-l.y)*.7
				a, to := math.Exp(-(dx*dx+dy*dy)/(l.r*l.r)*2.4), parts(lights[i])
				for i := range c {
					c[i] += (to[i] - c[i]) * a
				}
			}
			img.SetRGBA(x, y, color.RGBA{uint8(c[0] + noise.Float64()), uint8(c[1] + noise.Float64()), uint8(c[2] + noise.Float64()), 255})
		}
	}
	return paint.NewImageOp(img)
}

// SetRoom sets what is behind the glass. RoomDesktop needs a window that is
// see-through and blurs what is behind it.
func (th *Theme) SetRoom(r Room) {
	th.Room = r
	if r == RoomDesktop {
		r = RoomAurora // in windows that are not see-through
	}
	if r != RoomPlain {
		th.room = roomImage(r, th.Dark)
	}
}

// How solid the panes are, in percent: at MaxOpacity nothing shows through.
const (
	MinOpacity     = 20
	DefaultOpacity = 60
	MaxOpacity     = 100
)

// SetOpacity sets how solid the panes are, and the haze between them.
func (th *Theme) SetOpacity(percent int) {
	for i, c := range []*color.NRGBA{&th.Haze, &th.Pane, &th.Frosted, &th.Page} {
		a := int(th.tints[i])
		if percent <= DefaultOpacity {
			a = a * percent / DefaultOpacity
		} else {
			a += (255 - a) * (percent - DefaultOpacity) / (MaxOpacity - DefaultOpacity)
		}
		c.A = uint8(a)
	}
}

// Backdrop paints the room over the window; see says the window is
// see-through while the room is the desktop.
func (th *Theme) Backdrop(gtx layout.Context, see bool) {
	switch {
	case th.Room == RoomPlain:
		paint.Fill(gtx.Ops, th.Nav)
	case th.Room == RoomDesktop && see: // the window's own blur, toned down
		paint.Fill(gtx.Ops, th.Haze)
	default:
		stretch(gtx, th.room, image.Rectangle{Max: gtx.Constraints.Max})
	}
}

// stretch draws img over r.
func stretch(gtx layout.Context, img paint.ImageOp, r image.Rectangle) {
	if r.Empty() {
		return
	}
	s := layout.FPt(r.Size())
	n := layout.FPt(img.Size())
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	defer op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(s.X/n.X, s.Y/n.Y))).Push(gtx.Ops).Pop()
	img.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// Sheet is a clear pane of size: a tint the room shows through, with round
// corners unless it is square. Edges is its edge, Under its shadow.
func (th *Theme) Sheet(gtx layout.Context, size image.Point, tint color.NRGBA) {
	if th.square() {
		paint.FillShape(gtx.Ops, tint, clip.Rect{Max: size}.Op())
		return
	}
	r := image.Rectangle{Max: size}
	th.inParts(gtx, r, gtx.Dp(RadiusX), 0, shape(gtx, r, gtx.Dp(RadiusX)), func() { paint.Fill(gtx.Ops, tint) })
}

// Frost is a pane of size that blurs what is already drawn under it, with a
// tint, an edge and a soft shadow.
func (th *Theme) Frost(gtx layout.Context, size image.Point, r unit.Dp) {
	th.frost(gtx, size, r, Clear)
}

// frost is Frost with one more tint, under its edge.
func (th *Theme) frost(gtx layout.Context, size image.Point, r unit.Dp, tint color.NRGBA) {
	th.Shadow(gtx, size, r, cardShadow)
	area := Shape(gtx, size, r).Push(gtx.Ops)
	Blur(gtx, frostBlur)
	th.Tint(gtx)
	paint.Fill(gtx.Ops, tint)
	area.Pop()
	if th.Thin {
		Border(gtx, size, r, th.Stroke1)
		return
	}
	th.Rim(gtx, size, r)
}

// Blur blurs what is already drawn in the clip area.
func Blur(gtx layout.Context, by unit.Dp) {
	paint.BackdropOp{Sigma: float32(gtx.Dp(by))}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// Tint fills the clip area with a frosted pane's color.
func (th *Theme) Tint(gtx layout.Context) { paint.Fill(gtx.Ops, th.Frosted) }

// Rim is the edge of a pane of glass: a hairline that catches the light at
// its top.
func (th *Theme) Rim(gtx layout.Context, size image.Point, r unit.Dp) {
	rect := image.Rectangle{Max: size}
	low := th.Edge
	low.A /= 3
	th.inParts(gtx, rect, gtx.Dp(r), max(gtx.Dp(1), 1), ring(gtx, size, r, 1), func() {
		paint.LinearGradientOp{Color1: th.Edge, Color2: low, Stop2: f32.Pt(0, float32(size.Y))}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
	})
}

// Edges draws the edge of a Sheet of size, over what was drawn on it. With no
// gap that is a line to the next pane, at the right and under it.
func (th *Theme) Edges(gtx layout.Context, size image.Point) {
	switch line := gtx.Dp(1); {
	case th.Thin:
	case paneGap == 0:
		paint.FillShape(gtx.Ops, th.Stroke1, clip.Rect{Min: image.Pt(size.X-line, 0), Max: size}.Op())
		paint.FillShape(gtx.Ops, th.Stroke1, clip.Rect{Min: image.Pt(0, size.Y-line), Max: image.Pt(size.X-line, size.Y)}.Op())
	default:
		th.Rim(gtx, size, RadiusX)
	}
}

// square says whether panes have no round corners and no shadow.
func (th *Theme) square() bool { return th.Thin || paneGap == 0 }

// inParts draws in shape, a rounded rectangle r with corners of radius, or
// with w its edge that wide. Only the corners are drawn through the shape:
// the GPU takes a large one through a mask as large. In what is drawn smaller the
// parts do not meet on whole pixels, and a line would show between them.
func (th *Theme) inParts(gtx layout.Context, r image.Rectangle, radius, w int, shape clip.Op, draw func()) {
	if th.l.scaled {
		defer shape.Push(gtx.Ops).Pop()
		draw()
		return
	}
	c := min(int(float32(radius)*eased[0].X)+1, r.Dx()/2, r.Dy()/2)
	in := func(x0, y0, x1, y1 int) {
		defer clip.Rect(image.Rect(x0, y0, x1, y1)).Push(gtx.Ops).Pop()
		draw()
	}
	corner := func(x, y int) {
		defer clip.Rect(image.Rect(x, y, x+c, y+c)).Push(gtx.Ops).Pop()
		defer shape.Push(gtx.Ops).Pop()
		draw()
	}
	for _, x := range []int{r.Min.X, r.Max.X - c} {
		corner(x, r.Min.Y)
		corner(x, r.Max.Y-c)
	}
	if w == 0 {
		w = c
		in(r.Min.X+c, r.Min.Y+c, r.Max.X-c, r.Max.Y-c)
	}
	in(r.Min.X+c, r.Min.Y, r.Max.X-c, r.Min.Y+w)
	in(r.Min.X+c, r.Max.Y-w, r.Max.X-c, r.Max.Y)
	in(r.Min.X, r.Min.Y+c, r.Min.X+w, r.Max.Y-c)
	in(r.Max.X-w, r.Min.Y+c, r.Max.X, r.Max.Y-c)
}

// shadow is a soft shadow's parts, painted small: its four corners in one
// image, and its four sides, each stretched along its side.
type shadow struct {
	corners paint.ImageOp
	sides   [4]paint.ImageOp // top, bottom, left, right
	unit    int              // pixels a texel covers
	half    int              // texels from the image's edge to its middle
	out     int              // texels from the image's edge to the shape's
}

type shadowKey struct {
	sigma, r int
	a        uint8 // how dark
}

func newShadow(k shadowKey) *shadow {
	s := &shadow{unit: max(1, k.sigma/5)}
	sigma, r := float64(k.sigma)/float64(s.unit), float64(k.r)/float64(s.unit)
	s.out = int(math.Ceil(3 * sigma))
	s.half = 2*s.out + int(r) + 1
	n := 2*s.half + 1
	soft := make([]float64, n*n)
	for i := range soft { // how much of the texel the rounded shape covers
		at := func(v int) float64 { return max(math.Abs(float64(v-s.half))-(float64(s.half-s.out)-r), 0) }
		soft[i] = min(max(r+.5-math.Hypot(at(i%n), at(i/n)), 0), 1)
	}
	kernel := make([]float64, 2*s.out+1)
	var sum float64
	for i := range kernel {
		d := float64(i - s.out)
		kernel[i] = math.Exp(-d * d / 2 / sigma / sigma)
		sum += kernel[i]
	}
	for i := range kernel {
		kernel[i] /= sum
	}
	soft = softRows(softRows(soft, n, kernel), n, kernel)
	img := func(r image.Rectangle) paint.ImageOp {
		m := image.NewRGBA(image.Rectangle{Max: r.Size()})
		for y := range r.Dy() {
			for x := range r.Dx() {
				m.SetRGBA(x, y, color.RGBA{A: uint8(soft[(r.Min.Y+y)*n+r.Min.X+x]*float64(k.a) + .5)})
			}
		}
		return paint.NewImageOp(m)
	}
	h := s.half
	s.corners = img(image.Rect(0, 0, n, n))
	s.sides = [4]paint.ImageOp{img(image.Rect(h, 0, h+1, h)), img(image.Rect(h, h+1, h+1, n)), img(image.Rect(0, h, h, h+1)), img(image.Rect(h+1, h, n, h+1))}
	return s
}

// softRows blurs each row of the n by n picture in, and turns rows into
// columns, so that twice blurs it both ways.
func softRows(in []float64, n int, kernel []float64) []float64 {
	out, reach := make([]float64, n*n), len(kernel)/2
	for i := range out {
		x, y := i/n, i%n
		for j := max(x-reach, 0); j <= min(x+reach, n-1); j++ {
			out[i] += in[y*n+j] * kernel[j-x+reach]
		}
	}
	return out
}

// Shadow is the shadow around a rounded shape of size that floats over the
// window: a wide soft one, reaching about three times blur, and a tight one
// at its edge.
func (th *Theme) Shadow(gtx layout.Context, size image.Point, r, blur unit.Dp) {
	wide, tight := uint8(0x40), uint8(0x26)
	if th.Dark {
		wide, tight = 0x98, 0x60
	}
	th.shadow(gtx, size, shadowKey{gtx.Dp(blur), gtx.Dp(r), wide})
	th.shadow(gtx, size, shadowKey{gtx.Dp(blur / 3), gtx.Dp(r), tight})
}

// shadow draws one shadow around a shape of size, not under it: it may be
// glass.
func (th *Theme) shadow(gtx layout.Context, size image.Point, k shadowKey) {
	s := th.shadows[k]
	if s == nil {
		if th.shadows == nil {
			th.shadows = map[shadowKey]*shadow{}
		}
		s = newShadow(k)
		th.shadows[k] = s
	}
	out, down := s.out*s.unit, k.sigma*2/5
	outer := image.Rectangle{Min: image.Pt(-out, -out), Max: size.Add(image.Pt(out, out))}.Add(image.Pt(0, down))
	var p clip.Path
	p.Begin(gtx.Ops)
	contour(&p, outer, 0, false)
	contour(&p, image.Rectangle{Max: size}, k.r, true)
	around := clip.Outline{Path: p.End()}.Op()
	c := image.Pt(min(s.half*s.unit, outer.Dx()/2), min(s.half*s.unit, outer.Dy()/2))
	full := (2*s.half + 1) * s.unit
	in := image.Rectangle{Min: outer.Min.Add(c), Max: outer.Max.Sub(c)}
	corner := func(clipTo image.Rectangle, at image.Point) {
		defer clip.Rect(clipTo).Push(gtx.Ops).Pop()
		defer around.Push(gtx.Ops).Pop()
		stretch(gtx, s.corners, image.Rectangle{Min: at, Max: at.Add(image.Pt(full, full))})
	}
	lo, hi := outer.Min, outer.Max.Sub(image.Pt(full, full))
	corner(image.Rectangle{Min: outer.Min, Max: in.Min}, lo)
	corner(image.Rect(in.Max.X, outer.Min.Y, outer.Max.X, in.Min.Y), image.Pt(hi.X, lo.Y))
	corner(image.Rect(outer.Min.X, in.Max.Y, in.Min.X, outer.Max.Y), image.Pt(lo.X, hi.Y))
	corner(image.Rectangle{Min: in.Max, Max: outer.Max}, hi)
	h := s.half * s.unit
	side := func(i int, clipTo, r image.Rectangle) {
		if clipTo.Empty() {
			return
		}
		defer clip.Rect(clipTo).Push(gtx.Ops).Pop()
		stretch(gtx, s.sides[i], r)
	}
	side(0, image.Rect(in.Min.X, outer.Min.Y, in.Max.X, 0), image.Rect(in.Min.X, outer.Min.Y, in.Max.X, outer.Min.Y+h))
	side(1, image.Rect(in.Min.X, size.Y, in.Max.X, outer.Max.Y), image.Rect(in.Min.X, outer.Max.Y-h, in.Max.X, outer.Max.Y))
	side(2, image.Rect(outer.Min.X, in.Min.Y, 0, in.Max.Y), image.Rect(outer.Min.X, in.Min.Y, outer.Min.X+h, in.Max.Y))
	side(3, image.Rect(size.X, in.Min.Y, outer.Max.X, in.Max.Y), image.Rect(outer.Max.X-h, in.Min.Y, outer.Max.X, in.Max.Y))
}

// Gap is the room between two panes: with thin borders, a line's.
func (th *Theme) Gap() unit.Dp {
	if th.Thin {
		return 1
	}
	return paneGap
}

// Corner is the radius of a pane's corners.
func (th *Theme) Corner() unit.Dp {
	if th.square() {
		return 0
	}
	return RadiusX
}

// Under is the shadow of a Sheet as large as it can be. It is drawn before
// the panes next to it too, to not fall on them.
func (th *Theme) Under(gtx layout.Context) layout.Dimensions {
	if !th.square() {
		th.Shadow(gtx, gtx.Constraints.Max, RadiusX, paneShadow)
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

// SheetPane is a Sheet as large as it can be.
func (th *Theme) SheetPane(gtx layout.Context) layout.Dimensions {
	th.Sheet(gtx, gtx.Constraints.Max, th.Pane)
	th.Edges(gtx, gtx.Constraints.Max)
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

// PagePane is a Sheet that something is read on, less clear. What is drawn
// on it reaches its edge, so its Edges come after that.
func (th *Theme) PagePane(gtx layout.Context) layout.Dimensions {
	th.Sheet(gtx, gtx.Constraints.Max, th.Page)
	return layout.Dimensions{Size: gtx.Constraints.Max}
}
