package rime

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// ColorPicker picks a color: by eye in a field of its shades, by numbers, or
// from a few that are there to click. Value is the color, to set and to read.
type ColorPicker struct {
	Value    color.NRGBA
	Title    string        // what the color is of: "Accent". The button's tip, and its name for screen readers
	Mode     ColorMode     // the numbers it shows; a person changes it
	Opacity  bool          // Value can be see-through
	Swatches []color.NRGBA // the app's colors, to pick with a click
	Basic    bool          // only the Swatches
	Saves    bool          // a person can save colors of their own
	Saved    []color.NRGBA // those, for the app to keep
	Right    bool          // it opens lined up with the button's right edge, for buttons at the right

	hsb             hsb         // Value, with the hue a gray does not have
	was             color.NRGBA // the Value hsb is of
	area            colorArea
	hue, alpha      widget.Float
	shades, hues    picture
	fade            picture
	modes           [4]widget.Clickable
	entries         [4]Field // the last is the opacity
	typing, focused int      // the entry typed in, and the one with the keys, plus one; 0 for none
	swatches, saved []widget.Clickable
	save            widget.Clickable
	pop             popover // what the button opens
}

// ColorMode is how a ColorPicker writes a color.
type ColorMode int

const (
	ColorHex ColorMode = iota // #3A63D8
	ColorRGB                  // red, green and blue, 0 to 255
	ColorHSL                  // hue, saturation and lightness, as in CSS
	ColorHSB                  // hue, saturation and brightness, as in design apps
)

var colorModes = []string{"Hex", "RGB", "HSL", "HSB"}

// opacityEntry is the place of the opacity in ColorPicker.entries.
const opacityEntry = 3

// colorNames are the entries of each mode.
var colorNames = [][]string{{"Hex"}, {"Red", "Green", "Blue"}, {"Hue", "Saturation", "Lightness"}, {"Hue", "Saturation", "Brightness"}}

const swatchRow = 9

// ColorButton is a button that shows p's color and opens p over the window.
// A click beside it or Esc closes it, and so does a pick from a Basic one.
func (th *Theme) ColorButton(gtx layout.Context, p *ColorPicker) layout.Dimensions {
	if th.l.fixed {
		return th.asFixed(gtx, &p.pop.menu.button, RadiusC, func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, p) })
	}
	defer th.dim(gtx)()
	m := &p.pop.menu
	m.Right, m.Field = p.Right, true
	p.pop.update(gtx, th)
	if p.update(gtx) && p.Basic {
		p.pop.close(gtx, th)
	}
	d := th.press(gtx, &m.button, semantic.Button, p.Title, RadiusC, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		bg, fg := th.menuPaint(m, nil)
		edge := transparent
		if th.l.still {
			bg, edge = transparent, th.Stroke1
		}
		return Panel(gtx, bg, edge, RadiusC, layout.Inset{}, tall(ControlHeight, layout.Inset{Left: SpaceMNudge, Right: SpaceMNudge}, func(gtx layout.Context) layout.Dimensions {
			text := func(w unit.Sp, c color.NRGBA, s string) layout.FlexChild { // as wide for any color
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Sp(w)
					return th.Line(Body, c, s).Layout(gtx)
				})
			}
			kids := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.swatch(gtx, p.Value, markSize) }),
				layout.Rigid(layout.Spacer{Width: SpaceS}.Layout),
				text(hexWide, fg, Hex(alpha(p.Value, 255))),
			}
			if p.Opacity {
				kids = append(kids, text(percentWide, th.Fg3, strconv.Itoa(percent(p.Value.A))+"%"))
			}
			if !th.l.still {
				kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return upDown(gtx, th.Fg2) }))
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
		}))
	})
	th.popover(gtx, &p.pop, d, p.lastStop(), func(gtx layout.Context) layout.Dimensions { return th.colorPanel(gtx, p) })
	if !m.Open && !th.l.fill {
		th.TipFor(gtx, &m.button, d, p.Title, p.Right)
	}
	return d
}

// lastStop is where Tab ends in p.
func (p *ColorPicker) lastStop() event.Tag {
	switch {
	case p.Saves && !p.Basic:
		return &p.save
	case len(p.Swatches) > 0:
		return &p.swatches[len(p.Swatches)-1]
	}
	shown := p.shown()
	return &p.entries[shown[len(shown)-1]].Editor
}

// ColorPicker lays out p in its place, for a window with room for it.
// ColorButton opens it from a button instead.
func (th *Theme) ColorPicker(gtx layout.Context, p *ColorPicker) layout.Dimensions {
	p.update(gtx)
	gtx.Constraints.Min = image.Point{}
	return th.colorPanel(gtx, p)
}

func (th *Theme) colorPanel(gtx layout.Context, p *ColorPicker) layout.Dimensions {
	gtx.Constraints.Max = image.Pt(gtx.Dp(colorWidth), 1e6) // it has one size, and is cut where there is less room
	var kids []layout.FlexChild
	add := func(gap unit.Dp, w layout.Widget) {
		if len(kids) > 0 {
			kids = append(kids, layout.Rigid(layout.Spacer{Height: gap}.Layout))
		}
		kids = append(kids, layout.Rigid(w))
	}
	if !p.Basic {
		add(0, func(gtx layout.Context) layout.Dimensions { return th.colorArea(gtx, p) })
		add(SpaceM, func(gtx layout.Context) layout.Dimensions { return th.colorStrips(gtx, p) })
		add(SpaceM, func(gtx layout.Context) layout.Dimensions {
			bs := make([]*widget.Clickable, len(p.modes))
			for i := range bs {
				bs[i] = &p.modes[i]
			}
			return th.SegmentedFill(gtx, bs, colorModes, nil, int(p.Mode))
		})
		add(SpaceMNudge, func(gtx layout.Context) layout.Dimensions { return th.colorEntries(gtx, p) })
	}
	if len(p.Swatches) > 0 {
		add(SpaceM, func(gtx layout.Context) layout.Dimensions {
			return th.swatchGrid(gtx, p, p.Swatches, p.swatches, false)
		})
	}
	if p.Saves && !p.Basic {
		add(SpaceM, th.Line(Caption, th.Fg3, "Saved").Layout)
		add(SpaceSNudge, func(gtx layout.Context) layout.Dimensions { return th.swatchGrid(gtx, p, p.Saved, p.saved, true) })
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

// update takes the clicks, drags, keys and typing in p, and says whether a
// swatch was picked.
func (p *ColorPicker) update(gtx layout.Context) (picked bool) {
	if !p.Opacity {
		p.Value.A = 255
	}
	if p.Value != p.was {
		p.set(p.Value)
	}
	p.swatches, p.saved = atLeastClicks(p.swatches, len(p.Swatches)), atLeastClicks(p.saved, len(p.Saved))
	p.updateArea(gtx)
	p.updateStrips(gtx)
	for i := range p.modes {
		if p.modes[i].Clicked(gtx) {
			p.Mode, p.typing = ColorMode(i), 0
		}
	}
	p.updateEntries(gtx)
	pick := func(cs []color.NRGBA, bs []widget.Clickable) {
		for i, c := range cs {
			if bs[i].Clicked(gtx) {
				p.set(c)
				p.typing, picked = 0, true
			}
		}
	}
	pick(p.Swatches, p.swatches)
	pick(p.Saved, p.saved)
	if p.save.Clicked(gtx) {
		if i := slices.Index(p.Saved, p.Value); i >= 0 {
			p.Saved = slices.Delete(p.Saved, i, i+1)
		} else {
			p.Saved = append(p.Saved, p.Value)
		}
		p.saved = atLeastClicks(p.saved, len(p.Saved))
	}
	p.write()
	return picked
}

func atLeastClicks(bs []widget.Clickable, n int) []widget.Clickable {
	for len(bs) < n {
		bs = append(bs, widget.Clickable{})
	}
	return bs
}

// set makes c the color.
func (p *ColorPicker) set(c color.NRGBA) {
	p.hsb = p.hsb.to(c)
	p.Value, p.was = c, c
}

// setHSB makes c the color, as see-through as it was.
func (p *ColorPicker) setHSB(c hsb) {
	p.hsb = c
	p.Value = alpha(c.rgb(), p.Value.A)
	p.was = p.Value
}

func percent(a uint8) int { return int(math.Round(float64(a) / 2.55)) }

func clamp1(v float64) float64 { return min(max(v, 0), 1) }

// colorArea is the field of a hue's shades: gray to full from left to right,
// black to bright from bottom to top.
type colorArea struct {
	drag gesture.Drag
	size image.Point // of what the knob's middle goes over
}

func (p *ColorPicker) updateArea(gtx layout.Context) {
	c := p.hsb
	for {
		e, ok := p.area.drag.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		if p.area.drag.Pressed() {
			c.s = clamp1(float64(e.Position.X) / float64(p.area.size.X))
			c.b = 1 - clamp1(float64(e.Position.Y)/float64(p.area.size.Y))
		}
	}
	x, y := arrows(gtx, &p.area, true)
	c.s, c.b = clamp1(c.s+float64(x)/100), clamp1(c.b+float64(y)/100)
	p.moved(c)
}

func (p *ColorPicker) moved(c hsb) {
	if c != p.hsb {
		p.setHSB(c)
		p.typing = 0
	}
}

// arrows is how far the arrow keys on tag went right and up, Shift ten times
// as far.
func arrows(gtx layout.Context, tag event.Tag, up bool) (x, y int) {
	filters := []event.Filter{key.FocusFilter{Target: tag},
		key.Filter{Focus: tag, Name: key.NameLeftArrow, Optional: key.ModShift}, key.Filter{Focus: tag, Name: key.NameRightArrow, Optional: key.ModShift}}
	if up {
		filters = append(filters, key.Filter{Focus: tag, Name: key.NameUpArrow, Optional: key.ModShift}, key.Filter{Focus: tag, Name: key.NameDownArrow, Optional: key.ModShift})
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return x, y
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		by := 1
		if e.Modifiers.Contain(key.ModShift) {
			by = 10
		}
		switch e.Name {
		case key.NameLeftArrow:
			x -= by
		case key.NameRightArrow:
			x += by
		case key.NameDownArrow:
			y -= by
		case key.NameUpArrow:
			y += by
		}
	}
}

func (th *Theme) colorArea(gtx layout.Context, p *ColorPicker) layout.Dimensions {
	size, half := image.Pt(gtx.Constraints.Max.X, gtx.Dp(colorHigh)), gtx.Dp(colorKnob)/2
	p.area.size = size.Sub(image.Pt(2*half, 2*half))
	r := max(RadiusL-SpaceM, 0)
	n := size.Div(max(gtx.Dp(colorDot), 1)) // the GPU enlarges it smoothly
	along := func(i, n, size int) float64 {
		return clamp1(((float64(i)+.5)/float64(n)*float64(size) - float64(half)) / float64(size-2*half))
	}
	img := p.shades.get(p.hsb.h, n, func(x, y int) color.NRGBA {
		return hsb{p.hsb.h, along(x, n.X, size.X), 1 - along(y, n.Y, size.Y)}.rgb()
	})
	in := Shape(gtx, size, r).Push(gtx.Ops)
	stretch(gtx, img, image.Rectangle{Max: size})
	in.Pop()
	Border(gtx, size, r, th.Stroke2)
	th.colorKnob(gtx, image.Pt(int(p.hsb.s*float64(p.area.size.X)), int((1-p.hsb.b)*float64(p.area.size.Y))), p.hsb.rgb())
	if gtx.Focused(&p.area) {
		th.focusRing(gtx, size, r)
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	semantic.LabelOp("Saturation and brightness").Add(gtx.Ops)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop() // an area that takes events has no name
	event.Op(gtx.Ops, &p.area)
	defer op.Offset(image.Pt(half, half)).Push(gtx.Ops).Pop() // the knob's middle follows the pointer
	defer clip.Rect{Min: image.Pt(-half, -half), Max: size}.Push(gtx.Ops).Pop()
	p.area.drag.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

// colorKnob is a round handle filled with what it picks.
func (th *Theme) colorKnob(gtx layout.Context, at image.Point, c color.NRGBA) {
	defer op.Offset(at).Push(gtx.Ops).Pop()
	size, edge := gtx.Dp(colorKnob), gtx.Dp(colorRim)
	th.Shadow(gtx, image.Pt(size, size), colorKnob/2, knobShadow)
	Fill(gtx, image.Pt(size, size), colorKnob/2, white)
	defer op.Offset(image.Pt(edge, edge)).Push(gtx.Ops).Pop()
	Fill(gtx, image.Pt(size-2*edge, size-2*edge), colorKnob/2, c)
}

func (p *ColorPicker) updateStrips(gtx layout.Context) {
	c := p.hsb
	if p.hue.Update(gtx) {
		c.h = 360 * float64(p.hue.Value)
	}
	x, _ := arrows(gtx, &p.hue, false)
	c.h = min(max(c.h+float64(x), 0), 360)
	p.moved(c)
	a := p.Value.A
	if p.alpha.Update(gtx) {
		a = uint8(math.Round(255 * float64(p.alpha.Value)))
	}
	if x, _ := arrows(gtx, &p.alpha, false); x != 0 {
		a = uint8(math.Round(2.55 * float64(min(max(percent(a)+x, 0), 100))))
	}
	if a != p.Value.A {
		p.set(alpha(p.Value, a))
		p.typing = 0
	}
}

// colorStrips is the color large beside the strips of its hue and opacity.
func (th *Theme) colorStrips(gtx layout.Context, p *ColorPicker) layout.Dimensions {
	full := alpha(p.Value, 255)
	strips := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return th.colorStrip(gtx, &p.hue, "Hue", &p.hues, nil, p.hsb.h/360, hsb{p.hsb.h, 1, 1}.rgb(), func(t float64, _ bool) color.NRGBA { return hsb{360 * t, 1, 1}.rgb() })
	})}
	if p.Opacity {
		strips = append(strips, layout.Rigid(layout.Spacer{Height: SpaceS}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			a := float64(p.Value.A) / 255
			return th.colorStrip(gtx, &p.alpha, "Opacity", &p.fade, full, a, over(p.Value, false), func(t float64, dark bool) color.NRGBA {
				return over(alpha(full, uint8(math.Round(255*t))), dark)
			})
		}))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.swatch(gtx, p.Value, swatchLarge) }),
		layout.Rigid(layout.Spacer{Width: SpaceM}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, strips...)
		}))
}

// colorStrip is a slider on a strip of the colors it picks from: at gives
// that at t, 0 to 1, on a light or a dark check. The strip is drawn again
// when key changes.
func (th *Theme) colorStrip(gtx layout.Context, f *widget.Float, name string, pic *picture, of any, v float64, knob color.NRGBA, at func(t float64, dark bool) color.NRGBA) layout.Dimensions {
	size, half, line := image.Pt(gtx.Constraints.Max.X, gtx.Dp(colorKnob)), gtx.Dp(colorKnob)/2, gtx.Dp(colorStripHigh)
	n, check := image.Pt(size.X, line), max(line/2, 1)
	img := pic.get(of, n, func(x, y int) color.NRGBA {
		return at(clamp1((float64(x)+.5-float64(half))/float64(size.X-2*half)), (x/check+y/check)%2 == 1)
	})
	func() {
		defer op.Offset(image.Pt(0, (size.Y-line)/2)).Push(gtx.Ops).Pop()
		defer Shape(gtx, n, pill).Push(gtx.Ops).Pop()
		stretch(gtx, img, image.Rectangle{Max: n})
	}()
	th.colorKnob(gtx, image.Pt(int(v*float64(size.X-2*half)), 0), knob)
	if gtx.Focused(f) {
		th.focusRing(gtx, size, pill)
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	semantic.LabelOp(name).Add(gtx.Ops)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop() // an area that takes events has no name
	event.Op(gtx.Ops, f)
	defer op.Offset(image.Pt(half, 0)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(size.Sub(image.Pt(2*half, 0)))
	f.Layout(gtx, layout.Horizontal, colorKnob/2)
	return layout.Dimensions{Size: size}
}

// picture is an image that is painted again only when it has to be.
type picture struct {
	of   any
	size image.Point
	img  paint.ImageOp
}

func (p *picture) get(of any, size image.Point, at func(x, y int) color.NRGBA) paint.ImageOp {
	if p.size != size || p.of != of {
		m := image.NewRGBA(image.Rectangle{Max: size})
		for y := range size.Y {
			for x := range size.X {
				c := at(x, y)
				m.SetRGBA(x, y, color.RGBA(c)) // none is see-through
			}
		}
		p.of, p.size, p.img = of, size, paint.NewImageOp(m)
	}
	return p.img
}

// over is c on one of the two grays of the checks that show it is
// see-through, mixed as other apps do: Gio itself blends light.
func over(c color.NRGBA, dark bool) color.NRGBA {
	check := white
	if dark {
		check = rgb(0xc4c4c8)
	}
	return mix(check, c, c.A)
}

// swatch is a disc of c, over checks where it is see-through.
func (th *Theme) swatch(gtx layout.Context, c color.NRGBA, d unit.Dp) layout.Dimensions {
	size := image.Pt(gtx.Dp(d), gtx.Dp(d))
	Fill(gtx, size, RadiusC, over(c, false))
	if c.A < 255 {
		func() {
			defer Shape(gtx, size, RadiusC).Push(gtx.Ops).Pop()
			n := gtx.Dp(colorCheck)
			for y := 0; y*n < size.Y; y++ {
				for x := y % 2; x*n < size.X; x += 2 {
					paint.FillShape(gtx.Ops, over(c, true), clip.Rect(image.Rect(x*n, y*n, (x+1)*n, (y+1)*n)).Op())
				}
			}
		}()
	}
	Border(gtx, size, RadiusC, th.Stroke1)
	return layout.Dimensions{Size: size}
}

// swatchGrid is rows of colors to click, the picked one with a checkmark.
// save adds a button that keeps the color, or drops one that is kept.
func (th *Theme) swatchGrid(gtx layout.Context, p *ColorPicker, cs []color.NRGBA, bs []widget.Clickable, save bool) layout.Dimensions {
	step := gtx.Dp(swatchSize + swatchGap)
	place := func(i int, w layout.Widget) {
		defer op.Offset(image.Pt(i%swatchRow*step, i/swatchRow*step)).Push(gtx.Ops).Pop()
		w(gtx)
	}
	for i, c := range cs {
		place(i, func(gtx layout.Context) layout.Dimensions {
			return th.press(gtx, &bs[i], semantic.RadioButton, Hex(c), RadiusC, func(gtx layout.Context) layout.Dimensions {
				semantic.SelectedOp(c == p.Value).Add(gtx.Ops)
				d := th.swatch(gtx, c, swatchSize)
				if c == p.Value {
					defer op.Offset(image.Pt(gtx.Dp((swatchSize-icon14)/2), gtx.Dp((swatchSize-icon14)/2))).Push(gtx.Ops).Pop()
					Icon(gtx, "checkmark", icon14, readOn(over(c, false)))
				}
				return d
			})
		})
	}
	n := len(cs)
	if save {
		icon, name := "add", "Save this color"
		if slices.Contains(cs, p.Value) {
			icon, name = "subtract", "Remove this color"
		}
		place(n, func(gtx layout.Context) layout.Dimensions {
			d := th.press(gtx, &p.save, semantic.Button, name, RadiusC, func(gtx layout.Context) layout.Dimensions {
				bg, fg := th.buttonPaint(gtx, &p.save, Standard)
				return box(gtx, swatchSize, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon14, fg) })
			})
			th.TipFor(gtx, &p.save, d, name, false)
			return d
		})
		n++
	}
	gap := gtx.Dp(swatchGap)
	return layout.Dimensions{Size: image.Pt(min(n, swatchRow)*step-gap, (n+swatchRow-1)/swatchRow*step-gap)}
}

// readOn is black or white, whichever is read better on c.
func readOn(c color.NRGBA) color.NRGBA {
	if 299*int(c.R)+587*int(c.G)+114*int(c.B) > 150_000 {
		return black
	}
	return white
}

// shown are the entries of the mode, by their place in p.entries.
func (p *ColorPicker) shown() []int {
	out := []int{0, 1, 2}[:len(colorNames[p.Mode])]
	if p.Opacity {
		out = append(out, opacityEntry)
	}
	return out
}

// numbers are the color in the mode, and most of each.
func (p *ColorPicker) numbers() (now, most [3]float64) {
	switch p.Mode {
	case ColorRGB:
		return [3]float64{float64(p.Value.R), float64(p.Value.G), float64(p.Value.B)}, [3]float64{255, 255, 255}
	case ColorHSL:
		s, l := p.hsb.hsl()
		now = [3]float64{p.hsb.h, 100 * s, 100 * l}
	case ColorHSB:
		now = [3]float64{p.hsb.h, 100 * p.hsb.s, 100 * p.hsb.b}
	}
	return now, [3]float64{360, 100, 100}
}

// read takes what is typed in entry i, if it is a color or a number yet.
func (p *ColorPicker) read(i int) {
	text := p.entries[i].Text()
	if i == 0 && p.Mode == ColorHex {
		if c, ok := ParseHex(text); ok {
			if digits := len(strings.TrimPrefix(strings.TrimSpace(text), "#")); !p.Opacity || digits == 3 || digits == 6 {
				c.A = p.Value.A
			}
			p.set(c)
		}
		return
	}
	v, err := strconv.ParseFloat(strings.TrimRight(strings.TrimSpace(text), "%°"), 64)
	if err != nil || math.IsNaN(v) {
		return
	}
	if i == opacityEntry {
		p.set(alpha(p.Value, uint8(math.Round(255*clamp1(v/100)))))
		return
	}
	n, most := p.numbers()
	n[i] = min(max(v, 0), most[i])
	switch p.Mode {
	case ColorRGB:
		p.set(color.NRGBA{R: uint8(math.Round(n[0])), G: uint8(math.Round(n[1])), B: uint8(math.Round(n[2])), A: p.Value.A})
	case ColorHSL:
		p.setHSB(fromHSL(n[0], n[1]/100, n[2]/100))
	case ColorHSB:
		p.setHSB(hsb{n[0], n[1] / 100, n[2] / 100})
	}
}

// updateEntries takes the typing. An entry with the keys has its text
// selected, to type over.
func (p *ColorPicker) updateEntries(gtx layout.Context) {
	had := p.focused
	p.focused = 0
	for _, i := range p.shown() {
		ed := &p.entries[i].Editor
		ed.SingleLine, ed.Submit = true, true
		for {
			ev, ok := ed.Update(gtx)
			if !ok {
				break
			}
			switch ev.(type) {
			case widget.ChangeEvent:
				p.typing = i + 1
				p.read(i)
			case widget.SubmitEvent:
				p.typing = 0
			}
		}
		if gtx.Focused(ed) {
			p.focused = i + 1
			if had != i+1 {
				ed.SetCaret(ed.Len(), 0)
			}
		}
	}
	if p.typing != p.focused {
		p.typing = 0
	}
}

// write puts the color in the entries, but not in the one typed in.
func (p *ColorPicker) write() {
	now, _ := p.numbers()
	for _, i := range p.shown() {
		if p.typing == i+1 {
			continue
		}
		text := ""
		switch {
		case i == opacityEntry:
			text = strconv.Itoa(percent(p.Value.A))
		case p.Mode == ColorHex:
			text = Hex(alpha(p.Value, 255))
		default:
			text = strconv.Itoa(int(math.Round(now[i])))
		}
		if ed := &p.entries[i].Editor; ed.Text() != text {
			ed.SetText(text)
		}
	}
}

// colorEntries is the entries side by side, each over its name.
func (th *Theme) colorEntries(gtx layout.Context, p *ColorPicker) layout.Dimensions {
	gap := gtx.Dp(SpaceSNudge)
	each := (gtx.Constraints.Max.X - 3*gap) / 4 // the opacity is as wide in every mode
	var kids []layout.FlexChild
	for _, i := range p.shown() {
		f, name := &p.entries[i], "Opacity"
		if i != opacityEntry {
			name = colorNames[p.Mode][i]
		}
		f.Label, f.Small = name, true
		w := func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.fieldBox(gtx, f) }),
				layout.Rigid(layout.Spacer{Height: SpaceXS}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = 0
					return th.Line(Caption, th.Fg3, name).Layout(gtx)
				}))
		}
		if i == opacityEntry {
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = each
				return w(gtx)
			}))
			continue
		}
		kids = append(kids, layout.Flexed(1, w))
	}
	return layout.Flex{Gap: gap}.Layout(gtx, kids...)
}
