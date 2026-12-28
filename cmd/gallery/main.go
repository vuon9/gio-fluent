// Command gallery shows rime live: every control on its own, and what
// they make together, a chat with an agent, a form, a table and settings.
package main

import (
	"flag"
	"image"
	"image/color"
	"log"
	"os"
	"slices"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/vuon9/rime"
)

func main() {
	fast := flag.Bool("speed", false, "print how many frames a second each page gets, and quit")
	wide := flag.Int("width", 1180, "of the window")
	high := flag.Int("height", 800, "of the window")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Title("rime gallery"), app.Size(unit.Dp(*wide), unit.Dp(*high)), app.MinSize(900, 560))
		show := run
		if *fast {
			show = speed
		}
		if err := show(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	g := newGallery()
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			top := image.Pt(0, gtx.Dp(header))
			gtx.Constraints = layout.Exact(e.Size.Sub(top))
			below := op.Offset(top).Push(&ops)
			g.layout(gtx)
			below.Pop()
			e.Frame(&ops)
		}
	}
}

// look is what the Settings page changes.
type look struct {
	dark, hue, corner, room int
	opacity                 int
}

var (
	themes = []string{"Dark", "Light"}
	rooms  = []rime.Room{rime.RoomSky, rime.RoomDusk, rime.RoomAurora, rime.RoomPlain}
	walls  = []string{"Sky", "Dusk", "Aurora", "Plain"}
)

// hues are the accents to pick from, as an app would bring its own.
var hues = []struct {
	name string
	c    color.NRGBA
}{
	{"Blue", color.NRGBA{R: 0x3a, G: 0x63, B: 0xd8, A: 0xff}},
	{"Green", color.NRGBA{R: 0x18, G: 0x7a, B: 0x49, A: 0xff}},
	{"Violet", color.NRGBA{R: 0x6b, G: 0x4f, B: 0xc8, A: 0xff}},
	{"Rose", color.NRGBA{R: 0xb5, G: 0x37, B: 0x63, A: 0xff}},
}

// page is one entry of the side column. Its draw gets the room beside the
// column and puts its own panes there.
type page struct {
	name, icon string
	draw       func(gtx layout.Context) layout.Dimensions
}

type gallery struct {
	shaper *text.Shaper
	th     *rime.Theme
	look   look
	page   int

	btns       map[string]*widget.Clickable
	lists      map[string]*widget.List
	scroll     *material.Theme // for the scrollbars only
	on         map[string]bool
	picked     map[string]int
	menus      map[string]*rime.Menu
	toasts     rime.Toasts
	dialog     rime.Dialog
	palette    rime.Palette
	then       func()        // what the dialog\'s action does
	other      func()        // and its other button
	body       layout.Widget // what is in it
	iconSearch rime.Field
	rename     rime.Field

	parts    parts
	alerts   []*rime.Alert
	links    []*link
	link     string // the open one
	agent    agent
	form     form
	runs     runs
	files    []*rime.Code
	file     int
	opacity  widget.Float
	textSize int
}

func newGallery() *gallery {
	g := &gallery{
		shaper:     newShaper(),
		look:       look{corner: slices.Index(rime.AllCorners, ""), opacity: rime.DefaultOpacity},
		btns:       map[string]*widget.Clickable{},
		lists:      map[string]*widget.List{},
		scroll:     material.NewTheme(),
		on:         map[string]bool{"switch on": true, "toggle on": true, "check on": true, "notify": true, "thinking": true},
		picked:     map[string]int{},
		menus:      map[string]*rime.Menu{},
		parts:      newParts(),
		alerts:     newAlerts(),
		links:      newLinks(),
		agent:      newAgent(),
		form:       newForm(),
		runs:       newRuns(),
		files:      newFiles(),
		iconSearch: rime.Field{Hint: "Search", Icon: "search", Small: true},
		rename:     rime.Field{Label: "Name"},
		palette:    rime.Palette{Hint: "What do you want to do?"},
	}
	g.textSize = 14
	g.retheme()
	return g
}

func (g *gallery) retheme() {
	dark := g.look.dark == 0
	g.th = rime.New(dark, g.shaper, rime.NewAccent(hues[g.look.hue].c, dark))
	g.th.SetRoom(rooms[g.look.room])
	g.th.SetOpacity(g.look.opacity)
	rime.SetCorners(rime.AllCorners[g.look.corner])
}

func (g *gallery) btn(key string) *widget.Clickable {
	if g.btns[key] == nil {
		g.btns[key] = new(widget.Clickable)
	}
	return g.btns[key]
}

func (g *gallery) menu(key string) *rime.Menu {
	if g.menus[key] == nil {
		g.menus[key] = new(rime.Menu)
	}
	return g.menus[key]
}

func (g *gallery) list(key string) *widget.List {
	if g.lists[key] == nil {
		g.lists[key] = &widget.List{List: layout.List{Axis: layout.Vertical}}
	}
	return g.lists[key]
}

// scrolled lays out a page that scrolls, its rows no wider than wide and in
// the middle of the pane.
func (g *gallery) scrolled(gtx layout.Context, l *widget.List, wide unit.Dp, n int, row layout.ListElement) layout.Dimensions {
	list := material.List(g.scroll, l)
	list.AnchorStrategy = material.Overlay
	list.Indicator.Color, list.Indicator.HoverColor = g.th.Pressed, g.th.Fg3
	return list.Layout(gtx, n, func(gtx layout.Context, i int) layout.Dimensions {
		side := max((gtx.Constraints.Max.X-gtx.Dp(wide))/2, gtx.Dp(24))
		at := op.Offset(image.Pt(side, 0)).Push(gtx.Ops)
		full := gtx.Constraints.Max.X
		gtx.Constraints.Max.X -= 2 * side
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
		d := row(gtx, i)
		at.Pop()
		d.Size.X = full
		return d
	})
}

// choice is the buttons of a group and the one picked, after its clicks.
func (g *gallery) choice(gtx layout.Context, group string, picked *int, labels []string) []*widget.Clickable {
	bs := make([]*widget.Clickable, len(labels))
	for i, l := range labels {
		bs[i] = g.btn(group + l)
		if bs[i].Clicked(gtx) {
			*picked = i
		}
	}
	return bs
}

// pick is a field with a menu to pick one of labels.
func (g *gallery) pick(key string, picked *int, labels []string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		items := make([]rime.MenuItem, len(labels))
		for i, l := range labels {
			items[i] = rime.MenuItem{Label: l, Checked: i == *picked}
		}
		m := g.menu(key)
		m.Field, m.Right = true, true
		d, i := g.th.Menu(gtx, m, "", labels[*picked], items, false)
		if i >= 0 {
			*picked = i
			gtx.Execute(op.InvalidateCmd{})
		}
		return d
	}
}

// flip is a switch that keeps itself.
func (g *gallery) flip(key string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if g.btn(key).Clicked(gtx) {
			g.on[key] = !g.on[key]
		}
		return g.th.Switch(gtx, g.btn(key), g.on[key])
	}
}

// open goes to the page of that name.
func (g *gallery) open(name string) {
	g.page = slices.IndexFunc(g.pages(), func(p page) bool { return p.name == name })
}

// ask opens the dialog; then runs when its action is taken.
func (g *gallery) ask(d rime.Dialog, then func()) { g.askWith(d, nil, then, nil) }

// askWith is ask with body in the dialog, and other for its second way out.
func (g *gallery) askWith(d rime.Dialog, body layout.Widget, then, other func()) {
	g.dialog, g.body, g.then, g.other = d, body, then, other
	g.dialog.Show()
}

func (g *gallery) pages() []page {
	return []page{
		{"Controls", "wrench", g.controls}, {"Feedback", "alert", g.feedbackPage}, {"Icons", "sparkle", g.iconPage},
		{"Agent chat", "chat", g.agentPage}, {"Form", "document_edit", g.formPage},
		{"Table", "task_list_ltr", g.runsPage}, {"Code", "document_text", g.codePage}, {"Command palette", "search", g.palettePage}, {"Settings", "settings", g.settingsPage},
	}
}

func (g *gallery) layout(gtx layout.Context) layout.Dimensions {
	was := g.look
	pages := g.pages()
	names := make([]string, len(pages))
	for i, p := range pages {
		names[i] = p.name
	}
	nav := g.choice(gtx, "page", &g.page, names)
	theme := g.choice(gtx, "theme", &g.look.dark, themes)
	if was != g.look {
		g.retheme()
	}

	th := g.th
	th.Begin(gtx)
	defer th.End(gtx)
	th.Backdrop(gtx, false)
	layout.UniformInset(th.Gap()).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = gtx.Dp(216)
				return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions { return g.side(gtx, pages, nav, theme) })
			}),
			layout.Rigid(layout.Spacer{Width: th.Gap()}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return pages[g.page].draw(gtx)
			}))
	})
	top := gtx
	top.Constraints.Min = top.Constraints.Max
	layout.NE.Layout(top, func(gtx layout.Context) layout.Dimensions { return th.ToastStack(gtx, &g.toasts) })
	switch th.Dialog(gtx, &g.dialog, g.body) {
	case rime.Agreed:
		g.then()
		gtx.Execute(op.InvalidateCmd{})
	case rime.TookOther:
		g.other()
		gtx.Execute(op.InvalidateCmd{})
	}
	g.paletteLayer(gtx)
	if was != g.look { // changed on the Settings page or by the palette, in this frame
		g.retheme()
		gtx.Execute(op.InvalidateCmd{})
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

// side is the column with the pages, the parts first and then what they make.
func (g *gallery) side(gtx layout.Context, pages []page, nav, theme []*widget.Clickable) layout.Dimensions {
	th := g.th
	head := func(s string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 16, Bottom: 6, Left: 12}.Layout(gtx, th.Line(rime.Caption, th.Fg3, s).Layout)
		})
	}
	kids := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Left: 12}.Layout(gtx, th.Strong(rime.Subtitle, th.Fg1, "rime").Layout)
		}),
		head("Parts"),
	}
	for i, p := range pages {
		if p.name == "Agent chat" {
			kids = append(kids, head("Put together"))
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.NavItem(gtx, nav[i], p.icon, p.name, "", false, i == g.page)
		}))
	}
	kids = append(kids, layout.Flexed(1, layout.Spacer{}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return th.SegmentedFill(gtx, theme, themes, nil, g.look.dark)
		}))
	return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	})
}

// pane is a pane of glass with a title bar over what fills it.
func (g *gallery) pane(gtx layout.Context, title string, body layout.Widget, acts ...layout.FlexChild) layout.Dimensions {
	return g.th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return g.th.TitleBar(gtx, g.th.PaneTitle(title), acts...) }),
			layout.Flexed(1, body))
	})
}
