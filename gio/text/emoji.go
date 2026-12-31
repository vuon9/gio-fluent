// SPDX-License-Identifier: Unlicense OR MIT

package text

import (
	"encoding/binary"
	"io"
	"math"
	"os"

	"github.com/go-text/typesetting/font"
	gotextot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/fontscan"

	giofont "gioui.org/font"
)

const emojiFamily = "Apple Color Emoji"

// emojiSize is the size in pixels of the emoji that are loaded. The font has
// nine sizes of each, which take 190 MB of memory together. This one takes 20.
const emojiSize = 64

// emojiFace returns the emoji font of macOS if it has r, or nil. The font map
// does not find it: past the families asked for it looks for a font by script,
// and emoji are of none.
func (s *shaperImpl) emojiFace(r rune) *font.Face {
	if s.emojiAt.File == "" {
		return nil
	}
	if s.emoji == nil {
		face, err := loadEmoji(s.emojiAt)
		if err != nil {
			s.logger.Printf("failed loading emoji: %v", err)
			s.emojiAt = fontscan.Location{}
			return nil
		}
		s.emoji = face
		s.addFace(face, giofont.Font{Typeface: emojiFamily})
	}
	if _, ok := s.emoji.NominalGlyph(r); !ok {
		return nil
	}
	return s.emoji
}

func loadEmoji(at fontscan.Location) (*font.Face, error) {
	file, err := os.Open(at.File)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	one := oneSize{file, make(map[int64][]byte)}
	if err := one.pick(int64(at.Index), emojiSize); err != nil {
		return nil, err
	}
	loaders, err := gotextot.NewLoaders(io.NewSectionReader(one, 0, math.MaxInt64))
	if err != nil {
		return nil, err
	}
	f, err := font.NewFont(loaders[at.Index])
	if err != nil {
		return nil, err
	}
	return font.NewFace(f), nil
}

// oneSize reads a font collection as if a font in it had its bitmaps in one
// size only. The others are not read from the disk.
type oneSize struct {
	file  io.ReaderAt
	other map[int64][]byte // what it reads at a place in the file instead
}

func (o oneSize) ReadAt(p []byte, off int64) (int, error) {
	n, err := o.file.ReadAt(p, off)
	for at, b := range o.other {
		if from := at - off; from < int64(n) && from+int64(len(b)) > 0 {
			copy(p[max(from, 0):n], b[max(-from, 0):])
		}
	}
	return n, err
}

// pick finds the size in the sbix table of a font, and puts a header for it
// alone right before it, to which the list of tables then points.
func (o oneSize) pick(index int64, size uint16) error {
	var failed error
	read := func(at int64) uint32 {
		var b [4]byte
		if _, err := o.file.ReadAt(b[:], at); err != nil {
			failed = err
		}
		return binary.BigEndian.Uint32(b[:])
	}
	font := int64(read(12 + 4*index))
	tables := int64(read(font+4) >> 16)
	for entry := font + 12; entry < font+12+16*tables && failed == nil; entry += 16 {
		if gotextot.Tag(read(entry)) != gotextot.MustNewTag("sbix") {
			continue
		}
		table, end := read(entry+8), read(entry+12)
		for i := int64(read(int64(table)+4)) - 1; i >= 0 && failed == nil; i-- {
			from := read(int64(table) + 8 + 4*i)
			if uint16(read(int64(table+from))>>16) == size {
				const header = 12
				start := table + from - header
				o.other[entry+8] = binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, start), end-from+header)
				o.other[int64(start)] = []byte{0, 1, 0, 1, 0, 0, 0, 1, 0, 0, 0, header}
				break
			}
			end = from
		}
	}
	return failed
}
