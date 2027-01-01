//go:build !darwin || ios

package spotlight

import "gioui.org/layout"

// Run makes the window, which stays hidden until Show, and draws it. It does not
// return on macOS, and it returns at once elsewhere.
func (w *Window) Run(draw layout.Widget) {}

// Show opens it on the screen with the pointer.
func (w *Window) Show() {}

// Hide closes it.
func (w *Window) Hide() {}

// Toggle opens it, or closes it when it is open.
func (w *Window) Toggle() {}
