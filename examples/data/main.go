// Command data demonstrates tables, code/JSON/Markdown views, trees,
// metrics, progress and readouts.
package main

import (
	"github.com/jjwinmgx/cui-go"
)

const markdown = `# 发布说明

## v1.6.0

- **新增** Go 绑定与分主题示例
- **改进** 中文字体回退与日期本地化
- **修复** 深色主题下的表格对比度

> 详见 README。
`

const code = `package main

import "fmt"

func main() {
    fmt.Println("Hello, CUI + Go")
}
`

const jsonText = `{
  "name": "cuigo",
  "version": "1.6.0",
  "platforms": ["darwin", "linux", "windows"],
  "features": {"cjk": true, "charts": true}
}`

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:  "CUI Go · 数据展示",
		Width:  1080,
		Height: 860,
	})
	if err != nil {
		panic(err)
	}

	treeOpen := true
	bannerOpen := true

	app.Run(func(ui *cuigo.UI) {
		ui.Column(func() {
			ui.Heading("数据展示", 1)
			ui.Secondary("表格 · 代码 · JSON · Markdown · 树 · 指标")

			ui.Banner("这是一个可关闭的提示条", &bannerOpen,
				cuigo.WithTone(cuigo.ToneInfo), cuigo.Icon(cuigo.IconBell))

			ui.Scroll(func() {
				ui.Box(func() {
					ui.Card(func() {
						ui.Label("项目表格")
						ui.Table("projects",
							[]string{"项目", "负责人", "状态", "进度"},
							[][]string{
								{"CUI Workbench", "李晓", "运行中", "86%"},
								{"API Gateway", "Maya", "构建中", "54%"},
								{"Dashboard", "Alex", "已完成", "100%"},
								{"Mobile App", "Sam", "规划中", "12%"},
							}, cuigo.Height(cuigo.Px(190)),
							cuigo.Selected(true))
					}, cuigo.Pad(16), cuigo.Gap(8))

					ui.Card(func() {
						ui.Label("指标")
						ui.Row(func() {
							ui.Metric("安装量", "57,204", cuigo.Delta(12.4))
							ui.Metric("活跃用户", "12,891", cuigo.Delta(7.3))
							ui.Metric("构建时长", "3分42秒", cuigo.Delta(-17.6),
								cuigo.LowerIsBetter(true))
						}, cuigo.Gap(12))
						ui.Progress(0.72, cuigo.Label("总体进度"),
							cuigo.WithTone(cuigo.ToneSuccess), cuigo.ShowValue(true))
						ui.Readout("延迟", "24 ms", cuigo.Unit("p95"),
							cuigo.WithTone(cuigo.ToneSuccess))
						ui.Counter("counter", 128431, cuigo.Description("总请求数"))
						ui.Countdown("countdown", 3600, cuigo.Description("距离下一轮刷新"))
					}, cuigo.Pad(16), cuigo.Gap(10))
				}, cuigo.WithDirection(cuigo.DirectionGrid), cuigo.Gap(14))

				ui.Box(func() {
					ui.Card(func() {
						ui.Label("代码")
						ui.CodeBlock("code", code, cuigo.Lang("go"),
							cuigo.Title("main.go"), cuigo.Bool(true))
						ui.JsonView("json", jsonText, cuigo.Level(2))
					}, cuigo.Pad(16), cuigo.Gap(10))

					ui.Card(func() {
						ui.Label("Markdown")
						ui.Markdown("md", markdown)
						ui.Tree("src/", &treeOpen, func() {
							ui.ListItem("main.go", cuigo.Description("2.4 KB"))
							ui.ListItem("ui.go", cuigo.Description("11.8 KB"))
						}, cuigo.Icon(cuigo.IconGrid3x3))
					}, cuigo.Pad(16), cuigo.Gap(10))
				}, cuigo.WithDirection(cuigo.DirectionGrid), cuigo.Gap(14))
			}, cuigo.Gap(14))
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()), cuigo.Pad(24), cuigo.Gap(12))
	})
}
