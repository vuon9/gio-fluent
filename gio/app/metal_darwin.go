// SPDX-License-Identifier: Unlicense OR MIT

//go:build !nometal

package app

import (
	"errors"

	"gioui.org/gpu"
)

/*
#cgo CFLAGS: -Werror -xobjective-c -fobjc-arc
#cgo LDFLAGS: -framework QuartzCore -framework Metal

#import <Metal/Metal.h>
#import <QuartzCore/CAMetalLayer.h>

#include <CoreFoundation/CoreFoundation.h>

static CFTypeRef createMetalDevice(void) {
	@autoreleasepool {
		id<MTLDevice> dev = MTLCreateSystemDefaultDevice();
		return CFBridgingRetain(dev);
	}
}

static void setupLayer(CFTypeRef layerRef, CFTypeRef devRef) {
	@autoreleasepool {
		CAMetalLayer *layer = (__bridge CAMetalLayer *)layerRef;
		id<MTLDevice> dev = (__bridge id<MTLDevice>)devRef;
		layer.device = dev;
		// Package gpu assumes an sRGB-encoded framebuffer.
		layer.pixelFormat = MTLPixelFormatBGRA8Unorm_sRGB;
		if (@available(iOS 11.0, *)) {
			// Never let nextDrawable time out and return nil.
			layer.allowsNextDrawableTimeout = NO;
		}
	}
}

static CFTypeRef nextDrawable(CFTypeRef layerRef) {
	@autoreleasepool {
		CAMetalLayer *layer = (__bridge CAMetalLayer *)layerRef;
		return CFBridgingRetain([layer nextDrawable]);
	}
}

static CFTypeRef drawableTexture(CFTypeRef drawableRef) {
	@autoreleasepool {
		id<CAMetalDrawable> drawable = (__bridge id<CAMetalDrawable>)drawableRef;
		return CFBridgingRetain(drawable.texture);
	}
}

static int isOpaque(CFTypeRef layerRef) {
	return ((__bridge CALayer *)layerRef).opaque;
}

// rime: Gio mixes colors as light, and the system mixes a layer that is not opaque
// with what is behind it by the numbers of the colors. A pixel that is covered in
// part comes out too bright that way, such as the edge of a round shape. So such a
// layer gets the frame through glassFragment, which takes each color out of its
// alpha as light, and puts it back in as numbers.
static NSString *glassSource = @"#include <metal_stdlib>\n"
"using namespace metal;\n"
"vertex float4 glassVertex(uint i [[vertex_id]]) {\n"
"	return float4(i == 1 ? 3 : -1, i == 2 ? 3 : -1, 0, 1);\n" // covers all with one triangle
"}\n"
"static float3 numbers(float3 c) { return select(1.055*pow(c, 1/2.4) - .055, c*12.92, c <= .0031308); }\n"
"static float3 light(float3 c) { return select(pow((c + .055)/1.055, 2.4), c/12.92, c <= .04045); }\n"
"fragment float4 glassFragment(float4 at [[position]], texture2d<float> frame [[texture(0)]]) {\n"
"	float4 c = frame.read(uint2(at.xy));\n"
"	if (c.a == 0 || c.a == 1) return c;\n"
"	return float4(light(numbers(min(c.rgb/c.a, 1))*c.a), c.a);\n" // the texture turns light into numbers
"}\n";

static CFTypeRef newGlassPipeline(CFTypeRef devRef) {
	@autoreleasepool {
		id<MTLDevice> dev = (__bridge id<MTLDevice>)devRef;
		id<MTLLibrary> lib = [dev newLibraryWithSource:glassSource options:nil error:nil];
		MTLRenderPipelineDescriptor *desc = [MTLRenderPipelineDescriptor new];
		desc.vertexFunction = [lib newFunctionWithName:@"glassVertex"];
		desc.fragmentFunction = [lib newFunctionWithName:@"glassFragment"];
		desc.colorAttachments[0].pixelFormat = MTLPixelFormatBGRA8Unorm_sRGB;
		return CFBridgingRetain([dev newRenderPipelineStateWithDescriptor:desc error:nil]);
	}
}

// glassFrame is a texture of the size of the drawable: old, when it has that size.
static CFTypeRef glassFrame(CFTypeRef devRef, CFTypeRef textureRef, CFTypeRef oldRef) {
	@autoreleasepool {
		id<MTLDevice> dev = (__bridge id<MTLDevice>)devRef;
		id<MTLTexture> texture = (__bridge id<MTLTexture>)textureRef;
		id<MTLTexture> old = (__bridge_transfer id<MTLTexture>)oldRef;
		if (old.width == texture.width && old.height == texture.height) {
			return CFBridgingRetain(old);
		}
		MTLTextureDescriptor *desc = [MTLTextureDescriptor texture2DDescriptorWithPixelFormat:texture.pixelFormat width:texture.width height:texture.height mipmapped:NO];
		desc.storageMode = MTLStorageModePrivate;
		desc.usage = MTLTextureUsageRenderTarget | MTLTextureUsageShaderRead;
		return CFBridgingRetain([dev newTextureWithDescriptor:desc]);
	}
}

static void drawGlass(id<MTLCommandBuffer> cmdBuffer, id<MTLTexture> texture, id<MTLRenderPipelineState> pipeline, id<MTLTexture> frame) {
	MTLRenderPassDescriptor *desc = [MTLRenderPassDescriptor renderPassDescriptor];
	desc.colorAttachments[0].texture = texture;
	desc.colorAttachments[0].loadAction = MTLLoadActionDontCare;
	desc.colorAttachments[0].storeAction = MTLStoreActionStore;
	id<MTLRenderCommandEncoder> enc = [cmdBuffer renderCommandEncoderWithDescriptor:desc];
	[enc setRenderPipelineState:pipeline];
	[enc setFragmentTexture:frame atIndex:0];
	[enc drawPrimitives:MTLPrimitiveTypeTriangle vertexStart:0 vertexCount:3];
	[enc endEncoding];
}

static void presentDrawable(CFTypeRef queueRef, CFTypeRef drawableRef, CFTypeRef pipelineRef, CFTypeRef frameRef) {
	@autoreleasepool {
		id<CAMetalDrawable> drawable = (__bridge id<CAMetalDrawable>)drawableRef;
		id<MTLCommandQueue> queue = (__bridge id<MTLCommandQueue>)queueRef;
		id<MTLCommandBuffer> cmdBuffer = [queue commandBuffer];
		if (frameRef != NULL) {
			drawGlass(cmdBuffer, drawable.texture, (__bridge id<MTLRenderPipelineState>)pipelineRef, (__bridge id<MTLTexture>)frameRef);
		}
		if (!drawable.layer.presentsWithTransaction) {
			// rime: let Metal present at the screen's own rate (up to 120 Hz)
			// without blocking the main thread until the GPU is scheduled.
			[cmdBuffer presentDrawable:drawable];
			[cmdBuffer commit];
			return;
		}
		[cmdBuffer commit];
		[cmdBuffer waitUntilScheduled];
		[drawable present];
	}
}

static CFTypeRef newCommandQueue(CFTypeRef devRef) {
	@autoreleasepool {
		id<MTLDevice> dev = (__bridge id<MTLDevice>)devRef;
		return CFBridgingRetain([dev newCommandQueue]);
	}
}
*/
import "C"

type mtlContext struct {
	dev      C.CFTypeRef
	view     C.CFTypeRef
	layer    C.CFTypeRef
	queue    C.CFTypeRef
	drawable C.CFTypeRef
	texture  C.CFTypeRef
	// For a layer that is not opaque.
	glassPipeline C.CFTypeRef
	glassFrame    C.CFTypeRef
}

// The first device loads the driver of the GPU, which takes longer than all else
// until the first frame. The app starts at the same time.
func init() {
	go func() {
		if dev := C.createMetalDevice(); dev != 0 {
			C.CFRelease(dev)
		}
	}()
}

func newMtlContext(w *window) (*mtlContext, error) {
	dev := C.createMetalDevice()
	if dev == 0 {
		return nil, errors.New("metal: MTLCreateSystemDefaultDevice failed")
	}
	view := w.contextView()
	layer := getMetalLayer(view)
	if layer == 0 {
		C.CFRelease(dev)
		return nil, errors.New("metal: CAMetalLayer construction failed")
	}
	queue := C.newCommandQueue(dev)
	if queue == 0 {
		C.CFRelease(dev)
		C.CFRelease(layer)
		return nil, errors.New("metal: [MTLDevice newCommandQueue] failed")
	}
	C.setupLayer(layer, dev)
	c := &mtlContext{
		dev:   dev,
		view:  view,
		layer: layer,
		queue: queue,
	}
	return c, nil
}

func (c *mtlContext) RenderTarget() (gpu.RenderTarget, error) {
	if c.drawable != 0 || c.texture != 0 {
		return nil, errors.New("metal:a previous RenderTarget wasn't Presented")
	}
	c.drawable = C.nextDrawable(c.layer)
	if c.drawable == 0 {
		return nil, errors.New("metal: [CAMetalLayer nextDrawable] failed")
	}
	c.texture = C.drawableTexture(c.drawable)
	if c.texture == 0 {
		return nil, errors.New("metal: CADrawable.texture is nil")
	}
	if C.isOpaque(c.layer) != 0 {
		c.releaseGlassFrame()
		return gpu.MetalRenderTarget{
			Texture: uintptr(c.texture),
		}, nil
	}
	if c.glassPipeline == 0 {
		c.glassPipeline = C.newGlassPipeline(c.dev)
		if c.glassPipeline == 0 {
			return nil, errors.New("metal: no pipeline for a layer that is not opaque")
		}
	}
	c.glassFrame = C.glassFrame(c.dev, c.texture, c.glassFrame)
	if c.glassFrame == 0 {
		return nil, errors.New("metal: [MTLDevice newTextureWithDescriptor:] failed")
	}
	return gpu.MetalRenderTarget{
		Texture: uintptr(c.glassFrame),
	}, nil
}

func (c *mtlContext) releaseGlassFrame() {
	if c.glassFrame != 0 {
		C.CFRelease(c.glassFrame)
		c.glassFrame = 0
	}
}

func (c *mtlContext) API() gpu.API {
	return gpu.Metal{
		Device:      uintptr(c.dev),
		Queue:       uintptr(c.queue),
		PixelFormat: int(C.MTLPixelFormatBGRA8Unorm_sRGB),
	}
}

func (c *mtlContext) Release() {
	C.CFRelease(c.queue)
	C.CFRelease(c.dev)
	C.CFRelease(c.layer)
	if c.drawable != 0 {
		C.CFRelease(c.drawable)
	}
	if c.texture != 0 {
		C.CFRelease(c.texture)
	}
	c.releaseGlassFrame()
	if c.glassPipeline != 0 {
		C.CFRelease(c.glassPipeline)
	}
	*c = mtlContext{}
}

func (c *mtlContext) Present() error {
	C.CFRelease(c.texture)
	c.texture = 0
	C.presentDrawable(c.queue, c.drawable, c.glassPipeline, c.glassFrame)
	C.CFRelease(c.drawable)
	c.drawable = 0
	return nil
}

func (c *mtlContext) Lock() error {
	return nil
}

func (c *mtlContext) Unlock() {}

func (c *mtlContext) Refresh() error {
	resizeDrawable(c.view, c.layer)
	return nil
}

func (w *window) NewContext() (context, error) {
	return newMtlContext(w)
}
