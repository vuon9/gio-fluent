// SPDX-License-Identifier: Unlicense OR MIT

//go:build darwin && !ios

package app

import (
	"os"
	"testing"
	"time"

	"gioui.org/app/internal/presskeys"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/io/key"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
)

// TestMain leaves the main thread to AppKit when a test opens a window.
func TestMain(m *testing.M) {
	if os.Getenv("WINDOW") == "" {
		os.Exit(m.Run())
	}
	go func() { os.Exit(m.Run()) }()
	Main()
}

// Keys that come faster than frames do the same as slow ones. It opens a window,
// so it runs only with WINDOW set.
func TestFastKeys(t *testing.T) {
	if os.Getenv("WINDOW") == "" {
		t.Skip("WINDOW is not set")
	}
	var (
		e     widget.Editor
		w     Window
		views = make(chan uintptr, 1)
		ready = make(chan bool, 1)
	)
	go func() {
		w.Option(Size(300, 200), Title("TestFastKeys"))
		sh := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
		var ops op.Ops
		for n := 0; ; {
			switch ev := w.Event().(type) {
			case AppKitViewEvent:
				if ev.Valid() {
					views <- ev.View
				}
			case FrameEvent:
				gtx := NewContext(&ops, ev)
				gtx.Execute(key.FocusCmd{Tag: &e})
				e.Layout(gtx, sh, font.Font{}, unit.Sp(16), op.CallOp{}, op.CallOp{})
				ev.Frame(&ops)
				if n++; n == 1 {
					ready <- true
				}
			}
		}
	}()
	var view uintptr
	select {
	case view = <-views:
	case <-time.After(10 * time.Second):
		t.Fatal("no window")
	}
	<-ready

	keys := map[rune]presskeys.Key{
		'a': {Char: 'a', Code: 0}, 'b': {Char: 'b', Code: 11}, 'c': {Char: 'c', Code: 8}, 'x': {Char: 'x', Code: 7},
		'⏎': {Char: '\r', Code: 36}, '⌫': {Char: 0x7f, Code: 51}, '←': {Char: 0xf702, Code: 123}, '→': {Char: 0xf703, Code: 124},
		'∀': {Char: 'a', Code: 0, Cmd: true},
	}
	typed := func(s string, frames bool) string {
		var ks []presskeys.Key
		for _, r := range "∀⌫" + s { // it starts empty
			ks = append(ks, keys[r])
		}
		presskeys.Press(view, ks[:2], true)
		presskeys.Press(view, ks[2:], frames)
		var got string
		w.Run(func() { got = e.Text() })
		return got
	}
	for _, tc := range []struct{ keys, want string }{
		{"abc⏎x", "abc\nx"},
		{"a⏎b⏎c", "a\nb\nc"},
		{"ab←x", "axb"},
		{"abc←←x→x", "axbxc"},
		{"abc⌫x", "abx"},
		{"abc∀x", "x"},
		{"abcx", "abcx"},
	} {
		for _, frames := range []bool{true, false} {
			if got := typed(tc.keys, frames); got != tc.want {
				t.Errorf("%s, with a frame after each key %v: %q, want %q", tc.keys, frames, got, tc.want)
			}
		}
	}
}

// An app can put the view inside one of its own: the window still says when it
// gets the keys, and it still asks before it closes. It opens a window, so it runs
// only with WINDOW set.
func TestViewInAnother(t *testing.T) {
	if os.Getenv("WINDOW") == "" {
		t.Skip("WINDOW is not set")
	}
	var (
		w       Window
		views   = make(chan uintptr, 8)
		focus   = make(chan bool, 8)
		closing = make(chan bool, 8)
	)
	go func() {
		w.Option(Size(300, 200), Title("TestViewInAnother"))
		var ops op.Ops
		focused := false
		for {
			switch ev := w.Event().(type) {
			case AppKitViewEvent:
				if ev.Valid() {
					views <- ev.View
				}
			case ConfigEvent:
				if ev.Config.Focused != focused {
					focused = ev.Config.Focused
					focus <- focused
				}
			case *ClosingEvent:
				closing <- true
			case DestroyEvent:
				return
			case FrameEvent:
				ops.Reset()
				ev.Frame(&ops)
			}
		}
	}()
	next := func(c chan bool, what string) bool {
		select {
		case v := <-c:
			return v
		case <-time.After(5 * time.Second):
			t.Fatalf("%s did not come", what)
		}
		return false
	}
	var view uintptr
	select {
	case view = <-views:
	case <-time.After(10 * time.Second):
		t.Fatal("no window")
	}
	presskeys.Wrap(view)
	time.Sleep(300 * time.Millisecond) // what moving the view tells is over
	presskeys.Focus(view, false)
	for len(focus) > 0 {
		<-focus
	}
	for _, on := range []bool{true, false} {
		presskeys.Focus(view, on)
		if got := next(focus, "the focus"); got != on {
			t.Errorf("the focus is %v, want %v", got, on)
		}
	}
	presskeys.Close(view)
	next(closing, "the closing")
}
