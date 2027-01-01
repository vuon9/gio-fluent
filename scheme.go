package rime

import (
	"image/color"
	"math"
)

// Scheme is the colors of a whole app: its accent, the glass, the text, and the
// light behind the glass, by day and by night. Schemes has some that are ready,
// and an app can make its own.
type Scheme struct {
	Name  string
	About string // what it is like, in a few words
	Kind  string // of Schemes, one of SchemeKinds

	Day, Night Shades
}

// Shades is a Scheme in the light or in the dark theme. Only the hues are up to
// you: SetScheme makes what is written in the accent, and the quieter text,
// strong enough to read on Glass.
type Shades struct {
	Accent color.NRGBA    // the main button, and what is on
	Glass  color.NRGBA    // of the panes: almost white by day, almost black by night
	Text   color.NRGBA    // the strongest text
	Room   color.NRGBA    // behind the glass
	Lights [4]color.NRGBA // in the room: at the left and the right of its top, then at the right and the left of its bottom
}

// The kinds of Schemes.
const (
	SchemeMood    = "Moods"
	SchemeCulture = "Places and crafts"
	SchemeFamous  = "Famous themes"
	SchemePop     = "Pop culture"
)

// SchemeKinds are the kinds in the order of Schemes.
var SchemeKinds = []string{SchemeMood, SchemeCulture, SchemeFamous, SchemePop}

func shades(accent, glass, text, room, l0, l1, l2, l3 uint32) Shades {
	return Shades{rgb(accent), rgb(glass), rgb(text), rgb(room), [4]color.NRGBA{rgb(l0), rgb(l1), rgb(l2), rgb(l3)}}
}

// The schemes that are ready. Those of SchemeFamous take their colors from the
// themes of that name, with the accent darker where white is written on it.
var (
	SchemeCalm = Scheme{"Calm", "Still water in the morning mist", SchemeMood,
		shades(0x2c7472, 0xf3f8f7, 0x17282a, 0xdcebe8, 0xa6d8cd, 0xb7d6ea, 0xc6e4cd, 0x9fcbd4),
		shades(0x5cc0b6, 0x14201f, 0xe6f1ef, 0x0e1a1b, 0x1f5a56, 0x24506a, 0x1d5446, 0x17404d)}
	SchemeFocus = Scheme{"Focus", "One lamp on a gray desk", SchemeMood,
		shades(0x3a3936, 0xf7f6f4, 0x1d1c1a, 0xe2e0dc, 0xd3d0ca, 0xf6d99f, 0xd8d7d5, 0xcbc8c2),
		shades(0xf0b04a, 0x191918, 0xf1efea, 0x111110, 0x2c2b29, 0x7d5519, 0x262625, 0x1c1c1b)}
	SchemeCozy = Scheme{"Cozy", "Cocoa by the fire", SchemeMood,
		shades(0x94492d, 0xfbf5ee, 0x33231b, 0xeeddca, 0xf0bf96, 0xe9b3a0, 0xf4d5a4, 0xd6b89f),
		shades(0xe08c62, 0x231815, 0xf5e9df, 0x170f0c, 0x84401f, 0x5f2c22, 0x744a21, 0x3e241a)}
	SchemeJoyful = Scheme{"Joyful", "A fruit stand in July", SchemeMood,
		shades(0x47750f, 0xfffaf3, 0x2b1d1a, 0xffe6cc, 0xffb861, 0xff9a9f, 0xaee67f, 0xffdd63),
		shades(0xb5dc4c, 0x211714, 0xfff2e8, 0x1a100c, 0x964a10, 0x8f2b3c, 0x466f18, 0x856410)}
	SchemeDreamy = Scheme{"Dreamy", "The sky just before sunrise", SchemeMood,
		shades(0x7553b5, 0xf9f6fd, 0x2a2338, 0xe7ddf5, 0xc4acf5, 0xfcc6c6, 0xfddab3, 0xb1c9f9),
		shades(0xb79cf2, 0x1b1729, 0xefeafb, 0x120f1f, 0x4e3c98, 0x84426f, 0x86504a, 0x284488)}

	SchemeHoiAn = Scheme{"Hoi An", "Silk lanterns over the river, Vietnam", SchemeCulture,
		shades(0xb3321f, 0xfdf8e8, 0x2e1d14, 0xf7e2a6, 0xf6c750, 0xf09a72, 0x98cdbd, 0xf3d684),
		shades(0xf7bb3f, 0x1f1512, 0xfbf0dc, 0x140c0a, 0xa03412, 0xa16a07, 0x14564f, 0x8a1f1a)}
	SchemeKyoto = Scheme{"Kyoto", "Indigo cloth and matcha, Japan", SchemeCulture,
		shades(0x2f4b7c, 0xf8f8f2, 0x1b2333, 0xe4e8db, 0xbdd0a6, 0xa9bbdc, 0xd1dcb8, 0xbcc6dd),
		shades(0xa9c46c, 0x141b2b, 0xebeee6, 0x0d1320, 0x233c75, 0x1b2f5e, 0x455c2a, 0x1d3658)}
	SchemeJaipur = Scheme{"Jaipur", "The pink city and its marigolds, India", SchemeCulture,
		shades(0xb02a5c, 0xfdf4f0, 0x3a1a24, 0xf7d3c7, 0xf49c80, 0xf6a7b8, 0xfbc85c, 0xeeab90),
		shades(0xf0799f, 0x2a141d, 0xfdebe6, 0x1b0c13, 0x963052, 0xab4e27, 0x966012, 0x5f1e4d)}
	SchemeMarrakech = Scheme{"Marrakech", "A blue garden and sun-baked clay, Morocco", SchemeCulture,
		shades(0x3340c4, 0xfcf7ef, 0x1f1d33, 0xefd8bd, 0xe6ab7a, 0x9ba8f3, 0xf3cf8a, 0xd9987a),
		shades(0x8b97ff, 0x171833, 0xf0eefb, 0x0e0f24, 0x2c38b4, 0x222f8a, 0x94502b, 0x653e20)}
	SchemeOaxaca = Scheme{"Oaxaca", "Marigold petals and cut paper, Mexico", SchemeCulture,
		shades(0x0c6f6b, 0xfff8ec, 0x2c1a33, 0xffdfa6, 0xffa42e, 0xf47ab8, 0x7bd6c8, 0xffcb52),
		shades(0xff9432, 0x1e1328, 0xfdf1e6, 0x140b1c, 0xb04200, 0x96176c, 0x0f6662, 0x5f1f80)}

	SchemeNord = Scheme{"Nord", "Arctic ice and northern lights", SchemeFamous,
		shades(0x4c6e99, 0xeceff4, 0x2e3440, 0xd8dee9, 0x88c0d0, 0x81a1c1, 0xb48ead, 0x8fbcbb),
		shades(0x88c0d0, 0x2e3440, 0xeceff4, 0x272c36, 0x3f5676, 0x426160, 0x5b4b5e, 0x3b4252)}
	SchemeDracula = Scheme{"Dracula", "Purple and pink after dark", SchemeFamous,
		shades(0x644ac9, 0xfffbeb, 0x1f1f1f, 0xefe9d2, 0xcfcfde, 0xf0b3cc, 0xc9bdf5, 0xc3dfbd),
		shades(0xbd93f9, 0x282a36, 0xf8f8f2, 0x21222c, 0x4b4390, 0x8a3f6c, 0x5b4680, 0x2f5566)}
	SchemeSolarized = Scheme{"Solarized", "Sixteen colors, measured for the eyes", SchemeFamous,
		shades(0x1d6fa9, 0xfdf6e3, 0x073642, 0xeee8d5, 0xf0d98f, 0xabd3ee, 0xa8dcd5, 0xf2c0a8),
		shades(0x2aa198, 0x002b36, 0xeee8d5, 0x001f27, 0x14567f, 0x1a625c, 0x5f4c0a, 0x073642)}
	SchemeCatppuccin = Scheme{"Catppuccin", "Pastels in a cup of milk", SchemeFamous,
		shades(0x8839ef, 0xeff1f5, 0x4c4f69, 0xdce0e8, 0xc9b1f5, 0xf3bfe2, 0xf9cdaf, 0xafc8f8),
		shades(0xcba6f7, 0x1e1e2e, 0xcdd6f4, 0x11111b, 0x544a80, 0x3f5688, 0x7a5a5c, 0x3b6662)}

	SchemeSynthwave = Scheme{"Synthwave", "A neon sun over the grid, 1984", SchemePop,
		shades(0xc2257f, 0xfdf3fb, 0x2c1440, 0xf8cbe9, 0xf695d2, 0xb8a3fc, 0xffbe87, 0x95d6f8),
		shades(0xff5fae, 0x1f1238, 0xfbeaff, 0x150a2b, 0x7f22ac, 0xb62a72, 0xb8561c, 0x1c52b0)}
	SchemeHandheld = Scheme{"Handheld", "Four shades of green, and one more level", SchemePop,
		shades(0x306230, 0xeef3d6, 0x0f380f, 0xc8d67e, 0xb2ca3c, 0xc9da70, 0x9bbc0f, 0xd3df94),
		shades(0x9bbc0f, 0x0f1f0f, 0xe0ebae, 0x0a160a, 0x306230, 0x1f4e1f, 0x5b7a12, 0x173c17)}
	SchemeDesertPlanet = Scheme{"Desert Planet", "Spice in the wind, and very blue eyes", SchemePop,
		shades(0x1d5a94, 0xfaf1e1, 0x33241a, 0xebcb98, 0xe8ae5e, 0xf1c88b, 0xd68f54, 0xc2d2da),
		shades(0x62b0f5, 0x261b12, 0xf7e8d2, 0x180f08, 0xa35215, 0x633e1c, 0x28506f, 0x823e12)}
	SchemeGrandHotel = Scheme{"Grand Hotel", "Pink pastry boxes with a blue ribbon", SchemePop,
		shades(0x2c6b8f, 0xfff3f4, 0x3d1f33, 0xf8c3cd, 0xf69aae, 0xdfb4ec, 0xfbcf9f, 0xa6d3e2),
		shades(0xf7a8bd, 0x2b1824, 0xfde9ec, 0x1d0f18, 0x983e60, 0x623e90, 0xa36535, 0x2d6277)}
)

// Schemes are all that are ready, those of a kind next to each other.
var Schemes = []Scheme{
	SchemeCalm, SchemeFocus, SchemeCozy, SchemeJoyful, SchemeDreamy,
	SchemeHoiAn, SchemeKyoto, SchemeJaipur, SchemeMarrakech, SchemeOaxaca,
	SchemeNord, SchemeDracula, SchemeSolarized, SchemeCatppuccin,
	SchemeSynthwave, SchemeHandheld, SchemeDesertPlanet, SchemeGrandHotel,
}

// SetScheme gives the theme the colors of s, for the dark or the light it is
// in: the accent, the glass, the text, and what is behind the glass. SetRoom
// and Accent change these on their own after it, and SetOpacity comes after it
// too.
func (th *Theme) SetScheme(s Scheme) {
	c := s.Day
	if th.Dark {
		c = s.Night
	}
	g := c.Glass
	th.Fg1 = c.Text
	th.Fg2 = readable(mix(c.Text, g, 38), c.Text, g)
	th.Fg3 = readable(mix(c.Text, g, 66), c.Text, g)
	th.Disabled = mix(c.Text, g, 145)

	th.Accent = Accent{Brand: c.Accent, BrandHover: mix(c.Accent, black, 38), OnBrand: white, BrandFg: readable(c.Accent, c.Text, g),
		BrandBg: mix(g, c.Accent, 34), Select: mix(g, c.Accent, 76), Bubble: mix(g, c.Accent, 46)}
	if contrast(white, c.Accent) < readContrast {
		th.OnBrand, th.BrandHover = black, mix(c.Accent, white, 60)
	}

	raised, low := mix(g, white, 150), mix(g, black, 8)
	if th.Dark {
		raised, low = mix(g, white, 16), mix(g, black, 60)
	}
	th.Danger, th.Warning = readable(th.Danger, c.Text, raised), readable(th.Warning, c.Text, raised)
	th.Nav, th.Pane, th.Page, th.Frosted = low, alpha(g, th.tints[1]), alpha(g, th.tints[3]), alpha(raised, th.tints[2])
	th.Haze, th.Veil = alpha(low, th.tints[0]), alpha(low, th.Veil.A)
	th.DangerBg.A, th.WarnBg.A = th.DangerBg.A*3/5, th.WarnBg.A*3/5 // the glass has a color of its own under them
	th.mat.Fg, th.mat.ContrastBg = th.Fg1, th.Brand

	th.Room = roomScheme
	th.room = paintRoom(c.Room, c.Lights[:], schemeLights[:])
}

// readContrast is the least contrast of small text, by WCAG, and glassContrast
// that on a pane's own color, with some to spare for the light that comes through.
const (
	readContrast  = 4.5
	glassContrast = 5.8
)

// readable is c, or as much nearer to text as it takes to read it on glass.
func readable(c, text, glass color.NRGBA) color.NRGBA {
	for by := range 256 {
		if m := mix(c, text, uint8(by)); contrast(m, glass) >= glassContrast {
			return m
		}
	}
	return text
}

// contrast is that of a and b by WCAG, 1 to 21.
func contrast(a, b color.NRGBA) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

func luminance(c color.NRGBA) float64 {
	return .2126*linear[c.R] + .7152*linear[c.G] + .0722*linear[c.B]
}

// linear is how bright each number of a color is, worked out once: a field asks
// for the contrast of its hint in every frame.
var linear = func() (all [256]float64) {
	for v := range all {
		f := float64(v) / 255
		if f <= .04045 {
			all[v] = f / 12.92
		} else {
			all[v] = math.Pow((f+.055)/1.055, 2.4)
		}
	}
	return all
}()
