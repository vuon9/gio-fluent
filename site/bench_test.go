package main

import (
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/vuon9/rime"
)

// BenchmarkFrame lays out each example of the docs, so a part is measured from
// the day it has one. "again" is the next frame of what is there already, and
// "first" is the frame that it shows up in, with no text laid out before. It is
// what the CPU does, without the drawing of the GPU. bench.sh runs it.
func BenchmarkFrame(b *testing.B) {
	openAll()
	th := docsTheme(true, rime.NewShaper())
	for _, e := range examples() {
		s := newScene(e, th)
		b.Run(e.id+"/again", func(b *testing.B) {
			for b.Loop() {
				s.frame()
			}
		})
		b.Run(e.id+"/first", func(b *testing.B) {
			for b.Loop() {
				b.StopTimer()
				th.Shaper = rime.NewShaper()
				s.fonts()
				b.StartTimer()
				s.frame()
			}
		})
		s.close()
	}
}

// openAll opens what an example shows open.
func openAll() {
	saved()
	ask.Show()
	openInvite()
	find.Show()
	sizes.Open = true
}

func docsTheme(dark bool, shaper *text.Shaper) *rime.Theme {
	th := rime.New(dark, shaper, rime.NewAccent(color.NRGBA{R: 0x3a, G: 0x63, B: 0xd8, A: 0xff}, dark))
	th.SetRoom(rime.RoomSky)
	return th
}

// scene is an example as its picture shows it.
type scene struct {
	e   example
	th  *rime.Theme
	r   input.Router
	ops op.Ops
	now time.Time
}

const sceneScale = 2

func newScene(e example, th *rime.Theme) *scene {
	s := &scene{e: e, th: th, now: time.Now()}
	over := e.hover
	for i := range 6 { // what fades in is there by then
		s.frame()
		if over != (image.Point{}) {
			s.point(pointer.Move, over)
		}
		if e.click && i == 0 {
			s.point(pointer.Press, over)
			s.point(pointer.Release, over)
		}
		if e.types != "" && i == 1 { // over what is there from the other theme
			s.r.Queue(key.EditEvent{Range: key.Range{End: 1000}, Text: e.types})
		}
		if e.then != (image.Point{}) && i > 0 {
			over = e.then
		}
		s.now = s.now.Add(200 * time.Millisecond)
	}
	return s
}

func (s *scene) context() layout.Context {
	s.ops.Reset()
	return layout.Context{Ops: &s.ops, Now: s.now, Source: s.r.Source(), Metric: unit.Metric{PxPerDp: sceneScale, PxPerSp: sceneScale}, Constraints: layout.Exact(s.e.size.Mul(sceneScale))}
}

func (s *scene) frame() {
	gtx, th := s.context(), s.th
	th.Begin(gtx)
	th.Backdrop(gtx, false)
	if s.e.window {
		s.e.draw(gtx, th)
	} else {
		layout.UniformInset(20).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			th.Under(gtx)
			th.PagePane(gtx)
			layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return s.e.draw(gtx, th)
			})
			th.Edges(gtx, gtx.Constraints.Max)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		})
	}
	th.End(gtx)
	s.r.Frame(&s.ops)
}

// fonts reads the fonts, which an app does once.
func (s *scene) fonts() {
	gtx, th := s.context(), s.th
	mono := th.Text(rime.Body, th.Fg1, " ")
	mono.Font.Typeface = th.Mono.Typeface
	for _, l := range []material.LabelStyle{mono, th.Text(rime.Body, th.Fg1, " "), th.Label(rime.Body, th.Fg1, " "), th.Strong(rime.Body, th.Fg1, " ")} {
		l.Layout(gtx)
	}
}

func (s *scene) point(k pointer.Kind, at image.Point) {
	e := pointer.Event{Kind: k, Source: pointer.Mouse, Position: layout.FPt(at.Mul(sceneScale))}
	if k != pointer.Move {
		e.Buttons = pointer.ButtonPrimary
	}
	s.r.Queue(e)
}

// close closes what a press opened, for the next scene.
func (s *scene) close() {
	if s.e.click {
		s.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
		s.e.draw(s.context(), s.th)
	}
}
