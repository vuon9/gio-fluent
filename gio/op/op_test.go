// SPDX-License-Identifier: Unlicense OR MIT

package op

import (
	"image"
	"testing"

	"gioui.org/internal/ops"
)

func TestTransformChecks(t *testing.T) {
	var ops Ops
	trans := Offset(image.Point{}).Push(&ops)
	Record(&ops)
	trans.Pop()
	if ops.Internal.Unpaired == "" { // piko: not a panic, which would hide the first one
		t.Error("cross-macro Pop went unnoticed")
	}
}

func TestIncompleteMacroReader(t *testing.T) {
	var o Ops
	// Record, but don't Stop it.
	Record(&o)
	Offset(image.Point{}).Push(&o)

	var r ops.Reader

	r.Reset(&o.Internal)
	if _, more := r.Decode(); more {
		t.Error("decoded an operation from a semantically empty Ops")
	}
}
