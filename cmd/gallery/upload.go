package main

import (
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// upload is a task that one notification follows, from start to end. Every
// second one fails first.
type upload struct {
	id    int
	begun bool      // until the next frame, which says when it ends
	ends  time.Time // zero while none runs
	fails bool
	note  rime.Note // beside the copy button
}

func (g *gallery) startUpload() {
	g.upload.begun = true
	g.upload.id = g.toasts.Change(g.upload.id, rime.Toast{Busy: true, Title: "Uploading 12 photos", Text: "To the album Hanoi"})
}

// runUpload says how it went, in the notification that said it began.
func (g *gallery) runUpload(gtx layout.Context) {
	u := &g.upload
	if u.begun {
		u.begun, u.ends = false, gtx.Now.Add(2500*time.Millisecond)
	}
	if u.ends.IsZero() {
		return
	}
	if gtx.Now.Before(u.ends) {
		gtx.Execute(op.InvalidateCmd{At: u.ends})
		return
	}
	u.ends = time.Time{}
	if u.fails = !u.fails; u.fails {
		u.id = g.toasts.Change(u.id, rime.Toast{Tone: rime.Error, Title: "Could not upload", Text: "The connection was lost.", Action: "Try again", Do: g.startUpload})
		return
	}
	u.id = g.toasts.Change(u.id, rime.Toast{Tone: rime.Success, Title: "12 photos uploaded", Text: "To the album Hanoi", For: 5 * time.Second})
}

func (g *gallery) uploadRows() []row {
	th := g.th
	start := func(gtx layout.Context) layout.Dimensions {
		if g.btn("upload").Clicked(gtx) && g.upload.ends.IsZero() {
			g.startUpload()
			gtx.Execute(op.InvalidateCmd{})
		}
		return th.Button(gtx, g.btn("upload"), rime.Standard, "", "Upload photos")
	}
	beside := func(gtx layout.Context) layout.Dimensions {
		c := g.btn("copy link")
		if c.Clicked(gtx) {
			g.upload.note.Say("Copied")
		}
		d := th.Button(gtx, c, rime.Standard, "copy", "Copy the link")
		th.NoteFor(gtx, &g.upload.note, c, d)
		return d
	}
	return []row{
		{name: "From start to end", under: true, states: []layout.Widget{start}},
		{name: "Note, beside a button", under: true, states: []layout.Widget{beside}},
	}
}
