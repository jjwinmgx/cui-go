package main

// 桌面骨架的三段：菜单栏（CUI MenuBar）、桌面画布（自绘真实文件）、
// Dock（自绘放大动效与启动弹跳）。

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	cuigo "github.com/jjwinmgx/cui-go"
)

const (
	menubarH float32 = 34
	dockH    float32 = 66
	dockPad  float32 = 10
)

// desktopSkeleton 桌面骨架：菜单栏 / 桌面 / Dock。
func (s *Shell) desktopSkeleton(c *cuigo.Ctx) {
	c.BoxEx(cuigo.BoxOptions{
		Dir: cuigo.DirectionColumn, Width: cuigo.Fill(), Height: cuigo.Fill(),
		Pad: 0, Gap: 0,
	}, func() {
		s.menuBar(c)
		s.desktopCanvas(c)
		s.dockArea(c)
	})
}

// ---------------------------------------------------------------- 菜单栏

func (s *Shell) menuBar(c *cuigo.Ctx) {
	c.MenuBar("menubar", func() {
		c.MenuBarMenu("\u2318", func() {
			if c.MenuItemEx("关于本机") {
				c.Toast("macshell · Go + CUI · " + s.app.Backend())
			}
			c.MenuSeparator()
			if c.MenuItemEx("系统设置…") {
				shellOpen("ms-settings:")
			}
			c.MenuSeparator()
			if c.MenuItemEx("锁定屏幕") {
				lockWorkStation()
			}
			c.MenuSeparator()
			if c.MenuItemEx("关机…") {
				powerAction("shutdown")
			}
			if c.MenuItemEx("重新启动…") {
				powerAction("restart")
			}
			c.MenuSeparator()
			if c.MenuItemEx("退出 macshell  (Esc)") {
				s.app.Quit()
			}
		})
		c.MenuBarMenu("访达", func() {
			if c.MenuItemEx("新建访达窗口") {
				s.openFinder(homeDir())
			}
			if c.MenuItemEx("前往主文件夹") {
				s.openFinder(homeDir())
			}
			if c.MenuItemEx("前往桌面") {
				s.openFinder(filepath.Join(homeDir(), "Desktop"))
			}
		})
		c.MenuBarMenu("文件", func() {
			if c.MenuItemEx("新建文件夹") {
				s.newDesktopFolder()
			}
			c.MenuSeparator()
			if c.MenuItemEx("关机…") {
				powerAction("shutdown")
			}
		})
		c.MenuBarMenu("编辑", func() {
			if c.MenuItemEx("全选") {
			}
			if c.MenuItemEx("拷贝") {
			}
		})
		c.MenuBarMenu("显示", func() {
			if c.MenuItemEx("更改壁纸…") {
				s.pickWallpaper()
			}
			if c.MenuItemEx("显示设置") {
				shellOpen("ms-settings:display")
			}
		})
		c.MenuBarMenu("窗口", func() {
			if c.MenuItemEx("关闭窗口") {
				s.finder = nil
			}
		})
		c.MenuBarMenu("前往", func() {
			if c.MenuItemEx("应用程序") {
				s.toggleLaunchpad()
			}
			for _, dir := range quickDirs() {
				if c.MenuItemEx(dir.name) {
					s.openFinder(dir.path)
				}
			}
		})
		c.MenuBarMenu("帮助", func() {
			if c.MenuItemEx("关于 macshell") {
				c.Toast("F4 启动台 · ⌃+空格 聚焦搜索 · Esc 退出")
			}
		})
		// 右侧状态区：音量/网络/电池 + 时钟
		c.Spacer()
		c.Icon(iconVolume, 13, cuigo.Color{})
		c.Gap(8)
		c.Icon(iconWifi, 13, cuigo.Color{})
		c.Gap(8)
		c.Icon(iconBattery, 13, cuigo.Color{})
		c.Gap(10)
		c.Label(clockText(s.clock))
	})
}

// clockText 生成 mac 风格的菜单栏时钟文本（中文星期）。
func clockText(t time.Time) string {
	wd := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[int(t.Weekday())]
	return fmt.Sprintf("%d月%d日 %s %02d:%02d", int(t.Month()), t.Day(), wd, t.Hour(), t.Minute())
}

type quickDir struct{ name, path string }

func quickDirs() []quickDir {
	h := homeDir()
	return []quickDir{
		{"下载", filepath.Join(h, "Downloads")},
		{"文档", filepath.Join(h, "Documents")},
		{"图片", filepath.Join(h, "Pictures")},
		{"音乐", filepath.Join(h, "Music")},
		{"视频", filepath.Join(h, "Videos")},
	}
}

// ---------------------------------------------------------------- 桌面

// 桌面网格：macOS 从右上角起，向下填满一列再换左一列。
const (
	deskCellW float32 = 100
	deskCellH float32 = 108
	deskGlyph float32 = 48
	deskTextW float32 = 88
)

// deskGrid 计算第 i 项图标的矩形（窗口坐标）。
func (s *Shell) deskGrid(i int) cuigo.Rect {
	usableH := s.h - menubarH - dockH - dockPad*2
	rows := int(usableH / deskCellH)
	if rows < 1 {
		rows = 1
	}
	col, row := i/rows, i%rows
	x := s.w - 12 - deskCellW*float32(col+1) + (deskCellW-deskGlyph)/2
	y := menubarH + 10 + deskCellH*float32(row) + 6
	return cuigo.Rect{X: x, Y: y, W: deskGlyph, H: deskGlyph + 34}
}

// desktopCanvas 自绘桌面：真实文件 + 特殊项。
func (s *Shell) desktopCanvas(c *cuigo.Ctx) {
	res := c.Canvas("desktop", -1, -1, func(pc *cuigo.Ctx, r cuigo.Rect) {
		s.paintDesktop(pc)
	})
	s.desktopEvents(c, res)
}

// paintDesktop 绘制全部桌面图标。
func (s *Shell) paintDesktop(pc *cuigo.Ctx) {
	for i, it := range s.deskItems {
		r := s.deskGrid(i)
		if i == s.deskSel {
			pc.DrawRect(cuigo.Rect{X: r.X - 8, Y: r.Y - 6, W: r.W + 16, H: r.H + 2},
				cuigo.CuiCorners{Tl: 8, Tr: 8, Br: 8, Bl: 8}, cuigo.RGBA(0x80FFFFFF))
		}
		glyph, col := deskGlyphOf(it)
		pc.DrawIcon(glyph, r, deskGlyph, col)
		name := it.Name
		if len(name) > 10 {
			name = string([]rune(name)[:10]) + "…"
		}
		tw := pc.MeasureText(cuigo.Font(cuigo.FontBody), 13, name).Width
		tx := r.X + (r.W-tw)/2
		pc.DrawText(0, 13, cuigo.Vec2{X: tx + 1, Y: r.Y + deskGlyph + 7},
			cuigo.RGBA(0x96000000), name, len(name))
		pc.DrawText(0, 13, cuigo.Vec2{X: tx, Y: r.Y + deskGlyph + 6},
			cuigo.RGB(0xFFFFFF), name, len(name))
	}
}

func deskGlyphOf(it DeskItem) (string, cuigo.Color) {
	switch it.Special {
	case "computer":
		return iconMonitor, cuigo.RGB(0xFFFFFF)
	case "trash":
		return iconTrash, cuigo.RGBA(0xC8D0D8FF)
	case "home":
		return iconHouse, cuigo.RGBA(0xBBD8FFFF)
	}
	if it.Dir {
		return iconFolder, cuigo.RGBA(0x669EFFFF)
	}
	return iconFile, cuigo.RGB(0xFFFFFF)
}

// desktopEvents 处理桌面画布的命中与右键菜单。
func (s *Shell) desktopEvents(c *cuigo.Ctx, res cuigo.CanvasResult) {
	if res.Clicked {
		idx := s.hitDesk(res.Mouse.X, res.Mouse.Y)
		now := time.Now()
		if idx >= 0 {
			if idx == s.lastIdx && now.Sub(s.lastClick) < 500*time.Millisecond {
				s.openDeskItem(idx) // 双击
				s.deskSel, s.lastIdx = -1, -1
			} else {
				s.deskSel, s.lastIdx, s.lastClick = idx, idx, now
			}
		} else {
			s.deskSel, s.lastIdx = -1, -1
		}
	}
	// 桌面右键菜单
	c.ContextMenu("desk-menu", func() {
		if c.MenuItemEx("新建文件夹") {
			s.newDesktopFolder()
		}
		if c.MenuItemEx("刷新") {
			s.refreshDesktop()
		}
		c.MenuSeparator()
		if c.MenuItemEx("更改壁纸…") {
			s.pickWallpaper()
		}
		if c.MenuItemEx("显示设置") {
			shellOpen("ms-settings:display")
		}
	})
}

// newDesktopFolder 在首个桌面目录创建“未命名文件夹”，冲突则加序号。
func (s *Shell) newDesktopFolder() {
	dirs := desktopDirs()
	if len(dirs) == 0 {
		return
	}
	base := filepath.Join(dirs[0], "新建文件夹")
	path := base
	for i := 2; ; i++ {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			break
		}
		path = base + " " + itoa(i)
	}
	os.Mkdir(path, 0o755)
	s.refreshDesktop()
}

func itoa(i int) string {
	if i < 0 {
		return ""
	}
	b := []byte{}
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	if len(b) == 0 {
		return "0"
	}
	return string(b)
}

// pickWallpaper 打开系统文件对话框选择图片并立即应用。
func (s *Shell) pickWallpaper() {
	path, ok := s.app.FileDialog(cuigo.FileDialogOpen, "选择壁纸", "图片", "png;jpg;jpeg;bmp", "")
	if !ok || path == "" {
		return
	}
	if rgba := decodeWallpaper(path, 2560, 1600); rgba != nil {
		if s.wallTex != nil {
			s.wallTex.Destroy()
		}
		s.wallTex = s.app.NewTexture(2560, 1600, rgba)
		s.WallpaperPath = path
		s.app.RequestRedraw()
	}
}

// hitDesk 命中桌面项。
func (s *Shell) hitDesk(mx, my float32) int {
	for i := range s.deskItems {
		r := s.deskGrid(i)
		if mx >= r.X-10 && mx <= r.X+r.W+10 && my >= r.Y-6 && my <= r.Y+r.H+2 {
			return i
		}
	}
	return -1
}

// openDeskItem 双击打开桌面项。
func (s *Shell) openDeskItem(i int) {
	if i < 0 || i >= len(s.deskItems) {
		return
	}
	it := s.deskItems[i]
	switch it.Special {
	case "computer", "trash":
		openInFileManager(it.Path)
	case "home":
		s.openFinder(it.Path)
	default:
		if it.Dir {
			s.openFinder(it.Path)
		} else {
			shellOpen(it.Path)
		}
	}
}

// ---------------------------------------------------------------- Dock

// dockGeometry 返回 Dock 底板的矩形（窗口坐标）。
func (s *Shell) dockGeometry() cuigo.Rect {
	n := float32(len(s.dockApps))
	base := float32(44)
	gap := float32(14)
	w := base*n + gap*(n+1)
	if s.w < w+20 {
		w = s.w - 20
	}
	x := (s.w - w) / 2
	y := s.h - dockH - dockPad
	return cuigo.Rect{X: x, Y: y, W: w, H: dockH}
}

// dockIconCenter 计算第 i 个图标中心与尺寸（含放大与弹跳偏移）。
func (s *Shell) dockIconCenter(i int) (cx, cy, size float32) {
	r := s.dockGeometry()
	n := float32(len(s.dockApps))
	base := float32(44)
	gap := (r.W - base*n) / (n + 1)
	cx = r.X + gap*(float32(i)+1) + base*(float32(i)+0.5)
	cy = r.Y + dockH/2 - 2

	// 放大：与鼠标距离的高斯衰减
	d := s.dockMouseX - cx
	scale := 1 + 0.45*float32(math.Exp(-float64(d*d)/(70*70)))
	size = base * scale
	cy -= (size - base) / 2 // 放大向上顶

	// 启动弹跳（0.9 秒两次衰减跳动）
	if t0, ok := s.dockBounces[i]; ok {
		t := time.Since(t0).Seconds()
		if t < 0.9 {
			cy -= float32(math.Abs(math.Sin(t*math.Pi/0.45))) * 16 * float32(1-t/0.9)
		} else {
			delete(s.dockBounces, i)
		}
	}
	return cx, cy, size
}

// dockArea 绘制 Dock 画布并处理事件。
func (s *Shell) dockArea(c *cuigo.Ctx) {
	// 画布占满底部整行（宽度 GROW），高 dockH + 上下留白
	res := c.Canvas("dock", -1, dockH+dockPad*2, func(pc *cuigo.Ctx, r cuigo.Rect) {
		s.paintDock(pc)
	})
	// 画布横跨整个窗口宽度，画布相对坐标 == 窗口横坐标
	s.dockMouseX = res.Mouse.X
	if res.Hovered || res.Pressed {
		c.RequestRedraw() // 放大动画需要连续帧
	}
	if res.Clicked {
		if idx := s.hitDock(res.Mouse.X, res.Mouse.Y); idx >= 0 {
			s.dockBounces[idx] = time.Now()
			if a := s.dockApps[idx]; a.Run != nil {
				a.Run(s, c)
			}
		}
	}
}

// paintDock 绘制 Dock：阴影 + 半透明底板 + 图标 + 分隔线 + 运行点。
func (s *Shell) paintDock(pc *cuigo.Ctx) {
	r := s.dockGeometry()
	pc.DrawShadow(cuigo.Rect{X: r.X, Y: r.Y + 2, W: r.W, H: r.H},
		cuigo.CuiCorners{Tl: 20, Tr: 20, Br: 20, Bl: 20}, 18, 2,
		cuigo.Vec2{Y: 6}, cuigo.RGBA(0x66000000))
	pc.DrawRectBorder(r, cuigo.CuiCorners{Tl: 20, Tr: 20, Br: 20, Bl: 20},
		cuigo.RGBA(0x88222226), cuigo.RGBA(0x50FFFFFF), 1)

	n := len(s.dockApps)
	for i := range n {
		cx, cy, size := s.dockIconCenter(i)
		app := s.dockApps[i]
		col := cuigo.RGB(0xFFFFFF)
		if app.Label == "废纸篓" {
			col = cuigo.RGBA(0xC8D0D8FF)
		}
		pc.DrawIcon(app.Glyph, cuigo.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size},
			size*0.72, col)
	}
	// 分隔线：废纸篓（最后一项）之前，macOS 习惯
	if n > 1 {
		cx, _, size := s.dockIconCenter(n - 2)
		pc.DrawRect(cuigo.Rect{X: cx + size/2 + 7, Y: r.Y + 14, W: 1, H: dockH - 28},
			cuigo.CuiCorners{}, cuigo.RGBA(0x60FFFFFF))
	}
}

// hitDock 命中 Dock 图标。
func (s *Shell) hitDock(mx, my float32) int {
	for i := range s.dockApps {
		cx, cy, size := s.dockIconCenter(i)
		if mx >= cx-size/2-6 && mx <= cx+size/2+6 && my >= cy-size/2-6 && my <= cy+size/2+14 {
			return i
		}
	}
	return -1
}
