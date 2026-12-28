package fluent

import (
	_ "embed"
	"image"
	"image/color"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

//go:embed icons.txt
var iconData string

// seg is one drawing step of an icon in its 20x20 box: a move, line, cubic
// curve (three points) or close, in absolute coordinates.
type seg struct {
	op  byte // M, L, C or Z
	pts [3]f32.Point
}

// VectorPath is an SVG path, ready to draw.
type VectorPath []seg

var icons = map[string]VectorPath{}

func init() { AddIcons(iconData) }

// AddIcons adds an app's own icons, as lines like those of icons.txt: a
// name, then its path data in a 20x20 box.
func AddIcons(data string) {
	for _, l := range strings.Split(data, "\n") {
		if name, d, ok := strings.Cut(l, " "); ok && name != "#" {
			icons[name] = ParsePath(d)
		}
	}
}

// IconNames are the names of all icons, sorted.
func IconNames() []string { return slices.Sorted(maps.Keys(icons)) }

// Icon draws the named Fluent System Icon, size dp square, in c.
func Icon(gtx layout.Context, name string, size unit.Dp, c color.NRGBA) layout.Dimensions {
	px := gtx.Dp(size)
	paint.FillShape(gtx.Ops, c, clip.Outline{Path: icons[name].Spec(gtx, float32(px)/20)}.Op())
	return layout.Dimensions{Size: image.Pt(px, px)}
}

// Spec is the path drawn k times its size.
func (v VectorPath) Spec(gtx layout.Context, k float32) clip.PathSpec {
	var p clip.Path
	p.Begin(gtx.Ops)
	at := func(pt f32.Point) f32.Point { return pt.Mul(k) }
	for _, s := range v {
		switch s.op {
		case 'M':
			p.MoveTo(at(s.pts[0]))
		case 'L':
			p.LineTo(at(s.pts[0]))
		case 'C':
			p.CubeTo(at(s.pts[0]), at(s.pts[1]), at(s.pts[2]))
		case 'Z':
			p.Close()
		}
	}
	return p.End()
}

// ParsePath reads SVG path data into absolute moves, lines and cubics:
// quadratics and arcs become cubics.
func ParsePath(d string) VectorPath {
	p := pathParse{d: d}
	return p.run()
}

// pathParse reads one SVG path.
type pathParse struct {
	d                string
	i                int
	out              []seg
	cur, start, ctrl f32.Point // ctrl: the last control point, for S and T
	cmd              byte
}

func (p *pathParse) run() []seg {
	for {
		p.skip()
		if p.i >= len(p.d) {
			return p.out
		}
		if c := p.d[p.i]; c >= 'A' && c <= 'z' && c != 'e' {
			p.cmd = c
			p.i++
		}
		p.step()
		if p.cmd|0x20 != 'c' && p.cmd|0x20 != 's' && p.cmd|0x20 != 'q' && p.cmd|0x20 != 't' {
			p.ctrl = p.cur
		}
	}
}

func (p *pathParse) skip() {
	for p.i < len(p.d) && (p.d[p.i] == ' ' || p.d[p.i] == ',') {
		p.i++
	}
}

func (p *pathParse) num() float32 {
	p.skip()
	j := p.i
	if j < len(p.d) && (p.d[j] == '-' || p.d[j] == '+') {
		j++
	}
	dot := false
	for j < len(p.d) && (p.d[j] >= '0' && p.d[j] <= '9' || p.d[j] == '.' && !dot || p.d[j] == 'e') {
		if p.d[j] == '.' {
			dot = true
		}
		if p.d[j] == 'e' && j+1 < len(p.d) && p.d[j+1] == '-' {
			j++
		}
		j++
	}
	f, _ := strconv.ParseFloat(p.d[p.i:j], 32)
	p.i = j
	return float32(f)
}

func (p *pathParse) flag() bool { // arc flags may be written without separators
	p.skip()
	p.i++
	return p.d[p.i-1] == '1'
}

func (p *pathParse) pt(rel bool) f32.Point {
	x := p.num()
	pt := f32.Pt(x, p.num())
	if rel {
		pt = pt.Add(p.cur)
	}
	return pt
}

func (p *pathParse) cube(c1, c2, to f32.Point) {
	p.out = append(p.out, seg{'C', [3]f32.Point{c1, c2, to}})
	p.ctrl, p.cur = c2, to
}

func (p *pathParse) step() {
	rel := p.cmd >= 'a'
	switch p.cmd | 0x20 { // lower case
	case 'm':
		p.cur = p.pt(rel)
		p.start = p.cur
		p.out = append(p.out, seg{op: 'M', pts: [3]f32.Point{p.cur}})
		p.cmd = 'L' | p.cmd&0x20 // more pairs are lines
	case 'l':
		p.cur = p.pt(rel)
		p.out = append(p.out, seg{op: 'L', pts: [3]f32.Point{p.cur}})
	case 'h':
		p.horiz(rel)
	case 'v':
		p.vert(rel)
	case 'c':
		c1 := p.pt(rel)
		c2 := p.pt(rel)
		p.cube(c1, c2, p.pt(rel))
	case 's':
		c1 := p.cur.Mul(2).Sub(p.ctrl)
		c2 := p.pt(rel)
		p.cube(c1, c2, p.pt(rel))
	case 'q', 't':
		p.quad(rel)
	case 'a':
		p.arcTo(rel)
	case 'z':
		p.out = append(p.out, seg{op: 'Z'})
		p.cur = p.start
	}
}

func (p *pathParse) horiz(rel bool) {
	x := p.num()
	if rel {
		x += p.cur.X
	}
	p.cur.X = x
	p.out = append(p.out, seg{op: 'L', pts: [3]f32.Point{p.cur}})
}

func (p *pathParse) vert(rel bool) {
	y := p.num()
	if rel {
		y += p.cur.Y
	}
	p.cur.Y = y
	p.out = append(p.out, seg{op: 'L', pts: [3]f32.Point{p.cur}})
}

func (p *pathParse) quad(rel bool) {
	q := p.cur.Mul(2).Sub(p.ctrl) // ctrl is cur after anything but a curve
	if p.cmd|0x20 == 'q' {
		q = p.pt(rel)
	}
	from, to := p.cur, p.pt(rel)
	p.cube(from.Add(q.Sub(from).Mul(2.0/3)), to.Add(q.Sub(to).Mul(2.0/3)), to)
	p.ctrl = q
}

func (p *pathParse) arcTo(rel bool) {
	rx, ry, rot := p.num(), p.num(), p.num()
	large, sweep := p.flag(), p.flag()
	to := p.pt(rel)
	arc(p.cur, to, rx, ry, rot, large, sweep, p.cube)
	p.cur = to
}

// arc adds an SVG elliptical arc as cubics, one per quarter turn at most
// (the SVG spec's endpoint to center conversion, appendix B.2.4).
func arc(from, to f32.Point, rx, ry, rotDeg float32, large, sweep bool, cube func(c1, c2, to f32.Point)) {
	if rx == 0 || ry == 0 {
		cube(from, to, to)
		return
	}
	x1, y1, x2, y2 := float64(from.X), float64(from.Y), float64(to.X), float64(to.Y)
	a, b := math.Abs(float64(rx)), math.Abs(float64(ry))
	phi := float64(rotDeg) * math.Pi / 180
	sin, cos := math.Sincos(phi)
	dx, dy := (x1-x2)/2, (y1-y2)/2
	xp, yp := cos*dx+sin*dy, -sin*dx+cos*dy
	if l := xp*xp/(a*a) + yp*yp/(b*b); l > 1 {
		a, b = a*math.Sqrt(l), b*math.Sqrt(l)
	}
	num := a*a*b*b - a*a*yp*yp - b*b*xp*xp
	k := math.Sqrt(math.Max(0, num) / (a*a*yp*yp + b*b*xp*xp))
	if large == sweep {
		k = -k
	}
	cxp, cyp := k*a*yp/b, -k*b*xp/a
	cx, cy := cos*cxp-sin*cyp+(x1+x2)/2, sin*cxp+cos*cyp+(y1+y2)/2
	angle := func(ux, uy, vx, vy float64) float64 { return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy) }
	t1 := angle(1, 0, (xp-cxp)/a, (yp-cyp)/b)
	dt := angle((xp-cxp)/a, (yp-cyp)/b, (-xp-cxp)/a, (-yp-cyp)/b)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	n := int(math.Ceil(math.Abs(dt) / (math.Pi / 2)))
	step := dt / float64(n)
	h := 4.0 / 3 * math.Tan(step/4)
	on := func(t float64) (float64, float64, float64, float64) { // point and derivative
		st, ct := math.Sincos(t)
		px, py := a*ct, b*st
		qx, qy := -a*st, b*ct
		return cx + cos*px - sin*py, cy + sin*px + cos*py, cos*qx - sin*qy, sin*qx + cos*qy
	}
	for j := 0; j < n; j++ {
		ta, tb := t1+float64(j)*step, t1+float64(j+1)*step
		ax, ay, adx, ady := on(ta)
		bx, by, bdx, bdy := on(tb)
		cube(f32.Pt(float32(ax+h*adx), float32(ay+h*ady)), f32.Pt(float32(bx-h*bdx), float32(by-h*bdy)), f32.Pt(float32(bx), float32(by)))
	}
}
