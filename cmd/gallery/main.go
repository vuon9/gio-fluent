// Command gallery shows every control of gio-fluent on one page, live, in
// light and dark, with a choice of accents and corners.
package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"slices"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	fluent "github.com/vuon9/gio-fluent"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("gio-fluent gallery"), app.Size(980, 760), app.MinSize(720, 480))
		if err := run(w); err != nil {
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
			g.layout(app.NewContext(&ops, e))
			e.Frame(&ops)
		}
	}
}

// hues are the accents to pick from, as an app would bring its own.
var hues = []struct {
	name string
	c    color.NRGBA
}{
	{"Blue", color.NRGBA{R: 0x0f, G: 0x6c, B: 0xbd, A: 0xff}},
	{"Green", color.NRGBA{R: 0x0e, G: 0x7a, B: 0x43, A: 0xff}},
	{"Violet", color.NRGBA{R: 0x6b, G: 0x4f, B: 0xc8, A: 0xff}},
	{"Rose", color.NRGBA{R: 0xb5, G: 0x37, B: 0x63, A: 0xff}},
}

func accent(c color.NRGBA, dark bool) fluent.Accent {
	white, black := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, color.NRGBA{A: 0xff}
	a := fluent.Accent{Brand: c, BrandHover: toward(c, black, .15), BrandFg: toward(c, black, .1), OnBrand: white}
	if dark {
		a.BrandHover, a.BrandFg = toward(c, white, .12), toward(c, white, .55)
	}
	a.BrandBg, a.Select, a.Bubble = c, c, c
	a.BrandBg.A, a.Select.A, a.Bubble.A = 0x38, 0x50, 0x50
	return a
}

// toward is c moved by share of the way to to.
func toward(c, to color.NRGBA, share float32) color.NRGBA {
	f := func(a, b uint8) uint8 { return uint8(float32(a) + (float32(b)-float32(a))*share) }
	return color.NRGBA{R: f(c.R, to.R), G: f(c.G, to.G), B: f(c.B, to.B), A: 0xff}
}

type gallery struct {
	shaper    *text.Shaper
	th        *fluent.Theme
	dark, hue int
	corner    int

	btns   map[string]*widget.Clickable
	page   widget.List
	scroll *material.Theme // for the page's scrollbar only
	on     map[string]bool
	picked map[string]int
	menus  map[string]*fluent.Menu
	ctx    fluent.ContextMenu
	tabs   fluent.Tabs
	names  []string // the tabs
	slider widget.Float
	editor widget.Editor
	toasts fluent.Toasts
}

func newGallery() *gallery {
	g := &gallery{
		shaper: fluent.NewShaper(),
		corner: slices.Index(fluent.AllCorners, ""),
		scroll: material.NewTheme(),
		btns:   map[string]*widget.Clickable{},
		on:     map[string]bool{"switch on": true, "toggle on": true},
		picked: map[string]int{},
		menus:  map[string]*fluent.Menu{},
		names:  []string{"Files", "Changes", "server.go"},
	}
	g.page.Axis = layout.Vertical
	g.slider.Value = .4
	g.retheme()
	return g
}

func (g *gallery) retheme() {
	dark := g.dark == 1
	g.th = fluent.New(dark, g.shaper, accent(hues[g.hue].c, dark))
	g.th.SetRoom(fluent.RoomPlain)
	fluent.SetCorners(fluent.AllCorners[g.corner])
}

func (g *gallery) btn(key string) *widget.Clickable {
	if g.btns[key] == nil {
		g.btns[key] = new(widget.Clickable)
	}
	return g.btns[key]
}

func (g *gallery) menu(key string) *fluent.Menu {
	if g.menus[key] == nil {
		g.menus[key] = new(fluent.Menu)
	}
	return g.menus[key]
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

func (g *gallery) layout(gtx layout.Context) layout.Dimensions {
	themes, names := []string{"Light", "Dark"}, make([]string, len(hues))
	for i, h := range hues {
		names[i] = h.name
	}
	was := [3]int{g.dark, g.hue, g.corner}
	dark := g.choice(gtx, "theme", &g.dark, themes)
	hue := g.choice(gtx, "accent", &g.hue, names)
	corner := g.choice(gtx, "corners", &g.corner, fluent.CornerNames)
	if was != [3]int{g.dark, g.hue, g.corner} {
		g.retheme()
	}

	th := g.th
	th.Begin(gtx)
	defer th.End(gtx)
	th.Backdrop(gtx, false)
	bar := func(gtx layout.Context) layout.Dimensions {
		gap := layout.Rigid(layout.Spacer{Width: 12}.Layout)
		return th.TitleBar(gtx, th.PaneTitle("gio-fluent"),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.ToastBell(gtx, &g.toasts) }), gap,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Chips(gtx, hue, names, g.hue, nil) }), gap,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.Segmented(gtx, corner, fluent.CornerNames, fluent.CornerNames, g.corner)
			}), gap,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.Segmented(gtx, dark, themes, themes, g.dark)
			}))
	}
	rows := g.rows()
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(bar),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			list := material.List(g.scroll, &g.page)
			list.Indicator.Color, list.Indicator.HoverColor = th.Pressed, th.Fg3
			return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
				return g.row(gtx, rows[i])
			})
		}))
	gtx.Constraints.Min = gtx.Constraints.Max
	return layout.NE.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.ToastStack(gtx, &g.toasts) })
}

// row is one line of the page: a control's name, as in the code, and the
// control in its states. With no states it is a heading.
type row struct {
	name   string
	states []layout.Widget
}

func (g *gallery) row(gtx layout.Context, r row) layout.Dimensions {
	th := g.th
	if r.states == nil {
		return layout.Inset{Top: 24, Bottom: 4, Left: 24}.Layout(gtx, th.Strong(fluent.Subtitle, th.Fg1, r.name).Layout)
	}
	return layout.Inset{Top: 8, Bottom: 8, Left: 24, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(150), gtx.Dp(150)
				return th.Line(fluent.List, th.Fg3, r.name).Layout(gtx)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				kids := make([]layout.FlexChild, 0, 2*len(r.states))
				for _, w := range r.states {
					kids = append(kids, layout.Rigid(w), layout.Rigid(layout.Spacer{Width: 12}.Layout))
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
			}))
	})
}

func (g *gallery) rows() []row {
	rows := []row{{name: "Text"}, g.text(), {name: "Buttons"}}
	rows = append(rows, g.buttons()...)
	rows = append(rows, row{name: "Choices"})
	rows = append(rows, g.choices()...)
	rows = append(rows, row{name: "Menus"})
	rows = append(rows, g.menuRows()...)
	rows = append(rows, row{name: "Lists and panes"})
	rows = append(rows, g.panes()...)
	rows = append(rows, row{name: "Status"})
	rows = append(rows, g.status()...)
	rows = append(rows, row{name: "Icons"}, row{"Icon", []layout.Widget{g.icons}})
	return rows
}

func (g *gallery) text() row {
	th := g.th
	return row{"Text, Strong", []layout.Widget{
		th.Text(fluent.Caption, th.Fg1, "Caption").Layout, th.Text(fluent.Body, th.Fg1, "Body").Layout,
		th.Text(fluent.Subtitle, th.Fg1, "Subtitle").Layout, th.Strong(fluent.Title, th.Fg1, "Title").Layout,
		th.Text(fluent.Body, th.Fg2, "Fg2").Layout, th.Text(fluent.Body, th.Fg3, "Fg3").Layout,
		th.Text(fluent.Body, th.Disabled, "Disabled").Layout, th.Text(fluent.Body, th.BrandFg, "BrandFg").Layout,
	}}
}

func (g *gallery) buttons() []row {
	th := g.th
	kinds := []string{"Standard", "Primary", "Subtle"}
	var full, withIcon, icon, small []layout.Widget
	for k, name := range kinds {
		kind := fluent.Kind(k)
		full = append(full, func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, g.btn(name), kind, "", name) })
		withIcon = append(withIcon, func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, g.btn("icon "+name), kind, "add", name)
		})
		icon = append(icon, func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, g.btn("only "+name), kind, "settings", name, false)
		})
		small = append(small, func(gtx layout.Context) layout.Dimensions {
			return th.SmallButton(gtx, g.btn("small "+name), kind, name)
		})
	}
	toggle := func(key, title string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			if g.btn(key).Clicked(gtx) {
				g.on[key] = !g.on[key]
			}
			return th.SmallIconToggle(gtx, g.btn(key), "pin", title, false, g.on[key])
		}
	}
	return []row{
		{"Button", append(full, withIcon...)},
		{"IconButton", icon},
		{"SmallButton", small},
		{"SmallIconButton", []layout.Widget{
			func(gtx layout.Context) layout.Dimensions {
				return th.SmallIconButton(gtx, g.btn("small icon"), "copy", "Copy", false)
			},
			func(gtx layout.Context) layout.Dimensions { return th.SmallIconOff(gtx, "copy") },
		}},
		{"SmallIconToggle", []layout.Widget{toggle("toggle off", "Pin"), toggle("toggle on", "Unpin")}},
	}
}

func (g *gallery) choices() []row {
	th := g.th
	flip := func(key string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			if g.btn(key).Clicked(gtx) {
				g.on[key] = !g.on[key]
			}
			return th.Switch(gtx, g.btn(key), g.on[key])
		}
	}
	pick := func(group string, labels []string, draw func(gtx layout.Context, bs []*widget.Clickable, picked int) layout.Dimensions) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			p := g.picked[group]
			bs := g.choice(gtx, group, &p, labels)
			g.picked[group] = p
			return draw(gtx, bs, p)
		}
	}
	views := []string{"List", "Board", "Timeline"}
	return []row{
		{"Switch", []layout.Widget{flip("switch off"), flip("switch on")}},
		{"Slider", []layout.Widget{
			func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, &g.slider, 200) },
			func(gtx layout.Context) layout.Dimensions {
				return th.Text(fluent.Body, th.Fg2, fmt.Sprintf("%.0f%%", g.slider.Value*100)).Layout(gtx)
			},
		}},
		{"Segmented", []layout.Widget{pick("seg", views, func(gtx layout.Context, bs []*widget.Clickable, p int) layout.Dimensions {
			return th.Segmented(gtx, bs, views, views, p)
		})}},
		{"SegmentedFill", []layout.Widget{pick("fill", views, func(gtx layout.Context, bs []*widget.Clickable, p int) layout.Dimensions {
			gtx.Constraints.Max.X = gtx.Dp(360)
			return th.SegmentedFill(gtx, bs, views, nil, p)
		})}},
		{"Chips", []layout.Widget{pick("chips", views, func(gtx layout.Context, bs []*widget.Clickable, p int) layout.Dimensions {
			return th.Chips(gtx, bs, views, p, []bool{false, false, true})
		})}},
		{"CornerTile", []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			return th.CornerTile(gtx, g.btn("tile"), fluent.AllCorners[g.corner], fluent.CornerNames[g.corner], true)
		}}},
		{"Editor", []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(300), gtx.Dp(300)
			return th.Card(gtx, th.Editor(&g.editor, "Write something").Layout)
		}}},
	}
}

var menuItems = []fluent.MenuItem{
	{Label: "Session", Heading: true},
	{Icon: "rename", Label: "Rename", Key: "F2"},
	{Icon: "pin", Label: "Pin", Hint: "Keeps it at the top of the list"},
	{Icon: "folder", Label: "Move to", Sub: []fluent.MenuItem{{Label: "Work"}, {Label: "Personal"}}},
	{Icon: "delete", Label: "Delete", Danger: true},
}

func (g *gallery) menuRows() []row {
	th := g.th
	sizes := []fluent.MenuItem{{Label: "Small"}, {Label: "Medium"}, {Label: "Large"}}
	sizes[g.picked["size"]].Checked = true
	return []row{
		{"Menu", []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			d, i := th.Menu(gtx, g.menu("size"), "", sizes[g.picked["size"]].Label, sizes, false)
			if i >= 0 {
				g.picked["size"] = i
			}
			return d
		}}},
		{"IconMenu", []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			d, _ := th.IconMenu(gtx, g.menu("more"), "more_horizontal", false, menuItems)
			return d
		}}},
		{"Context", []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Context(gtx, &g.ctx, "row", func() []fluent.MenuItem { return menuItems }, func(gtx layout.Context) layout.Dimensions {
				return th.Card(gtx, th.Text(fluent.Body, th.Fg2, "Right-click here").Layout)
			})
			return d
		}}},
	}
}

func (g *gallery) panes() []row {
	th := g.th
	wide := func(w unit.Dp, draw layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(w))
			return draw(gtx)
		}
	}
	return []row{
		{"TabRow", []layout.Widget{wide(480, g.tabRow)}},
		{"NavItem", []layout.Widget{wide(240, func(gtx layout.Context) layout.Dimensions {
			names, icons := []string{"Sessions", "Activity", "Settings"}, []string{"chat", "pulse", "settings"}
			p := g.picked["nav"]
			bs := g.choice(gtx, "nav", &p, names)
			g.picked["nav"] = p
			kids := make([]layout.FlexChild, len(bs))
			for i, b := range bs {
				kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.NavItem(gtx, b, icons[i], names[i], []string{"12", "", ""}[i], i == 1, i == p)
				})
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		})}},
		{"Section", []layout.Widget{wide(300, func(gtx layout.Context) layout.Dimensions {
			if g.btn("section").Clicked(gtx) {
				g.on["folded"] = !g.on["folded"]
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Section(gtx, g.btn("section"), "Details", g.on["folded"])
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if g.on["folded"] {
						return layout.Dimensions{}
					}
					return layout.Inset{Left: 26}.Layout(gtx, th.Text(fluent.Body, th.Fg2, "What the section holds").Layout)
				}))
		})}},
		{"Confirm", []layout.Widget{wide(480, func(gtx layout.Context) layout.Dimensions {
			return th.Confirm(gtx, "Remove this session?", "Remove", g.btn("yes"), g.btn("no"))
		})}},
		{"Card", []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			return th.Card(gtx, th.Text(fluent.Body, th.Fg1, "A raised surface").Layout)
		}}},
		{"Float", []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			return th.Float(gtx, fluent.Clear, layout.UniformInset(12), th.Text(fluent.Body, th.Fg1, "Frosted glass").Layout)
		}}},
		{"Divider", []layout.Widget{wide(300, func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) })}},
	}
}

func (g *gallery) tabRow(gtx layout.Context) layout.Dimensions {
	if i := g.tabs.Clicked(gtx, len(g.names)); i >= 0 {
		g.picked["tab"] = i
	}
	if i := g.tabs.Closed(gtx, len(g.names)); i >= 0 {
		g.names = slices.Delete(g.names, i, i+1)
		if i <= g.picked["tab"] {
			g.picked["tab"] = max(g.picked["tab"]-1, 0)
		}
	}
	tabs := make([]fluent.Tab, len(g.names))
	for i, n := range g.names {
		tabs[i] = fluent.Tab{Label: n, Close: n == "server.go", Dot: n == "Changes"}
	}
	return g.th.TabRow(gtx, &g.tabs, tabs, g.picked["tab"])
}

func (g *gallery) status() []row {
	th := g.th
	toast := func(label string, t fluent.Toast) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			if g.btn(label).Clicked(gtx) {
				g.toasts.Add(t)
			}
			return th.Button(gtx, g.btn(label), fluent.Standard, "", label)
		}
	}
	meter := func(frac float32) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = gtx.Dp(120)
			return th.Meter(gtx, frac)
		}
	}
	badge := func(label string, bg, fg color.NRGBA) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, label, bg, fg) }
	}
	return []row{
		{"Badge", []layout.Widget{badge("New", th.BrandBg, th.BrandFg), badge("Waiting", th.WarnBg, th.Warning), badge("Failed", th.DangerBg, th.Danger)}},
		{"Meter", []layout.Widget{meter(.4), meter(.9)}},
		{"Ring", []layout.Widget{
			func(gtx layout.Context) layout.Dimensions { return th.Ring(gtx, 20, .4) },
			func(gtx layout.Context) layout.Dimensions { return th.Ring(gtx, 20, .9) },
		}},
		{"Spinner", []layout.Widget{func(gtx layout.Context) layout.Dimensions { return th.Spinner(gtx, 20) }}},
		{"ToastStack", []layout.Widget{
			toast("Show a note", fluent.Toast{Text: "Saved to your notes", For: 5 * time.Second}),
			toast("Show an error", fluent.Toast{Err: true, Text: "The server did not answer", Action: "Dismiss it", Do: func() {}}),
		}},
	}
}

// icons is a grid of every icon over its name.
func (g *gallery) icons(gtx layout.Context) layout.Dimensions {
	th, names := g.th, fluent.IconNames()
	cell := image.Pt(gtx.Dp(104), gtx.Dp(56))
	cols := max(gtx.Constraints.Max.X/cell.X, 1)
	for i, n := range names {
		at := op.Offset(image.Pt(i%cols*cell.X, i/cols*cell.Y)).Push(gtx.Ops)
		c := gtx
		c.Constraints = layout.Exact(cell)
		layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(c,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return fluent.Icon(gtx, n, 20, th.Fg1) }),
			layout.Rigid(layout.Spacer{Height: 4}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = 0
				return th.Line(10, th.Fg3, n).Layout(gtx)
			}))
		at.Pop()
	}
	return layout.Dimensions{Size: image.Pt(cols*cell.X, (len(names)+cols-1)/cols*cell.Y)}
}
