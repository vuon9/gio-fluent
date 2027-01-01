// SPDX-License-Identifier: Unlicense OR MIT

//go:build darwin && !ios

// Package glasswindow makes a window see-through and takes its picture, for tests.
package glasswindow

/*
#cgo CFLAGS: -Werror -fobjc-arc -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <AppKit/AppKit.h>
#include <dlfcn.h>

static void set(uintptr_t ref, double r, double g, double b) {
	NSView *view = (__bridge NSView *)(void *)ref;
	dispatch_sync(dispatch_get_main_queue(), ^{
		view.window.backgroundColor = [NSColor colorWithSRGBRed:r green:g blue:b alpha:1];
		view.layer.opaque = NO;
		view.needsDisplay = YES;
	});
}

// The SDK no longer has CGWindowListCreateImage, but macOS does, and an app may
// take its own windows with it without asking.
static CFTypeRef shoot(uintptr_t ref) {
	NSView *view = (__bridge NSView *)(void *)ref;
	__block NSInteger number;
	dispatch_sync(dispatch_get_main_queue(), ^{ number = view.window.windowNumber; });
	CGImageRef (*take)(CGRect, uint32_t, uint32_t, uint32_t) = dlsym(RTLD_DEFAULT, "CGWindowListCreateImage");
	CGImageRef img = take(CGRectNull, kCGWindowListOptionIncludingWindow, (uint32_t)number, kCGWindowImageBoundsIgnoreFraming);
	if (img == NULL) {
		return NULL;
	}
	CFDataRef data = CGDataProviderCopyData(CGImageGetDataProvider(img));
	NSArray *all = @[(__bridge_transfer NSData *)data, @(CGImageGetWidth(img)), @(CGImageGetHeight(img)), @(CGImageGetBytesPerRow(img))];
	CGImageRelease(img);
	return CFBridgingRetain(all);
}

static long number(CFTypeRef all, int i) { return [((__bridge NSArray *)all)[i] longValue]; }
static const void *bytes(CFTypeRef all) { return [((__bridge NSArray *)all)[0] bytes]; }
*/
import "C"

import (
	"errors"
	"image"
	"image/color"
	"unsafe"
)

// Set makes the layer of an NSView see-through, with a color under it.
func Set(view uintptr, under color.NRGBA) {
	C.set(C.uintptr_t(view), C.double(under.R)/255, C.double(under.G)/255, C.double(under.B)/255)
}

// Shoot is the window of an NSView as macOS shows it, with the title bar.
func Shoot(view uintptr) (*image.RGBA, error) {
	all := C.shoot(C.uintptr_t(view))
	if all == 0 {
		return nil, errors.New("no picture of the window")
	}
	defer C.CFRelease(all)
	w, h, stride := int(C.number(all, 1)), int(C.number(all, 2)), int(C.number(all, 3))
	bgra := unsafe.Slice((*byte)(C.bytes(all)), h*stride)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			p := bgra[y*stride+x*4:]
			img.SetRGBA(x, y, color.RGBA{R: p[2], G: p[1], B: p[0], A: p[3]})
		}
	}
	return img, nil
}
