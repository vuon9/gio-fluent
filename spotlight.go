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
)

// Spotlight is a search bar that grows to what it finds, as the one of macOS. Up
// and Down move, Enter or a click picks, and Esc closes. Down with nothing typed
// shows all of the items. An item with a Sub opens the list of those, as in a
// Palette.
//
// It fills the window it is in. The package spotlight makes such a window, which
// opens over other apps. For a search in the window of the app, use Palette.
type Spotlight struct {
	Hint    string // in the empty search box
	Nothing string // what it says when nothing was found, or "" for "Nothing found"
	Rows    int    // how many it shows before they scroll, or 0 for 8
	Open    bool   // Show sets it, and Esc and a pick take it away
	Found   bool   // the items are those that you found for Text, in your own order

	// Flat shows the items in all lists as one long list, with the names of the lists
	// before them. Without it, each list opens on its own.
	Flat bool

	// SubPath is the item picked in the list inside the returned one, its Sub, then
	// the one in the list inside that, and so on. It is empty for one with no list.
	SubPath []int

	lookup
	shown bool
	all   bool // Down showed all of them, with nothing typed
}

// Show opens it, with nothing typed.
func (s *Spotlight) Show() {
	s.Open, s.shown, s.all = true, false, false
	s.clear()
}

// Text is what is typed. In the list inside an item it is still what found that.
func (s *Spotlight) Text() string {
	if len(s.steps) > 0 {
		return s.steps[0].typed
	}
	return s.search.Text()
}

// High is as high as it gets, for the size of its window.
func (s *Spotlight) High() unit.Dp {
	return spotlightBar() + 1 + 2*SpaceS + unit.Dp(s.most())*RowHeight
}

func (s *Spotlight) most() int { return cmp.Or(s.Rows, 8) }

func spotlightBar() unit.Dp { return ControlHeight + 2*SpaceM }

// closed says that it is only the bar.
func (s *Spotlight) closed() bool {
	return strings.TrimSpace(s.search.Text()) == "" && !s.all && len(s.steps) == 0
}

// listed is what it shows.
func (s *Spotlight) listed(items []MenuItem) sight {
	all := s.look(items, s.Found, s.Flat)
	if s.closed() {
		all.found, all.can = nil, nil
	}
	return all
}

// Spotlight lays out s. It is as high as what it shows, and returns the item that
// was picked in this frame, or -1.
func (th *Theme) Spotlight(gtx layout.Context, s *Spotlight, items []MenuItem) (layout.Dimensions, int) {
	s.search.SingleLine = true
	if s.Open && !s.shown {
		s.shown = true
		gtx.Execute(key.FocusCmd{Tag: &s.search})
	}
	was, run := s.listed(items), -1
	if s.closed() && pressed(gtx, &s.search, key.NameDownArrow) {
		s.all = true
		gtx.Execute(op.InvalidateCmd{})
	}
	if !s.Open {
		// It takes the keys while it is closed too, without doing anything with them.
		// Else Gio drops one that comes before its first frame, such as a quick Esc.
		s.keys(gtx, &s.search, nil, true)
	} else if path, closes := s.take(gtx, was, true); closes {
		s.Open = false
		if path != nil {
			run, s.SubPath = path[0], path[1:]
		}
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
	now := s.listed(items)
	wide, high := gtx.Constraints.Max.X, gtx.Dp(spotlightBar())
	th.spotlightBar(gtx, s, now, image.Pt(wide, high))
	if s.closed() {
		return layout.Dimensions{Size: image.Pt(wide, high)}, run
	}
	rows := slices.Clone(bared(now.all))
	for i := range rows {
		rows[i].beside = true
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
	if len(now.found) == 0 {
		d = tall(RowHeight, layout.Inset{Left: SpaceM + menuMark()}, th.Line(Body, th.Fg3, cmp.Or(s.Nothing, "Nothing found")).Layout)(gtx)
	} else {
		d = th.found(gtx, &s.finder, rows, now.found, now.can)
	}
	return layout.Dimensions{Size: image.Pt(wide, high+d.Size.Y+in)}, run
}

func (th *Theme) spotlightBar(gtx layout.Context, s *Spotlight, now sight, size image.Point) {
	gtx.Constraints = layout.Exact(size)
	in := SpaceS + SpaceM
	out := (icon20 - icon16) / 2 // the icon and the text are over those of the rows
	layout.Inset{Left: in - out, Right: in}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(SpaceM - out)}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, "search", icon20, th.Fg2) }),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return th.box(gtx, &s.lookup, now, s.Hint, Title) }))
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
