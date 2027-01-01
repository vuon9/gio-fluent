// Package rime is a set of desktop controls drawn on Gio, on top of its
// widget state. Tokens and icons are named as in Microsoft's Fluent 2; the
// controls look and act like those of macOS, on panes of frosted glass.
package rime

import (
	"image/color"
	"math"
	"time"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/op/paint"
	"gioui.org/text"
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
	Control                 color.NRGBA // the fill of a button or a field that opens
	Fg1, Fg2, Fg3, Disabled color.NRGBA
	Stroke1, Stroke2        color.NRGBA
	Accent
	Danger, DangerBg       color.NRGBA
	Success, Warning, Info color.NRGBA
	WarnBg                 color.NRGBA // behind Warning text, for what waits for you
	Lit                    color.NRGBA // behind the code the app points at
	CodeColors             CodeColors  // of what Code shows: rime's own, until SetCodeTheme or the app sets others

	Haze          color.NRGBA // over the blurred desktop
	Pane, Frosted color.NRGBA // the tint of a clear pane, and of a frosted one
	Page          color.NRGBA // behind what you read, over the room
	Veil          color.NRGBA // over a pane not in use
	Edge          color.NRGBA // around a pane
	// Window is the color of a see-through window that the app colors itself, where
	// its controls lie on that and on no pane of rime: as it looks over white in the
	// dark theme, and over black in the light one. It makes hints that can be read
	// there, and keeps what is off from getting too faint. Leave it empty in an
	// opaque window, and with Backdrop.
	Window color.NRGBA
	tints  [4]uint8 // how solid Haze, Pane, Frosted and Page are at DefaultOpacity

	FirstDay time.Weekday // of a week in a calendar, Monday unless set
	AmPm     bool         // times are in 12 hours with AM and PM, not in 24

	Waits Waits // how long the pointer rests until something opens
	// NoLoop makes the arrow keys stop at the first and the last control of a
	// Toolbar, a Menubar, a row of tabs or a few to choose from. Else they go around.
	NoLoop bool
	Glide  bool // a card that opens in place of another one glides there from it: the titles of controls, popovers under the pointer, and the menus of a Menubar

	// Back is the tag the keys go to when a popup closes, such as the chat
	// box. With nil they go back to what had them before.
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

// NewAccent is the accent made of one color, which white text is read on.
func NewAccent(c color.NRGBA, dark bool) Accent {
	a := Accent{Brand: c, BrandHover: mix(c, black, 38), BrandFg: mix(c, black, 38), OnBrand: white,
		BrandBg: alpha(c, 0x24), Select: alpha(c, 0x60), Bubble: alpha(c, 0x30)}
	if dark {
		a.BrandHover, a.BrandFg = mix(c, white, 31), mix(c, white, 153)
		a.BrandBg, a.Bubble = alpha(c, 0x2c), alpha(c, 0x48)
	}
	return a
}

// NewShaper loads the system fonts, with the Go fonts as the fallback.
func NewShaper() *text.Shaper { return text.NewShaper(text.WithCollection(gofont.Collection())) }

// The fonts the theme starts with: the Mac's own first, as Fluent's Mac
// apps use; Segoe UI and Inter where it is not there.
const (
	SystemFace = "SF Pro Text, .AppleSystemUIFont, System Font, Segoe UI, Inter, Helvetica Neue, sans-serif"
	SystemMono = "SF Mono, .SF NS Mono, Menlo, Cascadia Mono, DejaVu Sans Mono, monospace, JetBrains Mono, Go Mono"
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

		FirstDay: time.Monday,
	}
	if dark {
		th.Bg1, th.Bg2, th.Bg3, th.Bg4 = alpha(black, 105), tint(white, 4), alpha(black, 130), tint(white, 9)
		th.Nav = rgb(0x1e1e22)
		th.Hover, th.Control, th.Picked, th.Pressed = tint(white, 8), tint(white, 13), tint(white, 15), tint(white, 21)
		th.Fg1, th.Fg2, th.Fg3, th.Disabled = rgb(0xf5f5f7), rgb(0xd2d2da), rgb(0xb8b8c2), rgb(0x75757f)
		th.Stroke1, th.Stroke2 = tint(white, 24), tint(white, 10)
		th.Danger, th.DangerBg, th.Success, th.Info = rgb(0xff9a9a), alpha(rgb(0xf0404a), 50), rgb(0x7fdca5), rgb(0x8cc4fa)
		th.Warning, th.WarnBg = rgb(0xffbd82), alpha(rgb(0xf08a30), 50)
		th.Haze, th.Pane, th.Frosted = alpha(rgb(0x121216), 120), alpha(rgb(0x18181e), 222), alpha(rgb(0x26262e), 236)
		th.Page, th.Veil = alpha(rgb(0x18181e), 230), alpha(rgb(0x121216), 100)
		th.Edge = tint(white, 26)
		th.Lit = rgb(0x665212)
		th.CodeColors = CodeColors{CodeComment: rgb(0x9ba4b0), CodeKeyword: rgb(0xff8f87), CodeString: rgb(0xa5d6ff), CodeConstant: rgb(0x86c6ff), CodeFunction: rgb(0xd6b0ff),
			CodeType: rgb(0xffb273), CodeTag: rgb(0x85e294), CodeAdded: rgb(0x85e294), CodeRemoved: rgb(0xffa7a0), CodeBuiltin: rgb(0xffb273)}
	} else {
		th.Bg1, th.Bg2, th.Bg3, th.Bg4 = alpha(white, 160), tint(black, 1.5), tint(black, 3), tint(black, 6)
		th.Nav = rgb(0xf1f1f5)
		th.Hover, th.Control, th.Picked, th.Pressed = tint(black, 5), tint(black, 7.5), tint(black, 10), tint(black, 15)
		th.Fg1, th.Fg2, th.Fg3, th.Disabled = rgb(0x1b1b20), rgb(0x3f404a), rgb(0x50515c), rgb(0x9c9da8)
		th.Stroke1, th.Stroke2 = tint(black, 20), tint(black, 9)
		th.Danger, th.DangerBg, th.Success, th.Info = rgb(0xa81f2a), alpha(rgb(0xd8303a), 34), rgb(0x0b6339), rgb(0x0f5ca8)
		th.Warning, th.WarnBg = rgb(0x8a3e00), alpha(rgb(0xe07b1a), 40)
		th.Haze, th.Pane, th.Frosted = alpha(white, 70), alpha(rgb(0xf7f8fc), 205), alpha(rgb(0xfcfcff), 232)
		th.Page, th.Veil = alpha(rgb(0xfafbfe), 216), alpha(rgb(0xf0f1f5), 90)
		th.Edge = alpha(white, 230)
		th.Lit = rgb(0xffdf6b)
		th.CodeColors = CodeColors{CodeComment: rgb(0x57606a), CodeKeyword: rgb(0xb31d28), CodeString: rgb(0x0a3069), CodeConstant: rgb(0x0550ae), CodeFunction: rgb(0x6f42c1),
			CodeType: rgb(0x8a3e00), CodeTag: rgb(0x116329), CodeAdded: rgb(0x116329), CodeRemoved: rgb(0x9a1c26), CodeBuiltin: rgb(0x8a3e00)}
	}
	th.tints = [4]uint8{th.Haze.A, th.Pane.A, th.Frosted.A, th.Page.A}
	th.mat = material.NewTheme()
	th.mat.Shaper, th.mat.Face = shaper, th.Face.Typeface
	th.mat.Fg, th.mat.Bg, th.mat.ContrastBg = th.Fg1, th.Bg1, th.Brand
	return th
}
