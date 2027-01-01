package rime

import (
	"cmp"
	"image"
	"slices"
	"strings"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Spotlight is a search bar that grows to what it finds, as the one of macOS. Up
// and Down move, Enter or a click picks, and Esc closes. Down with nothing typed
// shows all of the items.
//
// It fills the window it is in. The package spotlight makes such a window, which
// opens over other apps. For a search in the window of the app, use Palette.
type Spotlight struct {
	Hint    string // in the empty search box
	Nothing string // what it says when nothing was found, or "" for "Nothing found"
	Rows    int    // how many it shows before they scroll, or 0 for 8
	Open    bool   // Show sets it, and Esc and a pick take it away
	Found   bool   // the items are those that you found for Text, in your own order

	finder
	search   widget.Editor
	shown    bool
	all      bool // Down showed all of them, with nothing typed
	searched string
}

// Show opens it, with nothing typed.
func (s *Spotlight) Show() {
	s.Open, s.shown, s.all, s.at, s.searched = true, false, false, 0, ""
	s.search.SetText("")
	s.list.Position = layout.Position{}
}

// Text is what is typed.
func (s *Spotlight) Text() string { return s.search.Text() }

// High is as high as it gets, for the size of its window.
func (s *Spotlight) High() unit.Dp {
	return spotlightBar() + 1 + 2*SpaceS + unit.Dp(s.most())*RowHeight
}

func (s *Spotlight) most() int { return cmp.Or(s.Rows, 8) }

func spotlightBar() unit.Dp { return ControlHeight + 2*SpaceM }

// listed is the items to show, those that fit best first. One that only has the
// letters of a word in order is there when no other fits.
func (s *Spotlight) listed(items []MenuItem) []int {
	typed := strings.TrimSpace(s.search.Text())
	if typed == "" && !s.all {
		return nil
	}
	var out []int
	for _, fuzzy := range []bool{false, true} {
		fits := make([]int, len(items))
		for i, it := range items {
			fits[i] = 1
			if !s.Found && typed != "" {
				fits[i] = it.fits(typed, fuzzy)
			}
			if fits[i] > 0 && (typed == "" || s.Found || !it.Heading) {
				out = append(out, i)
			}
		}
		if len(out) > 0 {
			slices.SortStableFunc(out, func(a, b int) int { return fits[b] - fits[a] })
			break
		}
	}
	return out
}

// Spotlight lays out s. It is as high as what it shows, and returns the item that
// was picked in this frame, or -1.
func (th *Theme) Spotlight(gtx layout.Context, s *Spotlight, items []MenuItem) (layout.Dimensions, int) {
	s.search.SingleLine = true
	if s.Open && !s.shown {
		s.shown = true
		gtx.Execute(key.FocusCmd{Tag: &s.search})
	}
	items = bared(items)
	beside := make([]MenuItem, len(items))
	for i, it := range items {
		it.beside = true
		beside[i] = it
	}
	s.rows = grown(s.rows, len(items))
	can := func(found []int) []int {
		return slices.DeleteFunc(slices.Clone(found), func(i int) bool { return items[i].Heading || items[i].Off })
	}
	// It takes the keys while it is closed too, without doing anything with them.
	// Else Gio drops one that comes before its first frame, such as a quick Esc.
	was := s.listed(items)
	if len(was) == 0 && s.search.Text() == "" && pressed(gtx, &s.search, key.NameDownArrow) {
		s.all = true
		gtx.Execute(op.InvalidateCmd{})
	}
	run, esc := s.keys(gtx, &s.search, can(was), true)
	for _, i := range can(was) {
		if s.rows[i].Clicked(gtx) {
			run = i
		}
	}
	if !s.Open {
		run = -1
	}
	if run >= 0 || esc {
		s.Open = false
	}
	for { // what is typed shows its items in the same frame
		if _, ok := s.search.Update(gtx); !ok {
			break
		}
	}
	if text := s.search.Text(); text != s.searched {
		s.searched, s.all, s.at = text, false, 0
		s.list.Position = layout.Position{}
		gtx.Execute(op.InvalidateCmd{}) // what the app finds for it comes in the next frame
	}
	found := s.listed(items)
	wide, high := gtx.Constraints.Max.X, gtx.Dp(spotlightBar())
	th.spotlightBar(gtx, s, image.Pt(wide, high))
	if s.search.Text() == "" && !s.all {
		return layout.Dimensions{Size: image.Pt(wide, high)}, run
	}

	line := gtx
	line.Constraints = layout.Exact(image.Pt(wide, gtx.Dp(1)))
	at := op.Offset(image.Pt(0, high)).Push(gtx.Ops)
	th.Divider(line, false)
	at.Pop()
	in := gtx.Dp(SpaceS)
	high += gtx.Dp(1) + in
	defer op.Offset(image.Pt(in, high)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Constraints{Max: image.Pt(wide-2*in, s.most()*gtx.Dp(RowHeight))}
	var d layout.Dimensions
	if len(found) == 0 {
		d = tall(RowHeight, layout.Inset{Left: SpaceM + menuMark()}, th.Line(Body, th.Fg3, cmp.Or(s.Nothing, "Nothing found")).Layout)(gtx)
	} else {
		d = th.found(gtx, &s.finder, beside, found, can(found))
	}
	return layout.Dimensions{Size: image.Pt(wide, high+d.Size.Y+in)}, run
}

func (th *Theme) spotlightBar(gtx layout.Context, s *Spotlight, size image.Point) {
	gtx.Constraints = layout.Exact(size)
	in := SpaceS + SpaceM
	out := (icon20 - icon16) / 2 // the icon and the text are over those of the rows
	layout.Inset{Left: in - out, Right: in}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(SpaceM - out)}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "search", icon20, th.Fg2) }),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = 0
				e := th.Editor(&s.search, s.Hint)
				e.TextSize = Title
				return e.Layout(gtx)
			}))
	})
}

// pressed takes a press of the key name from what has the keys at tag.
func pressed(gtx layout.Context, tag event.Tag, name key.Name) bool {
	for {
		ev, ok := gtx.Event(key.Filter{Focus: tag, Name: name})
		if !ok {
			return false
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			return true
		}
	}
}
