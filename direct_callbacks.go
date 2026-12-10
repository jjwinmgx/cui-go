package cuigo

// This file holds the cgo-exported callbacks CUI needs to call back into Go
// (canvas painting, tree sorting, state destructors, input hooks, the GL
// loader) plus the small registries that turn those C function pointers into
// Go closures.

/*
#include <stdlib.h>
#include "cui.h"
#include "shim.h"
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"
)

// sprintf formats a message for the variadic CUI entry points.
func sprintf(format string, args ...any) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

// ---------------------------------------------------------------- canvas paint

type paintKey struct {
	ui *C.cui_ctx
	id string
}

var (
	paintMu       sync.Mutex
	paintByID     = map[paintKey]int{}
	paintByHandle = map[int]func(*Ctx, Rect){}
	paintNext     int
)

// registerPaint maps a canvas id to a stable integer handle so the callback
// CUI keeps per node can be resolved on every later frame.
func registerPaint(ui *C.cui_ctx, id string, fn func(*Ctx, Rect)) int {
	key := paintKey{ui: ui, id: id}
	paintMu.Lock()
	defer paintMu.Unlock()
	if h, ok := paintByID[key]; ok {
		paintByHandle[h] = fn
		return h
	}
	paintNext++
	h := paintNext
	paintByID[key] = h
	paintByHandle[h] = fn
	return h
}

//export cuigoGoPaint
func cuigoGoPaint(handle C.int, ui *C.cui_ctx, x, y, w, h C.float) {
	paintMu.Lock()
	fn := paintByHandle[int(handle)]
	paintMu.Unlock()
	if fn == nil {
		return
	}
	fn(&Ctx{ui: ui}, Rect{X: float32(x), Y: float32(y), W: float32(w), H: float32(h)})
}

// ---------------------------------------------------------------- tree sort

var (
	cmpMu       sync.Mutex
	cmpByHandle = map[int]func(a, b int) bool{}
	cmpNext     int
)

func registerTreeCmp(less func(a, b int) bool) int {
	cmpMu.Lock()
	defer cmpMu.Unlock()
	cmpNext++
	h := cmpNext
	cmpByHandle[h] = less
	return h
}

func unregisterTreeCmp(h int) {
	cmpMu.Lock()
	defer cmpMu.Unlock()
	delete(cmpByHandle, h)
}

//export cuigoGoTreeCmp
func cuigoGoTreeCmp(handle C.int, a, b C.int) C.int {
	cmpMu.Lock()
	less := cmpByHandle[int(handle)]
	cmpMu.Unlock()
	if less == nil {
		return 0
	}
	switch {
	case less(int(a), int(b)):
		return -1
	case less(int(b), int(a)):
		return 1
	}
	return 0
}

// ---------------------------------------------------------------- state

var (
	stateMu    sync.Mutex
	stateFrees = map[string]func(){}
	statePtrs  = map[string]uintptr{}
	stateByPtr = map[uintptr]func(){}
)

// trackStatePtr keeps the data pointer of a state entry current so its
// destructor can be found when CUI grows (and moves) the storage.
func trackStatePtr(id string, ptr uintptr) {
	stateMu.Lock()
	defer stateMu.Unlock()
	if old, ok := statePtrs[id]; ok && old != ptr {
		delete(stateByPtr, old)
	}
	statePtrs[id] = ptr
	if fn, ok := stateFrees[id]; ok {
		stateByPtr[ptr] = fn
	}
}

// StateOnFree registers fn to run when CUI drops the state stored for id
// (cui_state_on_free).
func (c *Ctx) StateOnFree(id string, fn func()) {
	if c == nil || c.ui == nil || fn == nil {
		return
	}
	stateMu.Lock()
	stateFrees[id] = fn
	if ptr, ok := statePtrs[id]; ok {
		stateByPtr[ptr] = fn
	}
	stateMu.Unlock()
	d := newScratch()
	defer d.free()
	C.cuigo_state_on_free(c.ui, C.cui_make_id(c.ui, d.s(id)), 0)
}

//export cuigoGoStateFree
func cuigoGoStateFree(data unsafe.Pointer) {
	stateMu.Lock()
	fn := stateByPtr[uintptr(data)]
	delete(stateByPtr, uintptr(data))
	stateMu.Unlock()
	if fn != nil {
		fn()
	}
}

// ---------------------------------------------------------------- input hook

var (
	hookMu       sync.Mutex
	hookByHandle = map[int]func(*Ctx, InputEvent) bool{}
	hookNext     int
)

// SetInputHook installs a raw input hook at the context level (cui_set_input_hook).
// It runs before CUI aggregates input; returning true consumes the event. Pass
// nil to remove the hook. Prefer App.SetInputHandler, which also sees events
// outside the frame callback.
func (c *Ctx) SetInputHook(fn func(*Ctx, InputEvent) bool) {
	if c == nil || c.ui == nil {
		return
	}
	hookMu.Lock()
	if fn == nil {
		hookMu.Unlock()
		C.cuigo_set_input_hook(c.ui, -1)
		return
	}
	hookNext++
	h := hookNext
	hookByHandle[h] = fn
	hookMu.Unlock()
	C.cuigo_set_input_hook(c.ui, C.int(h))
}

//export cuigoGoInputHook
func cuigoGoInputHook(handle C.int, ui *C.cui_ctx, e *C.cui_input_event) C._Bool {
	hookMu.Lock()
	fn := hookByHandle[int(handle)]
	hookMu.Unlock()
	if fn == nil || e == nil {
		return C._Bool(false)
	}
	ev := InputEvent{
		Kind:   InputKind(int(e.kind)),
		X:      float32(e.position.x),
		Y:      float32(e.position.y),
		DX:     float32(e.delta.x),
		DY:     float32(e.delta.y),
		Button: int(e.button),
		Key:    int(e.key),
		Mods:   int(e.mods),
		Down:   bool(e.down),
		Focused: bool(e.focused),
	}
	if e.text != nil {
		ev.Text = C.GoString(e.text)
	}
	return C._Bool(fn(&Ctx{ui: ui}, ev))
}

// ---------------------------------------------------------------- GL loader

var glLoader func(string) unsafe.Pointer

// NewGLRenderer creates a GL renderer through a Go loader (cui_gl_create). The
// GL context must be current when it is called. The renderer is returned as an
// opaque pointer for the low-level renderer bindings.
func NewGLRenderer(loader func(string) unsafe.Pointer) unsafe.Pointer {
	glLoader = loader
	return unsafe.Pointer(C.cuigo_gl_create())
}

//export cuigoGoGLLoader
func cuigoGoGLLoader(name *C.char) unsafe.Pointer {
	if glLoader == nil {
		return nil
	}
	return glLoader(C.GoString(name))
}

// ---------------------------------------------------------------- strings

var (
	tableMu   sync.Mutex
	tableByUI = map[*C.cui_ctx]*StringTable{}
)

func keepStringTable(c *Ctx, t *StringTable) {
	tableMu.Lock()
	tableByUI[c.ui] = t
	tableMu.Unlock()
}

// ---------------------------------------------------------------- raw app run

var (
	rawFrameMu       sync.Mutex
	rawFrameByHandle = map[int]func(*Ctx){}
	rawFrameNext     int
)

//export cuigoGoRawFrame
func cuigoGoRawFrame(handle C.int, ui *C.cui_ctx) {
	rawFrameMu.Lock()
	fn := rawFrameByHandle[int(handle)]
	rawFrameMu.Unlock()
	if fn != nil {
		fn(&Ctx{ui: ui})
	}
}

// ---------------------------------------------------------------- input route

//export cuigoGoRoute
func cuigoGoRoute(handle C.int, ui *C.cui_ctx, e *C.cui_input_event) C._Bool {
	routeMu.Lock()
	fn := routeByHandle[int(handle)]
	routeMu.Unlock()
	if fn == nil || e == nil {
		return C._Bool(false)
	}
	ev := InputEvent{
		Kind:   InputKind(int(e.kind)),
		X:      float32(e.position.x),
		Y:      float32(e.position.y),
		DX:     float32(e.delta.x),
		DY:     float32(e.delta.y),
		Button: int(e.button),
		Key:    int(e.key),
		Mods:   int(e.mods),
		Down:   bool(e.down),
		Focused: bool(e.focused),
	}
	if e.text != nil {
		ev.Text = C.GoString(e.text)
	}
	return C._Bool(fn(&Ctx{ui: ui}, ev))
}
