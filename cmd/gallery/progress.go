package main

import (
	"fmt"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// work is the state of the progress bars.
type work struct {
	copying, unknown, disk rime.Progress
	at                     time.Time // when the copying started
}

const (
	copied   = 24 // files
	copyEach = 400 * time.Millisecond
)

func (g *gallery) progressRows() []row {
	th, w := g.th, &g.work
	copying := func(gtx layout.Context) layout.Dimensions {
		if g.btn("copy again").Clicked(gtx) || w.at.IsZero() {
			w.at = gtx.Now
		}
		done := min(int(gtx.Now.Sub(w.at)/copyEach), copied)
		if done < copied {
			gtx.Execute(op.InvalidateCmd{At: w.at.Add(time.Duration(done+1) * copyEach)})
		}
		w.copying.Label, w.copying.Value = "Copying files", fmt.Sprintf("%d of %d", done, copied)
		w.copying.Done = float32(done) / copied
		return th.Progress(gtx, &w.copying)
	}
	again := func(gtx layout.Context) layout.Dimensions {
		return th.SmallButton(gtx, g.btn("copy again"), rime.Standard, "Again")
	}
	bar := func(p *rime.Progress, is rime.Progress) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			p.Label, p.Value, p.Done, p.Unknown, p.Full = is.Label, is.Value, is.Done, is.Unknown, is.Full
			return th.Progress(gtx, p)
		}
	}
	return []row{
		{name: "Progress", states: []layout.Widget{wide(260, copying), again}},
		{name: "With no known end", under: true, states: []layout.Widget{wide(260, bar(&w.unknown, rime.Progress{Label: "Looking for updates", Unknown: true}))}},
		{name: "How full it is", under: true, states: []layout.Widget{wide(260, bar(&w.disk, rime.Progress{Label: "Storage", Value: "9.1 of 10 GB", Done: .91, Full: true}))}},
	}
}
