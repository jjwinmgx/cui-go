// Command charts demonstrates all bound chart widgets.
// Set CUI_CHART_ONLY=line|bar|donut|radar|heat|gauge|waffle to isolate one.
package main

import (
	"os"

	"github.com/jjwinmgx/cui-go"
)

var months = []string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月"}

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:  "CUI Go · 图表",
		Width:  1080,
		Height: 900,
	})
	if err != nil {
		panic(err)
	}

	line := []cuigo.Series{
		{Name: "安装量", Values: []float32{32, 45, 41, 58, 66, 61, 78, 86}},
		{Name: "注册量", Values: []float32{18, 24, 30, 28, 39, 44, 52, 61}},
	}
	bar := []cuigo.Series{
		{Name: "部署次数", Values: []float32{12, 18, 15, 24, 31, 27, 35, 42}},
	}
	radar := []cuigo.Series{
		{Name: "当前", Values: []float32{82, 71, 90, 64, 78}},
		{Name: "上季度", Values: []float32{68, 75, 62, 70, 60}},
	}
	heat := []float32{
		3, 6, 2, 8, 5, 7, 1, 4,
		5, 2, 9, 4, 7, 3, 6, 2,
		1, 4, 7, 3, 8, 5, 2, 9,
		6, 8, 3, 5, 2, 7, 4, 1,
	}
	axes := []string{"性能", "稳定性", "功能", "文档", "体验"}

	only := os.Getenv("CUI_CHART_ONLY")
	show := func(name string) bool { return only == "" || only == name }

	app.Run(func(ui *cuigo.UI) {
		ui.Column(func() {
			ui.Heading("图表", 1)
			ui.Secondary("折线 · 柱状 · 圆环 · 热力 · 雷达 · 仪表 · Waffle")

			ui.Scroll(func() {
				if show("line") {
					ui.Card(func() {
						ui.Label("折线图")
						ui.LineChart("line", line, cuigo.Items(months...),
							cuigo.ChartHeight(190))
					}, cuigo.Pad(16), cuigo.Gap(8))
				}
				if show("bar") {
					ui.Card(func() {
						ui.Label("柱状图")
						ui.BarChart("bar", bar, cuigo.Items(months...),
							cuigo.ChartHeight(190))
					}, cuigo.Pad(16), cuigo.Gap(8))
				}
				if show("donut") {
					ui.Card(func() {
						ui.Label("圆环图")
						ui.DonutChart("donut", []float32{42, 28, 18, 12},
							[]string{"桌面", "移动", "平板", "其他"},
							cuigo.ChartHeight(190))
					}, cuigo.Pad(16), cuigo.Gap(8))
				}
				if show("radar") {
					ui.Card(func() {
						ui.Label("雷达图")
						ui.RadarChart("radar", radar, axes,
							cuigo.Value(210), cuigo.MaxValue(100))
					}, cuigo.Pad(16), cuigo.Gap(8))
				}
				if show("heat") {
					ui.Card(func() {
						ui.Label("热力图")
						ui.Heatmap("heat", []cuigo.Series{
							{Name: "一", Values: heat[0:8]},
							{Name: "二", Values: heat[8:16]},
							{Name: "三", Values: heat[16:24]},
							{Name: "四", Values: heat[24:32]},
						}, cuigo.Value(26),
							cuigo.Items("一", "二", "三", "四", "五", "六", "日", "周"))
					}, cuigo.Pad(16), cuigo.Gap(8))
				}
				if show("gauge") {
					ui.Card(func() {
						ui.Label("径向仪表")
						ui.Row(func() {
							ui.RadialGauge("gauge1", 76, 0, 100,
								cuigo.Label("健康度"), cuigo.ChartHeight(150))
							ui.RadialGauge("gauge2", 43, 0, 100,
								cuigo.Label("错误率"), cuigo.ChartHeight(150))
						}, cuigo.Gap(12))
					}, cuigo.Pad(16), cuigo.Gap(8))
				}
				if show("waffle") {
					ui.Card(func() {
						ui.Label("Waffle 图")
						ui.Waffle("waffle", []cuigo.VizItem{
							{Label: "已完成", Value: 52},
							{Label: "进行中", Value: 28},
							{Label: "待处理", Value: 20},
						}, cuigo.Value(14))
					}, cuigo.Pad(16), cuigo.Gap(8))
				}
			}, cuigo.Gap(14))
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()), cuigo.Pad(24), cuigo.Gap(12))
	})
}
