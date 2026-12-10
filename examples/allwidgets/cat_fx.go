package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catFX() []Demo {
	return []Demo{
		{
			Name: "gradient_text", Title: "渐变文字",
			Desc: "沿文字方向渐变着色的标题文字。",
			Hint: "无需交互；颜色随主题强调色变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.GradientText("让界面有呼吸感")
				return s.respond("gradient_text", "已绘制渐变文字")
			},
		},
		{
			Name: "shimmer_text", Title: "微光文字",
			Desc: "一道高光循环扫过文字的加载态标题。",
			Hint: "无需交互；动画由帧时间驱动。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.ShimmerText("正在生成报告…")
				return s.respond("shimmer_text", "已绘制微光文字")
			},
		},
		{
			Name: "text_reveal", Title: "文字揭示",
			Desc: "逐字揭示的文字动效，适合开场与强调。",
			Hint: "无需交互；随时间逐字出现。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.TextReveal("reveal-demo", "每一帧重新声明，文字随时间逐字显现。")
				return s.respond("text_reveal", "已绘制文字揭示")
			},
		},
		{
			Name: "typewriter", Title: "打字机",
			Desc: "逐字打出的文本，带光标闪烁。",
			Hint: "点击重新播放；返回是否播放完成。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Typewriter("type-demo", "这是一段由 Go 状态驱动的打字机文本。")
				return s.respond("typewriter", fmt.Sprintf("完成=%s", yesno(r)))
			},
		},
		{
			Name: "number_roll", Title: "数字滚动",
			Desc: "数字变化时逐位滚动的动效文本。",
			Hint: "数值变化时观察滚动效果。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.NumberRoll("roll-demo", fmt.Sprintf("%.0f", s.counterV))
				return s.respond("number_roll", fmt.Sprintf("当前数字 %.0f", s.counterV))
			},
		},
		{
			Name: "word_rotate", Title: "词语轮播",
			Desc: "在同一位置循环切换多个词语。",
			Hint: "无需交互；按间隔自动切换。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.WordRotate("word-demo", []string{"快速", "可靠", "可组合", "即时模式"}, 1.5)
				return s.respond("word_rotate", "已绘制词语轮播")
			},
		},
	}
}
