package rime

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget"
)

// tipTest is a window with a bar of three buttons that show only an icon, 40
// apart, and a menu after them. Its clock is the test's.
type tipTest struct {
	*window
	bs   [3]widget.Clickable
	menu Menu
}

func newTipTest() *tipTest {
	tt := &tipTest{menu: Menu{Title: "More"}}
	th := New(true, NewShaper(), Accent{})
	tt.window = &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions {
		var kids []layout.FlexChild
		for i, name := range []string{"Bold", "Italic", "Link"} {
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.IconButton(gtx, &tt.bs[i], Standard, "add", name, false)
			}), layout.Rigid(layout.Spacer{Width: 8}.Layout))
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, _ := th.IconMenu(gtx, &tt.menu, "add", false, []MenuItem{{Label: "One"}})
			return d
		}))
		return layout.Flex{}.Layout(gtx, kids...)
	}}
	tt.frame()
	return tt
}

// shows is the titles that are drawn as text, not only told to screen readers.
func (tt *tipTest) shows() string {
	var out []string
	for _, n := range tt.r.AppendSemantics(nil) {
		if n.Desc.Class == 0 && strings.Contains("Bold Italic Link More", n.Desc.Label) && n.Desc.Label != "" {
			out = append(out, n.Desc.Label)
		}
	}
	return strings.Join(out, " ")
}

func (tt *tipTest) to(at image.Point, wait time.Duration) {
	tt.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(at.X), float32(at.Y))})
	tt.wait(0)
	tt.wait(wait)
}

func (tt *tipTest) wait(d time.Duration) {
	tt.now = tt.now.Add(d)
	tt.frame()
	tt.frame()
}

func (tt *tipTest) is(t *testing.T, what, want string) {
	t.Helper()
	if got := tt.shows(); got != want {
		t.Errorf("%s: %q shows, want %q", what, got, want)
	}
}

const tipRest = tipDelay + time.Millisecond

// The first title waits for the pointer to rest, and the next ones do not.
func TestTipPointer(t *testing.T) {
	bold, italic, away := image.Pt(16, 16), image.Pt(56, 16), image.Pt(600, 400)
	tt := newTipTest()
	tt.to(bold, tipDelay/2)
	tt.is(t, "at first", "")
	tt.wait(tipRest / 2)
	tt.is(t, "after a rest", "Bold")
	tt.to(italic, 0)
	tt.is(t, "on the next", "Italic")
	tt.to(away, tipWarm/2)
	tt.is(t, "away", "")
	tt.to(bold, 0)
	tt.is(t, "soon back", "Bold")
	tt.to(away, 2*tipWarm)
	tt.to(bold, 0)
	tt.is(t, "later back", "")
	tt.wait(tipRest)
	tt.is(t, "and after a rest", "Bold")
	tt.press(f32.Pt(16, 16))
	tt.wait(tipRest)
	tt.is(t, "after a click", "")
	tt.to(away, 0)
	tt.to(bold, tipRest)
	tt.is(t, "back after the click", "Bold")
}

// Tab shows the title of each, at once.
func TestTipKeys(t *testing.T) {
	tt := newTipTest()
	tt.is(t, "at first", "")
	for _, want := range []string{"Bold", "Italic", "Link", "More"} {
		tt.keys(key.NameTab)
		tt.is(t, "Tab", want)
	}
	tt.pressed(key.NameReturn)
	if !tt.menu.Open {
		t.Fatal("the menu did not open")
	}
	tt.is(t, "with its menu open", "")
	tt.keys(key.NameEscape)
	if !tt.r.Source().Focused(&tt.menu.button) {
		t.Fatal("the keys are not back at the menu's button")
	}
	tt.is(t, "after its menu closed", "")
	tt.r.MoveFocus(key.FocusBackward)
	tt.wait(0)
	tt.is(t, "back to the one before", "Link")
	tt.to(image.Pt(16, 16), tipRest)
	tt.is(t, "with the pointer on another", "Bold")
	tt.to(image.Pt(600, 400), 0)
	tt.is(t, "and gone again", "Link")
}
