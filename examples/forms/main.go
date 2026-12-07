// Command forms demonstrates every text, number, selection and date control.
package main

import (
	"fmt"

	"github.com/jjwinmgx/cui-go"
)

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:  "CUI Go · 表单控件",
		Width:  1060,
		Height: 820,
	})
	if err != nil {
		panic(err)
	}

	name := ""
	email := ""
	query := ""
	tags := "Go, CUI, 即时模式"
	notes := "在这里输入多行备注……"
	amount := 128.5
	count := 12.0
	volume := float32(60)
	dial := float32(35)
	subscribed := true
	weekly := false
	featureA := true
	featureB := false
	choice := 0
	view := 0
	tab := 0
	rating := 4
	due := cuigo.Date{Year: 2026, Month: 12, Day: 20}
	hour, minute := 14, 30
	selected := []bool{true, false, true}

	app.Run(func(ui *cuigo.UI) {
		ui.Column(func() {
			ui.Heading("表单控件", 1)
			ui.Secondary("输入 · 数值 · 选择 · 日期时间")

			ui.Scroll(func() {
				ui.Box(func() {
					ui.Card(func() {
						ui.Label("文本输入")
						ui.Input("name", &name, cuigo.Label("姓名"),
							cuigo.Placeholder("你的名字"))
						ui.Input("email", &email, cuigo.Label("邮箱"),
							cuigo.Icon(cuigo.IconMail), cuigo.Placeholder("name@example.com"))
						ui.Search("query", &query, cuigo.Placeholder("搜索…"))
						ui.TagInput("tags", &tags, cuigo.Label("标签"),
							cuigo.MaxTags(6))
						ui.Textarea("notes", &notes, cuigo.Label("备注"))
					}, cuigo.Pad(16), cuigo.Gap(10))

					ui.Card(func() {
						ui.Label("数值输入")
						ui.Number("count", &count, 0, 1000,
							cuigo.Label("数量"), cuigo.Step(1), cuigo.Decimals(0))
						ui.Money("amount", &amount, cuigo.Label("预算"),
							cuigo.Description("¥"), cuigo.Decimals(2))
						ui.Slider("音量", &volume, 0, 100, cuigo.ShowValue(true))
						ui.Knob("dial", &dial, 0, 100,
							cuigo.Label("旋钮"), cuigo.Value(82), cuigo.Unit("%"))
					}, cuigo.Pad(16), cuigo.Gap(10))
				}, cuigo.WithDirection(cuigo.DirectionGrid), cuigo.Gap(14))

				ui.Box(func() {
					ui.Card(func() {
						ui.Label("布尔选择")
						ui.Switch("邮件通知", &subscribed,
							cuigo.Description("接收产品与安全提醒"))
						ui.Checkbox("每周摘要", &weekly)
						ui.Chip("功能 A", &featureA)
						ui.Chip("功能 B", &featureB)
						ui.MultiSelect("features", []string{"搜索", "导出", "协作", "审计"},
							selected, cuigo.Label("启用模块"))
					}, cuigo.Pad(16), cuigo.Gap(10))

					ui.Card(func() {
						ui.Label("单项选择")
						ui.Select("priority", []string{"低", "中", "高", "紧急"}, &choice,
							cuigo.Label("优先级"))
						ui.Segmented("view", []string{"列表", "看板", "网格"}, &view)
						ui.Tabs("tabs", []string{"详情", "动态", "备注"}, &tab)
						ui.Rating("rating", &rating, 5)
						ui.Secondary(fmt.Sprintf("视图 %d · 标签 %d · 评分 %d",
							view+1, tab+1, rating))
					}, cuigo.Pad(16), cuigo.Gap(10))
				}, cuigo.WithDirection(cuigo.DirectionGrid), cuigo.Gap(14))

				ui.Card(func() {
					ui.Label("日期与时间")
					ui.Row(func() {
						ui.DatePicker("due", &due, cuigo.Label("截止日期"))
						ui.TimePicker("time", &hour, &minute, cuigo.Label("提醒时间"))
					}, cuigo.Gap(16))
					ui.Secondary(fmt.Sprintf("当前：%04d-%02d-%02d %02d:%02d",
						due.Year, due.Month, due.Day, hour, minute))
				}, cuigo.Pad(16), cuigo.Gap(10))
			}, cuigo.Gap(14))
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()), cuigo.Pad(24), cuigo.Gap(12))
	})
}
