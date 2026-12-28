package main

import (
	"slices"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// The connections in the settings: rows that say how each one is, and open
// for more.

type link struct {
	name, icon, about, err string
	tone                   rime.Tone
	state                  string
	account                string
	checked                time.Time // when a check that runs now ends
}

func newLinks() []*link {
	return []*link{
		{name: "Code host", icon: "branch_fork", about: "Reads and opens pull requests", tone: rime.Success, state: "Connected", account: "nora@example.com"},
		{name: "Calendar", icon: "calendar_clock", err: "The sign-in ran out yesterday. Sign in again.", tone: rime.Error, state: "Signed out", account: "nora@example.com"},
		{name: "Notes", icon: "notebook", about: "Not set up yet", tone: rime.Quiet, state: "Off", account: "None"},
	}
}

func (g *gallery) linkGroup(gtx layout.Context) layout.Dimensions {
	th := g.th
	if g.btn("add link").Clicked(gtx) {
		g.toasts.Add(rime.Toast{Text: "An app would ask what to connect here.", For: 4 * time.Second})
	}
	var rows []layout.Widget
	for _, l := range slices.Clone(g.links) {
		c := g.btn("link " + l.name)
		if c.Clicked(gtx) {
			if g.link == l.name {
				g.link = ""
			} else {
				g.link = l.name
			}
		}
		rows = append(rows, th.Item(g.linkItem(gtx, l)))
		if g.link == l.name {
			rows = append(rows, g.linkMore(gtx, l))
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Heading(gtx, "Connections", "What the agent can reach. It asks before it changes anything there.", func(gtx layout.Context) layout.Dimensions {
				return th.SmallButton(gtx, g.btn("add link"), rime.Standard, "Add connection")
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Group(gtx, "", rows...) }))
}

func (g *gallery) linkItem(gtx layout.Context, l *link) rime.Item {
	th := g.th
	it := rime.Item{Icon: l.icon, Name: l.name, About: l.about, Err: l.err, Click: g.btn("link " + l.name), Open: g.link == l.name,
		Ends: []layout.Widget{th.Status(l.tone, l.state)}}
	if gtx.Now.Before(l.checked) {
		gtx.Execute(op.InvalidateCmd{At: l.checked})
		it.Lead = func(gtx layout.Context) layout.Dimensions { return th.Spinner(gtx, 18) }
		it.Ends = []layout.Widget{th.Status(rime.Quiet, "Checking")}
	}
	if l.tone == rime.Error {
		fix := g.btn("fix " + l.name)
		if fix.Clicked(gtx) {
			l.err, l.about, l.tone, l.state, l.checked = "", "Knows when you are busy", rime.Success, "Connected", gtx.Now.Add(1500*time.Millisecond)
			gtx.Execute(op.InvalidateCmd{})
		}
		it.Ends = append(it.Ends, func(gtx layout.Context) layout.Dimensions { return th.SmallButton(gtx, fix, rime.Standard, "Sign in") })
	}
	return it
}

// linkMore is what a connection's row opens.
func (g *gallery) linkMore(gtx layout.Context, l *link) layout.Widget {
	th, check := g.th, g.btn("check "+l.name)
	if check.Clicked(gtx) {
		l.checked = gtx.Now.Add(1500 * time.Millisecond)
	}
	return th.Item(rime.Item{Lead: layout.Spacer{}.Layout, Name: "Account", About: l.account, Ends: []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return th.SmallButton(gtx, check, rime.Standard, "Check now")
		},
	}})
}
