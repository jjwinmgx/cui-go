// Command basics demonstrates text, icons, buttons, avatars, badges,
// status tags, timelines, list items and empty states.
package main

import (
	"strconv"

	"github.com/jjwinmgx/cui-go"
)

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:  "CUI Go · 基础组件",
		Width:  1000,
		Height: 760,
	})
	if err != nil {
		panic(err)
	}

	clicks := 0
	chip := true
	status := cuigo.TagInProgress

	app.Run(func(ui *cuigo.UI) {
		ui.Column(func() {
			ui.Heading("基础组件", 1)
			ui.Secondary("文本、图标、按钮、头像、徽章、状态与列表")

			ui.Separator()

			ui.Card(func() {
				ui.Label("文本样式")
				ui.Text("正文文本：CUI 是一个即时模式 GUI 库。")
				ui.Secondary("次级文本：适合说明性内容。")
				ui.Muted("弱化文本：时间戳、辅助信息。")
				ui.Row(func() {
					ui.Text("行内代码 ")
					ui.Code("ui.Button(\"OK\")")
					ui.Text("  快捷键 ")
					ui.Kbd("⌘K")
					ui.Text("  链接 ")
					ui.Link("文档", cuigo.OnClick(func() { clicks++ }))
				}, cuigo.Gap(6))
			}, cuigo.Pad(16), cuigo.Gap(8))

			ui.Card(func() {
				ui.Label("图标与按钮")
				ui.Row(func() {
					ui.Icon(cuigo.IconSparkles, 22)
					ui.Icon(cuigo.IconBell, 22)
					ui.Icon(cuigo.IconDownload, 22)
					ui.Icon(cuigo.IconSettings, 22)
					ui.Icon(cuigo.IconMoon, 22)
				}, cuigo.Gap(14))

				ui.Row(func() {
					ui.Button("默认", cuigo.OnClick(func() { clicks++ }))
					ui.Button("主要", cuigo.Variant(cuigo.ButtonPrimary),
						cuigo.OnClick(func() { clicks++ }))
					ui.Button("描边", cuigo.Variant(cuigo.ButtonOutline),
						cuigo.OnClick(func() { clicks++ }))
					ui.Button("危险", cuigo.Variant(cuigo.ButtonDanger),
						cuigo.OnClick(func() { clicks++ }))
					ui.Button("禁用", cuigo.Disabled(true))
				}, cuigo.Gap(8))

				ui.Row(func() {
					ui.IconButton(cuigo.IconPlus, cuigo.Tooltip("新建"),
						cuigo.OnClick(func() { clicks++ }))
					ui.IconButton(cuigo.IconSearch, cuigo.Tooltip("搜索"),
						cuigo.OnClick(func() { clicks++ }))
					ui.HoldButton("长按重置", cuigo.Duration(0.6),
						cuigo.OnClick(func() { clicks = 0 }))
				}, cuigo.Gap(8))

				ui.Secondary("点击次数：" + strconv.Itoa(clicks))
			}, cuigo.Pad(16), cuigo.Gap(10))

			ui.Box(func() {
				ui.Card(func() {
					ui.Label("头像与徽章")
					ui.Row(func() {
						ui.Avatar("李晓", cuigo.Value(34))
						ui.Avatar("Maya Chen", cuigo.Value(34))
						ui.Avatar("Alex", cuigo.Value(34))
						ui.AvatarGroup([]string{"Jonas", "Sam", "Kai", "Lin"},
							cuigo.Max(3), cuigo.Value(30))
					}, cuigo.Gap(8))

					ui.Row(func() {
						ui.Badge("默认")
						ui.Badge("成功", cuigo.WithTone(cuigo.ToneSuccess))
						ui.Badge("警告", cuigo.WithTone(cuigo.ToneWarning))
						ui.Badge("信息", cuigo.WithTone(cuigo.ToneInfo), cuigo.Dot(true))
						ui.Badge(" accent", cuigo.WithTone(cuigo.ToneAccent), cuigo.Solid(true))
					}, cuigo.Gap(6))

					ui.Row(func() {
						ui.StatusTag("进行中", cuigo.WithTagStatus(status),
							cuigo.WithTone(cuigo.ToneInfo))
						ui.StatusTag("已完成", cuigo.WithTagStatus(cuigo.TagSuccess),
							cuigo.WithTone(cuigo.ToneSuccess))
					}, cuigo.Gap(6))
				}, cuigo.Pad(16), cuigo.Gap(10))

				ui.Card(func() {
					ui.Label("时间线与列表")
					ui.TimelineItem("项目创建",
						cuigo.Description("3 分钟前"), cuigo.WithTone(cuigo.ToneAccent))
					ui.TimelineItem("首次部署",
						cuigo.Description("昨天 18:42"), cuigo.WithTone(cuigo.ToneSuccess))
					ui.TimelineItem("状态检查",
						cuigo.Description("2 天前"), cuigo.Bool(true))

					ui.Separator()
					ui.ListItem("设计评审", cuigo.Description("今天 15:00"),
						cuigo.Icon(cuigo.IconCheck), cuigo.Selected(true),
						cuigo.OnClick(func() { clicks++ }))
					ui.ListItem("发布 v1.6", cuigo.Description("明天"))
				}, cuigo.Pad(16), cuigo.Gap(8))
			}, cuigo.WithDirection(cuigo.DirectionGrid), cuigo.Gap(14))

			ui.Card(func() {
				ui.Row(func() {
					ui.Spinner(20)
					ui.Secondary("加载中…")
					ui.Spacer()
					ui.Chip("已订阅", &chip)
				}, cuigo.Gap(10))
				ui.EmptyState("暂无通知",
					cuigo.Description("有新动态时会显示在这里"),
					cuigo.Action("刷新"), cuigo.Icon(cuigo.IconBell))
			}, cuigo.Pad(16), cuigo.Gap(10))
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()),
			cuigo.Pad(24), cuigo.Gap(14))
	})
}
