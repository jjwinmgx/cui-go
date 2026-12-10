package cuigo

/*
#include <stdlib.h>
#include <string.h>
#include "cui.h"
*/
import "C"

import "unsafe"

// Ctx is a direct CUI context for one frame. Obtain it via App.RunDirect.
// Every widget is immediate-mode: call it once per frame with the state you
// want it to show, and read the bound state back after the call returns.
type Ctx struct {
	ui        *C.cui_ctx
	beginBool bool
}

// BeginResult is the boolean the most recently opened container's begin call
// returned, for containers whose begin reports an interaction rather than
// gating the body: Card (clicked), KanbanColumn ("+" clicked), KanbanCard
// (clicked), Node (selected), Carousel and Veil. Containers that gate their
// body (Dialog, Popover, Menu, ...) do not reach their children at all, so
// this is only meaningful for the non-gating ones.
func (c *Ctx) BeginResult() bool { return c.beginBool }

// scratch owns the temporary C allocations made for a single widget call.
// CUI keeps pointers into these buffers only for the duration of the call, so
// freeing them right after the widget returns is safe.
type scratch struct{ frees []unsafe.Pointer }

func newScratch() *scratch { return &scratch{} }

// CUI keeps pointers passed to some widgets until it paints the frame, which
// happens on the next cui_app_frame call. Freeing right after the widget
// returns would leave the painter reading released memory (the ratio slider
// labels were the visible symptom). RunDirect therefore drains this queue
// right after the next frame has been painted.
var deferredScratch []*scratch

func (d *scratch) free() {
	if len(d.frees) > 0 {
		deferredScratch = append(deferredScratch, d)
	}
}

// releaseDeferredScratch frees the temporary C memory of the frame that CUI
// has just finished painting. Call it after cuigo_direct_begin returns.
func releaseDeferredScratch() {
	for _, d := range deferredScratch {
		for _, p := range d.frees {
			C.free(p)
		}
		d.frees = nil
	}
	deferredScratch = nil
}

// s copies a Go string into C memory owned by the scratch.
func (d *scratch) s(v string) *C.char {
	p := C.CString(v)
	d.frees = append(d.frees, unsafe.Pointer(p))
	return p
}

// allocSlice allocates n elements of T in C memory owned by the scratch.
func allocSlice[T any](d *scratch, n int) []T {
	if n <= 0 {
		return nil
	}
	var zero T
	p := C.calloc(C.size_t(n), C.size_t(unsafe.Sizeof(zero)))
	d.frees = append(d.frees, p)
	return unsafe.Slice((*T)(p), n)
}

// cbuf copies a Go string into a caller-supplied C character buffer of the
// given capacity, always NUL terminating. It returns the C buffer so the
// widget can write the edited text back into it.
func cbuf(d *scratch, v string, capacity int) *C.char {
	if capacity <= 0 {
		capacity = 1
	}
	buf := allocSlice[C.char](d, capacity)
	n := copy(unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), capacity), v)
	if n >= capacity {
		n = capacity - 1
	}
	buf[n] = 0
	return &buf[0]
}

// readCString reads a NUL terminated C string, tolerating a nil pointer.
func readCString(p *C.char) string {
	if p == nil {
		return ""
	}
	return C.GoString(p)
}

// ---------------------------------------------------------------- Color

// Color is an 8-bit RGBA color. A zero alpha with a non-zero RGB is treated
// as fully opaque when converted, so Color{R:255} means opaque red.
type Color struct{ R, G, B, A uint8 }

// RGB builds an opaque color from a 0xRRGGBB value.
func RGB(hex uint32) Color {
	return Color{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

// RGBA builds a color from a 0xAARRGGBB value.
func RGBA(hex uint32) Color {
	return Color{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: uint8(hex >> 24)}
}

func (c Color) toC() C.cui_color {
	if c.A == 0 && (c.R|c.G|c.B) != 0 {
		c.A = 255
	}
	return C.cui_color{r: C.uint8_t(c.R), g: C.uint8_t(c.G), b: C.uint8_t(c.B), a: C.uint8_t(c.A)}
}

func fromCColor(c C.cui_color) Color {
	return Color{R: uint8(c.r), G: uint8(c.g), B: uint8(c.b), A: uint8(c.a)}
}

// ---------------------------------------------------------------- Vec2 / Rect

// Vec2 is a two-component float vector.
type Vec2 struct{ X, Y float32 }

func (v Vec2) toC() C.cui_vec2 { return C.cui_vec2{x: C.float(v.X), y: C.float(v.Y)} }

func fromCVec2(c C.cui_vec2) Vec2 { return Vec2{X: float32(c.x), Y: float32(c.y)} }

// Rect is a floating-point rectangle (x, y, width, height).
type Rect struct{ X, Y, W, H float32 }

func (r Rect) toC() C.cui_rect {
	return C.cui_rect{x: C.float(r.X), y: C.float(r.Y), w: C.float(r.W), h: C.float(r.H)}
}

func fromCRect(c C.cui_rect) Rect {
	return Rect{X: float32(c.x), Y: float32(c.y), W: float32(c.w), H: float32(c.h)}
}

// ---------------------------------------------------------------- Date / DateRange

// Date and DateRange are declared in options.go; these are their C bridges.
func (d Date) toC() C.cui_date {
	return C.cui_date{year: C.int(d.Year), month: C.int(d.Month), day: C.int(d.Day)}
}

func fromCDate(c C.cui_date) Date {
	return Date{Year: int(c.year), Month: int(c.month), Day: int(c.day)}
}

func (r DateRange) toC() C.cui_date_range {
	return C.cui_date_range{start: r.Start.toC(), end: r.End.toC()}
}

func fromCDateRange(c C.cui_date_range) DateRange {
	return DateRange{Start: fromCDate(c.start), End: fromCDate(c.end)}
}

// ---------------------------------------------------------------- Size

// Size is declared in cuigo.go (Fit / Fill / Grow / Px / Pct).
func (s Size) toC() C.cui_size {
	return C.cui_size{kind: C.cui_size_kind(s.kind), value: C.float(s.value)}
}

func fromCSize(c C.cui_size) Size {
	return Size{kind: int32(c.kind), value: float32(c.value)}
}
