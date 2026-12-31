package rime

import (
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
)

// formTest is a window with a form of three fields and its button.
type formTest struct {
	*window
	name, email, secret, about Field
	send                       widget.Clickable
	sent                       int
	wrong                      int
}

const needAt = "Write an address with an @."

func newFormTest(at CheckTime) *formTest {
	ft := &formTest{name: Field{Label: "Name", Required: true}, about: Field{Label: "About", Lines: 2}, secret: Field{Label: "Password", Password: true, Shown: true}, wrong: -1}
	ft.email = Field{Label: "Email", CheckAt: at, Check: func(s string) string {
		if !strings.Contains(s, "@") {
			return needAt
		}
		return ""
	}}
	th := New(true, NewShaper(), Accent{})
	ft.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		sent, wrong := Form{&ft.name, &ft.email, &ft.secret, &ft.about}.Sent(gtx, &ft.send)
		if sent {
			ft.sent++
		}
		if wrong >= 0 {
			ft.wrong = wrong
		}
		var kids []layout.FlexChild
		for _, f := range []*Field{&ft.name, &ft.email, &ft.secret, &ft.about} {
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, f) }))
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &ft.send, Primary, "", "Send") }))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	}}
	ft.frame()
	return ft
}

func (ft *formTest) into(f *Field) {
	ft.r.Source().Execute(key.FocusCmd{Tag: &f.Editor})
	ft.frame()
	ft.frame()
}

func (ft *formTest) typed(f *Field, s string) {
	ft.into(f)
	f.Editor.SetCaret(f.Editor.Len(), f.Editor.Len())
	ft.frame()
	ft.r.Queue(key.EditEvent{Range: key.Range{Start: f.Editor.Len(), End: f.Editor.Len()}, Text: s})
	ft.frame()
}

// An error shows at the time the field asks for, and goes when it is fixed.
func TestFieldCheck(t *testing.T) {
	for _, tt := range []struct {
		id                        string
		at                        CheckTime
		typing, left, sent, fixed string // what is wrong after each
	}{
		{"when it is sent", CheckOnSend, "", "", needAt, ""},
		{"when it is left", CheckOnLeave, "", needAt, needAt, ""},
		{"as it is typed", CheckOnType, needAt, needAt, needAt, ""},
	} {
		t.Run(tt.id, func(t *testing.T) {
			ft := newFormTest(tt.at)
			is := func(when, want string) {
				t.Helper()
				if ft.email.Err != want {
					t.Errorf("%s: %q, want %q", when, ft.email.Err, want)
				}
			}
			ft.into(&ft.email)
			ft.into(&ft.about)
			is("left with nothing typed", "")
			ft.typed(&ft.email, "me")
			is("typing", tt.typing)
			ft.into(&ft.about)
			is("left", tt.left)
			ft.clickText(t, "Send")
			is("sent", tt.sent)
			ft.typed(&ft.email, "@example.com")
			is("fixed", tt.fixed)
		})
	}
}

// A form goes to its first wrong field, and is sent once nothing is wrong.
func TestFormSent(t *testing.T) {
	ft := newFormTest(CheckOnSend)
	ft.typed(&ft.secret, "open sesame")
	ft.clickText(t, "Send")
	ft.frame()
	if ft.sent != 0 || ft.wrong != 0 || ft.name.Err == "" || ft.email.Err == "" || !ft.r.Source().Focused(&ft.name.Editor) {
		t.Fatalf("empty: sent %d, wrong %d, %q, %q", ft.sent, ft.wrong, ft.name.Err, ft.email.Err)
	}
	if !ft.secret.Shown {
		t.Error("the password is hidden, and the form was not sent")
	}
	ft.typed(&ft.name, "Ann")
	ft.typed(&ft.email, "ann")
	ft.keys(key.NameReturn)
	if ft.sent != 0 || ft.wrong != 1 || ft.name.Err != "" || !ft.r.Source().Focused(&ft.email.Editor) {
		t.Fatalf("one wrong: sent %d, wrong %d, %q", ft.sent, ft.wrong, ft.name.Err)
	}
	if a, b := ft.email.Editor.Selection(); a+b != 3 || a == b {
		t.Errorf("%d to %d is selected in the wrong field, want all of it", a, b)
	}
	ft.typed(&ft.email, "@example.com")
	ft.into(&ft.about)
	ft.keys(key.NameReturn)
	if ft.sent != 0 {
		t.Error("Enter in a field of more lines sent it")
	}
	ft.into(&ft.name)
	ft.keys(key.NameReturn)
	if ft.sent != 1 || ft.secret.Shown {
		t.Errorf("all right: sent %d, the password is shown: %v", ft.sent, ft.secret.Shown)
	}
}

// A form that was sent is new again: the app clears it for the next one, and no
// field says that it is empty before the person sends that one.
func TestFormAgain(t *testing.T) {
	for name, at := range map[string]CheckTime{"on send": CheckOnSend, "on leave": CheckOnLeave} {
		ft := newFormTest(at)
		ft.clickText(t, "Send") // a try before it
		ft.typed(&ft.name, "Ann")
		ft.typed(&ft.email, "ann@example.com")
		ft.clickText(t, "Send")
		ft.frame()
		if ft.sent != 1 {
			t.Fatalf("%s: sent %d times", name, ft.sent)
		}
		ft.name.Editor.SetText("")
		ft.email.Editor.SetText("")
		ft.frame()
		if ft.name.Err != "" || ft.email.Err != "" {
			t.Errorf("%s: a new form says %q and %q", name, ft.name.Err, ft.email.Err)
		}
		ft.clickText(t, "Send")
		ft.frame()
		if ft.sent != 1 || ft.name.Err == "" {
			t.Errorf("%s: sent %d times, and the empty name says %q", name, ft.sent, ft.name.Err)
		}
	}
}

// What the app finds out later is an error until the field changes.
func TestFormLater(t *testing.T) {
	ft := newFormTest(CheckOnSend)
	ft.typed(&ft.name, "Ann")
	ft.name.Err = "This name is taken."
	if i := (Form{&ft.email, &ft.name}).GoToWrong(); i != 1 {
		t.Errorf("it went to %d", i)
	}
	ft.frame()
	ft.frame()
	if !ft.r.Source().Focused(&ft.name.Editor) || ft.name.Err == "" {
		t.Errorf("the field has the keys: %v, %q", ft.r.Source().Focused(&ft.name.Editor), ft.name.Err)
	}
	ft.typed(&ft.name, "a")
	if ft.name.Err != "" {
		t.Errorf("after a change: %q", ft.name.Err)
	}
}

// A field that uses none of this is left to the app.
func TestFieldOwnErr(t *testing.T) {
	f := &Field{Required: true, Err: "Mine"}
	th := New(true, NewShaper(), Accent{})
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, f) }}
	s.frame()
	s.r.Source().Execute(key.FocusCmd{Tag: &f.Editor})
	s.frame()
	s.r.Queue(key.EditEvent{Text: "a"})
	s.frame()
	s.frame()
	if f.Err != "Mine" || f.Text() != "a" {
		t.Errorf("%q, %q", f.Err, f.Text())
	}
}

// A typed letter asks for one more frame, for what was drawn before the field, and
// so does the first frame of a window. After it the window is at rest.
func TestFieldAgain(t *testing.T) {
	th, f, seen := New(true, NewShaper(), Accent{}), new(Field), ""
	s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
		seen = f.Text() // a list that is over the field
		return th.Field(gtx, f)
	}}
	soon := func() bool {
		s.frame()
		at, ok := s.r.WakeupTime()
		return ok && !at.After(s.now)
	}
	if !soon() || soon() {
		t.Error("the first frame asks for no other one, or the second one does too")
	}
	s.r.Source().Execute(key.FocusCmd{Tag: &f.Editor})
	s.frame()
	s.frame()
	s.r.Queue(key.EditEvent{Text: "a"})
	if !soon() {
		t.Error("a typed letter asks for no other frame")
	}
	if soon() || seen != "a" {
		t.Errorf("the next frame shows %q, or asks for one more", seen)
	}
}
