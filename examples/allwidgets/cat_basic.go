package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catBasic() []Demo {
	return []Demo{
		{
			Name: "text", Title: "正文文本",
			Desc: "最基础的正文文本，用于段落与说明文字。",
			Hint: "无需交互；文本随窗口主题自动着色。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Text("这是一段正文文本。CUI 是即时模式 GUI 库：每一帧重新声明界面，控件直接读写你传入的状态。")
				return s.respond("text", "已绘制正文文本")
			},
		},
		{
			Name: "heading", Title: "标题",
			Desc: "带层级的大标题，level 1 最大，level 6 最小。",
			Hint: "无需交互；可切换 level 观察字号变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				for lvl := 1; lvl <= 4; lvl++ {
					c.Heading(fmt.Sprintf("第 %d 级标题", lvl), lvl)
				}
				return s.respond("heading", "已绘制 1–4 级标题")
			},
		},
		{
			Name: "label", Title: "标签",
			Desc: "比正文略重的标签文字，常用于表单字段名与列表项。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Label("字段名称")
				return s.respond("label", "已绘制标签")
			},
		},
		{
			Name: "secondary", Title: "次要文本",
			Desc: "颜色更淡的次要文本，用于辅助说明。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Secondary("次要说明文字")
				return s.respond("secondary", "已绘制次要文本")
			},
		},
		{
			Name: "muted", Title: "弱化文本",
			Desc: "最淡的文本，用于占位、提示与脚注。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Muted("弱化提示文字")
				return s.respond("muted", "已绘制弱化文本")
			},
		},
		{
			Name: "code", Title: "行内代码",
			Desc: "等宽字体的行内代码片段。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Code("cui_button_ex(ui, label, opts)")
				return s.respond("code", "已绘制行内代码")
			},
		},
		{
			Name: "kbd", Title: "按键提示",
			Desc: "把快捷键画成键盘按键的样子。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.Kbd("Ctrl")
					c.Kbd("Shift")
					c.Kbd("P")
				})
				return s.respond("kbd", "已绘制按键提示")
			},
		},
		{
			Name: "link", Title: "链接",
			Desc: "可点击的文本链接，点击当帧返回 true。",
			Hint: "点击链接；每次点击都会累计计数。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				clicked := c.Link("打开 CUI 仓库说明")
				if clicked {
					s.linkClicks++
				}
				return s.respond("link", fmt.Sprintf("本帧点击=%s，累计点击 %d 次", yesno(clicked), s.linkClicks))
			},
		},
		{
			Name: "icon", Title: "图标",
			Desc: "来自 CUI 内嵌 Lucide 字体的图标，可指定尺寸与颜色。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.Icon(cuigo.IconPlus, 18, cuigo.Color{})
					c.Icon(cuigo.IconSearch, 22, cuigo.Color{})
					c.Icon(cuigo.IconSparkles, 26, cuigo.RGB(0x8B5CF6))
					c.Icon(cuigo.IconShield, 30, cuigo.RGB(0x10B981))
				})
				return s.respond("icon", "已绘制 4 个不同尺寸与颜色的图标")
			},
		},
		{
			Name: "separator", Title: "分隔线",
			Desc: "一条水平分隔线，用于切分内容区块。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Label("上半部分")
				c.Separator()
				c.Label("下半部分")
				return s.respond("separator", "已绘制分隔线")
			},
		},
		{
			Name: "spacer", Title: "弹性空白",
			Desc: "占满剩余空间的空白，用于把内容推到两端。",
			Hint: "无需交互；观察两侧内容被推向两端。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.Label("左")
					c.Spacer()
					c.Label("右")
				})
				return s.respond("spacer", "已绘制弹性空白")
			},
		},
		{
			Name: "gap", Title: "固定间距",
			Desc: "固定高度的空白，用于在控件之间留白。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Label("上方")
				c.Gap(24)
				c.Label("下方（中间留 24 点）")
				return s.respond("gap", "已绘制 24 点间距")
			},
		},
		{
			Name: "tooltip", Title: "悬停提示",
			Desc: "给紧邻的前一个控件挂上悬停提示。",
			Hint: "把鼠标停在按钮上查看提示。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Button("悬停查看提示")
				c.Tooltip("这是挂在按钮上的提示文字")
				return s.respond("tooltip", "已为按钮挂上提示")
			},
		},
		{
			Name: "badge", Title: "徽标",
			Desc: "小圆角标签，用于数量、状态与分类标记。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.Badge("新")
					c.Badge("12")
					c.Badge("v0.2.0")
					c.Badge("已归档")
				})
				return s.respond("badge", "已绘制 4 个徽标")
			},
		},
		{
			Name: "avatar", Title: "头像",
			Desc: "按名字首字生成的头像。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.Avatar("林晓")
					c.Avatar("周航")
					c.Avatar("陈默")
				})
				return s.respond("avatar", "已绘制 3 个头像")
			},
		},
		{
			Name: "avatar_group", Title: "头像组",
			Desc: "一排头像，超出 maxVisible 的折叠成「+N」。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.AvatarGroup([]string{"林晓", "周航", "陈默", "苏杭", "沈青", "白露"}, 4, 32)
				return s.respond("avatar_group", "已绘制 6 人头像组，最多显示 4 个")
			},
		},
		{
			Name: "avatar_upload", Title: "头像上传",
			Desc: "点击后选择图片并写回纹理句柄，返回值表示本帧状态。",
			Hint: "点击头像选择图片；纹理句柄会被写回 image 指针。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.AvatarUpload("avatar-upload", "林晓", &s.avatarImage, 56)
				return s.respond("avatar_upload", fmt.Sprintf("返回值=%d，纹理句柄=%d", r, s.avatarImage))
			},
		},
		{
			Name: "metric", Title: "指标卡",
			Desc: "一个标签加一个大数字，用于关键指标展示。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.Metric("请求量", "12,480")
					c.Metric("错误率", "0.42%")
					c.Metric("P95 延迟", "186 ms")
				})
				return s.respond("metric", "已绘制 3 个指标卡")
			},
		},
		{
			Name: "readout", Title: "读数",
			Desc: "标签与数值并排的紧凑读数。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.Readout("帧率", "60 fps")
					c.Readout("显存", "128 MB")
				})
				return s.respond("readout", "已绘制 2 个读数")
			},
		},
		{
			Name: "dot_display", Title: "点阵显示",
			Desc: "用点阵渲染的短文本，适合看板与复古风格标题。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.DotDisplay("CUI GO")
				return s.respond("dot_display", "已绘制点阵文本")
			},
		},
		{
			Name: "loader", Title: "加载器",
			Desc: "不确定进度的加载动画。",
			Hint: "无需交互；动画持续播放。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Loader()
				return s.respond("loader", "加载动画播放中")
			},
		},
		{
			Name: "spinner", Title: "旋转指示器",
			Desc: "指定尺寸的旋转指示器。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.Spinner(16)
					c.Spinner(24)
					c.Spinner(36)
				})
				return s.respond("spinner", "已绘制 3 种尺寸的旋转指示器")
			},
		},
		{
			Name: "progress", Title: "进度条",
			Desc: "确定进度的进度条，取值 0..1。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Progress(0.25)
				c.Progress(0.6)
				c.Progress(1)
				return s.respond("progress", "已绘制 25% / 60% / 100% 三条进度条")
			},
		},
		{
			Name: "progress_ring", Title: "环形进度",
			Desc: "带标签的环形进度，用于仪表与完成度。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Row(func() {
					c.ProgressRing("构建", 0.72, 64)
					c.ProgressRing("测试", 0.35, 64)
				})
				return s.respond("progress_ring", "已绘制 2 个环形进度")
			},
		},
		{
			Name: "gauge", Title: "仪表",
			Desc: "半圆仪表盘，展示单一指标在量程中的位置。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Gauge("CPU 占用", 0.72, 120)
				return s.respond("gauge", "已绘制仪表盘（72%）")
			},
		},
		{
			Name: "meter", Title: "容量条",
			Desc: "已用/总量容量条，可带单位。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Meter("磁盘", s.meterUsed, s.meterTotal, "GB")
				return s.respond("meter", fmt.Sprintf("已用 %.1f / %.1f GB", s.meterUsed, s.meterTotal))
			},
		},
		{
			Name: "sparkline", Title: "迷你趋势线",
			Desc: "无坐标轴的迷你趋势线，用于表格与卡片内嵌趋势。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Sparkline(s.spark, cuigo.Px(200), 40, cuigo.RGB(0x3B82F6))
				return s.respond("sparkline", fmt.Sprintf("已绘制 %d 个采样点的趋势线", len(s.spark)))
			},
		},
		{
			Name: "skeleton", Title: "骨架屏",
			Desc: "内容加载中的占位骨架。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Skeleton(cuigo.Px(220), 16)
				c.Skeleton(cuigo.Px(320), 16)
				c.Skeleton(cuigo.Px(160), 16)
				return s.respond("skeleton", "已绘制 3 条骨架占位")
			},
		},
		{
			Name: "skeleton_group", Title: "骨架屏组",
			Desc: "把多块骨架组合成一张卡片的占位形态。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.SkeletonGroup(func() {
					c.Skeleton(cuigo.Px(120), 20)
					c.Skeleton(cuigo.Px(260), 14)
					c.Skeleton(cuigo.Px(200), 14)
				})
				return s.respond("skeleton_group", "已绘制骨架屏组")
			},
		},
		{
			Name: "alert", Title: "警告框",
			Desc: "带标题的警告条，点击关闭时返回 true。",
			Hint: "点击关闭按钮；返回 true 表示本帧被关闭。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if s.alertDismissed {
					if c.Button("重新显示警告框") {
						s.alertDismissed = false
					}
					return s.respond("alert", "警告框已关闭，可点击按钮重新显示")
				}
				if c.Alert("磁盘空间不足") {
					s.alertDismissed = true
				}
				return s.respond("alert", fmt.Sprintf("本帧关闭=%s", yesno(s.alertDismissed)))
			},
		},
		{
			Name: "banner", Title: "横幅",
			Desc: "页面顶部的横幅，open 绑定展开状态，可被用户关闭。",
			Hint: "点击横幅上的关闭按钮；open 会被写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Banner("系统将于本周日 02:00 升级", &s.bannerOpen)
				return s.respond("banner", fmt.Sprintf("返回值=%s，open 回写=%s", yesno(r), onoff(s.bannerOpen)))
			},
		},
		{
			Name: "toast", Title: "轻提示",
			Desc: "右下角弹出的轻提示，返回句柄，可查询动作点击与手动关闭。",
			Hint: "点击按钮弹出提示；句柄用于后续关闭与动作查询。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if c.Button("弹出轻提示") {
					s.toastHandle = c.Toast("已保存更改")
				}
				acted := false
				if s.toastHandle != 0 {
					acted = c.ToastActionClicked(s.toastHandle)
					if c.Button("关闭轻提示") {
						c.ToastDismiss(s.toastHandle)
						s.toastHandle = 0
					}
				}
				return s.respond("toast", fmt.Sprintf("句柄=%d，动作点击=%s", s.toastHandle, yesno(acted)))
			},
		},
		{
			Name: "status_tag", Title: "状态标签",
			Desc: "带语义颜色的状态标签，status 取 cui_tag_status。",
			Hint: "点击标签循环切换状态；返回 true 表示本帧被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				names := []string{"待处理", "进行中", "已提交", "评审中", "成功", "失败", "已过期", "自定义"}
				if c.StatusTag("构建任务", s.statusTag) {
					s.statusTag = (s.statusTag + 1) % len(names)
				}
				return s.respond("status_tag", fmt.Sprintf("状态=%s（%d）", names[s.statusTag], s.statusTag))
			},
		},
		{
			Name: "status_button", Title: "状态按钮",
			Desc: "按钮内嵌状态指示（空闲/忙碌/成功/失败）。",
			Hint: "点击按钮循环切换状态；返回 true 表示本帧被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				names := []string{"空闲", "忙碌", "成功", "失败"}
				if c.StatusButton("提交", s.statusBtn) {
					s.statusBtn = (s.statusBtn + 1) % len(names)
				}
				return s.respond("status_button", fmt.Sprintf("状态=%s（%d）", names[s.statusBtn], s.statusBtn))
			},
		},
		{
			Name: "status_spinner", Title: "状态旋转器",
			Desc: "带状态语义的旋转指示器。",
			Hint: "点击循环切换状态。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				names := []string{"空闲", "忙碌", "成功", "失败"}
				if c.StatusSpinner("sync", s.statusSpin) {
					s.statusSpin = (s.statusSpin + 1) % len(names)
				}
				return s.respond("status_spinner", fmt.Sprintf("状态=%s（%d）", names[s.statusSpin], s.statusSpin))
			},
		},
		{
			Name: "chip", Title: "可选标签片",
			Desc: "可点选的小标签片，selected 绑定选中状态。",
			Hint: "点击切换选中；selected 会被写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Chip("已加星标", &s.chipSelected)
				return s.respond("chip", fmt.Sprintf("返回值=%s，selected 回写=%s", yesno(r), onoff(s.chipSelected)))
			},
		},
		{
			Name: "control_tile", Title: "控制磁贴",
			Desc: "带开关的大块磁贴，用于快捷设置面板。",
			Hint: "点击磁贴切换开关；on 会被写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ControlTile("深色模式", &s.tileOn)
				return s.respond("control_tile", fmt.Sprintf("返回值=%s，on 回写=%s", yesno(r), onoff(s.tileOn)))
			},
		},
		{
			Name: "selection_ring", Title: "选中环",
			Desc: "给上一个控件套上选中高亮环。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Badge("已选中项")
				c.SelectionRing(cuigo.RGB(0x3B82F6))
				return s.respond("selection_ring", "已绘制选中环")
			},
		},
		{
			Name: "image", Title: "图片",
			Desc: "绘制一张纹理图片；纹理句柄由图片加载接口返回。",
			Hint: "示例未加载纹理，句柄为 0 时不绘制内容。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Image(s.avatarImage)
				return s.respond("image", fmt.Sprintf("纹理句柄=%d", s.avatarImage))
			},
		},
		{
			Name: "result_card", Title: "结果卡片",
			Desc: "带缩略图与标题的结果卡片，点击返回 true。",
			Hint: "点击卡片；返回 true 表示本帧被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ResultCard("result-card", 0, "搜索结果：绑定层说明")
				if r {
					s.resultCard = !s.resultCard
				}
				return s.respond("result_card", fmt.Sprintf("本帧点击=%s", yesno(r)))
			},
		},
		{
			Name: "typing_indicator", Title: "正在输入",
			Desc: "表示某人正在输入的动画指示。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.TypingIndicator(s.typingName)
				return s.respond("typing_indicator", s.typingName+" 正在输入")
			},
		},
		{
			Name: "presence", Title: "在线头像",
			Desc: "一排带在线状态的头像，超出上限折叠。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				users := []cuigo.CuiPresenceUser{
					{Name: "林晓", Color: cuigo.RGB(0x3B82F6)},
					{Name: "周航", Color: cuigo.RGB(0x10B981), Idle: true},
					{Name: "陈默", Color: cuigo.RGB(0xF59E0B)},
					{Name: "苏杭", Color: cuigo.RGB(0x8B5CF6), Idle: true},
				}
				c.Presence("presence", users, 3, 28)
				return s.respond("presence", fmt.Sprintf("已绘制 %d 人在线头像，最多显示 3 个", len(users)))
			},
		},
		{
			Name: "emoji_picker", Title: "表情选择器",
			Desc: "表情面板，选中后返回表情字符，未选中返回空串。",
			Hint: "点击任一表情；返回的字符会被记录。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if e := c.EmojiPicker("emoji"); e != "" {
					s.emojiPicked = e
				}
				return s.respond("emoji_picker", fmt.Sprintf("最近选中=%q", s.emojiPicked))
			},
		},
		{
			Name: "empty_state", Title: "空状态",
			Desc: "没有数据时的占位面板，可带一个动作按钮。",
			Hint: "点击动作按钮；返回 true 表示本帧被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.EmptyStateEx("还没有任何控件")
				return s.respond("empty_state", fmt.Sprintf("本帧点击=%s", yesno(r)))
			},
		},
		{
			Name: "stepper", Title: "步骤条",
			Desc: "展示多步流程的当前进度。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Stepper([]string{"选择", "配置", "确认", "完成"}, 1)
				return s.respond("stepper", "当前处于第 2 步「配置」")
			},
		},
		{
			Name: "chat_divider", Title: "对话分隔",
			Desc: "对话流中的日期或主题分隔行。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.ChatDivider("今天")
				return s.respond("chat_divider", "已绘制对话分隔")
			},
		},
		{
			Name: "timeline_item", Title: "时间线条目",
			Desc: "时间线上的单个条目，用于变更历史与动态流。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.TimelineItemEx("09:30 合并了绑定层重写")
				c.TimelineItemEx("11:00 重写示例总览")
				return s.respond("timeline_item", "已绘制 2 条时间线条目")
			},
		},
		{
			Name: "flyout_mark", Title: "浮出标记",
			Desc: "标记接下来绘制的内容属于浮出层。",
			Hint: "无需交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.FlyoutMark()
				c.Label("浮出层内容")
				return s.respond("flyout_mark", "已标记浮出层")
			},
		},
	}
}
