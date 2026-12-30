package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// window draws w and takes clicks and keys, at 10:20 on March 11, 2027.
type window struct {
	th  *Theme
	r   input.Router
	w   layout.Widget
	n   time.Duration
	now time.Time // a clock that the test moves, when it is not zero
}

func (s *window) frame() {
	s.n++
	now := s.now
	if now.IsZero() {
		now = time.Date(2027, 3, 11, 10, 20, 0, 0, time.UTC).Add(s.n * time.Second)
	}
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Now: now, Source: s.r.Source(),
		Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(800, 600))}
	s.th.Begin(gtx)
	gtx.Constraints.Min = image.Point{}
	s.w(gtx)
	s.th.End(gtx)
	s.r.Frame(ops)
}

func (s *window) click(t *testing.T, label string) {
	t.Helper()
	var at image.Rectangle
	for _, n := range s.r.AppendSemantics(nil) {
		if n.Desc.Label == label {
			at = n.Desc.Bounds
		}
	}
	if at.Empty() {
		t.Fatalf("nothing says %q", label)
	}
	s.press(f32.Pt(float32(at.Min.X+at.Max.X)/2, float32(at.Min.Y+at.Max.Y)/2))
}

func (s *window) press(at f32.Point) {
	for _, k := range []pointer.Kind{pointer.Move, pointer.Press, pointer.Release} {
		s.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at})
	}
	s.frame()
	s.frame()
}

func (s *window) keys(names ...key.Name) {
	for _, n := range names {
		if n == key.NameTab {
			s.r.MoveFocus(key.FocusForward)
		} else {
			s.r.Queue(key.Event{Name: n, State: key.Press})
		}
		s.frame()
		s.frame()
	}
}

const when = "2006-01-02 15:04"

// A click or the keys pick a day, and a time on it when there is one.
func TestDatePicker(t *testing.T) {
	const left, right, down, enter = key.NameLeftArrow, key.NameRightArrow, key.NameDownArrow, key.NameReturn
	for _, tc := range []struct {
		name   string
		time   bool
		value  string // before
		clicks []string
		keys   []key.Name
		want   string
		open   bool
	}{
		{"a day", false, "", []string{"Friday, March 5, 2027"}, nil, "2027-03-05 00:00", false},
		{"a day of the next month", false, "", []string{"Thursday, April 1, 2027"}, nil, "2027-04-01 00:00", false},
		{"another month", false, "2027-03-31 00:00", []string{"Previous month", "Sunday, February 28, 2027"}, nil, "2027-02-28 00:00", false},
		{"another year", false, "2024-02-29 00:00", []string{"Next year"}, []key.Name{enter}, "2025-02-28 00:00", false},
		{"a shorter month", false, "2027-03-31 00:00", nil, []key.Name{key.NamePageDown, enter}, "2027-04-30 00:00", false},
		{"with the keys, from today", false, "", nil, []key.Name{right, down, left, enter}, "2027-03-18 00:00", false},
		{"looked at, not picked", false, "", nil, []key.Name{right, key.NameEscape}, "", false},
		{"with a time, the next full hour", true, "", []string{"Friday, March 5, 2027"}, nil, "2027-03-05 11:00", true},
		{"another day, the same time", true, "2027-03-09 14:35", []string{"Friday, March 5, 2027"}, nil, "2027-03-05 14:35", true},
		{"another time, the same day", true, "2027-03-09 14:35", []string{"Time minute"}, []key.Name{"0", "5"}, "2027-03-09 14:05", true},
		{"a time and no day", true, "", []string{"Time Later"}, nil, "", true},
		{"Enter closes with a time too", true, "", nil, []key.Name{enter}, "2027-03-11 11:00", false},
		{"Space stays", true, "", nil, []key.Name{key.NameSpace}, "2027-03-11 11:00", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, changes := &DatePicker{Title: "Due", WithTime: tc.time}, 0
			p.Value, _ = time.Parse(when, tc.value)
			th := New(true, NewShaper(), Accent{})
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				d, changed := th.DatePicker(gtx, p)
				if changed {
					changes++
				}
				return d
			}}
			s.frame()
			s.click(t, "Due")
			for _, c := range tc.clicks {
				s.click(t, c)
			}
			s.keys(tc.keys...)
			got := ""
			if !p.Value.IsZero() {
				got = p.Value.Format(when)
			}
			if got != tc.want || p.cal.menu.Open != tc.open || (changes > 0) != (tc.want != tc.value) {
				t.Fatalf("%q, open %v, %d changes", got, p.cal.menu.Open, changes)
			}
		})
	}
}

// A range takes two picks in any order, and changes only with the second.
func TestDateRange(t *testing.T) {
	for _, tc := range []struct {
		name     string
		time     bool
		clicks   []string
		from, to string
		says     string
	}{
		{"two days", false, []string{"Friday, March 5, 2027", "Tuesday, March 9, 2027"}, "2027-03-05 00:00", "2027-03-09 00:00", "Mar 5 – Mar 9, 2027"},
		{"the last first", false, []string{"Tuesday, March 9, 2027", "Friday, March 5, 2027"}, "2027-03-05 00:00", "2027-03-09 00:00", "Mar 5 – Mar 9, 2027"},
		{"one day", false, []string{"Friday, March 5, 2027", "Friday, March 5, 2027"}, "2027-03-05 00:00", "2027-03-05 00:00", "Mar 5, 2027"},
		{"over months", false, []string{"Friday, March 5, 2027", "Next year", "Next month", "Sunday, April 9, 2028"}, "2027-03-05 00:00", "2028-04-09 00:00", "Mar 5, 2027 – Apr 9, 2028"},
		{"half", false, []string{"Friday, March 5, 2027"}, "0001-01-01 00:00", "0001-01-01 00:00", ""},
		{"with times, whole days", true, []string{"Friday, March 5, 2027", "Tuesday, March 9, 2027"}, "2027-03-05 00:00", "2027-03-09 23:59", "Mar 5, 2027, 00:00 – Mar 9, 2027, 23:59"},
		{"times the wrong way round on one day", true, []string{"Friday, March 5, 2027", "Friday, March 5, 2027", "Start time Later", "End time Later"}, "2027-03-05 00:59", "2027-03-05 01:00", "Mar 5, 2027, 00:59 – 01:00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &DateRange{Title: "Stay", WithTime: tc.time}
			th := New(true, NewShaper(), Accent{})
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				d, _ := th.DateRange(gtx, r)
				return d
			}}
			s.frame()
			s.click(t, "Stay")
			for _, c := range tc.clicks {
				s.click(t, c)
			}
			if from, to, says := r.From.Format(when), r.To.Format(when), r.cal.says(th, r.From, r.To); from != tc.from || to != tc.to || says != tc.says {
				t.Fatalf("%s to %s, %q", from, to, says)
			}
		})
	}
}

// A time is typed or stepped, and the keys go on to the next part of it.
func TestTimePicker(t *testing.T) {
	const up, down, left, right = key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow
	for _, tc := range []struct {
		name         string
		ampm         bool
		from         TimePicker
		keys         []key.Name // from the hour on
		hour, minute int
	}{
		{"typed", false, TimePicker{Hour: 9}, []key.Name{"1", "7", "4", "5"}, 17, 45},
		{"a digit that fills the hour", false, TimePicker{}, []key.Name{"7", "3", "0"}, 7, 30},
		{"no such hour", false, TimePicker{}, []key.Name{"2", "7", "1", "5"}, 7, 15},
		{"up and down", false, TimePicker{Hour: 23, Minute: 32}, []key.Name{up, right, down}, 0, 30},
		{"up from between", false, TimePicker{Minute: 58}, []key.Name{right, up}, 0, 0},
		{"Tab, and back", false, TimePicker{}, []key.Name{key.NameTab, "5", left, "8"}, 8, 5},
		{"in 12 hours, it stays in its half", true, TimePicker{Hour: 14}, []key.Name{"1", "1", "0", "5"}, 23, 5},
		{"12 AM is midnight", true, TimePicker{Hour: 14}, []key.Name{"1", "2", right, "A"}, 0, 0},
		{"12 PM is noon", true, TimePicker{Hour: 2}, []key.Name{"1", "2", right, "P"}, 12, 0},
		{"up turns AM to PM", true, TimePicker{Hour: 2}, []key.Name{right, right, up}, 14, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, th := &tc.from, New(true, NewShaper(), Accent{})
			p.Title, th.AmPm = "Alarm", tc.ampm
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				d, _ := th.TimePicker(gtx, p)
				return d
			}}
			s.frame()
			s.click(t, "Alarm hour")
			s.keys(tc.keys...)
			if p.Hour != tc.hour || p.Minute != tc.minute {
				t.Fatalf("%d:%02d", p.Hour, p.Minute)
			}
		})
	}
}

// Esc closes what is open over a dialog, and only then the dialog. A click
// beside a calendar closes it and presses nothing else.
func TestCloseOverDialog(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	p, m, c := &DatePicker{Title: "Due"}, &Menu{Title: "Size"}, &ColorPicker{Title: "Label"}
	d := &Dialog{Title: "New task", Action: "Add"}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		th.Dialog(gtx, d, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { d, _ := th.DatePicker(gtx, p); return d }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					d, _ := th.Menu(gtx, m, "", "", []MenuItem{{Label: "Small"}}, false)
					return d
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, c) }))
		})
		return layout.Dimensions{}
	}}
	d.Show()
	s.frame()
	s.frame()
	for title, open := range map[string]*bool{"Due": &p.cal.menu.Open, "Size": &m.Open, "Label": &c.pop.menu.Open} {
		s.click(t, title)
		if !*open {
			t.Fatal(title, "did not open")
		}
		s.keys(key.NameEscape)
		if *open || !d.Open {
			t.Fatalf("after Esc, %s is open: %v, the dialog: %v", title, *open, d.Open)
		}
	}
	s.click(t, "Due")
	s.press(f32.Pt(5, 5))
	if p.cal.menu.Open || !d.Open {
		t.Fatalf("after a click beside it, open: %v, the dialog: %v", p.cal.menu.Open, d.Open)
	}
	s.keys(key.NameEscape)
	if d.Open {
		t.Fatal("Esc did not close the dialog")
	}
}

// Tab goes around what is in an open calendar.
func TestCalendarKeysStay(t *testing.T) {
	th := New(true, NewShaper(), Accent{})
	var behind Field
	r := &DateRange{Title: "Stay", WithTime: true}
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		layout.Inset{Top: 500}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &behind) })
		d, _ := th.DateRange(gtx, r)
		return d
	}}
	s.frame()
	s.click(t, "Stay")
	last := false
	for range 12 {
		s.keys(key.NameTab)
		if s.r.Source().Focused(&behind.Editor) || s.r.Source().Focused(&r.cal.menu.button) {
			t.Fatal("Tab left the calendar")
		}
		last = last || s.r.Source().Focused(&r.cal.clocks[1].parts[1])
	}
	if !last {
		t.Fatal("Tab did not reach the last minute")
	}
}
