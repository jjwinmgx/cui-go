package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catDev() []Demo {
	return []Demo{
		{
			Name: "code_block", Title: "代码块",
			Desc: "带语法高亮与行号的只读代码块。",
			Hint: "无需交互；可滚动查看长代码。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.CodeBlock("code-block-demo", s.codeText)
				return s.respond("code_block", "已绘制代码块")
			},
		},
		{
			Name: "curve_editor", Title: "曲线编辑器",
			Desc: "编辑关键帧与出入方向的曲线编辑器。",
			Hint: "拖动关键帧与手柄；关键帧与计数写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.CurveEditor("curve-demo", s.curveKeys, &s.curveCount)
				return s.respond("curve_editor", fmt.Sprintf("变化=%s，关键帧=%d，选中=%d",
					yesno(r.Changed), s.curveCount, r.Selected))
			},
		},
		{
			Name: "gradient_editor", Title: "渐变编辑器",
			Desc: "编辑色标位置与颜色的渐变编辑器。",
			Hint: "拖动色标或修改颜色；色标与计数写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.GradientEditor("gradient-demo", s.gradStops, &s.gradCount)
				return s.respond("gradient_editor", fmt.Sprintf("变化=%s，色标=%d，选中=%d",
					yesno(r.Changed), s.gradCount, r.Selected))
			},
		},
		{
			Name: "diff_view", Title: "差异视图",
			Desc: "并排或统一样式的文本差异，支持折叠。",
			Hint: "点击折叠区、切换模式；结果结构返回增删行数。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.DiffView("diff-demo", s.diffOld, s.diffNew)
				return s.respond("diff_view", fmt.Sprintf("新增=%d，删除=%d，变更=%d，模式=%d",
					r.Added, r.Removed, r.Changes, r.Mode))
			},
		},
		{
			Name: "hex_view", Title: "十六进制视图",
			Desc: "以十六进制与 ASCII 并排显示二进制数据，支持选中与编辑。",
			Hint: "点击或拖动选择字节；选择与编辑结果写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.HexView("hex-demo", s.hexData, &s.hexSel)
				return s.respond("hex_view", fmt.Sprintf("选择变化=%s，编辑=%s，复制=%s",
					yesno(r.SelectionChanged), yesno(r.Edited), yesno(r.Copied)))
			},
		},
		{
			Name: "json_view", Title: "JSON 视图",
			Desc: "可折叠的 JSON 树，带类型着色。",
			Hint: "点击箭头展开节点；返回是否发生交互。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.JsonView("json-demo", s.jsonText)
				return s.respond("json_view", fmt.Sprintf("交互=%s", yesno(r)))
			},
		},
		{
			Name: "markdown", Title: "Markdown",
			Desc: "渲染标题、列表、任务、代码与链接的 Markdown 视图。",
			Hint: "点击链接或任务复选框；结果结构返回链接与任务状态。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Markdown("markdown-demo", s.mdText)
				return s.respond("markdown", fmt.Sprintf("链接=%q，任务勾选=%s，高度=%.0f",
					r.Link, yesno(r.TaskChecked), r.Height))
			},
		},
		{
			Name: "stack_trace", Title: "调用栈",
			Desc: "带源码片段的调用栈列表，适合错误详情。",
			Hint: "点击帧；返回被点帧下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.StackTrace("stack-demo", s.frames)
				return s.respond("stack_trace", fmt.Sprintf("点击帧=%d，共 %d 层", r.Clicked, len(s.frames)))
			},
		},
		{
			Name: "keymap", Title: "快捷键表",
			Desc: "按分类展示快捷键绑定，并可点击编辑。",
			Hint: "点击绑定修改；返回被点绑定与冲突数。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Keymap("keymap-demo", s.keymap)
				return s.respond("keymap", fmt.Sprintf("点击=%d，冲突=%d", r.Clicked, r.Conflicts))
			},
		},
		{
			Name: "regex_tester", Title: "正则测试",
			Desc: "输入正则与文本，实时高亮匹配结果。",
			Hint: "编辑正则或文本；结果结构返回匹配数与错误。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.RegexTester("regex-demo", &s.regexPat, &s.regexText)
				return s.respond("regex_tester", fmt.Sprintf("合法=%s，匹配=%d，错误=%q",
					yesno(r.Valid), r.Matches, r.Error))
			},
		},
		{
			Name: "log_view", Title: "日志控制台",
			Desc: "带级别过滤、搜索、跟随与复制的日志视图。",
			Hint: "滚动、过滤与复制；日志缓冲区由 Go 侧持有。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.LogViewFill("log-demo", s.appLog)
				return s.respond("log_view", fmt.Sprintf("共 %d 行日志", s.appLog.Count()))
			},
		},
		{
			Name: "terminal", Title: "终端",
			Desc: "解析 ANSI 颜色的终端输出视图，可输入命令。",
			Hint: "输入命令回车；结果结构返回命令与中断标志。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.TerminalFill("terminal-demo", s.term)
				return s.respond("terminal", fmt.Sprintf("命令=%q，中断=%s，共 %d 行",
					r.Command, yesno(r.Interrupt), s.term.Count()))
			},
		},
		{
			Name: "blame", Title: "代码追溯",
			Desc: "逐行显示提交作者与说明的 Git blame 视图。",
			Hint: "悬停或点击行；结果结构返回悬停与点击行。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Blame("blame-demo", s.blameLines, s.blameCommit, s.blameCmts)
				return s.respond("blame", fmt.Sprintf("点击=%d，悬停=%d", r.Clicked, r.Hovered))
			},
		},
		{
			Name: "commit_graph", Title: "提交图",
			Desc: "带分支与合并线的 Git 提交历史图。",
			Hint: "点击提交；结果结构返回点击、激活与悬停。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.CommitGraph("commit-demo", s.commits)
				return s.respond("commit_graph", fmt.Sprintf("点击=%d，激活=%d，悬停=%d",
					r.Clicked, r.Activated, r.Hovered))
			},
		},
		{
			Name: "graph_view", Title: "关系图",
			Desc: "节点与连边组成的可缩放关系图。",
			Hint: "拖动节点、点击选择；结果结构返回点击与悬停。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.GraphView("graph-demo", s.graphNodes, s.graphEdges)
				return s.respond("graph_view", fmt.Sprintf("点击=%d，激活=%d，悬停=%d",
					r.Clicked, r.Activated, r.Hovered))
			},
		},
		{
			Name: "pipeline", Title: "流水线",
			Desc: "按阶段展示构建任务状态与耗时的流水线视图。",
			Hint: "点击任务；结果结构返回点击与悬停。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Pipeline("pipeline-demo", s.pipeStages, s.pipeJobs)
				return s.respond("pipeline", fmt.Sprintf("点击=%d，悬停=%d", r.Clicked, r.Hovered))
			},
		},
		{
			Name: "flame_graph", Title: "火焰图",
			Desc: "按调用深度与耗时展示的火焰图，可缩放。",
			Hint: "滚轮缩放、点击选择；视图与选择写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.FlameGraph("flame-demo", s.flameSpans, &s.flameView, &s.flameSel)
				return s.respond("flame_graph", fmt.Sprintf("选择变化=%s，视图变化=%s，悬停=%d",
					yesno(r.SelectionChanged), yesno(r.ViewChanged), r.Hovered))
			},
		},
		{
			Name: "trace_view", Title: "追踪视图",
			Desc: "多轨道的性能追踪时间线，适合帧分析。",
			Hint: "拖动缩放、点击 span；视图与选择写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.TraceView("trace-demo", s.traceTracks, s.traceSpans, &s.traceView, &s.traceSel)
				return s.respond("trace_view", fmt.Sprintf("选择变化=%s，视图变化=%s，悬停=%d",
					yesno(r.SelectionChanged), yesno(r.ViewChanged), r.Hovered))
			},
		},
		{
			Name: "waterfall", Title: "请求瀑布",
			Desc: "按时间与阶段展示网络请求的瀑布图。",
			Hint: "点击请求；结果结构返回点击与悬停项。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Waterfall("waterfall-demo", s.netRequests)
				return s.respond("waterfall", fmt.Sprintf("点击=%d，激活=%d，悬停=%d",
					r.Clicked, r.Activated, r.Hovered))
			},
		},
		{
			Name: "uptime", Title: "可用性",
			Desc: "按天展示服务可用状态的条带图。",
			Hint: "悬停查看某天；结果结构返回服务与天的下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Uptime("uptime-demo", s.uptime)
				return s.respond("uptime", fmt.Sprintf("服务=%d，天=%d", r.Service, r.Day))
			},
		},
		{
			Name: "ticker", Title: "指标轮播",
			Desc: "关键指标与涨跌的紧凑展示条。",
			Hint: "悬停查看指标；数值变化时涨跌随之变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Ticker("ticker-demo", s.tickerItems)
				return s.respond("ticker", fmt.Sprintf("已绘制 %d 个指标", len(s.tickerItems)))
			},
		},
		{
			Name: "time_histogram", Title: "时间直方图",
			Desc: "按时间分桶的堆叠直方图，可框选区间。",
			Hint: "拖动选择区间；选择与悬停结果写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.TimeHistogram("hist-demo", 0, 60, 24, s.histSeries, &s.histSelStart, &s.histSelEnd)
				return s.respond("time_histogram", fmt.Sprintf("选择变化=%s，悬停=%d，区间=[%.0f, %.0f]",
					yesno(r.SelectionChanged), r.Hovered, s.histSelStart, s.histSelEnd))
			},
		},
	}
}
