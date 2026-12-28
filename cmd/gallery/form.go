package main

import (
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
	who, model, limit int
	tried             bool // errors show from the first try on
}

var (
	whos   = []string{"Only me", "My team"}
	models = []string{"Fast", "Balanced", "Thorough"}
)

func newForm() form {
	return form{
		name:  rime.Field{Label: "Name", Hint: "webshop", Required: true},
		repo:  rime.Field{Label: "Repository", Hint: "https://", Icon: "branch_fork", Help: "The agent works on a copy of it.", Required: true},
		about: rime.Field{Label: "What it is about", Hint: "A shop for board games, in Go and HTMX", Lines: 3},
		limit: 5, model: 1,
	}
}

// check sets the fields' errors and says whether there are none.
func (f *form) check() bool {
	f.name.Err, f.repo.Err = "", ""
	if strings.TrimSpace(f.name.Text()) == "" {
		f.name.Err = "Give the project a name."
	}
	if !strings.HasPrefix(f.repo.Text(), "https://") {
		f.repo.Err = "Start with https://, as in https://example.com/webshop"
	}
	return f.name.Err == "" && f.repo.Err == ""
}

func (g *gallery) formPage(gtx layout.Context) layout.Dimensions {
	f := &g.form
	if g.btn("reset").Clicked(gtx) {
		g.form = newForm()
	}
	if g.btn("create").Clicked(gtx) {
		f.tried = true
		if f.check() {
			name := strings.TrimSpace(f.name.Text())
			g.agent.all, g.agent.open = append([]*session{newSession("Start on " + name)}, g.agent.all...), 0
			g.toasts.Add(rime.Toast{Tone: rime.Success, Text: name + " is ready.", Action: "Open its first session", For: 8 * time.Second, Do: func() { g.open("Agent chat") }})
			g.form = newForm()
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	if f.tried {
		f.check()
	}
	rows := g.formRows()
	return g.pane(gtx, "New project", func(gtx layout.Context) layout.Dimensions {
		return g.scrolled(gtx, g.list("form"), 520, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
			in := layout.Inset{Top: 18}
			if i == len(rows)-1 {
				in = layout.Inset{Top: 26, Bottom: 28}
			}
			return in.Layout(gtx, rows[i])
		})
	})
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
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 4, Bottom: 4}.Layout(gtx, th.Label(rime.Body, th.Fg1, "Who can see it").Layout)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, bs[0], f.who == 0, whos[0]) }),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, bs[1], f.who == 1, whos[1]) }))
				}))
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
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, g.btn("create"), rime.Primary, "", "Create project")
				}))
		},
	}
}
