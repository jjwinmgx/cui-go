package cuigo

// Input injection and input queries: the cui_input_*, cui_key_*, cui_mouse_*
// and cui_touch_* entry points of cui.h. Injection is what custom backends and
// automated tests use to drive CUI without a native window; the queries let a
// widget read the aggregated state of the current frame.

/*
#include <stdlib.h>
#include "cui.h"
#include "shim.h"
*/
import "C"

import "unsafe"

// InjectFocus reports whether the window has keyboard focus (cui_input_focus).
func (c *Ctx) InjectFocus(focused bool) {
	if c != nil && c.ui != nil {
		C.cui_input_focus(c.ui, C._Bool(focused))
	}
}

// InjectKey injects a key transition with the given modifier bits
// (cui_input_key).
func (c *Ctx) InjectKey(key Key, down bool, mods KeyMod) {
	if c != nil && c.ui != nil {
		C.cui_input_key(c.ui, C.cui_key(key), C._Bool(down), C.int(mods))
	}
}

// InjectMouseButton injects a pointer button transition
// (cui_input_mouse_button).
func (c *Ctx) InjectMouseButton(button MouseButton, down bool) {
	if c != nil && c.ui != nil {
		C.cui_input_mouse_button(c.ui, C.cui_mouse_button(button), C._Bool(down))
	}
}

// InjectMouseMove moves the pointer to window points (cui_input_mouse_move).
func (c *Ctx) InjectMouseMove(x, y float32) {
	if c != nil && c.ui != nil {
		C.cui_input_mouse_move(c.ui, C.float(x), C.float(y))
	}
}

// InjectMouseLeave reports that the pointer left the window
// (cui_input_mouse_leave).
func (c *Ctx) InjectMouseLeave() {
	if c != nil && c.ui != nil {
		C.cui_input_mouse_leave(c.ui)
	}
}

// InjectScroll injects a wheel delta (cui_input_scroll).
func (c *Ctx) InjectScroll(dx, dy float32) {
	if c != nil && c.ui != nil {
		C.cui_input_scroll(c.ui, C.float(dx), C.float(dy))
	}
}

// InjectText injects committed UTF-8 text (cui_input_text).
func (c *Ctx) InjectText(text string) {
	if c == nil || c.ui == nil || text == "" {
		return
	}
	ct := C.CString(text)
	defer C.free(unsafe.Pointer(ct))
	C.cui_input_text(c.ui, ct)
}

// InjectTouch injects a finger down/up at window points (cui_input_touch).
func (c *Ctx) InjectTouch(finger int, down bool, x, y float32) {
	if c != nil && c.ui != nil {
		C.cui_input_touch(c.ui, C.int(finger), C._Bool(down), C.float(x), C.float(y))
	}
}

// InjectTouchMove moves a finger (cui_input_touch_move).
func (c *Ctx) InjectTouchMove(finger int, x, y float32) {
	if c != nil && c.ui != nil {
		C.cui_input_touch_move(c.ui, C.int(finger), C.float(x), C.float(y))
	}
}

// InjectTouchCancel cancels a finger (cui_input_touch_cancel).
func (c *Ctx) InjectTouchCancel(finger int) {
	if c != nil && c.ui != nil {
		C.cui_input_touch_cancel(c.ui, C.int(finger))
	}
}

// InjectFileDrop reports files dragged into the window at window points
// (cui_input_file_drop).
func (c *Ctx) InjectFileDrop(paths []string, x, y float32) {
	if c == nil || c.ui == nil || len(paths) == 0 {
		return
	}
	d := newScratch()
	defer d.free()
	a := allocSlice[*C.char](d, len(paths))
	for i, p := range paths {
		a[i] = d.s(p)
	}
	C.cui_input_file_drop(c.ui, &a[0], C.int(len(a)), C.float(x), C.float(y))
}

// InjectFileHover reports whether files hover over the window and where
// (cui_input_file_hover).
func (c *Ctx) InjectFileHover(hovering bool, x, y float32) {
	if c != nil && c.ui != nil {
		C.cui_input_file_hover(c.ui, C._Bool(hovering), C.float(x), C.float(y))
	}
}

// InputRepeated reports whether the current key event is an auto-repeat
// (cui_input_repeated).
func (c *Ctx) InputRepeated() bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_input_repeated(c.ui))
}

// KeyDown reports whether a key is physically held (cui_key_down).
func (c *Ctx) KeyDown(key Key) bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_key_down(c.ui, C.cui_key(key)))
}

// KeyPressed reports whether a key went down this frame (cui_key_pressed).
func (c *Ctx) KeyPressed(key Key) bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_key_pressed(c.ui, C.cui_key(key)))
}

// KeyActionDown reports whether a key is held in a scope where default actions
// are allowed (cui_key_action_down).
func (c *Ctx) KeyActionDown(key Key) bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_key_action_down(c.ui, C.cui_key(key)))
}

// KeyMods is the current modifier bitmask (cui_key_mods).
func (c *Ctx) KeyMods() KeyMod {
	if c == nil || c.ui == nil {
		return 0
	}
	return KeyMod(int(C.cui_key_mods(c.ui)))
}

// MouseDown reports whether a pointer button is held (cui_mouse_down).
func (c *Ctx) MouseDown(button MouseButton) bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_mouse_down(c.ui, C.cui_mouse_button(button)))
}

// MouseClicked reports whether a pointer button was clicked this frame
// (cui_mouse_clicked).
func (c *Ctx) MouseClicked(button MouseButton) bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_mouse_clicked(c.ui, C.cui_mouse_button(button)))
}

// TouchCount is how many fingers are on the surface (cui_touch_count).
func (c *Ctx) TouchCount() int {
	if c == nil || c.ui == nil {
		return 0
	}
	return int(C.cui_touch_count(c.ui))
}

// TouchDown reports whether a finger is down (cui_touch_down).
func (c *Ctx) TouchDown(finger int) bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_touch_down(c.ui, C.int(finger)))
}

// TouchPos is the position of a finger in window points (cui_touch_pos).
func (c *Ctx) TouchPos(finger int) Vec2 {
	if c == nil || c.ui == nil {
		return Vec2{}
	}
	return fromCVec2(C.cui_touch_pos(c.ui, C.int(finger)))
}

// TouchPressed reports whether a finger went down this frame
// (cui_touch_pressed).
func (c *Ctx) TouchPressed(finger int) bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_touch_pressed(c.ui, C.int(finger)))
}

// TouchReleased reports whether a finger went up this frame
// (cui_touch_released).
func (c *Ctx) TouchReleased(finger int) bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_touch_released(c.ui, C.int(finger)))
}