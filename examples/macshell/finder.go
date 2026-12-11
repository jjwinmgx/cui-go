package main

// 访达窗口：macOS 风格的文件浏览器。
// 窗口由 BoxEx 定位（PadTop/PadLeft），自定义标题栏画布（红绿灯 + 拖动），
// 内容区为侧边栏 + 文件列表（CUI Table）。

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	cuigo "github.com/jjwinmgx/cui-go"
)

const (
	finderTitleH float32 = 38
	finderSideW  float32 = 170
)

// Finder 是一个访达窗口的状态。
type Finder struct {
	x, y, w, h float32
	maximized  bool
	saveX, saveY, saveW, saveH float32

	// 导航
	dir    string
	history []string
	histIdx int

	// 视图
	rows  []FileRow
	loading bool

	// 标题栏拖动
	dragOn   bool
	dragMX, dragMY, dragX0, dragY0 float32

	// 列表选择与双击
	sel     int
	selRow  int
	lastRow time.Time
}

// FileRow 是列表一行。
type FileRow struct {
	Name  string
	Dir   bool
	Size  int64
	Mtime time.Time
	Path  string
}

// NewFinder 在默认位置打开目录。
func NewFinder(dir string) *Finder {
	f := &Finder{x: 120, y: 80, w: 860, h: 540, selRow: -1, sel: -1}
	f.load(dir)
	return f
}

// navigate 跳转目录并记入历史。
func (f *Finder) navigate(dir string) {
	f.load(dir)
}

// load 读取目录内容。
func (f *Finder) load(dir string) {
	f.dir = dir
	if f.histIdx < 0 || f.histIdx >= len(f.history) || f.history[f.histIdx] != dir {
		f.history = append(f.history, dir)
		f.histIdx = len(f.history) - 1
	}
	f.sel, f.selRow = -1, -1
	ents, err := os.ReadDir(dir)
	f.rows = f.rows[:0]
	if err != nil {
		return
	}
	for _, e := range ents {
		if e.Name()[0] == '.' {
			continue
		}
		full := filepath.Join(dir, e.Name())
		row := FileRow{Name: e.Name(), Dir: e.IsDir(), Path: full}
		if !e.IsDir() {
			if st, err := e.Info(); err == nil {
				row.Size = st.Size()
				row.Mtime = st.ModTime()
			}
		}
		f.rows = append(f.rows, row)
	}
	sort.Slice(f.rows, func(i, j int) bool {
		if f.rows[i].Dir != f.rows[j].Dir {
			return f.rows[i].Dir
		}
		return f.rows[i].Name < f.rows[j].Name
	})
}

// back / forward 历史导航。
func (f *Finder) back() {
	if f.histIdx > 0 {
		f.histIdx--
		f.load(f.history[f.histIdx])
	}
}

func (f *Finder) forward() {
	if f.histIdx < len(f.history)-1 {
		f.histIdx++
		f.load(f.history[f.histIdx])
	}
}

// ---------------------------------------------------------------- 绘制

// drawFinder 绘制访达窗口（由 Shell.Frame 调用）。
func (s *Shell) drawFinder(c *cuigo.Ctx) {
	f := s.finder
	if f.maximized {
		f.x, f.y, f.w, f.h = 0, menubarH, s.w, s.h-menubarH
	}
	c.BoxEx(cuigo.BoxOptions{
		Dir: cuigo.DirectionRow, Width: cuigo.Fill(), Height: cuigo.Fill(),
		PadTop: f.y, PadLeft: f.x,
	}, func() {
		c.BoxEx(cuigo.BoxOptions{
			Dir: cuigo.DirectionColumn, Width: cuigo.Px(f.w), Height: cuigo.Px(f.h),
			Radius: 12, BG: cuigo.RGBA(0xFFF5F6F8), Border: 1,
			BorderColor: cuigo.RGBA(0x33000000),
		}, func() {
			s.finderTitleBar(c, f)
			s.finderToolbar(c, f)
			s.finderBody(c, f)
		})
	})
}

// finderTitleBar 标题栏画布：红绿灯 + 居中标题 + 拖动。
func (s *Shell) finderTitleBar(c *cuigo.Ctx, f *Finder) {
	title := filepath.Base(f.dir)
	res := c.Canvas("finder-title", f.w, finderTitleH, func(pc *cuigo.Ctx, r cuigo.Rect) {
		// 红绿灯
		lights := []struct {
			x    float32
			fill cuigo.Color
		}{
			{16, cuigo.RGB(0xFF5F57)},
			{38, cuigo.RGB(0xFEBC2E)},
			{60, cuigo.RGB(0x28C840)},
		}
		for _, l := range lights {
			pc.DrawCircle(cuigo.Vec2{X: r.X + l.x, Y: r.Y + finderTitleH/2}, 6.5, l.fill)
		}
		// 标题
		pc.DrawText(0, 13, cuigo.Vec2{X: r.X + (r.W-float32(len([]rune(title)))*7) / 2, Y: r.Y + 13},
			cuigo.RGB(0x333333), title, len(title))
	})
	// 红绿灯命中
	if res.Clicked {
		mx := res.Mouse.X
		switch {
		case mx < 26:
			s.finder = nil // 关闭
			return
		case mx < 48:
			s.finder = nil // 最小化（暂同关闭）
			return
		case mx < 70:
			f.maximized = !f.maximized // 最大化
			if f.maximized {
				f.saveX, f.saveY, f.saveW, f.saveH = f.x, f.y, f.w, f.h
			} else {
				f.x, f.y, f.w, f.h = f.saveX, f.saveY, f.saveW, f.saveH
			}
			return
		}
	}
	// 拖动（点住标题栏空白处）
	if res.Pressed {
		if !f.dragOn {
			f.dragOn = true
			f.dragMX, f.dragMY = res.Mouse.X, res.Mouse.Y
			f.dragX0, f.dragY0 = f.x, f.y
		}
		f.x = f.dragX0 + res.Mouse.X - f.dragMX
		f.y = f.dragY0 + res.Mouse.Y - f.dragMY
		if f.x < -f.w+120 {
			f.x = -f.w + 120
		}
		if f.x > s.w-60 {
			f.x = s.w - 60
		}
		if f.y < menubarH-6 {
			f.y = menubarH - 6
		}
		if f.y > s.h-60 {
			f.y = s.h - 60
		}
	} else {
		f.dragOn = false
	}
}

// finderToolbar 工具栏：返回 / 前进 / 面包屑。
func (s *Shell) finderToolbar(c *cuigo.Ctx, f *Finder) {
	c.BoxEx(cuigo.BoxOptions{Dir: cuigo.DirectionRow, Pad: 8, Gap: 8}, func() {
		if c.Button("‹") {
			f.back()
		}
		if c.Button("›") {
			f.forward()
		}
		c.Separator()
		// 面包屑：点击某段跳到该层级
		segs := pathSegments(f.dir)
		r := c.PathBar("finder-path", segs)
		if r.Clicked >= 0 && r.Clicked < len(segs) {
			f.load(joinSegments(segs[:r.Clicked+1]))
		}
	})
}

// finderBody 侧边栏 + 文件列表。
func (s *Shell) finderBody(c *cuigo.Ctx, f *Finder) {
	c.BoxEx(cuigo.BoxOptions{Dir: cuigo.DirectionRow, Pad: 0, Gap: 0}, func() {
		// 侧边栏
		c.BoxEx(cuigo.BoxOptions{
			Dir: cuigo.DirectionColumn, Width: cuigo.Px(finderSideW), Height: cuigo.Fill(),
			Pad: 10, Gap: 4, BG: cuigo.RGBA(0xFFF0F1F3),
		}, func() {
			c.Muted("个人收藏")
			for _, q := range quickDirs() {
				if c.Button(q.name) {
					f.navigate(q.path)
				}
			}
			c.Separator()
			c.Muted("位置")
			if c.Button("主文件夹") {
				f.navigate(homeDir())
			}
			if c.Button("桌面") {
				f.navigate(filepath.Join(homeDir(), "Desktop"))
			}
			if c.Button("下载") {
				f.navigate(filepath.Join(homeDir(), "Downloads"))
			}
		})
		// 文件列表
		c.BoxEx(cuigo.BoxOptions{Dir: cuigo.DirectionColumn, Width: cuigo.Fill(),
			Height: cuigo.Fill(), Pad: 0}, func() {
			s.finderTable(c, f)
		})
	})
}

// finderTable 文件列表（名称 / 修改日期 / 大小）。
func (s *Shell) finderTable(c *cuigo.Ctx, f *Finder) {
	scrollW := f.w - finderSideW
	c.BoxEx(cuigo.BoxOptions{Dir: cuigo.DirectionColumn, Width: cuigo.Px(scrollW),
		Height: cuigo.Fill(), Pad: 4}, func() {
		c.Scroll(func() {
			c.Table("finder-files", []cuigo.CuiTableColumn{
				{Title: "名称", Width: cuigo.Fill()},
				{Title: "修改日期", Width: cuigo.Px(140)},
				{Title: "大小", Width: cuigo.Px(90)},
			}, func() {
				for i, row := range f.rows {
					if c.TableRow(i == f.sel) {
						now := time.Now()
						if f.selRow == i && now.Sub(f.lastRow) < 500*time.Millisecond {
							s.openFileRow(f, row) // 双击
						} else {
							f.selRow, f.lastRow = i, now
						}
					}
					c.TableCellText(row.Name)
					c.TableCellText(row.Mtime.Format("2006-01-02 15:04"))
					c.TableCellText(sizeText(row.Size, row.Dir))
				}
			})
		})
	})
}

// openFileRow 双击打开一行：目录则导航，文件则交系统。
func (s *Shell) openFileRow(f *Finder, row FileRow) {
	if row.Dir {
		f.load(row.Path)
	} else {
		shellOpen(row.Path)
	}
}

func sizeText(size int64, dir bool) string {
	if dir {
		return "--"
	}
	switch {
	case size < 1024:
		return fmt.Sprintf("%d B", size)
	case size < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	case size < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	default:
		return fmt.Sprintf("%.2f GB", float64(size)/(1024*1024*1024))
	}
}

// displayPath 把绝对路径转成以 ~ 开头的短路径显示。
func displayPath(p string) string {
	h := homeDir()
	if h != "" && len(p) >= len(h) && p[:len(h)] == h {
		return "~" + p[len(h):]
	}
	return p
}

// pathSegments 把路径拆成面包屑段（~ 开头）。
func pathSegments(p string) []string {
	disp := displayPath(p)
	var out []string
	cur := ""
	for _, r := range disp {
		if r == '/' || r == '\\' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
		} else {
			cur += string(r)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// joinSegments 由面包屑段重建路径（段 0 为主文件夹名“~”）。
func joinSegments(segs []string) string {
	h := homeDir()
	if len(segs) == 0 {
		return h
	}
	if segs[0] == "~" {
		rest := segs[1:]
		p := h
		for _, s := range rest {
			p = filepath.Join(p, s)
		}
		return p
	}
	p := ""
	for _, s := range segs {
		p = filepath.Join(p, s)
	}
	return p
}
