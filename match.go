package rime

import (
	"slices"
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

// starts says whether typed, in bareText, starts its name or one of its Words.
func (it MenuItem) starts(typed string) bool {
	return strings.HasPrefix(bareText(it.Label), typed) || strings.Contains(" "+bareText(it.Words), " "+typed)
}

// best is the items that typed finds, those that fit best first, or all of them
// while nothing is typed. When no item has the words as they are typed, it is those
// with their letters in order, as in "clsc" for Color schemes, and not the ones
// that fit less than half as well as the first.
func best(items []MenuItem, typed string) []int {
	if strings.TrimSpace(typed) == "" {
		all := make([]int, len(items))
		for i := range all {
			all[i] = i
		}
		return all
	}
	for _, fuzzy := range []bool{false, true} {
		var out []int
		fits, top := make([]int, len(items)), 0
		for i, it := range items {
			if !it.Heading {
				fits[i] = it.fits(typed, fuzzy)
				top = max(top, fits[i])
			}
		}
		for i, fit := range fits {
			if fit > 0 && (!fuzzy || 2*fit >= top) {
				out = append(out, i)
			}
		}
		if len(out) > 0 {
			slices.SortStableFunc(out, func(a, b int) int { return fits[b] - fits[a] })
			return out
		}
	}
	return nil
}

// fits is how well what is typed fits the item, or 0 when it does not. Each
// word has to be in its name, its hint or its Words. With fuzzy, it is enough when the
// letters of a word are in the name in that order, as in "hni" for Hanoi.
// One inside others is found by their names too, with one of its own words.
func (it MenuItem) fits(typed string, fuzzy bool) int {
	name, hint, sum := bareText(it.Label), bareText(it.Hint+" "+it.Words), 1
	within, own := bareText(it.within), it.within == ""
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
		own = own || fit > 0
		if fit == 0 && strings.Contains(within, word) {
			fit = 200
		}
		if fit == 0 {
			return 0
		}
		sum += fit
	}
	if !own {
		return 0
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
