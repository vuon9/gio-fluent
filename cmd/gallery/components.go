package main

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/vuon9/rime"
	"github.com/vuon9/rime/internal/gocode"
)

// parts is what the controls on their pages keep.
type parts struct {
	number                     rime.NumberField
	cost                       rime.NumberField
	weight                     rime.NumberField
	guests                     rime.NumberField
	noNumber                   rime.NumberField
	budgetNumber, round, seats rime.NumberField
	ctx                        rime.ContextMenu
	tabs, tall                 rime.Tabs
	names                      []string // the tabs
	slider                     widget.Float
	budget                     rime.StepSlider
	degrees                    rime.StepSlider
	speed, zoom                rime.StepSlider
	price                      rime.RangeSlider
	hours                      rime.RangeSlider
	marks, stop, swap          rime.RangeSlider
	least                      rime.RangeSlider
	level                      rime.StepSlider
	band                       rime.RangeSlider
	field, bad                 rime.Field
	off                        rime.Field
	many, mono                 rime.Field
	secret                     rime.Field
	left, typed                rime.Field
	paused, plan, terms        rime.Field
	fixed                      rime.Field // these can only be read
	fixedNumber                rime.NumberField
	fixedSteps                 rime.StepSlider
	grow, small                rime.Field
	inline, colored            rime.Field
	steps                      int
	radio                      int
	clock                      rime.TimePicker
	days                       [2]rime.DatePicker // a day alone, and with a time
	ranges                     [2]rime.DateRange  // the same
	color                      rime.ColorPicker   // in the page
	accent                     rime.ColorPicker   // opened by a button, as the two after it
	marker                     rime.ColorPicker
	label                      rime.ColorPicker
	tree                       rime.Tree
	remembers                  rime.CheckGroup
	surface, passage, goLine   rime.Selectable
	styled, heading            rime.Selectable // in several fonts
}

// swatches are the colors to pick with a click.
var swatches = []color.NRGBA{
	{R: 0xd1, G: 0x34, B: 0x38, A: 0xff}, {R: 0xe0, G: 0x7b, B: 0x1a, A: 0xff}, {R: 0xe8, G: 0xc2, B: 0x2c, A: 0xff},
	{R: 0x18, G: 0x7a, B: 0x49, A: 0xff}, {R: 0x2a, G: 0x9d, B: 0xa8, A: 0xff}, {R: 0x3a, G: 0x63, B: 0xd8, A: 0xff},
	{R: 0x6b, G: 0x4f, B: 0xc8, A: 0xff}, {R: 0xb5, G: 0x37, B: 0x63, A: 0xff}, {R: 0x6e, G: 0x6e, B: 0x78, A: 0xff},
}

func newParts() parts {
	p := parts{names: []string{"Files", "Changes", "Preview", "server.go"}, slider: widget.Float{Value: .4}, steps: 3,
		number: rime.NumberField{Field: rime.Field{Label: "Amount"}, Value: 100},
		cost:   rime.NumberField{Field: rime.Field{Before: "$"}, Value: 20, Max: 1000, Digits: 2}, weight: rime.NumberField{Field: rime.Field{Note: "kg"}, Value: 72.5, Max: 300, Step: .5},
		guests:       rime.NumberField{Field: rime.Field{Hint: "How many", Help: "1 to 10"}, Empty: true, Min: 1, Max: 10, Digits: -1},
		noNumber:     rime.NumberField{Value: 3},
		budgetNumber: rime.NumberField{Field: rime.Field{Before: "$"}, Value: 1250000, Step: 1000, Commas: true},
		round:        rime.NumberField{Field: rime.Field{Note: "min"}, Value: 7, Step: 5, Max: 120, Round: true, Wheel: true},
		seats:        rime.NumberField{Field: rime.Field{Help: "Type 50", CheckAt: rime.CheckOnLeave}, Value: 4, Min: 1, Max: 20, Digits: -1, Over: true},
		budget:       rime.StepSlider{Value: 60, Max: 200, Step: 5}, degrees: rime.StepSlider{Value: 4, Min: -20, Max: 20}, speed: rime.StepSlider{Value: 1, Min: .5, Max: 2, Step: .5},
		price: rime.RangeSlider{Values: []float64{40, 120}, Max: 200, Step: 5}, hours: rime.RangeSlider{Values: []float64{9, 17}, Max: 24, Gap: 4},
		least: rime.RangeSlider{Values: []float64{40, 120}, Max: 200, Step: 5, Fixed: []bool{true}},
		zoom:  rime.StepSlider{Value: 100, Min: 50, Max: 200, Step: 10, Marks: []float64{50, 100, 150, 200}},
		stop:  rime.RangeSlider{Values: []float64{30, 60}, Meet: rime.KnobsStop}, swap: rime.RangeSlider{Values: []float64{30, 60}, Meet: rime.KnobsSwap},
		marks: rime.RangeSlider{Values: []float64{20, 50, 80}, Gap: 5}, level: rime.StepSlider{Value: 35, Upright: true}, band: rime.RangeSlider{Values: []float64{30, 70}, Upright: true},
		field: rime.Field{Hint: "Write something"}, bad: rime.Field{Hint: "you@example.com", Err: "This is not an email address."},
		many:        rime.Field{Hint: "A few lines", Lines: 2},
		mono:        rime.Field{Lines: 3, Mono: true},
		left:        rime.Field{Hint: "Your email", CheckAt: rime.CheckOnLeave, Check: wantAt},
		typed:       rime.Field{Hint: "Your email", CheckAt: rime.CheckOnType, Check: wantAt},
		paused:      rime.Field{Hint: "Your email", CheckAt: rime.CheckOnType, Wait: 600 * time.Millisecond, Check: wantAt},
		fixedNumber: rime.NumberField{Value: 250, Field: rime.Field{Before: "$"}},
		fixedSteps:  rime.StepSlider{Value: 40},
		plan:        rime.Field{Label: "Plan", Help: "You can change it each month.", Required: true, CheckAt: rime.CheckOnLeave},
		terms:       rime.Field{Err: "You have to agree first."},
		secret:      rime.Field{Password: true},
		grow:        rime.Field{Hint: "It grows as you type", Lines: 1, MaxLines: 5},
		inline:      rime.Field{Label: "Key", Hint: "to check the signature", Inline: true, Mono: true},
		colored:     rime.Field{Label: "Show if", Inline: true, Mono: true, Colors: gocode.Line},
		small:       rime.Field{Hint: "Find", Icon: "search", Note: "3 of 12", Small: true},
		clock:       rime.TimePicker{Hour: 9, Minute: 30, Title: "Alarm"},
		days: [2]rime.DatePicker{{Title: "Due date"},
			{Title: "Reminder", WithTime: true, Value: time.Date(2027, 3, 12, 14, 0, 0, 0, time.Local)}},
		ranges: [2]rime.DateRange{{Title: "Holiday", Hint: "Any time"},
			{Title: "Booking", WithTime: true, From: time.Date(2027, 3, 9, 9, 0, 0, 0, time.Local), To: time.Date(2027, 3, 18, 17, 30, 0, 0, time.Local)}},
		color: rime.ColorPicker{Value: swatches[4], Mode: rime.ColorHSL, Opacity: true, Swatches: swatches, Saves: true,
			Saved: []color.NRGBA{{R: 0xf4, G: 0xb8, B: 0xa0, A: 0xff}, {R: 0x3a, G: 0x63, B: 0xd8, A: 0x66}}},
		accent: rime.ColorPicker{Title: "Accent", Value: swatches[5]},
		marker: rime.ColorPicker{Title: "Marker", Value: color.NRGBA{R: 0xe8, G: 0xc2, B: 0x2c, A: 0x80}, Mode: rime.ColorRGB, Opacity: true, Swatches: swatches, Saves: true},
		label:  rime.ColorPicker{Title: "Label", Value: swatches[3], Swatches: swatches, Basic: true}}
	p.tree = rime.Tree{Picked: "site/main.go", Open: map[string]bool{"site": true}, Items: []rime.TreeItem{
		{ID: "site", Name: "site", Icon: "folder", End: "4", Items: []rime.TreeItem{
			{ID: "site/pages", Name: "pages", Icon: "folder", End: "2", Items: []rime.TreeItem{
				{ID: "site/pages/home.html", Name: "home.html", Icon: "document"}, {ID: "site/pages/about.html", Name: "about.html", Icon: "document"}}},
			{ID: "site/drafts", Name: "drafts", Icon: "folder", Folder: true},
			{ID: "site/main.go", Name: "main.go", Icon: "document_text"},
			{ID: "site/a-file-with-a-very-long-name-that-does-not-fit.txt", Name: "a-file-with-a-very-long-name-that-does-not-fit.txt", Icon: "document"}}},
		{ID: "README.md", Name: "README.md", Icon: "document_text"}}}
	p.off = rime.Field{Label: "Address", Help: "It comes from your team's settings."}
	p.off.Editor.SetText("https://example.com")
	p.secret.Editor.SetText("open sesame")
	p.colored.Editor.SetText(`name != "draft"`)
	p.fixed.Editor.SetText("nora@example.com")
	p.mono.Editor.SetText("{\n  \"name\": \"webshop\"\n}")
	return p
}

// row is one line of the page: a control's name, as in the code, and the
// control in its states. With no states it is a heading. One that is under a
// control shows another way to use it, and its name says that in plain words.
type row struct {
	name   string
	under  bool
	states []layout.Widget
	line   layout.Alignment // of the states, in the middle unless set
}

// off is w while it can do nothing.
func off(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return w(gtx.Disabled()) }
}

// fixed is w when it can only be read.
func (g *gallery) fixed(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return g.th.ReadOnly(gtx, w) }
}

// nameWide is the room for the name of a row, beside its states.
const nameWide unit.Dp = 164

func (g *gallery) row(gtx layout.Context, r row) layout.Dimensions {
	th := g.th
	if r.states == nil {
		return layout.Inset{Top: 28, Bottom: rime.SpaceSNudge}.Layout(gtx, th.Strong(rime.Subtitle, th.Fg1, r.name).Layout)
	}
	over := gtx.Constraints.Max.X < gtx.Dp(3*nameWide) // too narrow for both, so the name is over the states
	in, name := layout.Inset{Top: rime.SpaceL, Bottom: rime.SpaceSNudge}, th.Strong(rime.List, th.Fg1, r.name).Layout
	if r.under {
		in.Top = 6
		name = th.Line(rime.Caption, th.Fg3, r.name).Layout
		if !over {
			name = func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 24}.Layout(gtx, th.Line(rime.Caption, th.Fg3, r.name).Layout)
			}
		}
	}
	return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		line := r.line
		if line == layout.Start {
			line = layout.Middle
		}
		states := func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return wrap(gtx, rime.SpaceM, line, r.states...)
		}
		if over {
			return layout.Flex{Axis: layout.Vertical, Gap: gtx.Dp(rime.SpaceXS)}.Layout(gtx, layout.Rigid(name), layout.Rigid(states))
		}
		return layout.Flex{Alignment: line}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(nameWide), gtx.Dp(nameWide)
				return name(gtx)
			}),
			layout.Flexed(1, states))
	})
}

// wrap lays out ws from left to right, and goes on in the next line with what
// does not fit in this one.
func wrap(gtx layout.Context, gap unit.Dp, align layout.Alignment, ws ...layout.Widget) layout.Dimensions {
	var lines, line []layout.FlexChild
	room := gtx.Constraints.Max.X
	flush := func() {
		kids := line
		lines = append(lines, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: align, Gap: gtx.Dp(gap)}.Layout(gtx, kids...)
		}))
		line, room = nil, gtx.Constraints.Max.X
	}
	for _, w := range ws {
		m := op.Record(gtx.Ops)
		d := w(gtx)
		draw := m.Stop()
		if d.Size.X > room && line != nil {
			flush()
		}
		line = append(line, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			draw.Add(gtx.Ops)
			return d
		}))
		room -= d.Size.X + gtx.Dp(gap)
	}
	flush()
	return layout.Flex{Axis: layout.Vertical, Gap: gtx.Dp(gap)}.Layout(gtx, lines...)
}

// sheet is a page of one kind of control: a line for each, in all its states.
func (g *gallery) sheet(name, icon string, rows func() []row) page {
	return page{name: name, icon: icon, draw: func(gtx layout.Context) layout.Dimensions {
		rows := rows()
		return g.pane(gtx, name, func(gtx layout.Context) layout.Dimensions {
			return g.scrolled(gtx, g.list(name), 780, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
				in := layout.Inset{}
				if i == 0 {
					in.Top = 8
				}
				return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return g.row(gtx, rows[i]) })
			})
		})
	}}
}

func (g *gallery) iconPage(gtx layout.Context) layout.Dimensions {
	all, find := rime.IconNames(), strings.ToLower(strings.TrimSpace(g.iconSearch.Text()))
	names := slices.DeleteFunc(slices.Clone(all), func(n string) bool { return !strings.Contains(n, find) })
	g.iconSearch.Note = fmt.Sprint(len(names), " of ", len(all))
	return g.pane(gtx, "Icons", func(gtx layout.Context) layout.Dimensions {
		if len(names) == 0 {
			return g.th.Empty(gtx, "search", "No icon found", "Try another word, such as arrow.")
		}
		return g.scrolled(gtx, g.list("icons"), 780, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			return layout.UniformInset(rime.SpaceXL).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return g.icons(gtx, names) })
		})
	}, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = gtx.Dp(220)
		return g.th.Field(gtx, &g.iconSearch)
	}))
}

// corners picks how round the gallery is.
func (g *gallery) corners(gtx layout.Context) layout.Dimensions {
	return g.th.CornerTiles(gtx, g.choice(gtx, "corner", &g.look.corner, rime.CornerNames), g.look.corner)
}

// wantAt is what is wrong with an email address.
func wantAt(text string) string {
	if !strings.Contains(text, "@") {
		return "Write an address with an @."
	}
	return ""
}

func (g *gallery) fields() []row {
	th, p := g.th, &g.parts
	field := func(f *rime.Field) layout.Widget {
		return wide(260, func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, f) })
	}
	numberIn := func(w unit.Dp, n *rime.NumberField) layout.Widget {
		return wide(w, func(gtx layout.Context) layout.Dimensions {
			d, _ := th.NumberField(gtx, n)
			return d
		})
	}
	number := func(n *rime.NumberField) layout.Widget { return numberIn(130, n) }
	// A field around a select and one around a checkbox.
	plans := []string{"Free", "Team", "Company"}
	plan := func(gtx layout.Context) layout.Dimensions {
		items, label := make([]rime.MenuItem, len(plans)), ""
		for i, name := range plans {
			items[i] = rime.MenuItem{Label: name, Checked: g.picked["plan"] == i+1}
			if items[i].Checked {
				label = name
			}
		}
		return th.FieldOf(gtx, &p.plan, label, func(gtx layout.Context) layout.Dimensions {
			m := g.menu("plan")
			m.Field, m.Hint = true, "Pick a plan"
			d, i := th.Menu(gtx, m, "", label, items, false)
			if i >= 0 {
				g.picked["plan"] = i + 1
			}
			return d
		})
	}
	terms := func(gtx layout.Context) layout.Dimensions {
		if g.btn("terms").Clicked(gtx) {
			g.on["terms"], p.terms.Err = !g.on["terms"], ""
		}
		return th.FieldOf(gtx, &p.terms, "", func(gtx layout.Context) layout.Dimensions {
			return th.Checkbox(gtx, g.btn("terms"), g.on["terms"], "I agree to the rules")
		})
	}
	return append([]row{
		{name: "Field", states: []layout.Widget{wide(200, field(&p.field)), wide(200, field(&p.bad))}, line: layout.Baseline},
		{name: "Small, for slim bars", under: true, states: []layout.Widget{field(&p.small)}},
		{name: "With its label inside", under: true, states: []layout.Widget{field(&p.inline)}},
		{name: "In the colors of code", under: true, states: []layout.Widget{field(&p.colored)}},
		{name: "More lines", under: true, states: []layout.Widget{field(&p.many)}},
		{name: "Grows as you type", under: true, states: []layout.Widget{field(&p.grow)}},
		{name: "For code", under: true, states: []layout.Widget{field(&p.mono)}},
		{name: "For a password", under: true, states: []layout.Widget{field(&p.secret)}},
		{name: "Checks as you type", under: true, states: []layout.Widget{field(&p.typed)}, line: layout.Baseline},
		{name: "After a pause", under: true, states: []layout.Widget{field(&p.paused)}, line: layout.Baseline},
		{name: "Checks on leaving", under: true, states: []layout.Widget{field(&p.left)}, line: layout.Baseline},
		{name: "Disabled", under: true, states: []layout.Widget{off(field(&p.off))}},
		{name: "Read-only", under: true, states: []layout.Widget{g.fixed(field(&p.fixed))}},
		{name: "Around any control", under: true, states: []layout.Widget{wide(200, plan), wide(200, terms)}, line: layout.Baseline},
		{name: "NumberField", states: []layout.Widget{number(&p.number)}},
		{name: "With units", under: true, states: []layout.Widget{number(&p.cost), number(&p.weight)}},
		{name: "Whole, with limits", under: true, states: []layout.Widget{number(&p.guests)}},
		{name: "With commas", under: true, states: []layout.Widget{numberIn(180, &p.budgetNumber)}},
		{name: "Round steps, wheel", under: true, states: []layout.Widget{number(&p.round)}},
		{name: "An error past a limit", under: true, states: []layout.Widget{numberIn(180, &p.seats)}},
		{name: "Disabled", under: true, states: []layout.Widget{off(number(&p.noNumber))}},
		{name: "Read-only", under: true, states: []layout.Widget{g.fixed(number(&p.fixedNumber))}},
	}, append(g.lookups(), g.codeRows()...)...)
}

func (g *gallery) dates() []row {
	th, p := g.th, &g.parts
	day := func(p *rime.DatePicker) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			d, _ := th.DatePicker(gtx, p)
			return d
		}
	}
	span := func(r *rime.DateRange) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			d, _ := th.DateRange(gtx, r)
			return d
		}
	}
	return []row{
		{name: "TimePicker", states: []layout.Widget{
			func(gtx layout.Context) layout.Dimensions {
				d, _ := th.TimePicker(gtx, &p.clock)
				return d
			},
			func(gtx layout.Context) layout.Dimensions {
				d, _ := th.TimePicker(gtx.Disabled(), &p.clock)
				return d
			},
		}},
		{name: "DatePicker", states: []layout.Widget{day(&p.days[0]), day(&p.days[1])}},
		{name: "DateRange", states: []layout.Widget{span(&p.ranges[0]), span(&p.ranges[1])}},
	}
}

func (g *gallery) colors() []row {
	th, p := g.th, &g.parts
	return []row{
		{name: "ColorButton", states: []layout.Widget{
			func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, &p.accent) },
			func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, &p.marker) },
			func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, &p.label) },
		}},
		{name: "ColorPicker", states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			return th.Card(gtx, func(gtx layout.Context) layout.Dimensions { return th.ColorPicker(gtx, &p.color) })
		}}},
	}
}

// styledText is a heading and a text with parts in another font, as in a chat reply.
func (g *gallery) styledText(gtx layout.Context) layout.Dimensions {
	th := g.th
	type part struct {
		text  string
		style rime.TextStyle
	}
	read := func(s *rime.Selectable, l material.LabelStyle, parts ...part) layout.FlexChild {
		s.Styles = s.Styles[:0]
		for _, p := range parts {
			p.style.Len = len(p.text)
			l.Text, s.Styles = l.Text+p.text, append(s.Styles, p.style)
		}
		return layout.Rigid(g.reads(s, l))
	}
	plain := rime.TextStyle{}
	return layout.Flex{Axis: layout.Vertical, Gap: gtx.Dp(rime.SpaceS)}.Layout(gtx,
		read(&g.parts.heading, th.Strong(rime.Subtitle, th.Fg1, ""), part{"Run ", plain}, part{"go test", rime.TextStyle{Code: true}}, part{" first", plain}),
		read(&g.parts.styled, th.Text(rime.Body, th.Fg1, ""),
			part{"One text can have ", plain}, part{"bold", rime.TextStyle{Bold: true}}, part{", ", plain}, part{"italic", rime.TextStyle{Italic: true}}, part{", ", plain},
			part{"both", rime.TextStyle{Bold: true, Italic: true}}, part{", ", plain}, part{"some code", rime.TextStyle{Code: true}}, part{", ", plain},
			part{"old", rime.TextStyle{Strike: true}}, part{" words and ", plain}, part{"another color", rime.TextStyle{Underline: true, Color: th.BrandFg}},
			part{". It still wraps, and a drag selects all of it.", plain}))
}

func (g *gallery) text() []row {
	th := g.th
	return []row{
		{name: "Text", states: []layout.Widget{
			th.Text(rime.Caption, th.Fg1, "Caption").Layout, th.Text(rime.Body, th.Fg1, "Body").Layout,
			th.Text(rime.Subtitle, th.Fg1, "Subtitle").Layout, th.Text(rime.Title, th.Fg1, "Title").Layout,
		}},
		{name: "Selectable", states: []layout.Widget{wide(420, g.reads(&g.parts.passage, th.Text(rime.Body, th.Fg1, "Drag over this text to select a part of it. Two clicks select a word, and three a line. Cmd-C or Ctrl-C copies it.")))}},
		{name: "In several fonts", under: true, states: []layout.Widget{wide(420, g.styledText)}},
		{name: "In the colors of code", under: true, states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			l := th.Text(rime.Body, th.Fg1, `greet("nora", 3) // says hello`)
			l.Font = th.Mono
			g.parts.goLine.Colors = gocode.Line(l.Text)
			return th.Selectable(gtx, &g.parts.goLine, l)
		}}},
		{name: "Find", states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			if g.btn("find").Clicked(gtx) {
				g.finder.Open = true
			}
			return th.Button(gtx, g.btn("find"), rime.Standard, "search", "Find in this window")
		}, th.Text(rime.Caption, th.Fg3, "Or press Cmd-F or Ctrl-F on any page").Layout}},
		{name: "Strong", states: []layout.Widget{
			th.Strong(rime.Caption, th.Fg1, "Caption").Layout, th.Strong(rime.Body, th.Fg1, "Body").Layout,
			th.Strong(rime.Subtitle, th.Fg1, "Subtitle").Layout, th.Strong(rime.Title, th.Fg1, "Title").Layout,
		}},
		{name: "Colors", states: []layout.Widget{
			th.Text(rime.Body, th.Fg1, "Fg1").Layout, th.Text(rime.Body, th.Fg2, "Fg2").Layout, th.Text(rime.Body, th.Fg3, "Fg3").Layout,
			th.Text(rime.Body, th.Disabled, "Disabled").Layout, th.Text(rime.Body, th.BrandFg, "BrandFg").Layout,
		}},
	}
}

func (g *gallery) buttons() []row {
	th := g.th
	kinds := []string{"Standard", "Primary", "Subtle", "Danger"}
	var full, withIcon, disabled, icon, small []layout.Widget
	for k, name := range kinds {
		kind := rime.Kind(k)
		full = append(full, func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, g.btn(name), kind, "", name) })
		disabled = append(disabled, off(func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, g.btn("off "+name), kind, "", name)
		}))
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
	return append([]row{
		{name: "Button", states: full}, {name: "With an icon", under: true, states: withIcon}, {name: "Disabled", under: true, states: disabled},
		{name: "IconButton", states: icon},
		{name: "SmallButton", states: small},
		{name: "SmallIconButton", states: []layout.Widget{
			func(gtx layout.Context) layout.Dimensions {
				return th.SmallIconButton(gtx, g.btn("small icon"), "copy", "Copy", false)
			},
			func(gtx layout.Context) layout.Dimensions { return th.SmallIconOff(gtx, "copy") },
		}},
		{name: "SmallIconToggle", states: []layout.Widget{toggle("toggle off", "Pin"), toggle("toggle on", "Unpin")}},
	}, g.toolbars()...)
}

func (g *gallery) choices() []row {
	th := g.th
	check := func(key, label string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			if g.btn(key).Clicked(gtx) {
				g.on[key] = !g.on[key]
			}
			return th.Checkbox(gtx, g.btn(key), g.on[key], label)
		}
	}
	sizes := []string{"Small", "Medium", "Large"}
	radios := func(gtx layout.Context) layout.Dimensions {
		bs := g.choice(gtx, "radio", &g.parts.radio, sizes)
		th.Arrows(gtx, bs, g.parts.radio, true)
		kids := make([]layout.Widget, len(bs))
		for i, b := range bs {
			kids[i] = func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, b, i == g.parts.radio, sizes[i]) }
		}
		return wrap(gtx, rime.SpaceM, layout.Start, kids...)
	}
	styles := []string{"Bold", "Italic", "Underline"}
	toggles := func(gtx layout.Context) layout.Dimensions {
		bs := make([]*widget.Clickable, len(styles))
		for i, s := range styles {
			bs[i] = g.btn("toggle " + s)
			if bs[i].Clicked(gtx) {
				g.on[s] = !g.on[s]
			}
		}
		th.Arrows(gtx, bs, -1, false)
		kids := make([]layout.Widget, len(bs))
		for i, b := range bs {
			kids[i] = func(gtx layout.Context) layout.Dimensions { return th.Toggle(gtx, b, "", styles[i], g.on[styles[i]]) }
		}
		return wrap(gtx, rime.SpaceS, layout.Start, kids...)
	}
	count := func(keys []string) (n int) {
		for _, k := range keys {
			if g.on[k] {
				n++
			}
		}
		return n
	}
	all := func(label string, keys []string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return th.CheckAll(gtx, g.btn(label), count(keys), len(keys), label)
		}
	}
	in := func(level unit.Dp, w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 27 * level}.Layout(gtx, w) // under the label before it
		})
	}
	group := func(gtx layout.Context) layout.Dimensions {
		each := []string{"builds", "asked", "answered"}
		reviews := each[1:]
		// Every click comes first, so that the boxes over a group count what is on now.
		for _, k := range each {
			if g.btn(k).Clicked(gtx) {
				g.on[k] = !g.on[k]
			}
		}
		for label, keys := range map[string][]string{"Tell me about": each, "Reviews": reviews} {
			if g.btn(label).Clicked(gtx) {
				on := count(keys) < len(keys)
				for _, k := range keys {
					g.on[k] = on
				}
			}
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			in(0, all("Tell me about", each)),
			in(1, check("builds", "Builds")),
			in(1, all("Reviews", reviews)),
			in(2, check("asked", "Asked of me")),
			in(2, check("answered", "Answers to mine")))
	}
	// A box over a few that goes from some to all, to none, and back to the same some.
	remembers := func(gtx layout.Context) layout.Dimensions {
		each := []string{"Letters", "Numbers", "Signs"}
		on := make([]bool, len(each))
		for i, k := range each {
			if g.btn("in " + k).Clicked(gtx) {
				g.on["in "+k] = !g.on["in "+k]
			}
			on[i] = g.on["in "+k]
		}
		if g.btn("All of them").Clicked(gtx) {
			g.parts.remembers.Click(on)
		}
		kids, keys := []layout.Widget{}, []string{}
		for i, k := range each {
			g.on["in "+k] = on[i]
			keys = append(keys, "in "+k)
			kids = append(kids, func(gtx layout.Context) layout.Dimensions { return th.Checkbox(gtx, g.btn("in "+k), on[i], k) })
		}
		return wrap(gtx, rime.SpaceM, layout.Start, append([]layout.Widget{all("All of them", keys)}, kids...)...)
	}
	return []row{
		{name: "Checkbox", states: []layout.Widget{check("check off", "Off"), check("check on", "On"), off(check("no check off", "Disabled")), off(check("no check on", "Disabled, on"))}},
		{name: "CheckAll", states: []layout.Widget{group}},
		{name: "It remembers", under: true, states: []layout.Widget{remembers}},
		{name: "Radio", states: []layout.Widget{radios, off(func(gtx layout.Context) layout.Dimensions {
			return th.Radio(gtx, g.btn("no radio"), false, "Disabled")
		})}},
		{name: "Toggle", states: []layout.Widget{toggles, off(func(gtx layout.Context) layout.Dimensions {
			return th.Toggle(gtx, g.btn("no toggle"), "", "Disabled", true)
		})}},
		{name: "Switch", states: []layout.Widget{g.flip("switch off"), g.flip("switch on"), off(g.flip("no switch off")), off(g.flip("no switch on"))}},
		{name: "ReadOnly", states: []layout.Widget{g.fixed(func(gtx layout.Context) layout.Dimensions {
			return th.Checkbox(gtx, g.btn("fixed check"), true, "On")
		}), g.fixed(func(gtx layout.Context) layout.Dimensions {
			return th.Radio(gtx, g.btn("fixed radio"), true, "Picked")
		}), g.fixed(func(gtx layout.Context) layout.Dimensions {
			return th.Toggle(gtx, g.btn("fixed toggle"), "", "On", true)
		}), g.fixed(func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, g.btn("fixed switch"), true) })}},
	}
}

func (g *gallery) views() []row {
	th := g.th
	pick := func(group string, labels []string, draw func(gtx layout.Context, bs []*widget.Clickable, picked int) layout.Dimensions) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			p := g.picked[group]
			bs := g.choice(gtx, group, &p, labels)
			g.picked[group] = p
			return draw(gtx, bs, p)
		}
	}
	views := []string{"List", "Board", "Timeline"}
	g.parts.tall.Upright = true
	return []row{
		{name: "TabRow", states: []layout.Widget{wide(480, g.tabRow(&g.parts.tabs))}},
		{name: "From the top down", under: true, states: []layout.Widget{wide(200, g.tabRow(&g.parts.tall))}},
		{name: "Segmented", states: []layout.Widget{pick("seg", views, func(gtx layout.Context, bs []*widget.Clickable, p int) layout.Dimensions {
			return th.Segmented(gtx, bs, views, views, p)
		}), off(pick("no seg", views, func(gtx layout.Context, bs []*widget.Clickable, p int) layout.Dimensions {
			return th.Segmented(gtx, bs, views, views, p)
		}))}},
		{name: "From the top down", under: true, states: []layout.Widget{pick("tall seg", views, func(gtx layout.Context, bs []*widget.Clickable, p int) layout.Dimensions {
			return th.SegmentedUpright(gtx, bs, views, views, p)
		})}},
		{name: "SegmentedFill", states: []layout.Widget{wide(360, pick("fill", views, func(gtx layout.Context, bs []*widget.Clickable, p int) layout.Dimensions {
			return th.SegmentedFill(gtx, bs, views, nil, p)
		}))}},
		{name: "Chips", states: []layout.Widget{pick("chips", views, func(gtx layout.Context, bs []*widget.Clickable, p int) layout.Dimensions {
			return th.Chips(gtx, bs, views, p, []bool{false, false, true})
		})}},
	}
}

func (g *gallery) values() []row {
	th, p := g.th, &g.parts
	steps := func(s *rime.StepSlider) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			d, _ := th.StepSlider(gtx, s, 200)
			return d
		}
	}
	ranged := func(s *rime.RangeSlider, long unit.Dp, format string) []layout.Widget {
		return []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			d, _ := th.RangeSlider(gtx, s, long)
			return d
		}, func(gtx layout.Context) layout.Dimensions {
			vs := make([]any, len(s.Values))
			for i, v := range s.Values {
				vs[i] = v
			}
			return th.Text(rime.Body, th.Fg2, fmt.Sprintf(format, vs...)).Layout(gtx)
		}}
	}
	says := func(format string, s *rime.StepSlider) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return th.Text(rime.Body, th.Fg2, fmt.Sprintf(format, s.Value)).Layout(gtx)
		}
	}
	return []row{
		{name: "Slider", states: []layout.Widget{
			func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, &p.slider, 200) },
			func(gtx layout.Context) layout.Dimensions {
				return th.Text(rime.Body, th.Fg2, fmt.Sprintf("%.0f%%", p.slider.Value*100)).Layout(gtx)
			},
			off(func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, &widget.Float{Value: .4}, 200) }),
		}},
		{name: "StepSlider", states: []layout.Widget{steps(&p.budget), says("$%g", &p.budget)}},
		{name: "From below zero", under: true, states: []layout.Widget{steps(&p.degrees), says("%g °C", &p.degrees)}},
		{name: "Few steps", under: true, states: []layout.Widget{steps(&p.speed), says("%gx", &p.speed)}},
		{name: "With marks", under: true, states: []layout.Widget{steps(&p.zoom), says("%g%%", &p.zoom)}},
		{name: "Disabled", under: true, states: []layout.Widget{off(steps(&rime.StepSlider{Value: 40}))}},
		{name: "Read-only", under: true, states: []layout.Widget{g.fixed(steps(&p.fixedSteps))}},
		{name: "Upright", under: true, states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			d, _ := th.StepSlider(gtx, &p.level, 120)
			return d
		}, says("%g%%", &p.level)}},
		{name: "RangeSlider", states: ranged(&p.price, 200, "$%g to $%g")},
		{name: "4 or more apart", under: true, states: ranged(&p.hours, 200, "%g:00 to %g:00")},
		{name: "One end is fixed", under: true, states: ranged(&p.least, 200, "$%g to $%g")},
		{name: "Three knobs", under: true, states: ranged(&p.marks, 200, "%g, %g, %g")},
		{name: "Knobs that stop", under: true, states: ranged(&p.stop, 200, "%g to %g")},
		{name: "Knobs that swap", under: true, states: ranged(&p.swap, 200, "%g to %g")},
		{name: "Disabled", under: true, states: []layout.Widget{off(ranged(&rime.RangeSlider{Values: []float64{20, 60}}, 200, "")[0])}},
		{name: "Upright", under: true, states: ranged(&p.band, 120, "%g to %g")},
		{name: "Stepper", states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			if g.btn("step less").Clicked(gtx) {
				p.steps--
			}
			if g.btn("step more").Clicked(gtx) {
				p.steps++
			}
			return th.Stepper(gtx, g.btn("step less"), g.btn("step more"), fmt.Sprint(p.steps), "steps")
		}, off(func(gtx layout.Context) layout.Dimensions {
			return th.Stepper(gtx, g.btn("no less"), g.btn("no more"), "3", "steps")
		})}},
	}
}

var menuItems = []rime.MenuItem{
	{Label: "Session", Heading: true},
	{Icon: "rename", Label: "Rename", Key: "F2"},
	{Icon: "pin", Label: "Pin", Hint: "Keeps it at the top of the list"},
	{Icon: "folder", Label: "Move to", Sub: []rime.MenuItem{{Label: "Work", Sub: []rime.MenuItem{{Label: "Clients"}, {Label: "Team"}}}, {Label: "Personal"}, {Label: "Archive"}}},
	{Icon: "archive", Label: "Archive", Hint: "Stop the agent first", Off: true},
	{Icon: "delete", Label: "Delete", Danger: true},
}

var (
	countries = []string{"Denmark", "Finland", "Iceland", "Norway", "Sweden", "Vietnam"}
	weekdays  = []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday"}
)

func (g *gallery) menuRows() []row {
	th := g.th
	sizes := []rime.MenuItem{{Label: "Small"}, {Label: "Medium"}, {Label: "Large"}}
	sizes[g.picked["size"]].Checked = true
	more := g.menu("more")
	more.Title = "More"
	size := func(m *rime.Menu) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			d, i := th.Menu(gtx, m, "", sizes[g.picked["size"]].Label, sizes, false)
			if i >= 0 {
				g.picked["size"] = i
			}
			return d
		}
	}
	field := g.menu("field")
	field.Field = true
	rest := g.menu("rest")
	rest.Hover = true
	hover := func(gtx layout.Context) layout.Dimensions {
		d, _ := th.Menu(gtx, rest, "", "Rest here", menuItems, false)
		return d
	}
	names := []string{"Owner", "Status", "Started", "Cost"}
	columns := g.menu("columns")
	show := func(gtx layout.Context) layout.Dimensions {
		items := make([]rime.MenuItem, len(names))
		for i, n := range names {
			items[i] = rime.MenuItem{Label: n, Checked: g.on["column "+n], Stay: true}
		}
		d, i := th.Menu(gtx, columns, "", "Columns", items, false)
		if i >= 0 {
			g.on["column "+names[i]] = !items[i].Checked
		}
		return d
	}
	ask := g.menu("hint")
	ask.Field, ask.Hint = true, "Pick a country"
	hint := func(gtx layout.Context) layout.Dimensions {
		items := make([]rime.MenuItem, len(countries))
		label := ""
		for i, n := range countries {
			items[i] = rime.MenuItem{Label: n, Checked: g.picked["country"] == i+1}
			if items[i].Checked {
				label = n
			}
		}
		d, i := th.Menu(gtx, ask, "", label, items, false)
		if i >= 0 {
			g.picked["country"] = i + 1
		}
		return d
	}
	// days is a menu of the same picks each time, with room for so much. says
	// is the app's own text for them, if it has one.
	days := func(key string, room unit.Dp, says func(n int) string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			m := g.menu(key)
			m.Field, m.Hint = true, "Any day"
			items, n := make([]rime.MenuItem, len(weekdays)), 0
			for i, d := range weekdays {
				items[i] = rime.MenuItem{Label: d, Checked: g.on["day "+d], Stay: true}
				if items[i].Checked {
					n++
				}
			}
			label := ""
			if n > 0 && says != nil {
				label = says(n)
			}
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(room))
			d, i := th.Menu(gtx, m, "", label, items, false)
			if i >= 0 {
				g.on["day "+weekdays[i]] = !items[i].Checked
			}
			return d
		}
	}
	count := func(n int) string { return fmt.Sprint(n, " of 5 days") }
	long := func(n int) string { return fmt.Sprint(n, " days of the working week") }
	beside := func(label string, left bool) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			m := g.menu(label)
			m.Beside, m.Right = true, left
			d, _ := th.Menu(gtx, m, "", label, menuItems, false)
			return d
		}
	}
	noField := g.menu("no field")
	noField.Field = true
	return []row{
		{name: "Menu", states: []layout.Widget{size(g.menu("size"))}},
		{name: "Ticks that stay", under: true, states: []layout.Widget{show}},
		{name: "Opens on hover", under: true, states: []layout.Widget{hover}},
		{name: "At the side", under: true, states: []layout.Widget{beside("Opens at the right", false), beside("Opens at the left", true)}},
		{name: "Menu, Field", states: []layout.Widget{size(field), off(size(noField))}},
		{name: "With a hint", under: true, states: []layout.Widget{hint}},
		{name: "Several picks", under: true, states: []layout.Widget{days("wide", 360, nil)}},
		{name: "With less room", under: true, states: []layout.Widget{days("medium", 220, nil), days("narrow", 130, nil)}},
		{name: "The app's own text", under: true, states: []layout.Widget{days("count", 220, count), days("long", 160, long)}},
		{name: "IconMenu", states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			d, _ := th.IconMenu(gtx, more, "more_horizontal", false, menuItems)
			return d
		}}},
		{name: "Context", states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Context(gtx, &g.parts.ctx, "row", func() []rime.MenuItem { return menuItems }, func(gtx layout.Context) layout.Dimensions {
				return th.Card(gtx, th.Text(rime.Body, th.Fg2, "Right-click here").Layout)
			})
			return d
		}}},
		g.menubarRow("Menubar", &g.menubar.bar, false),
		g.menubarRow("From the top down", &g.menubar.tall, true),
	}
}

// listItems is a list of rows with two lines, one with a button of its own.
func (g *gallery) listItems(gtx layout.Context) layout.Dimensions {
	th := g.th
	stop := g.btn("stop branch")
	if stop.Clicked(gtx) {
		g.toasts.Add(rime.Toast{Text: "An app would stop the agent now.", For: 4 * time.Second})
	}
	items := []rime.Item{
		{Icon: "branch_fork", Name: "main", About: "Up to date"},
		{Icon: "branch_fork", Name: "dark-theme", About: "4 changes, from main"},
		{Lead: func(gtx layout.Context) layout.Dimensions { return th.Spinner(gtx, 18) }, Name: "sign-in-fix", About: "The agent works here, 2 min",
			Ends: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
				return th.SmallIconButton(gtx, stop, "stop", "Stop the agent", true)
			}}},
	}
	p := g.picked["branch"]
	kids := make([]layout.FlexChild, len(items))
	for i, it := range items {
		it.Click = g.btn("branch " + it.Name)
		if it.Click.Clicked(gtx) {
			p = i
		}
		kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.ListItem(gtx, it, i == p) })
	}
	g.picked["branch"] = p
	kids = append(kids, layout.Rigid(off(func(gtx layout.Context) layout.Dimensions {
		return th.ListItem(gtx, rime.Item{Icon: "branch_fork", Name: "release", About: "Locked", Click: g.btn("branch release")}, false)
	})))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

// wide is draw in no more than w.
func wide(w unit.Dp, draw layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(w))
		return draw(gtx)
	}
}

func (g *gallery) cards() []row {
	th := g.th
	return []row{
		{name: "Card", states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			return th.Card(gtx, g.reads(&g.parts.surface, th.Text(rime.Body, th.Fg1, "A raised surface")))
		}}},
		{name: "Float", states: []layout.Widget{func(gtx layout.Context) layout.Dimensions {
			return th.Float(gtx, rime.Clear, layout.UniformInset(rime.SpaceM), th.Text(rime.Body, th.Fg1, "Frosted glass").Layout)
		}}},
		{name: "Divider", states: []layout.Widget{wide(300, func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) })}},
		{name: "CornerTiles", states: []layout.Widget{g.corners}},
	}
}

func (g *gallery) sideRows() []row {
	th := g.th
	return []row{
		{name: "SideColumn", states: []layout.Widget{wide(360, th.Text(rime.Body, th.Fg2, "It is the column at the left. Drag the gap beside it, or close it with the button at the top of this page.").Layout)}},
		{name: "NavItem", states: []layout.Widget{wide(240, func(gtx layout.Context) layout.Dimensions {
			names, icons := []string{"Sessions", "Activity", "Settings"}, []string{"chat", "pulse", "settings"}
			p := g.picked["nav"]
			bs := g.choice(gtx, "nav", &p, names)
			g.picked["nav"] = p
			th.Arrows(gtx, bs, p, false)
			kids := make([]layout.FlexChild, len(bs))
			for i, b := range bs {
				kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.NavItem(gtx, b, icons[i], names[i], []string{"12", "", ""}[i], i == 1, i == p)
				})
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		})}},
		{name: "Section", states: []layout.Widget{wide(300, func(gtx layout.Context) layout.Dimensions {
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
					return layout.Inset{Left: 26}.Layout(gtx, th.Text(rime.Body, th.Fg2, "What the section holds").Layout)
				}))
		})}},
		{name: "Disabled", under: true, states: []layout.Widget{wide(300, off(func(gtx layout.Context) layout.Dimensions {
			return th.Section(gtx, g.btn("no section"), "Details", true)
		}))}},
	}
}

func (g *gallery) listRows() []row {
	th := g.th
	group := func(key, about, folder string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return th.Group(gtx, "Backups",
				th.Setting("Back up each night", about, g.flip(key+"backup")),
				th.Item(rime.Item{Icon: "folder", Name: "Folder", Ends: []layout.Widget{th.Status(rime.Quiet, folder)}, Click: g.btn(key + "folder")}))
		}
	}
	return append([]row{
		{name: "ListItem", states: []layout.Widget{wide(340, g.listItems)}},
		{name: "Tree", states: []layout.Widget{wide(340, func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Tree(gtx, &g.parts.tree)
			return d
		})}},
		{name: "Group", states: []layout.Widget{wide(400, group("", "Not since Monday", "Documents"))}},
		{name: "Disabled", under: true, states: []layout.Widget{wide(400, off(group("no ", "Pick a folder first", "None")))}},
		{name: "Confirm", states: []layout.Widget{wide(480, func(gtx layout.Context) layout.Dimensions {
			return th.Confirm(gtx, "Remove this session?", "Remove", g.btn("yes"), g.btn("no"))
		})}},
	}, append(g.listboxes(), g.scrollAreas()...)...)
}

// tabRow is the open files in ts.
func (g *gallery) tabRow(ts *rime.Tabs) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return g.tabsIn(gtx, ts) }
}

func (g *gallery) tabsIn(gtx layout.Context, ts *rime.Tabs) layout.Dimensions {
	if i := ts.Clicked(gtx, len(g.parts.names)); i >= 0 {
		g.picked["tab"] = i
	}
	if i := ts.Closed(gtx, len(g.parts.names)); i >= 0 {
		g.parts.names = slices.Delete(g.parts.names, i, i+1)
		if i <= g.picked["tab"] {
			g.picked["tab"] = max(g.picked["tab"]-1, 0)
		}
	}
	tabs := make([]rime.Tab, len(g.parts.names))
	for i, n := range g.parts.names {
		tabs[i] = rime.Tab{Label: n, Close: n == "server.go", Dot: n == "Changes", Off: n == "Preview"}
	}
	return g.th.TabRow(gtx, ts, tabs, g.picked["tab"])
}

// icons is a grid of every icon over its name.
func (g *gallery) icons(gtx layout.Context, names []string) layout.Dimensions {
	th := g.th
	cell := image.Pt(gtx.Dp(104), gtx.Dp(56))
	cols := max(gtx.Constraints.Max.X/cell.X, 1)
	for i, n := range names {
		at := op.Offset(image.Pt(i%cols*cell.X, i/cols*cell.Y)).Push(gtx.Ops)
		c := gtx
		c.Constraints = layout.Exact(cell)
		layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(c,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return rime.Icon(gtx, n, 20, th.Fg1) }),
			layout.Rigid(layout.Spacer{Height: rime.SpaceXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = 0
				return th.Line(10, th.Fg3, n).Layout(gtx)
			}))
		at.Pop()
	}
	return layout.Dimensions{Size: image.Pt(cols*cell.X, (len(names)+cols-1)/cols*cell.Y)}
}
