package font

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// gvarTable has two axes, and the variation (0, 1) that the glyphs share.
func gvarTable(glyphs ...[]byte) []byte {
	const headerSize, tupleSize = 20, 4
	be := binary.BigEndian
	tuples := uint32(headerSize + 4*(len(glyphs)+1))
	out := be.AppendUint32(nil, 1<<16) // version
	out = be.AppendUint16(out, 2)      // axes
	out = be.AppendUint16(out, 1)      // shared tuples
	out = be.AppendUint32(out, tuples)
	out = be.AppendUint16(out, uint16(len(glyphs)))
	out = be.AppendUint16(out, 1) // long offsets
	out = be.AppendUint32(out, tuples+tupleSize)
	var offset uint32
	for _, g := range glyphs {
		out = be.AppendUint32(out, offset)
		offset += uint32(len(g))
	}
	out = be.AppendUint32(out, offset)
	out = append(out, 0, 0, 0x40, 0)
	return append(out, bytes.Join(glyphs, nil)...)
}

func TestGvarGlyphs(t *testing.T) {
	moves := []byte{0, 1, 0, 8, 0, 9, 0, 0, 7, 1, 0, 0, 0, 0, 0, 0, 0} // its first point by 1 in X
	gv, err := newGvar(gvarTable(moves, nil, moves[:8]), 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	for glyph, tc := range []struct {
		name string
		x    float32
	}{{"moves", 0.5}, {"has no variations", 0}, {"is cut off", 0}} {
		for range 2 { // parsed, and then kept
			points := make([]contourPoint, phantomCount)
			gv.applyDeltasToPoints(gID(glyph), []VarCoord{0, 8192}, points) // half of the way
			if points[0].X != tc.x {
				t.Errorf("the glyph that %s is at %v, want %v", tc.name, points[0].X, tc.x)
			}
		}
	}
}

func TestGvarInvalid(t *testing.T) {
	good := gvarTable(nil, nil)
	backwards := bytes.Clone(good)
	backwards[20+3] = 1 // the first glyph starts after its end
	for _, tc := range []struct {
		name         string
		table        []byte
		glyphs, axes int
		ok           bool
	}{
		{"good", good, 2, 2, true},
		{"no table", nil, 2, 2, false},
		{"cut off", good[:len(good)-1], 2, 2, false},
		{"offsets go back", backwards, 2, 2, false},
		{"other number of glyphs", good, 3, 2, false},
		{"other number of axes", good, 2, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := newGvar(tc.table, tc.glyphs, tc.axes); (err == nil) != tc.ok {
				t.Errorf("the error is %v, want none: %v", err, tc.ok)
			}
		})
	}
}
