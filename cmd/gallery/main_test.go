package main

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func (g *gallery) frame(ops *op.Ops, h int) {
	ops.Reset()
	g.layout(layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(980, h))})
}

// Dark draws the whole page in the dark theme.
func TestDark(t *testing.T) {
	g, ops := newGallery(), new(op.Ops)
	g.frame(ops, 4000)
	if g.th.Dark {
		t.Fatal("starts dark")
	}
	g.btn("themeDark").Click()
	g.frame(ops, 4000)
	if !g.th.Dark {
		t.Fatal("still light")
	}
}
