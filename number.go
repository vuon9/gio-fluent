package rime

import (
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// NumberField is a Field for a number, to type or to step with the arrows at
// its end, which go on while they are held. Up and Down step it too, by Big
// with Shift and by Fine with Alt, and Home and End go to its limits. A drag of
// its Label, to the left or right, does the same as the keys.
//
// Value is always a number it may have. One that is typed is brought within the
// limits when the person leaves the field. Before and Note are for units, such
// as "$" and "kg".
type NumberField struct {
	Field
	Value    float64
	Empty    bool    // there is no number: the Hint is shown
	Min, Max float64 // no limits when both are 0. For one only, the other is math.Inf
	Step     float64 // 1 when 0
	Big      float64 // 10 steps when 0
	Fine     float64 // a tenth of a step when 0
	Digits   int     // after the point: 0 for as many as there are, -1 for whole numbers

	arrows  [2]gesture.Click // up and down
	next    time.Time        // when an arrow that is held steps again
	label   gesture.Drag
	from    float32 // where the drag last stepped
	focused bool
	said    string // what the editor says of the two below
	was     float64
	none    bool
	drawn   bool
}

const (
	holdWait  = 400 * time.Millisecond // before a held arrow steps again
	holdEach  = 60 * time.Millisecond  // and then this often
	numberSet = "0123456789.,"
)

// NumberField lays out n as wide as it can be, and says whether a person changed
// its Value or Empty now.
func (th *Theme) NumberField(gtx layout.Context, n *NumberField) (layout.Dimensions, bool) {
	if th.l.fixed {
		n.sync()
		n.end, n.drag = nil, nil
		return th.Field(gtx, &n.Field), false
	}
	changed := n.update(gtx)
	lo, hi := n.limits()
	n.drag = &n.label
	n.end = func(gtx layout.Context, box image.Point, r unit.Dp) {
		th.stepArrows(gtx, box, r, &n.arrows, [2]string{strings.TrimSpace("More " + n.Label), strings.TrimSpace("Less " + n.Label)},
			[2]bool{n.Empty || n.Value < hi, n.Empty || n.Value > lo})
	}
	return th.Field(gtx, &n.Field), changed
}

// sync writes a number that the app set.
func (n *NumberField) sync() {
	if !n.drawn || n.Value != n.was || n.Empty != n.none {
		n.write()
	}
	n.drawn = true
}

func (n *NumberField) limits() (lo, hi float64) {
	if n.Min == 0 && n.Max == 0 {
		return math.Inf(-1), math.Inf(1)
	}
	return n.Min, n.Max
}

// update takes what was typed, pressed and dragged, and says whether that
// changed the number.
func (n *NumberField) update(gtx layout.Context) bool {
	lo, hi := n.limits()
	n.Editor.Filter, n.Editor.InputHint = numberSet, key.HintNumeric
	if n.Digits < 0 {
		n.Editor.Filter = "0123456789"
	}
	if lo < 0 {
		n.Editor.Filter += "-"
	}
	n.sync()
	value, empty := n.Value, n.Empty

	n.keys(gtx, lo, hi)
	for {
		if _, ok := n.Editor.Update(gtx); !ok {
			break
		}
	}
	n.read(lo, hi)
	if focused := gtx.Focused(&n.Editor); focused != n.focused {
		n.focused = focused
		n.write()
	}
	n.press(gtx, lo, hi)
	n.pull(gtx, lo, hi)
	return n.Value != value || n.Empty != empty
}

func (n *NumberField) keys(gtx layout.Context, lo, hi float64) {
	named := func(k key.Name, m key.Modifiers) event.Filter {
		return key.Filter{Focus: &n.Editor, Name: k, Optional: m}
	}
	fs := []event.Filter{named(key.NameUpArrow, key.ModShift|key.ModAlt), named(key.NameDownArrow, key.ModShift|key.ModAlt)}
	if !math.IsInf(lo, 0) {
		fs = append(fs, named(key.NameHome, 0))
	}
	if !math.IsInf(hi, 0) {
		fs = append(fs, named(key.NameEnd, 0))
	}
	if !n.Submit {
		fs = append(fs, named(key.NameReturn, 0))
	}
	for {
		ev, ok := gtx.Event(fs...)
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		switch e.Name {
		case key.NameUpArrow:
			n.step(n.by(e.Modifiers), lo, hi)
		case key.NameDownArrow:
			n.step(-n.by(e.Modifiers), lo, hi)
		case key.NameHome:
			n.set(lo, lo, hi)
		case key.NameEnd:
			n.set(hi, lo, hi)
		case key.NameReturn:
			n.write()
		}
	}
}

// press takes the presses of the two arrows.
func (n *NumberField) press(gtx layout.Context, lo, hi float64) {
	for i, way := range []float64{1, -1} {
		c := &n.arrows[i]
		for {
			e, ok := c.Update(gtx.Source)
			if !ok {
				break
			}
			if e.Kind == gesture.KindPress {
				gtx.Execute(key.FocusCmd{Tag: &n.Editor})
				n.step(way*n.by(e.Modifiers), lo, hi)
				n.next = gtx.Now.Add(holdWait)
			}
		}
		if !c.Pressed() {
			continue
		}
		if !gtx.Now.Before(n.next) {
			n.step(way*n.by(0), lo, hi)
			n.next = gtx.Now.Add(holdEach)
		}
		gtx.Execute(op.InvalidateCmd{At: n.next})
	}
}

// pull takes a drag of the label.
func (n *NumberField) pull(gtx layout.Context, lo, hi float64) {
	each := float32(gtx.Dp(dragEach))
	for {
		e, ok := n.label.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			return
		}
		switch e.Kind {
		case pointer.Press:
			n.from = e.Position.X
		case pointer.Drag:
			if steps := float32(int((e.Position.X - n.from) / each)); steps != 0 {
				n.from += steps * each
				n.step(float64(steps)*n.by(e.Modifiers), lo, hi)
			}
		}
	}
}

// by is how far one step goes with m held.
func (n *NumberField) by(m key.Modifiers) float64 {
	step, big, fine := n.Step, n.Big, n.Fine
	if step == 0 {
		step = 1
	}
	if big == 0 {
		big = 10 * step
	}
	if fine == 0 {
		fine = step / 10
	}
	switch {
	case m.Contain(key.ModShift):
		return big
	case m.Contain(key.ModAlt):
		return fine
	}
	return step
}

func (n *NumberField) step(by, lo, hi float64) {
	from := n.Value
	if n.Empty {
		from = 0
	}
	n.set(from+by, lo, hi)
}

// set makes v the number, and what is written.
func (n *NumberField) set(v, lo, hi float64) {
	n.Value, n.Empty = n.fit(v, lo, hi), false
	n.write()
}

// fit is v with no more digits than it may have, within the limits.
func (n *NumberField) fit(v, lo, hi float64) float64 {
	v, _ = strconv.ParseFloat(n.format(v), 64)
	return min(max(v, lo), hi)
}

func (n *NumberField) format(v float64) string {
	if n.Digits != 0 {
		return strconv.FormatFloat(v, 'f', max(n.Digits, 0), 64)
	}
	v, _ = strconv.ParseFloat(strconv.FormatFloat(v, 'g', 15, 64), 64) // 3 steps of 0.1 are 0.30000000000000004
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// write makes the editor say what the number is.
func (n *NumberField) write() {
	s := ""
	if !n.Empty {
		s = n.format(n.Value)
	}
	if n.Editor.Text() != s {
		n.Editor.SetText(s)
		n.Editor.SetCaret(len(s), len(s))
	}
	n.said, n.was, n.none = s, n.Value, n.Empty
}

// read makes the number what was typed, if that is one.
func (n *NumberField) read(lo, hi float64) {
	s := n.Editor.Text()
	if s == n.said {
		return
	}
	n.said = s
	if s == "" {
		n.Empty = true
	} else if v, ok := parseNumber(s); ok {
		n.Value, n.Empty = n.fit(v, lo, hi), false
	}
	n.was, n.none = n.Value, n.Empty
}

// parseNumber reads a number with a point or a comma before its fraction, and
// the other between thousands: 1,234.5 and 1.234,5 and 1234,5. A lone comma
// before three digits is between thousands, but not in 0,125.
func parseNumber(s string) (float64, bool) {
	i := strings.LastIndexAny(s, ".,")
	if i >= 0 {
		mark, whole, part := s[i:i+1], s[:i], s[i+1:]
		zero := strings.Trim(whole, "-0") == ""
		if strings.Contains(whole, mark) || mark == "," && len(part) == 3 && !zero && !strings.Contains(whole, ".") {
			whole, part = whole+part, ""
		}
		s = strings.NewReplacer(".", "", ",", "").Replace(whole) + "." + part
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}
