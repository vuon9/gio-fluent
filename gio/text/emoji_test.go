// SPDX-License-Identifier: Unlicense OR MIT

package text

import (
	"os"
	"testing"

	"github.com/go-text/typesetting/font"
	"golang.org/x/image/math/fixed"

	"gioui.org/font/gofont"
)

func TestEmoji(t *testing.T) {
	if _, err := os.Stat("/System/Library/Fonts/Apple Color Emoji.ttc"); err != nil {
		t.Skip("no macOS emoji")
	}
	s := newShaperImpl(true, gofont.Collection())
	for _, tc := range []struct {
		text  string
		emoji bool
	}{
		{"👋", true},
		{"👋🏽", true},
		{"🇻🇳", true},
		{"👨‍👩‍👧", true},
		{"✅", true},
		{"a", false},
		{"ế", false},
		{"漢", false},
		{"\U000F0000", false}, // no font has it
	} {
		run := s.LayoutRunes(Parameters{PxPerEm: fixed.I(13), MaxWidth: 1000}, []rune(tc.text)).lines[0].runs[0]
		_, _, id := splitGlyphID(run.Glyphs[0].id)
		picture, ok := run.face.GlyphData(id).(font.GlyphBitmap)
		if len(run.Glyphs) != 1 || ok != tc.emoji || ok && (picture.Format != font.PNG || picture.Width != emojiSize) {
			t.Errorf("%s: %d glyphs, the first %T of %d px in format %v", tc.text, len(run.Glyphs), run.face.GlyphData(id), picture.Width, picture.Format)
		}
	}
	if sizes := s.emoji.BitmapSizes(); len(sizes) != 1 {
		t.Errorf("%d sizes of emoji are in memory", len(sizes))
	}
}

// Text without emoji does not load them.
func TestEmojiLater(t *testing.T) {
	s := newShaperImpl(true, gofont.Collection())
	s.LayoutString(Parameters{PxPerEm: fixed.I(13), MaxWidth: 1000}, "Xin chào © → 漢")
	if s.emoji != nil {
		t.Error("it loaded the emoji")
	}
}
