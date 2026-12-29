package rime

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
)

// Hex is c as people write it: #3A63D8, with two more digits when it is see-through.
func Hex(c color.NRGBA) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// ParseHex reads a color of 3, 4, 6 or 8 digits, with or without the #.
func ParseHex(s string) (color.NRGBA, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 || len(s) == 4 {
		var twice strings.Builder
		for _, r := range s {
			twice.WriteString(string(r) + string(r))
		}
		s = twice.String()
	}
	if len(s) == 6 {
		s += "FF"
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil || len(s) != 8 {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}, true
}

// hsb is a color by its hue, 0 to 360, and its saturation and brightness, 0
// to 1. Unlike red, green and blue it knows the hue of a gray.
type hsb struct{ h, s, b float64 }

func (c hsb) rgb() color.NRGBA {
	part := func(n float64) uint8 { // red, green and blue are a third of the circle apart
		k := math.Mod(n+c.h/60, 6)
		return uint8(math.Round(255 * c.b * (1 - c.s*max(0, min(k, 4-k, 1)))))
	}
	return color.NRGBA{R: part(5), G: part(3), B: part(1), A: 255}
}

// to is c in hsb. What it does not say, the hue of a gray and the saturation
// of black, stays as it was.
func (was hsb) to(c color.NRGBA) hsb {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi := max(r, g, b)
	d := hi - min(r, g, b)
	switch {
	case hi == 0:
		return hsb{was.h, was.s, 0}
	case d == 0:
		return hsb{was.h, 0, hi}
	}
	var h float64
	switch hi {
	case r:
		h = (g - b) / d
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return hsb{math.Mod(h*60+360, 360), d / hi, hi}
}

// hsl is c's saturation and lightness as CSS counts them.
func (c hsb) hsl() (s, l float64) {
	l = c.b * (1 - c.s/2)
	if m := min(l, 1-l); m > 0 {
		s = (c.b - l) / m
	}
	return s, l
}

func fromHSL(h, s, l float64) hsb {
	b := l + s*min(l, 1-l)
	if b == 0 {
		return hsb{h, s, 0}
	}
	return hsb{h, 2 * (1 - l/b), b}
}
