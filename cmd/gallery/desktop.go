//go:build !js

package main

import (
	"gioui.org/text"

	"github.com/vuon9/rime"
)

const title = "rime gallery"

func newShaper() *text.Shaper { return rime.NewShaper() }
