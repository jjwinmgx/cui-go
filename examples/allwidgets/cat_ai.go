package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catAI() []Demo {
	return []Demo{
		{
			Name: "agent_plan", Title: "智能体计划",
			Desc: "把多步任务拆解为可跟踪的计划清单。",
			Hint: "悬停或点击步骤；返回被点步骤下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.AgentPlan("plan-demo", s.planSteps)
				return s.respond("agent_plan", fmt.Sprintf("点击步骤=%d，共 %d 步", r, len(s.planSteps)))
			},
		},
		{
			Name: "agent_status", Title: "智能体状态",
			Desc: "一行紧凑的运行状态摘要，带脉冲指示。",
			Hint: "无需交互；状态文本由参数决定。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.AgentStatus("正在检索资料并整理要点…")
				return s.respond("agent_status", "已绘制运行状态")
			},
		},
		{
			Name: "chat_message", Title: "对话消息",
			Desc: "用户或助手消息气泡，支持 Markdown 内容。",
			Hint: "无需交互；内容由参数决定。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.ChatMessage("请把这次绑定的控件全部检查一遍，并列出问题。")
				c.ChatMessage("已检查 194 个控件绑定，并修复了配色、树表回写与配色板相关问题。")
				return s.respond("chat_message", "已绘制两条对话消息")
			},
		},
		{
			Name: "tool_call", Title: "工具调用",
			Desc: "展示一次工具调用的名称、参数与结果。",
			Hint: "点击展开查看详情。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.ToolCall("tool-demo", "search_files")
				return s.respond("tool_call", "已绘制工具调用卡片")
			},
		},
		{
			Name: "prompt_suggestions", Title: "提示建议",
			Desc: "输入框上方的快捷提示卡片。",
			Hint: "点击卡片；返回被点建议下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []cuigo.CuiPromptSuggestion{
					{Icon: cuigo.IconSparkles, Title: "总结这段对话", Detail: "提炼结论与待办"},
					{Icon: cuigo.IconTerminal, Title: "检查代码", Detail: "找出潜在缺陷"},
					{Icon: cuigo.IconFile, Title: "生成周报", Detail: "按项目汇总进展"},
				}
				r := c.PromptSuggestions("prompt-demo", items)
				return s.respond("prompt_suggestions", fmt.Sprintf("点击建议=%d", r))
			},
		},
		{
			Name: "voice_orb", Title: "语音球",
			Desc: "语音会话的圆形状态指示，随音量脉动。",
			Hint: "点击开始/停止；返回是否切换。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.VoiceOrb("orb-demo", s.voiceState, 0.6)
				return s.respond("voice_orb", fmt.Sprintf("切换=%s，状态=%d", yesno(r), s.voiceState))
			},
		},
		{
			Name: "voice_wave", Title: "语音波形",
			Desc: "实时音量波形，适合录音与通话界面。",
			Hint: "波形随电平数组变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.VoiceWave("wave-demo", s.levels)
				return s.respond("voice_wave", fmt.Sprintf("变化=%s，采样=%d", yesno(r), len(s.levels)))
			},
		},
		{
			Name: "voice_session", Title: "语音会话",
			Desc: "带状态与波形的完整语音会话条。",
			Hint: "点击开始/停止；返回动作码。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.VoiceSession("voice-session-demo", s.voiceState, s.levels)
				return s.respond("voice_session", fmt.Sprintf("动作=%d，状态=%d", r, s.voiceState))
			},
		},
		{
			Name: "voice_note", Title: "语音消息",
			Desc: "可播放的语音消息条，带波形与进度。",
			Hint: "点击播放；播放进度与状态写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.VoiceNote("voice-note-demo", &s.voiceNote)
				return s.respond("voice_note", fmt.Sprintf("动作=%d，播放=%s，进度=%.1fs / %.1fs",
					r, yesno(s.voiceNote.Playing), s.voiceNote.Position, s.voiceNote.Duration))
			},
		},
		{
			Name: "now_playing", Title: "正在播放",
			Desc: "媒体播放条，带封面、进度与控制按钮。",
			Hint: "点击播放/暂停或拖动进度；状态写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.NowPlaying("play-demo", &s.nowPlaying)
				return s.respond("now_playing", fmt.Sprintf("动作=%d，播放=%s，进度=%.0fs/%.0fs",
					r, yesno(s.nowPlaying.Playing), s.nowPlaying.Position, s.nowPlaying.Duration))
			},
		},
		{
			Name: "live_cursors", Title: "协作光标",
			Desc: "多人协作时显示他人光标与发言状态。",
			Hint: "移动光标观察标签；数据由用户数组决定。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.CodeBlock("cursor-canvas-demo", "协作画布区域\n\n其他人的光标会浮在这块内容上。")
				c.LiveCursors("cursors-demo", s.liveUsers)
				return s.respond("live_cursors", fmt.Sprintf("在线 %d 人", len(s.liveUsers)))
			},
		},
		{
			Name: "presence_pill", Title: "在线头像",
			Desc: "紧凑的在线成员头像堆叠与人数。",
			Hint: "悬停查看成员；点击展开。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.PresencePill("presence-demo", s.liveUsers)
				return s.respond("presence_pill", fmt.Sprintf("在线 %d 人", len(s.liveUsers)))
			},
		},
		{
			Name: "citation", Title: "引用",
			Desc: "正文中的上标引用标记，点击查看来源。",
			Hint: "点击引用；返回是否被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Text("控件绑定已全部核对完成")
				r := c.Citation(1, &s.sources[0])
				return s.respond("citation", fmt.Sprintf("点击=%s，来源=%q", yesno(r), s.sources[0].Title))
			},
		},
		{
			Name: "source_list", Title: "来源列表",
			Desc: "搜索结果下方的来源卡片列表。",
			Hint: "点击来源；返回被点下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SourceList("sources-demo", s.sources)
				return s.respond("source_list", fmt.Sprintf("点击来源=%d", r))
			},
		},
		{
			Name: "api_explorer", Title: "API 浏览器",
			Desc: "按标签分组展示接口，可展开参数并试调用。",
			Hint: "点击接口展开参数，点击 Try it；结果结构返回选中与试调用。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ApiExplorer("api-demo", s.apiEnds)
				return s.respond("api_explorer", fmt.Sprintf("选中=%d，试调用=%d", r.Selected, r.TryIt))
			},
		},
		{
			Name: "comment", Title: "评论",
			Desc: "带作者、时间与正文的评论条目，可带回复。",
			Hint: "点击操作按钮；返回被点动作下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Comment("comment-demo", "周航", "这里的说明可以再具体一点。")
				return s.respond("comment", fmt.Sprintf("动作=%d", r))
			},
		},
		{
			Name: "reasoning", Title: "推理过程",
			Desc: "可展开的推理/思考过程容器，默认收起。",
			Hint: "点击标题展开；内容由调用方在容器内绘制。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Reasoning("reason-demo", func() {
					c.Muted("1. 读取 cui.h 的 194 个控件声明")
					c.Muted("2. 对照 direct_*.go 检查参数与返回值")
					c.Muted("3. 运行全部示例并截图核对")
				})
				return s.respond("reasoning", "已绘制推理容器")
			},
		},
	}
}
