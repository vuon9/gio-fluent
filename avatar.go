package rime

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"golang.org/x/image/draw"
)

// Avatar is a person, or an app or a team, in a small round picture. While there
// is no picture, because it still loads or it failed, it shows the initials of
// the name, in a color that goes with the name.
type Avatar struct {
	Name    string
	Picture image.Image   // nil while there is none. The middle of it shows. It is made smaller when it first shows, so do not give a whole photo
	Icon    string        // in place of the initials, such as "bot" for an agent
	Wait    time.Duration // how long it is empty before the initials show, for a picture that loads fast

	img   paint.ImageOp // Picture, as large as it is drawn
	of    image.Image
	px    int
	at    time.Time // when the picture came
	first time.Time // when it was first drawn
}

// Avatar lays out a, size wide and high.
func (th *Theme) Avatar(gtx layout.Context, a *Avatar, size unit.Dp) layout.Dimensions {
	px := gtx.Dp(size)
	defer clip.Ellipse{Max: image.Pt(px, px)}.Push(gtx.Ops).Pop()
	th.avatarFace(gtx, a, px, avatarLetters{.4, px * 4 / 5})
	return layout.Dimensions{Size: image.Pt(px, px)}
}

// AvatarStack lays out as in a row where each lies a little under the next one,
// and no more than most of them, with how many more there are at the end.
func (th *Theme) AvatarStack(gtx layout.Context, as []*Avatar, size unit.Dp, most int) layout.Dimensions {
	px := gtx.Dp(size)
	step, gap, more := px*17/20, gtx.Dp(SpaceXXS), 0
	if len(as) > most {
		most = max(most-1, 1) // the last place is for the rest
		more, as = len(as)-most, as[:most]
	}
	n := len(as)
	if more > 0 {
		n++
	}
	letters := avatarLetters{.35, 2*(step-gap) - px - px/10} // in the middle, and not under the next one
	for i := range n {
		off := op.Offset(image.Pt(i*step, 0)).Push(gtx.Ops)
		var part clip.Stack
		if i < n-1 {
			part = under(gtx, float32(px), float32(step), float32(gap)).Push(gtx.Ops)
		} else {
			part = clip.Ellipse{Max: image.Pt(px, px)}.Push(gtx.Ops)
		}
		if i < len(as) {
			th.avatarFace(gtx, as[i], px, letters)
		} else {
			semantic.LabelOp(fmt.Sprint(more, " more")).Add(gtx.Ops)
			paint.Fill(gtx.Ops, th.Pressed)
			th.avatarText(gtx, fmt.Sprint("+", more), px, letters, th.Fg2)
		}
		part.Pop()
		off.Pop()
	}
	if n == 0 {
		return layout.Dimensions{}
	}
	return layout.Dimensions{Size: image.Pt((n-1)*step+px, px)}
}

// under is a circle of size without the part that the next one covers, which is
// step to the right, and a gap around that one.
func under(gtx layout.Context, size, step, gap float32) clip.Op {
	r, next := size/2, size/2+gap
	// Where the two circles meet, from the middle of the first.
	x := (step*step + r*r - next*next) / (2 * step)
	y := float32(math.Sqrt(float64(max(r*r-x*x, 0))))
	mid, right := f32.Pt(r, r), f32.Pt(r+step, r)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(r+x, r-y))
	p.ArcTo(mid, mid, -2*(math.Pi-float32(math.Atan2(float64(y), float64(x)))))
	p.ArcTo(right, right, 2*float32(math.Atan2(float64(y), float64(step-x))))
	p.Close()
	return clip.Outline{Path: p.End()}.Op()
}

// avatarLetters is how high the initials are, as a part of the circle, and how
// wide at the most.
type avatarLetters struct {
	high float32
	wide int
}

// avatarFace fills a circle px wide.
func (th *Theme) avatarFace(gtx layout.Context, a *Avatar, px int, letters avatarLetters) {
	semantic.LabelOp(a.Name).Add(gtx.Ops)
	if a.first.IsZero() {
		a.first = gtx.Now
	}
	if a.Picture != a.of || a.px != px {
		if a.of == nil {
			a.at = gtx.Now
		}
		a.of, a.px = a.Picture, px
		if a.of != nil {
			a.img = paint.NewImageOp(square(a.of, px))
		}
	}
	in, came := float32(0), gtx.Now // how far the picture is there
	if a.of != nil {
		came = a.at
		if in = min(float32(gtx.Now.Sub(a.at))/float32(appearFor), 1); in < 1 {
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	if wait := a.first.Add(a.Wait); in < 1 && came.Before(wait) {
		paint.Fill(gtx.Ops, th.Pressed)
		gtx.Execute(op.InvalidateCmd{At: wait})
	} else if in < 1 {
		bg, fg := th.nameColors(a.Name)
		paint.Fill(gtx.Ops, bg)
		if a.Icon != "" {
			icon := gtx.Metric.PxToDp(px * 11 / 20)
			at := op.Offset(image.Pt(1, 1).Mul((px - gtx.Dp(icon)) / 2)).Push(gtx.Ops)
			Icon(gtx, a.Icon, icon, fg)
			at.Pop()
		} else {
			th.avatarText(gtx, initials(a.Name), px, letters, fg)
		}
	}
	if in > 0 {
		fade := paint.PushOpacity(gtx.Ops, in)
		a.img.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		fade.Pop()
	}
}

// avatarText puts text in the middle of a circle px wide, smaller when it is too
// wide.
func (th *Theme) avatarText(gtx layout.Context, text string, px int, letters avatarLetters, c color.NRGBA) {
	draw := func(size float32) (layout.Dimensions, op.CallOp) {
		l := th.Label(unit.Sp(size/gtx.Metric.PxPerSp), c, text)
		l.Font.Weight = font.SemiBold
		g := gtx
		g.Constraints = layout.Constraints{Max: image.Pt(4*px, px)}
		m := op.Record(gtx.Ops)
		d := l.Layout(g)
		return d, m.Stop()
	}
	size := letters.high * float32(px)
	d, call := draw(size)
	if d.Size.X > letters.wide {
		d, call = draw(size * float32(letters.wide) / float32(d.Size.X))
	}
	defer op.Offset(image.Pt(px, px).Sub(d.Size).Div(2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

// square is the middle of m, px wide and high.
func square(m image.Image, px int) *image.RGBA {
	b := m.Bounds()
	side := min(b.Dx(), b.Dy())
	from := b.Min.Add(b.Size().Sub(image.Pt(side, side)).Div(2))
	out := image.NewRGBA(image.Rect(0, 0, px, px))
	draw.CatmullRom.Scale(out, out.Bounds(), m, image.Rectangle{Min: from, Max: from.Add(image.Pt(side, side))}, draw.Src, nil)
	return out
}

// initials is the first letter of the first and of the last word of name.
func initials(name string) string {
	words := strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) })
	if len(words) == 0 {
		return "?"
	}
	if len(words) > 2 {
		words = []string{words[0], words[len(words)-1]}
	}
	out := ""
	for _, w := range words {
		r, _ := utf8.DecodeRuneInString(w)
		out += string(unicode.ToUpper(r))
	}
	return out
}

// nameColors is one of a few quiet colors, always the same for a name.
func (th *Theme) nameColors(name string) (bg, fg color.NRGBA) {
	hues := [...]uint32{0x2f7de0, 0x7a5cd6, 0xb74fae, 0xd1495b, 0xc4703a, 0x8a7a1f, 0x2f8f5b, 0x23878f}
	h := fnv.New32a()
	h.Write([]byte(name))
	c := rgb(hues[h.Sum32()%uint32(len(hues))])
	if th.Dark {
		return mix(c, black, 70), mix(c, white, 190)
	}
	return mix(c, white, 175), mix(c, black, 90)
}
