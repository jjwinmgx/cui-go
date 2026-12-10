package cuigo

/*
#include <stdlib.h>
#include <string.h>
#include "cui.h"
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// This file covers the handful of CUI widgets whose storage is owned by the
// application (the log console and the terminal) or whose signature does not
// fit the generated wrappers (the emoji picker and the vector property rows).

// ---------------------------------------------------------------- log console

// LogLevel is the severity of a log line.
type LogLevel int

// Log levels, matching CUI's cui_log_level.
const (
	LogTrace LogLevel = iota
	LogDebug
	LogInfo
	LogWarn
	LogError
)

// LogBuffer owns the C storage behind CUI's log console. Create one with
// NewLogBuffer and keep it for the lifetime of the app; CUI appends into the
// storage you give it and never allocates.
type LogBuffer struct {
	buf   C.cui_log_buffer
	lines unsafe.Pointer
	text  unsafe.Pointer
}

// NewLogBuffer allocates room for lineCap lines and textCap bytes of text.
func NewLogBuffer(lineCap, textCap int) *LogBuffer {
	if lineCap < 1 {
		lineCap = 1
	}
	if textCap < 1 {
		textCap = 1
	}
	b := &LogBuffer{}
	b.lines = C.malloc(C.size_t(lineCap) * C.size_t(unsafe.Sizeof(C.cui_log_line{})))
	b.text = C.malloc(C.size_t(textCap))
	C.cui_log_init(&b.buf, (*C.cui_log_line)(b.lines), C.int(lineCap),
		(*C.char)(b.text), C.size_t(textCap))
	runtime.SetFinalizer(b, func(x *LogBuffer) { x.Free() })
	return b
}

// Append adds one line stamped with the buffer's current time.
func (b *LogBuffer) Append(level LogLevel, text string) {
	if b == nil {
		return
	}
	b.AppendAt(level, float64(b.buf.now), text)
}

// AppendAt adds one line stamped with an explicit timestamp in seconds.
func (b *LogBuffer) AppendAt(level LogLevel, t float64, text string) {
	if b == nil {
		return
	}
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.cui_log_append_text(&b.buf, C.cui_log_level(level), C.double(t), cs, C.int(len(text)))
}

// Advance moves the buffer's clock forward by d seconds.
func (b *LogBuffer) Advance(d float64) {
	if b != nil {
		b.buf.now += C.double(d)
	}
}

// Now is the timestamp the next appended line will get.
func (b *LogBuffer) Now() float64 {
	if b == nil {
		return 0
	}
	return float64(b.buf.now)
}

// Clear drops every line.
func (b *LogBuffer) Clear() {
	if b != nil {
		C.cui_log_clear(&b.buf)
	}
}

// Count is how many lines the buffer currently holds.
func (b *LogBuffer) Count() int {
	if b == nil {
		return 0
	}
	return int(b.buf.count)
}

// Total is how many lines were ever appended.
func (b *LogBuffer) Total() uint64 {
	if b == nil {
		return 0
	}
	return uint64(b.buf.total)
}

// Line returns line i (0 is the oldest). ok is false when i is out of range.
func (b *LogBuffer) Line(i int) (text string, level LogLevel, t float64, ok bool) {
	if b == nil {
		return "", LogInfo, 0, false
	}
	var p *C.char
	l := C.cui_log_get(&b.buf, C.int(i), &p)
	if l == nil {
		return "", LogInfo, 0, false
	}
	return C.GoString(p), LogLevel(l.level), float64(l.time), true
}

// Free releases the C storage. It is safe to call more than once.
func (b *LogBuffer) Free() {
	if b == nil {
		return
	}
	if b.lines != nil {
		C.free(b.lines)
		b.lines = nil
	}
	if b.text != nil {
		C.free(b.text)
		b.text = nil
	}
	runtime.SetFinalizer(b, nil)
}

// LogView draws the log console for this frame. The widget's own toolbar
// filters by level, searches, follows, copies and clears.
func (c *Ctx) LogView(id string, b *LogBuffer) {
	if b == nil {
		return
	}
	cs := C.CString(id)
	defer C.free(unsafe.Pointer(cs))
	C.cui_log_view_ex(c.ui, cs, &b.buf, nil)
}

// LogViewFill is LogView with the console stretched to the remaining height
// of its container instead of the default 320 points.
func (c *Ctx) LogViewFill(id string, b *LogBuffer) {
	if b == nil {
		return
	}
	cs := C.CString(id)
	defer C.free(unsafe.Pointer(cs))
	var o C.cui_log_view_opts
	o.height = -1
	C.cui_log_view_ex(c.ui, cs, &b.buf, &o)
}

// ---------------------------------------------------------------- terminal

// TerminalBuffer owns the C storage behind CUI's terminal widget. Create one
// with NewTerminalBuffer and keep it for the lifetime of the app.
type TerminalBuffer struct {
	t     C.cui_terminal_buffer
	text  unsafe.Pointer
	lines unsafe.Pointer
}

// NewTerminalBuffer allocates room for lineCap lines and textCap bytes.
func NewTerminalBuffer(lineCap, textCap int) *TerminalBuffer {
	if lineCap < 1 {
		lineCap = 1
	}
	if textCap < 1 {
		textCap = 1
	}
	t := &TerminalBuffer{}
	t.text = C.malloc(C.size_t(textCap))
	t.lines = C.malloc(C.size_t(lineCap) * C.size_t(unsafe.Sizeof(C.cui_terminal_line{})))
	C.cui_terminal_init(&t.t, (*C.char)(t.text), C.size_t(textCap),
		(*C.cui_terminal_line)(t.lines), C.int(lineCap))
	runtime.SetFinalizer(t, func(x *TerminalBuffer) { x.Free() })
	return t
}

// Write appends program output. ANSI colour sequences are parsed as it arrives.
func (t *TerminalBuffer) Write(s string) {
	if t == nil || len(s) == 0 {
		return
	}
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	C.cui_terminal_write(&t.t, cs, C.int(len(s)))
}

// WriteLine appends s followed by a newline.
func (t *TerminalBuffer) WriteLine(s string) { t.Write(s + "\n") }

// Clear drops every line.
func (t *TerminalBuffer) Clear() {
	if t != nil {
		C.cui_terminal_clear(&t.t)
	}
}

// Count is how many lines the terminal currently holds.
func (t *TerminalBuffer) Count() int {
	if t == nil {
		return 0
	}
	return int(t.t.count)
}

// Free releases the C storage. It is safe to call more than once.
func (t *TerminalBuffer) Free() {
	if t == nil {
		return
	}
	if t.text != nil {
		C.free(t.text)
		t.text = nil
	}
	if t.lines != nil {
		C.free(t.lines)
		t.lines = nil
	}
	runtime.SetFinalizer(t, nil)
}

// Terminal draws the terminal for this frame and returns what the user typed.
// Command is the line submitted with Enter this frame; Interrupt is true when
// Ctrl+C was pressed with nothing selected.
func (c *Ctx) Terminal(id string, t *TerminalBuffer) CuiTerminalResult {
	if t == nil {
		return CuiTerminalResult{}
	}
	cs := C.CString(id)
	defer C.free(unsafe.Pointer(cs))
	return fromC_cui_terminal_result(C.cui_terminal_ex(c.ui, cs, &t.t, nil))
}

// TerminalFill is Terminal with the console stretched to the remaining height
// of its container instead of the default 320 points.
func (c *Ctx) TerminalFill(id string, t *TerminalBuffer) CuiTerminalResult {
	if t == nil {
		return CuiTerminalResult{}
	}
	cs := C.CString(id)
	defer C.free(unsafe.Pointer(cs))
	var o C.cui_terminal_opts
	o.height = -1
	return fromC_cui_terminal_result(C.cui_terminal_ex(c.ui, cs, &t.t, &o))
}

// ---------------------------------------------------------------- emoji picker

// EmojiPicker shows the emoji picker and returns the emoji picked this frame,
// or "" when the user picked nothing. The picker keeps its own recent list and
// skin tone, so the same id must be used every frame.
func (c *Ctx) EmojiPicker(id string) string {
	cs := C.CString(id)
	defer C.free(unsafe.Pointer(cs))
	return readCString(C.cui_emoji_picker_ex(c.ui, cs, nil))
}

// ---------------------------------------------------------------- vector props

// PropVec2 draws a two-component vector property row bound to value[0..1].
// It reports whether the user changed anything this frame.
func (c *Ctx) PropVec2(label string, value []float32) bool { return c.propVec(label, value, 2) }

// PropVec3 draws a three-component vector property row bound to value[0..2].
func (c *Ctx) PropVec3(label string, value []float32) bool { return c.propVec(label, value, 3) }

// PropVec4 draws a four-component vector property row bound to value[0..3].
func (c *Ctx) PropVec4(label string, value []float32) bool { return c.propVec(label, value, 4) }

func (c *Ctx) propVec(label string, value []float32, n int) bool {
	if len(value) < n {
		return false
	}
	cs := C.CString(label)
	defer C.free(unsafe.Pointer(cs))
	arr := make([]C.float, n)
	for i := 0; i < n; i++ {
		arr[i] = C.float(value[i])
	}
	changed := bool(C.cui_prop_vec_ex(c.ui, cs, &arr[0], C.int(n), nil))
	for i := 0; i < n; i++ {
		value[i] = float32(arr[i])
	}
	return changed
}
