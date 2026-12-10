package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catChoice() []Demo {
	return []Demo{
		{
			Name: "checkbox", Title: "复选框",
			Desc: "单个布尔选项的复选框。",
			Hint: "点击勾选；布尔值写回并返回是否变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Checkbox("同意服务条款", &s.chk)
				return s.respond("checkbox", fmt.Sprintf("变化=%s，勾选=%s", yesno(r), onoff(s.chk)))
			},
		},
		{
			Name: "switch", Title: "开关",
			Desc: "表示开/关状态的滑动开关，适合设置项。",
			Hint: "点击切换；布尔值写回并返回是否变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Switch("开关示例", &s.sw)
				return s.respond("switch", fmt.Sprintf("变化=%s，状态=%s", yesno(r), onoff(s.sw)))
			},
		},
		{
			Name: "radio", Title: "单选按钮",
			Desc: "一组互斥选项，同一变量绑定多个 radio。",
			Hint: "点击任一选项；选中的序号写回 int。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				changed := false
				changed = c.Radio("低", &s.radioVal, 0) || changed
				changed = c.Radio("中", &s.radioVal, 1) || changed
				changed = c.Radio("高", &s.radioVal, 2) || changed
				return s.respond("radio", fmt.Sprintf("变化=%s，选中=%d", yesno(changed), s.radioVal))
			},
		},
		{
			Name: "radio_group", Title: "单选组",
			Desc: "一次调用生成整组单选按钮。",
			Hint: "点击选项；下标写回并返回是否变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []string{"每周", "每月", "每季度"}
				r := c.RadioGroup("radio-group-demo", items, &s.radioGroupIdx)
				return s.respond("radio_group", fmt.Sprintf("变化=%s，选择=%s",
					yesno(r), idxName(items, s.radioGroupIdx)))
			},
		},
		{
			Name: "radio_cards", Title: "卡片单选",
			Desc: "带标题、说明与图标的卡片式单选，适合方案选择。",
			Hint: "点击卡片；下标写回并返回是否变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				choices := []cuigo.CuiChoice{
					{Title: "轻量方案", Description: "适合小团队快速上线"},
					{Title: "标准方案", Description: "均衡成本与能力", Badge: "推荐"},
					{Title: "旗舰方案", Description: "高可用与专属支持"},
				}
				r := c.RadioCards("radio-cards-demo", choices, &s.radioCardIdx)
				return s.respond("radio_cards", fmt.Sprintf("变化=%s，选择=%s",
					yesno(r), idxName([]string{"轻量方案", "标准方案", "旗舰方案"}, s.radioCardIdx)))
			},
		},
		{
			Name: "select", Title: "下拉选择",
			Desc: "点击展开的单项选择列表。",
			Hint: "打开下拉并选择；下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []string{"设计", "开发", "测试", "运维", "产品"}
				r := c.Select("select-demo", items, &s.selectIdx)
				return s.respond("select", fmt.Sprintf("变化=%s，选择=%s",
					yesno(r), idxName(items, s.selectIdx)))
			},
		},
		{
			Name: "segmented", Title: "分段控件",
			Desc: "少量互斥选项的横向分段切换。",
			Hint: "点击分段；下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []string{"日", "周", "月"}
				r := c.Segmented("segmented-demo", items, &s.segmentedIdx)
				return s.respond("segmented", fmt.Sprintf("变化=%s，选择=%s",
					yesno(r), idxName(items, s.segmentedIdx)))
			},
		},
		{
			Name: "tabs", Title: "页签",
			Desc: "内容分页切换的标签栏。",
			Hint: "点击页签；下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []string{"概览", "明细", "设置"}
				r := c.Tabs("tabs-demo", items, &s.tabsIdx)
				return s.respond("tabs", fmt.Sprintf("变化=%s，选择=%s",
					yesno(r), idxName(items, s.tabsIdx)))
			},
		},
		{
			Name: "tab_bar", Title: "带图标的页签",
			Desc: "每个页签可带图标与徽标，适合编辑器与工作区。",
			Hint: "点击页签；下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []cuigo.CuiTabBarItem{
					{Icon: cuigo.IconFile, Label: "代码"},
					{Icon: cuigo.IconSettings, Label: "配置"},
					{Icon: cuigo.IconBell, Label: "通知", Badge: 3},
				}
				r := c.TabBar("tabbar-demo", items, &s.tabBarSel)
				return s.respond("tab_bar", fmt.Sprintf("变化=%s，选择=%d", yesno(r), s.tabBarSel))
			},
		},
		{
			Name: "wheel_picker", Title: "滚轮选择",
			Desc: "滚动式选择器，适合移动端风格的少量选项。",
			Hint: "上下滚动并点击确认；下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []string{"1 天", "7 天", "30 天", "90 天"}
				r := c.WheelPicker("wheel-demo", items, &s.wheelIdx)
				return s.respond("wheel_picker", fmt.Sprintf("变化=%s，选择=%s",
					yesno(r), idxName(items, s.wheelIdx)))
			},
		},
		{
			Name: "multi_select", Title: "多选列表",
			Desc: "一次选择多项的列表，每项一个布尔值。",
			Hint: "点击条目切换勾选；布尔切片被就地修改。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []string{"搜索", "导出", "协作", "审计", "通知"}
				r := c.MultiSelect("multi-demo", items, s.multiSel)
				sel := 0
				for _, v := range s.multiSel {
					if v {
						sel++
					}
				}
				return s.respond("multi_select", fmt.Sprintf("变化=%s，已选 %d 项", yesno(r), sel))
			},
		},
		{
			Name: "toggle_group", Title: "多选按钮组",
			Desc: "一排可独立开关的按钮，用于筛选与格式切换。",
			Hint: "点击按钮切换；布尔切片被就地修改。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				labels := []string{"粗体", "斜体", "下划线", "删除线"}
				r := c.ToggleGroup("toggle-demo", labels, s.toggleValues)
				return s.respond("toggle_group", fmt.Sprintf("变化=%s，状态=%v", yesno(r), s.toggleValues))
			},
		},
		{
			Name: "rating", Title: "评分",
			Desc: "五角星评分控件，返回当前分值。",
			Hint: "点击星星；分值写回 int。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Rating("rating-demo", &s.rating, 5)
				return s.respond("rating", fmt.Sprintf("变化=%s，评分=%d/5", yesno(r), s.rating))
			},
		},
		{
			Name: "aspect_picker", Title: "纵横比选择",
			Desc: "画布、图片与视频的常用比例快选。",
			Hint: "点击比例卡片；下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.AspectPicker("比例", &s.aspectIdx)
				return s.respond("aspect_picker", fmt.Sprintf("变化=%s，下标=%d", yesno(r), s.aspectIdx))
			},
		},
		{
			Name: "model_picker", Title: "模型选择",
			Desc: "带说明与徽标的模型下拉，适合 AI 应用。",
			Hint: "打开列表并选择；下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ModelPicker("model-demo", s.models, &s.modelSel)
				return s.respond("model_picker", fmt.Sprintf("变化=%s，模型=%s",
					yesno(r), idxName([]string{"MiniMax-M4", "MiniMax-M4-Lite", "MiniMax-M4-Reasoning"}, s.modelSel)))
			},
		},
		{
			Name: "theme_switcher", Title: "主题切换",
			Desc: "在浅色、深色与跟随系统之间切换主题。",
			Hint: "选择主题；模式写回 int。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ThemeSwitcher(&s.themeMode, true)
				return s.respond("theme_switcher", fmt.Sprintf("变化=%s，模式=%d", yesno(r), s.themeMode))
			},
		},
		{
			Name: "theme_toggle", Title: "明暗切换",
			Desc: "一键在明暗主题之间切换的小按钮。",
			Hint: "点击切换；返回是否变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ThemeToggle()
				return s.respond("theme_toggle", fmt.Sprintf("切换=%s，当前模式=%d", yesno(r), s.themeMode))
			},
		},
	}
}
