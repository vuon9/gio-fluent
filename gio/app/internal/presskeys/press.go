// SPDX-License-Identifier: Unlicense OR MIT

//go:build darwin && !ios

// Package presskeys presses keys in a window as AppKit does, for tests.
package presskeys

/*
#cgo CFLAGS: -Werror -fobjc-arc -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <AppKit/AppKit.h>

static void press(NSView *view, unichar c, unsigned short code, NSUInteger mods) {
	NSString *s = [NSString stringWithCharacters:&c length:1];
	for (int up = 0; up < 2; up++) {
		NSEvent *e = [NSEvent keyEventWithType:up ? NSEventTypeKeyUp : NSEventTypeKeyDown location:NSZeroPoint modifierFlags:mods timestamp:NSProcessInfo.processInfo.systemUptime windowNumber:view.window.windowNumber context:nil characters:s charactersIgnoringModifiers:s isARepeat:NO keyCode:code];
		if (up) {
			[view keyUp:e];
		} else {
			[view keyDown:e];
		}
	}
}

static void draw(NSView *view) {
	view.needsDisplay = YES;
	[view displayIfNeeded];
}

static void pressAll(uintptr_t ref, unichar *chars, unsigned short *codes, NSUInteger *mods, int n, int frames) {
	NSView *view = (__bridge NSView *)(void *)ref;
	dispatch_sync(dispatch_get_main_queue(), ^{
		for (int i = 0; i < n; i++) {
			press(view, chars[i], codes[i], mods[i]);
			if (frames) {
				draw(view);
			}
		}
		draw(view);
	});
}
*/
import "C"

// Key is a key of a US keyboard.
type Key struct {
	Char rune // as in NSEvent.characters
	Code uint16
	Cmd  bool
}

// Press presses keys in an NSView, with a frame after each or only after the
// last. It is not for the goroutine that lays out the window.
func Press(view uintptr, keys []Key, frames bool) {
	chars, codes, mods := make([]C.unichar, len(keys)), make([]C.ushort, len(keys)), make([]C.NSUInteger, len(keys))
	for i, k := range keys {
		chars[i], codes[i] = C.unichar(k.Char), C.ushort(k.Code)
		if k.Cmd {
			mods[i] = C.NSEventModifierFlagCommand
		}
	}
	each := C.int(0)
	if frames {
		each = 1
	}
	C.pressAll(C.uintptr_t(view), &chars[0], &codes[0], &mods[0], C.int(len(keys)), each)
}
