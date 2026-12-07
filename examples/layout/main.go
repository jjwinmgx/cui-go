// Command layout demonstrates rows, columns, boxes, cards, scrolling,
// split panes, toolbars and status bars.
package main

import (
	"fmt"

	"github.com/jjwinmgx/cui-go"
)

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:  "CUI Go · 布局系统",
		Width:  1080,
		Height: 780,
	})
	if err != nil {
		panic(err)
	}

	ratio := float32(0.42)
	columns := 2
	wrap := false

	app.Run(func(ui *cuigo.UI) {
		ui.Column(func() {
			ui.Heading("布局系统", 1)
			ui.Secondary("Row / Column / Box / Card / Scroll / Split / Toolbar")

			ui.Toolbar("toolbar", func() {
				ui.ToolButton(cuigo.IconPlus, cuigo.Tooltip("新建"))
				ui.ToolButton(cuigo.IconSearch, cuigo.Tooltip("搜索"))
				ui.ToolButton(cuigo.IconRotateCcw, cuigo.Tooltip("刷新"))
			})

			ui.Split("main-split", &ratio, func() {
				ui.Card(func() {
					ui.Label("左侧面板")
					ui.Secondary("拖动中间分隔条可以调整比例")
					ui.Segmented("dir", []string{"两列", "一列"}, &columns)
					ui.Switch("自动换行", &wrap)
					ui.Box(func() {
						for i := 0; i < 6; i++ {
							ui.Card(func() {
								ui.Text(fmt.Sprintf("卡片 %d", i+1))
								ui.Muted("Box 的子元素")
							}, cuigo.Pad(10))
						}
					}, cuigo.WithDirection(cuigo.DirectionGrid), cuigo.Gap(8), cuigo.Wrap(wrap))
				}, cuigo.Pad(14), cuigo.Gap(10))
			}, func() {
				ui.Scroll(func() {
					ui.Label("右侧可滚动区域")
					for i := 0; i < 18; i++ {
						ui.Row(func() {
							ui.Badge(fmt.Sprintf("%02d", i+1), cuigo.WithTone(cuigo.ToneInfo))
							ui.Text("滚动内容行 " + fmt.Sprint(i+1))
							ui.Spacer()
							ui.Muted("末尾")
						}, cuigo.Gap(8))
					}
				}, cuigo.Pad(14), cuigo.Gap(6))
			}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()))

			ui.StatusBar("status", func() {
				ui.StatusItem("就绪", cuigo.Icon(cuigo.IconCheck), cuigo.WithTone(cuigo.ToneSuccess))
				ui.StatusItem("Go 1.24", cuigo.WithTone(cuigo.ToneInfo))
				ui.StatusItem("UTF-8")
			})
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()), cuigo.Pad(20), cuigo.Gap(12))
	})
}
