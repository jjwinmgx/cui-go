//go:build cui_gpu

package cuigo

// CUI's platform GPU renderer (Direct3D 12, Vulkan, Metal) is only compiled
// into CUI when the library is built with CUI_D3D12, CUI_VULKAN or CUI_METAL.
// Build the Go package with the matching tag (-tags cui_gpu) to bind
// cui_gpu_*; without it direct_gpu_stub.go provides the same API as no-ops.

/*
#include <stdlib.h>
#include "cui.h"
#include "shim.h"
*/
import "C"

import "unsafe"

// GPURenderer is CUI's Direct3D/Vulkan/Metal renderer (cui_gpu_*).
type GPURenderer struct {
	p *C.cui_gpu_renderer
}

// NewGPURenderer creates the platform GPU renderer for an existing window
// (cui_gpu_create). It returns nil where the build has no GPU renderer.
func NewGPURenderer(window unsafe.Pointer, vsync bool) *GPURenderer {
	p := C.cui_gpu_create(window, C._Bool(vsync))
	if p == nil {
		return nil
	}
	return &GPURenderer{p: p}
}

// Render draws draw data (cui_gpu_render).
func (r *GPURenderer) Render(dd unsafe.Pointer) {
	if r != nil && r.p != nil && dd != nil {
		C.cui_gpu_render(r.p, (*C.cui_draw_data)(dd))
	}
}

// RenderCapture draws and captures the frame into rgba
// (cui_gpu_render_capture).
func (r *GPURenderer) RenderCapture(dd unsafe.Pointer, rgba []byte) bool {
	if r == nil || r.p == nil || dd == nil || len(rgba) == 0 {
		return false
	}
	return bool(C.cui_gpu_render_capture(r.p, (*C.cui_draw_data)(dd), unsafe.Pointer(&rgba[0])))
}

// Iface is the renderer interface (cui_gpu_iface).
func (r *GPURenderer) Iface() unsafe.Pointer {
	if r == nil || r.p == nil {
		return nil
	}
	return C.cuigo_gpu_iface_ptr(unsafe.Pointer(r.p))
}

// Destroy frees the renderer (cui_gpu_destroy).
func (r *GPURenderer) Destroy() {
	if r != nil && r.p != nil {
		C.cui_gpu_destroy(r.p)
		r.p = nil
	}
}