package cuigo

import (
	"bytes"
	"testing"
)

// These tests exercise the low-level bindings that do not need a window:
// colour math, dates, diffs, regexes, URLs, queries, cron, sorting, text
// measurement, the log and terminal buffers, and the headless offscreen path
// (cui_create → begin/end frame → software renderer → PNG).

func TestColorMath(t *testing.T) {
	c := RGB(0x3366CC)
	if got := Alpha(c, 0.5); got.A != 128 && got.A != 127 {
		// CUI rounds; accept either neighbour.
		t.Fatalf("Alpha alpha = %d, want ~128", got.A)
	}
	if got := Mix(RGB(0x000000), RGB(0xFFFFFF), 1); got.R != 255 || got.G != 255 || got.B != 255 {
		t.Fatalf("Mix(1) = %+v, want white", got)
	}
	if got := Mix(RGB(0x000000), RGB(0xFFFFFF), 0); got.R != 0 {
		t.Fatalf("Mix(0) = %+v, want black", got)
	}
	ok := OKLCH(0.7, 0.12, 250, 1)
	if ok.A != 255 {
		t.Fatalf("OKLCH alpha = %d, want 255", ok.A)
	}
	if AccentName(AccentBlue) == "" {
		t.Fatal("AccentName(blue) is empty")
	}
}

func TestDates(t *testing.T) {
	want := Date{Year: 2026, Month: 12, Day: 10}
	days := DateToDays(want)
	if got := DateFromDays(days); got != want {
		t.Fatalf("round trip = %+v, want %+v", got, want)
	}
	if DateToDays(Date{Year: 2026, Month: 12, Day: 11}) != days+1 {
		t.Fatal("consecutive dates are not consecutive days")
	}
	if d := Today(); d.Year < 2000 || d.Month < 1 || d.Month > 12 {
		t.Fatalf("Today() = %+v out of range", d)
	}
}

func TestDiff(t *testing.T) {
	hunks, stats := DiffCompute("a\nb\nc\n", "a\nB\nc\n", 0, 64)
	if stats.Added != 1 || stats.Removed != 1 {
		t.Fatalf("stats = %+v, want +1/-1", stats)
	}
	if len(hunks) == 0 {
		t.Fatal("no hunks reported")
	}
	oldR, newR, ok := DiffWords("one two three", "one TWO three", 32)
	if !ok || len(oldR) == 0 || len(newR) == 0 {
		t.Fatalf("DiffWords = %v %v %v", oldR, newR, ok)
	}
}

func TestRegex(t *testing.T) {
	m, ok, errText := RegexSearch("b(.)", 0, "abc", 0)
	if !ok || errText != "" {
		t.Fatalf("match = %v, err %q", ok, errText)
	}
	if m.Start != 1 || m.End != 3 {
		t.Fatalf("match = %+v, want [1,3)", m)
	}
	if m.Groups != 1 {
		t.Fatalf("group = %+v, want 1 group", m)
	}
	if _, ok, _ := RegexSearch("z", 0, "abc", 0); ok {
		t.Fatal("missing match reported as found")
	}
	if _, ok, e := RegexSearch("(", 0, "abc", 0); ok || e == "" {
		t.Fatalf("invalid pattern: ok=%v err=%q", ok, e)
	}
}

func TestURL(t *testing.T) {
	pairs := URLParams("https://example.com/p?x=1&y=hello%20world")
	if len(pairs) != 2 {
		t.Fatalf("pairs = %+v, want 2", pairs)
	}
	out, ok := URLSetParams("https://example.com/p?a=1", []CuiKvPair{{Key: "b", Value: "2", Enabled: true}})
	if !ok || out == "" {
		t.Fatalf("URLSetParams = %q,%v", out, ok)
	}
	if got := URLParams(out); len(got) != 1 || got[0].Key != "b" || got[0].Value != "2" {
		t.Fatalf("round trip = %+v", got)
	}
}

func TestQuery(t *testing.T) {
	fields := []CuiQueryField{{Name: "名称", Type: 0}}
	nodes := []CuiQueryNode{{Depth: 0, Field: 0, Op: 2, Value: "abc"}} // op 2: contains
	if !QueryMatch(fields, nodes, []string{"abcdef"}) {
		t.Fatal("QueryMatch did not match a substring")
	}
	if QueryMatch(fields, nodes, []string{"xyz"}) {
		t.Fatal("QueryMatch matched a non-matching value")
	}
	if s := QueryText(fields, nodes); s == "" {
		t.Fatal("QueryText returned nothing")
	}
	if QueryOpName(0, 0) == "" {
		t.Fatal("QueryOpName returned nothing")
	}
}

func TestCron(t *testing.T) {
	// Every day at 09:00 UTC; after 2026-12-10T00:00:00Z the next run is 09:00.
	after := int64(1796860800) // 2026-12-10 00:00:00 UTC
	next, ok := CronNext("0 9 * * *", after, 0)
	if !ok {
		t.Fatal("CronNext found no time")
	}
	if next <= after || next-after != 9*3600 {
		t.Fatalf("CronNext = %d, delta %d, want %d", next, next-after, 9*3600)
	}
}

func TestKeyNames(t *testing.T) {
	if KeyName(KeyEnter) != "Enter" {
		t.Fatalf("KeyName(Enter) = %q", KeyName(KeyEnter))
	}
	if KeyName(KeyF5) != "F5" {
		t.Fatalf("KeyName(F5) = %q", KeyName(KeyF5))
	}
}

func TestSortHelpers(t *testing.T) {
	spans := []CuiFlameSpan{
		{Name: "child", Start: 0.1, End: 0.2, Depth: 1},
		{Name: "root", Start: 0, End: 1, Depth: 0},
	}
	SortFlameSpans(spans)
	if spans[0].Name != "root" {
		t.Fatalf("SortFlameSpans left %q first", spans[0].Name)
	}
	trace := []CuiTraceSpan{
		{Name: "b", Start: 1, End: 2, Track: 0},
		{Name: "a", Start: 0, End: 1, Track: 0},
	}
	SortTraceSpans(trace)
	if trace[0].Name != "a" {
		t.Fatalf("SortTraceSpans left %q first", trace[0].Name)
	}
	nodes := []CuiTreeNode{
		{Parent: -1, NextSibling: 1, Flags: 2},
		{Parent: 0, NextSibling: -1},
	}
	if _, root := TreeSort(nodes, 0, func(a, b int) bool { return a < b }); root < 0 {
		t.Fatalf("TreeSort root = %d", root)
	}
}

func TestMiscHelpers(t *testing.T) {
	if !PathHasExtension("/tmp/a.png", "*.png;*.jpg") {
		t.Fatal("PathHasExtension missed a match")
	}
	if PathHasExtension("/tmp/a.txt", "png;jpg") {
		t.Fatal("PathHasExtension matched a wrong extension")
	}
	if HTTPMethodName(1) == "" || HTTPReason(200) == "" {
		t.Fatal("HTTP name lookups are empty")
	}
	out := VoiceResample([]float32{0, 1, 0, -1}, 2)
	if len(out) != 2 {
		t.Fatalf("VoiceResample length = %d", len(out))
	}
	text, ok := MarkdownApplyTask("- [ ] a\n- [x] b\n", CuiMarkdownResult{TaskOffset: 3})
	if !ok || text == "" {
		t.Fatalf("MarkdownApplyTask = %q,%v", text, ok)
	}
}

func TestLogAndTerminal(t *testing.T) {
	log := NewLogBuffer(64, 4096)
	defer log.Free()
	log.Appendf(LogInfo, "构建完成：%d 个文件", 12)
	if log.Count() != 1 {
		t.Fatalf("log count = %d", log.Count())
	}
	if text, _, _, ok := log.Line(0); !ok || text != "构建完成：12 个文件" {
		t.Fatalf("log line = %q", text)
	}
	log.Appendvf(LogWarn, "警告 %s", "A")
	if log.Count() != 2 {
		t.Fatalf("log count after appendvf = %d", log.Count())
	}

	term := NewTerminalBuffer(64, 4096)
	defer term.Free()
	term.Printf("$ go test ./... (%d)", 3)
	term.WriteLine("ok")
	if term.Count() < 1 {
		t.Fatalf("terminal count = %d", term.Count())
	}
}

func TestOffscreenRender(t *testing.T) {
	o := NewOffscreen(ThemeLight, AccentBlue)
	if o == nil {
		t.Fatal("NewOffscreen returned nil")
	}
	sr := NewSoftRenderer()
	if sr == nil {
		t.Fatal("NewSoftRenderer returned nil")
	}
	// The renderer must outlive the context: destroy the context first.
	defer sr.Destroy()
	defer o.Destroy()
	o.SetRenderer(sr.Iface())

	const w, h = 200, 120
	for _, frame := range []string{"中文", "hello"} {
		o.BeginFrame(1.0 / 60)
		c := o.Ctx()
		c.Label(frame)
		c.EndFrame()
		_ = o.DrawData()
	}
	// CUI's draw data is produced by end_frame; render it.
	o.BeginFrame(1.0 / 60)
	c := o.Ctx()
	c.Label("canvas")
	painted := 0
	c.Canvas("api-canvas", 80, 40, func(cc *Ctx, r Rect) {
		painted++
	})
	o.EndFrame()
	o.BeginFrame(1.0 / 60)
	o.EndFrame()
	if painted == 0 {
		t.Fatal("canvas paint callback never ran")
	}
	px := make([]byte, w*h*4)
	sr.Render(o.DrawData(), px, w, h, w*4, false)
	if bytes.Equal(px, make([]byte, len(px))) {
		t.Fatal("software renderer produced an empty frame")
	}
	if !WritePNG(t.TempDir()+"/frame.png", px, w, h, 0) {
		t.Fatal("WritePNG failed")
	}
}

func TestDrawDataAndScreenshotlessList(t *testing.T) {
	entries, ok := ListDir(".", true)
	if !ok {
		t.Fatal("ListDir failed")
	}
	if len(entries) == 0 {
		t.Fatal("ListDir returned no entries")
	}
	o := NewOffscreen(ThemeLight, AccentBlue)
	defer o.Destroy()
	if got := o.Ctx().MeasureText(Font(FontBody), 14, "中文字"); got.Width <= 0 {
		t.Fatalf("MeasureText(ctx) = %+v", got)
	}
}