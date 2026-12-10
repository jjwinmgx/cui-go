package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catDateTime() []Demo {
	return []Demo{
		{
			Name: "date_picker", Title: "日期选择",
			Desc: "弹出日历的日期输入，绑定 Date。",
			Hint: "点击日期框选择日期；Date 被就地修改。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.DatePicker("date-demo", &s.date)
				return s.respond("date_picker", fmt.Sprintf("变化=%s，日期=%04d-%02d-%02d",
					yesno(r), s.date.Year, s.date.Month, s.date.Day))
			},
		},
		{
			Name: "date_range_picker", Title: "日期区间",
			Desc: "选择一个起止日期区间。",
			Hint: "依次选择开始与结束日期；区间写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.DateRangePicker("range-demo", &s.dateRange)
				return s.respond("date_range_picker", fmt.Sprintf("变化=%s，%04d-%02d-%02d → %04d-%02d-%02d",
					yesno(r), s.dateRange.Start.Year, s.dateRange.Start.Month, s.dateRange.Start.Day,
					s.dateRange.End.Year, s.dateRange.End.Month, s.dateRange.End.Day))
			},
		},
		{
			Name: "calendar", Title: "内联日历",
			Desc: "直接铺开的月历，适合侧栏与日期面板。",
			Hint: "点击日期；Date 被就地修改。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Calendar("calendar-demo", &s.calDate)
				return s.respond("calendar", fmt.Sprintf("变化=%s，选中=%04d-%02d-%02d",
					yesno(r), s.calDate.Year, s.calDate.Month, s.calDate.Day))
			},
		},
		{
			Name: "range_calendar", Title: "区间日历",
			Desc: "一次显示多个月的区间选择日历。",
			Hint: "点击开始与结束日期；区间写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.RangeCalendar("range-cal-demo", &s.rangeCal, 2)
				return s.respond("range_calendar", fmt.Sprintf("变化=%s，开始=%d-%d，结束=%d-%d",
					yesno(r), s.rangeCal.Start.Month, s.rangeCal.Start.Day,
					s.rangeCal.End.Month, s.rangeCal.End.Day))
			},
		},
		{
			Name: "month_calendar", Title: "月历日程",
			Desc: "带事件条的月历，可点击事件与日期。",
			Hint: "点击事件或日期；结果结构返回事件下标与点击状态。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.MonthCalendar("month-demo", &s.month, s.monthEvents)
				return s.respond("month_calendar", fmt.Sprintf("事件=%d，点日=%s，切换月=%s",
					r.Event, yesno(r.DayClicked), yesno(r.MonthChanged)))
			},
		},
		{
			Name: "week_calendar", Title: "周日历",
			Desc: "按小时排布的一周日程视图。",
			Hint: "点击日程块；返回被点事件下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.WeekCalendar("week-demo", s.weekStart, s.weekEvents)
				return s.respond("week_calendar", fmt.Sprintf("点击事件=%d，共 %d 个日程", r, len(s.weekEvents)))
			},
		},
		{
			Name: "time_picker", Title: "时间选择",
			Desc: "选择小时与分钟的时间输入。",
			Hint: "调整小时与分钟；两个整数被写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.TimePicker("time-demo", &s.hour, &s.minute)
				return s.respond("time_picker", fmt.Sprintf("变化=%s，时间=%02d:%02d", yesno(r), s.hour, s.minute))
			},
		},
		{
			Name: "time_dial", Title: "时间表盘",
			Desc: "表盘式时间选择器。",
			Hint: "在表盘上拖动指针；小时与分钟写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.TimeDial("dial-demo", &s.hour, &s.minute, 140)
				return s.respond("time_dial", fmt.Sprintf("变化=%s，时间=%02d:%02d", yesno(r), s.hour, s.minute))
			},
		},
		{
			Name: "schedule_picker", Title: "定时规则",
			Desc: "用 cron 表达式配置定时任务，并显示下次执行时间。",
			Hint: "编辑 cron 表达式；字符串与结果写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SchedulePicker("schedule-demo", &s.cron)
				return s.respond("schedule_picker", fmt.Sprintf("变化=%s，合法=%s，cron=%q",
					yesno(r.Changed), yesno(r.Valid), s.cron))
			},
		},
		{
			Name: "gantt", Title: "甘特图",
			Desc: "按天排布的任务条，支持依赖、进度与里程碑。",
			Hint: "悬停查看任务；返回被悬停的任务下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				origin := cuigo.Date{Year: 2026, Month: 12, Day: 1}
				r := c.Gantt("gantt-demo", s.ganttTasks, origin, 16)
				return s.respond("gantt", fmt.Sprintf("悬停任务=%d，共 %d 项", r, len(s.ganttTasks)))
			},
		},
		{
			Name: "event_track", Title: "事件轨道",
			Desc: "在时间轴上放置、拖动与删除事件点。",
			Hint: "点击空白添加、拖动移动、右键删除；结果结构报告变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.EventTrack("event-track-demo", s.eventTimes, &s.eventCount, 0, 5)
				return s.respond("event_track", fmt.Sprintf("变化=%s，新增=%d，删除=%d，选中=%d",
					yesno(r.Changed), r.Added, r.Removed, r.Selected))
			},
		},
		{
			Name: "timeline_editor", Title: "时间轴编辑器",
			Desc: "关键帧、曲线与片段组成的动画时间轴。",
			Hint: "拖动播放头、选择关键帧；结果结构报告变更与当前轨/帧。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.TimelineEditor("timeline-demo", s.tlTracks, &s.tlTime)
				return s.respond("timeline_editor", fmt.Sprintf("时间=%.2f，轨道=%d，关键帧=%d，变化=%s",
					s.tlTime, r.CurrentTrack, r.CurrentKey, yesno(r.Changed)))
			},
		},
		{
			Name: "tour", Title: "新手引导",
			Desc: "按步骤高亮界面元素的分步引导。",
			Hint: "点击下一步推进步骤；返回当前步骤。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				btn := c.Button("引导目标：点击我")
				target := c.LastId()
				if c.Button("开始引导") {
					s.tourStep = 0
				}
				steps := []cuigo.CuiTourStep{
					{Target: target, Title: "这里是标题", Body: "引导会高亮目标控件并说明用途。"},
					{Target: target, Title: "第二步", Body: "可以继续添加更多步骤。"},
				}
				r := c.Tour("tour-demo", steps, &s.tourStep)
				return s.respond("tour", fmt.Sprintf("步骤=%d，目标点击=%s", r, yesno(btn)))
			},
		},
		{
			Name: "calendar_heatmap", Title: "日历热力",
			Desc: "按天显示活跃强度的日历热力图。",
			Hint: "悬停日期查看值；返回被悬停的天下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.CalendarHeatmap("cal-heat-demo", s.calHeatStart, s.calHeatValues)
				return s.respond("calendar_heatmap", fmt.Sprintf("悬停天=%d，共 %d 天", r, len(s.calHeatValues)))
			},
		},
		{
			Name: "countdown", Title: "倒计时",
			Desc: "以秒为单位的倒计时显示。",
			Hint: "数值变化时数字随之变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Countdown("countdown-demo", s.countdnV)
				return s.respond("countdown", fmt.Sprintf("剩余 %.0f 秒", s.countdnV))
			},
		},
		{
			Name: "counter", Title: "滚动计数器",
			Desc: "数字变化时逐位滚动的计数器。",
			Hint: "数值变化时观察数字滚动。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Counter("counter-demo", s.counterV)
				return s.respond("counter", fmt.Sprintf("当前值 %.0f", s.counterV))
			},
		},
		{
			Name: "response_status", Title: "响应状态",
			Desc: "展示耗时、字节数与状态码的响应摘要。",
			Hint: "数值变化时摘要更新。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.ResponseStatus(200, 0.184, 18432)
				return s.respond("response_status", "已绘制 200 OK · 184ms · 18KB")
			},
		},
	}
}
