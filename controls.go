package rime

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Text is a label in the theme's font.
func (th *Theme) Text(size unit.Sp, c color.NRGBA, s string) material.LabelStyle {
	return material.LabelStyle{Font: th.Face, Color: c, SelectionColor: th.Select, TextSize: size, Shaper: th.Shaper, Text: s}
}

// Strong is semibold text.
func (th *Theme) Strong(size unit.Sp, c color.NRGBA, s string) material.LabelStyle {
	l := th.Text(size, c, s)
	l.Font.Weight = font.SemiBold
	return l
}

// Label is the text on or over a control, a little stronger than what it is beside.
func (th *Theme) Label(size unit.Sp, c color.NRGBA, s string) material.LabelStyle {
	l := th.Line(size, c, s)
	l.Font.Weight = font.Medium
	return l
}

// Line is one line of text, cut with … when too long.
func (th *Theme) Line(size unit.Sp, c color.NRGBA, s string) material.LabelStyle {
	l := th.Text(size, c, s)
	l.MaxLines = 1
	return l
}

// Editor is a text box's text in the theme.
func (th *Theme) Editor(ed *widget.Editor, hint string) material.EditorStyle {
	e := material.Editor(th.mat, ed, hint)
	e.Font, e.Color, e.HintColor, e.SelectionColor = th.Face, th.Fg1, th.Fg3, th.Select
	return e
}

// Panel draws w inset on a rounded fill, with a border unless it is clear
// or the fill's own color.
func Panel(gtx layout.Context, bg, border color.NRGBA, r unit.Dp, in layout.Inset, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	d := in.Layout(gtx, w)
	call := m.Stop()
	if bg.A > 0 {
		Fill(gtx, d.Size, r, bg)
	}
	if border.A > 0 && border != bg {
		Border(gtx, d.Size, r, border)
	}
	call.Add(gtx.Ops)
	return d
}

// Card is a raised surface: the page color, a light border, large corners.
func (th *Theme) Card(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return Panel(gtx, th.Bg1, th.Stroke2, RadiusL, layout.UniformInset(16), w)
}

// CardButton is a card to press, one of a few to choose from: w on a soft
// fill, as large as the least room there is. name is what a screen reader
// calls it.
func (th *Theme) CardButton(gtx layout.Context, c *widget.Clickable, name string, picked bool, w layout.Widget) layout.Dimensions {
	defer th.dim(gtx)()
	return th.press(gtx, c, semantic.Button, name, RadiusL, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(picked).Add(gtx.Ops)
		bg, edge := th.Hover, transparent
		if c.Hovered() {
			bg = th.Control
		}
		if picked {
			edge = th.BrandFg
		}
		return Panel(gtx, bg, edge, RadiusL, layout.UniformInset(16), w)
	})
}

// Kind is a button's look.
type Kind int

const (
	Standard Kind = iota // a soft fill
	Primary              // the accent fill, for the one main action
	Subtle               // no fill until hovered
	Danger               // the error fill, for what cannot be undone
)

// The heights of controls: one on its own, and one in a slim bar or a row.
const (
	ControlHeight unit.Dp = 32
	SmallHeight   unit.Dp = 28
)

// box draws w in the middle of a shape h high, with room at its sides, and
// no narrower than it is high.
func box(gtx layout.Context, h, side, r unit.Dp, bg color.NRGBA, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	m := op.Record(gtx.Ops)
	d := layout.Inset{Left: side, Right: side}.Layout(gtx, w)
	call := m.Stop()
	size := image.Pt(max(d.Size.X, gtx.Dp(h)), max(d.Size.Y, gtx.Dp(h)))
	if bg.A > 0 {
		Fill(gtx, size, r, bg)
	}
	defer op.Offset(size.Sub(d.Size).Div(2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

// Button is a button with an icon, a label or both. In a disabled gtx it is
// dim.
func (th *Theme) Button(gtx layout.Context, c *widget.Clickable, kind Kind, icon, label string) layout.Dimensions {
	return th.button(gtx, c, kind, icon, label, "")
}

// button is a Button with a name for screen readers, for one without a label.
func (th *Theme) button(gtx layout.Context, c *widget.Clickable, kind Kind, icon, label, name string) layout.Dimensions {
	return th.press(gtx, c, semantic.Button, name, RadiusC, func(gtx layout.Context) layout.Dimensions {
		bg, fg := th.buttonPaint(gtx, c, kind)
		if label == "" {
			return box(gtx, ControlHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 18, fg) })
		}
		return box(gtx, ControlHeight, 16, RadiusC, bg, th.iconLabel(icon, 16, th.Label(Body, fg, label), fg))
	})
}

// iconLabel is a label after an icon, if there is one.
func (th *Theme) iconLabel(icon string, size unit.Dp, l material.LabelStyle, c color.NRGBA) layout.Widget {
	if icon == "" {
		return l.Layout
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, size, c) }),
			layout.Rigid(layout.Spacer{Width: 7}.Layout),
			layout.Rigid(l.Layout))
	}
}

func (th *Theme) buttonPaint(gtx layout.Context, c *widget.Clickable, kind Kind) (bg, fg color.NRGBA) {
	switch {
	case !gtx.Enabled() && kind == Subtle:
		return transparent, th.Disabled
	case !gtx.Enabled():
		return th.Hover, th.Disabled
	case kind == Danger && (c.Hovered() || c.Pressed()):
		return mix(dangerFill, black, 0x28), white
	case kind == Danger:
		return dangerFill, white
	case kind == Primary && (c.Hovered() || c.Pressed()):
		return th.BrandHover, th.OnBrand
	case kind == Primary:
		return th.Brand, th.OnBrand
	case c.Pressed():
		return th.Pressed, th.Fg1
	case kind == Subtle && c.Hovered():
		return th.Hover, th.Fg1
	case kind == Subtle:
		return transparent, th.Fg2
	case c.Hovered():
		return th.Picked, th.Fg1
	}
	return th.Control, th.Fg1
}

// dangerFill is under white text; the theme's Danger is a color for text.
var dangerFill = rgb(0xc4303b)

// IconButton is a button that shows only its icon. Its title names the
// action (and its shortcut) under it while the pointer is on it; end lines
// the title up with the button's right edge, for buttons at the right.
func (th *Theme) IconButton(gtx layout.Context, c *widget.Clickable, kind Kind, icon, title string, end bool) layout.Dimensions {
	d := th.button(gtx, c, kind, icon, "", title)
	if c.Hovered() {
		th.Tip(gtx, d, title, end)
	}
	return d
}

// SmallButton is a SmallHeight text button, for slim bars and rows.
func (th *Theme) SmallButton(gtx layout.Context, c *widget.Clickable, kind Kind, label string) layout.Dimensions {
	return th.press(gtx, c, semantic.Button, "", RadiusC, func(gtx layout.Context) layout.Dimensions {
		bg, fg := th.buttonPaint(gtx, c, kind)
		return box(gtx, SmallHeight, 12, RadiusC, bg, th.Label(Body, fg, label).Layout)
	})
}

// SmallIconButton is a SmallHeight IconButton (a 16 dp icon), for slim bars.
func (th *Theme) SmallIconButton(gtx layout.Context, c *widget.Clickable, icon, title string, end bool) layout.Dimensions {
	return th.SmallIconToggle(gtx, c, icon, title, end, false)
}

// SmallIconOff is a SmallIconButton that has nothing to do now.
func (th *Theme) SmallIconOff(gtx layout.Context, icon string) layout.Dimensions {
	return box(gtx, SmallHeight, 0, RadiusC, transparent, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 16, th.Disabled) })
}

// SmallIconToggle is a SmallIconButton that shows whether what it
// toggles is on: a picked background while on.
func (th *Theme) SmallIconToggle(gtx layout.Context, c *widget.Clickable, icon, title string, end, on bool) layout.Dimensions {
	if on { // buttonPaint has a color for one that is not
		defer th.dim(gtx)()
	}
	d := th.press(gtx, c, semantic.Button, title, RadiusC, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		bg, fg := th.buttonPaint(gtx, c, Subtle)
		if on {
			bg, fg = th.Picked, th.Fg1
		}
		return box(gtx, SmallHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 16, fg) })
	})
	if c.Hovered() {
		th.Tip(gtx, d, title, end)
	}
	return d
}

// Toggle is a button that stays on: tinted in the accent color while on. For a
// few of them where any can be on, call Arrows before them.
func (th *Theme) Toggle(gtx layout.Context, c *widget.Clickable, icon, label string, on bool) layout.Dimensions {
	return th.press(gtx, c, semantic.Button, "", RadiusC, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		defer th.dim(gtx)()
		bg, fg := th.Control, th.Fg1
		switch {
		case on:
			bg, fg = th.BrandBg, th.BrandFg
		case c.Hovered():
			bg = th.Picked
		}
		return box(gtx, ControlHeight, 16, RadiusC, bg, th.iconLabel(icon, 16, th.Label(Body, fg, label), fg))
	})
}

// Meter is a 6 dp bar filled to frac (0 to 1), in the warning color from
// 0.8 on. For a bar where full is not a warning, such as a share of a total,
// use MeterIn.
func (th *Theme) Meter(gtx layout.Context, frac float32) layout.Dimensions {
	return th.MeterIn(gtx, frac, th.meterFill(frac))
}

// MeterIn is a Meter in a color of your own at any frac, such as Fg2 for a
// share of a total or BrandFg for a download.
func (th *Theme) MeterIn(gtx layout.Context, frac float32, c color.NRGBA) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(6))
	r := gtx.Dp(3)
	paint.FillShape(gtx.Ops, th.Pressed, shape(gtx, image.Rectangle{Max: size}, r))
	if w := int(float32(size.X) * min(max(frac, 0), 1)); w > 0 {
		paint.FillShape(gtx.Ops, c, shape(gtx, image.Rect(0, 0, w, size.Y), r))
	}
	return layout.Dimensions{Size: size}
}

// meterFill is the fill of a Meter or a Ring: a warning from 80%.
func (th *Theme) meterFill(frac float32) color.NRGBA {
	if frac >= 0.8 {
		return th.Warning
	}
	return th.Fg2
}

// Tip draws title under a control of size d, over everything else.
func (th *Theme) Tip(gtx layout.Context, d layout.Dimensions, title string, end bool) {
	th.tip(gtx, d, title, end, false)
}

// TipAbove draws title over a control of size d, for controls at the
// window's bottom.
func (th *Theme) TipAbove(gtx layout.Context, d layout.Dimensions, title string, end bool) {
	th.tip(gtx, d, title, end, true)
}

func (th *Theme) tip(gtx layout.Context, d layout.Dimensions, title string, end, up bool) {
	if title == "" || !gtx.Enabled() { // a disabled control is not told that the pointer left
		return
	}
	l := &th.l
	if l.tips == nil {
		l.tips = map[string]*image.Point{}
	}
	at := l.tips[title]
	if at == nil {
		at = new(image.Point)
		l.tips[title] = at
	}
	track(gtx, at, d.Size) // where the control is, for keeping the tip inside the window
	l.tipOn = true
	if l.tip != title {
		l.tip, l.tipAt = title, gtx.Now
	}
	if wait := l.tipAt.Add(tipDelay).Sub(gtx.Now); wait > 0 { // shown after a rest, so it does not flicker
		gtx.Execute(op.InvalidateCmd{At: l.tipAt.Add(tipDelay)})
		return
	}
	macro := op.Record(gtx.Ops)
	rec := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(320), gtx.Dp(200))}
	td := Appear(g, l.tipAt.Add(tipDelay), func(gtx layout.Context) layout.Dimensions { return th.tipCard(gtx, title) })
	tip := rec.Stop()
	x := 0
	if end {
		x = d.Size.X - td.Size.X
	}
	y, flipY := d.Size.Y+gtx.Dp(4), -td.Size.Y-gtx.Dp(4)
	if up {
		y, flipY = flipY, y
	}
	x, y = th.place(gtx, l.ptr.Sub(*at), x, y, flipY, td.Size)
	func() {
		defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
		tip.Add(gtx.Ops)
	}()
	op.Defer(gtx.Ops, macro.Stop())
}

func (th *Theme) tipCard(gtx layout.Context, title string) layout.Dimensions {
	return th.popup(gtx, func(gtx layout.Context) layout.Dimensions {
		if card, ok := strings.CutPrefix(title, "\x01"); ok { // a hover card: a bold head over dim lines
			head, rest, _ := strings.Cut(card, "\n")
			return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(th.Strong(Body, th.Fg1, head).Layout),
					layout.Rigid(layout.Spacer{Height: 4}.Layout),
					layout.Rigid(th.Text(Caption, th.Fg2, rest).Layout))
			})
		}
		return layout.Inset{Top: 2, Bottom: 2, Left: 4, Right: 4}.Layout(gtx, th.Text(Caption, th.Fg1, title).Layout)
	})
}

// NavItem is a row of the side column: icon, label, then its key or a
// count at the right end, and a red dot (alert) after it. Call Arrows before
// them, so that the arrow keys go through the rows.
func (th *Theme) NavItem(gtx layout.Context, c *widget.Clickable, icon, label, end string, alert, picked bool) layout.Dimensions {
	defer th.dim(gtx)()
	return th.press(gtx, c, semantic.Button, "", RadiusM, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(picked).Add(gtx.Ops)
		return th.Row(gtx, c.Hovered(), picked, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 18, th.Fg2) }),
				layout.Rigid(layout.Spacer{Width: 11}.Layout),
				layout.Flexed(1, th.Line(Body, th.Fg1, label).Layout),
				layout.Rigid(th.Line(Caption, th.Fg3, end).Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !alert {
						return layout.Dimensions{}
					}
					s := gtx.Dp(7)
					defer op.Offset(image.Pt(gtx.Dp(6), 0)).Push(gtx.Ops).Pop()
					Fill(gtx, image.Pt(s, s), 4, th.Danger)
					return layout.Dimensions{Size: image.Pt(s+gtx.Dp(6), s)}
				}),
			)
		})
	})
}

// RowHeight is the height of a Row.
const RowHeight unit.Dp = 36

// Row is one line of a list you pick from: RowHeight high and as wide as
// the list, with a soft fill when hovered and a stronger one when picked.
func (th *Theme) Row(gtx layout.Context, hovered, picked bool, w layout.Widget) layout.Dimensions {
	h, pad := gtx.Dp(RowHeight), gtx.Dp(12)
	size := image.Pt(gtx.Constraints.Max.X, h)
	switch {
	case picked:
		Fill(gtx, size, RadiusM, th.Picked)
	case hovered:
		Fill(gtx, size, RadiusM, th.Hover)
	}
	defer op.Offset(image.Pt(pad, 0)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(size.X-2*pad, h))
	Middle(gtx, w)
	return layout.Dimensions{Size: size}
}

// Middle lays w out as wide as it can be, centered in the least height.
func Middle(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return w(gtx)
	})
}

// Badge is a small pill with a word or a count.
func (th *Theme) Badge(gtx layout.Context, label string, bg, fg color.NRGBA) layout.Dimensions {
	return Panel(gtx, bg, color.NRGBA{}, pill, layout.Inset{Top: 2, Bottom: 3, Left: 9, Right: 9}, th.Label(Caption, fg, label).Layout)
}

// Switch is an on and off toggle. In a disabled gtx it is dim.
func (th *Theme) Switch(gtx layout.Context, c *widget.Clickable, on bool) layout.Dimensions {
	defer th.dim(gtx)()
	return th.press(gtx, c, semantic.Switch, "", pill, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		size, knob, gap := image.Pt(gtx.Dp(44), gtx.Dp(24)), image.Pt(gtx.Dp(27), gtx.Dp(20)), gtx.Dp(2)
		track, x := th.Pressed, gap
		if on {
			track, x = th.Brand, size.X-knob.X-gap
		}
		Fill(gtx, size, pill, track)
		defer op.Offset(image.Pt(x, gap)).Push(gtx.Ops).Pop()
		th.knob(gtx, knob)
		return layout.Dimensions{Size: size}
	})
}

// knob is the white handle of a switch or a slider.
func (th *Theme) knob(gtx layout.Context, size image.Point) {
	th.Shadow(gtx, size, 10, 1.5)
	Fill(gtx, size, 10, white)
}

// Slider picks a value: a track filled up to a knob that drags. While the keys
// are on it, the arrow keys move it a step, and with Shift, or Page Up and Page
// Down, a big one. Home and End go to its ends. In a disabled gtx it is dim.
// For a value in steps, such as 0 to 200 by 5, use StepSlider.
func (th *Theme) Slider(gtx layout.Context, f *widget.Float, width unit.Dp) layout.Dimensions {
	f.Update(gtx)
	f.Value = float32(sliderKeys(gtx, f, float64(f.Value), 0, 1, .05, .2))
	return th.slider(gtx, f, width)
}

func (th *Theme) slider(gtx layout.Context, f *widget.Float, width unit.Dp) layout.Dimensions {
	defer th.dim(gtx)()
	size, knob, line := image.Pt(gtx.Dp(width), gtx.Dp(24)), gtx.Dp(26), gtx.Dp(6)
	x := int(f.Value * float32(size.X-knob))
	track := func(w int, c color.NRGBA) {
		defer op.Offset(image.Pt(0, (size.Y-line)/2)).Push(gtx.Ops).Pop()
		Fill(gtx, image.Pt(w, line), 3, c)
	}
	track(size.X, th.Pressed)
	track(x+knob/2, th.Brand)
	h := gtx.Dp(20)
	at := op.Offset(image.Pt(x, (size.Y-h)/2)).Push(gtx.Ops)
	th.knob(gtx, image.Pt(knob, h))
	at.Pop()
	if gtx.Focused(f) {
		th.focusRing(gtx, size, pill)
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, f)
	defer op.Offset(image.Pt(knob/2, 0)).Push(gtx.Ops).Pop() // the knob's middle follows the pointer
	gtx.Constraints = layout.Exact(size.Sub(image.Pt(knob, 0)))
	f.Layout(gtx, layout.Horizontal, 13) // half the knob, to take a press at the very ends
	return layout.Dimensions{Size: size}
}

// sliderKeys is v after the keys pressed on the slider f, from lo to hi.
func sliderKeys(gtx layout.Context, f *widget.Float, v, lo, hi, step, big float64) float64 {
	named := func(n key.Name) key.Filter { return key.Filter{Focus: f, Name: n, Optional: key.ModShift} }
	for {
		ev, ok := gtx.Event(key.FocusFilter{Target: f}, named(key.NameLeftArrow), named(key.NameRightArrow), named(key.NameUpArrow), named(key.NameDownArrow),
			named(key.NamePageUp), named(key.NamePageDown), named(key.NameHome), named(key.NameEnd))
		if !ok {
			return v
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		by := step
		if e.Modifiers.Contain(key.ModShift) {
			by = big
		}
		switch e.Name {
		case key.NameRightArrow, key.NameUpArrow:
			v += by
		case key.NameLeftArrow, key.NameDownArrow:
			v -= by
		case key.NamePageUp:
			v += big
		case key.NamePageDown:
			v -= big
		case key.NameHome:
			v = lo
		case key.NameEnd:
			v = hi
		}
		v = min(max(v, lo), hi)
	}
}

// StepSlider is a Slider for a value from Min to Max, in steps from Min on. The
// zero value goes from 0 to 100 by 1.
type StepSlider struct {
	Value    float64
	Min, Max float64 // 0 and 100 when both are 0
	Step     float64 // 1 when 0
	Big      float64 // what Shift, Page Up and Page Down move it by: 10 steps when 0

	f widget.Float
}

// StepSlider draws s, and says whether a person changed its Value now.
func (th *Theme) StepSlider(gtx layout.Context, s *StepSlider, width unit.Dp) (layout.Dimensions, bool) {
	lo, hi, step, big := s.Min, s.Max, s.Step, s.Big
	if lo == 0 && hi == 0 {
		hi = 100
	}
	if step == 0 {
		step = 1
	}
	if big == 0 {
		big = 10 * step
	}
	v := s.Value
	if s.f.Update(gtx) {
		v = lo + float64(s.f.Value)*(hi-lo)
	}
	v = sliderKeys(gtx, &s.f, v, lo, hi, step, big)
	changed := false
	if v != s.Value {
		v = onStep(v, lo, hi, step)
		changed = v != s.Value
		s.Value = v
	}
	s.f.Value = float32(min(max((s.Value-lo)/(hi-lo), 0), 1))
	return th.slider(gtx, &s.f, width), changed
}

// onStep is the step nearest to v, of those from lo that are not over hi.
func onStep(v, lo, hi, step float64) float64 {
	n := min(math.Round((v-lo)/step), math.Floor((hi-lo)/step+1e-9))
	// 15 digits, as 3 steps of 0.1 are 0.30000000000000004.
	v, _ = strconv.ParseFloat(strconv.FormatFloat(lo+n*step, 'g', 15, 64), 64)
	return v
}

// Divider is a 1dp line across the space given, or down it.
func (th *Theme) Divider(gtx layout.Context, vertical bool) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))
	if vertical {
		size = image.Pt(gtx.Dp(1), gtx.Constraints.Max.Y)
	}
	paint.FillShape(gtx.Ops, th.Stroke2, clip.Rect{Max: size}.Op())
	return layout.Dimensions{Size: size}
}

// Spinner is Fluent's turning arc, and asks for the next frame.
func (th *Theme) Spinner(gtx layout.Context, size unit.Dp) layout.Dimensions {
	px := gtx.Dp(size)
	strokeArc(gtx, px, 0, 2*math.Pi, th.Stroke2)
	t := float64(gtx.Now.UnixMilli()%1000) / 1000
	strokeArc(gtx, px, 2*math.Pi*t, math.Pi/2, th.BrandFg)
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(30 * time.Millisecond)})
	return layout.Dimensions{Size: image.Pt(px, px)}
}

// Ring is a Meter bent round: it fills clockwise from the top, in the warning
// color from 0.8 on. For a ring where full is not a warning, such as a
// countdown, use RingIn.
func (th *Theme) Ring(gtx layout.Context, size unit.Dp, frac float32) layout.Dimensions {
	return th.RingIn(gtx, size, frac, th.meterFill(frac))
}

// RingIn is a Ring in a color of your own at any frac, such as BrandFg for a
// countdown.
func (th *Theme) RingIn(gtx layout.Context, size unit.Dp, frac float32, c color.NRGBA) layout.Dimensions {
	px := gtx.Dp(size)
	strokeArc(gtx, px, 0, 2*math.Pi, th.Stroke1)
	if frac > 0 {
		strokeArc(gtx, px, -math.Pi/2, 2*math.Pi*float64(min(frac, 1)), c)
	}
	return layout.Dimensions{Size: image.Pt(px, px)}
}

// strokeArc strokes part of a circle px wide, from an angle on, clockwise.
func strokeArc(gtx layout.Context, px int, from, span float64, c color.NRGBA) {
	d := float32(px)
	w := d / 8
	r := d/2 - w/2
	mid := f32.Pt(d/2, d/2)
	sin, cos := math.Sincos(from)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(mid.Add(f32.Pt(r*float32(cos), r*float32(sin))))
	p.ArcTo(mid, mid, float32(span))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: w}.Op())
}

// segmentGap is the track around the choices of a segmented switch.
const segmentGap unit.Dp = 3

// Segmented is a small switch between a few views, ControlHeight high: a
// tinted track around its choices, the picked one a raised card. tips
// are the hover titles, nil for none. The arrow keys pick the next one. In a
// disabled gtx it is dim.
func (th *Theme) Segmented(gtx layout.Context, bs []*widget.Clickable, labels, tips []string, picked int) layout.Dimensions {
	defer th.dim(gtx)()
	th.Arrows(gtx, bs, picked, picked >= 0)
	gtx.Constraints.Min = image.Point{}
	kids := make([]layout.FlexChild, len(bs))
	for i, b := range bs {
		kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d := th.segment(gtx, b, labels[i], i == picked, false)
			if b.Hovered() && i < len(tips) {
				th.Tip(gtx, d, tips[i], false)
			}
			return d
		})
	}
	return Panel(gtx, th.Control, transparent, RadiusC, layout.UniformInset(segmentGap), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
}
