package main

import (
	"time"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// codes is the state of the fields for a code.
type codes struct{ digits, letters, hidden rime.CodeField }

func newCodes() codes {
	return codes{
		digits:  rime.CodeField{Group: 3, Field: rime.Field{Label: "The code from your email", Help: "Here it is 123456. Paste it, or type it."}},
		letters: rime.CodeField{Long: 5, Letters: true},
		hidden:  rime.CodeField{Long: 4, Field: rime.Field{Password: true}},
	}
}

func (g *gallery) codeRows() []row {
	th, c := g.th, &g.codes
	digits := func(gtx layout.Context) layout.Dimensions {
		d, done := th.CodeField(gtx, &c.digits)
		if done {
			if c.digits.Text() == "123456" {
				g.toasts.Add(rime.Toast{Tone: rime.Success, Text: "That is the code.", For: 4 * time.Second})
			} else {
				c.digits.Err = "That is not the code."
				rime.Form{&c.digits.Field}.GoToWrong()
			}
		}
		return d
	}
	field := func(c *rime.CodeField) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			d, _ := th.CodeField(gtx, c)
			return d
		}
	}
	return []row{
		{name: "CodeField", states: []layout.Widget{wide(340, digits)}},
		{name: "With letters", under: true, states: []layout.Widget{wide(340, field(&c.letters))}},
		{name: "Hidden", under: true, states: []layout.Widget{wide(340, field(&c.hidden))}},
	}
}
