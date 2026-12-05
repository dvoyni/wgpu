//go:build linux && !(js && wasm)

package software

import (
	"testing"
	"unsafe"

	"github.com/dvoyni/goffi/ffi"
	"github.com/dvoyni/goffi/types"
	"github.com/dvoyni/wgpu/internal/hal"
	"github.com/gogpu/gputypes"
)

// callX11 calls the named libX11 function. Each argument is passed
// pointer-sized, as every one these tests pass fits on LP64.
func callX11(t *testing.T, name string, args ...uintptr) uintptr {
	t.Helper()
	symbol, err := ffi.GetSymbol(x11Lib, name)
	if err != nil {
		t.Fatal(err)
	}
	argTypes := make([]*types.TypeDescriptor, len(args))
	argPointers := make([]unsafe.Pointer, len(args))
	for i := range args {
		argTypes[i] = types.PointerTypeDescriptor
		argPointers[i] = unsafe.Pointer(&args[i])
	}
	var cif types.CallInterface
	if err := ffi.PrepareCallInterface(&cif, types.DefaultCall, types.PointerTypeDescriptor, argTypes); err != nil {
		t.Fatal(err)
	}
	var result uintptr
	if _, err := ffi.CallFunction(&cif, symbol, unsafe.Pointer(&result), argPointers); err != nil {
		t.Fatal(err)
	}
	return result
}

// An unconfigured surface leaves the server no drawing to do: its window may
// be destroyed at once on another connection, which the server may read first.
func TestSurface_UnconfigureWaitsForTheX11ServerToDraw(t *testing.T) {
	x11Once.Do(initX11)
	if !x11Ready {
		t.Skip("libX11 is not available")
	}
	display := callX11(t, "XOpenDisplay", 0)
	if display == 0 {
		t.Skip("no X11 display")
	}
	defer callX11(t, "XCloseDisplay", display)
	root := callX11(t, "XDefaultRootWindow", display)
	window := callX11(t, "XCreateSimpleWindow", display, root, 0, 0, 16, 16, 0, 0, 0)

	surface := &Surface{targetKind: hal.SurfaceTargetXlibWindow, displayHandle: display, hwnd: window}
	config := &hal.SurfaceConfiguration{Width: 16, Height: 16, Format: gputypes.TextureFormatBGRA8Unorm}
	if err := surface.Configure(nil, config); err != nil {
		t.Fatal(err)
	}
	surface.blitFramebufferToWindow(surface.framebuffer, 16, 16)
	surface.Unconfigure(nil)

	sent := callX11(t, "XNextRequest", display) - 1
	if processed := callX11(t, "XLastKnownRequestProcessed", display); processed != sent {
		t.Errorf("after Unconfigure the server has answered request %d, want the last sent, %d", processed, sent)
	}
}
