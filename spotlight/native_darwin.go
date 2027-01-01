//go:build darwin && !ios

package spotlight

/*
#cgo CFLAGS: -Werror -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework QuartzCore
#include <stdint.h>
#include "native_darwin.h"
*/
import "C"

import (
	"math"
	"runtime/cgo"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
)

// Run makes the window, which stays hidden until Show, and draws it. It does not
// return on macOS, and it returns at once elsewhere.
func (w *Window) Run(draw layout.Widget) {
	w.w.Option(app.Title(w.Title), app.Size(w.wide(), w.High), app.Decorated(false))
	var ops op.Ops
	made := false
	for {
		switch e := w.w.Event().(type) {
		case app.DestroyEvent:
			return
		case app.AppKitViewEvent:
			if e.Valid() && !made {
				made = true
				glass := C.int(0)
				if w.Glass {
					glass = 1
				}
				C.rimeSpotlightMake(C.uintptr_t(e.View), C.double(w.round()), glass, C.uintptr_t(cgo.NewHandle(w)))
			}
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if w.panel.Load() == 0 { // the first drawing takes long, and the window of Gio is seen until the panel is there
				e.Frame(&ops)
				continue
			}
			opened := w.opened.Swap(false)
			if opened && w.Opened != nil {
				w.Opened()
			}
			high := math.Float32bits(float32(gtx.Metric.PxToDp(draw(gtx).Size.Y)))
			was := w.high.Swap(high)
			e.Frame(&ops)
			switch panel := C.uintptr_t(w.panel.Load()); {
			case opened:
				C.rimeSpotlightSeen(panel)
			case was != high:
				C.rimeSpotlightFit(panel)
			}
		}
	}
}

// Show opens it on the screen with the pointer.
func (w *Window) Show() {
	w.early.Store(true)
	C.rimeSpotlightShow(C.uintptr_t(w.panel.Load()), 0)
}

// Hide closes it.
func (w *Window) Hide() { C.rimeSpotlightHide(C.uintptr_t(w.panel.Load()), C.int(w.times.Load())) }

// Toggle opens it, or closes it when it is open.
func (w *Window) Toggle() { C.rimeSpotlightShow(C.uintptr_t(w.panel.Load()), 1) }

//export rimeSpotlightMade
func rimeSpotlightMade(h, panel C.uintptr_t) {
	w := cgo.Handle(h).Value().(*Window)
	w.panel.Store(uintptr(panel))
	if w.early.Load() {
		w.Show()
	}
}

//export rimeSpotlightHigh
func rimeSpotlightHigh(h C.uintptr_t) C.double {
	return C.double(math.Float32frombits(cgo.Handle(h).Value().(*Window).high.Load()))
}

//export rimeSpotlightOpens
func rimeSpotlightOpens(h C.uintptr_t) {
	w := cgo.Handle(h).Value().(*Window)
	w.times.Add(1)
	w.opened.Store(true)
	go w.Invalidate() // it waits for the thread that this is called on
}

//export rimeSpotlightTimes
func rimeSpotlightTimes(h C.uintptr_t) C.int {
	return C.int(cgo.Handle(h).Value().(*Window).times.Load())
}
