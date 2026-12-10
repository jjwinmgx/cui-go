package cuigo

/*
#include <stdlib.h>
#include "cui.h"
#include "shim.h"
extern void cuigoGoEvent(int node_index, int event_type, int ival, float fval, char *sval);
*/
import "C"

import (
	"errors"
	"os"
	"runtime"
	"unsafe"
)

// Config describes the application window and its initial appearance.
type Config struct {
	Title      string
	Width      int
	Height     int
	MinWidth   int
	MinHeight  int
	Theme      Theme
	Accent     Accent
	Font       string // custom CJK font; empty uses CUIGO_FONT or the system fallback
	Continuous bool   // render every frame even when idle (video, games, live streams)
}

// App owns the native CUI window.
type App struct {
	p *C.CuigoApp
}

// New creates a window. It fails only if the platform backend cannot create
// the native window.
func New(cfg Config) (*App, error) {
	// AppKit on macOS requires window and main-menu creation to happen on the
	// process's main thread. Go may move the calling goroutine to another OS
	// thread as soon as any goroutine is started, so pin it here (App.Run also
	// pins, but New happens before that and can already touch AppKit).
	runtime.LockOSThread()
	if cfg.Title == "" {
		cfg.Title = "CUI Go"
	}
	if cfg.Width <= 0 {
		cfg.Width = 1100
	}
	if cfg.Height <= 0 {
		cfg.Height = 760
	}
	if cfg.MinWidth <= 0 {
		cfg.MinWidth = 640
	}
	if cfg.MinHeight <= 0 {
		cfg.MinHeight = 480
	}

	cont := C.int(0)
	if cfg.Continuous {
		cont = 1
	}
	title := C.CString(cfg.Title)
	p := C.cuigo_app_create(title, C.int(cfg.Width), C.int(cfg.Height),
		C.int(cfg.MinWidth), C.int(cfg.MinHeight), C.int(cfg.Theme), C.int(cfg.Accent), cont)
	C.free(unsafe.Pointer(title))
	if p == nil {
		return nil, errors.New("cuigo: cannot create application window")
	}

	font := cfg.Font
	if font == "" {
		font = os.Getenv("CUIGO_FONT")
	}
	if font == "" {
		font = os.Getenv("CUI_DEMO_CJK_FONT")
	}
	fontPath := C.CString(font)
	C.cuigo_app_init_zh(p, fontPath)
	C.free(unsafe.Pointer(fontPath))

	C.cuigo_app_set_event_handler(p, C.CuigoEventFn(C.cuigoGoEvent))
	return &App{p: p}, nil
}

// Run drives the event loop. The callback builds one frame's UI; callbacks
// passed through OnClick / OnChange / OnText fire while the frame is replayed.
func (a *App) Run(frame func(*UI)) {
	if a == nil || a.p == nil {
		return
	}
	// AppKit on macOS requires the event loop to stay on one OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer a.Close()
	// CUI paints during the next cui_app_frame call, and a few widgets keep
	// pointers into the tree until then. Keep the previous tree alive for one
	// extra frame before freeing it.
	var previous *C.CuigoTree
	defer func() {
		if previous != nil {
			C.cuigo_tree_free(previous)
		}
	}()
	for {
		ui := newUI(a)
		currentUI = ui
		if frame != nil {
			frame(ui)
		}
		alive := C.cuigo_app_frame(a.p, ui.tree.p)
		currentUI = nil
		if previous != nil {
			C.cuigo_tree_free(previous)
		}
		previous = ui.tree.p
		if !alive {
			return
		}
	}
}

// RunDirect drives the event loop using direct cgo bindings. The callback
// receives a Ctx bound to the live CUI context for this frame. Widgets are
// immediate-mode: call them every frame. This is the low-level API that
// exposes every CUI widget; prefer Run with UI for the retained builder.
func (a *App) RunDirect(frame func(*Ctx)) {
	if a == nil || a.p == nil {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer a.Close()
	defer releaseDeferredScratch()
	for {
		h := C.cuigo_direct_begin(a.p)
		if h == nil {
			return
		}
		// begin paints the previous frame; its widget strings are free now.
		releaseDeferredScratch()
		ctx := &Ctx{ui: (*C.cui_ctx)(h)}
		if frame != nil {
			frame(ctx)
		}
	}
}

// RequestRedraw asks CUI for one more frame. CUI is event-driven: when no
// input arrives it sleeps, so anything driven by a background goroutine
// (network streams, video, RDP bitmaps) must call this from its frame
// callback whenever it wants to keep receiving frames. Calling it every
// frame while a stream is live effectively yields continuous rendering
// without paying for it while the app is idle.
func (a *App) RequestRedraw() {
	if a != nil && a.p != nil {
		C.cuigo_app_request_redraw(a.p)
	}
}

// SetTheme changes the palette. It takes effect on the next frame.
func (a *App) SetTheme(t Theme) {
	if a != nil && a.p != nil {
		C.cuigo_app_set_theme(a.p, C.int(t))
	}
}

// SetAccent changes the accent color. It takes effect on the next frame.
func (a *App) SetAccent(accent Accent) {
	if a != nil && a.p != nil {
		C.cuigo_app_set_accent(a.p, C.int(accent))
	}
}

// Quit asks the event loop to stop after the current frame (cui_app_quit).
func (a *App) Quit() {
	if r := a.raw(); r != nil {
		C.cui_app_quit(r)
	}
}

// Close destroys the native window. It is safe to call more than once.
func (a *App) Close() {
	if a != nil && a.p != nil {
		C.cuigo_app_destroy(a.p)
		a.p = nil
	}
}
