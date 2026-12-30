package rime

import (
	"image"
	"image/color"
	"slices"

	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Toolbar is a row of controls of any kind that is one stop for Tab. Left and
// Right go from one to the next and around, and Home and End to the first and
// the last. Tab goes out of it, and later comes back to the one it left.
//
// A control that needs the arrow keys keeps them, such as a slider, so Tab goes
// on from there. In a field they move the caret, and go on from its ends: put a
// field last.
type Toolbar struct {
	Title   string // what it is for, for screen readers
	Upright bool   // from the top down, with Up and Down. A button has its text under its icon there
	OffToo  bool   // the arrow keys go to disabled buttons and menus too, so that their titles can be read
	Icons   bool   // with too little room for all texts, what has an icon too shows only that, and its text as a title. Not with Upright

	last  event.Tag // the one that had the keys last
	at    int       // its place, for one that was there instead of it, such as the icon of a Search
	in    bool      // it has them, in the last frame
	wide  int       // the buttons with a text, when it is upright
	room  int       // in the last frame
	small bool      // there is too little of it for the texts
}

// Toolbar lays out ws in t, with a little room between them. A nil one is a line
// that sets groups apart.
func (th *Theme) Toolbar(gtx layout.Context, t *Toolbar, ws ...layout.Widget) layout.Dimensions {
	st := gtx.Source.StopsIn(t)
	if gtx.Enabled() {
		t.enter(gtx, th, st)
		t.leaveField(gtx, th, st)
	}
	was := th.l.bar
	var d layout.Dimensions
	var call op.CallOp
	texts, room := t.Icons && !t.Upright, gtx.Constraints.Max.X
	if !texts || room != t.room { // a field in it may have taken what is left, so it starts with the texts
		t.small = false
	}
	t.room = room
	for range 2 { // again when its widest button is another, or the texts have no room or have it again
		th.l.bar = barIn{on: true, upright: t.Upright, wide: t.wide, texts: texts, icons: t.small, offToo: t.OffToo && gtx.Enabled(), source: gtx.Source}
		m := op.Record(gtx.Ops)
		all := 0
		d, all = t.layout(gtx, th, ws)
		call = m.Stop()
		small := texts && all+th.l.bar.lacks > room
		if th.l.bar.most == t.wide && small == t.small {
			break
		}
		t.wide, t.small = th.l.bar.most, small
	}
	th.l.bar = was
	if gtx.Enabled() { // after the controls, which take the keys they need
		t.keys(gtx, th, st)
	}
	ring := gtx.Dp(ringOut)
	defer clip.Rect(image.Rectangle{Max: d.Size}.Inset(-ring)).Push(gtx.Ops).Pop()
	semantic.LabelOp(t.Title).Add(gtx.Ops)
	event.Op(gtx.Ops, t)
	call.Add(gtx.Ops)
	return d
}

// layout is also how wide all of it is, which can be more than there is room for.
func (t *Toolbar) layout(gtx layout.Context, th *Theme, ws []layout.Widget) (d layout.Dimensions, all int) {
	gap := SpaceXS
	all = max(len(ws)-1, 0) * gtx.Dp(gap)
	kids := make([]layout.FlexChild, 0, 2*len(ws))
	for i, w := range ws {
		if i > 0 {
			kids = append(kids, layout.Rigid(layout.Spacer{Width: gap, Height: gap}.Layout))
		}
		if w == nil {
			w = func(gtx layout.Context) layout.Dimensions {
				in := layout.Inset{Left: gap, Right: gap}
				if t.Upright {
					in = layout.Inset{Top: gap, Bottom: gap}
				}
				long := gtx.Dp(icon18)
				if t.wide > 0 {
					long = t.wide - gtx.Dp(SpaceL)
				}
				gtx.Constraints = layout.Constraints{Max: image.Pt(long, long)}
				return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, !t.Upright) })
			}
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d := w(gtx)
			all += d.Size.X
			return d
		}))
	}
	gtx.Constraints.Min = image.Point{}
	axis := layout.Horizontal
	if t.Upright {
		axis = layout.Vertical
	}
	d = layout.Flex{Axis: axis, Alignment: layout.Middle}.Layout(gtx, kids...)
	return d, all
}

// barButton says whether a button has its text under its icon, as in an upright
// Toolbar, and the radius of its corners.
func (th *Theme) barButton(icon, label string) (r unit.Dp, over bool) {
	if th.l.bar.upright && icon != "" && label != "" {
		return RadiusM, true
	}
	return RadiusC, false
}

// barIcon says whether a button shows only its icon, in a Toolbar with Icons.
func (th *Theme) barIcon(icon, label string) bool {
	return th.l.bar.icons && icon != "" && label != ""
}

// barLacks tells a Toolbar with Icons how much wider than d a button is with all of
// its text, which is what full draws.
func (th *Theme) barLacks(gtx layout.Context, d layout.Dimensions, full layout.Widget) {
	if th.l.bar.texts {
		th.l.bar.lacks += widthOf(wideOf(gtx), full) - d.Size.X
	}
}

// iconOver is a button with a small text under its icon. In a bar they are all
// as wide as the widest.
func (th *Theme) iconOver(gtx layout.Context, icon, label string, bg, fg color.NRGBA) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	m := op.Record(gtx.Ops)
	d := layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon20, fg) }),
		layout.Rigid(layout.Spacer{Height: SpaceXXS}.Layout),
		layout.Rigid(th.Label(Caption, fg, label).Layout))
	face := m.Stop()
	needs := max(d.Size.X+gtx.Dp(SpaceL), gtx.Dp(iconOverWide))
	th.l.bar.most = max(th.l.bar.most, needs)
	size := image.Pt(max(needs, th.l.bar.wide), d.Size.Y+gtx.Dp(2*SpaceSNudge))
	if bg.A > 0 {
		Fill(gtx, size, RadiusM, bg)
	}
	defer op.Offset(image.Pt((size.X-d.Size.X)/2, gtx.Dp(SpaceSNudge))).Push(gtx.Ops).Pop()
	face.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

// enter brings Tab back to the control that it left, and not to the first.
func (t *Toolbar) enter(gtx layout.Context, th *Theme, st input.Stops) {
	focus := gtx.Source.Focus()
	at := slices.Index(st.In, focus)
	if at >= 0 && !t.in && (st.Tabbed || th.l.tabTo == focus) && t.last != nil {
		if at = slices.Index(st.In, t.last); at < 0 {
			at = min(t.at, len(st.In)-1)
		}
		focus = st.In[at]
		gtx.Execute(key.FocusCmd{Tag: focus})
	}
	if t.in = at >= 0; t.in {
		t.last, t.at = focus, at
	}
}

// leaveField takes the arrow keys at the ends of a field's text, before the
// field does.
func (t *Toolbar) leaveField(gtx layout.Context, th *Theme, st input.Stops) {
	for {
		ed, ok := gtx.Source.Focus().(*widget.Editor)
		at := -1
		if ok {
			at = slices.Index(st.In, event.Tag(ed))
		}
		if at < 0 || t.Upright {
			return
		}
		start, end := ed.Selection()
		var fs []event.Filter
		if start == end && start == 0 {
			fs = append(fs, key.Filter{Focus: ed, Name: key.NameLeftArrow})
		}
		if start == end && start == ed.Len() {
			fs = append(fs, key.Filter{Focus: ed, Name: key.NameRightArrow})
		}
		if len(fs) == 0 {
			return
		}
		ev, ok := gtx.Event(fs...)
		if !ok {
			return
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			by := 1
			if e.Name == key.NameLeftArrow {
				by = -1
			}
			t.to(gtx, st, th.step(at, by, len(st.In)))
		}
	}
}

func (t *Toolbar) to(gtx layout.Context, st input.Stops, at int) {
	t.last = st.In[at]
	gtx.Execute(key.FocusCmd{Tag: t.last})
	gtx.Execute(op.InvalidateCmd{})
}

func (t *Toolbar) keys(gtx layout.Context, th *Theme, st input.Stops) {
	back, on := key.NameLeftArrow, key.NameRightArrow
	if t.Upright {
		back, on = key.NameUpArrow, key.NameDownArrow
	}
	var fs []event.Filter
	for _, tag := range st.In {
		for _, name := range []key.Name{back, on, key.NameHome, key.NameEnd} {
			fs = append(fs, key.Filter{Focus: tag, Name: name})
		}
		fs = append(fs, key.Filter{Focus: tag, Name: key.NameTab, Optional: key.ModShift})
	}
	for len(fs) > 0 {
		ev, ok := gtx.Event(fs...)
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		at := slices.Index(st.In, gtx.Source.Focus())
		if !ok || e.State != key.Press || at < 0 {
			continue
		}
		switch e.Name {
		case back:
			t.to(gtx, st, th.step(at, -1, len(st.In)))
		case on:
			t.to(gtx, st, th.step(at, 1, len(st.In)))
		case key.NameHome:
			t.to(gtx, st, 0)
		case key.NameEnd:
			t.to(gtx, st, len(st.In)-1)
		case key.NameTab:
			out := st.After
			if e.Modifiers.Contain(key.ModShift) {
				out = st.Before
			}
			if out != nil {
				th.l.tabTo = out
				gtx.Execute(key.FocusCmd{Tag: out})
				gtx.Execute(op.InvalidateCmd{})
			}
		}
	}
}
