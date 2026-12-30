package rime

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
)

// What opens with the keys knows where its control is too, wherever the pointer
// is: it stays inside the window, which is 800 by 600.
func TestKeysPlace(t *testing.T) {
	menu, pop := &Menu{Title: "Open"}, new(Popover)
	items := []MenuItem{{Label: "One"}, {Label: "Two"}, {Label: "Three"}}
	th := New(true, NewShaper(), Accent{})
	for _, tt := range []struct {
		id  string
		w   layout.Widget
		box func() image.Rectangle
		tag any
	}{
		{"a menu", func(gtx layout.Context) layout.Dimensions {
			d, _ := th.IconMenu(gtx, menu, "add", false, items)
			return d
		}, func() image.Rectangle { return menu.box }, &menu.button},
		{"a popover", func(gtx layout.Context) layout.Dimensions {
			return th.Popover(gtx, pop, func(gtx layout.Context) layout.Dimensions {
				return th.IconButton(gtx, &pop.Button, Standard, "add", "Open", false)
			}, layout.Spacer{Width: 100, Height: 100}.Layout)
		}, func() image.Rectangle { return pop.box }, &pop.Button},
	} {
		for id, over := range map[string]bool{"the pointer was never on it": false, "the pointer went away": true} {
			t.Run(tt.id+", "+id, func(t *testing.T) {
				menu, pop = &Menu{Title: "Open"}, new(Popover)
				at := image.Pt(760, 560)
				s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions { return offsetBy(gtx, at, tt.w) }}
				th.l = layer{}
				s.frame()
				if over {
					for _, p := range []f32.Point{{X: 765, Y: 565}, {X: 20, Y: 20}} {
						s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: p})
						s.frame()
					}
				}
				s.r.MoveFocus(key.FocusForward)
				s.frame()
				s.pressed(key.NameReturn)
				box := tt.box().Add(at)
				if tt.box().Empty() || !box.In(image.Rect(0, 0, 800, 600)) || box.Max.Y > at.Y {
					t.Errorf("it is at %v", box)
				}
			})
		}
	}
}
