package cuigo

/*
#include <stdlib.h>
#include "shim.h"
extern bool cuigoGoInput(int kind, float x, float y, float dx, float dy,
                         int button, int key, int mods, int down, char *text);
*/
import "C"

import (
	"strconv"
	"strings"
	"unsafe"
)

// InputKind identifies the kind of a raw input event forwarded by the
// application's input handler. Values match CUI's input event kinds.
type InputKind int

const (
	InputMouseMove InputKind = iota
	InputMouseButton
	InputMouseLeave
	InputScroll
	InputKey
	InputText
	InputFocus
)

// InputEvent is a raw input event. Returning true from an input handler
// consumes the event so CUI widgets do not also see it.
type InputEvent struct {
	Kind       InputKind
	X, Y       float32 // window points; mouse move/scroll only
	DX, DY     float32 // scroll only
	Button     int     // mouse button: 0 left, 1 right, 2 middle
	Key        int     // cui_key value; key events only
	Mods       int     // cui_mod bitmask
	Down       bool    // key/button/touch only
	Focused    bool    // window focus only
	Text       string  // text events only
}

// SetInputHandler installs a raw input hook. CUI still receives every event
// the handler does not consume. Pass nil to remove the hook.
func (a *App) SetInputHandler(fn func(InputEvent) bool) {
	if a == nil || a.p == nil {
		return
	}
	if fn == nil {
		C.cuigo_app_set_input_handler(a.p, nil)
		return
	}
	inputHandler = fn
	C.cuigo_app_set_input_handler(a.p, C.CuigoInputFn(C.cuigoGoInput))
}

//export cuigoGoInput
func cuigoGoInput(kind C.int, x, y, dx, dy C.float, button, key, mods, down C.int, text *C.char) C._Bool {
	if inputHandler == nil {
		return C._Bool(false)
	}
	e := InputEvent{
		Kind:   InputKind(int(kind)),
		X:      float32(x),
		Y:      float32(y),
		DX:     float32(dx),
		DY:     float32(dy),
		Button: int(button),
		Key:    int(key),
		Mods:   int(mods),
		Down:   down != 0,
	}
	if text != nil {
		e.Text = C.GoString(text)
	}
	if InputKind(int(kind)) == InputFocus {
		e.Focused = down != 0
	}
	return C._Bool(inputHandler(e))
}

var inputHandler func(InputEvent) bool

// MousePos returns the current pointer position in window points.
func (a *App) MousePos() (float32, float32) {
	if a == nil || a.p == nil {
		return 0, 0
	}
	var x, y C.float
	C.cuigo_app_mouse_pos(a.p, &x, &y)
	return float32(x), float32(y)
}

// RequestFocus focuses a focusable canvas with the given id.
func (a *App) RequestFocus(id string) {
	if a == nil || a.p == nil {
		return
	}
	withC(id, func(p *C.char) { C.cuigo_request_focus(a.p, p) })
}

// HasInput reports whether the canvas with the given id currently owns input.
func (a *App) HasInput(id string) bool {
	if a == nil || a.p == nil {
		return false
	}
	var result C._Bool
	withC(id, func(p *C.char) { result = C.cuigo_app_has_input(a.p, p) })
	return bool(result)
}

// Texture is a GPU-backed RGBA image owned by an App. Create and destroy it
// from the UI thread (inside a frame callback or the event loop).
type Texture struct {
	app *App
	h   C.CuigoTexture
	w   int
	h2  int
}

// NewTexture creates an RGBA texture. rgba may be nil to allocate a blank image.
func (a *App) NewTexture(w, ht int, rgba []byte) *Texture {
	if a == nil || a.p == nil || w <= 0 || ht <= 0 {
		return nil
	}
	var p unsafe.Pointer
	if len(rgba) >= w*ht*4 {
		p = unsafe.Pointer(&rgba[0])
	}
	h := C.cuigo_texture_create(a.p, C.int(w), C.int(ht), p)
	if h == 0 {
		return nil
	}
	return &Texture{app: a, h: h, w: w, h2: ht}
}

// Handle returns the raw CUI texture handle, for widgets in the direct API
// that take a texture id (Image, ImageViewerEx, Cropper, ...).
func (t *Texture) Handle() uintptr {
	if t == nil {
		return 0
	}
	return uintptr(t.h)
}

// Size returns the texture width and height in pixels.
func (t *Texture) Size() (int, int) {
	if t == nil {
		return 0, 0
	}
	return t.w, t.h2
}

// Update copies a rectangle of RGBA pixels into the texture and requests a
// redraw. stride is the byte distance between source rows; 0 means tightly
// packed.
func (t *Texture) Update(x, y, w, ht int, rgba []byte, stride int) {
	if t == nil || t.app == nil || t.app.p == nil || w <= 0 || ht <= 0 || len(rgba) == 0 {
		return
	}
	if stride <= 0 {
		stride = w * 4
	}
	if len(rgba) < stride*(ht-1)+w*4 {
		return
	}
	C.cuigo_texture_update(t.app.p, t.h, C.int(x), C.int(y), C.int(w), C.int(ht),
		unsafe.Pointer(&rgba[0]), C.int(stride))
}

// Destroy releases the texture. Calling it more than once is safe.
func (t *Texture) Destroy() {
	if t == nil || t.app == nil || t.app.p == nil || t.h == 0 {
		return
	}
	C.cuigo_texture_destroy(t.app.p, t.h)
	t.h = 0
}

// CanvasRect describes the last laid-out rectangle of a canvas, in window
// points, plus the pointer position relative to its top-left corner.
type CanvasRect struct {
	X, Y, W, H   float32
	MX, MY       float32
	Hovered      bool
	Pressed      bool
}

// Canvas submits a self-painted rectangular area that draws a texture.
// Remote desktop sessions use it to show the framebuffer inside a tab.
// The returned pointer stays valid across frames and is updated with the
// canvas geometry during CUI's replay (one frame behind the layout).
func (ui *UI) Canvas(id string, tex *Texture, opts ...Option) *CanvasRect {
	cfg := makeConfig(opts...)
	idx := ui.addNode(kindCanvas, cfg)
	if idx < 0 {
		return &CanvasRect{}
	}
	if tex != nil {
		C.cuigo_set_handle(ui.tree.p, C.int(idx), C.CuigoTexture(tex.h))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 0, C.int(tex.w))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(tex.h2))
	}
	C.cuigo_set_bool(ui.tree.p, C.int(idx), 0, cb(cfg.focusable))
	C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.componentInput))
	r := &CanvasRect{}
	cfg.onCanvas = func(sval string) {
		parts := strings.Split(sval, ",")
		if len(parts) < 8 {
			return
		}
		nums := make([]float64, 8)
		for i := range nums {
			nums[i], _ = strconv.ParseFloat(parts[i], 64)
		}
		*r = CanvasRect{
			X: float32(nums[0]), Y: float32(nums[1]), W: float32(nums[2]), H: float32(nums[3]),
			MX: float32(nums[4]), MY: float32(nums[5]),
			Hovered: nums[6] != 0, Pressed: nums[7] != 0,
		}
	}
	ui.bindings[idx] = cfg
	return r
}
