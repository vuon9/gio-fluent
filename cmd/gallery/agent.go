package main

import (
	"image"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/vuon9/rime"
	"github.com/vuon9/rime/internal/gocode"
)

// The agent chat: sessions beside a conversation of messages, steps, code, a
// question that waits for a yes, and the box to write in. The replies are
// made up.

type kind int

const (
	you kind = iota
	says
	step
	code
	asks
)

type turn struct {
	kind       kind
	text, more string // a step's more shows when it is opened; code's is its file
	icon       string
	open       bool
	c          widget.Clickable
	read       rime.Selectable // its text, or what a step has more of
	code       *rime.Code
}

// texts is what of t can be read, for Cmd-F.
func (t *turn) texts() []rime.Findable {
	switch {
	case t.kind == code:
		return []rime.Findable{t.code}
	case t.kind == step && !t.open:
		return nil
	case t.kind == step:
		return []rime.Findable{t.read.Says(t.more)}
	}
	return []rime.Findable{t.read.Says(t.text)}
}

type session struct {
	name  string
	turns []*turn
	next  []*turn   // the reply still to come
	at    time.Time // when its next part does
	yes   widget.Clickable
	no    widget.Clickable
	list  rime.Scroll
	copy  widget.Clickable
}

type agent struct {
	all  []*session
	open int
	box  rime.Composer
	mode int
}

func newSession(name string, turns ...*turn) *session {
	s := &session{name: name, turns: turns}
	s.list.ScrollToEnd = true
	return s
}

func newAgent() agent {
	return agent{box: rime.Composer{Hint: "Ask anything"}, all: []*session{
		newSession("Fix the sign-in redirect",
			&turn{kind: you, text: "After signing in, people land on the home page, not where they were."},
			&turn{kind: step, icon: "lightbulb", text: "Thought", more: "The form posts without the next address, so the handler falls back to the home page."},
			&turn{kind: step, icon: "document_text", text: "Read 2 files", more: "signin.go, signin.html"},
			&turn{kind: says, text: "The sign-in form drops the next address when it is sent. I now keep it in the form, and check that it stays on your site:"},
			&turn{kind: code, more: "signin.go", code: gocode.Of("func safeNext(next string) string {\n\tif !strings.HasPrefix(next, \"/\") {\n\t\treturn \"/\"\n\t}\n\treturn next\n}")},
			&turn{kind: asks, text: "go test ./signin"}),
		newSession("Speed up the search page",
			&turn{kind: you, text: "Search takes 3 seconds. Can you find out why?"},
			&turn{kind: step, icon: "flash", text: "Ran the profiler", more: "82% of the time is in one query without an index."},
			&turn{kind: says, text: "One query reads the whole products table each time. An index on the name column brings the page to about 90 ms on my copy."}),
	}}
}

// reply is what the agent does about a message.
func reply(about string) []*turn {
	return []*turn{
		{kind: step, icon: "lightbulb", text: "Thought", more: "You asked: " + about},
		{kind: step, icon: "search", text: "Searched the project", more: "12 files looked at"},
		{kind: says, text: "I found where to change this. I would like to run the tests first, to know that they pass today."},
		{kind: asks, text: "go test ./..."},
	}
}

// update takes the clicks and moves the reply on.
func (g *gallery) agentUpdate(gtx layout.Context, s *session) {
	a := &g.agent
	sent, stop := a.box.Update(gtx)
	if stop {
		s.next = nil
	}
	if sent != "" {
		if last := s.last(); last != nil && last.kind == asks {
			s.answer(gtx, false)
			s.next = nil
		}
		s.turns = append(s.turns, &turn{kind: you, text: sent})
		s.next, s.at = reply(sent), gtx.Now.Add(300*time.Millisecond)
		s.list.Position.BeforeEnd = false
	}
	if last := s.last(); last != nil && last.kind == asks {
		if s.yes.Clicked(gtx) {
			s.answer(gtx, true)
		} else if s.no.Clicked(gtx) {
			s.answer(gtx, false)
		}
	}
	if len(s.next) > 0 && !gtx.Now.Before(s.at) {
		s.turns, s.next = append(s.turns, s.next[0]), s.next[1:]
		s.at = gtx.Now.Add(900 * time.Millisecond)
	}
	if len(s.next) > 0 {
		gtx.Execute(op.InvalidateCmd{At: s.at})
	}
	a.box.Busy = len(s.next) > 0
}

func (s *session) last() *turn {
	if len(s.turns) == 0 {
		return nil
	}
	return s.turns[len(s.turns)-1]
}

// answer takes the question off and goes on with yes or no.
func (s *session) answer(gtx layout.Context, yes bool) {
	cmd := s.last().text
	s.turns = s.turns[:len(s.turns)-1]
	s.at = gtx.Now
	s.next = []*turn{{kind: says, text: "All right, I will not run it. Tell me when you want me to."}}
	if yes {
		s.next = []*turn{
			{kind: step, icon: "window_console", text: "Ran " + cmd, more: "ok, 24 tests in 1.8 s"},
			{kind: says, text: "All 24 tests pass, so the change is safe to keep."},
		}
	}
}

func (g *gallery) newSession() {
	g.agent.all, g.agent.open = append([]*session{newSession("New session")}, g.agent.all...), 0
}

func (g *gallery) agentPage(gtx layout.Context) layout.Dimensions {
	th, a := g.th, &g.agent
	if g.btn("new session").Clicked(gtx) {
		g.newSession()
	}
	names := make([]string, len(a.all))
	for i, s := range a.all {
		names[i] = s.name
	}
	bs := make([]*widget.Clickable, len(a.all))
	for i, s := range a.all {
		bs[i] = &s.copy
		if s.copy.Clicked(gtx) {
			a.open = i
		}
	}
	s := a.all[a.open]
	g.agentUpdate(gtx, s)
	th.Arrows(gtx, bs, a.open, false)
	chat := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		return g.pane(gtx, s.name, func(gtx layout.Context) layout.Dimensions { return g.conversation(gtx, s) },
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return g.sessionMenu(gtx, s) }))
	}
	if g.column.Folded() { // the sessions are in the menu
		return chat(gtx)
	}
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = gtx.Dp(224)
			return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
				list := func(gtx layout.Context) layout.Dimensions {
					kids := []layout.FlexChild{
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.NavItem(gtx, g.btn("new session"), "compose", "New session", "", false, false)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: rime.SpaceM, Bottom: rime.SpaceSNudge, Left: rime.SpaceM}.Layout(gtx, th.Line(rime.Caption, th.Fg3, "webshop").Layout)
						}),
					}
					for i, s := range a.all {
						waits := s.last() != nil && s.last().kind == asks && i != a.open
						kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.NavItem(gtx, bs[i], "chat", names[i], "", waits, i == a.open)
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.TitleBar(gtx, th.PaneTitle("Sessions")) }),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(rime.SpaceM).Layout(gtx, list)
					}))
			})
		}),
		layout.Rigid(layout.Spacer{Width: th.Gap()}.Layout),
		layout.Flexed(1, chat))
}

func (g *gallery) sessionMenu(gtx layout.Context, s *session) layout.Dimensions {
	a, m := &g.agent, g.menu("session")
	m.Title, m.Right = "Session", true
	items := []rime.MenuItem{
		{Icon: "copy", Label: "Duplicate"},
		{Icon: "rename", Label: "Rename"},
		{Icon: "delete", Label: "Delete", Danger: true},
	}
	if g.column.Folded() { // there is no list of them beside it
		items = append(items, rime.MenuItem{Label: "Sessions", Heading: true}, rime.MenuItem{Icon: "compose", Label: "New"})
		for i, s := range a.all {
			items = append(items, rime.MenuItem{Label: s.name, Checked: i == a.open})
		}
	}
	d, i := g.th.IconMenu(gtx, m, "more_horizontal", false, items)
	switch i {
	case 4:
		g.newSession()
	default:
		if i > 4 {
			a.open = i - 5
		}
	case 0:
		c := newSession(s.name+" 2", s.turns...)
		a.all = append(a.all, c)
	case 1:
		g.rename.Editor.SetText(s.name)
		g.rename.Editor.SetCaret(g.rename.Editor.Len(), 0) // all of it, to type over
		g.askWith(rime.Dialog{Title: "Rename session", Action: "Rename", Focus: &g.rename.Editor}, func(gtx layout.Context) layout.Dimensions {
			return g.th.Field(gtx, &g.rename)
		}, func() {
			if name := strings.TrimSpace(g.rename.Text()); name != "" {
				s.name = name
			}
		}, nil)
	case 2:
		g.ask(rime.Dialog{Title: "Delete this session?", Text: "\"" + s.name + "\" and its messages are gone for good.", Action: "Delete session", Danger: true}, func() {
			a.all = append(a.all[:a.open:a.open], a.all[a.open+1:]...)
			if len(a.all) == 0 {
				a.all = []*session{newSession("New session")}
			}
			a.open = 0
		})
	}
	return d
}

func (g *gallery) conversation(gtx layout.Context, s *session) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			if len(s.turns) == 0 {
				return g.th.Empty(gtx, "sparkle", "What should we work on?", "Describe a change, or ask about the code.")
			}
			s.list.Texts = func(i int) []rime.Findable { return s.turns[i].texts() }
			return g.scrolled(gtx, &s.list, 640, len(s.turns), func(gtx layout.Context, i int) layout.Dimensions {
				in := layout.Inset{Top: rime.SpaceSNudge, Bottom: rime.SpaceSNudge}
				if i == 0 {
					in.Top = 20
				}
				return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return g.turn(gtx, s, s.turns[i], i == len(s.turns)-1 && len(s.next) > 0)
				})
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			side := max((gtx.Constraints.Max.X-gtx.Dp(672))/2, gtx.Dp(16))
			gtx.Constraints.Max.X -= 2 * side
			defer op.Offset(image.Pt(side, gtx.Dp(8))).Push(gtx.Ops).Pop()
			d := g.composer(gtx)
			d.Size.Y += gtx.Dp(24)
			return d
		}))
}

var modes = []rime.MenuItem{
	{Icon: "shield_keyhole", Label: "Ask first", Hint: "Before it changes or runs anything"},
	{Icon: "flash", Label: "Auto", Hint: "Asks only when it is not sure"},
}

func (g *gallery) composer(gtx layout.Context) layout.Dimensions {
	th, a := g.th, &g.agent
	if g.btn("attach").Clicked(gtx) {
		g.toasts.Add(rime.Toast{Text: "An app would open its file picker here.", For: 4 * time.Second})
	}
	return th.Composer(gtx, &a.box,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.SmallIconButton(gtx, g.btn("attach"), "attach", "Attach a file", false)
		}),
		layout.Rigid(layout.Spacer{Width: rime.SpaceXS}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			items := append([]rime.MenuItem{}, modes...)
			items[a.mode].Checked = true
			d, i := th.Menu(gtx, g.menu("mode"), modes[a.mode].Icon, modes[a.mode].Label, items, true)
			if i >= 0 {
				a.mode = i
			}
			return d
		}))
}

func (g *gallery) turn(gtx layout.Context, s *session, t *turn, busy bool) layout.Dimensions {
	th := g.th
	switch t.kind {
	case you:
		return th.Message(gtx, g.reads(&t.read, th.Text(rime.Body, th.Fg1, t.text)))
	case step:
		if t.c.Clicked(gtx) {
			t.open = !t.open
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Step(gtx, &t.c, t.icon, t.text, busy, t.open) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !t.open {
					return layout.Dimensions{}
				}
				return layout.Inset{Left: 33, Top: rime.SpaceXXS, Bottom: rime.SpaceXS}.Layout(gtx, g.reads(&t.read, th.Text(rime.Body, th.Fg3, t.more)))
			}))
	case code:
		if t.c.Clicked(gtx) {
			g.copyCode(gtx, t.code, t.more)
		}
		return th.Code(gtx, t.more, t.code, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.SmallIconButton(gtx, &t.c, "copy", "Copy", true)
		}))
	case asks:
		return g.question(gtx, s, t)
	}
	l := th.Text(rime.Body+1, th.Fg1, t.text)
	l.LineHeightScale = 1.35
	return layout.Inset{Left: rime.SpaceS, Right: rime.SpaceS}.Layout(gtx, g.reads(&t.read, l))
}

// reads is a text that can be selected with the mouse.
func (g *gallery) reads(s *rime.Selectable, l material.LabelStyle) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return g.th.Selectable(gtx, s, l) }
}

// question is what the agent waits for a yes to.
func (g *gallery) question(gtx layout.Context, s *session, t *turn) layout.Dimensions {
	th := g.th
	return th.Card(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, th.Strong(rime.Body, th.Fg1, "Run this command?").Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Badge(gtx, "Waiting for you", th.WarnBg, th.Warning)
					}))
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := th.Text(13, th.Fg1, t.text)
				l.Font = th.Mono
				return layout.Inset{Top: rime.SpaceMNudge, Bottom: rime.SpaceL}.Layout(gtx, g.reads(&t.read, l))
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Button(gtx, &s.yes, rime.Primary, "", "Run it")
					}),
					layout.Rigid(layout.Spacer{Width: rime.SpaceS}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Button(gtx, &s.no, rime.Standard, "", "Don't run")
					}))
			}))
	})
}
