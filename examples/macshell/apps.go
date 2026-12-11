package main

// 应用清单：启动台 / Spotlight / Dock 的数据源。
// Windows 上枚举开始菜单的 .lnk（全体用户 + 当前用户），.lnk 可直接由
// ShellExecute 启动；macOS 开发机上枚举 /Applications 的 .app。

import (
	"os"
	"path/filepath"
	"strings"
)

// AppInfo 是启动台与 Spotlight 里的一个可启动项。
type AppInfo struct {
	Name string // 显示名（去扩展名）
	Path string // 可执行路径（.lnk / .app / .url）
	Dir  bool
	// 首字母与色相：启动台磁贴用名字首字符做图标的近似
	Letter rune
	Hue    uint32
}

var appCache []AppInfo

var stopWords = map[string]bool{"uninstall": true, "卸载": true, "帮助": true, "help": true}

// listApps 惰性枚举所有应用，缓存结果。
func listApps() []AppInfo {
	if appCache != nil {
		return appCache
	}
	seen := map[string]bool{}
	for _, dir := range startMenuDirs() {
		if dir == "" {
			continue
		}
		filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d == nil {
				return nil // 单个目录读不了就跳过
			}
			name := d.Name()
			lower := strings.ToLower(name)
			// macOS 的 .app 是目录包；Windows 的 .lnk/.url 是文件
			if d.IsDir() {
				if strings.HasSuffix(lower, ".app") {
					base := strings.TrimSuffix(name, ".app")
					if !seen[base] {
						seen[base] = true
						appCache = append(appCache, AppInfo{
							Name:   base,
							Path:   path,
							Letter: firstLetter(base),
							Hue:    hashHue(base),
						})
					}
				}
				return nil
			}
			if !strings.HasSuffix(lower, ".lnk") && !strings.HasSuffix(lower, ".url") {
				return nil
			}
			base := strings.TrimSuffix(name, filepath.Ext(name))
			if stopWords[strings.ToLower(base)] {
				return nil
			}
			if seen[base] {
				return nil
			}
			seen[base] = true
			appCache = append(appCache, AppInfo{
				Name:   base,
				Path:   path,
				Letter: firstLetter(base),
				Hue:    hashHue(base),
			})
			return nil
		})
	}
	// 排序：按名称，让启动台字母序排列
	for i := 1; i < len(appCache); i++ {
		for j := i; j > 0 && appCache[j-1].Name > appCache[j].Name; j-- {
			appCache[j-1], appCache[j] = appCache[j], appCache[j-1]
		}
	}
	return appCache
}

// searchApps 按子串过滤应用名（不区分大小写）。
func searchApps(q string) []AppInfo {
	q = strings.ToLower(q)
	if q == "" {
		return nil
	}
	var out []AppInfo
	for _, a := range listApps() {
		if strings.Contains(strings.ToLower(a.Name), q) {
			out = append(out, a)
			if len(out) >= 12 {
				break
			}
		}
	}
	return out
}

// firstLetter 取名称里的第一个字符（拉丁字母 / 汉字皆可）。
func firstLetter(s string) rune {
	for _, r := range s {
		if r > 32 {
			return r
		}
	}
	return '?'
}

// hashHue 由名字产生稳定的色相（0..359）。
func hashHue(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h % 360
}
