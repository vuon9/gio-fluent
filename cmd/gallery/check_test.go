package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/vuon9/rime"
)

// TestRandomUse presses, drags, types, scrolls and resizes at random on every
// page, in every size, and fails when something crashes. check.sh runs it. Each
// run does something else: SEED=<the number it printed> does the same again.
func TestRandomUse(t *testing.T) {
	if os.Getenv("CHECK") == "" {
		t.Skip("check.sh runs it")
	}
	seed, err := strconv.ParseUint(cmp.Or(os.Getenv("SEED"), fmt.Sprint(rand.Uint32())), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("SEED=%d", seed)
	for i, p := range newGallery().pages() {
		for size := range rime.AllSizes {
			t.Run(p.name+" "+rime.SizeNames[size], func(t *testing.T) {
				useAtRandom(t, p.name, size, rand.New(rand.NewPCG(seed, uint64(i*len(rime.AllSizes)+size))))
			})
		}
	}
}

func useAtRandom(t *testing.T, page string, size int, rnd *rand.Rand) {
	keys := []key.Name{key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow, key.NameHome, key.NameEnd, key.NamePageUp, key.NamePageDown,
		key.NameReturn, key.NameSpace, key.NameEscape, key.NameTab, key.NameDeleteBackward, key.NameF6, key.NameF10, "A", "F", "K"}
	texts := []string{"a", "12", "-", ".", "é", "日本", "👍🏽", " ", "\n", "9999999999999"}
	s := newScreen(page)
	s.high = 800
	s.g.look.size = size
	s.g.retheme()
	s.frame()
	var did []string
	defer func() {
		if e := recover(); e != nil {
			t.Errorf("%v, after: %s\n%s", e, strings.Join(did[max(0, len(did)-8):], ", "), debug.Stack())
		}
	}()
	at, held := f32.Point{}, false
	pointed := func(k pointer.Kind, b pointer.Buttons, scroll f32.Point) {
		s.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: b, Position: at, Scroll: scroll})
	}
	for range 400 {
		at = f32.Pt(rnd.Float32()*float32(s.wide), rnd.Float32()*float32(s.high))
		label := ""
		if on := s.controls(); len(on) > 0 && rnd.IntN(3) > 0 {
			c := on[rnd.IntN(len(on))]
			mid := c.Bounds.Min.Add(c.Bounds.Max).Div(2)
			at, label = f32.Pt(float32(mid.X), float32(mid.Y)), " "+c.Label
		}
		what := ""
		switch n := rnd.IntN(20); {
		case n < 10:
			what = "click" + label
			pointed(pointer.Move, 0, f32.Point{})
			pointed(pointer.Press, pointer.ButtonPrimary, f32.Point{})
			pointed(pointer.Release, 0, f32.Point{})
			held = false
		case n < 11:
			what = "right click" + label
			pointed(pointer.Press, pointer.ButtonSecondary, f32.Point{})
			pointed(pointer.Release, 0, f32.Point{})
		case n < 13:
			what, held = "press or let go"+label, !held
			if held {
				pointed(pointer.Press, pointer.ButtonPrimary, f32.Point{})
			} else {
				pointed(pointer.Release, 0, f32.Point{})
			}
		case n < 14:
			what = "move"
			pointed(pointer.Move, map[bool]pointer.Buttons{true: pointer.ButtonPrimary}[held], f32.Point{})
		case n < 15:
			what = "scroll"
			pointed(pointer.Scroll, 0, f32.Pt(0, rnd.Float32()*2000-1000))
		case n < 17:
			k := key.Event{Name: keys[rnd.IntN(len(keys))], State: key.Press}
			if rnd.IntN(4) == 0 {
				k.Modifiers = []key.Modifiers{key.ModShift, key.ModShortcut}[rnd.IntN(2)]
			}
			what = fmt.Sprint("key ", k.Modifiers, k.Name)
			s.r.Queue(k)
		case n < 19:
			x := texts[rnd.IntN(len(texts))]
			what = fmt.Sprintf("type %q", x)
			s.r.Queue(key.EditEvent{Range: s.r.EditorState().Selection.Range, Text: x})
		default:
			s.wide, s.high = 420+rnd.IntN(1200), 400+rnd.IntN(800)
			what = fmt.Sprintf("resize to %d x %d", s.wide, s.high)
		}
		did = append(did, what)
		s.now = s.now.Add(time.Duration(5+rnd.IntN(400))*time.Millisecond - time.Second) // frame adds a second
		s.frame()
	}
}

// controls are what can be pressed now.
func (s *screen) controls() (all []input.SemanticDesc) {
	var walk func(n input.SemanticNode)
	walk = func(n input.SemanticNode) {
		if n.Desc.Gestures&input.ClickGesture != 0 && !n.Desc.Bounds.Empty() {
			all = append(all, n.Desc)
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	walk(s.r.AppendSemantics(nil)[0])
	return all
}
