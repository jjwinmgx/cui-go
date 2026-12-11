//go:build !windows

package main

// macOS 开发机上的占位实现：界面可在本机截图自检，文件操作走真实目录。

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	cuigo "github.com/jjwinmgx/cui-go"
)

func platformInit() {}

func platformEnterShellMode(app *cuigo.App) {}

func platformToggleFullscreen(app *cuigo.App) {}

func systemWallpaperPath() string {
	// macOS 桌面图不在文件系统里直接暴露；返回空走内置渐变或 -wallpaper。
	return ""
}

func shellOpen(path string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", path).Start()
	}
	return exec.Command("xdg-open", path).Start()
}

func lockWorkStation() {}

func powerAction(action string) {}

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

func desktopDirs() []string { return []string{filepath.Join(homeDir(), "Desktop")} }

func startMenuDirs() []string {
	if runtime.GOOS == "darwin" {
		return []string{"/Applications", "/System/Applications"}
	}
	return nil
}

func computerPath() string { return "/" }

func recycleBinPath() string { return homeDir() + "/.Trash" }

func openTerminal() error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", "-a", "Terminal").Start()
	}
	return exec.Command("xterm").Start()
}

func openInFileManager(path string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", path).Start()
	}
	return shellOpen(path)
}
