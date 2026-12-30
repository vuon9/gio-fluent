package rime

import (
	"strings"
	"testing"
)

func TestPlain(t *testing.T) {
	for s, want := range map[string]string{"Đà Nẵng": "da nang", "HÀ NỘI": "ha noi", "Zürich": "zurich", "main.go": "main.go", "東京": "東京"} {
		if got := bareText(s); got != want {
			t.Errorf("%q: %q, want %q", s, got, want)
		}
	}
}

// What fits best comes first, and groups go by their best item.
func TestFuzzy(t *testing.T) {
	towns := []MenuItem{
		{Label: "Asia", Heading: true}, {Label: "Đà Nẵng", Hint: "Vietnam"}, {Label: "Hanoi", Hint: "Vietnam"}, {Label: "Tokyo", Hint: "Japan"},
		{Label: "Europe", Heading: true}, {Label: "Helsinki", Hint: "Finland"}, {Label: "Hamburg", Hint: "Germany"}, {Label: "Oslo", Hint: "Norway"},
	}
	for _, tt := range []struct {
		typed       string
		words, find string // what it finds as words, and with Fuzzy
	}{
		{"hni", "", "Asia Hanoi Europe Helsinki"},
		{"dnag", "", "Asia Đà Nẵng"},
		{"danang", "", "Asia Đà Nẵng"},
		{"da nang", "Asia Đà Nẵng", "Asia Đà Nẵng"},
		{"đà", "Asia Đà Nẵng", "Asia Đà Nẵng"},
		{"HANOI", "Asia Hanoi", "Asia Hanoi"},
		{"hel", "Europe Helsinki", "Europe Helsinki"},
		{"hmb ger", "", "Europe Hamburg"},
		{"inh", "", ""},
		{"viet", "Asia Đà Nẵng Hanoi", "Asia Đà Nẵng Hanoi"},
		{"ki", "Europe Helsinki", "Europe Helsinki"},
		{"t", "Asia Đà Nẵng Hanoi Tokyo", "Asia Tokyo Đà Nẵng Hanoi"},
		{"o", "Asia Hanoi Tokyo Europe Oslo", "Europe Oslo Asia Hanoi Tokyo"},
		{"", "Asia Đà Nẵng Hanoi Tokyo Europe Helsinki Hamburg Oslo", "Asia Đà Nẵng Hanoi Tokyo Europe Helsinki Hamburg Oslo"},
	} {
		for fuzzy, want := range map[bool]string{false: tt.words, true: tt.find} {
			a := &Autocomplete{Fuzzy: fuzzy}
			a.Editor.SetText(tt.typed)
			var names []string
			found, _ := a.find(towns)
			for _, i := range found {
				names = append(names, towns[i].Label)
			}
			if got := strings.Join(names, " "); got != want {
				t.Errorf("%q, fuzzy %v: %q, want %q", tt.typed, fuzzy, got, want)
			}
		}
	}
}

func BenchmarkFuzzy(b *testing.B) {
	items := make([]MenuItem, 5000)
	for i := range items {
		items[i].Label = "cmd/gallery/a file with some name/" + strings.Repeat("x", i%7) + ".go"
	}
	a := &Autocomplete{Fuzzy: true}
	a.Editor.SetText("glnm")
	for b.Loop() {
		a.find(items)
	}
}
