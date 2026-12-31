//go:build !js

package main

import (
	"gioui.org/text"

	"github.com/vuon9/rime"
)

// header is the room for the web page's own header (page_js.go).
const header = 0

const title = "rime gallery"

func newShaper() *text.Shaper { return rime.NewShaper() }
