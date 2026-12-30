package main

import (
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

// people is the state of the avatars.
type people struct {
	sizes, team  []*rime.Avatar
	late, broken rime.Avatar
	quick        rime.Avatar // its picture comes before the initials show
	agent        rime.Avatar
	asked        time.Time // when the late picture was asked for
	quickAt      time.Time // when the quick one comes
}

func newPeople() people {
	p := people{quick: rime.Avatar{Name: "Nora Berg"}, late: rime.Avatar{Name: "Nora Berg"}, broken: rime.Avatar{Name: "Đặng Thị Hà"}, agent: rime.Avatar{Name: "Agent", Icon: "bot"}}
	for range 3 {
		p.sizes = append(p.sizes, &rime.Avatar{Name: "Linh Tran", Picture: hills(2)})
	}
	for i, name := range []string{"Linh Tran", "Sam Okafor", "Wim Moss", "Nora Berg", "Đặng Thị Hà", "Ravi Iyer", "Jon Vik"} {
		a := &rime.Avatar{Name: name}
		if i%3 == 0 {
			a.Picture = hills(i + 2)
		}
		p.team = append(p.team, a)
	}
	return p
}

// hills is a picture made here, in place of a photo: a sun over two hills.
func hills(seed int) image.Image {
	const n = 160
	m := image.NewRGBA(image.Rect(0, 0, n, n))
	turn := float64(seed) * 1.7
	tone := func(at float64) uint8 { return uint8(150 + 90*math.Sin(turn+at)) }
	sun := image.Pt(50+seed*17%60, 55)
	for y := range n {
		for x := range n {
			c := color.RGBA{R: tone(float64(y) / 90), G: tone(2 + float64(y)/70), B: tone(4), A: 255}
			if dx, dy := x-sun.X, y-sun.Y; dx*dx+dy*dy < 500 {
				c = color.RGBA{R: 255, G: 244, B: 214, A: 255}
			}
			for i, high := range []float64{100, 122} {
				if float64(y) > high+14*math.Sin(float64(x)/28+turn*float64(i+1)) {
					c = color.RGBA{R: tone(1) / uint8(2+i), G: tone(3) / uint8(2+i), B: tone(5) / uint8(2+i), A: 255}
				}
			}
			m.SetRGBA(x, y, c)
		}
	}
	return m
}

func (g *gallery) avatarRows() []row {
	th, p := g.th, &g.people
	one := func(a *rime.Avatar, size int) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return th.Avatar(gtx, a, unit.Dp(size)) }
	}
	late := func(gtx layout.Context) layout.Dimensions {
		if g.btn("load picture").Clicked(gtx) {
			p.late.Picture, p.asked = nil, gtx.Now
		}
		if ends := p.asked.Add(1500 * time.Millisecond); !p.asked.IsZero() {
			if gtx.Now.Before(ends) {
				gtx.Execute(op.InvalidateCmd{At: ends})
			} else {
				p.late.Picture, p.asked = hills(5), time.Time{}
			}
		}
		return th.Avatar(gtx, &p.late, 40)
	}
	load := func(gtx layout.Context) layout.Dimensions {
		return th.SmallButton(gtx, g.btn("load picture"), rime.Standard, "Load its picture")
	}
	stack := func(gtx layout.Context) layout.Dimensions { return th.AvatarStack(gtx, p.team, 36, 5) }
	quick := func(gtx layout.Context) layout.Dimensions {
		if g.btn("load fast").Clicked(gtx) {
			p.quick, p.quickAt = rime.Avatar{Name: "Nora Berg", Wait: 600 * time.Millisecond}, gtx.Now.Add(400*time.Millisecond)
		}
		if !p.quickAt.IsZero() && gtx.Now.Before(p.quickAt) {
			gtx.Execute(op.InvalidateCmd{At: p.quickAt})
		} else if p.quick.Picture == nil {
			p.quick.Picture = hills(5)
		}
		return th.Avatar(gtx, &p.quick, 40)
	}
	loadFast := func(gtx layout.Context) layout.Dimensions {
		return th.SmallButton(gtx, g.btn("load fast"), rime.Standard, "Load it fast")
	}
	return []row{
		{name: "Avatar", states: []layout.Widget{one(p.sizes[0], 24), one(p.sizes[1], 40), one(p.sizes[2], 64)}},
		{name: "Without a picture", under: true, states: []layout.Widget{late, load, one(&p.broken, 40), one(&p.agent, 40)}},
		{name: "No initials first", under: true, states: []layout.Widget{quick, loadFast}},
		{name: "AvatarStack", states: []layout.Widget{stack}},
	}
}
