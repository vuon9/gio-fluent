package rime

import (
	"image"
	"slices"

	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// lookup is the search of a Palette or a Spotlight: what is typed, what was found,
// and the way into the lists inside the items.
type lookup struct {
	finder
	search   widget.Editor
	searched string // the text in the last frame
	steps    []crumb
	crumbs   []widget.Clickable // one for each step
}

// crumb is the way into the list inside an item, which is at path in the list
// before it.
type crumb struct {
	path  []int
	typed string // in that list, for the way back
	at    int    // the picked one of it
}

// sight is what a lookup shows: the items of the open list, then those inside them.
type sight struct {
	all   []MenuItem
	paths [][]int // of all, from the open list, or nil when that has no lists inside
	crumb []string
	found []int // of all
	can   []int // those of found that can be picked
	flat  bool
}

func (l *lookup) clear() {
	l.at, l.searched, l.steps, l.rows = 0, "", nil, nil
	l.search.SetText("")
	l.list.Position = layout.Position{}
}

// look finds what is typed in the open list, and in the lists inside its items.
// With given the app found the items itself, except those inside them. With flat
// the items in all lists are in one, and there is none to open.
func (l *lookup) look(items []MenuItem, given, flat bool) sight {
	s := sight{flat: flat}
	if flat {
		l.steps = nil
	}
	for i, st := range l.steps {
		for _, at := range st.path {
			if at >= len(items) || len(items[at].Sub) == 0 { // the app has others now
				l.steps = l.steps[:i]
				return l.look(items, given, flat)
			}
			s.crumb = append(s.crumb, items[at].Label)
			items = items[at].Sub
		}
	}
	s.all = items
	typed := l.search.Text()
	if given && len(l.steps) == 0 {
		typed = ""
	}
	if (typed != "" || flat) && slices.ContainsFunc(items, func(it MenuItem) bool { return len(it.Sub) > 0 }) {
		s.all = nil
		for i, it := range items {
			s.add(it, []int{i})
			if flat {
				s.inside(it, []int{i})
			}
		}
		for i, it := range items { // after all of the open list, which come first when they fit as well
			if !flat {
				s.inside(it, []int{i})
			}
		}
	}
	s.found = best(s.all, typed)
	s.can = slices.DeleteFunc(slices.Clone(s.found), func(i int) bool { return s.all[i].Heading || s.all[i].Off })
	l.rows = grown(l.rows, len(s.all))
	return s
}

func (s *sight) add(it MenuItem, path []int) {
	if s.flat && len(it.Sub) > 0 && !it.Off { // its items are there
		return
	}
	s.all, s.paths = append(s.all, it), append(s.paths, path)
}

// inside adds the items in the list of it, which is at path.
func (s *sight) inside(it MenuItem, path []int) {
	if it.Off {
		return
	}
	for i, sub := range it.Sub {
		sub.within = it.within + it.Label + " › "
		if sub.Icon == "" {
			sub.Icon = it.Icon
		}
		to := append(slices.Clone(path), i)
		s.add(sub, to)
		s.inside(sub, to)
	}
}

// take takes the keys and the clicks. It returns the path of the item that was
// picked, or nil, and whether to close. An item with a list inside opens that.
func (l *lookup) take(gtx layout.Context, s sight, top bool) (path []int, closes bool) {
	to := len(l.steps)
	if to > 0 && l.search.Text() == "" && pressed(gtx, &l.search, key.NameDeleteBackward) {
		to--
	}
	for i := range l.steps {
		if l.crumbs[i].Clicked(gtx) {
			to = i
		}
	}
	run, esc := l.keys(gtx, &l.search, s.can, top)
	for _, i := range s.can {
		if l.rows[i].Clicked(gtx) {
			run = i
		}
	}
	if esc && to == len(l.steps) {
		if to == 0 {
			return nil, true
		}
		to--
	}
	switch {
	case to < len(l.steps):
		was := l.steps[to]
		l.steps = l.steps[:to]
		l.open(gtx, was.typed, was.at)
	case run >= 0:
		at := []int{run}
		if s.paths != nil {
			at = s.paths[run]
		}
		if len(s.all[run].Sub) > 0 {
			l.steps = append(l.steps, crumb{at, l.search.Text(), l.at})
			l.crumbs = grown(l.crumbs, len(l.steps))
			l.open(gtx, "", 0)
			break
		}
		for _, st := range l.steps {
			path = append(path, st.path...)
		}
		return append(path, at...), true
	}
	return nil, false
}

// open shows a list with typed in the search box and the item at picked.
func (l *lookup) open(gtx layout.Context, typed string, at int) {
	l.search.SetText(typed)
	l.search.SetCaret(l.search.Len(), l.search.Len())
	l.searched, l.at, l.rows = typed, at, nil
	l.list.Position = layout.Position{}
	gtx.Execute(key.FocusCmd{Tag: &l.search})
	gtx.Execute(op.InvalidateCmd{})
}

// box lays out the search box, after the names of the lists that it is in. A
// click on one goes back to where it was picked.
func (th *Theme) box(gtx layout.Context, l *lookup, s sight, hint string, size unit.Sp) layout.Dimensions {
	var kids []layout.FlexChild
	n := 0
	for i, st := range l.steps {
		for range st.path {
			name := s.crumb[n]
			n++
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Constraints{Max: image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(crumbWide)), gtx.Constraints.Max.Y)}
				return th.press(gtx, &l.crumbs[i], semantic.Button, "", RadiusC, func(gtx layout.Context) layout.Dimensions {
					fg := th.Fg2
					if l.crumbs[i].Hovered() {
						fg = th.Fg1
					}
					return th.Line(size, fg, name).Layout(gtx)
				})
			}), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: SpaceXS, Right: SpaceXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return Icon(gtx, "chevron_right", icon14, th.Fg3)
				})
			}))
		}
	}
	if n > 0 {
		hint = ""
	}
	gtx.Constraints.Min.Y = 0
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		e := th.Editor(&l.search, hint)
		e.TextSize = size
		return e.Layout(gtx)
	}))...)
}
