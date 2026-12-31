package rime

import (
	"image/color"
	"os"
	"strings"
	"testing"
)

func TestSetCodeTheme(t *testing.T) {
	navy, mint, gray, white, black := rgb(0x0a3069), rgb(0x9fefc0), rgb(0x505050), rgb(0xf0f0f0), rgb(0x101010)
	both := CodeTheme{Day: CodeColors{CodePlain: black, CodeString: navy}, Night: CodeColors{CodePlain: white, CodeString: mint}}
	day, night := New(false, nil, Accent{}).Fg1, New(true, nil, Accent{}).Fg1
	for _, tt := range []struct {
		name          string
		dark          bool
		theme         CodeTheme
		plain, quoted color.NRGBA
	}{
		{"by night", true, both, white, mint},
		{"by day", false, both, black, navy},
		{"by day, with only a night", false, CodeTheme{Night: both.Night}, day, rgb(0x13723a)},
		{"by night, with only a day", true, CodeTheme{Day: both.Day}, night, rgb(0x6fa3f1)},
		{"by day, with only a night of colored text", false, CodeTheme{Night: CodeColors{CodePlain: mint}}, rgb(0x13723a), day},
		{"hard to read", true, CodeTheme{Night: CodeColors{CodeString: gray}}, night, rgb(0xa2a2a2)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			th := New(tt.dark, nil, Accent{})
			th.SetCodeTheme(tt.theme)
			for k, want := range map[CodeKind]color.NRGBA{CodePlain: tt.plain, CodeString: tt.quoted, CodeKeyword: th.Fg1} {
				if got := th.codeColor(k); got != want {
					t.Errorf("kind %d is %s, want %s", k, Hex(got), Hex(want))
				}
			}
		})
	}
}

// Code in each theme can be read on rime's own glass and on that of each
// scheme, over each light of the room.
func TestCodeThemesAreReadable(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, s := range append([]Scheme{{}}, Schemes...) {
			for _, code := range CodeThemes {
				th, lights := New(dark, nil, Accent{}), []color.NRGBA{New(dark, nil, Accent{}).Nav}
				if s.Name != "" {
					th.SetScheme(s)
					c := s.Day
					if dark {
						c = s.Night
					}
					lights = append(c.Lights[:], c.Room)
				}
				th.SetCodeTheme(code)
				for k := range codeKinds {
					for _, light := range lights {
						if got := contrast(th.codeColor(k), blend(th.Page, light)); got < readContrast {
							t.Errorf("dark %v, %q over %q: kind %d has a contrast of %.2f", dark, code.Name, s.Name, k, got)
						}
					}
				}
			}
		}
	}
}

// The license of each theme asks for its notice.
func TestCodeThemesHaveNotices(t *testing.T) {
	b, err := os.ReadFile("LICENSE-code-themes")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range CodeThemes {
		if !strings.Contains(string(b), "\n"+code.Name+"\nhttps://") && !strings.Contains(string(b), "\n"+code.Name+", from ") {
			t.Errorf("no notice for %s", code.Name)
		}
	}
}
