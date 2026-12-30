package main

import (
	"fmt"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// lookup is a field whose suggestions take a while, as from a server.
type lookup struct {
	city, fuzzy, slow rime.Autocomplete
	filled, tools     rime.Autocomplete
	home, trip, who   rime.Combobox
	asked             string // what was typed when it last asked
	at                time.Time
	found             []rime.MenuItem
}

func newLookup() lookup {
	return lookup{
		city:   rime.Autocomplete{Field: rime.Field{Hint: "Find a city", Icon: "search"}, Nothing: "No such city here", Clear: true, First: true},
		fuzzy:  rime.Autocomplete{Field: rime.Field{Hint: "Try hni or dnag", Icon: "search"}, Nothing: "No such city here", Clear: true, First: true, Fuzzy: true},
		home:   rime.Combobox{Picked: []string{"Hanoi"}, Autocomplete: rime.Autocomplete{Field: rime.Field{Hint: "Pick a city"}, Nothing: "No such city here"}},
		trip:   rime.Combobox{Several: true, Picked: []string{"Hanoi", "Osaka"}, Autocomplete: rime.Autocomplete{Field: rime.Field{Hint: "Pick some cities"}, Nothing: "No such city here", Clear: true}},
		filled: rime.Autocomplete{Field: rime.Field{Hint: "Type o, then press Down", Icon: "search"}, Fill: true},
		tools:  rime.Autocomplete{Field: rime.Field{Hint: "Find a tool", Icon: "search"}, Nothing: "No such tool", Always: true, Columns: 3},
		who:    rime.Combobox{Several: true, Closes: true, Picked: []string{"7"}, Autocomplete: rime.Autocomplete{Field: rime.Field{Hint: "Pick people"}, Nothing: "Nobody has that name"}},
		slow:   rime.Autocomplete{Field: rime.Field{Hint: "It asks a slow server"}, Nothing: "The server found nothing", Found: true},
	}
}

var cities = []rime.MenuItem{
	{Label: "Asia", Heading: true}, {Label: "Đà Nẵng", Hint: "Vietnam"}, {Label: "Hanoi", Hint: "Vietnam"}, {Label: "Hue", Hint: "Vietnam"}, {Label: "Osaka", Hint: "Japan"}, {Label: "Tokyo", Hint: "Japan"},
	{Label: "Europe", Heading: true}, {Label: "Copenhagen", Hint: "Denmark"}, {Label: "Hamburg", Hint: "Germany"}, {Label: "Helsinki", Hint: "Finland"}, {Label: "Oslo", Hint: "Norway"}, {Label: "Stockholm", Hint: "Sweden"},
}

// colleagues has two people with the same name, whom their IDs keep apart.
var colleagues = []rime.MenuItem{{Label: "Mia Lund", Hint: "Sales", ID: "7"}, {Label: "Mia Lund", Hint: "Design", ID: "9"}, {Label: "Sam Okafor", Hint: "Design", ID: "8"}, {Label: "Wim Moss", Hint: "Sales", ID: "12"}}

var tools = []rime.MenuItem{{Icon: "add", Label: "New"}, {Icon: "copy", Label: "Copy"}, {Icon: "delete", Label: "Delete"}, {Icon: "rename", Label: "Rename"}, {Icon: "pin", Label: "Pin"},
	{Icon: "archive", Label: "Archive"}, {Icon: "folder", Label: "Move"}, {Icon: "search", Label: "Find"}}

// ask looks up what is typed. The answer comes after a moment, and then the
// suggestions change in place.
func (l *lookup) ask(gtx layout.Context) {
	if text := l.slow.Text(); text != l.asked {
		l.asked, l.at = text, gtx.Now.Add(900*time.Millisecond)
		l.slow.Loading, l.slow.Status = text != "", ""
		if text == "" {
			l.found = nil
		}
	}
	if !l.slow.Loading {
		return
	}
	if gtx.Now.Before(l.at) {
		gtx.Execute(op.InvalidateCmd{At: l.at})
		return
	}
	l.slow.Loading, l.found = false, nil
	for _, c := range cities {
		if !c.Heading && strings.Contains(strings.ToLower(c.Label), strings.ToLower(l.asked)) {
			l.found = append(l.found, c)
		}
	}
	if n := len(l.found); n > 0 {
		l.slow.Status = fmt.Sprint(n, " found")
	}
}

func (g *gallery) lookups() []row {
	l := &g.lookup
	return []row{
		{name: "Autocomplete", states: []layout.Widget{wide(260, func(gtx layout.Context) layout.Dimensions {
			d, _ := g.th.Autocomplete(gtx, &l.city, cities)
			return d
		})}},
		{name: "Fuzzy", under: true, states: []layout.Widget{wide(260, func(gtx layout.Context) layout.Dimensions {
			d, _ := g.th.Autocomplete(gtx, &l.fuzzy, cities)
			return d
		})}},
		{name: "Comes later", under: true, states: []layout.Widget{wide(260, func(gtx layout.Context) layout.Dimensions {
			l.ask(gtx)
			d, _ := g.th.Autocomplete(gtx, &l.slow, l.found)
			return d
		})}},
		{name: "Fills the field", under: true, states: []layout.Widget{wide(260, func(gtx layout.Context) layout.Dimensions {
			d, _ := g.th.Autocomplete(gtx, &l.filled, cities)
			return d
		})}},
		{name: "Open, in columns", under: true, states: []layout.Widget{wide(360, func(gtx layout.Context) layout.Dimensions {
			d, i := g.th.Autocomplete(gtx, &l.tools, tools)
			if i >= 0 {
				g.toasts.Add(rime.Toast{Text: "You picked " + tools[i].Label, For: 3 * time.Second})
				l.tools.Editor.SetText("")
			}
			return d
		})}},
		{name: "Combobox", states: []layout.Widget{wide(260, func(gtx layout.Context) layout.Dimensions {
			d, _ := g.th.Combobox(gtx, &l.home, cities)
			return d
		})}},
		{name: "Several", under: true, states: []layout.Widget{wide(260, func(gtx layout.Context) layout.Dimensions {
			d, _ := g.th.Combobox(gtx, &l.trip, cities)
			return d
		})}},
		{name: "Two with one name", under: true, states: []layout.Widget{wide(300, func(gtx layout.Context) layout.Dimensions {
			d, _ := g.th.Combobox(gtx, &l.who, colleagues)
			return d
		})}},
	}
}
