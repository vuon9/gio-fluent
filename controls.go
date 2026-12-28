package fluent

import (
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/pointer"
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

// Fill paints a rounded rectangle of size.
func Fill(gtx layout.Context, size image.Point, r unit.Dp, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(r)).Op(gtx.Ops))
}

// Border strokes a rounded rectangle of size, 1dp wide, inside its edge.
func Border(gtx layout.Context, size image.Point, r unit.Dp, c color.NRGBA) {
	w := float32(gtx.Dp(1))
	rect := image.Rectangle{Max: size}.Inset(int(w / 2))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: clip.UniformRRect(rect, gtx.Dp(r)).Path(gtx.Ops), Width: w}.Op())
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
	return Panel(gtx, th.Bg1, th.Stroke2, RadiusL, layout.UniformInset(12), w)
}

// Kind is a button's look.
type Kind int

const (
	Standard Kind = iota // a soft fill
	Primary              // the accent fill, for the one main action
	Subtle               // no fill until hovered
)

// Button is a button with an icon, a label or both.
func (th *Theme) Button(gtx layout.Context, c *widget.Clickable, kind Kind, icon, label string) layout.Dimensions {
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		pointer.CursorPointer.Add(gtx.Ops)
		bg, fg := th.buttonPaint(c, kind)
		in := buttonInset(icon, label)
		return Panel(gtx, bg, color.NRGBA{}, RadiusM, in, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if icon == "" {
						return layout.Dimensions{}
					}
					return Icon(gtx, icon, 20, fg)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if label == "" {
						return layout.Dimensions{}
					}
					in := layout.Inset{}
					if icon != "" {
						in.Left = 6
					}
					return in.Layout(gtx, th.Strong(Body, fg, label).Layout)
				}),
			)
		})
	})
}

func (th *Theme) buttonPaint(c *widget.Clickable, kind Kind) (bg, fg color.NRGBA) {
	bg, fg = th.Hover, th.Fg1
	switch {
	case kind == Primary && c.Hovered():
		bg, fg = th.BrandHover, th.OnBrand
	case kind == Primary:
		bg, fg = th.Brand, th.OnBrand
	case kind == Subtle:
		bg, fg = color.NRGBA{}, th.Fg2
	}
	if kind != Primary && c.Pressed() {
		bg = th.Pressed
	} else if kind == Standard && c.Hovered() {
		bg = th.Picked
	} else if kind == Subtle && c.Hovered() {
		bg = th.Hover
	}
	return bg, fg
}

func buttonInset(icon, label string) layout.Inset {
	in := layout.Inset{Top: 5, Bottom: 5, Left: 12, Right: 12}
	if label == "" {
		return layout.UniformInset(6)
	}
	if icon != "" {
		in.Left = 8
	}
	return in
}

// IconButton is a button that shows only its icon. Its title names the
// action (and its shortcut) under it while the pointer is on it; end lines
// the title up with the button's right edge, for buttons at the right.
func (th *Theme) IconButton(gtx layout.Context, c *widget.Clickable, kind Kind, icon, title string, end bool) layout.Dimensions {
	d := th.Button(gtx, c, kind, icon, "")
	if c.Hovered() {
		th.Tip(gtx, d, title, end)
	}
	return d
}

// SmallButton is a 24 dp text button, for slim bars and rows.
func (th *Theme) SmallButton(gtx layout.Context, c *widget.Clickable, kind Kind, label string) layout.Dimensions {
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		pointer.CursorPointer.Add(gtx.Ops)
		bg, fg := th.buttonPaint(c, kind)
		return Panel(gtx, bg, color.NRGBA{}, RadiusM, layout.Inset{Top: 2, Bottom: 2, Left: 8, Right: 8}, th.Line(Body, fg, label).Layout)
	})
}

// SmallIconButton is a 24 dp IconButton (a 16 dp icon), for slim bars.
func (th *Theme) SmallIconButton(gtx layout.Context, c *widget.Clickable, icon, title string, end bool) layout.Dimensions {
	return th.SmallIconToggle(gtx, c, icon, title, end, false)
}

// SmallIconOff is a SmallIconButton that has nothing to do now.
func (th *Theme) SmallIconOff(gtx layout.Context, icon string) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	return layout.UniformInset(4).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 16, th.Disabled) })
}

// SmallIconToggle is a SmallIconButton that shows whether what it
// toggles is on: a picked background while on.
func (th *Theme) SmallIconToggle(gtx layout.Context, c *widget.Clickable, icon, title string, end, on bool) layout.Dimensions {
	d := c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		pointer.CursorPointer.Add(gtx.Ops)
		bg := color.NRGBA{}
		if on {
			bg = th.Picked
		}
		if c.Pressed() {
			bg = th.Pressed
		} else if c.Hovered() {
			bg = th.Hover
		}
		return Panel(gtx, bg, bg, RadiusM, layout.UniformInset(4), func(gtx layout.Context) layout.Dimensions {
			return Icon(gtx, icon, 16, th.Fg2)
		})
	})
	if c.Hovered() {
		th.Tip(gtx, d, title, end)
	}
	return d
}

// Meter is a 4 dp bar filled to frac (0 to 1), in the warning color from
// 0.8 on.
func (th *Theme) Meter(gtx layout.Context, frac float32) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(4))
	r := gtx.Dp(2)
	paint.FillShape(gtx.Ops, th.Pressed, clip.UniformRRect(image.Rectangle{Max: size}, r).Op(gtx.Ops))
	if w := int(float32(size.X) * min(max(frac, 0), 1)); w > 0 {
		paint.FillShape(gtx.Ops, th.meterFill(frac), clip.UniformRRect(image.Rect(0, 0, w, size.Y), r).Op(gtx.Ops))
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
	if title == "" {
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
// count at the right end, and a red dot (alert) after it.
func (th *Theme) NavItem(gtx layout.Context, c *widget.Clickable, icon, label, end string, alert, picked bool) layout.Dimensions {
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		pointer.CursorPointer.Add(gtx.Ops)
		return th.Row(gtx, c.Hovered(), picked, func(gtx layout.Context) layout.Dimensions {
			l := th.Line(List, th.Fg1, label)
			if picked {
				l.Font.Weight = font.SemiBold
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, 18, th.Fg2) }),
				layout.Rigid(layout.Spacer{Width: 9}.Layout),
				layout.Flexed(1, l.Layout),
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
const RowHeight unit.Dp = 30

// Row is one line of a list you pick from: RowHeight high and as wide as
// the list, with a soft fill when hovered and a stronger one when picked.
func (th *Theme) Row(gtx layout.Context, hovered, picked bool, w layout.Widget) layout.Dimensions {
	h, pad := gtx.Dp(RowHeight), gtx.Dp(8)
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
	return Panel(gtx, bg, color.NRGBA{}, 10, layout.Inset{Top: 1, Bottom: 1, Left: 7, Right: 7}, th.Strong(Caption, fg, label).Layout)
}

// Switch is an on and off toggle.
func (th *Theme) Switch(gtx layout.Context, c *widget.Clickable, on bool) layout.Dimensions {
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		pointer.CursorPointer.Add(gtx.Ops)
		size := image.Pt(gtx.Dp(40), gtx.Dp(20))
		knob, x := th.Fg2, gtx.Dp(4)
		if on {
			Fill(gtx, size, 10, th.Brand)
			knob, x = th.OnBrand, size.X-gtx.Dp(18)
		} else {
			Border(gtx, size, 10, th.Fg2)
		}
		defer op.Offset(image.Pt(x, gtx.Dp(4))).Push(gtx.Ops).Pop()
		Fill(gtx, image.Pt(gtx.Dp(14), gtx.Dp(12)), 6, knob)
		return layout.Dimensions{Size: size}
	})
}

// Slider picks a value: a track filled up to a knob that drags.
func (th *Theme) Slider(gtx layout.Context, f *widget.Float, width unit.Dp) layout.Dimensions {
	size, knob, line := image.Pt(gtx.Dp(width), gtx.Dp(20)), gtx.Dp(12), gtx.Dp(4)
	x := int(f.Value * float32(size.X-knob))
	track := func(w int, c color.NRGBA) {
		defer op.Offset(image.Pt(0, (size.Y-line)/2)).Push(gtx.Ops).Pop()
		Fill(gtx, image.Pt(w, line), 2, c)
	}
	track(size.X, th.Pressed)
	track(x+knob/2, th.Brand)
	at := op.Offset(image.Pt(x, (size.Y-knob)/2)).Push(gtx.Ops)
	Fill(gtx, image.Pt(knob, knob), 6, th.Brand)
	at.Pop()
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	pointer.CursorPointer.Add(gtx.Ops)
	defer op.Offset(image.Pt(knob/2, 0)).Push(gtx.Ops).Pop() // the knob's middle follows the pointer
	gtx.Constraints = layout.Exact(size.Sub(image.Pt(knob, 0)))
	f.Layout(gtx, layout.Horizontal, 6)
	return layout.Dimensions{Size: size}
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

// Ring is a Meter bent round: it fills clockwise from the top.
func (th *Theme) Ring(gtx layout.Context, size unit.Dp, frac float32) layout.Dimensions {
	px := gtx.Dp(size)
	strokeArc(gtx, px, 0, 2*math.Pi, th.Stroke1)
	if frac > 0 {
		strokeArc(gtx, px, -math.Pi/2, 2*math.Pi*float64(min(frac, 1)), th.meterFill(frac))
	}
	return layout.Dimensions{Size: image.Pt(px, px)}
}

// strokeArc strokes part of a circle px wide, from an angle on, clockwise.
func strokeArc(gtx layout.Context, px int, from, span float64, c color.NRGBA) {
	d := float32(px)
	w := d / 8
	r := d/2 - w/2
	var p clip.Path
	p.Begin(gtx.Ops)
	for i := 0; i <= 24; i++ {
		a := from + span*float64(i)/24
		pt := f32.Pt(d/2+r*float32(math.Cos(a)), d/2+r*float32(math.Sin(a)))
		if i == 0 {
			p.MoveTo(pt)
		} else {
			p.LineTo(pt)
		}
	}
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: w}.Op())
}

// Segmented is a small switch between a few views, 24 dp high: a tinted
// track with 2 dp around its choices, the picked one a raised card. tips
// are the hover titles.
func (th *Theme) Segmented(gtx layout.Context, bs []*widget.Clickable, labels, tips []string, picked int) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	kids := make([]layout.FlexChild, len(bs))
	for i, b := range bs {
		kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d := th.segment(gtx, b, labels[i], i == picked, false)
			if b.Hovered() {
				th.Tip(gtx, d, tips[i], false)
			}
			return d
		})
	}
	return Panel(gtx, th.Hover, th.Hover, RadiusM+2, layout.UniformInset(2), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
}
