package main

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// The form: fields that say what is wrong with them, choices, and the two
// buttons that end it.

type form struct {
	name, repo, about rime.Field
	see               rime.Field // around the radio buttons
	fixed             bool       // it can only be read now
	who, model, limit int        // who is -1 until one is picked
}

var (
	whos   = []string{"Only me", "My team"}
	models = []string{"Fast", "Balanced", "Thorough"}
)

func newForm() form {
	return form{
		name: rime.Field{Label: "Name", Hint: "webshop", Required: true},
		repo: rime.Field{Label: "Repository", Hint: "https://", Icon: "branch_fork", Help: "The agent works on a copy of it.", Required: true,
			Check: func(text string) string {
				if !strings.HasPrefix(text, "https://") {
					return "Start with https://, as in https://example.com/webshop"
				}
				return ""
			}},
		about: rime.Field{Label: "What it is about", Hint: "A shop for board games, in Go and HTMX", Lines: 3},
		see:   rime.Field{Label: "Who can see it", Required: true, Help: "You can change it later."},
		limit: 5, model: 1, who: -1,
	}
}

func (g *gallery) formPage(gtx layout.Context) layout.Dimensions {
	f := &g.form
	if g.btn("reset").Clicked(gtx) {
		g.startOver()
	}
	if g.btn("templates").Clicked(gtx) {
		g.askWith(rime.Dialog{Title: "Start from a template", Text: "It fills in the form. You can change everything after.", Width: 640}, g.templateCards, nil, nil)
		gtx.Execute(op.InvalidateCmd{})
	}
	if sent, wrong := (rime.Form{&f.name, &f.repo, &f.about, &f.see}).Sent(gtx, g.btn("create")); wrong >= 0 {
		g.list("form").ScrollTo(wrong)
	} else if sent {
		name := strings.TrimSpace(f.name.Text())
		g.agent.all, g.agent.open = append([]*session{newSession("Start on " + name)}, g.agent.all...), 0
		g.toasts.Add(rime.Toast{Tone: rime.Success, Text: name + " is ready.", Action: "Open its first session", For: 8 * time.Second, Do: func() { g.open("Agent chat") }})
		g.form = newForm()
		gtx.Execute(op.InvalidateCmd{})
	}
	rows := g.formRows()
	last := len(rows) - 1
	if f.fixed { // without the buttons that end it
		rows = rows[:last]
	}
	return g.pane(gtx, "New project", func(gtx layout.Context) layout.Dimensions {
		show := func(gtx layout.Context) layout.Dimensions {
			return g.scrolled(gtx, g.list("form"), 520, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
				in := layout.Inset{Top: rime.SpaceL}
				if i == last {
					in = layout.Inset{Top: 26, Bottom: 28}
				}
				return in.Layout(gtx, rows[i])
			})
		}
		if f.fixed {
			return g.th.ReadOnly(gtx, show)
		}
		return show(gtx)
	}, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		if g.btn("read-only").Clicked(gtx) {
			f.fixed = !f.fixed
		}
		return layout.Inset{Right: rime.SpaceS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return g.th.SmallButton(gtx, g.btn("read-only"), rime.Standard, map[bool]string{false: "Only read it", true: "Edit it"}[f.fixed])
		})
	}), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return g.th.SmallButton(gtx, g.btn("templates"), rime.Standard, "Templates")
	}))
}

// startOver empties the form, and asks first what to do with what is typed.
func (g *gallery) startOver() {
	was := g.form
	if was.name.Text()+was.repo.Text()+was.about.Text() == "" {
		g.form = newForm()
		return
	}
	g.askWith(rime.Dialog{Title: "Keep what you typed?", Text: "A draft waits in the notifications until you need it.", Action: "Save draft", Other: "Don't save"}, nil, func() {
		g.form = newForm()
		g.toasts.Add(rime.Toast{Title: "Draft saved", Text: cmp.Or(was.name.Text(), "A project with no name yet"), Action: "Open draft", Do: func() { g.form = was }})
	}, func() { g.form = newForm() })
}

var templates = []struct{ name, icon, about string }{
	{"Website", "window_console", "Pages, a blog, and a form to reach you"},
	{"Tool", "wrench", "A small program for the terminal"},
	{"Library", "notebook", "Code that other projects use"},
	{"Experiment", "lightbulb", "Something to try and throw away"},
}

// templateCards is two cards a row. A click on one fills in the form.
func (g *gallery) templateCards(gtx layout.Context) layout.Dimensions {
	th := g.th
	card := func(i int) layout.FlexChild {
		t, c := templates[i], g.btn("template "+templates[i].name)
		if c.Clicked(gtx) {
			g.form.name.Editor.SetText(strings.ToLower(t.name))
			g.form.about.Editor.SetText(t.about)
			g.dialog.Open = false
			gtx.Execute(op.InvalidateCmd{})
		}
		return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return th.CardButton(gtx, c, t.name, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return rime.Icon(gtx, t.icon, 20, th.Fg2) }),
							layout.Rigid(layout.Spacer{Width: rime.SpaceS}.Layout),
							layout.Rigid(th.Strong(rime.Body, th.Fg1, t.name).Layout))
					}),
					layout.Rigid(layout.Spacer{Height: rime.SpaceSNudge}.Layout),
					layout.Rigid(th.Text(rime.Caption, th.Fg3, t.about).Layout))
			})
		})
	}
	row := func(a, b int) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx, card(a), layout.Rigid(layout.Spacer{Width: rime.SpaceMNudge}.Layout), card(b))
		})
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, row(0, 1), layout.Rigid(layout.Spacer{Height: rime.SpaceMNudge}.Layout), row(2, 3))
}

func (g *gallery) formRows() []layout.Widget {
	th, f := g.th, &g.form
	field := func(f *rime.Field) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, f) }
	}
	return []layout.Widget{
		field(&f.name), field(&f.repo), field(&f.about),
		func(gtx layout.Context) layout.Dimensions {
			bs := g.choice(gtx, "who", &f.who, whos)
			th.Arrows(gtx, bs, f.who, true)
			picked := ""
			if f.who >= 0 {
				picked = whos[f.who]
			}
			return th.FieldOf(gtx, &f.see, picked, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, bs[0], f.who == 0, whos[0]) }),
					layout.Rigid(layout.Spacer{Width: rime.SpaceM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, bs[1], f.who == 1, whos[1]) }))
			})
		},
		func(gtx layout.Context) layout.Dimensions {
			if g.btn("less").Clicked(gtx) {
				f.limit = max(f.limit-1, 1)
			}
			if g.btn("more").Clicked(gtx) {
				f.limit = min(f.limit+1, 50)
			}
			return th.Group(gtx, "",
				th.Setting("Model", "", g.pick("model", &f.model, models)),
				th.Setting("Daily limit", "It stops and asks you when it gets there.", func(gtx layout.Context) layout.Dimensions {
					return th.Stepper(gtx, g.btn("less"), g.btn("more"), fmt.Sprintf("$%d", f.limit), "daily limit")
				}))
		},
		func(gtx layout.Context) layout.Dimensions {
			if g.btn("mail").Clicked(gtx) {
				g.on["mail"] = !g.on["mail"]
			}
			return th.Checkbox(gtx, g.btn("mail"), g.on["mail"], "Email me when it needs an answer")
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Spacing: layout.SpaceStart}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, g.btn("reset"), rime.Standard, "", "Start over")
				}),
				layout.Rigid(layout.Spacer{Width: rime.SpaceS}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, g.btn("create"), rime.Primary, "", "Create project")
				}))
		},
	}
}
