// Package spotlight makes a window like that of Spotlight on macOS. It opens over
// the app in use, full-screen ones too, and that app stays active. It takes the
// keys, is as high as what is drawn in it, and hides when it loses the keys.
//
// It is for macOS only. Elsewhere Run returns at once, and the rest does nothing.
//
// rime.Spotlight draws the search that goes in it:
//
//	find := rime.Spotlight{Hint: "Find a note"}
//	w := spotlight.Window{High: find.High(), Opened: find.Show}
//	go w.Run(func(gtx layout.Context) layout.Dimensions {
//		th.Begin(gtx)
//		defer th.End(gtx)
//		th.Backdrop(gtx, true)
//		d, at := th.Spotlight(gtx, &find, notes)
//		if at >= 0 {
//			open(notes[at])
//		}
//		if !find.Open {
//			w.Hide()
//		}
//		return d
//	})
//
// Call w.Toggle from the app's shortcut, or from its icon in the menu bar.
package spotlight

import (
	"cmp"
	"sync/atomic"

	"gioui.org/app"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

// Window is as high as what is drawn in it. Set its fields before Run.
type Window struct {
	Title  string  // for screen readers
	Wide   unit.Dp // or 0 for 640
	High   unit.Dp // the most it gets
	Round  unit.Dp // the radius of its corners, or 0 for rime.RadiusX
	Glass  bool    // what is behind it shows through, blurred, where the drawing is see-through
	Opened func()  // is called before the first frame each time it opens

	w      app.Window
	panel  atomic.Uintptr // what shows it, once it is there
	early  atomic.Bool    // Show came before that
	opened atomic.Bool
	times  atomic.Int32  // it opened
	high   atomic.Uint32 // of the last frame, as the bits of a float32
}

func (w *Window) wide() unit.Dp  { return cmp.Or(w.Wide, 640) }
func (w *Window) round() unit.Dp { return cmp.Or(w.Round, rime.RadiusX) }

// Invalidate draws it again, such as when what it finds has changed.
func (w *Window) Invalidate() { w.w.Invalidate() }
