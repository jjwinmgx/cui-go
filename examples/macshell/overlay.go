package main

// 浮层调度：启动台（Launchpad）与聚焦搜索（Spotlight）。
// 两者都盖在桌面之上，底部有一块全屏吞点击画布防止误触下层。

import (
	"fmt"
	"os"
	"strings"

	cuigo "github.com/jjwinmgx/cui-go"
)

// drawOverlay 按当前浮层状态绘制。
func (s *Shell) drawOverlay(c *cuigo.Ctx) {
	switch s.overlay {
	case "launchpad":
		s.drawLaunchpad(c)
	case "spotlight":
		s.drawSpotlight(c)
	}
}

// ---------------------------------------------------------------- 启动台

const (
	launchCols float32 = 7
	launchRows float32 = 4
	launchCell         = 108
)

func (s *Shell) drawLaunchpad(c *cuigo.Ctx) {
	// Stack：吞点画布在底（点击空白关闭），内容列在上
	c.BoxEx(cuigo.BoxOptions{
		Dir: cuigo.DirectionStack, Width: cuigo.Fill(), Height: cuigo.Fill(),
	}, func() {
		if res := c.Canvas("launch-swallow", -1, -1, nil); res.Clicked {
			s.overlay = ""
			return
		}
		c.BoxEx(cuigo.BoxOptions{
			Dir: cuigo.DirectionColumn, Width: cuigo.Fill(), Height: cuigo.Fill(),
			BG: cuigo.RGBA(0xE615151A),
		}, func() {
			// 顶部搜索（居中）
			c.BoxEx(cuigo.BoxOptions{Dir: cuigo.DirectionRow, Pad: 20, Justify: 1 /*center*/}, func() {
				c.BoxEx(cuigo.BoxOptions{Width: cuigo.Px(360)}, func() {
					if r := c.Search("launch-search", &s.launchQuery); r != 0 {
						s.launchPage = 0
					}
				})
			})
			// 应用网格画布
			c.Canvas("launch-grid", -1, -1, func(pc *cuigo.Ctx, r cuigo.Rect) {
				s.paintLaunchpad(pc, r)
			})
		})
	})
}

// paintLaunchpad 绘制当前页（或搜索结果）的应用磁贴。
func (s *Shell) paintLaunchpad(pc *cuigo.Ctx, r cuigo.Rect) {
	if os.Getenv("MS_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "launch grid rect: %v\n", r)
	}
	apps := listApps()
	if q := strings.TrimSpace(s.launchQuery); q != "" {
		apps = searchApps(q)
	}
	if len(apps) == 0 {
		pc.DrawText(0, 16, cuigo.Vec2{X: r.X + r.W/2 - 60, Y: r.Y + r.H/2 - 10},
			cuigo.RGBA(0xB8FFFFFF), "无应用", len("无应用"))
		return
	}
	// 网格尺寸（画布放不下时减行数）
	gw := launchCols * launchCell
	rows := int(launchRows)
	for float32(rows)*launchCell > r.H-8 && rows > 1 {
		rows--
	}
	if rows < 1 {
		return
	}
	perPage := rows * int(launchCols)
	gh := float32(rows) * launchCell
	// 页起点
	start := s.launchPage * perPage
	if start >= len(apps) {
		s.launchPage = 0
		start = 0
	}
	end := start + perPage
	if end > len(apps) {
		end = len(apps)
	}
	ox := r.X + (r.W-gw)/2
	oy := r.Y + (r.H-gh)/2 - 20
	for i := start; i < end; i++ {
		a := apps[i]
		col := float32(i - start)
		x := ox + float32(int(col)%int(launchCols))*launchCell
		y := oy + float32(int(col)/int(launchCols))*launchCell
		s.paintAppTile(pc, a, x+launchCell/2, y+launchCell/2)
	}
	// 分页点
	if end-start == perPage {
		pages := (len(apps) + perPage - 1) / perPage
		if pages > 1 {
			for p := 0; p < pages && p < 30; p++ {
				col := cuigo.RGBA(0x60FFFFFF)
				if p == s.launchPage {
					col = cuigo.RGB(0xFFFFFF)
				}
				pc.DrawRect(cuigo.Rect{X: r.X + r.W/2 - float32(pages)*5, Y: r.Y + r.H - 26,
					W: float32(p) * 10 + 4, H: 6}, cuigo.CuiCorners{Tl: 3, Tr: 3, Br: 3, Bl: 3}, col)
			}
		}
	}
}

// paintAppTile 画一个应用磁贴：渐变色块 + 首字母 + 名称。
func (s *Shell) paintAppTile(pc *cuigo.Ctx, a AppInfo, cx, cy float32) {
	const tile = 76
	const radius = 18
	x, y := cx-tile/2, cy-tile/2
	top, bottom := huePair(a.Hue)
	pc.DrawRectGradient(cuigo.Rect{X: x, Y: y, W: tile, H: tile},
		cuigo.CuiCorners{Tl: radius, Tr: radius, Br: radius, Bl: radius},
		top, bottom)
	// 首字母居中
	ch := string(a.Letter)
	pc.DrawText(1, 34, cuigo.Vec2{X: x + tile/2 - 10, Y: y + tile/2 - 22}, cuigo.RGB(0xFFFFFF), ch, len(ch))
	// 名称：阴影 + 白字
	name := a.Name
	if len(name) > 12 {
		name = string([]rune(name)[:12]) + "…"
	}
	tw := pc.MeasureText(cuigo.Font(cuigo.FontBody), 12.5, name).Width
	pc.DrawText(0, 12.5, cuigo.Vec2{X: cx - tw/2 + 1, Y: y + tile + 8},
		cuigo.RGBA(0xB0000000), name, len(name))
	pc.DrawText(0, 12.5, cuigo.Vec2{X: cx - tw/2, Y: y + tile + 7},
		cuigo.RGB(0xFFFFFF), name, len(name))
}

// huePair 由色相生成磁贴上下渐变的两端颜色。
func huePair(h uint32) (cuigo.Color, cuigo.Color) {
	return hsl(h, 0.62, 0.58), hsl((h+40)%360, 0.62, 0.44)
}

// hsl 转 RGB（输入 0..359, 0..1, 0..1）。
func hsl(h uint32, sat, light float64) cuigo.Color {
	c := (1 - abs(2*light-1)) * sat
	hp := float64(h) / 60
	x := c * (1 - abs(mod2(hp)-1))
	var r, g, b float64
	switch int(hp) % 6 {
	case 0:
		r, g, b = c, x, 0
	case 1:
		r, g, b = x, c, 0
	case 2:
		r, g, b = 0, c, x
	case 3:
		r, g, b = 0, x, c
	case 4:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	m := light - c/2
	return cuigo.Color{
		R: uint8((r + m) * 255),
		G: uint8((g + m) * 255),
		B: uint8((b + m) * 255),
		A: 255,
	}
}

func mod2(v float64) float64 {
	for v >= 2 {
		v -= 2
	}
	return v
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// ---------------------------------------------------------------- Spotlight

// drawSpotlight 中央搜索窗口：结果列表 + 回车执行第一条。
func (s *Shell) drawSpotlight(c *cuigo.Ctx) {
	// 吞点击画布（点击空白关闭）
	res := c.Canvas("spot-veil", -1, -1, nil)
	if res.Clicked {
		s.overlay = ""
		return
	}
	// 窗口位于约 20% 高度：Column{ Gap(y), Row{win}, Spacer }
	c.BoxEx(cuigo.BoxOptions{
		Dir: cuigo.DirectionColumn, Width: cuigo.Fill(), Height: cuigo.Fill(),
	}, func() {
		c.Gap(s.h * 0.20)
		// 窗口行（水平居中）
		c.BoxEx(cuigo.BoxOptions{Dir: cuigo.DirectionRow, Width: cuigo.Fill(),
			Justify: 1 /*center*/}, func() {
			c.BoxEx(cuigo.BoxOptions{
				Dir: cuigo.DirectionColumn, Width: cuigo.Px(620), Radius: 14,
				BG: cuigo.RGBA(0xF2F4F6F2), Border: 1, BorderColor: cuigo.RGBA(0x33000000),
			}, func() {
				// 搜索框行
				c.BoxEx(cuigo.BoxOptions{Dir: cuigo.DirectionRow, Pad: 14, Gap: 10}, func() {
					c.Icon(iconSearch, 20, cuigo.Color{})
					c.BoxEx(cuigo.BoxOptions{Width: cuigo.Fill()}, func() {
						c.Input("spot-input", &s.spotQuery)
					})
				})
				c.Separator()
				s.spotResults(c)
			})
		})
		c.Spacer()
	})
}

// spotResults 渲染结果列表并处理选择。
func (s *Shell) spotResults(c *cuigo.Ctx) {
	apps := searchApps(s.spotQuery)
	actions := spotlightActions(s, s.spotQuery)
	type row struct {
		label string
		run   func()
	}
	var rows []row
	for _, a := range apps {
		a := a
		rows = append(rows, row{a.Name, func() { shellOpen(a.Path) }})
	}
	for _, act := range actions {
		rows = append(rows, row{act.label, act.run})
	}
	if len(rows) == 0 {
		c.Muted("无结果")
		return
	}
	if s.spotSel >= len(rows) {
		s.spotSel = 0
	}
	c.BoxEx(cuigo.BoxOptions{Dir: cuigo.DirectionColumn, Width: cuigo.Fill(), Pad: 6}, func() {
		for i, r := range rows {
			r := r
			if c.ListItemEx(spotLabel(r.label, i == s.spotSel)) {
				r.run()
				s.overlay = ""
			}
		}
	})
}

func spotLabel(label string, selected bool) string {
	if selected {
		return "> " + label
	}
	return "  " + label
}

// spotlightActions 聚焦搜索的内置动作。
func spotlightActions(s *Shell, q string) []struct {
	label string
	run   func()
} {
	var out []struct {
		label string
		run   func()
	}
	add := func(label string, run func()) {
		if q == "" || strings.Contains(strings.ToLower(label), strings.ToLower(q)) {
			out = append(out, struct {
				label string
				run   func()
			}{label, run})
		}
	}
	add("打开访达（主文件夹）", func() { s.openFinder(homeDir()) })
	add("打开启动台", func() { s.toggleLaunchpad() })
	add("锁定屏幕", lockWorkStation)
	add("关机…", func() { powerAction("shutdown") })
	return out
}
