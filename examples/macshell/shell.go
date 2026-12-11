package main

// Shell 是 macshell 的全局状态与每帧调度（RunDirect 直接 API）。
//
// 层次（Stack）：
//   1. 壁纸 Canvas
//   2. 桌面骨架 Column：菜单栏 → 桌面画布 → Dock
//   3. 访达窗口（打开时）
//   4. 启动台 / Spotlight 浮层（打开时）
//   5. Toast 由 CUI 自身浮层管理

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	cuigo "github.com/jjwinmgx/cui-go"
)

// Shell 承载全部桌面状态。
type Shell struct {
	app      *cuigo.App
	Windowed bool

	WallpaperPath string

	// 窗口逻辑尺寸（每帧刷新）
	w, h float32

	// 壁纸
	wallTex *cuigo.Texture

	// 视图状态
	overlay     string // "" | "launchpad" | "spotlight"
	finder      *Finder
	setupOnce  sync.Once

	// 桌面
	deskItems []DeskItem
	deskSel   int // -1 无选中
	lastClick  time.Time
	lastIdx    int
	deskDirty  bool

	// Dock
	dockApps    []DockApp
	dockBounces map[int]time.Time // 项索引 → 弹跳开始时刻
	dockMouseX  float32         // 上帧鼠标 x（画布相对）

	// Spotlight
	spotQuery  string
	spotSel    int
	spotFocus  bool

	// 启动台
	launchPage  int
	launchQuery string

	// 时钟与帧率
	clock     time.Time
	frames    uint64
	fpsMark   time.Time
	fps       float64
}

// DeskItem 是桌面上的一个图标项。
type DeskItem struct {
	Name   string
	Dir    bool
	Path   string // 空为特殊项
	Special string // "" | "computer" | "trash" | "home"
}

// DockApp 是 Dock 上的一个应用槽位。
type DockApp struct {
	Glyph string
	Label string
	Run   func(s *Shell, c *cuigo.Ctx)
}

// NewShell 创建界面状态并装配 Dock。
func NewShell(app *cuigo.App) *Shell {
	s := &Shell{
		app:         app,
		deskSel:     -1,
		lastIdx:     -1,
		dockBounces: map[int]time.Time{},
	}
	s.dockApps = s.defaultDock()
	return s
}

func (s *Shell) defaultDock() []DockApp {
	return []DockApp{
		{iconFolder, "访达", func(s *Shell, c *cuigo.Ctx) { s.openFinder(homeDir()) }},
		{iconGrid, "启动台", func(s *Shell, c *cuigo.Ctx) { s.toggleLaunchpad() }},
		{iconGlobe, "浏览器", func(s *Shell, c *cuigo.Ctx) { shellOpen("https://www.bing.com") }},
		{iconMail, "邮件", func(s *Shell, c *cuigo.Ctx) { shellOpen("mailto:") }},
		{iconMusic, "音乐", func(s *Shell, c *cuigo.Ctx) { s.openFinder(filepath.Join(homeDir(), "Music")) }},
		{iconCamera, "照片", func(s *Shell, c *cuigo.Ctx) { s.openFinder(filepath.Join(homeDir(), "Pictures")) }},
		{iconSettings, "系统设置", func(s *Shell, c *cuigo.Ctx) { shellOpen("ms-settings:") }},
		{iconTerminal, "终端", func(s *Shell, c *cuigo.Ctx) { openTerminal() }},
		{iconTrash, "废纸篓", func(s *Shell, c *cuigo.Ctx) { openInFileManager(recycleBinPath()) }},
	}
}

// ---------------------------------------------------------------- 帧调度

// Frame 是 RunDirect 的帧回调。
func (s *Shell) Frame(c *cuigo.Ctx) {
	s.setupOnce.Do(s.setup)
	s.beginFrame(c)

	c.BoxEx(cuigo.BoxOptions{
		Dir: cuigo.DirectionStack, Width: cuigo.Fill(), Height: cuigo.Fill(),
	}, func() {
		s.paintWallpaper(c)
		s.desktopSkeleton(c)
		if s.finder != nil {
			s.drawFinder(c)
		}
		s.drawOverlay(c)
	})
}

// beginFrame 刷新尺寸、时钟与帧率。
func (s *Shell) beginFrame(c *cuigo.Ctx) {
	if fc := c.FrameCount(); s.frames == 0 {
		s.frames, s.fpsMark = fc, time.Now()
	} else if d := time.Since(s.fpsMark); d >= time.Second {
		s.fps = float64(fc-s.frames) / d.Seconds()
		s.frames, s.fpsMark = fc, time.Now()
	}
	s.clock = time.Now()
	w, h := s.appSize()
	s.w, s.h = float32(w), float32(h)
}

func (s *Shell) appSize() (int, int) {
	w, h := s.app.Size()
	if w <= 0 {
		return 1280, 800
	}
	return w, h
}

// setup 首帧执行：接管全屏、加载壁纸、全局热键。
func (s *Shell) setup() {
	if !s.Windowed {
		platformEnterShellMode(s.app)
	}
	s.loadWallpaper()
	s.refreshDesktop()

	// 全局热键（输入层拦截，比 Shortcut 更可靠，浮层打开时也生效）
	// 调试钩子：环境变量直接进入某视图（截图自检用）
	switch os.Getenv("MS_VIEW") {
	case "launchpad":
		s.overlay = "launchpad"
	case "spotlight":
		s.overlay = "spotlight"
	case "finder":
		dir := os.Getenv("MS_DIR")
		if dir == "" {
			dir = homeDir()
		}
		s.finder = NewFinder(dir)
	}

	s.app.SetInputHandler(func(e cuigo.InputEvent) bool {
		if e.Kind != cuigo.InputKey || !e.Down {
			return false
		}
		const modCtrl = 1 << 1 // CUI_MOD_CTRL
		switch {
		case e.Key == int(cuigo.KeyEscape):
			if s.overlay != "" {
				s.overlay = ""
				return true
			}
			if s.finder != nil {
				s.finder = nil
				return true
			}
			s.app.Quit()
			return true
		case e.Key == int(cuigo.KeySpace) && e.Mods == modCtrl:
			s.toggleSpotlight()
			return true
		case e.Key == int(cuigo.KeyF4):
			s.toggleLaunchpad()
			return true
		case e.Key == int(cuigo.KeyF11):
			platformToggleFullscreen(s.app)
			return true
		}
		return false
	})
}

// toggleLaunchpad 切换启动台浮层。
func (s *Shell) toggleLaunchpad() {
	if s.overlay == "launchpad" {
		s.overlay = ""
	} else {
		s.overlay = "launchpad"
		s.launchQuery = ""
		s.launchPage = 0
	}
}

// toggleSpotlight 切换聚焦搜索浮层。
func (s *Shell) toggleSpotlight() {
	if s.overlay == "spotlight" {
		s.overlay = ""
	} else {
		s.overlay = "spotlight"
		s.spotQuery, s.spotSel = "", 0
	}
}

// openFinder 打开（或聚焦到新目录）访达窗口。
func (s *Shell) openFinder(dir string) {
	if s.finder == nil {
		s.finder = NewFinder(dir)
		s.overlay = ""
		return
	}
	s.finder.navigate(dir)
}

// refreshDesktop 重读桌面目录。
func (s *Shell) refreshDesktop() {
	s.deskItems = s.deskItems[:0]
	s.deskItems = append(s.deskItems,
		DeskItem{Name: "此电脑", Special: "computer", Path: computerPath()},
		DeskItem{Name: homeBase(), Special: "home", Path: homeDir()},
		DeskItem{Name: "废纸篓", Special: "trash", Path: recycleBinPath()},
	)
	for _, dir := range desktopDirs() {
		ents, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if e.Name()[0] == '.' {
				continue
			}
			full := filepath.Join(dir, e.Name())
			s.deskItems = append(s.deskItems, DeskItem{
				Name: e.Name(),
				Dir:  e.IsDir(),
				Path: full,
			})
		}
	}
	s.deskSel = -1
}

func homeBase() string {
	h := filepath.Base(homeDir())
	if h == "" || h == "/" || h == "." {
		return "主文件夹"
	}
	return h
}

// ---------------------------------------------------------------- 壁纸

func (s *Shell) loadWallpaper() {
	w, h := s.appSize()
	tw, th := w*2, h*2
	if tw > 4096 {
		tw = 4096
	}
	if th > 4096 {
		th = 4096
	}
	var rgba []byte
	switch {
	case s.WallpaperPath != "":
		rgba = decodeWallpaper(s.WallpaperPath, tw, th)
	case systemWallpaperPath() != "":
		rgba = decodeWallpaper(systemWallpaperPath(), tw, th)
	}
	if rgba == nil {
		rgba = gradientWallpaper(tw, th)
	}
	s.wallTex = s.app.NewTexture(tw, th, rgba)
}

// paintWallpaper 画布铺满窗口绘制壁纸。
func (s *Shell) paintWallpaper(c *cuigo.Ctx) {
	tex := s.wallTex
	if tex == nil {
		return
	}
	c.Canvas("wallpaper", -1, -1, func(pc *cuigo.Ctx, r cuigo.Rect) {
		pc.DrawImage(tex.Handle(), r, cuigo.Rect{W: 1, H: 1},
			cuigo.CuiCorners{}, cuigo.RGB(0xFFFFFF))
	})
}

func fpsText(fps float64) string {
	if fps <= 0 {
		return "fps …"
	}
	return fmt.Sprintf("%.0f fps", fps)
}
