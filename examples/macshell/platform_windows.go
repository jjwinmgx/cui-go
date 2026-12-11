//go:build windows

package main

/*
#define UNICODE
#define _UNICODE
#include <windows.h>
#include <shellapi.h>

// 进入壳模式：去掉窗口边框，铺满主显示器并置顶（覆盖任务栏）。
// 退出时还原为普通可调窗口。
static void ms_shell_mode(HWND hwnd, int on) {
    LONG_PTR style = GetWindowLongPtrW(hwnd, GWL_STYLE);
    if (on)
        style &= ~(LONG_PTR)(WS_CAPTION | WS_THICKFRAME | WS_MINIMIZEBOX |
                             WS_MAXIMIZEBOX | WS_SYSMENU);
    else
        style |= WS_CAPTION | WS_THICKFRAME | WS_MINIMIZEBOX |
                 WS_MAXIMIZEBOX | WS_SYSMENU;
    SetWindowLongPtrW(hwnd, GWL_STYLE, style);
    int w = GetSystemMetrics(SM_CXSCREEN);
    int h = GetSystemMetrics(SM_CYSCREEN);
    HWND after = on ? HWND_TOPMOST : HWND_NOTOPMOST;
    if (on)
        SetWindowPos(hwnd, after, 0, 0, w, h, SWP_FRAMECHANGED | SWP_SHOWWINDOW);
    else
        SetWindowPos(hwnd, after, 100, 100, 1280, 800,
                     SWP_FRAMECHANGED | SWP_SHOWWINDOW);
}

// 以关联方式执行（file, parameters）。
static int ms_shell_exec(const wchar_t *file, const wchar_t *params) {
    HINSTANCE r = ShellExecuteW(NULL, L"open", file, params, NULL, SW_SHOWNORMAL);
    return (int)(intptr_t)r;
}

// SystemParametersInfoW 的四参数包装（cgo 无法传可变参函数）。
static inline BOOL systemParametersInfo(UINT action, UINT param, void *out, UINT flags) {
    return SystemParametersInfoW(action, param, out, flags);
}
*/
import "C"

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	cuigo "github.com/jjwinmgx/cui-go"
)

var shellMode bool

func platformInit() {}

func hwndOf(app *cuigo.App) C.HWND {
	p := app.NativeWindow()
	if p == nil {
		return nil
	}
	return (C.HWND)(p)
}

// platformEnterShellMode 接管全屏（无边框 + 置顶覆盖任务栏）。
func platformEnterShellMode(app *cuigo.App) {
	h := hwndOf(app)
	if h == nil {
		return
	}
	C.ms_shell_mode(h, 1)
	shellMode = true
}

// platformToggleFullscreen 切换壳模式与普通窗口（F11 调试热键）。
func platformToggleFullscreen(app *cuigo.App) {
	h := hwndOf(app)
	if h == nil {
		return
	}
	shellMode = !shellMode
	if shellMode {
		C.ms_shell_mode(h, 1)
	} else {
		C.ms_shell_mode(h, 0)
	}
}

// systemWallpaperPath 返回当前 Windows 壁纸的绝对路径。
func systemWallpaperPath() string {
	buf := make([]uint16, 1024)
	if C.systemParametersInfo(C.SPI_GETDESKWALLPAPER, C.UINT(len(buf)),
		unsafe.Pointer(&buf[0]), 0) == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func shellExec(file, params string) error {
	f, err := syscall.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	var p *uint16
	if params != "" {
		p, err = syscall.UTF16PtrFromString(params)
		if err != nil {
			return err
		}
	}
	r := C.ms_shell_exec((*C.wchar_t)(unsafe.Pointer(f)), (*C.wchar_t)(unsafe.Pointer(p)))
	if r <= 32 {
		return fmt.Errorf("ShellExecute %q: code %d", file, r)
	}
	return nil
}

// shellOpen 打开文件、目录、URL 或 shell: URI。
func shellOpen(path string) error { return shellExec(path, "") }

// lockWorkStation 立即锁屏（菜单栏“锁定屏幕”）。
func lockWorkStation() { C.LockWorkStation() }

// powerAction 执行 power 动作：shutdown / restart。
func powerAction(action string) {
	switch action {
	case "shutdown":
		shellExec("shutdown", "/s /t 0")
	case "restart":
		shellExec("shutdown", "/r /t 0")
	}
}

// homeDir 返回用户主目录。
func homeDir() string { return os.Getenv("USERPROFILE") }

// desktopDirs 返回桌面目录（用户桌面 + 公共桌面）。
func desktopDirs() []string {
	var dirs []string
	if h := homeDir(); h != "" {
		dirs = append(dirs, filepath.Join(h, "Desktop"))
	}
	if pub := os.Getenv("PUBLIC"); pub != "" {
		dirs = append(dirs, filepath.Join(pub, "Desktop"))
	}
	return dirs
}

// startMenuDirs 返回开始菜单快捷方式目录（全体用户 + 当前用户）。
func startMenuDirs() []string {
	return []string{
		filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows", "Start Menu", "Programs"),
		filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs"),
	}
}

// computerPath 是“此电脑”的 shell URI。
func computerPath() string { return "shell:MyComputerFolder" }

// recycleBinPath 是“废纸篓”的 shell URI。
func recycleBinPath() string { return "shell:RecycleBinFolder" }

// openTerminal 启动终端（Windows Terminal 若有则用之）。
func openTerminal() error {
	if err := shellExec("wt.exe", ""); err == nil {
		return nil
	}
	return shellExec("cmd.exe", "")
}

// openInFileManager 用资源管理器打开路径（访达之外的兜底）。
func openInFileManager(path string) error {
	return shellExec("explorer.exe", path)
}
