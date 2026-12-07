// Command overlays demonstrates dialogs, sheets, popovers, menus,
// toasts, alerts and confirmation widgets.
package main

import (
	"github.com/jjwinmgx/cui-go"
)

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:  "CUI Go · 浮层组件",
		Width:  1000,
		Height: 760,
	})
	if err != nil {
		panic(err)
	}

	dialogOpen := false
	sheetOpen := false
	toastCount := 0
	showToast := false
	showAlert := false
	action := 0
	tags := []string{"复制", "移动", "归档"}

	app.Run(func(ui *cuigo.UI) {
		if showToast {
			toastCount++
			showToast = false
		}
		if showAlert {
			showAlert = false
		}

		ui.Column(func() {
			ui.Heading("浮层组件", 1)
			ui.Secondary("对话框 · 侧边栏 · 弹出层 · 菜单 · 通知")

			ui.Card(func() {
				ui.Label("模态与侧边")
				ui.Row(func() {
					ui.Button("打开对话框", cuigo.Variant(cuigo.ButtonPrimary),
						cuigo.OnClick(func() { dialogOpen = true }))
					ui.Button("打开侧栏",
						cuigo.OnClick(func() { sheetOpen = true }))
					ui.Button("显示 Toast",
						cuigo.OnClick(func() { showToast = true }))
					ui.Button("显示 Alert",
						cuigo.OnClick(func() { showAlert = true }))
				}, cuigo.Gap(8))
				ui.Secondary("已触发 Toast：" + string(rune('0'+toastCount%10)))
			}, cuigo.Pad(18), cuigo.Gap(12))

			ui.Card(func() {
				ui.Label("菜单与弹出层")
				ui.Row(func() {
					ui.Menu("文件", func() {
						ui.MenuItem("新建", cuigo.Icon(cuigo.IconPlus),
							cuigo.Tooltip("⌘N"), cuigo.OnClick(func() { action = 1 }))
						ui.MenuItem("打开", cuigo.Icon(cuigo.IconSearch))
						ui.MenuItem("保存", cuigo.Icon(cuigo.IconDownload),
							cuigo.OnClick(func() { action = 2 }))
					}, cuigo.Variant(cuigo.ButtonSecondary))

					ui.Menu("编辑", func() {
						ui.MenuItem("撤销")
						ui.MenuItem("重做")
					})

					ui.SplitButton("更多操作", tags, &action,
						cuigo.Variant(cuigo.ButtonOutline))
					ui.ConfirmButton("删除项目",
						cuigo.Description("确认删除"), cuigo.Variant(cuigo.ButtonDanger))
				}, cuigo.Gap(8))

				ui.Secondary(fmtAction(action))
			}, cuigo.Pad(18), cuigo.Gap(12))

			ui.Card(func() {
				ui.Label("确认弹出层")
				ui.Row(func() {
					ui.Button("危险操作", cuigo.Variant(cuigo.ButtonDanger))
					ui.ConfirmPopover("confirm-danger", "确认删除？",
						"此操作不可撤销。", "删除", cuigo.Bool(true))
				}, cuigo.Gap(10))
			}, cuigo.Pad(18), cuigo.Gap(10))

			if showToast {
				ui.Toast("操作已完成", cuigo.Description("第 "+itoa(toastCount)+" 次"),
					cuigo.WithTone(cuigo.ToneSuccess), cuigo.Action("查看"))
			}
			if showAlert {
				ui.Alert("请注意", cuigo.Description("示例告警内容"),
					cuigo.WithTone(cuigo.ToneWarning), cuigo.Icon(cuigo.IconBell))
			}
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()), cuigo.Pad(24), cuigo.Gap(14))

		ui.Dialog("新建项目", &dialogOpen, func() {
			ui.Label("项目名称")
			ui.Input("project-name", nil, cuigo.Placeholder("例如：CUI Go Demo"))
			ui.Select("project-type", []string{"应用", "库", "工具"}, nil)
			ui.Row(func() {
				ui.Button("取消", cuigo.OnClick(func() { dialogOpen = false }))
				ui.Button("创建", cuigo.Variant(cuigo.ButtonPrimary),
					cuigo.OnClick(func() { dialogOpen = false }))
			}, cuigo.Gap(8))
		}, cuigo.Description("填写信息后创建项目"), cuigo.BarHeight(460))

		ui.Sheet("通知中心", &sheetOpen, func() {
			ui.TimelineItem("部署成功", cuigo.Description("刚刚"),
				cuigo.WithTone(cuigo.ToneSuccess))
			ui.TimelineItem("代码审查", cuigo.Description("1 小时前"))
			ui.TimelineItem("新成员加入", cuigo.Description("昨天"))
			ui.Button("关闭", cuigo.OnClick(func() { sheetOpen = false }))
		}, cuigo.WithSide(cuigo.SideRight), cuigo.BarHeight(380))
	})
}

func fmtAction(a int) string {
	switch a {
	case 0:
		return "尚未选择操作"
	case 1:
		return "最近操作：新建"
	case 2:
		return "最近操作：保存"
	default:
		return "最近操作：第 " + itoa(a) + " 项"
	}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
