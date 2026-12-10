package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catSliders() []Demo {
	return []Demo{
		{
			Name: "slider", Title: "滑块",
			Desc: "在最小与最大值之间连续调节的单值滑块。",
			Hint: "拖动滑块；值写回 float32。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Slider("强度", &s.sliderV, 0, 1)
				return s.respond("slider", fmt.Sprintf("变化=%s，值=%.2f", yesno(r), s.sliderV))
			},
		},
		{
			Name: "range_slider", Title: "区间滑块",
			Desc: "用两个手柄选择一个数值区间。",
			Hint: "拖动两端手柄；上下限写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.RangeSlider("区间", &s.rangeLo, &s.rangeHi, 0, 1)
				return s.respond("range_slider", fmt.Sprintf("变化=%s，区间=[%.2f, %.2f]",
					yesno(r), s.rangeLo, s.rangeHi))
			},
		},
		{
			Name: "ratio_slider", Title: "比例滑块",
			Desc: "在两段文字之间分配比例的滑块，适合分栏与对比。",
			Hint: "拖动中间手柄；比例写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.RatioSlider("EDIT", "PREVIEW", &s.ratioV)
				return s.respond("ratio_slider", fmt.Sprintf("变化=%s，比例=%.0f%%", yesno(r), s.ratioV*100))
			},
		},
		{
			Name: "knob", Title: "旋钮",
			Desc: "圆形旋钮，适合音量、增益等连续参数。",
			Hint: "按住拖动旋转；值写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Knob("knob-demo", &s.knobV, 0, 100)
				return s.respond("knob", fmt.Sprintf("变化=%s，值=%.0f", yesno(r), s.knobV))
			},
		},
		{
			Name: "fader", Title: "推子",
			Desc: "调音台风格的垂直推子。",
			Hint: "上下拖动推子；值写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Fader("fader-demo", &s.faderV, 0, 1)
				return s.respond("fader", fmt.Sprintf("变化=%s，值=%.2f", yesno(r), s.faderV))
			},
		},
		{
			Name: "scrub", Title: "拖拽数值",
			Desc: "左右拖动即可增减的数值标签，适合紧凑布局。",
			Hint: "按住左右拖动；值写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Scrub("偏移", &s.scrubV, -100, 100)
				return s.respond("scrub", fmt.Sprintf("变化=%s，值=%.1f", yesno(r), s.scrubV))
			},
		},
		{
			Name: "ruler_slider", Title: "刻度滑块",
			Desc: "带刻度与吸附的滑块，适合时间轴与精确参数。",
			Hint: "拖动滑块并参考刻度；值写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.RulerSlider("位置", &s.rulerV, 0, 1)
				return s.respond("ruler_slider", fmt.Sprintf("变化=%s，值=%.2f", yesno(r), s.rulerV))
			},
		},
		{
			Name: "gradient_slider", Title: "渐变滑块",
			Desc: "滑块轨道填充渐变，用于色温、湿度等连续量。",
			Hint: "拖动滑块；值写回并返回动作码。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.GradientSlider("渐变", &s.gradV, 0, 1)
				return s.respond("gradient_slider", fmt.Sprintf("动作=%d，值=%.2f", r, s.gradV))
			},
		},
		{
			Name: "histogram_slider", Title: "直方图区间",
			Desc: "在数据直方图上拖选区间，适合日志与延迟分析。",
			Hint: "拖动两端选择区间；上下界写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.HistogramSlider("延迟分布", s.histBins, &s.histLo, &s.histHi, 0, 1)
				return s.respond("histogram_slider", fmt.Sprintf("变化=%s，区间=[%.2f, %.2f]",
					yesno(r), s.histLo, s.histHi))
			},
		},
		{
			Name: "step_slider", Title: "步进滑块",
			Desc: "按固定档位变化的滑块，适合等级与离散参数。",
			Hint: "拖动滑块；整数值写回并返回动作码。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.StepSlider("档位", &s.stepV, 0, 10)
				return s.respond("step_slider", fmt.Sprintf("动作=%d，档位=%d", r, s.stepV))
			},
		},
		{
			Name: "level_meter", Title: "电平表",
			Desc: "多段电平指示，适合音量与信号强度。",
			Hint: "数值变化时点亮不同段；返回是否变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.LevelMeter("level-demo", s.levels)
				return s.respond("level_meter", fmt.Sprintf("变化=%s，电平段=%d", yesno(r), len(s.levels)))
			},
		},
		{
			Name: "pattern_meter", Title: "组成条",
			Desc: "多个命名分量组成的横向占比条。",
			Hint: "悬停查看分量；返回被悬停的分量下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.PatternMeter("pattern-demo", s.meterParts)
				return s.respond("pattern_meter", fmt.Sprintf("悬停=%d，分量=%d", r, len(s.meterParts)))
			},
		},
		{
			Name: "context_meter", Title: "上下文用量",
			Desc: "显示已用与上限的紧凑用量条，适合模型上下文。",
			Hint: "数值变化时条的填充随之变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.ContextMeter("context-demo", s.ctxUsed, s.ctxLimit)
				return s.respond("context_meter", fmt.Sprintf("已用 %.0f / 上限 %.0f", s.ctxUsed, s.ctxLimit))
			},
		},
		{
			Name: "waveform", Title: "波形",
			Desc: "音频波形的峰值显示与播放进度。",
			Hint: "点击波形跳转；进度写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				peaks := []float32{0.2, 0.5, 0.8, 0.4, 0.9, 0.3, 0.6, 0.7, 0.2, 0.5}
				r := c.Waveform("waveform-demo", peaks, &s.waveProgress)
				return s.respond("waveform", fmt.Sprintf("变化=%s，进度=%.0f%%", yesno(r), s.waveProgress*100))
			},
		},
		{
			Name: "radial_gauge", Title: "径向仪表",
			Desc: "圆环式刻度仪表，适合百分比与速率。",
			Hint: "数值变化时指针与弧线随之变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.RadialGauge("radial-demo", s.radialV, 0, 100)
				return s.respond("radial_gauge", fmt.Sprintf("当前=%.0f/100", s.radialV))
			},
		},
	}
}
