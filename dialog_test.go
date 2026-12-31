package rime

import (
	"image"
	"slices"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// While a dialog or the palette is open, Tab and Shift-Tab go around what is
// in it, and never to what is behind it.
func TestKeysStay(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	var behind, inside Field
	d := &Dialog{Title: "Save?", Action: "Save", Other: "Don't save"}
	rename := &Dialog{Title: "Rename", Action: "Rename", Focus: &inside.Editor}
	wide := &Dialog{Title: "Pick one"}
	p := new(Palette)
	field := func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &inside) }
	for _, tc := range []struct {
		name  string
		show  func()
		draw  func(gtx layout.Context)
		stops []event.Tag // each is reached
	}{
		{"question", d.Show, func(gtx layout.Context) { th.Dialog(gtx, d, nil) }, []event.Tag{&d.other, &d.no, &d.yes}},
		{"with a field", rename.Show, func(gtx layout.Context) { th.Dialog(gtx, rename, field) }, []event.Tag{&inside.Editor, &rename.no, &rename.yes}},
		{"no action", wide.Show, func(gtx layout.Context) { th.Dialog(gtx, wide, field) }, []event.Tag{&inside.Editor, &wide.no}},
		{"palette", p.Show, func(gtx layout.Context) { th.Palette(gtx, p, []MenuItem{{Label: "Open"}, {Label: "Close"}}) }, []event.Tag{&p.search}},
	} {
		for dir, name := range map[key.FocusDirection]string{key.FocusForward: "Tab", key.FocusBackward: "Shift-Tab"} {
			t.Run(tc.name+", "+name, func(t *testing.T) {
				r, now := new(input.Router), time.Unix(1000, 0)
				frame := func() {
					now = now.Add(time.Second)
					ops := new(op.Ops)
					gtx := layout.Context{Ops: ops, Now: now, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(800, 600))}
					th.Begin(gtx)
					th.Field(gtx, &behind)
					tc.draw(gtx)
					th.End(gtx)
					r.Frame(ops)
				}
				tc.show()
				frame()
				frame()
				seen := map[event.Tag]bool{}
				for step := range 12 {
					r.MoveFocus(dir)
					frame()
					frame()
					if r.Source().Focused(&behind.Editor) {
						t.Fatalf("step %d went to the field behind", step+1)
					}
					for _, s := range tc.stops {
						seen[s] = seen[s] || r.Source().Focused(s)
					}
				}
				for i, s := range tc.stops {
					if !seen[s] {
						t.Errorf("stop %d was not reached", i+1)
					}
				}
			})
		}
	}
}

// What closes a dialog, and what the window behind it hears.
func TestDialogCloses(t *testing.T) {
	click := func(s *window, d *Dialog, t *testing.T) { s.press(f32.Pt(20, 15)) }
	esc := func(s *window, d *Dialog, t *testing.T) { s.keys(key.NameEscape) }
	cancel := func(s *window, d *Dialog, t *testing.T) { s.clickText(t, "Cancel") }
	for _, tt := range []struct {
		id     string
		d      Dialog
		do     func(s *window, d *Dialog, t *testing.T)
		want   Answer
		clicks int // on the button behind it
	}{
		{"danger: a click beside it", Dialog{Danger: true}, click, Unanswered, 0},
		{"danger: Esc", Dialog{Danger: true}, esc, Cancelled, 0},
		{"danger: Cancel", Dialog{Danger: true}, cancel, Cancelled, 0},
		{"a click beside it", Dialog{}, click, Cancelled, 0},
		{"stay: a click beside it", Dialog{Stay: true}, click, Unanswered, 0},
		{"stay: Esc", Dialog{Stay: true}, esc, Cancelled, 0},
		{"beside: a click on the window", Dialog{Beside: true}, click, Unanswered, 1},
		{"beside: Esc in it", Dialog{Beside: true}, esc, Cancelled, 0},
		{"beside: Esc in the window", Dialog{Beside: true}, func(s *window, d *Dialog, t *testing.T) {
			s.r.Source().Execute(key.FocusCmd{Tag: d.back})
			s.frame()
			s.frame()
			s.keys(key.NameEscape)
		}, Unanswered, 0},
		{"beside: Enter in it", Dialog{Beside: true}, func(s *window, d *Dialog, t *testing.T) { s.keys(key.NameReturn) }, Agreed, 0},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, behind, clicks, d, got := New(true, NewShaper(), Accent{}), new(widget.Clickable), 0, tt.d, Unanswered
			d.Title, d.Action = "Delete it?", "Delete"
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				if behind.Clicked(gtx) {
					clicks++
				}
				th.Button(gtx, behind, Standard, "", "Behind")
				gtx.Constraints.Min = gtx.Constraints.Max
				if a := th.Dialog(gtx, &d, nil); a != Unanswered {
					got = a
				}
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}}
			s.frame()
			s.r.Source().Execute(key.FocusCmd{Tag: behind})
			s.frame()
			d.Show()
			s.frame()
			s.frame()
			tt.do(s, &d, t)
			s.frame()
			s.frame()
			if got != tt.want || d.Open != (tt.want == Unanswered) || clicks != tt.clicks {
				t.Errorf("answer %v, open %v, %d clicks behind it; want %v, %v, %d", got, d.Open, clicks, tt.want, tt.want == Unanswered, tt.clicks)
			}
			if back := s.r.Source().Focused(behind); got != Unanswered && !back {
				t.Error("the keys did not go back")
			}
		})
	}
}

// The Action of a dialog with a Form is taken only when nothing in the form is
// wrong. Until then it stays open, and the first wrong field gets the keys.
func TestDialogForm(t *testing.T) {
	enter := func(f func(ft *dialogForm) *Field) func(ft *dialogForm, t *testing.T) {
		return func(ft *dialogForm, t *testing.T) {
			ft.r.Source().Execute(key.FocusCmd{Tag: &f(ft).Editor})
			ft.frame()
			ft.frame()
			ft.keys(key.NameReturn)
		}
	}
	name, secret, about := func(ft *dialogForm) *Field { return &ft.name }, func(ft *dialogForm) *Field { return &ft.secret }, func(ft *dialogForm) *Field { return &ft.about }
	action := func(ft *dialogForm, t *testing.T) { ft.clickText(t, "Add") }
	for _, tt := range []struct {
		id         string
		name, plan string // what is filled in
		danger     bool
		do         func(ft *dialogForm, t *testing.T)
		want       Answer
		keys       func(ft *dialogForm) event.Tag // what has them after it, while it is open
	}{
		{"all right: its Action", "Ann", "Team", false, action, Agreed, nil},
		{"all right: Enter in the field with Focus", "Ann", "Team", false, enter(name), Agreed, nil},
		{"all right: Enter in another field", "Ann", "Team", false, enter(secret), Agreed, nil},
		{"a text is missing: its Action", "", "Team", false, action, Unanswered, func(ft *dialogForm) event.Tag { return &ft.name.Editor }},
		{"a text is missing: Enter", "", "Team", false, enter(secret), Unanswered, func(ft *dialogForm) event.Tag { return &ft.name.Editor }},
		{"nothing is picked: its Action", "Ann", "", false, action, Unanswered, func(ft *dialogForm) event.Tag { return &ft.menu.button }},
		{"Enter in a field of more lines", "Ann", "Team", false, enter(about), Unanswered, func(ft *dialogForm) event.Tag { return &ft.about.Editor }},
		{"danger: Enter", "Ann", "Team", true, enter(name), Unanswered, func(ft *dialogForm) event.Tag { return &ft.name.Editor }},
		{"something is wrong: Cancel", "", "", false, func(ft *dialogForm, t *testing.T) { ft.clickText(t, "Cancel") }, Cancelled, nil},
		{"something is wrong: Esc", "", "", false, func(ft *dialogForm, t *testing.T) { ft.keys(key.NameEscape) }, Cancelled, nil},
		{"a click beside it", "Ann", "Team", false, func(ft *dialogForm, t *testing.T) { ft.press(f32.Pt(20, 590)) }, Unanswered, nil},
	} {
		t.Run(tt.id, func(t *testing.T) {
			ft := newDialogForm(tt.name, tt.plan, tt.danger)
			tt.do(ft, t)
			ft.frame()
			ft.frame()
			var want []Answer
			if tt.want != Unanswered {
				want = []Answer{tt.want}
			}
			if !slices.Equal(ft.got, want) || ft.d.Open != (want == nil) {
				t.Errorf("answers %v, open %v; want %v", ft.got, ft.d.Open, want)
			}
			if ft.secret.Shown != (tt.want != Agreed) {
				t.Errorf("the password is shown: %v", ft.secret.Shown)
			}
			if tt.keys != nil && ft.r.Source().Focus() != tt.keys(ft) {
				t.Errorf("the keys are at %T", ft.r.Source().Focus())
			}
		})
	}
}

// After what was wrong is fixed, the same dialog is answered.
func TestDialogFormFixed(t *testing.T) {
	ft := newDialogForm("", "Team", false)
	ft.clickText(t, "Add")
	if ft.name.Err == "" {
		t.Fatal("it does not say what is wrong")
	}
	ft.r.Queue(key.EditEvent{Text: "Ann"})
	ft.frame()
	ft.keys(key.NameReturn)
	if !slices.Equal(ft.got, []Answer{Agreed}) || ft.d.Open || ft.name.Err != "" {
		t.Errorf("answers %v, open %v, error %q", ft.got, ft.d.Open, ft.name.Err)
	}
}

// dialogForm is a window with a dialog that has a form in it.
type dialogForm struct {
	*window
	d                   Dialog
	name, secret, about Field
	kind                Field
	menu                Menu
	got                 []Answer
}

func newDialogForm(name, plan string, danger bool) *dialogForm {
	ft := &dialogForm{name: Field{Label: "Name", Required: true}, secret: Field{Label: "Password", Password: true, Shown: true},
		about: Field{Label: "About", Lines: 2}, kind: Field{Label: "Plan", Required: true}, menu: Menu{Field: true, Title: "Plan"}}
	ft.name.Editor.SetText(name)
	ft.d = Dialog{Title: "A new person", Action: "Add", Danger: danger, Focus: &ft.name.Editor, Form: Form{&ft.name, &ft.secret, &ft.about, &ft.kind}}
	th := New(true, NewShaper(), Accent{})
	ft.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		if a := th.Dialog(gtx, &ft.d, func(gtx layout.Context) layout.Dimensions {
			field := func(f *Field) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, f) })
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, field(&ft.name), field(&ft.secret), field(&ft.about),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.FieldOf(gtx, &ft.kind, plan, func(gtx layout.Context) layout.Dimensions {
						d, _ := th.Menu(gtx, &ft.menu, "", plan, []MenuItem{{Label: "Free"}, {Label: "Team"}}, false)
						return d
					})
				}))
		}); a != Unanswered {
			ft.got = append(ft.got, a)
		}
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}}
	ft.frame()
	ft.d.Show()
	ft.frame()
	ft.frame()
	return ft
}
