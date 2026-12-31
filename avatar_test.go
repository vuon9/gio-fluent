package rime

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestInitials(t *testing.T) {
	for name, want := range map[string]string{"Nora Berg": "NB", "vuong": "V", "Ana María de la Cruz": "AC", "Đặng Thị Hà": "ĐH", "  linh  ": "L",
		"team@webshop.dev": "TD", "7 Seas": "7S", "": "?", "...": "?"} {
		if got := initials(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

// ratio is the contrast of two colors by WCAG, from 1 to 21. Small text needs 4.5.
func ratio(a, b color.NRGBA) float64 {
	light := func(c color.NRGBA) float64 {
		f := func(v uint8) float64 {
			if s := float64(v) / 255; s > .04045 {
				return math.Pow((s+.055)/1.055, 2.4)
			} else {
				return s / 12.92
			}
		}
		return .2126*f(c.R) + .7152*f(c.G) + .0722*f(c.B)
	}
	x, y := light(a), light(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

// The initials are easy to read on each of the colors, in dark and in light, and
// a name keeps its color.
func TestNameColors(t *testing.T) {
	for _, dark := range []bool{true, false} {
		th, seen := New(dark, NewShaper(), Accent{}), map[color.NRGBA]bool{}
		for i := range 200 {
			name := fmt.Sprint("Person ", i)
			bg, fg := th.nameColors(name)
			seen[bg] = true
			if c := ratio(bg, fg); c < 4.5 {
				t.Errorf("dark %v, %s: %v on %v has a contrast of %.1f", dark, name, fg, bg, c)
			}
			if again, _ := th.nameColors(name); again != bg {
				t.Errorf("%s has another color the second time", name)
			}
		}
		if len(seen) != 8 {
			t.Errorf("dark %v: 200 names have %d colors, want 8", dark, len(seen))
		}
	}
}

// Without a picture the initials show, and with one they go.
func TestAvatarPicture(t *testing.T) {
	th, a := New(true, NewShaper(), Accent{}), &Avatar{Name: "Nora Berg"}
	s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions { return th.Avatar(gtx, a, 40) }}
	says := func(text string) bool {
		s.frame()
		for _, n := range s.r.AppendSemantics(nil) {
			if n.Desc.Label == text {
				return true
			}
		}
		return false
	}
	is := func(what string, want bool) {
		t.Helper()
		if got := says("NB"); got != want {
			t.Errorf("%s: the initials show %v, want %v", what, got, want)
		}
		if !says("Nora Berg") {
			t.Errorf("%s: a screen reader does not hear the name", what)
		}
	}
	is("no picture", true)
	a.Picture = image.NewRGBA(image.Rect(0, 0, 300, 200))
	is("as it comes", true)
	s.now = s.now.Add(time.Second)
	is("once it came", false)
	if got := a.img.Size(); got != image.Pt(40, 40) {
		t.Errorf("the picture is %v, want 40 by 40", got)
	}
	a.Picture = nil
	is("when it is gone", true)
}

// With Wait it is empty at first, so that a picture that loads fast comes with no
// initials before it.
func TestAvatarWait(t *testing.T) {
	for _, tt := range []struct {
		id      string
		wait    time.Duration
		picture time.Duration // when it comes, 0 for never
		at      time.Duration
		want    bool // the initials show
	}{
		{"at once without Wait", 0, 0, 0, true},
		{"not at first", time.Second, 0, 0, false},
		{"after it", time.Second, 0, 1100 * time.Millisecond, true},
		{"as a fast picture comes", time.Second, 900 * time.Millisecond, 910 * time.Millisecond, false},
		{"also when the wait ends then", time.Second, 990 * time.Millisecond, 1010 * time.Millisecond, false},
		{"as a slow one comes", time.Second, 1500 * time.Millisecond, 1510 * time.Millisecond, true},
	} {
		start := time.Unix(1000, 0)
		th, a := New(true, NewShaper(), Accent{}), &Avatar{Name: "Nora Berg", Wait: tt.wait}
		s := &window{th: th, now: start, w: func(gtx layout.Context) layout.Dimensions { return th.Avatar(gtx, a, 40) }}
		s.frame()
		if tt.picture > 0 {
			s.now = start.Add(tt.picture)
			a.Picture = image.NewRGBA(image.Rect(0, 0, 40, 40))
			s.frame()
		}
		s.now = start.Add(tt.at)
		s.frame()
		got := slices.ContainsFunc(s.r.AppendSemantics(nil), func(n input.SemanticNode) bool { return n.Desc.Label == "NB" })
		if got != tt.want {
			t.Errorf("%s: the initials show %v, want %v", tt.id, got, tt.want)
		}
	}
}

// The middle of a picture shows.
func TestSquare(t *testing.T) {
	wide := image.NewRGBA(image.Rect(10, 10, 310, 110))
	for x := 110; x < 210; x++ {
		for y := 10; y < 110; y++ {
			wide.Set(x, y, white)
		}
	}
	got := square(wide, 20)
	for _, p := range []image.Point{{0, 0}, {19, 0}, {10, 10}, {0, 19}, {19, 19}} {
		if c := got.RGBAAt(p.X, p.Y); c.R < 200 {
			t.Errorf("at %v it is %v, want the white middle", p, c)
		}
	}
}

func TestAvatarStack(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	var all []*Avatar
	for i := range 7 {
		all = append(all, &Avatar{Name: fmt.Sprint("Person ", i)})
	}
	for _, tt := range []struct {
		people, most, shown int
		more                string
	}{
		{0, 4, 0, ""}, {1, 4, 1, ""}, {4, 4, 4, ""}, {5, 4, 3, "2 more"}, {7, 4, 3, "4 more"}, {7, 1, 1, "6 more"},
	} {
		size := image.Point{}
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
			d := th.AvatarStack(gtx, all[:tt.people], 40, tt.most)
			size = d.Size
			return d
		}}
		s.frame()
		shown, more := 0, ""
		for _, n := range s.r.AppendSemantics(nil) {
			for _, a := range all {
				if n.Desc.Label == a.Name {
					shown++
				}
			}
			if strings.HasSuffix(n.Desc.Label, " more") {
				more = n.Desc.Label
			}
		}
		n := shown
		if more != "" {
			n++
		}
		want := image.Point{}
		if n > 0 {
			want = image.Pt(34*(n-1)+40, 40)
		}
		if shown != tt.shown || more != tt.more || size != want {
			t.Errorf("%d people, at most %d: %d shown and %q, %v large; want %d, %q, %v", tt.people, tt.most, shown, more, size, tt.shown, tt.more, want)
		}
	}
}

// Initials are in the middle of their circle, and the next one covers none of
// them, not even of wide letters.
func TestAvatarStackText(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	names := []string{"Wim Moss", "Ida Ilves", "Maud Wong", "Sam Okafor", "Last One"}
	var as []*Avatar
	for _, name := range names {
		as = append(as, &Avatar{Name: name})
	}
	for _, size := range []int{24, 40, 64} {
		w, err := headless.NewWindow(400, 80)
		if err != nil {
			t.Skip(err)
		}
		ops := new(op.Ops)
		gtx := layout.Context{Ops: ops, Now: time.Unix(100, 0), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, 80))}
		th.AvatarStack(gtx, as, unit.Dp(size), 9)
		if err := w.Frame(ops); err != nil {
			t.Fatal(err)
		}
		stack := image.NewRGBA(image.Rect(0, 0, 400, 80))
		if err := w.Screenshot(stack); err != nil {
			t.Fatal(err)
		}
		for i, a := range as {
			_, fg := th.nameColors(a.Name)
			left, right := size, -1 // of the letters, in the stack
			for x := range size {
				for y := size * 3 / 10; y < size*7/10; y++ {
					if p := stack.RGBAAt(i*(size*17/20)+x, y); x < size*17/20 && near(p, fg) {
						left, right = min(left, x), max(right, x)
					}
				}
			}
			if mid := left + right + 1; right < 0 || mid < size-3 || mid > size+3 {
				t.Errorf("%d wide, %s: its letters go from %d to %d, which is not the middle", size, a.Name, left, right)
			}
			if shows := size*17/20 - 2; i < len(as)-1 && right >= shows-1 {
				t.Errorf("%d wide, %s: its letters go to %d, and the next one covers it from %d on", size, a.Name, right, shows)
			}
		}
		w.Release()
	}
}

func near(p color.RGBA, c color.NRGBA) bool {
	d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	return d(p.R, c.R)+d(p.G, c.G)+d(p.B, c.B) < 90
}
