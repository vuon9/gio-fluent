package rime

import (
	"cmp"
	"image"
	"image/color"
	"math"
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
	e.Font, e.TextSize, e.Color, e.HintColor, e.SelectionColor = th.Face, Body, th.Fg1, th.hint(), th.Select
	return e
}

// hint is the color of a text that says what to type or to pick. It can be read,
// and nobody takes it for one that was typed.
func (th *Theme) hint() color.NRGBA {
	c := readable(mix(th.Fg3, th.Disabled, 110), th.Fg3, cmp.Or(th.Window, alpha(th.Pane, 255)))
	return readable(c, th.Fg3, alpha(th.Frosted, 255)) // in a dialog too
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
	return Panel(gtx, th.Bg1, th.Stroke2, RadiusL, layout.UniformInset(SpaceL), w)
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
		return Panel(gtx, bg, edge, RadiusL, layout.UniformInset(SpaceL), w)
	})
}

// PictureButton is a picture to press, one of a few to choose from: w with soft
// corners, and an edge and a tick in the accent when it is picked. name is what
// a screen reader calls it.
func (th *Theme) PictureButton(gtx layout.Context, c *widget.Clickable, name string, picked bool, w layout.Widget) layout.Dimensions {
	defer th.dim(gtx)()
	return th.press(gtx, c, semantic.Button, name, RadiusL, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(picked).Add(gtx.Ops)
		m := op.Record(gtx.Ops)
		d := w(gtx)
		draw := m.Stop()
		in := Shape(gtx, d.Size, RadiusL).Push(gtx.Ops)
		draw.Add(gtx.Ops)
		in.Pop()
		if picked {
			paint.FillShape(gtx.Ops, th.Brand, ring(gtx, d.Size, RadiusL, ringWide))
			mark, in := gtx.Dp(markLarge), gtx.Dp(SpaceM)
			defer op.Offset(image.Pt(d.Size.X-mark-in, in)).Push(gtx.Ops).Pop()
			gtx.Constraints = layout.Exact(image.Pt(mark, mark))
			th.Shadow(gtx, gtx.Constraints.Max, markLarge/2, SpaceXS)
			Fill(gtx, gtx.Constraints.Max, markLarge/2, th.Brand)
			layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "checkmark", icon16, th.OnBrand) })
		}
		return d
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

// tall lays out w with in around it, in the middle of at least h.
func tall(h unit.Dp, in layout.Inset, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		least := max(gtx.Dp(h), gtx.Constraints.Min.Y)
		gtx.Constraints.Min.Y = 0
		m := op.Record(gtx.Ops)
		d := in.Layout(gtx, w)
		call := m.Stop()
		over := max(least-d.Size.Y, 0)
		defer op.Offset(image.Pt(0, over/2)).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
		return layout.Dimensions{Size: image.Pt(d.Size.X, d.Size.Y+over), Baseline: d.Baseline + over - over/2}
	}
}

// Button is a button with an icon, a label or both. In a disabled gtx it is
// dim.
func (th *Theme) Button(gtx layout.Context, c *widget.Clickable, kind Kind, icon, label string) layout.Dimensions {
	d := layout.Dimensions{}
	if th.barIcon(icon, label) {
		d = th.IconButton(gtx, c, kind, icon, label, false)
	} else {
		d = th.button(gtx, c, kind, icon, label, "")
	}
	if label != "" {
		th.barLacks(gtx, d, th.textButton(icon, label, transparent, th.Fg1))
	}
	return d
}

// textButton is what a button with a text looks like.
func (th *Theme) textButton(icon, label string, bg, fg color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return box(gtx, ControlHeight, SpaceL, RadiusC, bg, th.iconLabel(icon, icon16, th.Label(Body, fg, label), fg))
	}
}

// button is a Button with a name for screen readers, for one without a label.
func (th *Theme) button(gtx layout.Context, c *widget.Clickable, kind Kind, icon, label, name string) layout.Dimensions {
	r, over := th.barButton(icon, label)
	return th.press(gtx, c, semantic.Button, name, r, func(gtx layout.Context) layout.Dimensions {
		bg, fg := th.buttonPaint(gtx, c, kind)
		if over {
			return th.iconOver(gtx, icon, label, bg, fg)
		}
		if label == "" {
			return box(gtx, ControlHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon18, fg) })
		}
		return th.textButton(icon, label, bg, fg)(gtx)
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
			layout.Rigid(layout.Spacer{Width: SpaceS}.Layout),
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
	th.TipFor(gtx, c, d, title, end)
	return d
}

// SmallButton is a SmallHeight text button, for slim bars and rows.
func (th *Theme) SmallButton(gtx layout.Context, c *widget.Clickable, kind Kind, label string) layout.Dimensions {
	return th.press(gtx, c, semantic.Button, "", RadiusC, func(gtx layout.Context) layout.Dimensions {
		bg, fg := th.buttonPaint(gtx, c, kind)
		return box(gtx, SmallHeight, SpaceM, RadiusC, bg, th.Label(Body, fg, label).Layout)
	})
}

// SmallIconButton is a SmallHeight IconButton (a 16 dp icon), for slim bars.
func (th *Theme) SmallIconButton(gtx layout.Context, c *widget.Clickable, icon, title string, end bool) layout.Dimensions {
	return th.SmallIconToggle(gtx, c, icon, title, end, false)
}

// SmallIconOff is a SmallIconButton that has nothing to do now.
func (th *Theme) SmallIconOff(gtx layout.Context, icon string) layout.Dimensions {
	return box(gtx, SmallHeight, 0, RadiusC, transparent, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon16, th.Disabled) })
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
		return box(gtx, SmallHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon16, fg) })
	})
	th.TipFor(gtx, c, d, title, end)
	return d
}

// Toggle is a button that stays on: tinted in the accent color while on. For a
// few of them where any can be on, call Arrows before them.
func (th *Theme) Toggle(gtx layout.Context, c *widget.Clickable, icon, label string, on bool) layout.Dimensions {
	if th.l.fixed {
		return th.asFixed(gtx, c, RadiusC, func(gtx layout.Context) layout.Dimensions { return th.Toggle(gtx, c, icon, label, on) })
	}
	r, over := th.barButton(icon, label)
	small, name := th.barIcon(icon, label), ""
	if small {
		name = label
	}
	d := th.press(gtx, c, semantic.Button, name, r, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		defer th.dim(gtx)()
		bg, fg := th.Control, th.Fg1
		switch {
		case on && th.l.still:
			bg = th.Picked
		case on:
			bg, fg = th.BrandBg, th.BrandFg
		case th.l.still:
			bg = transparent
		case c.Hovered():
			bg = th.Picked
		}
		if over {
			return th.iconOver(gtx, icon, label, bg, fg)
		}
		if small {
			return box(gtx, ControlHeight, 0, RadiusC, bg, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon18, fg) })
		}
		return th.textButton(icon, label, bg, fg)(gtx)
	})
	if small {
		th.TipFor(gtx, c, d, label, false)
	}
	th.barLacks(gtx, d, th.textButton(icon, label, transparent, th.Fg1))
	return d
}

// Meter is a thin bar filled to frac (0 to 1), in the warning color from
// 0.8 on. For a bar where full is not a warning, such as a share of a total,
// use MeterIn.
func (th *Theme) Meter(gtx layout.Context, frac float32) layout.Dimensions {
	return th.MeterIn(gtx, frac, th.meterFill(frac))
}

// MeterIn is a Meter in a color of your own at any frac, such as Fg2 for a
// share of a total or BrandFg for a download.
func (th *Theme) MeterIn(gtx layout.Context, frac float32, c color.NRGBA) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(barHigh))
	th.bar(gtx, size, 0, int(float32(size.X)*min(max(frac, 0), 1)), c)
	return layout.Dimensions{Size: size}
}

// bar draws a bar of size, with the part between from and to in c.
func (th *Theme) bar(gtx layout.Context, size image.Point, from, to int, c color.NRGBA) {
	r := size.Y / 2
	paint.FillShape(gtx.Ops, th.Pressed, shape(gtx, image.Rectangle{Max: size}, r))
	if to > from {
		paint.FillShape(gtx.Ops, c, shape(gtx, image.Rect(from, 0, to, size.Y), r))
	}
}

// meterFill is the fill of a Meter or a Ring: a warning from 80%.
func (th *Theme) meterFill(frac float32) color.NRGBA {
	if frac >= 0.8 {
		return th.Warning
	}
	return th.Fg2
}

// Tip draws title under a control of size d, over everything else. Call it
// while the pointer is on the control. TipFor does that for a Clickable.
func (th *Theme) Tip(gtx layout.Context, d layout.Dimensions, title string, end bool) {
	th.tip(gtx, nil, false, d, title, end, false)
}

// TipAbove draws title over a control of size d, for controls at the
// window's bottom.
func (th *Theme) TipAbove(gtx layout.Context, d layout.Dimensions, title string, end bool) {
	th.tip(gtx, nil, false, d, title, end, true)
}

// TipFor shows title under c, which has the size d, while the pointer rests on
// it, and at once when the keys come to it. It stays while the pointer is on the
// title itself. A press on c and Esc send it away. end lines it up with the right
// edge of c.
func (th *Theme) TipFor(gtx layout.Context, c *widget.Clickable, d layout.Dimensions, title string, end bool) {
	th.tipFor(gtx, c, d, title, end, false)
}

func (th *Theme) tipFor(gtx layout.Context, c *widget.Clickable, d layout.Dimensions, title string, end, up bool) {
	l := &th.l
	shows := l.tipOf == c && l.tip == title && l.tipSeen
	hovered := c.Hovered() || shows && l.tipAtPtr && l.ptr.In(l.tipBox)
	keys := gtx.Focused(c) && l.quiet != c
	if l.bar.offToo && gtx.Source.Focus() == event.Tag(fixedStop{c}) {
		gtx.Source, keys = l.bar.source, true
	}
	if !hovered && !keys {
		return
	}
	for shows { // what lies over the window took its Esc before
		ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			l.tipShut = title
		}
	}
	if h := c.History(); len(h) > 0 && l.tip == title && !h[len(h)-1].Start.Before(l.tipOver) {
		l.tipShut = title // it was pressed since the pointer came
	}
	if l.tipOf == c && l.tipShut != "" {
		l.tipShut = title // the press can change it, such as Show to Hide
	}
	if l.tipShut == title && title != "" {
		l.tipKept = true
		return
	}
	if hovered {
		th.tip(gtx, c, false, d, title, end, up)
	} else if !l.tipPtr { // the pointer comes first
		th.tip(gtx, c, true, d, title, end, up)
	}
}

// TipPlace is where the titles of controls show.
type TipPlace int

const (
	TipUnder   TipPlace = iota // under the control, or over it when there is no room
	TipOver                    // over it
	TipLeft                    // beside it, at its left or its right
	TipRight                   //
	TipPointer                 // at the pointer, which they follow, such as on a large picture
)

// Tips lays out w with the titles of the controls in it at place. In an upright
// Toolbar they are at the right without it.
func (th *Theme) Tips(gtx layout.Context, place TipPlace, w layout.Widget) layout.Dimensions {
	was := th.l.tipPlace
	th.l.tipPlace = place
	d := w(gtx)
	th.l.tipPlace = was
	return d
}

// tip draws title for c, which is nil for a Tip. keys says whether it shows for the
// keys, and not for the pointer.
func (th *Theme) tip(gtx layout.Context, c *widget.Clickable, keys bool, d layout.Dimensions, title string, end, up bool) {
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
	l.ptrTip = l.ptrTip || !keys
	if l.tip != title || l.tipOf != c {
		l.tipGlide = glide{}
		if l.tipSeen || !l.tipGone.IsZero() && gtx.Now.Sub(l.tipGone) < tipWarm/4 { // or it was over the room between two
			l.tipGlide = glide{l.tipBox.Inset(gtx.Dp(SpaceXS)), gtx.Now}
		}
		l.tipAt, l.tipOver = gtx.Now, gtx.Now
		if keys || l.tipSeen || !l.tipGone.IsZero() && gtx.Now.Sub(l.tipGone) < tipWarm {
			l.tipAt = gtx.Now.Add(-th.Waits.tip() - appearFor) // at once, without fading in
		}
		l.tip, l.tipOf, l.tipSeen = title, c, false
	}
	l.tipAtPtr = !keys
	switch {
	case keys:
		l.tipOrg = gtx.Source.FocusBounds().Min
	case c == nil || c.Hovered(): // and not on the title
		l.tipOrg = l.ptr.Sub(*at)
	}
	if wait := l.tipAt.Add(th.Waits.tip()).Sub(gtx.Now); wait > 0 { // shown after a rest, so it does not flicker
		gtx.Execute(op.InvalidateCmd{At: l.tipAt.Add(th.Waits.tip())})
		return
	}
	l.tipSeen = true
	macro := op.Record(gtx.Ops)
	rec := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(tipWide), gtx.Dp(tipHigh))}
	card := func(gtx layout.Context) layout.Dimensions { return th.tipCard(gtx, title) }
	td := l.tipGlide.draw(g, th, func(size image.Point) image.Point { return l.tipOrg.Add(th.tipAt(gtx, d.Size, size, keys, end, up)) }, card,
		func(gtx layout.Context) layout.Dimensions { return Appear(gtx, l.tipAt.Add(th.Waits.tip()), card) })
	tip := rec.Stop()
	put := th.tipAt(gtx, d.Size, td.Size, keys, end, up)
	box := image.Rectangle{Max: td.Size}.Add(put)
	l.tipBox = box.Add(l.tipOrg).Inset(-gtx.Dp(SpaceXS))
	func() {
		defer op.Offset(put).Push(gtx.Ops).Pop()
		if c != nil && l.tipPlace != TipPointer { // the pointer can be on it, and not on what is under it
			area := clip.Rect{Max: td.Size}.Push(gtx.Ops)
			event.Op(gtx.Ops, &l.tipBox)
			area.Pop()
		}
		tip.Add(gtx.Ops)
	}()
	op.Defer(gtx.Ops, macro.Stop())
}

// tipAt is where a title of size goes, from its control.
func (th *Theme) tipAt(gtx layout.Context, control, size image.Point, keys, end, up bool) image.Point {
	place := th.l.tipPlace
	if place == TipUnder && th.l.bar.upright {
		place = TipRight
	}
	gap := gtx.Dp(SpaceXS)
	switch place {
	case TipLeft, TipRight:
		p := Popover{Side: PopoverLeft, Align: layout.Middle, size: control, org: th.l.tipOrg, placed: true}
		if place == TipRight {
			p.Side = PopoverRight
		}
		return p.beside(gtx, th, size, gap)
	case TipPointer:
		if keys {
			break
		}
		at := th.l.ptr.Sub(th.l.tipOrg)
		x, y := th.place(gtx, th.l.tipOrg, at.X+gtx.Dp(tipFromX), at.Y+gtx.Dp(tipFromY), at.Y-size.Y-gap, size)
		return image.Pt(x, y)
	case TipOver:
		up = true
	}
	x := 0
	if end {
		x = control.X - size.X
	}
	y, flipY := control.Y+gap, -size.Y-gap
	if up {
		y, flipY = flipY, y
	}
	x, y = th.place(gtx, th.l.tipOrg, x, y, flipY, size)
	return image.Pt(x, y)
}

func (th *Theme) tipCard(gtx layout.Context, title string) layout.Dimensions {
	return th.popup(gtx, func(gtx layout.Context) layout.Dimensions {
		if card, ok := strings.CutPrefix(title, "\x01"); ok { // a hover card: a bold head over dim lines
			head, rest, _ := strings.Cut(card, "\n")
			return layout.UniformInset(SpaceSNudge).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(th.Strong(Body, th.Fg1, head).Layout),
					layout.Rigid(layout.Spacer{Height: SpaceXS}.Layout),
					layout.Rigid(th.Text(Caption, th.Fg2, rest).Layout))
			})
		}
		return layout.Inset{Top: SpaceXXS, Bottom: SpaceXXS, Left: SpaceXS, Right: SpaceXS}.Layout(gtx, th.Text(Caption, th.Fg1, title).Layout)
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
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon18, th.Fg2) }),
				layout.Rigid(layout.Spacer{Width: SpaceMNudge}.Layout),
				layout.Flexed(1, th.Line(Body, th.Fg1, label).Layout),
				layout.Rigid(th.Line(Caption, th.Fg3, end).Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !alert {
						return layout.Dimensions{}
					}
					s := gtx.Dp(smallDot)
					defer op.Offset(image.Pt(gtx.Dp(SpaceSNudge), 0)).Push(gtx.Ops).Pop()
					Fill(gtx, image.Pt(s, s), smallDot/2, th.Danger)
					return layout.Dimensions{Size: image.Pt(s+gtx.Dp(SpaceSNudge), s)}
				}),
			)
		})
	})
}

// Row is one line of a list you pick from: RowHeight high and as wide as
// the list, with a soft fill when hovered and a stronger one when picked.
func (th *Theme) Row(gtx layout.Context, hovered, picked bool, w layout.Widget) layout.Dimensions {
	h, pad := gtx.Dp(RowHeight), gtx.Dp(SpaceM)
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
	return Panel(gtx, bg, color.NRGBA{}, pill, layout.Inset{Top: SpaceXXS, Bottom: SpaceXXS, Left: SpaceS, Right: SpaceS}, th.Label(Caption, fg, label).Layout)
}

// Switch is an on and off toggle. In a disabled gtx it is dim.
func (th *Theme) Switch(gtx layout.Context, c *widget.Clickable, on bool) layout.Dimensions {
	if th.l.fixed {
		return th.asFixed(gtx, c, pill, func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, c, on) })
	}
	defer th.dim(gtx)()
	return th.press(gtx, c, semantic.Switch, "", pill, func(gtx layout.Context) layout.Dimensions {
		semantic.SelectedOp(on).Add(gtx.Ops)
		size, knob, gap := image.Pt(gtx.Dp(switchWide), gtx.Dp(switchHigh)), image.Pt(gtx.Dp(knobLong), gtx.Dp(knobHigh)), gtx.Dp((switchHigh-knobHigh)/2)
		track, x := th.Pressed, gap
		if on {
			track, x = th.onFill(), size.X-knob.X-gap
		}
		Fill(gtx, size, pill, track)
		defer op.Offset(image.Pt(x, gap)).Push(gtx.Ops).Pop()
		th.knob(gtx, knob)
		return layout.Dimensions{Size: size}
	})
}

// knob is the white handle of a switch or a slider.
func (th *Theme) knob(gtx layout.Context, size image.Point) {
	th.Shadow(gtx, size, knobHigh/2, knobShadow)
	Fill(gtx, size, knobHigh/2, white)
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
	strokeArc(gtx, px, 0, 0, 2*math.Pi, th.Stroke2)
	t := float64(gtx.Now.UnixMilli()%1000) / 1000
	strokeArc(gtx, px, 0, 2*math.Pi*t, math.Pi/2, th.BrandFg)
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
	return th.ring(gtx, size, 0, frac, c)
}

// RingOf is a RingIn around something, such as the time that is left: w is in the
// middle of it. It has room for a number and a word. A longer text, such as a name,
// goes under the ring. thick is how wide its line is.
func (th *Theme) RingOf(gtx layout.Context, size, thick unit.Dp, frac float32, c color.NRGBA, w layout.Widget) layout.Dimensions {
	d := th.ring(gtx, size, thick, frac, c)
	in := max(d.Size.X-2*gtx.Dp(thick), 0)
	defer op.Offset(d.Size.Sub(image.Pt(in, in)).Div(2)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(in, in))
	layout.Center.Layout(gtx, w)
	return d
}

func (th *Theme) ring(gtx layout.Context, size, thick unit.Dp, frac float32, c color.NRGBA) layout.Dimensions {
	px, w := gtx.Dp(size), float32(gtx.Dp(thick))
	strokeArc(gtx, px, w, 0, 2*math.Pi, th.Stroke1)
	if frac > 0 {
		strokeArc(gtx, px, w, -math.Pi/2, 2*math.Pi*float64(min(frac, 1)), c)
	}
	return layout.Dimensions{Size: image.Pt(px, px)}
}

// strokeArc strokes part of a circle px wide, from an angle on, clockwise. Its
// line is w wide, or an eighth of the circle when 0.
func strokeArc(gtx layout.Context, px int, w float32, from, span float64, c color.NRGBA) {
	d := float32(px)
	if w == 0 {
		w = d / 8
	}
	r := d/2 - w/2
	mid := f32.Pt(d/2, d/2)
	sin, cos := math.Sincos(from)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(mid.Add(f32.Pt(r*float32(cos), r*float32(sin))))
	p.ArcTo(mid, mid, float32(span))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: w}.Op())
}

// Segmented is a small switch between a few views, ControlHeight high: a
// tinted track around its choices, the picked one a raised card. tips
// are the hover titles, nil for none. The arrow keys pick the next one. With too
// little room for all labels they share it, as in SegmentedFill. In a disabled
// gtx it is dim.
func (th *Theme) Segmented(gtx layout.Context, bs []*widget.Clickable, labels, tips []string, picked int) layout.Dimensions {
	if th.l.fixed && len(bs) > 0 {
		bs[0].SkipTab = false
		return th.asFixed(gtx, bs[0], RadiusC, func(gtx layout.Context) layout.Dimensions { return th.Segmented(gtx, bs, labels, tips, picked) })
	}
	needs := gtx.Dp(2 * SpaceXXS)
	for _, l := range labels {
		needs += widthOf(wideOf(gtx), th.Label(List, th.Fg1, l).Layout) + gtx.Dp(2*SpaceM)
	}
	if needs > gtx.Constraints.Max.X { // else the last ones would get nothing
		return th.SegmentedFill(gtx, bs, labels, tips, picked)
	}
	defer th.dim(gtx)()
	th.Arrows(gtx, bs, picked, picked >= 0)
	gtx.Constraints.Min = image.Point{}
	kids := make([]layout.FlexChild, len(bs))
	for i, b := range bs {
		kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d := th.segment(gtx, b, labels[i], i == picked, false)
			if i < len(tips) {
				th.TipFor(gtx, b, d, tips[i], false)
			}
			return d
		})
	}
	return th.shell(gtx, th.Control, func(bg color.NRGBA) layout.Dimensions {
		return Panel(gtx, bg, transparent, RadiusC, layout.UniformInset(SpaceXXS), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
		})
	})
}
