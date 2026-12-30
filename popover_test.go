package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget"
)

// popTest is a window with a button that opens a popover at a place in it, and
// a field. On the card are a field, a select and a button that closes it.
type popTest struct {
	*window
	p           Popover
	in, other   Field
	size        Menu
	picked      int
	save, under widget.Clickable
	clicks      int
	at          image.Point
	now         time.Time
}

func newPopTest(p Popover) *popTest {
	pt := &popTest{p: p, at: image.Pt(300, 200), now: time.Unix(1000, 0)}
	pt.size = Menu{Title: "Size", Field: true}
	th := New(true, NewShaper(), Accent{})
	pt.window = &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		gtx.Now = pt.now
		return layout.Stack{}.Layout(gtx,
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Constraints{Max: image.Pt(200, 40)}
				return th.Field(gtx, &pt.other)
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 500}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if pt.under.Clicked(gtx) {
						pt.clicks++
					}
					return th.IconButton(gtx, &pt.under, Standard, "copy", "Under", false)
				})
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 0, Left: 0}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return offsetBy(gtx, pt.at, func(gtx layout.Context) layout.Dimensions {
						return th.Popover(gtx, &pt.p, func(gtx layout.Context) layout.Dimensions {
							return th.IconButton(gtx, &pt.p.Button, Standard, "filter", "Filters", false)
						}, pt.card)
					})
				})
			}))
	}}
	pt.frame()
	return pt
}

func offsetBy(gtx layout.Context, at image.Point, w layout.Widget) layout.Dimensions {
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(at.X, 1)} }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(1, at.Y)} }),
				layout.Rigid(w))
		}))
}

func (pt *popTest) card(gtx layout.Context) layout.Dimensions {
	th := pt.th
	if pt.save.Clicked(gtx) {
		pt.p.Open = false
	}
	sizes := []MenuItem{{Label: "Small"}, {Label: "Large"}}
	sizes[pt.picked].Checked = true
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = 200
			return th.Field(gtx, &pt.in)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, i := th.Menu(gtx, &pt.size, "", "", sizes, false)
			if i >= 0 {
				pt.picked = i
			}
			return d
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, &pt.save, Primary, "checkmark", "Save", false)
		}))
}

func (pt *popTest) to(at image.Point, wait time.Duration) {
	pt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(at.X), float32(at.Y))})
	pt.frame()
	pt.frame()
	pt.now = pt.now.Add(wait)
	pt.frame()
	pt.frame()
}

func (pt *popTest) has(t *testing.T, what string, tag event.Tag) {
	t.Helper()
	if !pt.r.Source().Focused(tag) {
		t.Errorf("%s: the keys are at %T", what, pt.r.Source().Focus())
	}
}

// It closes in every way it should, and the keys go back to its button.
func TestPopoverCloses(t *testing.T) {
	for _, tt := range []struct {
		id string
		do func(t *testing.T, pt *popTest)
	}{
		{"Esc", func(t *testing.T, pt *popTest) { pt.keys(key.NameEscape) }},
		{"a click beside it", func(t *testing.T, pt *popTest) { pt.press(f32.Pt(20, 510)) }},
		{"a click on its button", func(t *testing.T, pt *popTest) { pt.press(f32.Pt(310, 210)) }},
		{"a button in it", func(t *testing.T, pt *popTest) { pt.click(t, "Save") }},
		{"Tab past its last", func(t *testing.T, pt *popTest) { pt.keys(key.NameTab, key.NameTab, key.NameTab, key.NameTab) }},
		{"Shift and Tab before its first", func(t *testing.T, pt *popTest) { pt.r.MoveFocus(key.FocusBackward); pt.frame(); pt.frame() }},
	} {
		t.Run(tt.id, func(t *testing.T) {
			pt := newPopTest(Popover{})
			pt.r.Source().Execute(key.FocusCmd{Tag: &pt.p.Button})
			pt.frame()
			pt.press(f32.Pt(310, 210)) // not by its name, which its title says too
			if !pt.p.Open {
				t.Fatal("it did not open")
			}
			pt.has(t, "open", &pt.p)
			tt.do(t, pt)
			pt.frame()
			if pt.p.Open {
				t.Error("it is still open")
			}
			pt.has(t, "closed", &pt.p.Button)
			if pt.clicks != 0 {
				t.Error("the click went through to what is under it")
			}
		})
	}
}

// What is on the card works as anywhere else: a click on it, typing, and a
// menu of its own, which closes alone.
func TestPopoverHoldsAnything(t *testing.T) {
	pt := newPopTest(Popover{})
	pt.p.Focus = &pt.in.Editor
	pt.click(t, "Filters")
	pt.has(t, "open", &pt.in.Editor)
	pt.r.Queue(key.EditEvent{Text: "ann"})
	pt.frame()
	if pt.in.Text() != "ann" {
		t.Errorf("typed %q", pt.in.Text())
	}
	pt.click(t, "Size")
	if !pt.size.Open || !pt.p.Open {
		t.Fatalf("the menu is open: %v, and the popover: %v", pt.size.Open, pt.p.Open)
	}
	pt.clickText(t, "Large")
	if pt.picked != 1 || pt.size.Open || !pt.p.Open {
		t.Errorf("picked %d, the menu is open: %v, and the popover: %v", pt.picked, pt.size.Open, pt.p.Open)
	}
	pt.click(t, "Size")
	pt.keys(key.NameEscape)
	if pt.size.Open || !pt.p.Open {
		t.Errorf("Esc once: the menu is open: %v, and the popover: %v", pt.size.Open, pt.p.Open)
	}
	pt.keys(key.NameEscape)
	if pt.p.Open {
		t.Error("Esc twice, and it is still open")
	}
}

// Esc closes a popover in a dialog, and then the dialog.
func TestPopoverInDialog(t *testing.T) {
	th, d, p := New(true, NewShaper(), Accent{}), &Dialog{Title: "Share", Open: true}, new(Popover)
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		th.Dialog(gtx, d, func(gtx layout.Context) layout.Dimensions {
			return th.Popover(gtx, p, func(gtx layout.Context) layout.Dimensions {
				return th.IconButton(gtx, &p.Button, Standard, "info", "More", false)
			}, th.Text(Body, th.Fg1, "On the card").Layout)
		})
		return layout.Dimensions{}
	}}
	s.frame()
	s.frame()
	s.click(t, "More")
	if !p.Open || !d.Open {
		t.Fatalf("open: %v, the dialog: %v", p.Open, d.Open)
	}
	s.keys(key.NameEscape)
	if p.Open || !d.Open {
		t.Fatalf("Esc once: %v, the dialog: %v", p.Open, d.Open)
	}
	s.keys(key.NameEscape)
	if d.Open {
		t.Error("Esc twice, and the dialog is still open")
	}
}

// With Hover it opens under the pointer, and takes nothing from the rest.
func TestPopoverHover(t *testing.T) {
	button, away, rest := image.Pt(310, 210), image.Pt(700, 500), popoverRest+time.Millisecond
	open := func() *popTest {
		pt := newPopTest(Popover{Hover: true})
		pt.r.Source().Execute(key.FocusCmd{Tag: &pt.other.Editor})
		pt.to(button, popoverRest/2)
		if pt.p.Open {
			t.Fatal("it opened at once")
		}
		pt.to(button.Add(image.Pt(1, 0)), rest)
		if !pt.p.Open {
			t.Fatal("it did not open")
		}
		pt.has(t, "open", &pt.other.Editor)
		return pt
	}
	pt := open()
	pt.to(button.Add(image.Pt(10, 60)), 2*hoverLeave)
	if !pt.p.Open {
		t.Error("it closed under the pointer")
	}
	pt.to(away, hoverLeave/2)
	if !pt.p.Open {
		t.Error("it closed at once")
	}
	pt.to(away.Add(image.Pt(1, 0)), 2*hoverLeave)
	if pt.p.Open {
		t.Error("it did not close")
	}
	pt.has(t, "closed", &pt.other.Editor)

	pt = open()
	pt.click(t, "Under")
	if pt.clicks != 1 {
		t.Error("the rest of the window does not work while it is open")
	}

	pt = open()
	pt.press(f32.Pt(310, 210))
	pt.to(away, 2*hoverLeave)
	if !pt.p.Open {
		t.Error("it did not stay after a click")
	}
	pt.has(t, "clicked", &pt.p)
	pt.keys(key.NameEscape)
	if pt.p.Open {
		t.Error("Esc did not close it")
	}
	pt.has(t, "closed again", &pt.other.Editor)

	pt = open()
	pt.keys(key.NameEscape)
	pt.to(button.Add(image.Pt(2, 0)), rest)
	if pt.p.Open {
		t.Error("it is open after Esc, with the pointer still there")
	}
}

// A preview opens for the pointer and for Tab, and leaves the click to the app.
func TestPopoverPreview(t *testing.T) {
	button, away, rest := image.Pt(310, 210), image.Pt(700, 500), tipDelay+time.Millisecond
	pt := newPopTest(Popover{Preview: true})
	pt.to(button, rest)
	if !pt.p.Open {
		t.Fatal("it did not open under the pointer")
	}
	pt.press(f32.Pt(310, 210))
	pt.now = pt.now.Add(rest)
	pt.frame()
	if pt.p.Open {
		t.Error("it is open after a click")
	}
	pt.to(away, 2*hoverLeave)

	pt = newPopTest(Popover{Preview: true})
	pt.r.Source().Execute(key.FocusCmd{Tag: &pt.under})
	pt.frame()
	pt.keys(key.NameTab)
	pt.has(t, "Tab", &pt.p.Button)
	if pt.p.Open {
		t.Error("it opened at once")
	}
	pt.now = pt.now.Add(rest)
	pt.frame()
	pt.frame()
	if !pt.p.Open {
		t.Fatal("it did not open for Tab")
	}
	pt.has(t, "open", &pt.p.Button)
	if want := image.Pt(300, 200); pt.p.org != want {
		t.Errorf("its control is at %v, want %v", pt.p.org, want)
	}
	pt.r.MoveFocus(key.FocusBackward)
	pt.frame()
	pt.now = pt.now.Add(2 * hoverLeave)
	pt.frame()
	pt.frame()
	if pt.p.Open {
		t.Error("it is open after Shift and Tab")
	}

	clicks, p, th := 0, &Popover{Preview: true}, New(true, NewShaper(), Accent{})
	s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
		if p.Button.Clicked(gtx) {
			clicks++
		}
		return th.Popover(gtx, p, func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, &p.Button, Standard, "add", "Go", false)
		}, layout.Spacer{Width: 50, Height: 50}.Layout)
	}}
	s.frame()
	s.click(t, "Go")
	if clicks != 1 || p.Open {
		t.Errorf("a click: the app got %d, and it is open: %v", clicks, p.Open)
	}
}

// It goes on its side of the control, on the other one when there is no room,
// and never out of the window, which is 800 by 600.
func TestPopoverPlace(t *testing.T) {
	const w, h = 32, 32 // of the button
	for _, tt := range []struct {
		id    string
		p     Popover
		at    image.Point
		right func(card image.Rectangle, at image.Point) bool
	}{
		{"below", Popover{}, image.Pt(300, 100), func(c image.Rectangle, at image.Point) bool { return c.Min == at.Add(image.Pt(0, h+int(SpaceSNudge))) }},
		{"above", Popover{Side: PopoverAbove}, image.Pt(300, 300), func(c image.Rectangle, at image.Point) bool {
			return c.Max.Y == at.Y-int(SpaceSNudge) && c.Min.X == at.X
		}},
		{"right", Popover{Side: PopoverRight}, image.Pt(300, 100), func(c image.Rectangle, at image.Point) bool { return c.Min == at.Add(image.Pt(w+int(SpaceSNudge), 0)) }},
		{"left", Popover{Side: PopoverLeft}, image.Pt(400, 100), func(c image.Rectangle, at image.Point) bool {
			return c.Max.X == at.X-int(SpaceSNudge) && c.Min.Y == at.Y
		}},
		{"in the middle", Popover{Align: layout.Middle}, image.Pt(300, 100), func(c image.Rectangle, at image.Point) bool { return c.Min.X == at.X+(w-c.Dx())/2 }},
		{"at the end", Popover{Align: layout.End}, image.Pt(400, 100), func(c image.Rectangle, at image.Point) bool { return c.Max.X == at.X+w }},
		{"no room below", Popover{}, image.Pt(300, 540), func(c image.Rectangle, at image.Point) bool { return c.Max.Y == at.Y-int(SpaceSNudge) }},
		{"no room above", Popover{Side: PopoverAbove}, image.Pt(300, 20), func(c image.Rectangle, at image.Point) bool { return c.Min.Y == at.Y+h+int(SpaceSNudge) }},
		{"no room at the right", Popover{Side: PopoverRight}, image.Pt(700, 100), func(c image.Rectangle, at image.Point) bool { return c.Max.X == at.X-int(SpaceSNudge) }},
		{"no room at the left", Popover{Side: PopoverLeft}, image.Pt(40, 100), func(c image.Rectangle, at image.Point) bool { return c.Min.X == at.X+w+int(SpaceSNudge) }},
		{"at the window's edge", Popover{}, image.Pt(740, 100), func(c image.Rectangle, at image.Point) bool { return c.Max.X == 800-edge }},
	} {
		t.Run(tt.id, func(t *testing.T) {
			pt := newPopTest(tt.p)
			pt.at = tt.at
			pt.frame()
			pt.click(t, "Filters")
			if card := pt.p.box.Add(pt.p.org); pt.p.org != tt.at || !tt.right(card, tt.at) {
				t.Errorf("the control is at %v, which should be %v, and the card at %v", pt.p.org, tt.at, card)
			}
		})
	}
}

// In a row of them the pointer goes on from an open one to the next at once. One
// on the card of another opens beside it.
func TestPopoverGoesOn(t *testing.T) {
	for _, tt := range []struct {
		id     string
		inside bool // the second is on the card of the first
		click  bool // the first was clicked, and stays
		first  bool // it is open after
		second bool
	}{
		{"in a row", false, false, false, true},
		{"on its card", true, false, true, false},
		{"after a click", false, true, true, false},
	} {
		t.Run(tt.id, func(t *testing.T) {
			a, b := &Popover{Hover: true}, &Popover{Hover: true}
			th := New(true, NewShaper(), Accent{})
			pop := func(p *Popover, name string, card layout.Widget) layout.Widget {
				return func(gtx layout.Context) layout.Dimensions {
					return th.Popover(gtx, p, func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, &p.Button, Standard, "", name) }, card)
				}
			}
			text := th.Text(Body, th.Fg1, "Card").Layout
			s := &window{th: th, now: time.Unix(1000, 0)}
			s.w = func(gtx layout.Context) layout.Dimensions {
				second := pop(b, "Second", text)
				if tt.inside {
					return pop(a, "First", second)(gtx)
				}
				return layout.Flex{}.Layout(gtx, layout.Rigid(pop(a, "First", text)), layout.Rigid(second))
			}
			to := func(at image.Point) {
				s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: layout.FPt(at)})
				s.frame()
				s.frame()
			}
			s.frame()
			to(image.Pt(20, 15))
			s.now = s.now.Add(popoverRest + time.Millisecond)
			s.frame()
			s.frame()
			if !a.Open {
				t.Fatal("the first did not open")
			}
			if tt.click {
				s.press(f32.Pt(20, 15))
				s.frame()
			}
			next := image.Pt(a.size.X+20, 15)
			if tt.inside {
				next = a.box.Min.Add(image.Pt(30, 30))
			}
			to(next)
			if a.Open != tt.first || b.Open != tt.second {
				t.Errorf("the first is open %v and the second %v, want %v and %v", a.Open, b.Open, tt.first, tt.second)
			}
		})
	}
}
