package rime

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// bareText is s in small letters with no accents, to compare: "Đà Nẵng" is
// "da nang".
func bareText(s string) string {
	s = strings.ToLower(s)
	if strings.IndexFunc(s, func(r rune) bool { return r >= utf8.RuneSelf }) < 0 {
		return s
	}
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r):
			return -1
		case r == 'đ': // a letter of its own, and not one with an accent
			return 'd'
		}
		return r
	}, norm.NFD.String(s))
}

// has says whether every word that is typed is in the item's name or its hint.
func (it MenuItem) has(typed string) bool { return it.fits(typed, false) > 0 }

// starts says whether typed, in bareText, starts its name or one of its Words.
func (it MenuItem) starts(typed string) bool {
	return strings.HasPrefix(bareText(it.Label), typed) || strings.Contains(" "+bareText(it.Words), " "+typed)
}

// fits is how well what is typed fits the item, or 0 when it does not. Each
// word has to be in its name, its hint or its Words. With fuzzy, it is enough when the
// letters of a word are in the name in that order, as in "hni" for Hanoi.
func (it MenuItem) fits(typed string, fuzzy bool) int {
	name, hint, sum := bareText(it.Label), bareText(it.Hint+" "+it.Words), 1
	for _, word := range strings.Fields(bareText(typed)) {
		fit := 0
		switch i := strings.Index(name, word); {
		case i == 0:
			fit = 400
		case i > 0 && name[i-1] == ' ':
			fit = 300
		case i > 0:
			fit = 250
		case strings.Contains(hint, word):
			fit = 200
		case fuzzy:
			fit = spread(name, word)
		}
		if fit == 0 {
			return 0
		}
		sum += fit
	}
	return sum
}

// spread is how well the letters of word fit in name, 1 to 150, when they are
// there in that order, and else 0. Letters that are close together fit better,
// and so do those at the start of a word.
func spread(name, word string) int {
	letters, want, best := []rune(name), []rune(word), 0
	for from := range letters {
		if letters[from] != want[0] {
			continue
		}
		fit, n := 100, 0
		for i := from; i < len(letters) && n < len(want); i++ {
			switch {
			case letters[i] != want[n]:
				fit -= 5 // one that is skipped
				continue
			case i == 0 || letters[i-1] == ' ':
				fit += 10
			}
			n++
		}
		if n == len(want) {
			best = max(best, min(max(fit, 1), 150))
		}
	}
	return best
}
