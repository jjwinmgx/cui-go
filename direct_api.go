package cuigo

// This file completes the low-level binding surface: the frame/state, text,
// font, image, clipboard, input-query and pure data helpers of CUI that the
// immediate-mode widget wrappers (direct_widgets.go and friends) build on.
// Everything here is a thin, literal wrapper around the matching CUI_API
// function so the Go package mirrors cui.h one to one.

/*
#include <stdlib.h>
#include <string.h>
#include "cui.h"
#include "shim.h"
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// ---------------------------------------------------------------- color math

// Alpha returns c with its alpha multiplied by multiplier (cui_alpha).
func Alpha(c Color, multiplier float32) Color {
	return fromCColor(C.cui_alpha(c.toC(), C.float(multiplier)))
}

// Mix blends a and b by t (0 = a, 1 = b) (cui_mix).
func Mix(a, b Color, t float32) Color {
	return fromCColor(C.cui_mix(a.toC(), b.toC(), C.float(t)))
}

// OKLCH builds a color from lightness (0..1), chroma, hue in degrees and alpha
// (0..1) (cui_oklch).
func OKLCH(l, chroma, hueDegrees, alpha float32) Color {
	return fromCColor(C.cui_oklch(C.float(l), C.float(chroma), C.float(hueDegrees), C.float(alpha)))
}

// AccentName is the English name of an accent color (cui_accent_name).
func AccentName(a Accent) string {
	return C.GoString(C.cui_accent_name(C.cui_accent(a)))
}

// GradientAt samples a gradient at t (0..1) (cui_gradient_eval).
func GradientAt(stops []CuiGradientStop, t float32) Color {
	if len(stops) == 0 {
		return Color{}
	}
	d := newScratch()
	defer d.free()
	a := allocSlice[C.cui_gradient_stop](d, len(stops))
	for i := range a {
		a[i] = stops[i].toC(d)
	}
	return fromCColor(C.cui_gradient_eval(&a[0], C.int(len(a)), C.float(t)))
}

// CurveAt evaluates a bezier curve at x (cui_curve_eval).
func CurveAt(keys []CuiCurveKey, x float32) float32 {
	if len(keys) == 0 {
		return 0
	}
	d := newScratch()
	defer d.free()
	a := allocSlice[C.cui_curve_key](d, len(keys))
	for i := range a {
		a[i] = keys[i].toC(d)
	}
	return float32(C.cui_curve_eval(&a[0], C.int(len(a)), C.float(x)))
}

// ---------------------------------------------------------------- dates

// DateToDays converts a date to days since the epoch (cui_date_to_days).
func DateToDays(d Date) int {
	return int(C.cui_date_to_days(d.toC()))
}

// DateFromDays converts days since the epoch to a date (cui_date_from_days).
func DateFromDays(days int) Date {
	return fromCDate(C.cui_date_from_days(C.int(days)))
}

// Today is the local date of the day (cui_date_today).
func Today() Date {
	return fromCDate(C.cui_date_today())
}

// ---------------------------------------------------------------- strings

// KeyName is the printable name of a key ("Enter", "F5", ...) (cui_key_name).
func KeyName(k Key) string {
	return C.GoString(C.cui_key_name(C.cui_key(k)))
}

// PathHasExtension reports whether path ends with one of the accept patterns
// ("*.png;*.jpg") (cui_path_has_extension).
func PathHasExtension(path, accept string) bool {
	cp := C.CString(path)
	ca := C.CString(accept)
	defer C.free(unsafe.Pointer(cp))
	defer C.free(unsafe.Pointer(ca))
	return bool(C.cui_path_has_extension(cp, ca))
}

// HTTPMethodName is the name of an HTTP method number (cui_http_method_name).
func HTTPMethodName(method int) string {
	return C.GoString(C.cui_http_method_name(C.int(method)))
}

// HTTPReason is the reason phrase of an HTTP status code (cui_http_reason).
func HTTPReason(status int) string {
	return C.GoString(C.cui_http_reason(C.int(status)))
}

// ---------------------------------------------------------------- URL params

// URLParams parses the query string of url into key/value pairs
// (cui_url_params).
func URLParams(url string) []CuiKvPair {
	cu := C.CString(url)
	defer C.free(unsafe.Pointer(cu))
	const cap = 64
	d := newScratch()
	defer d.free()
	buf := allocSlice[C.cui_kv_pair](d, cap)
	if len(buf) == 0 {
		return nil
	}
	n := int(C.cui_url_params(cu, &buf[0], C.int(cap)))
	if n <= 0 {
		return nil
	}
	out := make([]CuiKvPair, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, fromC_cui_kv_pair(buf[i]))
	}
	return out
}

// URLSetParams rewrites the query string of url with pairs, keeping the rest
// of the URL (cui_url_set_params).
func URLSetParams(url string, pairs []CuiKvPair) (string, bool) {
	if len(url) == 0 {
		return url, false
	}
	cap := len(url) + 512
	for _, p := range pairs {
		cap += len(p.Key) + len(p.Value) + 4
	}
	d := newScratch()
	defer d.free()
	buf := allocSlice[C.char](d, cap)
	n := copy(unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), cap), url)
	if n >= cap {
		return url, false
	}
	buf[n] = 0
	var a1 *C.cui_kv_pair
	if len(pairs) > 0 {
		s := allocSlice[C.cui_kv_pair](d, len(pairs))
		for i := range s {
			s[i] = pairs[i].toC(d)
		}
		a1 = &s[0]
	}
	ok := bool(C.cui_url_set_params(&buf[0], C.size_t(cap), a1, C.int(len(pairs))))
	return readCString(&buf[0]), ok
}

// ---------------------------------------------------------------- regexes

// RegexMatch is one regex match with its capture groups.
type RegexMatch struct {
	Start  int
	End    int
	Groups int
	GroupStart [10]int
	GroupEnd   [10]int
	GroupName  [10]string
}

var regexFlags = struct {
	IgnoreCase int
	MultiLine  int
	DotAll     int
}{
	IgnoreCase: int(C.CUI_REGEX_ICASE),
	MultiLine:  int(C.CUI_REGEX_MULTILINE),
	DotAll:     int(C.CUI_REGEX_DOTALL),
}

// RegexFlags exposes CUI's regex compile flags.
func RegexFlags() (ignoreCase, multiline, dotall int) {
	return regexFlags.IgnoreCase, regexFlags.MultiLine, regexFlags.DotAll
}

// RegexSearch searches text from byte offset from (cui_regex_search). ok
// reports whether text contains a match; errText is set when the pattern does
// not compile.
func RegexSearch(pattern string, flags int, text string, from int) (m RegexMatch, ok bool, errText string) {
	cp := C.CString(pattern)
	defer C.free(unsafe.Pointer(cp))
	var buf []byte
	if len(text) > 0 {
		buf = []byte(text)
	}
	var data *C.char
	if len(buf) > 0 {
		data = (*C.char)(unsafe.Pointer(&buf[0]))
	}
	var cm C.cui_regex_match
	var err *C.char
	r := int(C.cui_regex_search(cp, C.int(flags), data, C.int(len(buf)), C.int(from), &cm, &err))
	if r < 0 {
		return RegexMatch{}, false, readCString(err)
	}
	if r == 0 {
		return RegexMatch{}, false, ""
	}
	out := RegexMatch{Start: int(cm.start), End: int(cm.end), Groups: int(cm.groups)}
	for i := 0; i < len(out.GroupStart) && i < int(cm.groups); i++ {
		out.GroupStart[i] = int(cm.group_start[i])
		out.GroupEnd[i] = int(cm.group_end[i])
		out.GroupName[i] = C.GoString(&cm.group_name[i][0])
	}
	return out, true, ""
}

// ---------------------------------------------------------------- cron

// CronNext returns the first time after the given Unix second that matches the
// five-field cron expression, in the given UTC offset in minutes
// (cui_cron_next).
func CronNext(cron string, after int64, utcOffset int) (int64, bool) {
	cc := C.CString(cron)
	defer C.free(unsafe.Pointer(cc))
	var next C.int64_t
	ok := bool(C.cui_cron_next(cc, C.int64_t(after), C.int(utcOffset), &next))
	return int64(next), ok
}

// ---------------------------------------------------------------- diffs

// DiffHunk is one changed region of a line diff.
type DiffHunk struct {
	OldStart, OldCount, NewStart, NewCount int
}

// DiffStats summarises a line diff.
type DiffStats struct {
	Added, Removed, Hunks int
	OldLines, NewLines    int
	Approximate           bool
}

// DiffRange is a byte range inside a line.
type DiffRange struct{ Start, Length int }

// DiffCompute diffs two texts line by line (cui_diff_compute). It returns the
// changed hunks (up to cap) and the statistics.
func DiffCompute(oldText, newText string, flags, cap int) ([]DiffHunk, DiffStats) {
	if cap <= 0 {
		cap = 256
	}
	d := newScratch()
	defer d.free()
	var op, np *C.char
	if len(oldText) > 0 {
		op = d.s(oldText)
	}
	if len(newText) > 0 {
		np = d.s(newText)
	}
	hunks := allocSlice[C.cui_diff_hunk](d, cap)
	var stats C.cui_diff_stats
	n := int(C.cui_diff_compute(op, C.size_t(len(oldText)), np, C.size_t(len(newText)),
		C.uint(flags), &hunks[0], C.int(cap), &stats))
	out := make([]DiffHunk, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, DiffHunk{
			OldStart: int(hunks[i].old_start), OldCount: int(hunks[i].old_count),
			NewStart: int(hunks[i].new_start), NewCount: int(hunks[i].new_count),
		})
	}
	return out, DiffStats{
		Added: int(stats.added), Removed: int(stats.removed), Hunks: int(stats.hunks),
		OldLines: int(stats.old_lines), NewLines: int(stats.new_lines),
		Approximate: bool(stats.approximate),
	}
}

// DiffWords finds the word-level changes between two lines (cui_diff_words).
func DiffWords(oldLine, newLine string, cap int) ([]DiffRange, []DiffRange, bool) {
	if cap <= 0 {
		cap = 256
	}
	d := newScratch()
	defer d.free()
	var op, np *C.char
	if len(oldLine) > 0 {
		op = d.s(oldLine)
	}
	if len(newLine) > 0 {
		np = d.s(newLine)
	}
	oldR := allocSlice[C.cui_diff_range](d, cap)
	newR := allocSlice[C.cui_diff_range](d, cap)
	var oldN, newN C.int
	ok := bool(C.cui_diff_words(op, C.int(len(oldLine)), np, C.int(len(newLine)),
		&oldR[0], &oldN, &newR[0], &newN, C.int(cap)))
	mk := func(a []C.cui_diff_range, n int) []DiffRange {
		out := make([]DiffRange, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, DiffRange{Start: int(a[i].start), Length: int(a[i].length)})
		}
		return out
	}
	return mk(oldR, int(oldN)), mk(newR, int(newN)), ok
}

// ---------------------------------------------------------------- sorting

// SortFlameSpans sorts spans for painting, parents before children
// (cui_flame_sort).
func SortFlameSpans(spans []CuiFlameSpan) {
	if len(spans) == 0 {
		return
	}
	d := newScratch()
	defer d.free()
	a := allocSlice[C.cui_flame_span](d, len(spans))
	for i := range a {
		a[i] = spans[i].toC(d)
	}
	C.cui_flame_sort(&a[0], C.int(len(a)))
	for i := range spans {
		spans[i] = fromC_cui_flame_span(a[i])
	}
}

// SortTraceSpans sorts trace spans for painting (cui_trace_sort).
func SortTraceSpans(spans []CuiTraceSpan) {
	if len(spans) == 0 {
		return
	}
	d := newScratch()
	defer d.free()
	a := allocSlice[C.cui_trace_span](d, len(spans))
	for i := range a {
		a[i] = spans[i].toC(d)
	}
	C.cui_trace_sort(&a[0], C.int(len(a)))
	for i := range spans {
		spans[i] = fromC_cui_trace_span(a[i])
	}
}

// TreeSort reorders a sibling list with a Go comparator (cui_tree_sort). less
// reports whether node a sorts before node b; children follow their parent.
// It returns the new index of the root, or -1 on error.
func TreeSort(nodes []CuiTreeNode, root int, less func(a, b int) bool) ([]CuiTreeNode, int) {
	if len(nodes) == 0 {
		return nodes, -1
	}
	d := newScratch()
	defer d.free()
	a := allocSlice[C.cui_tree_node](d, len(nodes))
	for i := range a {
		a[i] = nodes[i].toC(d)
	}
	h := registerTreeCmp(less)
	defer unregisterTreeCmp(h)
	r := int(C.cuigo_tree_sort(&a[0], C.int(len(a)), C.int(root), C.int(h)))
	out := make([]CuiTreeNode, len(nodes))
	for i := range a {
		out[i] = fromC_cui_tree_node(a[i])
	}
	return out, r
}

// TreeMove re-parents or reorders nodes (cui_tree_move). where is 0 (before),
// 1 (after) or 2 (inside).
func TreeMove(nodes []CuiTreeNode, root int, move []int, target, where int) ([]CuiTreeNode, int) {
	if len(nodes) == 0 {
		return nodes, -1
	}
	d := newScratch()
	defer d.free()
	a := allocSlice[C.cui_tree_node](d, len(nodes))
	for i := range a {
		a[i] = nodes[i].toC(d)
	}
	var mv *C.int
	if len(move) > 0 {
		ms := allocSlice[C.int](d, len(move))
		for i, v := range move {
			ms[i] = C.int(v)
		}
		mv = &ms[0]
	}
	r := int(C.cui_tree_move(&a[0], C.int(len(nodes)), C.int(root), mv, C.int(len(move)),
		C.int(target), C.int(where)))
	out := make([]CuiTreeNode, len(nodes))
	for i := range a {
		out[i] = fromC_cui_tree_node(a[i])
	}
	return out, r
}

// ---------------------------------------------------------------- audio

// VoiceResample turns level samples into the requested number of display
// columns (cui_voice_resample).
func VoiceResample(levels []float32, columns int) []float32 {
	if len(levels) == 0 || columns <= 0 {
		return nil
	}
	d := newScratch()
	defer d.free()
	src := allocSlice[C.float](d, len(levels))
	for i, v := range levels {
		src[i] = C.float(v)
	}
	out := allocSlice[C.float](d, columns)
	n := int(C.cui_voice_resample(&src[0], C.int(len(levels)), &out[0], C.int(columns)))
	res := make([]float32, 0, n)
	for i := 0; i < n; i++ {
		res = append(res, float32(out[i]))
	}
	return res
}

// ---------------------------------------------------------------- PNG

// WritePNG writes tightly packed RGBA pixels to a PNG file (cui_write_png).
// stride is the byte distance between rows; 0 means width * 4.
func WritePNG(path string, rgba []byte, width, height, stride int) bool {
	if width <= 0 || height <= 0 || len(rgba) == 0 {
		return false
	}
	if stride <= 0 {
		stride = width * 4
	}
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	return bool(C.cui_write_png(cp, unsafe.Pointer(&rgba[0]), C.int(width), C.int(height),
		C.int(stride)))
}

// ---------------------------------------------------------------- markdown

// MarkdownApplyTask flips the task checkbox the markdown result reports and
// returns the new text (cui_markdown_apply_task).
func MarkdownApplyTask(text string, r CuiMarkdownResult) (string, bool) {
	d := newScratch()
	defer d.free()
	buf := allocSlice[C.char](d, len(text)+1)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), len(text)), text)
	buf[len(text)] = 0
	cr := r.toC(d)
	ok := bool(C.cui_markdown_apply_task(&buf[0], &cr))
	return readCString(&buf[0]), ok
}

// ---------------------------------------------------------------- queries

var queryTypes = struct{ Text, Number, Choice, Bool int }{
	Text:   int(C.CUI_QUERY_TEXT),
	Number: int(C.CUI_QUERY_NUMBER),
	Choice: int(C.CUI_QUERY_CHOICE),
	Bool:   int(C.CUI_QUERY_BOOL),
}

// QueryTypes exposes CUI's query field types.
func QueryTypes() (text, number, choice, boolean int) {
	return queryTypes.Text, queryTypes.Number, queryTypes.Choice, queryTypes.Bool
}

// QueryOpName names the operator of a rule (cui_query_op_name).
func QueryOpName(fieldType, op int) string {
	return C.GoString(C.cui_query_op_name(C.cui_query_type(fieldType), C.int(op)))
}

// QueryMatch evaluates a query tree against the values of its fields
// (cui_query_match).
func QueryMatch(fields []CuiQueryField, nodes []CuiQueryNode, values []string) bool {
	d := newScratch()
	defer d.free()
	fs := allocSlice[C.cui_query_field](d, len(fields))
	for i := range fs {
		fs[i] = fields[i].toC(d)
	}
	ns := allocSlice[C.cui_query_node](d, len(nodes))
	for i := range ns {
		ns[i] = nodes[i].toC(d)
	}
	var vals **C.char
	if len(values) > 0 {
		vs := allocSlice[*C.char](d, len(values))
		for i, v := range values {
			vs[i] = d.s(v)
		}
		vals = &vs[0]
	}
	return bool(C.cui_query_match(&fs[0], C.int(len(fs)), &ns[0], C.int(len(ns)), vals))
}

// QueryText renders a query tree as human readable text (cui_query_text).
func QueryText(fields []CuiQueryField, nodes []CuiQueryNode) string {
	const cap = 1024
	d := newScratch()
	defer d.free()
	fs := allocSlice[C.cui_query_field](d, len(fields))
	for i := range fs {
		fs[i] = fields[i].toC(d)
	}
	ns := allocSlice[C.cui_query_node](d, len(nodes))
	for i := range ns {
		ns[i] = nodes[i].toC(d)
	}
	out := allocSlice[C.char](d, cap)
	C.cui_query_text(&fs[0], C.int(len(fs)), &ns[0], C.int(len(ns)), &out[0], C.size_t(cap))
	return readCString(&out[0])
}

// ---------------------------------------------------------------- text

// TextMetrics is the size of a laid-out string.
type TextMetrics struct {
	Width, Height, Ascent, Descent, LineHeight float32
}

// MeasureText lays out text with the given font role and size
// (cui_measure_text).
func (c *Ctx) MeasureText(font Font, size float32, text string) TextMetrics {
	if c == nil || c.ui == nil {
		return TextMetrics{}
	}
	ct := C.CString(text)
	defer C.free(unsafe.Pointer(ct))
	m := C.cui_measure_text(c.ui, C.cui_font(font), C.float(size), ct, C.int(len(text)))
	return TextMetrics{
		Width: float32(m.width), Height: float32(m.height),
		Ascent: float32(m.ascent), Descent: float32(m.descent),
		LineHeight: float32(m.line_height),
	}
}

// Textf draws a text row with a printf-style message (cui_textf). CUI's
// variadic entry point is reached through a "%s" shim, so format verbs are
// expanded in Go.
func (c *Ctx) Textf(format string, args ...any) {
	if c == nil || c.ui == nil {
		return
	}
	s := sprintf(format, args...)
	cs := C.CString(s)
	d := newScratch()
	d.frees = append(d.frees, unsafe.Pointer(cs))
	d.free()
	C.cuigo_textf(c.ui, cs)
}

// TableCellTextf draws a table cell text with a printf-style message
// (cui_table_cell_textf).
func (c *Ctx) TableCellTextf(format string, args ...any) {
	if c == nil || c.ui == nil {
		return
	}
	s := sprintf(format, args...)
	cs := C.CString(s)
	d := newScratch()
	d.frees = append(d.frees, unsafe.Pointer(cs))
	d.free()
	C.cuigo_table_cell_textf(c.ui, cs)
}

// ---------------------------------------------------------------- fonts

// LoadFontFile loads a TrueType/OpenType font from disk (cui_font_load_file).
// It returns -1 on failure.
func (c *Ctx) LoadFontFile(path string) Font {
	if c == nil || c.ui == nil {
		return -1
	}
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	return int(C.cui_font_load_file(c.ui, cp))
}

// LoadFontMemory loads a font from memory (cui_font_load_memory). When copy is
// false the Go slice must stay alive while the font is used.
func (c *Ctx) LoadFontMemory(data []byte, copy_ bool) Font {
	if c == nil || c.ui == nil || len(data) == 0 {
		return -1
	}
	return int(C.cui_font_load_memory(c.ui, unsafe.Pointer(&data[0]), C.size_t(len(data)),
		C._Bool(copy_)))
}

// LoadEmojiFontFile loads a colour emoji font from disk
// (cui_emoji_font_load_file).
func (c *Ctx) LoadEmojiFontFile(path string) bool {
	if c == nil || c.ui == nil {
		return false
	}
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	return bool(C.cui_emoji_font_load_file(c.ui, cp))
}

// LoadEmojiFontMemory loads a colour emoji font from memory
// (cui_emoji_font_load_memory).
func (c *Ctx) LoadEmojiFontMemory(data []byte, copy_ bool) bool {
	if c == nil || c.ui == nil || len(data) == 0 {
		return false
	}
	return bool(C.cui_emoji_font_load_memory(c.ui, unsafe.Pointer(&data[0]),
		C.size_t(len(data)), C._Bool(copy_)))
}

// LoadSystemEmojiFont loads the platform's emoji font
// (cui_emoji_font_load_system).
func (c *Ctx) LoadSystemEmojiFont() bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_emoji_font_load_system(c.ui))
}

// SetFontRole replaces one of the built-in font roles (cui_font_set_role).
func (c *Ctx) SetFontRole(role FontRole, font Font) {
	if c != nil && c.ui != nil {
		C.cui_font_set_role(c.ui, C.cui_font(role), C.cui_font(font))
	}
}

// AddFontFallback makes font fall back to fallback for missing glyphs
// (cui_font_add_fallback).
func (c *Ctx) AddFontFallback(font, fallback Font) {
	if c != nil && c.ui != nil {
		C.cui_font_add_fallback(c.ui, C.cui_font(font), C.cui_font(fallback))
	}
}

// ---------------------------------------------------------------- images

// CImage is a CUI texture handle usable with the image widget.
type CImage = uintptr

// CreateImage uploads RGBA pixels as a texture (cui_image_create). rgba may be
// nil to allocate a blank image.
func (c *Ctx) CreateImage(w, h int, rgba []byte) CImage {
	if c == nil || c.ui == nil || w <= 0 || h <= 0 {
		return 0
	}
	var p unsafe.Pointer
	if len(rgba) >= w*h*4 {
		p = unsafe.Pointer(&rgba[0])
	}
	return CImage(C.cui_image_create(c.ui, C.int(w), C.int(h), p))
}

// LoadImage decodes an image file into a texture (cui_image_load).
func (c *Ctx) LoadImage(path string) (CImage, int, int) {
	if c == nil || c.ui == nil {
		return 0, 0, 0
	}
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	var w, h C.int
	tex := C.cui_image_load(c.ui, cp, &w, &h)
	return CImage(tex), int(w), int(h)
}

// UpdateImage copies a rectangle of RGBA pixels into a texture
// (cui_image_update).
func (c *Ctx) UpdateImage(tex CImage, x, y, w, h int, rgba []byte, stride int) {
	if c == nil || c.ui == nil || tex == 0 || w <= 0 || h <= 0 || len(rgba) == 0 {
		return
	}
	if stride <= 0 {
		stride = w * 4
	}
	C.cui_image_update(c.ui, C.cui_texture(tex), C.int(x), C.int(y), C.int(w), C.int(h),
		unsafe.Pointer(&rgba[0]), C.int(stride))
}

// DestroyImage releases a texture (cui_image_destroy).
func (c *Ctx) DestroyImage(tex CImage) {
	if c != nil && c.ui != nil && tex != 0 {
		C.cui_image_destroy(c.ui, C.cui_texture(tex))
	}
}

// ---------------------------------------------------------------- clipboard

// Clipboard is the text of the system clipboard (cui_get_clipboard_text).
func (c *Ctx) Clipboard() string {
	if c == nil || c.ui == nil {
		return ""
	}
	return C.GoString(C.cui_get_clipboard_text(c.ui))
}

// SetClipboard puts text on the system clipboard (cui_set_clipboard_text).
func (c *Ctx) SetClipboard(text string) {
	if c == nil || c.ui == nil {
		return
	}
	ct := C.CString(text)
	defer C.free(unsafe.Pointer(ct))
	C.cui_set_clipboard_text(c.ui, ct)
}

// ---------------------------------------------------------------- frame

// FrameCount is how many frames have been rendered (cui_frame_count).
func (c *Ctx) FrameCount() uint64 {
	if c == nil || c.ui == nil {
		return 0
	}
	return uint64(C.cui_frame_count(c.ui))
}

// FrameAlloc allocates size bytes of frame memory, freed at the end of the
// frame (cui_frame_alloc).
func (c *Ctx) FrameAlloc(size int) unsafe.Pointer {
	if c == nil || c.ui == nil || size <= 0 {
		return nil
	}
	return C.cui_frame_alloc(c.ui, C.size_t(size))
}

// FrameStrdup copies s into frame memory (cui_frame_strdup).
func (c *Ctx) FrameStrdup(s string) *C.char {
	if c == nil || c.ui == nil {
		return nil
	}
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	return C.cui_frame_strdup(c.ui, cs)
}

// State returns the persistent per-id storage of size bytes, creating or
// growing it as needed (cui_state).
func (c *Ctx) State(id string, size int) unsafe.Pointer {
	if c == nil || c.ui == nil {
		return nil
	}
	d := newScratch()
	defer d.free()
	p := C.cui_state(c.ui, C.cui_make_id(c.ui, d.s(id)), C.size_t(size))
	if p != nil && size > 0 {
		trackStatePtr(id, uintptr(p))
	}
	return p
}

// SetViewport overrides the logical size and pixel scale of the context
// (cui_set_viewport).
func (c *Ctx) SetViewport(width, height, scale float32) {
	if c != nil && c.ui != nil {
		C.cui_set_viewport(c.ui, C.float(width), C.float(height), C.float(scale))
	}
}

// ThemeHandle is the opaque theme of the context (cui_theme_get).
func (c *Ctx) ThemeHandle() unsafe.Pointer {
	if c == nil || c.ui == nil {
		return nil
	}
	return unsafe.Pointer(C.cui_theme_get(c.ui))
}

// ---------------------------------------------------------------- i18n strings

// Strings is the localized date vocabulary CUI draws (cui_strings).
type Strings struct {
	Month        [12]string
	MonthShort   [12]string
	Weekday      [7]string
	WeekdayShort [7]string
	WeekdayMin   [7]string
	Today        string
}

// StringTable owns the C memory behind a Strings value; keep it alive while it
// is installed on a context. Free releases it.
type StringTable struct {
	p *C.cui_strings
}

// NewStringTable copies s into C memory.
func NewStringTable(s Strings) *StringTable {
	t := &StringTable{p: (*C.cui_strings)(C.malloc(C.sizeof_cui_strings))}
	if t.p == nil {
		return nil
	}
	alloc := func(v string) *C.char { return C.CString(v) }
	for i := 0; i < 12; i++ {
		t.p.month[i] = alloc(s.Month[i])
		t.p.month_short[i] = alloc(s.MonthShort[i])
	}
	for i := 0; i < 7; i++ {
		t.p.weekday[i] = alloc(s.Weekday[i])
		t.p.weekday_short[i] = alloc(s.WeekdayShort[i])
		t.p.weekday_min[i] = alloc(s.WeekdayMin[i])
	}
	t.p.today = alloc(s.Today)
	runtime.SetFinalizer(t, func(x *StringTable) { x.Free() })
	return t
}

// Free releases the C memory. It is safe to call more than once.
func (t *StringTable) Free() {
	if t == nil || t.p == nil {
		return
	}
	for i := 0; i < 12; i++ {
		freeC(t.p.month[i])
		freeC(t.p.month_short[i])
	}
	for i := 0; i < 7; i++ {
		freeC(t.p.weekday[i])
		freeC(t.p.weekday_short[i])
		freeC(t.p.weekday_min[i])
	}
	freeC(t.p.today)
	C.free(unsafe.Pointer(t.p))
	t.p = nil
	runtime.SetFinalizer(t, nil)
}

func freeC(p *C.char) {
	if p != nil {
		C.free(unsafe.Pointer(p))
	}
}

// Strings returns a copy of the strings installed on the context, or the
// English defaults when none are set (cui_get_strings).
func (c *Ctx) Strings() Strings {
	var out Strings
	if c == nil || c.ui == nil {
		return out
	}
	p := C.cui_get_strings(c.ui)
	if p == nil {
		return out
	}
	for i := 0; i < 12; i++ {
		out.Month[i] = readCString(p.month[i])
		out.MonthShort[i] = readCString(p.month_short[i])
	}
	for i := 0; i < 7; i++ {
		out.Weekday[i] = readCString(p.weekday[i])
		out.WeekdayShort[i] = readCString(p.weekday_short[i])
		out.WeekdayMin[i] = readCString(p.weekday_min[i])
	}
	out.Today = readCString(p.today)
	return out
}

// SetStrings installs a localized vocabulary (cui_set_strings). The table must
// stay alive; use NewStringTable.
func (c *Ctx) SetStrings(t *StringTable) {
	if c == nil || c.ui == nil || t == nil {
		return
	}
	keepStringTable(c, t)
	C.cui_set_strings(c.ui, t.p)
}

// ---------------------------------------------------------------- dropped files

// DroppedFileCount is how many files are being dragged over the window
// (cui_dropped_file_count).
func (c *Ctx) DroppedFileCount() int {
	if c == nil || c.ui == nil {
		return 0
	}
	return int(C.cui_dropped_file_count(c.ui))
}

// DroppedFile is the path of dragged file i (cui_dropped_file).
func (c *Ctx) DroppedFile(i int) string {
	if c == nil || c.ui == nil {
		return ""
	}
	return C.GoString(C.cui_dropped_file(c.ui, C.int(i)))
}

// FileDragActive reports whether a file drag is in progress
// (cui_file_drag_active).
func (c *Ctx) FileDragActive() bool {
	if c == nil || c.ui == nil {
		return false
	}
	return bool(C.cui_file_drag_active(c.ui))
}

// ---------------------------------------------------------------- signature

// Signature returns the points of a signature pad and the end index of each
// stroke (cui_signature_points).
func (c *Ctx) Signature(id string) ([]Vec2, []int, int) {
	if c == nil || c.ui == nil {
		return nil, nil, 0
	}
	d := newScratch()
	defer d.free()
	var pts *C.cui_vec2
	var ends *C.int
	var strokes C.int
	n := int(C.cui_signature_points(c.ui, d.s(id), &pts, &ends, &strokes))
	out := make([]Vec2, 0, n)
	if n > 0 && pts != nil {
		cp := unsafe.Slice(pts, n)
		for i := 0; i < n; i++ {
			out = append(out, fromCVec2(cp[i]))
		}
	}
	endsOut := make([]int, 0, strokes)
	if strokes > 0 && ends != nil {
		ce := unsafe.Slice(ends, int(strokes))
		for i := range ce {
			endsOut = append(endsOut, int(ce[i]))
		}
	}
	return out, endsOut, n
}

// ---------------------------------------------------------------- wheel

// WheelRegion declares that the widget with id handles the wheel inside rect
// (cui_wheel_region).
func (c *Ctx) WheelRegion(id string, r Rect) {
	if c == nil || c.ui == nil {
		return
	}
	d := newScratch()
	defer d.free()
	C.cui_wheel_region(c.ui, C.cui_make_id(c.ui, d.s(id)), r.toC())
}

// WheelTake takes this frame's wheel delta for the widget with id
// (cui_wheel_take).
func (c *Ctx) WheelTake(id string) (Vec2, bool) {
	if c == nil || c.ui == nil {
		return Vec2{}, false
	}
	d := newScratch()
	defer d.free()
	var delta C.cui_vec2
	ok := bool(C.cui_wheel_take(c.ui, C.cui_make_id(c.ui, d.s(id)), &delta))
	return fromCVec2(delta), ok
}

// ---------------------------------------------------------------- canvas

// CanvasResult is the layout and interaction state of a canvas.
type CanvasResult struct {
	Rect    Rect
	Hovered bool
	Pressed bool
	Clicked bool
	Mouse   Vec2
}

// Canvas paints a self-drawn box with paint (cui_canvas). A negative width or
// height lets the axis grow. paint runs after layout, during the next
// end_frame: it may only issue drawing calls.
func (c *Ctx) Canvas(id string, width, height float32, paint func(*Ctx, Rect)) CanvasResult {
	return c.canvas(id, width, height, paint, false, false, false)
}

// CanvasEx is Canvas with focus options (cui_canvas_ex). focusable makes the
// box a tab stop; componentInput routes keys to it instead of activating it.
func (c *Ctx) CanvasEx(id string, width, height float32, focusable, componentInput bool,
	paint func(*Ctx, Rect)) CanvasResult {
	return c.canvas(id, width, height, paint, true, focusable, componentInput)
}

func (c *Ctx) canvas(id string, width, height float32, paint func(*Ctx, Rect), ex bool, focusable, componentInput bool) CanvasResult {
	if c == nil || c.ui == nil {
		return CanvasResult{}
	}
	d := newScratch()
	defer d.free()
	h := 0
	if paint != nil {
		h = registerPaint(c.ui, id, paint)
	}
	cs := d.s(id)
	var r C.cui_canvas_result
	if ex {
		r = C.cuigo_canvas_ex(c.ui, cs, C.float(width), C.float(height), C.int(h),
			C._Bool(focusable), C._Bool(componentInput))
	} else {
		r = C.cuigo_canvas(c.ui, cs, C.float(width), C.float(height), C.int(h))
	}
	return CanvasResult{
		Rect: fromCRect(r.rect), Hovered: bool(r.hovered), Pressed: bool(r.pressed),
		Clicked: bool(r.clicked), Mouse: fromCVec2(r.mouse),
	}
}