module github.com/vuon9/gio-fluent

go 1.26.0

require gioui.org v0.10.3

require (
	gioui.org/shader v1.0.9 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	golang.org/x/exp/shiny v0.0.0-20250408133849-7e4ce0ab07d0 // indirect
	golang.org/x/image v0.26.0 // indirect
	golang.org/x/net v0.55.0 // indirect
	golang.org/x/sys v0.45.0 // indirect
	golang.org/x/text v0.37.0 // indirect
)

// Gio with changes: each frame clears to transparent, not white, so a window
// can be see-through, see gio/app/window.go, and paint.BackdropOp blurs what
// is drawn under it. An app that uses this module needs the same replace.
replace gioui.org => ./gio
