package cuigo

// The printf-style appenders of the log console and the terminal. CUI's
// cui_log_append / cui_log_appendv / cui_terminal_printf are variadic C
// functions, which cgo cannot call directly; shim.c forwards the text Go
// formatted as a single "%s" argument.

/*
#include <stdlib.h>
#include "cui.h"
#include "shim.h"
*/
import "C"

import "unsafe"

// Appendf appends one line built with a printf-style format
// (cui_log_append).
func (b *LogBuffer) Appendf(level LogLevel, format string, args ...any) {
	if b == nil {
		return
	}
	cs := C.CString(sprintf(format, args...))
	defer C.free(unsafe.Pointer(cs))
	C.cuigo_log_append(&b.buf, C.int(level), cs)
}

// Appendvf is Appendf through the va_list form of the C API
// (cui_log_appendv), kept so the binding surface matches cui.h.
func (b *LogBuffer) Appendvf(level LogLevel, format string, args ...any) {
	if b == nil {
		return
	}
	cs := C.CString(sprintf(format, args...))
	defer C.free(unsafe.Pointer(cs))
	C.cuigo_log_appendv(&b.buf, C.int(level), cs)
}

// Printf appends formatted program output to the terminal
// (cui_terminal_printf).
func (t *TerminalBuffer) Printf(format string, args ...any) {
	if t == nil {
		return
	}
	cs := C.CString(sprintf(format, args...))
	defer C.free(unsafe.Pointer(cs))
	C.cuigo_terminal_printf(&t.t, cs)
}