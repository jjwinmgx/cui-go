// Command themes demonstrates light/dark palettes and all accent colors.
package main

import (
	"github.com/jjwinmgx/cui-go"
)

var accentNames = []string{
	"中性", "紫罗兰", "蓝色", "绿色", "琥珀", "橙色", "珊瑚", "玫瑰",
}

var tones = []cuigo.Tone{
	cuigo.ToneNeutral, cuigo.ToneInfo, cuigo.ToneSuccess, cuigo.ToneWarning,
	cuigo.ToneDanger, cuigo.ToneViolet, cuigo.ToneTeal, cuigo.ToneRose,
	cuigo.ToneAccent,
}

var toneNames = []string{
	"中性", "信息", "成功", "警告", "危险", "紫罗兰", "青色", "玫瑰", "强调",
}

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:  "CUI Go · 主题与色彩",
		Width:  980,
		Height: 760,
	})
	if err != nil {
		panic(err)
	}

	themeIdx := int(cuigo.ThemeLight)
	accentIdx := int(cuigo.AccentBlue)

	app.Run(func(ui *cuigo.UI) {
		ui.Column(func() {
			ui.Heading("主题与色彩", 1)
			ui.Secondary("切换明暗主题与强调色，观察所有语义色")

			ui.Card(func() {
				ui.Label("外观")
				ui.Segmented("theme", []string{"浅色", "深色"}, &themeIdx,
					cuigo.ID("theme-mode"), cuigo.OnChange(func(c cuigo.Change) {
						app.SetTheme(cuigo.Theme(c.Int))
					}))
				ui.Select("accent", accentNames, &accentIdx,
					cuigo.Label("强调色"), cuigo.ID("accent-select"),
					cuigo.OnChange(func(c cuigo.Change) {
						app.SetAccent(cuigo.Accent(c.Int))
					}))
			}, cuigo.Pad(18), cuigo.Gap(12))

			ui.Card(func() {
				ui.Label("语义色")
				ui.Row(func() {
					for i, tone := range tones {
						ui.Badge(toneNames[i], cuigo.WithTone(tone), cuigo.Solid(true))
					}
				}, cuigo.Gap(6), cuigo.Wrap(true))
				ui.Row(func() {
					for i, tone := range tones {
						ui.Progress(0.35+float32(i)*0.07,
							cuigo.WithTone(tone), cuigo.ShowValue(true))
					}
				}, cuigo.Gap(8))
			}, cuigo.Pad(18), cuigo.Gap(12))

			ui.Card(func() {
				ui.Label("表面与状态")
				ui.Row(func() {
					ui.Card(func() {
						ui.Text("普通表面")
					}, cuigo.Pad(14))
					ui.Card(func() {
						ui.Text("弱化表面")
					}, cuigo.Pad(14), cuigo.Muted(true))
					ui.Card(func() {
						ui.Text("选中表面")
					}, cuigo.Pad(14), cuigo.Selected(true))
				}, cuigo.Gap(10))
				ui.Row(func() {
					ui.Button("主要按钮", cuigo.Variant(cuigo.ButtonPrimary))
					ui.Button("次要按钮", cuigo.Variant(cuigo.ButtonSecondary))
					ui.Button("危险按钮", cuigo.Variant(cuigo.ButtonDanger))
					ui.Alert("这是一个信息提示", cuigo.WithTone(cuigo.ToneInfo))
				}, cuigo.Gap(8))
			}, cuigo.Pad(18), cuigo.Gap(12))
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()), cuigo.Pad(24), cuigo.Gap(14))
	})
}
