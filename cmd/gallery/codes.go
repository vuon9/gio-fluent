package main

import (
	"strings"
	"time"
	"unicode"

	"gioui.org/layout"

	"github.com/vuon9/rime"
)

// codes is the state of the fields for a code.
type codes struct{ digits, letters, hidden, own rime.CodeField }

func newCodes() codes {
	return codes{
		digits:  rime.CodeField{Group: 3, Field: rime.Field{Label: "The code from your email", Help: "Here it is 123456. Paste it, or type it."}},
		letters: rime.CodeField{Long: 5, Letters: true},
		own:     rime.CodeField{Long: 4, Char: noLookalikes, Field: rime.Field{Help: "It has no O, 0, I or 1."}},
		hidden:  rime.CodeField{Long: 4, Field: rime.Field{Password: true}},
	}
}

// noLookalikes is the rule of a code without the letters and digits that look alike.
func noLookalikes(r rune) rune {
	r = unicode.ToUpper(r)
	if strings.ContainsRune("O0I1", r) || !unicode.IsLetter(r) && !unicode.IsDigit(r) {
		return -1
	}
	return r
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
	own := func(gtx layout.Context) layout.Dimensions {
		d, _ := th.CodeField(gtx, &c.own)
		if c.own.Refused != "" {
			c.own.Err = "A code never has " + c.own.Refused + "."
		}
		return d
	}
	return []row{
		{name: "CodeField", states: []layout.Widget{wide(340, digits)}},
		{name: "With letters", under: true, states: []layout.Widget{wide(340, field(&c.letters))}},
		{name: "Its own rule", under: true, states: []layout.Widget{wide(340, own)}},
		{name: "Hidden", under: true, states: []layout.Widget{wide(340, field(&c.hidden))}},
	}
}
