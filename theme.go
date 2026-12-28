// Package fluent is the Fluent 2 look drawn on Gio: the color, type and
// shape tokens of Microsoft's design system, and the few controls the app
// uses, on top of Gio's widget state.
package fluent

import (
	"image/color"
	"math"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// Theme is one color scheme of the Fluent 2 tokens (named as in Fluent's
// colorNeutralBackground1 and so on), with the shaper and fonts.
type Theme struct {
	Room   Room
	Thin   bool // thin lines between the panes, not glass borders
	Dark   bool
	Shaper *text.Shaper
	Face   font.Font // the system font
	Mono   font.Font
	mat    *material.Theme // only for the text box

	Bg1, Bg2, Bg3, Bg4      color.NRGBA // neutral tints over a pane, page to deepest
	Nav                     color.NRGBA // the navigation pane
	Hover, Pressed, Picked  color.NRGBA // subtle backgrounds of list rows and buttons
	Fg1, Fg2, Fg3, Disabled color.NRGBA
	Stroke1, Stroke2        color.NRGBA
	Accent
	Danger, DangerBg       color.NRGBA
	Success, Warning, Info color.NRGBA
	WarnBg                 color.NRGBA // behind Warning text, for what waits for you
	Lit                    color.NRGBA // behind the code the app points at

	Haze          color.NRGBA // over the blurred desktop
	Pane, Frosted color.NRGBA // the tint of a clear pane, and of a frosted one
	Page          color.NRGBA // behind what you read, over the room
	Veil          color.NRGBA // over a pane not in use
	Edge          color.NRGBA // around a pane
	tints         [4]uint8    // how solid Haze, Pane, Frosted and Page are at DefaultOpacity

	// Back is the tag the keys go back to when a popup closes, such as
	// the chat box.
	Back    any
	l       layer // the popup layer
	room    paint.ImageOp
	shadows map[shadowKey]*shadow
}

// Accent is an app's own color, in the shades a light or a dark theme needs.
type Accent struct {
	Brand, BrandHover color.NRGBA // accent fills
	BrandFg, OnBrand  color.NRGBA // accent text, text on an accent fill
	BrandBg           color.NRGBA // a light tint of the accent
	Select            color.NRGBA // selected text
	Bubble            color.NRGBA // your messages
}

// Type sizes of the Fluent type ramp.
const (
	Caption  unit.Sp = 12
	List     unit.Sp = 13 // the rows of a list you pick from
	Body     unit.Sp = 14
	Subtitle unit.Sp = 16
	Title    unit.Sp = 20
)

// tint is c, white or black, clear enough to look percent strong over the
// theme's pane color: screens blend by eye, but Gio blends light itself,
// where the same alpha of white is far stronger on dark and black weaker
// on light.
func tint(c color.NRGBA, percent float64) color.NRGBA {
	light := func(v float64) float64 { return math.Pow(v/255, 2.2) }
	bg, on := 32.0, float64(c.R)
	if on == 0 {
		bg = 240
	}
	want := light(bg + (on-bg)*percent/100)
	return alpha(c, uint8(math.Round(255*(want-light(bg))/(light(on)-light(bg)))))
}

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

// NewShaper loads the system fonts, with the Go fonts as the fallback.
func NewShaper() *text.Shaper { return text.NewShaper(text.WithCollection(gofont.Collection())) }

// The fonts the theme starts with: the Mac's own first, as Fluent's Mac
// apps use; Segoe UI and Inter where it is not there.
const (
	SystemFace = "SF Pro Text, .AppleSystemUIFont, System Font, Segoe UI, Inter, Helvetica Neue, sans-serif"
	SystemMono = "SF Mono, Menlo, Cascadia Mono, DejaVu Sans Mono, monospace"
)

// SetFonts sets the typeface lists of text and of code.
func (th *Theme) SetFonts(face, mono string) {
	th.Face.Typeface, th.Mono.Typeface, th.mat.Face = font.Typeface(face), font.Typeface(mono), font.Typeface(face)
}

// New is the light or dark theme, with the accent for it.
func New(dark bool, shaper *text.Shaper, accent Accent) *Theme {
	th := &Theme{Dark: dark, Shaper: shaper, Accent: accent,
		Face: font.Font{Typeface: SystemFace},
		Mono: font.Font{Typeface: SystemMono},
	}
	if dark {
		th.Bg1, th.Bg2, th.Bg3, th.Bg4 = alpha(black, 70), tint(white, 4), alpha(black, 80), tint(white, 9)
		th.Nav = rgb(0x212523)
		th.Hover, th.Pressed, th.Picked = tint(white, 6), tint(white, 10), tint(white, 12)
		th.Fg1, th.Fg2, th.Fg3, th.Disabled = rgb(0xf1f3f2), rgb(0xcfd4d1), rgb(0xb0b7b3), rgb(0x5c625f)
		th.Stroke1, th.Stroke2 = rgb(0x4b504d), tint(white, 11)
		th.Danger, th.DangerBg, th.Success, th.Info = rgb(0xff8a8f), alpha(rgb(0xf0404a), 50), rgb(0x6ad596), rgb(0x7ab8f5)
		th.Warning, th.WarnBg = rgb(0xffb070), alpha(rgb(0xf08a30), 50)
		th.Haze, th.Pane, th.Frosted = alpha(rgb(0x121214), 140), alpha(rgb(0x1b1c1f), 160), alpha(rgb(0x26272b), 160)
		th.Page, th.Veil = alpha(rgb(0x121315), 175), alpha(rgb(0x121315), 100)
		th.Edge = tint(white, 7)
		th.Lit = rgb(0x665212)
	} else {
		th.Bg1, th.Bg2, th.Bg3, th.Bg4 = alpha(white, 190), tint(black, 1.5), tint(black, 3), tint(black, 6)
		th.Nav = rgb(0xecefed)
		th.Hover, th.Pressed, th.Picked = tint(black, 5), tint(black, 11), tint(black, 9)
		th.Fg1, th.Fg2, th.Fg3, th.Disabled = rgb(0x1c1f1d), rgb(0x4a504d), rgb(0x525855), rgb(0xb4bab7)
		th.Stroke1, th.Stroke2 = rgb(0xcfd4d1), tint(black, 10)
		th.Danger, th.DangerBg, th.Success, th.Info = rgb(0xb4232c), alpha(rgb(0xd8303a), 34), rgb(0x0e7a43), rgb(0x0f6cbd)
		th.Warning, th.WarnBg = rgb(0xa34a00), alpha(rgb(0xe07b1a), 40)
		th.Haze, th.Pane, th.Frosted = alpha(white, 80), alpha(white, 135), alpha(white, 150)
		th.Page, th.Veil = alpha(white, 180), alpha(rgb(0xf0f1f5), 90)
		th.Edge = tint(black, 4)
		th.Lit = rgb(0xffdf6b)
	}
	th.tints = [4]uint8{th.Haze.A, th.Pane.A, th.Frosted.A, th.Page.A}
	th.mat = material.NewTheme()
	th.mat.Shaper, th.mat.Face, th.mat.TextSize = shaper, th.Face.Typeface, Body
	th.mat.Fg, th.mat.Bg, th.mat.ContrastBg = th.Fg1, th.Bg1, th.Brand
	return th
}
