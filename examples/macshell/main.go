// macshell 是一个用 cui-go 构建的 Windows 桌面环境程序：以 macOS 的方式
// 组织桌面（顶部菜单栏、Dock、桌面图标），目标是在 Win11 64 位上以全屏壳
// 应用的形态取代 explorer 的桌面职责。
//
// 阶段 0：技术验证版——无边框全屏、DPI、壁纸、菜单栏、Dock 占位、中文渲染、
// 帧率测量。所有交互以 Toast 提示占位，实机验证通过后再进入阶段 1。
package main

import (
	"flag"
	"fmt"
	"os"

	cuigo "github.com/jjwinmgx/cui-go"
)

func main() {
	wallpaper := flag.String("wallpaper", "", "壁纸图片路径（png/jpg/bmp）；留空则读取系统壁纸，读取失败退回内置渐变")
	windowed := flag.Bool("windowed", false, "调试用：普通窗口模式，不接管全屏")
	flag.Parse()

	// Win32 平台准备（DPI 感知等；CUI 后端已自带，这里留作平台钩子）。
	platformInit()

	app, err := cuigo.New(cuigo.Config{
		Title:      "macshell",
		Width:      1280,
		Height:     800,
		MinWidth:   800,
		MinHeight:  600,
		Theme:      cuigo.ThemeLight,
		Accent:     cuigo.AccentBlue,
		Continuous: true, // 桌面壳常驻重绘：时钟与后续动效需要连续帧
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "macshell: 无法创建窗口：", err)
		os.Exit(1)
	}

	s := NewShell(app)
	s.WallpaperPath = *wallpaper
	s.Windowed = *windowed
	app.RunDirect(func(c *cuigo.Ctx) { s.Frame(c) })
}
