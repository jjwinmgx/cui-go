package cuigo

// Application, context, renderer and file-system bindings: the cui_app_*,
// cui_create/destroy, cui_begin_frame/end_frame, cui_get_draw_data,
// cui_dispatch_input, cui_fs_list and cui_sw_*/cui_gl_*/cui_gpu_* entry points.
// App and RunDirect wrap these for normal use; the raw forms exist so the Go
// package mirrors cui.h completely and so headless tests can drive CUI without
// a native window.

/*
#include <stdlib.h>
#include <string.h>
#include "cui.h"
#include "shim.h"
*/
import "C"

import (
	"sync"
	"unsafe"
)

// ---------------------------------------------------------------- window state

// WindowState is how the native window is shown.
type WindowState int

// Window states, matching cui_window_state.
const (
	WindowNormal WindowState = 0
	WindowMaximized WindowState = 1
	WindowMinimized WindowState = 2
)

// WindowPlacement is the window's normal size and place, for restoring it
// later.
type WindowPlacement struct {
	X, Y, Width, Height int
	State               WindowState
	HasPosition         bool
}

// RendererKind selects the drawing backend of an app.
type RendererKind int

// Renderer kinds, matching cui_renderer_kind.
const (
	RendererAuto RendererKind = 0
	RendererOpenGL RendererKind = 1
	RendererSoftware RendererKind = 2
	RendererGPU RendererKind = 3
)

// FileDialogKind selects what a native file dialog picks.
type FileDialogKind int

// File dialog kinds, matching cui_file_dialog_kind.
const (
	FileDialogOpen FileDialogKind = 0
	FileDialogSave FileDialogKind = 1
	FileDialogFolder FileDialogKind = 2
)

// AppDesc describes a window created by the raw cui_app_create binding. It
// mirrors cui_app_desc.
type AppDesc struct {
	Title      string
	Width      int
	Height     int
	MinWidth   int
	MinHeight  int
	FixedSize  bool
	Continuous bool
	NoVSync    bool
	Hidden     bool
	Renderer   RendererKind
	Theme      Theme
	Accent     Accent
	FollowSystemTheme bool
	AppID      string
	Placement  *WindowPlacement
}

func (d AppDesc) toC(s *scratch) C.cui_app_desc {
	var c C.cui_app_desc
	c.title = s.s(d.Title)
	c.width = C.int(d.Width)
	c.height = C.int(d.Height)
	c.min_width = C.int(d.MinWidth)
	c.min_height = C.int(d.MinHeight)
	c.fixed_size = C._Bool(d.FixedSize)
	c.continuous = C._Bool(d.Continuous)
	c.no_vsync = C._Bool(d.NoVSync)
	c.hidden = C._Bool(d.Hidden)
	c.renderer = C.cui_renderer_kind(d.Renderer)
	c.theme = C.cui_theme_mode(d.Theme)
	c.accent = C.cui_accent(d.Accent)
	c.follow_system_theme = C._Bool(d.FollowSystemTheme)
	if d.AppID != "" {
		c.app_id = s.s(d.AppID)
	}
	if d.Placement != nil {
		p := allocSlice[C.cui_window_placement](s, 1)
		p[0] = d.Placement.toC()
		c.placement = (*C.cui_window_placement)(&p[0])
	}
	return c
}

func (p WindowPlacement) toC() C.cui_window_placement {
	return C.cui_window_placement{
		x: C.int(p.X), y: C.int(p.Y), width: C.int(p.Width), height: C.int(p.Height),
		state: C.cui_window_state(p.State), has_position: C._Bool(p.HasPosition),
	}
}

func fromCWindowPlacement(c C.cui_window_placement) WindowPlacement {
	return WindowPlacement{
		X: int(c.x), Y: int(c.y), Width: int(c.width), Height: int(c.height),
		State: WindowState(c.state), HasPosition: bool(c.has_position),
	}
}

// raw is the underlying cui_app of an App.
func (a *App) raw() *C.cui_app {
	if a == nil || a.p == nil {
		return nil
	}
	return (*C.cui_app)(C.cuigo_app_raw(a.p))
}

// SetTitle changes the window title (cui_app_set_title).
func (a *App) SetTitle(title string) {
	if r := a.raw(); r != nil {
		ct := C.CString(title)
		defer C.free(unsafe.Pointer(ct))
		C.cui_app_set_title(r, ct)
	}
}

// SetSize resizes the window in logical points (cui_app_set_size).
func (a *App) SetSize(width, height int) {
	if r := a.raw(); r != nil {
		C.cui_app_set_size(r, C.int(width), C.int(height))
	}
}

// SetPosition moves the window's content corner to desktop coordinates
// (cui_app_set_position).
func (a *App) SetPosition(x, y int) {
	if r := a.raw(); r != nil {
		C.cui_app_set_position(r, C.int(x), C.int(y))
	}
}

// Minimize minimizes the window (cui_app_minimize).
func (a *App) Minimize() {
	if r := a.raw(); r != nil {
		C.cui_app_minimize(r)
	}
}

// Maximize maximizes the window (cui_app_maximize).
func (a *App) Maximize() {
	if r := a.raw(); r != nil {
		C.cui_app_maximize(r)
	}
}

// Restore undoes a maximize or minimize (cui_app_restore).
func (a *App) Restore() {
	if r := a.raw(); r != nil {
		C.cui_app_restore(r)
	}
}

// WindowState is how the window is shown now (cui_app_window_state).
func (a *App) WindowState() WindowState {
	if r := a.raw(); r != nil {
		return WindowState(C.cui_app_window_state(r))
	}
	return WindowNormal
}

// Size is the window size in logical points (cui_app_size).
func (a *App) Size() (int, int) {
	if r := a.raw(); r != nil {
		v := C.cui_app_size(r)
		return int(v.x), int(v.y)
	}
	return 0, 0
}

// Placement reports the window's normal size and place (cui_app_placement).
func (a *App) Placement() (WindowPlacement, bool) {
	r := a.raw()
	if r == nil {
		return WindowPlacement{}, false
	}
	var p C.cui_window_placement
	ok := bool(C.cui_app_placement(r, &p))
	return fromCWindowPlacement(p), ok
}

// FollowSystemTheme starts or stops following the OS light/dark setting
// (cui_app_follow_system_theme).
func (a *App) FollowSystemTheme(follow bool) {
	if r := a.raw(); r != nil {
		C.cui_app_follow_system_theme(r, C._Bool(follow))
	}
}

// IsSoftware reports whether the software renderer is drawing
// (cui_app_is_software).
func (a *App) IsSoftware() bool {
	if r := a.raw(); r != nil {
		return bool(C.cui_app_is_software(r))
	}
	return false
}

// Backend is the name of the active platform backend: "win32", "cocoa", "x11",
// "sdl2" or "glfw" (cui_app_backend).
func (a *App) Backend() string {
	if r := a.raw(); r != nil {
		return C.GoString(C.cui_app_backend(r))
	}
	return ""
}

// NativeWindow is the platform window handle (cui_app_native_window).
func (a *App) NativeWindow() unsafe.Pointer {
	if r := a.raw(); r != nil {
		return C.cui_app_native_window(r)
	}
	return nil
}

// Screenshot renders the whole UI into an RGBA buffer (cui_app_screenshot).
func (a *App) Screenshot(width, height int) ([]byte, bool) {
	r := a.raw()
	if r == nil || width <= 0 || height <= 0 {
		return nil, false
	}
	buf := make([]byte, width*height*4)
	ok := bool(C.cui_app_screenshot(r, unsafe.Pointer(&buf[0]), C.int(width), C.int(height)))
	return buf, ok
}

// UICtx is the CUI context of the app (cui_app_ui).
func (a *App) UICtx() *Ctx {
	if r := a.raw(); r != nil {
		if ui := C.cui_app_ui(r); ui != nil {
			return &Ctx{ui: ui}
		}
	}
	return nil
}

// FileDialog opens a native file dialog (cui_app_file_dialog) and returns the
// chosen path.
func (a *App) FileDialog(kind FileDialogKind, title, filterName, filter, defaultName string) (string, bool) {
	r := a.raw()
	if r == nil {
		return "", false
	}
	d := newScratch()
	defer d.free()
	var o C.cui_file_dialog_opts
	o.kind = C.cui_file_dialog_kind(kind)
	if title != "" {
		o.title = d.s(title)
	}
	if filterName != "" {
		o.filter_name = d.s(filterName)
	}
	if filter != "" {
		o.filter = d.s(filter)
	}
	if defaultName != "" {
		o.default_name = d.s(defaultName)
	}
	const cap = 4096
	out := allocSlice[C.char](d, cap)
	ok := bool(C.cui_app_file_dialog(r, &o, &out[0], C.size_t(cap)))
	return readCString(&out[0]), ok
}

// OpenURL opens a URL or file with the system default handler
// (cui_app_open_url).
func OpenURL(url string) bool {
	cu := C.CString(url)
	defer C.free(unsafe.Pointer(cu))
	return bool(C.cui_app_open_url(cu))
}

// ---------------------------------------------------------------- raw app

// RawApp is a window created through cui_app_create, driven frame by frame.
// App and Run/RunDirect are the Go-native equivalents; RawApp exists for
// embedding CUI in a loop the host already owns.
type RawApp struct {
	p *C.cui_app
}

// NewRawApp creates a window from a cui_app_desc (cui_app_create).
func NewRawApp(desc AppDesc) *RawApp {
	d := newScratch()
	defer d.free()
	c := desc.toC(d)
	p := C.cui_app_create(&c)
	if p == nil {
		return nil
	}
	return &RawApp{p: p}
}

// Destroy closes the window (cui_app_destroy).
func (r *RawApp) Destroy() {
	if r != nil && r.p != nil {
		C.cui_app_destroy(r.p)
		r.p = nil
	}
}

// Frame presents the previous frame and begins the next one; it returns false
// once the window is closed (cui_app_frame).
func (r *RawApp) Frame() bool {
	if r == nil || r.p == nil {
		return false
	}
	return bool(C.cui_app_frame(r.p))
}

// UI is the context to build the current frame with (cui_app_ui).
func (r *RawApp) UI() *Ctx {
	if r == nil || r.p == nil {
		return nil
	}
	if ui := C.cui_app_ui(r.p); ui != nil {
		return &Ctx{ui: ui}
	}
	return nil
}

// RunRawApp creates a window, calls frame for each frame and destroys it
// (cui_app_run). It returns the exit code.
func RunRawApp(desc AppDesc, frame func(*Ctx)) int {
	d := newScratch()
	defer d.free()
	c := desc.toC(d)
	h := 0
	if frame != nil {
		rawFrameMu.Lock()
		rawFrameNext++
		h = rawFrameNext
		rawFrameByHandle[h] = frame
		rawFrameMu.Unlock()
		defer func() {
			rawFrameMu.Lock()
			delete(rawFrameByHandle, h)
			rawFrameMu.Unlock()
		}()
	}
	return int(C.cuigo_raw_run(&c, C.int(h)))
}

// ---------------------------------------------------------------- context

// Offscreen is a CUI context without a window: it lays out and produces draw
// data, so tests and servers can render with a software renderer
// (cui_create/cui_destroy).
type Offscreen struct {
	ui *C.cui_ctx
}

// NewOffscreen creates a standalone context (cui_create). Install a renderer
// with SetRendererIface to draw.
func NewOffscreen(theme Theme, accent Accent) *Offscreen {
	desc := C.cui_ctx_desc{}
	desc.theme = C.cui_theme_mode(theme)
	desc.accent = C.cui_accent(accent)
	ui := C.cui_create(&desc)
	if ui == nil {
		return nil
	}
	return &Offscreen{ui: ui}
}

// SetRenderer installs a renderer interface, for example
// sw.Iface() (cui_set_renderer).
func (o *Offscreen) SetRenderer(iface unsafe.Pointer) {
	if o != nil && o.ui != nil && iface != nil {
		C.cui_set_renderer(o.ui, (*C.cui_renderer_iface)(iface))
	}
}

// SetPlatform installs a platform interface (cui_set_platform).
func (o *Offscreen) SetPlatform(iface unsafe.Pointer) {
	if o != nil && o.ui != nil && iface != nil {
		C.cui_set_platform(o.ui, (*C.cui_platform_iface)(iface))
	}
}

// BeginFrame starts a frame (cui_begin_frame).
func (o *Offscreen) BeginFrame(dt float32) {
	if o != nil && o.ui != nil {
		C.cui_begin_frame(o.ui, C.float(dt))
	}
}

// EndFrame finishes the frame and produces draw data (cui_end_frame).
func (o *Offscreen) EndFrame() {
	if o != nil && o.ui != nil {
		C.cui_end_frame(o.ui)
	}
}

// Ctx is the context to draw with.
func (o *Offscreen) Ctx() *Ctx {
	if o == nil || o.ui == nil {
		return nil
	}
	return &Ctx{ui: o.ui}
}

// DrawData is the vertex list produced by EndFrame (cui_get_draw_data).
func (o *Offscreen) DrawData() unsafe.Pointer {
	if o == nil || o.ui == nil {
		return nil
	}
	return unsafe.Pointer(C.cui_get_draw_data(o.ui))
}

// Destroy frees the context (cui_destroy).
func (o *Offscreen) Destroy() {
	if o != nil && o.ui != nil {
		C.cui_destroy(o.ui)
		o.ui = nil
	}
}

// BeginFrame starts a frame on a raw context (cui_begin_frame).
func (c *Ctx) BeginFrame(dt float32) {
	if c != nil && c.ui != nil {
		C.cui_begin_frame(c.ui, C.float(dt))
	}
}

// EndFrame finishes a frame on a raw context (cui_end_frame).
func (c *Ctx) EndFrame() {
	if c != nil && c.ui != nil {
		C.cui_end_frame(c.ui)
	}
}

// DrawData is the vertex list of the last finished frame
// (cui_get_draw_data).
func (c *Ctx) DrawData() unsafe.Pointer {
	if c == nil || c.ui == nil {
		return nil
	}
	return unsafe.Pointer(C.cui_get_draw_data(c.ui))
}

// ---------------------------------------------------------------- input route

var (
	routeMu       sync.Mutex
	routeByHandle = map[int]func(*Ctx, InputEvent) bool{}
	routeNext     int
)

// DispatchInput routes an input event through a Go handler, without letting
// CUI's legacy aggregation see it first (cui_dispatch_input). Returning true
// marks the event handled.
func (c *Ctx) DispatchInput(e InputEvent, route func(*Ctx, InputEvent) bool) {
	if c == nil || c.ui == nil {
		return
	}
	var ce C.cui_input_event
	ce.kind = C.cui_input_event_kind(e.Kind)
	ce.position = C.cui_vec2{x: C.float(e.X), y: C.float(e.Y)}
	ce.delta = C.cui_vec2{x: C.float(e.DX), y: C.float(e.DY)}
	ce.button = C.cui_mouse_button(e.Button)
	ce.key = C.cui_key(e.Key)
	ce.mods = C.int(e.Mods)
	ce.down = C._Bool(e.Down)
	ce.focused = C._Bool(e.Focused)
	h := -1
	if route != nil {
		cs := C.CString(e.Text)
		defer C.free(unsafe.Pointer(cs))
		ce.text = cs
		routeMu.Lock()
		routeNext++
		h = routeNext
		routeByHandle[h] = route
		routeMu.Unlock()
		defer func() {
			routeMu.Lock()
			delete(routeByHandle, h)
			routeMu.Unlock()
		}()
	}
	C.cuigo_dispatch_input(c.ui, &ce, C.int(h))
}

// ---------------------------------------------------------------- software renderer

// SoftRenderer is CUI's CPU rasteriser (cui_sw_*). It draws draw data into a
// plain RGBA or BGRA buffer, which is what headless rendering and tests use.
type SoftRenderer struct {
	p *C.cui_sw_renderer
}

// NewSoftRenderer creates a software renderer (cui_sw_create).
func NewSoftRenderer() *SoftRenderer {
	p := C.cui_sw_create()
	if p == nil {
		return nil
	}
	return &SoftRenderer{p: p}
}

// SetIncremental restricts painting to damaged regions (cui_sw_set_incremental).
func (r *SoftRenderer) SetIncremental(on bool) {
	if r != nil && r.p != nil {
		C.cui_sw_set_incremental(r.p, C._Bool(on))
	}
}

// SetThreads sets the worker thread count; 0 picks one per core
// (cui_sw_set_threads).
func (r *SoftRenderer) SetThreads(n int) {
	if r != nil && r.p != nil {
		C.cui_sw_set_threads(r.p, C.int(n))
	}
}

// Render paints draw data into pixels (cui_sw_render). bgra selects the byte
// order of the destination buffer.
func (r *SoftRenderer) Render(dd unsafe.Pointer, pixels []byte, width, height, stride int, bgra bool) {
	if r == nil || r.p == nil || dd == nil || width <= 0 || height <= 0 || len(pixels) == 0 {
		return
	}
	if stride <= 0 {
		stride = width * 4
	}
	format := C.cui_sw_format(C.CUI_SW_RGBA)
	if bgra {
		format = C.cui_sw_format(C.CUI_SW_BGRA)
	}
	C.cui_sw_render(r.p, (*C.cui_draw_data)(dd), unsafe.Pointer(&pixels[0]),
		C.int(width), C.int(height), C.int(stride), format)
}

// LastDamage is the region painted by the last incremental render
// (cui_sw_last_damage).
func (r *SoftRenderer) LastDamage() (Rect, bool) {
	if r == nil || r.p == nil {
		return Rect{}, false
	}
	var x, y, w, h C.int
	ok := bool(C.cui_sw_last_damage(r.p, &x, &y, &w, &h))
	return Rect{X: float32(x), Y: float32(y), W: float32(w), H: float32(h)}, ok
}

// Iface is the renderer interface, for Offscreen.SetRenderer
// (cui_sw_iface).
func (r *SoftRenderer) Iface() unsafe.Pointer {
	if r == nil || r.p == nil {
		return nil
	}
	return C.cuigo_sw_iface_ptr(unsafe.Pointer(r.p))
}

// Destroy frees the renderer (cui_sw_destroy).
func (r *SoftRenderer) Destroy() {
	if r != nil && r.p != nil {
		C.cui_sw_destroy(r.p)
		r.p = nil
	}
}

// ---------------------------------------------------------------- GL renderer

// GLRenderer is CUI's OpenGL renderer (cui_gl_*).
type GLRenderer struct {
	p *C.cui_gl_renderer
}

// GLRendererFromHandle wraps an existing renderer pointer.
func GLRendererFromHandle(p unsafe.Pointer) *GLRenderer {
	if p == nil {
		return nil
	}
	return &GLRenderer{p: (*C.cui_gl_renderer)(p)}
}

// Render draws draw data with GL (cui_gl_render).
func (r *GLRenderer) Render(dd unsafe.Pointer, clear bool) {
	if r != nil && r.p != nil && dd != nil {
		C.cui_gl_render(r.p, (*C.cui_draw_data)(dd), C._Bool(clear))
	}
}

// IsSoftware reports whether the GL renderer is the CPU fallback
// (cui_gl_is_software).
func (r *GLRenderer) IsSoftware() bool {
	if r != nil && r.p != nil {
		return bool(C.cui_gl_is_software(r.p))
	}
	return false
}

// ReadPixels reads the framebuffer into an RGBA buffer (cui_gl_read_pixels).
func (r *GLRenderer) ReadPixels(width, height int, rgba []byte) {
	if r != nil && r.p != nil && width > 0 && height > 0 && len(rgba) >= width*height*4 {
		C.cui_gl_read_pixels(r.p, C.int(width), C.int(height), unsafe.Pointer(&rgba[0]))
	}
}

// Iface is the renderer interface (cui_gl_iface).
func (r *GLRenderer) Iface() unsafe.Pointer {
	if r == nil || r.p == nil {
		return nil
	}
	return C.cuigo_gl_iface_ptr(unsafe.Pointer(r.p))
}

// Destroy frees the renderer (cui_gl_destroy).
func (r *GLRenderer) Destroy() {
	if r != nil && r.p != nil {
		C.cui_gl_destroy(r.p)
		r.p = nil
	}
}

// ---------------------------------------------------------------- filesystem

// FileEntry is one row of a directory listing.
type FileEntry struct {
	Name     string
	Dir      bool
	Size     uint64
	Modified int64
}

// ListDir lists a folder, folders first (cui_fs_list).
func ListDir(path string, hidden bool) ([]FileEntry, bool) {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	const cap = 4096
	const namesCap = 1 << 16
	d := newScratch()
	defer d.free()
	out := allocSlice[C.cui_file_entry](d, cap)
	names := allocSlice[C.char](d, namesCap)
	n := int(C.cui_fs_list(nil, cp, &out[0], C.int(cap), &names[0], C.size_t(namesCap),
		C._Bool(hidden)))
	if n < 0 {
		return nil, false
	}
	res := make([]FileEntry, 0, n)
	for i := 0; i < n; i++ {
		res = append(res, FileEntry{
			Name: readCString(out[i].name), Dir: bool(out[i].dir),
			Size: uint64(out[i].size), Modified: int64(out[i].modified),
		})
	}
	return res, true
}