package main

import (
	"fmt"
	"slices"
	"time"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// speed draws each page as often as the screen takes it, and prints how often
// that was. The window has to stay in view: a hidden one is not drawn.
func speed(w *app.Window) error {
	const settle, frames = 30, 300
	g := newGallery()
	type scene struct{ name, page string }
	var scenes []scene
	for _, p := range g.pages() {
		scenes = append(scenes, scene{p.name, p.name})
	}
	scenes = append(scenes, scene{"Notifications", "Feedback"}, scene{"Dialog", "Table"})

	w.Perform(system.ActionRaise)
	fmt.Printf("%-16s %6s %14s %14s\n", "", "fps", "typical frame", "slowest 1%")
	var ops op.Ops
	var gaps []time.Duration
	var last time.Time
	at, n := 0, 0
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			now := time.Now()
			if n > settle {
				gaps = append(gaps, now.Sub(last))
			}
			last = now
			if len(gaps) == frames {
				report(scenes[at].name, gaps)
				at, n, gaps = at+1, 0, gaps[:0]
			}
			if at == len(scenes) {
				fmt.Printf("window %d x %d pixels, %.3g pixels to a point\n", e.Size.X, e.Size.Y, e.Metric.PxPerDp)
				return nil
			}
			if n == 0 {
				g.open(scenes[at].page)
				switch scenes[at].name {
				case "Notifications":
					for _, note := range notes {
						note.t.For = 0 // they stay
						g.toasts.Add(note.t)
					}
				case "Dialog":
					g.toasts = rime.Toasts{}
					g.ask(rime.Dialog{Title: "Delete 2 runs?", Text: "Their messages and logs go too.", Action: "Delete 2 runs", Danger: true}, func() {})
				}
			}
			g.list("controls").Position.Offset += 4 // the long page scrolls
			gtx := app.NewContext(&ops, e)
			g.layout(gtx)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
			n++
		}
	}
}

func report(name string, gaps []time.Duration) {
	var all time.Duration
	for _, d := range gaps {
		all += d
	}
	slices.Sort(gaps)
	ms := func(d time.Duration) string { return fmt.Sprintf("%.1f ms", d.Seconds()*1000) }
	fmt.Printf("%-16s %6.0f %14s %14s\n", name, float64(len(gaps))/all.Seconds(), ms(gaps[len(gaps)/2]), ms(gaps[len(gaps)*99/100]))
}
