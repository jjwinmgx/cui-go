package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/jjwinmgx/cui-go"
)

var pageTitles = []string{"概览", "组件", "设置"}

type state struct {
	page      int
	clicks    int
	notify    bool
	weekly    bool
	compact   bool
	volume    float32
	name      string
	email     string
	tab       int
	segment   int
	selectIdx int
	rating    int
	theme     cuigo.Theme
	accent    cuigo.Accent
	themeIdx  int
	accentIdx int
	toastText string
}

func main() {
	s := state{
		notify:    true,
		volume:    68,
		name:      "李晓",
		email:     "alex@example.com",
		rating:    4,
		theme:     cuigo.ThemeLight,
		accent:    cuigo.AccentBlue,
		toastText: "欢迎使用 Go 绑定",
	}
	if v := os.Getenv("CUI_GO_PAGE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < len(pageTitles) {
			s.page = n
		}
	}
	if os.Getenv("CUI_GO_THEME") == "dark" {
		s.theme = cuigo.ThemeDark
	}

	app, err := cuigo.New(cuigo.Config{
		Title:     "CUI Go 工作台",
		Width:     1120,
		Height:    880,
		MinWidth:  720,
		MinHeight: 520,
		Theme:     s.theme,
		Accent:    s.accent,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	app.Run(func(ui *cuigo.UI) {
		ui.Row(func() {
			sidebar(ui, &s, app)
			ui.Column(func() {
				topbar(ui, &s, app)
				ui.Scroll(func() {
					switch s.page {
					case 0:
						overview(ui, &s)
					case 1:
						components(ui, &s)
					default:
						settings(ui, &s, app)
					}
				}, cuigo.ID("main"), cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()),
					cuigo.Pad(26), cuigo.Gap(18))
			}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()))
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()))
	})
}

func sidebar(ui *cuigo.UI, s *state, app *cuigo.App) {
	ui.Column(func() {
		ui.Row(func() {
			ui.Card(func() {
				ui.Text("CUI")
			}, cuigo.Width(cuigo.Px(52)), cuigo.Pad(8))
			ui.Column(func() {
				ui.Label("CUI Go 工作台")
				ui.Muted("Go bindings v0.1")
			})
		}, cuigo.Gap(10), cuigo.Pad(8), cuigo.WithAlign(cuigo.AlignCenter))

		ui.Gap(16)
		ui.NavSection("工作区")
		ui.NavItem("概览", cuigo.Icon(cuigo.IconSparkles),
			cuigo.Selected(s.page == 0), cuigo.OnClick(func() { s.page = 0 }))
		ui.NavItem("组件", cuigo.Icon(cuigo.IconGrid3x3),
			cuigo.Selected(s.page == 1), cuigo.OnClick(func() { s.page = 1 }))
		ui.NavItem("设置", cuigo.Icon(cuigo.IconSettings),
			cuigo.Selected(s.page == 2), cuigo.OnClick(func() { s.page = 2 }))

		ui.Spacer()
		ui.Card(func() {
			ui.Row(func() {
				ui.Badge("Go", cuigo.WithTone(cuigo.ToneAccent), cuigo.Solid(true))
				ui.Spacer()
				ui.Column(func() {
					ui.Muted("点击次数")
					ui.Text(strconv.Itoa(s.clicks))
				})
			}, cuigo.WithAlign(cuigo.AlignCenter))
			ui.Progress(0.72, cuigo.BarHeight(5))
			ui.Secondary("事件回调已连接")
			ui.Button("发送提示", cuigo.Variant(cuigo.ButtonOutline), cuigo.FullWidth(true),
				cuigo.OnClick(func() {
					s.toastText = "按钮点击已由 Go 回调处理"
					s.clicks++
				}))
		}, cuigo.Pad(14), cuigo.Gap(8), cuigo.Muted(true))
	}, cuigo.Width(cuigo.Px(236)), cuigo.Height(cuigo.Fill()), cuigo.Pad(14), cuigo.Gap(4))
}

func topbar(ui *cuigo.UI, s *state, app *cuigo.App) {
	ui.Column(func() {
		ui.Row(func() {
			ui.Column(func() {
				ui.Heading(pageTitles[s.page], 4)
				ui.Muted("用 Go 编写的即时模式界面")
			})
			ui.Spacer()
			ui.Button("搜索", cuigo.Icon(cuigo.IconSearch), cuigo.Variant(cuigo.ButtonOutline),
				cuigo.OnClick(func() { s.toastText = "命令面板将在后续版本提供" }))
			icon := cuigo.IconMoon
			if s.theme == cuigo.ThemeDark {
				icon = cuigo.IconSun
			}
			ui.Button("", cuigo.Icon(icon), cuigo.Tooltip("切换主题"),
				cuigo.OnClick(func() {
					if s.theme == cuigo.ThemeDark {
						s.theme = cuigo.ThemeLight
					} else {
						s.theme = cuigo.ThemeDark
					}
					app.SetTheme(s.theme)
				}))
			ui.Badge("李晓")
		}, cuigo.Pad(26), cuigo.Gap(12), cuigo.WithAlign(cuigo.AlignCenter))
		ui.Separator()
	}, cuigo.Height(cuigo.Px(68)))
}

func overview(ui *cuigo.UI, s *state) {
	ui.Row(func() {
		ui.Column(func() {
			ui.Heading("早上好，李晓", 2)
			ui.Secondary("这是 Go 绑定驱动的工作台概览")
		})
		ui.Spacer()
		ui.Button("新建报告", cuigo.Icon(cuigo.IconPlus), cuigo.Variant(cuigo.ButtonPrimary),
			cuigo.OnClick(func() { s.toastText = "报告已创建（Go 回调）" }))
	}, cuigo.WithAlign(cuigo.AlignCenter))

	ui.Row(func() {
		ui.Card(func() {
			ui.Metric("安装量", "57,204", cuigo.Delta(12.4), cuigo.Icon(cuigo.IconDownload))
		}, cuigo.Width(cuigo.Grow(1)), cuigo.Pad(18), cuigo.Gap(8))
		ui.Card(func() {
			ui.Metric("活跃用户", "12,891", cuigo.Delta(7.3), cuigo.Icon(cuigo.IconUsers))
		}, cuigo.Width(cuigo.Grow(1)), cuigo.Pad(18), cuigo.Gap(8))
		ui.Card(func() {
			ui.Metric("构建时长", "3分42秒", cuigo.Delta(-17.6),
				cuigo.LowerIsBetter(true), cuigo.Icon(cuigo.IconZap))
		}, cuigo.Width(cuigo.Grow(1)), cuigo.Pad(18), cuigo.Gap(8))
	}, cuigo.Gap(16), cuigo.Wrap(true))

	ui.Card(func() {
		ui.Label("服务状态")
		ui.Muted("所有组件都由 Go 侧描述，C shim 回放 CUI 宏绘制")
		ui.Separator()
		ui.Row(func() {
			ui.Badge("正常", cuigo.WithTone(cuigo.ToneSuccess), cuigo.Dot(true))
			ui.Badge("测试中", cuigo.WithTone(cuigo.ToneViolet), cuigo.Solid(true))
			ui.Badge("警告", cuigo.WithTone(cuigo.ToneWarning))
			ui.Spacer()
			ui.Text("回调次数：" + strconv.Itoa(s.clicks))
		}, cuigo.Gap(8), cuigo.Wrap(true))
		ui.Progress(0.68, cuigo.Label("资源用量"), cuigo.ShowValue(true), cuigo.BarHeight(8))
		ui.Alert("提示", cuigo.Description("点击左侧按钮或切换开关，事件会同步回到 Go。"),
			cuigo.WithTone(cuigo.ToneInfo))
	}, cuigo.Pad(20), cuigo.Gap(12))
}

func components(ui *cuigo.UI, s *state) {
	ui.Heading("组件", 2)
	ui.Secondary("按钮、输入、选择、反馈——Go API 与 CUI 组件一一对应")

	ui.Row(func() {
		ui.Card(func() {
			ui.Label("输入")
			ui.Input("name", &s.name, cuigo.Label("姓名"), cuigo.Placeholder("你的名字"))
			ui.Input("email", &s.email, cuigo.Label("邮箱"), cuigo.Icon(cuigo.IconMail))
			ui.Slider("音量", &s.volume, 0, 100, cuigo.ShowValue(true), cuigo.Range(0, 100))
			ui.Rating("rating", &s.rating, 5)
		}, cuigo.Width(cuigo.Grow(1)), cuigo.Pad(20), cuigo.Gap(14))

		ui.Card(func() {
			ui.Label("选择")
			ui.Switch("邮件通知", &s.notify, cuigo.Description("产品更新与安全提醒"))
			ui.Checkbox("每周摘要", &s.weekly)
			ui.Segmented("view", []string{"列表", "看板", "网格"}, &s.segment,
				cuigo.ID("view"), cuigo.OnChange(func(c cuigo.Change) {
					s.toastText = fmt.Sprintf("视图切换到第 %d 项", c.Int+1)
				}))
			ui.Select("accent", []string{"蓝色", "绿色", "琥珀", "玫瑰"}, &s.selectIdx,
				cuigo.ID("accent"), cuigo.Label("强调色"))
			tabNames := []string{"详情", "动态", "备注"}
			ui.Tabs("tabs", tabNames, &s.tab, cuigo.ID("tabs"))
			ui.Secondary("当前标签：" + tabNames[s.tab] + " / 第 " + strconv.Itoa(s.tab+1) + " 项")
		}, cuigo.Width(cuigo.Grow(1)), cuigo.Pad(20), cuigo.Gap(14))
	}, cuigo.Gap(16), cuigo.Wrap(true))
}

func settings(ui *cuigo.UI, s *state, app *cuigo.App) {
	ui.Heading("设置", 2)
	ui.Secondary("外观、资料与通知，全部由 Go 状态驱动")

	ui.Card(func() {
		ui.Label("外观")
		s.themeIdx = int(s.theme)
		ui.Segmented("theme-mode", []string{"浅色", "深色"}, &s.themeIdx,
			cuigo.ID("theme-mode"),
			cuigo.OnChange(func(c cuigo.Change) {
				s.theme = cuigo.Theme(c.Int)
				app.SetTheme(s.theme)
			}))
		s.accentIdx = int(s.accent)
		ui.Select("accent-setting", []string{"中性", "紫罗兰", "蓝色", "绿色", "琥珀"},
			&s.accentIdx, cuigo.ID("accent-setting"), cuigo.Label("强调色"),
			cuigo.OnChange(func(c cuigo.Change) {
				s.accent = cuigo.Accent(c.Int)
				app.SetAccent(s.accent)
			}))
	}, cuigo.Pad(20), cuigo.Gap(14))

	ui.Card(func() {
		ui.Label("个人资料")
		ui.Input("profile-name", &s.name, cuigo.Label("显示名称"))
		ui.Input("profile-email", &s.email, cuigo.Label("邮箱"))
		ui.Secondary("姓名：" + s.name + " · 邮箱：" + s.email)
	}, cuigo.Pad(20), cuigo.Gap(12))

	ui.Card(func() {
		ui.Label("通知")
		ui.Switch("邮件通知", &s.notify, cuigo.Description("接收产品与安全提醒"))
		ui.Checkbox("每周摘要", &s.weekly, cuigo.Description("每周一发送摘要"))
		ui.Button("重置演示数据", cuigo.Variant(cuigo.ButtonDanger),
			cuigo.Icon(cuigo.IconRotateCcw), cuigo.OnClick(func() {
				s.clicks = 0
				s.toastText = "演示数据已重置"
			}))
	}, cuigo.Pad(20), cuigo.Gap(12), cuigo.Muted(true))
}
