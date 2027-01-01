//go:build darwin && !ios

#import <AppKit/AppKit.h>
#import <QuartzCore/QuartzCore.h>
#include "native_darwin.h"
#include "_cgo_export.h"

// RimeTop has its parts at the upper edge, and not at the lower one.
@interface RimeTop : NSView
@end

@implementation RimeTop
- (BOOL)isFlipped {
	return YES;
}
@end

// RimeSpotlight never moves and never changes its size: macOS does not change the
// place of a window and what is in it at the same moment, so what it shows would
// jump. It is as high as it gets, and clear under the part that is shown.
@interface RimeSpotlight : NSPanel
@property NSView *view; // of Gio
@property NSView *blur; // behind the drawing, or nil
@property CALayer *shown; // the mask of what is drawn
@property uintptr_t window;
@property NSTimer *grows;
@end

@implementation RimeSpotlight
// A panel with no title does not take the keys by itself.
- (BOOL)canBecomeKeyWindow {
	return YES;
}
- (void)resignKeyWindow {
	[super resignKeyWindow];
	[self orderOut:nil];
}
- (void)setHigh:(CGFloat)high {
	NSRect all = self.view.bounds;
	all.size.height = high;
	[CATransaction begin];
	CATransaction.disableActions = YES;
	self.shown.frame = all;
	self.blur.frame = all;
	[CATransaction commit];
	[self invalidateShadow];
}
// fit makes the shown part as high as what is drawn, in secs seconds.
- (void)fit:(NSTimeInterval)secs {
	[self.grows invalidate];
	CGFloat from = CGRectGetHeight(self.shown.frame), to = rimeSpotlightHigh(self.window);
	if (secs == 0 || from == to) {
		[self setHigh:to];
		return;
	}
	CFTimeInterval start = CACurrentMediaTime();
	self.grows = [NSTimer timerWithTimeInterval:1.0 / 120 repeats:YES block:^(NSTimer *timer) {
		double left = 1 - MIN((CACurrentMediaTime() - start) / secs, 1);
		[self setHigh:round(to + (from - to) * left * left * left)];
		if (left == 0) [timer invalidate];
	}];
	[NSRunLoop.mainRunLoop addTimer:self.grows forMode:NSRunLoopCommonModes];
}
@end

// blurred shows what is behind its window, with round corners.
static NSView *blurred(NSRect frame, CGFloat round) {
	NSVisualEffectView *blur = [[NSVisualEffectView alloc] initWithFrame:frame];
	blur.blendingMode = NSVisualEffectBlendingModeBehindWindow;
	blur.material = NSVisualEffectMaterialSidebar;
	blur.state = NSVisualEffectStateActive;
	CGFloat side = 2 * round + 1;
	blur.maskImage = [NSImage imageWithSize:NSMakeSize(side, side) flipped:NO drawingHandler:^BOOL(NSRect r) {
		[[NSBezierPath bezierPathWithRoundedRect:r xRadius:round yRadius:round] fill];
		return YES;
	}];
	blur.maskImage.capInsets = NSEdgeInsetsMake(round, round, round, round);
	blur.maskImage.resizingMode = NSImageResizingModeStretch;
	return blur;
}

void rimeSpotlightMake(uintptr_t ref, double round, int glass, uintptr_t window) {
	NSView *view = (__bridge NSView *)(void *)ref;
	dispatch_async(dispatch_get_main_queue(), ^{
		NSWindow *first = view.window;
		// Only a panel can take the keys while another app stays active, and Gio
		// makes plain windows. It finds its window through the view, so the view
		// can move.
		RimeSpotlight *panel = [[RimeSpotlight alloc] initWithContentRect:first.frame styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel backing:NSBackingStoreBuffered defer:NO];
		panel.releasedWhenClosed = NO;
		panel.title = first.title;
		panel.view = view;
		panel.window = window;
		panel.opaque = NO;
		panel.backgroundColor = NSColor.clearColor;
		panel.level = NSStatusWindowLevel;
		panel.hidesOnDeactivate = NO;
		panel.acceptsMouseMovedEvents = YES;
		panel.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
		panel.delegate = first.delegate;
		first.delegate = nil;

		// The view of Gio stays as it is too, and a mask shows the upper part of it. So
		// no frame of Gio has to keep up with the height.
		NSRect all = view.bounds;
		NSView *top = [[RimeTop alloc] initWithFrame:all], *clip = [[RimeTop alloc] initWithFrame:all];
		if (glass) {
			panel.blur = blurred(all, round);
			[top addSubview:panel.blur];
		}
		panel.shown = [CALayer layer];
		panel.shown.backgroundColor = NSColor.blackColor.CGColor;
		panel.shown.cornerRadius = round;
		panel.shown.frame = all;
		clip.wantsLayer = YES;
		clip.layer.mask = panel.shown;
		[clip addSubview:view];
		[top addSubview:clip];
		view.frame = all;
		panel.contentView = top;
		view.layer.opaque = NO;
		[panel makeFirstResponder:view];
		[first orderOut:nil];
		rimeSpotlightMade(window, (uintptr_t)CFBridgingRetain(panel));
	});
}

void rimeSpotlightFit(uintptr_t ref) {
	RimeSpotlight *panel = (__bridge RimeSpotlight *)(void *)ref;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (panel.visible) [panel fit:NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion ? 0 : 0.14];
	});
}

void rimeSpotlightShow(uintptr_t ref, int toggle) {
	RimeSpotlight *panel = (__bridge RimeSpotlight *)(void *)ref;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (panel == nil || panel.visible) {
			if (toggle) [panel orderOut:nil];
			return;
		}
		NSScreen *screen = NSScreen.mainScreen;
		for (NSScreen *s in NSScreen.screens) {
			if (NSMouseInRect(NSEvent.mouseLocation, s.frame, NO)) screen = s;
		}
		// It stands where it would be a bit over the middle at its highest.
		NSRect room = screen.visibleFrame;
		NSSize size = panel.frame.size;
		[panel setFrameOrigin:NSMakePoint(round(NSMidX(room) - size.width / 2), round(NSMinY(room) + (NSHeight(room) - size.height) * 0.65))];
		panel.alphaValue = 0; // until its first frame, as it still has what it showed when it closed
		rimeSpotlightOpens(panel.window);
		[panel makeKeyAndOrderFront:nil];
	});
}

// rimeSpotlightSeen says that its first frame is drawn.
void rimeSpotlightSeen(uintptr_t ref) {
	RimeSpotlight *panel = (__bridge RimeSpotlight *)(void *)ref;
	dispatch_async(dispatch_get_main_queue(), ^{
		[panel fit:0];
		panel.alphaValue = 1;
	});
}

// rimeSpotlightHide closes it, unless it opened since: a frame from before that,
// when it was still closed, asks for it too.
void rimeSpotlightHide(uintptr_t ref, int times) {
	RimeSpotlight *panel = (__bridge RimeSpotlight *)(void *)ref;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (panel != nil && times == rimeSpotlightTimes(panel.window)) [panel orderOut:nil];
	});
}
