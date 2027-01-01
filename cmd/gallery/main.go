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

	"github.com/vuon9/rime"
)

func main() {
	fast := flag.Bool("speed", false, "print how many frames a second each page gets, and quit")
	wide := flag.Int("width", 1180, "of the window")
	high := flag.Int("height", 800, "of the window")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Title(title), app.Size(unit.Dp(*wide), unit.Dp(*high)), app.MinSize(420, 400))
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
	size, gap               int
	opacity                 int
	scheme                  int // 0 for the gallery's own colors, then those of rime.Schemes
	code                    int // 0 for rime's own code colors, then those of rime.CodeThemes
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
	group      string // the title over it in the column, when it starts a group
}

type gallery struct {
	shaper *text.Shaper
	th     *rime.Theme
	look   look
	page   int
	opened bool // not by a click in the side column, which may have to scroll to it

	btns         map[string]*widget.Clickable
	lists        map[string]*rime.Scroll
	on           map[string]bool
	picked       map[string]int
	menus        map[string]*rime.Menu
	toasts       rime.Toasts
	finder       rime.Find // Cmd-F, on every page
	dialog       rime.Dialog
	invite, find rime.Field // in dialogs of the Feedback page
	palette      rime.Palette
	spot         rime.Spotlight
	then         func()        // what the dialog\'s action does
	other        func()        // and its other button
	body         layout.Widget // what is in it
	iconSearch   rime.Field
	rename       rime.Field
	charts       []*rime.Chart
	filters      [2]int // what is picked over the first two charts

	parts      parts
	pops       runFilters
	lookup     lookup
	boxes      boxes
	areas      areas
	navigation navigation
	menubar    menubar
	drawers    drawers
	column     rime.SideColumn
	schemes    map[schemeKey]schemeLook
	near       map[string]*rime.Ease // from the scene of a scheme to its close-up
	codeColors []rime.CodeColors     // each choice of look.code
	codes      codes
	people     people
	bars       bars
	work       work
	upload     upload
	alerts     []*rime.Alert
	links      []*link
	link       string // the open one
	agent      agent
	form       form
	runs       runs
	files      []*rime.Code
	file       int
	opacity    widget.Float
	textSize   int
}

func newGallery() *gallery {
	g := &gallery{
		shaper:     newShaper(),
		look:       look{corner: slices.Index(rime.AllCorners, ""), opacity: rime.DefaultOpacity},
		btns:       map[string]*widget.Clickable{},
		lists:      map[string]*rime.Scroll{},
		on:         map[string]bool{"smooth": true, "switch on": true, "no switch on": true, "backup": true, "no backup": true, "toggle on": true, "check on": true, "in Letters": true, "builds": true, "asked": true, "Bold": true, "column Owner": true, "day Monday": true, "day Tuesday": true, "day Wednesday": true, "day Friday": true, "column Status": true, "no check on": true, "notify": true, "thinking": true},
		picked:     map[string]int{},
		menus:      map[string]*rime.Menu{},
		schemes:    map[schemeKey]schemeLook{},
		near:       map[string]*rime.Ease{},
		parts:      newParts(),
		pops:       newFilters(),
		lookup:     newLookup(),
		boxes:      newBoxes(),
		areas:      newAreas(),
		invite:     rime.Field{Label: "Email", Hint: "nora@example.com", Check: wantAt},
		find:       rime.Field{Hint: "Find", Icon: "search"},
		navigation: newNavigation(),
		menubar:    menubar{side: true},
		drawers:    newDrawers(),
		codes:      newCodes(),
		people:     newPeople(),
		bars:       newBars(),
		alerts:     newAlerts(),
		charts:     newCharts(),
		links:      newLinks(),
		agent:      newAgent(),
		form:       newForm(),
		runs:       newRuns(),
		files:      newFiles(),
		iconSearch: rime.Field{Hint: "Search", Icon: "search", Small: true},
		rename:     rime.Field{Label: "Name"},
		column:     rime.SideColumn{Title: "Pages"},
		palette:    rime.Palette{Hint: "What do you want to do?"},
		spot:       rime.Spotlight{Hint: "Go to a page", Open: true},
	}
	g.textSize = 14
	g.retheme()
	return g
}

func (g *gallery) retheme() {
	dark := g.look.dark == 0
	g.th = rime.New(dark, g.shaper, rime.Accent{})
	if g.look.scheme > 0 {
		g.th.SetScheme(rime.Schemes[g.look.scheme-1])
	}
	if g.look.hue < len(hues) { // else it is the scheme's
		g.th.Accent = rime.NewAccent(hues[g.look.hue].c, dark)
	}
	if g.look.room < len(rooms) {
		g.th.SetRoom(rooms[g.look.room])
	}
	g.th.SetOpacity(g.look.opacity)
	g.codeRetheme()
	rime.SetCorners(rime.AllCorners[g.look.corner])
	rime.SetSize(rime.AllSizes[g.look.size])
	rime.SetGap(rime.AllGaps[g.look.gap])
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

func (g *gallery) list(key string) *rime.Scroll {
	if g.lists[key] == nil {
		g.lists[key] = new(rime.Scroll)
	}
	return g.lists[key]
}

// scrolled lays out a page that scrolls, its rows no wider than wide and in
// the middle of the pane.
func (g *gallery) scrolled(gtx layout.Context, l *rime.Scroll, wide unit.Dp, n int, row layout.ListElement) layout.Dimensions {
	return g.th.Scroll(gtx, l, n, func(gtx layout.Context, i int) layout.Dimensions {
		side := max((gtx.Constraints.Max.X-gtx.Dp(wide))/2, gtx.Dp(rime.SpaceXL))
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
	g.opened = true
}

// ask opens the dialog; then runs when its action is taken.
func (g *gallery) ask(d rime.Dialog, then func()) { g.askWith(d, nil, then, nil) }

// askWith is ask with body in the dialog, and other for its second way out.
func (g *gallery) askWith(d rime.Dialog, body layout.Widget, then, other func()) {
	g.dialog, g.body, g.then, g.other = d, body, then, other
	g.dialog.Show()
}

func (g *gallery) pages() []page {
	var all []page
	group := func(title string, ps ...page) {
		ps[0].group = title
		all = append(all, ps...)
	}
	// The groups and names of the docs, where a page of the docs has them.
	group("Controls",
		g.sheet("Buttons", "play", g.buttons), g.sheet("Text fields", "rename", g.fields), g.sheet("Choices", "checkbox_checked", g.choices),
		g.sheet("Tabs", "window_console", g.views), g.sheet("Sliders", "filter", g.values), g.sheet("Dates and times", "calendar_ltr", g.dates),
		g.sheet("Colors", "image", g.colors), g.sheet("Menus", "more_horizontal", g.menuRows), g.sheet("Popovers", "window_new", g.popovers))
	group("Layout",
		g.sheet("Cards", "notebook", g.cards), g.sheet("Side column", "panel_left_contract", g.sideRows), g.sheet("Lists", "list", g.listRows),
		page{name: "Charts", icon: "data_bar_vertical", draw: g.chartPage})
	group("Feedback and content",
		page{name: "Feedback", icon: "alert", draw: g.feedbackPage}, g.sheet("Text", "wrap_text", g.text),
		page{name: "Icons", icon: "sparkle", draw: g.iconPage})
	group("Put together",
		page{name: "Agent chat", icon: "chat", draw: g.agentPage}, page{name: "Form", icon: "document_edit", draw: g.formPage},
		page{name: "Table", icon: "task_list_ltr", draw: g.runsPage}, page{name: "Code", icon: "document_text", draw: g.codePage},
		page{name: "Command palette", icon: "search", draw: g.palettePage}, page{name: "Spotlight", icon: "search", draw: g.spotlightPage}, page{name: "Color schemes", icon: "image", draw: g.schemePage},
		page{name: "Code colors", icon: "document_text", draw: g.codeThemePage},
		page{name: "Settings", icon: "settings", draw: g.settingsPage})
	return all
}

func (g *gallery) layout(gtx layout.Context) layout.Dimensions {
	was := g.look
	pages := g.pages()
	names := make([]string, len(pages))
	for i, p := range pages {
		names[i] = p.name
	}
	at := g.page
	nav := g.choice(gtx, "page", &g.page, names)
	if g.page != at {
		g.column.Open = false
	}
	theme := g.choice(gtx, "theme", &g.look.dark, themes)
	if was != g.look {
		g.retheme()
	}

	rime.SetSmoothScroll(g.on["smooth"])

	th := g.th
	th.Glide, th.NoLoop = g.on["glide"], g.on["noloop"]
	th.Begin(gtx)
	defer th.End(gtx)
	th.Backdrop(gtx, false)
	window := func(gtx layout.Context) layout.Dimensions {
		return th.SideColumn(gtx, &g.column,
			func(gtx layout.Context) layout.Dimensions { return g.side(gtx, pages, nav, theme) },
			func(gtx layout.Context) layout.Dimensions { return pages[g.page].draw(gtx) })
	}
	g.drawerRoom(gtx).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		if g.on["behind"] {
			return th.Behind(gtx, window)
		}
		return window(gtx)
	})
	g.drawerLayer(gtx)
	top := gtx
	top.Constraints.Min = top.Constraints.Max
	g.runUpload(gtx)
	if g.toasts.Most = 0; g.on["two toasts"] {
		g.toasts.Most = 2
	}
	layout.NE.Layout(top, func(gtx layout.Context) layout.Dimensions { return th.ToastStack(gtx, &g.toasts) })
	th.Find(gtx, &g.finder)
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
	pad := rime.SpaceM
	inset := func(in layout.Inset, w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions { return in.Layout(gtx, w) })
	}
	list := g.list("pages")
	if p := list.Position; g.opened && p.Count > 0 {
		g.opened = false
		if g.page < p.First || g.page >= p.First+p.Count-1 {
			list.ScrollTo(max(g.page-1, 0))
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	if to, p := th.Arrows(gtx, nav, g.page, false), list.Position; to >= 0 && (to <= p.First || to >= p.First+p.Count-1) {
		list.ScrollTo(max(min(to, p.First), to-p.Count+3)) // only what is laid out has the keys
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		inset(layout.Inset{Top: rime.SpaceL, Bottom: rime.SpaceXS, Left: rime.SpaceXL}, func(gtx layout.Context) layout.Dimensions { // the logo is over the icons, and the name over theirs
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return logo(gtx, 22) }),
				layout.Rigid(layout.Spacer{Width: rime.SpaceS}.Layout),
				layout.Rigid(th.Strong(rime.Subtitle, th.Fg1, "rime").Layout))
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return th.Scroll(gtx, list, len(pages), func(gtx layout.Context, i int) layout.Dimensions {
				p := pages[i]
				return layout.Inset{Left: pad, Right: pad}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					row := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.NavItem(gtx, nav[i], p.icon, p.name, "", false, i == g.page)
					})
					if p.group == "" {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, row)
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						inset(layout.Inset{Top: rime.SpaceM, Bottom: rime.SpaceSNudge, Left: rime.SpaceM}, th.Line(rime.Caption, th.Fg3, p.group).Layout), row)
				})
			})
		}),
		inset(layout.UniformInset(pad), func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return th.SegmentedFill(gtx, theme, themes, nil, g.look.dark)
		}))
}

// pane is a pane of glass with a title bar over what fills it.
func (g *gallery) pane(gtx layout.Context, title string, body layout.Widget, acts ...layout.FlexChild) layout.Dimensions {
	return g.th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return g.th.TitleBar(gtx, g.th.PaneTitle(title), acts...) }),
			layout.Flexed(1, body))
	})
}
