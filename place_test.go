package rime

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget"
)

// What opens beside a control stays inside the window, which is 800 by 600, whatever
// opens it and wherever the pointer is.
func TestPlace(t *testing.T) {
	at, on, away := image.Pt(760, 560), f32.Pt(776, 576), f32.Pt(20, 20)
	move := func(s *window, to f32.Point) {
		s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: to})
		s.frame()
	}
	shortcut := func(s *window, c *widget.Clickable) { // the app clicks the control for it
		c.Click()
		s.frame()
		s.frame()
	}
	enter := func(s *window, _ *widget.Clickable) {
		s.r.MoveFocus(key.FocusForward)
		s.frame()
		s.pressed(key.NameReturn)
	}
	ways := []struct {
		id   string
		open func(s *window, c *widget.Clickable)
	}{
		{"a shortcut, and the pointer was never on it", shortcut},
		{"a shortcut, and the pointer went away", func(s *window, c *widget.Clickable) { move(s, on); move(s, away); shortcut(s, c) }},
		{"a click, and the pointer goes away", func(s *window, _ *widget.Clickable) { s.press(on); move(s, away); s.frame() }},
		{"a click", func(s *window, _ *widget.Clickable) { s.press(on) }},
		{"Enter, and the pointer was never on it", enter},
		{"Enter, and the pointer went away", func(s *window, c *widget.Clickable) { move(s, on); move(s, away); enter(s, c) }},
	}
	th := New(true, NewShaper(), Accent{})
	for _, tt := range []struct {
		id   string
		part func() (c *widget.Clickable, w layout.Widget, box func(s *window) image.Rectangle)
	}{
		{"a note", func() (*widget.Clickable, layout.Widget, func(*window) image.Rectangle) {
			c, n := new(widget.Clickable), new(Note)
			return c, func(gtx layout.Context) layout.Dimensions {
					if c.Clicked(gtx) {
						n.Say("Copied")
					}
					d := th.IconButton(gtx, c, Standard, "copy", "Copy", false)
					th.NoteFor(gtx, n, c, d)
					return d
				}, func(s *window) image.Rectangle {
					for _, k := range s.r.AppendSemantics(nil) {
						if k.Desc.Label == "Copied" {
							return k.Desc.Bounds
						}
					}
					return image.Rectangle{}
				}
		}},
		{"a menu", func() (*widget.Clickable, layout.Widget, func(*window) image.Rectangle) {
			m := &Menu{Title: "Open"}
			return &m.button, func(gtx layout.Context) layout.Dimensions {
				d, _ := th.IconMenu(gtx, m, "add", false, []MenuItem{{Label: "One"}, {Label: "Two"}, {Label: "Three"}})
				return d
			}, func(*window) image.Rectangle { return m.box.Add(at) }
		}},
		{"a popover", func() (*widget.Clickable, layout.Widget, func(*window) image.Rectangle) {
			p := new(Popover)
			return &p.Button, func(gtx layout.Context) layout.Dimensions {
				return th.Popover(gtx, p, func(gtx layout.Context) layout.Dimensions {
					return th.IconButton(gtx, &p.Button, Standard, "add", "Open", false)
				}, layout.Spacer{Width: 100, Height: 100}.Layout)
			}, func(*window) image.Rectangle { return p.box.Add(at) }
		}},
	} {
		for _, way := range ways {
			t.Run(tt.id+", with "+way.id, func(t *testing.T) {
				th.l = layer{}
				c, w, box := tt.part()
				s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions { return offsetBy(gtx, at, w) }}
				s.frame()
				way.open(s, c)
				if b := box(s); b.Size() == (image.Point{}) || !b.In(image.Rect(0, 0, 800-edge, 600-edge)) || b.Max.Y > at.Y {
					t.Errorf("it is at %v, for a control at %v", b, at)
				}
			})
		}
	}
}
