package rime

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// Chart is numbers to compare: bars for a few things, or lines for how
// something changes over time. The pointer over it shows the values there. With
// Animate it grows when it is first shown, and moves to new values when the app
// gives it others, as a filter over it does; it grows again when there are more
// or fewer of them.
type Chart struct {
	Title  string   // what it shows, to a screen reader: "Spending by month"
	Labels []string // under it, one for each value; those there is no room for are left out
	Series []Series
	Format func(v float64) string // writes a value: "$1,200"; the plain number unless set
	Height unit.Dp                // 200 unless set; it is as wide as it can be

	Animate bool

	on   int         // the values under the pointer, from 1; 0 for none
	at   image.Point // the pointer
	move chartMove
}

// Series is one set of the values in a Chart, a line or the bars of one color.
// Up to eight have a color of their own.
type Series struct {
	Name   string      // in the legend, which a chart of two or more has
	Values []float64   // math.NaN() where there is none
	Color  color.NRGBA // the accent for one series and a set color for each of more, unless set
}

// seriesColors go well together in this order, for people who are color-blind
// too: any two in a row can be told apart. The first are for light.
var seriesColors = [2][8]color.NRGBA{
	{rgb(0x257de0), rgb(0xf47230), rgb(0x00b894), rgb(0xf2a600), rgb(0xee7fac), rgb(0x008a17), rgb(0x6a4ce2), rgb(0xec4647)},
	{rgb(0x338ced), rgb(0xe76624), rgb(0x00a888), rgb(0xd28e05), rgb(0xe24d8b), rgb(0x0aac23), rgb(0x9887ef), rgb(0xeb6263)},
}

// BarChart draws c as bars from zero, those of the series side by side.
func (th *Theme) BarChart(gtx layout.Context, c *Chart) layout.Dimensions {
	return th.chart(gtx, c, true, func(gtx layout.Context, p plot) {
		m := len(c.Series)
		gap := gtx.Dp(SpaceXXS)
		w := min(max((p.slot*.7-float32(gap*(m-1)))/float32(m), 1), float32(gtx.Dp(chartBar)))
		all := w*float32(m) + float32(gap*(m-1))
		zero := int(p.y(p.zero))
		for s := range c.Series {
			col := th.seriesColor(c, s)
			for i := range p.n {
				v, ok := c.value(s, i)
				if high := p.at[s*p.n+i]; !ok || v == 0 && high == p.zero {
					continue
				}
				x, y := p.x(i)-all/2+float32(s)*(w+float32(gap)), int(p.y(p.at[s*p.n+i]))
				r := image.Rect(int(x), y, int(x)+int(w), zero)
				if r.Dy() == 0 { // too little to see is not nothing
					r.Min.Y--
				}
				in := clip.Rect(r).Push(gtx.Ops)
				// Round where it ends and square at zero, where the rest is cut off.
				radius := min(gtx.Dp(min(RadiusM, roundBar)), r.Dx()/2)
				if y <= zero {
					r.Max.Y += radius * 2
				} else {
					r.Min.Y -= radius * 2
				}
				paint.FillShape(gtx.Ops, col, shape(gtx, r, radius))
				in.Pop()
			}
		}
	})
}

// LineChart draws c as a line for each series. Where a value is missing, the
// line has a gap.
func (th *Theme) LineChart(gtx layout.Context, c *Chart) layout.Dimensions {
	return th.chart(gtx, c, false, func(gtx layout.Context, p plot) {
		for s := range c.Series {
			col := th.seriesColor(c, s)
			y := func(i int) float32 { return p.y(p.at[s*p.n+i]) }
			dot := func(i int) {
				r := gtx.Dp(dotSize) / 2
				at := image.Pt(int(p.x(i)), int(y(i)))
				paint.FillShape(gtx.Ops, col, clip.Ellipse{Min: at.Sub(image.Pt(r, r)), Max: at.Add(image.Pt(r, r))}.Op(gtx.Ops))
			}
			var line clip.Path
			line.Begin(gtx.Ops)
			long := 0 // points in the line so far
			for i := range p.n {
				if _, ok := c.value(s, i); !ok {
					long = 0
					continue
				}
				if long++; long == 1 {
					line.MoveTo(f32.Pt(p.x(i), y(i)))
				} else {
					line.LineTo(f32.Pt(p.x(i), y(i)))
				}
			}
			paint.FillShape(gtx.Ops, col, clip.Stroke{Path: line.End(), Width: float32(gtx.Dp(chartLine))}.Op())
			for i := range p.n {
				_, ok := c.value(s, i)
				_, before := c.value(s, i-1)
				_, after := c.value(s, i+1)
				if ok && (i == c.on-1 || !before && !after) { // one on its own has no line
					dot(i)
				}
			}
		}
	})
}

// value is the one of series s at i, if there is one.
func (c *Chart) value(s, i int) (float64, bool) {
	vs := c.Series[s].Values
	if i < 0 || i >= len(vs) || math.IsNaN(vs[i]) || math.IsInf(vs[i], 0) {
		return 0, false
	}
	return vs[i], true
}

func (c *Chart) format(v float64) string {
	if c.Format != nil {
		return c.Format(v)
	}
	s := strconv.FormatFloat(v, 'g', 10, 64)
	whole, rest, _ := strings.Cut(s, ".")
	if strings.Contains(s, "e") {
		return s
	}
	for i := len(whole) - 3; i > 0 && whole[i-1] != '-'; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if rest != "" {
		whole += "." + rest
	}
	return whole
}

func (th *Theme) seriesColor(c *Chart, s int) color.NRGBA {
	if col := c.Series[s].Color; col != (color.NRGBA{}) {
		return col
	}
	if len(c.Series) == 1 {
		return th.Brand
	}
	return th.Hue(s).Fill
}

// Hue is a color for things of one kind, such as a category.
type Hue struct {
	Fill   color.NRGBA // a dot, a MeterIn, a bar of a chart
	Bg, Fg color.NRGBA // a Badge
}

// Hue is the nth of the 8 that a chart has for its series. Give each kind its own
// n, such as its place in your list, and it has the same color everywhere. After
// the 8th they start again.
func (th *Theme) Hue(n int) Hue {
	n = (n%8 + 8) % 8
	if th.Dark {
		c := seriesColors[1][n]
		return Hue{c, mix(c, black, 160), mix(c, white, 150)}
	}
	c := seriesColors[0][n]
	return Hue{c, mix(c, white, 215), mix(c, black, 125)}
}

// plot is where the values of a chart go. Each of the n has a slot, and is in
// the middle of it.
type plot struct {
	in       image.Rectangle
	n        int
	slot     float32
	from, to float64   // at the bottom and the top
	zero     float64   // how high zero is, 0 at the bottom and 1 at the top
	at       []float64 // how high each value is, those of a series after those of the one before
}

func (p plot) x(i int) float32 { return float32(p.in.Min.X) + (float32(i)+.5)*p.slot }

func (p plot) high(v float64) float64 { return (v - p.from) / (p.to - p.from) }

func (p plot) y(high float64) float32 { return float32(p.in.Max.Y) - float32(high)*float32(p.in.Dy()) }

// chartMove is a chart on its way to other values. It keeps how high they are,
// not the values, so nothing jumps when the scale changes too.
type chartMove struct {
	n            int
	was, now, to []float64
	zero         [3]float64 // how high zero was, is and will be
	since        time.Time
}

const moveFor = 400 * time.Millisecond

// step moves p a frame on.
func (m *chartMove) step(gtx layout.Context, p *plot) {
	if m.n != p.n || !slices.Equal(m.to, p.at) || m.zero[2] != p.zero {
		if m.n != p.n || len(m.to) != len(p.at) { // more or fewer: it grows anew
			m.now = make([]float64, len(p.at))
			for i := range m.now {
				m.now[i] = min(max(p.zero, 0), 1)
			}
			m.zero[1] = p.zero
		}
		m.n, m.was, m.to, m.since = p.n, slices.Clone(m.now), p.at, gtx.Now
		m.zero[0], m.zero[2] = m.zero[1], p.zero
	}
	left := 1 - float64(gtx.Now.Sub(m.since))/float64(moveFor)
	if left > 0 {
		gtx.Execute(op.InvalidateCmd{})
	}
	left = min(max(left, 0), 1)
	left *= left * left // quick at first, then slow
	for i, to := range m.to {
		m.now[i] = to + (m.was[i]-to)*left
	}
	m.zero[1] = m.zero[2] + (m.zero[0]-m.zero[2])*left
	p.at, p.zero = m.now, m.zero[1]
}

// scale is a range around lo to hi and a step in it, all of them round
// numbers.
func scale(lo, hi float64) (from, to, step float64) {
	if hi <= lo {
		hi = lo + 1
	}
	raw := (hi - lo) / 4
	step = math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 5, 10} {
		if m*step >= raw*.999 {
			step *= m
			break
		}
	}
	return math.Floor(lo/step+1e-9)*step + 0, math.Ceil(hi/step-1e-9)*step + 0, step // + 0: never -0
}

// chart lays out what bars and lines share: the legend, the scale at the left,
// the labels under it, and the card with the values at the pointer.
func (th *Theme) chart(gtx layout.Context, c *Chart, zero bool, draw func(gtx layout.Context, p plot)) layout.Dimensions {
	h := c.Height
	if h == 0 {
		h = chartHigh
	}
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(h))
	p := plot{n: len(c.Labels)}
	lo, hi := math.Inf(1), math.Inf(-1)
	if zero {
		lo, hi = 0, 0
	}
	for s := range c.Series {
		p.n = max(p.n, len(c.Series[s].Values))
		for i := range c.Series[s].Values {
			if v, ok := c.value(s, i); ok {
				lo, hi = min(lo, v), max(hi, v)
			}
		}
	}
	if lo > hi { // no values at all
		lo, hi = 0, 1
	}
	var step float64
	p.from, p.to, step = scale(lo, hi)
	p.zero, p.at = p.high(0), make([]float64, p.n*len(c.Series))
	for i := range p.at {
		p.at[i] = p.zero
		if v, ok := c.value(i/p.n, i%p.n); ok {
			p.at[i] = p.high(v)
		}
	}
	if c.Animate {
		c.move.step(gtx, &p)
	}

	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	if c.Title != "" {
		semantic.LabelOp(c.Title).Add(gtx.Ops)
	}
	// text lays out a line to be drawn later.
	text := func(s string) (image.Point, func(x, y int)) {
		g := gtx
		g.Constraints = layout.Constraints{Max: size}
		m := op.Record(gtx.Ops)
		d := th.Line(Caption, th.Fg3, s).Layout(g)
		call := m.Stop()
		return d.Size, func(x, y int) {
			defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
			call.Add(gtx.Ops)
		}
	}
	high, _ := text("0")
	top := high.Y / 2
	if len(c.Series) > 1 {
		g := gtx
		g.Constraints = layout.Constraints{Max: size}
		top += th.legend(g, c).Size.Y + gtx.Dp(SpaceMNudge)
	}

	// The scale: its numbers end where the plot starts.
	type tick struct {
		v    float64
		wide int
		draw func(x, y int)
	}
	var ticks []tick
	left := 0
	for i := math.Round(p.from / step); i <= math.Round(p.to/step); i++ {
		s, d := text(c.format(i * step))
		ticks = append(ticks, tick{i * step, s.X, d})
		left = max(left, s.X)
	}
	left += gtx.Dp(SpaceMNudge)
	bottom := high.Y / 2
	if len(c.Labels) > 0 {
		bottom = high.Y + gtx.Dp(SpaceS)
	}
	p.in = image.Rect(left, top, max(size.X, left), max(size.Y-bottom, top))
	p.slot = float32(p.in.Dx()) / float32(max(p.n, 1))
	for _, t := range ticks {
		y := int(p.y(p.high(t.v)))
		t.draw(left-gtx.Dp(SpaceMNudge)-t.wide, y-high.Y/2)
		col := th.Stroke2
		if t.v == 0 {
			col = th.Stroke1
		}
		paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(left, y, size.X, y+gtx.Dp(1))).Op())
	}

	// The labels: every second, third or so when they are too wide for all.
	wide := ""
	for _, l := range c.Labels {
		if utf8.RuneCountInString(l) > utf8.RuneCountInString(wide) {
			wide = l
		}
	}
	widest, _ := text(wide)
	every := max(int(math.Ceil(float64(float32(widest.X+gtx.Dp(SpaceM))/max(p.slot, .01)))), 1)
	for i := 0; i < len(c.Labels); i += every {
		s, d := text(c.Labels[i])
		d(min(max(int(p.x(i))-s.X/2, 0), size.X-s.X), size.Y-high.Y)
	}

	c.track(gtx, p, size)
	if i := c.on - 1; i >= 0 {
		if x := int(p.x(i)); zero {
			half := int(p.slot / 2)
			paint.FillShape(gtx.Ops, th.Hover, shape(gtx, image.Rect(x-half, p.in.Min.Y, x+half, p.in.Max.Y), min(gtx.Dp(min(RadiusM, roundMark)), half)))
		} else {
			paint.FillShape(gtx.Ops, th.Stroke1, clip.Rect(image.Rect(x, p.in.Min.Y, x+gtx.Dp(1), p.in.Max.Y)).Op())
		}
	}
	draw(gtx, p)
	if c.on > 0 {
		th.chartCard(gtx, c, p)
	}
	return layout.Dimensions{Size: size}
}

// track finds the values the pointer is over.
func (c *Chart) track(gtx layout.Context, p plot, size image.Point) {
	over := c.on > 0
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: c, Kinds: pointer.Enter | pointer.Move | pointer.Press | pointer.Drag | pointer.Leave | pointer.Cancel})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok {
			c.at, over = e.Position.Round(), e.Kind != pointer.Leave && e.Kind != pointer.Cancel
		}
	}
	c.on = 0
	if over && p.n > 0 && c.at.X >= p.in.Min.X && c.at.X < p.in.Max.X {
		c.on = min(int(float32(c.at.X-p.in.Min.X)/p.slot), p.n-1) + 1
	}
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, c)
}

// legend is the name of each series after a dot in its color.
func (th *Theme) legend(gtx layout.Context, c *Chart) layout.Dimensions {
	var kids []layout.FlexChild
	for s := range c.Series {
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: SpaceL}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.seriesName(gtx, c, s) })
		}))
	}
	return layout.Flex{}.Layout(gtx, kids...)
}

func (th *Theme) seriesName(gtx layout.Context, c *Chart, s int) layout.Dimensions {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			dot := image.Pt(gtx.Dp(dotSize), gtx.Dp(dotSize))
			paint.FillShape(gtx.Ops, th.seriesColor(c, s), clip.Ellipse{Max: dot}.Op(gtx.Ops))
			return layout.Dimensions{Size: dot}
		}),
		layout.Rigid(layout.Spacer{Width: SpaceSNudge}.Layout),
		layout.Rigid(th.Line(Caption, th.Fg2, c.Series[s].Name).Layout))
}

// chartCard floats the values at the pointer beside them.
func (th *Theme) chartCard(gtx layout.Context, c *Chart, p plot) {
	i := c.on - 1
	var kids []layout.FlexChild
	if i < len(c.Labels) {
		kids = append(kids, layout.Rigid(th.Line(Caption, th.Fg3, c.Labels[i]).Layout))
	}
	for s := range c.Series {
		v, ok := c.value(s, i)
		if !ok {
			continue
		}
		num := th.Strong(Body, th.Fg1, c.format(v))
		num.MaxLines = 1
		if len(c.Series) == 1 {
			kids = append(kids, layout.Rigid(num.Layout))
			continue
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.seriesName(gtx, c, s) }),
				layout.Rigid(layout.Spacer{Width: SpaceM}.Layout),
				layout.Rigid(num.Layout))
		}))
	}
	macro := op.Record(gtx.Ops)
	rec := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(tipWide), gtx.Dp(cardHigh))}
	d := th.Float(g, Clear, layout.Inset{Top: SpaceS, Bottom: SpaceS, Left: SpaceM, Right: SpaceM}, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Gap: gtx.Dp(SpaceXXS)}.Layout(gtx, kids...)
	})
	card := rec.Stop()
	org, away := th.l.ptr.Sub(c.at), int(p.slot/2)+gtx.Dp(SpaceS)
	x, y := int(p.x(i))+away, p.in.Min.Y
	if win := th.l.win.X; win > 0 && org.X+x+d.Size.X > win-gtx.Dp(edge) { // at the other side
		x = int(p.x(i)) - away - d.Size.X
	}
	x, y = th.place(gtx, org, x, y, y, d.Size)
	off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	card.Add(gtx.Ops)
	off.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}
