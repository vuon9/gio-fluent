package rime

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

// CheckTime is when a Field first says what is wrong with its text. From then
// on it follows what is typed, so that an error goes as soon as it is fixed.
type CheckTime int

const (
	CheckOnSend  CheckTime = iota // when its Form is sent
	CheckOnLeave                  // when the person leaves it, after typing in it
	CheckOnType                   // with each change
)

// Form is the fields that are sent together, from the top down. It holds
// nothing itself, so make one where you need it: Form{&name, &email}.
type Form []*Field

// Sent says whether a person sent the form now, with a click on send or with
// Enter in a field of one line, and nothing is wrong with it. When something is,
// the first wrong field gets the keys, and wrong is its place in f: scroll to it
// where it may be out of view. Else wrong is -1.
//
// A form that is sent hides its passwords.
func (f Form) Sent(gtx layout.Context, send *widget.Clickable) (sent bool, wrong int) {
	if try := send.Clicked(gtx); !f.entered(gtx) && !try {
		return false, -1
	}
	wrong = f.send()
	return wrong < 0, wrong
}

// entered says whether Enter was pressed in a field of one line.
func (f Form) entered(gtx layout.Context) (yes bool) {
	for _, x := range f {
		if x.Lines > 0 || x.picks || x.other {
			continue
		}
		for {
			ev, ok := gtx.Event(key.Filter{Focus: &x.Editor, Name: key.NameReturn}, key.Filter{Focus: &x.Editor, Name: key.NameEnter})
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				yes = true
			}
		}
	}
	return yes
}

// send is Check. When nothing is wrong it hides the passwords, and the form is
// new again, so that a field the app clears for the next one is not wrong yet.
func (f Form) send() (wrong int) {
	wrong = f.Check()
	if wrong < 0 {
		for _, x := range f {
			x.Shown, x.tried, x.typed = false, false, false
		}
	}
	return wrong
}

// Check checks every field now, and goes to the first wrong one, as Sent does.
func (f Form) Check() (wrong int) {
	for _, x := range f {
		x.tried, x.Err, x.due = true, x.problem(), time.Time{}
	}
	return f.GoToWrong()
}

// GoToWrong gives the keys to the first field with an Err, and returns its
// place, or -1. It is for what is only known later, such as a name that is
// taken: set the Err of that field first. It goes with the next change to it.
func (f Form) GoToWrong() int {
	for i, x := range f {
		if x.Err != "" {
			x.tried, x.take = true, true
			return i
		}
	}
	return -1
}

// said is what f stands for: its text, or what was picked in it.
func (f *Field) said() string {
	if f.value != nil {
		return f.value()
	}
	return f.Text()
}

// problem is what is wrong with what is typed in f, or "".
func (f *Field) problem() string {
	if f.Check != nil {
		if s := f.Check(f.said()); s != "" {
			return s
		}
	}
	if f.past != nil {
		if s := f.past(); s != "" {
			return s
		}
	}
	n := len(strings.TrimSpace(f.said()))
	if f.Required && n == 0 {
		if f.other {
			return "This is needed."
		}
		return "Fill this in."
	}
	if n > 0 && n < f.whole {
		return fmt.Sprintf("Enter all %d characters.", f.whole)
	}
	return ""
}

// checked keeps the Err of f as its CheckAt says. A field that is in no Form and
// has no check of its own is left to the app.
func (f *Field) checked(gtx layout.Context) {
	if f.take {
		f.take = false
		if stops := gtx.Source.StopsIn(f).In; !f.other {
			gtx.Execute(key.FocusCmd{Tag: &f.Editor})
			f.Editor.SetCaret(f.Editor.Len(), 0)
		} else if len(stops) > 0 {
			gtx.Execute(key.FocusCmd{Tag: stops[0]})
		}
	}
	if !f.tried && f.CheckAt == CheckOnSend {
		return
	}
	for {
		if _, ok := f.Editor.Update(gtx); !ok {
			break
		}
	}
	text, focused := f.said(), gtx.Focused(&f.Editor)
	if f.other {
		focused = slices.Contains(gtx.Source.StopsIn(f).In, gtx.Source.Focus())
	}
	changed, left := f.known && text != f.was, f.focused && !focused
	f.known, f.was, f.focused = true, text, focused
	f.typed = f.typed || changed
	switch {
	case changed && f.CheckAt == CheckOnType && f.Wait > 0:
		f.due = gtx.Now.Add(f.Wait)
		gtx.Execute(op.InvalidateCmd{At: f.due})
	case changed && f.CheckAt == CheckOnType, left && f.typed && f.CheckAt == CheckOnLeave:
		f.tried = true
		f.Err = f.problem()
	case changed && f.tried:
		f.Err = f.problem()
	}
	if !f.due.IsZero() && !gtx.Now.Before(f.due) {
		f.tried, f.Err, f.due = true, f.problem(), time.Time{}
	}
}
