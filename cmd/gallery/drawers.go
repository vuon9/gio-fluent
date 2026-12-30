package main

import (
	"strings"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// drawers is the state of the panels that slide in from a side.
type drawers struct {
	over, details rime.Drawer
	next          rime.Drawer // over the first one
	note          rime.Field
	text          rime.ScrollArea
	who           int
	stacked       bool // the open one has a button for the next one
	face          rime.Avatar
}

func newDrawers() drawers {
	return drawers{details: rime.Drawer{Title: "Details", Beside: true, Size: 300}, note: rime.Field{Label: "Note", Hint: "Only you see it", Lines: 3}}
}

func (g *gallery) drawerRows() []row {
	th, d := g.th, &g.drawers
	open := func(label string, from rime.Side) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			b := g.btn("drawer " + label)
			if b.Clicked(gtx) {
				d.over, d.stacked = rime.Drawer{Title: "Notes for this version", From: from, Open: true}, false
				if from == rime.FromBottom || from == rime.FromTop {
					d.over.Size = 260
				}
				gtx.Execute(op.InvalidateCmd{})
			}
			return th.Button(gtx, b, rime.Standard, "", label)
		}
	}
	stops := func(gtx layout.Context) layout.Dimensions {
		b := g.btn("drawer stops")
		if b.Clicked(gtx) {
			d.over, d.stacked = rime.Drawer{Title: "Notes for this version", From: rime.FromBottom, Stops: []float32{.3, .6, 1}, Open: true}, false
			gtx.Execute(op.InvalidateCmd{})
		}
		return th.Button(gtx, b, rime.Standard, "", "Drag its edge")
	}
	stack := func(gtx layout.Context) layout.Dimensions {
		b := g.btn("drawer stack")
		if b.Clicked(gtx) {
			d.over, d.stacked = rime.Drawer{Title: "Notes for this version", Open: true}, true
			gtx.Execute(op.InvalidateCmd{})
		}
		return th.Button(gtx, b, rime.Standard, "", "Open the first")
	}
	show := func(gtx layout.Context) layout.Dimensions {
		b := g.btn("details")
		if b.Clicked(gtx) {
			d.details.Open = !d.details.Open
			gtx.Execute(op.InvalidateCmd{})
		}
		label := "Show details"
		if d.details.Open {
			label = "Hide details"
		}
		return th.Button(gtx, b, rime.Standard, "", label)
	}
	names := make([]string, 4)
	for i := range names {
		names[i] = g.people.team[i].Name
	}
	list := func(gtx layout.Context) layout.Dimensions {
		bs := g.choice(gtx, "who", &d.who, names)
		th.Arrows(gtx, bs, d.who, false)
		kids := []layout.FlexChild{layout.Rigid(show), layout.Rigid(layout.Spacer{Height: rime.SpaceS}.Layout)}
		for i, b := range bs {
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return th.NavItem(gtx, b, "chat", names[i], "", false, i == d.who)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	}
	return []row{
		{name: "Drawer", states: []layout.Widget{open("Right", rime.FromRight), open("Left", rime.FromLeft), open("Bottom", rime.FromBottom), open("Top", rime.FromTop)}},
		{name: "Stops at sizes", under: true, states: []layout.Widget{stops}},
		{name: "Two on each other", under: true, states: []layout.Widget{stack}},
		{name: "The window gets smaller", under: true, states: []layout.Widget{g.flip("behind"), th.Text(rime.Caption, th.Fg3, "Behind all of the drawers above").Layout}},
		{name: "Beside the window", under: true, line: layout.Start, states: []layout.Widget{wide(200, list)}},
	}
}

// least is how wide the window has to be for the pages.
const least = 900

// drawerRoom keeps the page beside the details, when that leaves enough of it.
// Else they lie over it.
func (g *gallery) drawerRoom(gtx layout.Context) layout.Inset {
	if in := g.drawers.details.Room(); gtx.Constraints.Max.X-gtx.Dp(in.Right) >= gtx.Dp(least) {
		return in
	}
	return layout.Inset{}
}

// drawerLayer lays out the drawers over the window.
func (g *gallery) drawerLayer(gtx layout.Context) {
	th, d := g.th, &g.drawers
	th.Drawer(gtx, &d.details, func(gtx layout.Context) layout.Dimensions {
		who := g.people.team[d.who]
		d.face.Name, d.face.Picture = who.Name, who.Picture
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Avatar(gtx, &d.face, 64) }),
			layout.Rigid(layout.Spacer{Height: rime.SpaceM}.Layout),
			layout.Rigid(th.Strong(rime.Subtitle, th.Fg1, who.Name).Layout),
			layout.Rigid(layout.Spacer{Height: rime.SpaceXS}.Layout),
			layout.Rigid(th.Text(rime.Body, th.Fg2, "Pick another name in the list. This stays open, and you can drag its left edge.").Layout),
			layout.Rigid(layout.Spacer{Height: rime.SpaceL}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &d.note) }))
	})
	th.Drawer(gtx, &d.over, func(gtx layout.Context) layout.Dimensions {
		text := func(gtx layout.Context) layout.Dimensions {
			return th.ScrollArea(gtx, &d.text, th.Text(rime.Body, th.Fg2, strings.TrimSpace(story)).Layout)
		}
		if !d.stacked {
			return text(gtx)
		}
		b := g.btn("drawer next")
		if b.Clicked(gtx) {
			d.next = rime.Drawer{Title: "Who wrote it", Open: true}
			gtx.Execute(op.InvalidateCmd{})
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.Button(gtx, b, rime.Standard, "", "Who wrote it")
			}),
			layout.Rigid(layout.Spacer{Height: rime.SpaceL}.Layout),
			layout.Flexed(1, text))
	})
	th.Drawer(gtx, &d.next, th.Text(rime.Body, th.Fg2, "This one lies on the first. Close it, and the first comes back to its place.").Layout)
}
