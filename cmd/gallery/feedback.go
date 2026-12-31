package main

import (
	"image/color"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// Feedback is what an app says on its own: alerts beside what they are about,
// notifications that pass by, and dialogs that wait for an answer.

func newAlerts() []*rime.Alert {
	return []*rime.Alert{
		{Tone: rime.Info, Title: "A new version is ready", Text: "It is installed the next time you open the app.", Action: "Restart now", Close: true},
		{Tone: rime.Success, Title: "Your project is live", Text: "Everyone on your team can open it.", Close: true},
		{Tone: rime.Warning, Title: "You are close to today's limit", Text: "$4.60 of $5 is used. Work stops when it is reached.", Action: "Raise the limit", Close: true},
		{Tone: rime.Error, Title: "The server did not answer", Text: "Your changes are kept here until it does.", Action: "Try again"},
		{Tone: rime.Info, Text: "One line is enough when there is not much to say.", Close: true},
	}
}

var notes = []struct {
	name string
	t    rime.Toast
}{
	{"Info", rime.Toast{Title: "Nora shared a project", Text: "webshop, with your team", Action: "Open", Do: func() {}, For: 8 * time.Second}},
	{"Success", rime.Toast{Tone: rime.Success, Title: "Release notes written", Text: "The agent finished in 1 min 35 s.", For: 6 * time.Second}},
	{"Warning", rime.Toast{Tone: rime.Warning, Title: "The agent waits for you", Text: "It would like to run go test ./signin", Action: "Answer", Do: func() {}}},
	{"Error", rime.Toast{Tone: rime.Error, Title: "Could not save", Text: "The disk is full.", Action: "Try again", Do: func() {}}},
	{"One line", rime.Toast{Text: "Copied signin.go", For: 3 * time.Second}},
}

func (g *gallery) feedbackPage(gtx layout.Context) layout.Dimensions {
	th := g.th
	rows := append([]row{{name: "Notifications"}, {name: "Toast", states: g.noteButtons()},
		{name: "In a corner", under: true, states: []layout.Widget{g.toastCorner}},
		{name: "2 at once", under: true, states: []layout.Widget{g.flip("two toasts"), g.th.Text(rime.Caption, g.th.Fg3, "Older ones wait under them").Layout}}}, g.uploadRows()...)
	rows = append(rows, row{name: "Dialogs"})
	rows = append(rows, g.dialogRows()...)
	rows = append(rows, g.drawerRows()...)
	rows = append(rows, row{name: "Status"})
	rows = append(rows, g.status()...)
	alerts := func(gtx layout.Context) layout.Dimensions {
		kids := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return g.row(gtx, row{name: "Alerts"}) })}
		gone := 0
		for _, a := range g.alerts {
			if a.Gone {
				gone++
				continue
			}
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: rime.SpaceSNudge, Bottom: rime.SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					d, did := th.Alert(gtx, a)
					if did {
						g.toasts.Add(rime.Toast{Text: "An app would do it now: " + a.Action, For: 4 * time.Second})
					}
					return d
				})
			}))
		}
		if gone > 0 {
			if g.btn("alerts back").Clicked(gtx) {
				g.alerts = newAlerts()
				gtx.Execute(op.InvalidateCmd{})
			}
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: rime.SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return th.SmallButton(gtx, g.btn("alerts back"), rime.Subtle, "Bring back the closed ones")
				})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	}
	return g.pane(gtx, "Feedback", func(gtx layout.Context) layout.Dimensions {
		return g.scrolled(gtx, g.list("feedback"), 680, len(rows)+1, func(gtx layout.Context, i int) layout.Dimensions {
			if i == 0 {
				return alerts(gtx)
			}
			return g.row(gtx, rows[i-1])
		})
	}, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.ToastBell(gtx, &g.toasts) }))
}

// toastCorner picks where the notifications are, for all of the gallery.
func (g *gallery) toastCorner(gtx layout.Context) layout.Dimensions {
	names, corner := []string{"Top right", "Top left", "Bottom right", "Bottom left"}, int(g.toasts.Corner)
	bs := g.choice(gtx, "corner", &corner, names)
	g.toasts.Corner = rime.ToastCorner(corner)
	return g.th.Segmented(gtx, bs, names, nil, corner)
}

func (g *gallery) noteButtons() []layout.Widget {
	out := make([]layout.Widget, len(notes))
	for i, n := range notes {
		out[i] = func(gtx layout.Context) layout.Dimensions {
			if g.btn("note " + n.name).Clicked(gtx) {
				g.toasts.Add(n.t)
				gtx.Execute(op.InvalidateCmd{})
			}
			return g.th.Button(gtx, g.btn("note "+n.name), rime.Standard, "", n.name)
		}
	}
	return out
}

// dialogRows are the dialogs, and those that a click beside them does not close.
func (g *gallery) dialogRows() []row {
	openWith := func(label string, d rime.Dialog, body layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			if g.btn("dialog " + label).Clicked(gtx) {
				g.askWith(d, body, func() {}, func() {})
				gtx.Execute(op.InvalidateCmd{})
			}
			return g.th.Button(gtx, g.btn("dialog "+label), rime.Standard, "", label)
		}
	}
	open := func(label string, d rime.Dialog) layout.Widget { return openWith(label, d, nil) }
	field := func(f *rime.Field) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return g.th.Field(gtx, f) }
	}
	return []row{{name: "Dialog", states: []layout.Widget{
		open("Question", rime.Dialog{Title: "Send it to your team?", Text: "All 6 people get an email.", Action: "Send"}),
		open("Danger", rime.Dialog{Title: "Delete this project?", Text: "Its sessions and files are gone for good.", Action: "Delete project", Danger: true}),
		open("Three ways", rime.Dialog{Title: "Save your changes?", Text: "server.go was changed since you opened it.", Action: "Save", Other: "Don't save"}),
		open("Message", rime.Dialog{Title: "You are signed out", Text: "You signed in on another computer.", Action: "OK", Message: true}),
	}}, {name: "Stays open", under: true, states: []layout.Widget{
		openWith("With a form", rime.Dialog{Title: "Invite someone", Text: "It stays open while the address is wrong.", Action: "Invite", Focus: &g.invite.Editor, Form: rime.Form{&g.invite}}, field(&g.invite)),
	}}, {name: "Beside the window", under: true, states: []layout.Widget{
		openWith("Find", rime.Dialog{Title: "Find on this page", Text: "The window behind this works too.", Beside: true, Focus: &g.find.Editor}, field(&g.find)),
	}}}
}

func (g *gallery) status() []row {
	th := g.th
	meter := func(frac float32) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = gtx.Dp(120)
			return th.Meter(gtx, frac)
		}
	}
	meterIn := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = gtx.Dp(120)
		return th.MeterIn(gtx, .9, th.BrandFg)
	}
	badge := func(label string, bg, fg color.NRGBA) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, label, bg, fg) }
	}
	var kinds []layout.Widget
	for i, name := range []string{"Design", "Sales", "Support", "Finance", "Legal", "Travel", "Events", "Repairs"} {
		_, bg, fg := th.Hue(i)
		kinds = append(kinds, badge(name, bg, fg))
	}
	rows := []row{
		{name: "Badge for each kind", states: kinds},
		{name: "Badge", states: []layout.Widget{badge("New", th.BrandBg, th.BrandFg), badge("Waiting", th.WarnBg, th.Warning), badge("Failed", th.DangerBg, th.Danger)}},
		{name: "Status", states: []layout.Widget{th.Status(rime.Success, "Connected"), th.Status(rime.Info, "Updating"), th.Status(rime.Warning, "Almost full"), th.Status(rime.Error, "Signed out"), th.Status(rime.Quiet, "Off")}},
	}
	rows = append(rows, g.avatarRows()...)
	rows = append(rows, g.progressRows()...)
	return append(rows, []row{
		{name: "Meter", states: []layout.Widget{meter(.4), meter(.9), meterIn}},
		{name: "Ring", states: []layout.Widget{
			func(gtx layout.Context) layout.Dimensions { return th.Ring(gtx, 20, .4) },
			func(gtx layout.Context) layout.Dimensions { return th.Ring(gtx, 20, .9) },
			func(gtx layout.Context) layout.Dimensions { return th.RingIn(gtx, 20, .9, th.BrandFg) },
			func(gtx layout.Context) layout.Dimensions { return th.RingIn(gtx, 96, .9, th.BrandFg) },
			func(gtx layout.Context) layout.Dimensions {
				return th.RingOf(gtx, 96, 6, .7, th.BrandFg, th.Strong(rime.Title, th.Fg1, "17:30").Layout)
			},
		}},
		{name: "Spinner", states: []layout.Widget{func(gtx layout.Context) layout.Dimensions { return th.Spinner(gtx, 20) }}},
	}...)
}
