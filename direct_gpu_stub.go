//go:build !cui_gpu

package cuigo

// Stubs used when CUI was built without its GPU renderer. The C library only
// defines cui_gpu_* under CUI_D3D12, CUI_VULKAN or CUI_METAL, so calling them
// would not link. Build this package with -tags cui_gpu to get the real
// bindings from direct_gpu.go.

import "unsafe"

// GPURenderer is CUI's Direct3D/Vulkan/Metal renderer (cui_gpu_*). In a build
// without GPU support every method is a no-op.
type GPURenderer struct{}

// NewGPURenderer reports unavailability by returning nil (cui_gpu_create is
// not part of this CUI build).
func NewGPURenderer(window unsafe.Pointer, vsync bool) *GPURenderer { return nil }

// Render draws draw data (cui_gpu_render); no-op without GPU support.
func (r *GPURenderer) Render(dd unsafe.Pointer) {}

// RenderCapture draws and captures a frame (cui_gpu_render_capture); always
// false without GPU support.
func (r *GPURenderer) RenderCapture(dd unsafe.Pointer, rgba []byte) bool { return false }

// Iface is the renderer interface (cui_gpu_iface); nil without GPU support.
func (r *GPURenderer) Iface() unsafe.Pointer { return nil }

// Destroy frees the renderer (cui_gpu_destroy); no-op without GPU support.
func (r *GPURenderer) Destroy() {}