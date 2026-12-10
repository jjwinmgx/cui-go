package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catCharts() []Demo {
	months := []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}
	return []Demo{
		{
			Name: "line_chart", Title: "折线图",
			Desc: "多系列折线图，自动使用主题系列配色。",
			Hint: "悬停查看数据点；系列颜色由图例区分。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.LineChart("line-demo", s.series, months...)
				return s.respond("line_chart", fmt.Sprintf("已绘制 %d 个系列", len(s.series)))
			},
		},
		{
			Name: "bar_chart", Title: "柱状图",
			Desc: "单系列或多系列柱状图。",
			Hint: "悬停柱体查看数值。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.BarChart("bar-demo", s.series, months...)
				return s.respond("bar_chart", fmt.Sprintf("已绘制 %d 个系列", len(s.series)))
			},
		},
		{
			Name: "donut_chart", Title: "圆环图",
			Desc: "带图例与占比的圆环图。",
			Hint: "悬停扇区查看标签与占比。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.DonutChart("donut-demo", s.donutValues, s.donutLabels)
				return s.respond("donut_chart", fmt.Sprintf("已绘制 %d 个扇区", len(s.donutValues)))
			},
		},
		{
			Name: "heatmap", Title: "热力图",
			Desc: "按行列排布的强度热力图，适合活跃度与负载。",
			Hint: "悬停单元格查看行列与值。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Heatmap("heat-demo", s.heatValues, s.heatRows, s.heatCols)
				return s.respond("heatmap", fmt.Sprintf("悬停单元格=%d，共 %d×%d", r, s.heatRows, s.heatCols))
			},
		},
		{
			Name: "radar_chart", Title: "雷达图",
			Desc: "多维度对比的雷达图，支持多系列。",
			Hint: "悬停轴或系列查看数值。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.RadarChart("radar-demo", s.series, s.radarAxes)
				return s.respond("radar_chart", fmt.Sprintf("悬停=%d，轴数=%d", r, len(s.radarAxes)))
			},
		},
		{
			Name: "waffle", Title: "华夫图",
			Desc: "用小方块占比展示整体构成的华夫图。",
			Hint: "悬停方块查看分类。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Waffle("waffle-demo", s.waffleItems)
				return s.respond("waffle", fmt.Sprintf("悬停分类=%d", r))
			},
		},
		{
			Name: "scatter_chart", Title: "散点图",
			Desc: "多系列散点与气泡图，点大小可按数据映射。",
			Hint: "悬停数据点查看系列与坐标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ScatterChart("scatter-demo", s.scatter)
				return s.respond("scatter_chart", fmt.Sprintf("悬停点=%d，系列=%d", r, len(s.scatter)))
			},
		},
		{
			Name: "dot_chart", Title: "点图",
			Desc: "以点阵展示序列数值的点图，可悬停取值。",
			Hint: "悬停数据点；结果结构返回悬停下标与数值。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.DotChart("dot-demo", s.dotSeries, s.dotCount)
				return s.respond("dot_chart", fmt.Sprintf("悬停=%d，值=%.2f，点击=%s",
					r.Hovered, r.Value, yesno(r.Clicked)))
			},
		},
		{
			Name: "candlestick", Title: "K 线图",
			Desc: "开高低收的蜡烛图，适合行情与波动。",
			Hint: "悬停蜡烛查看 OHLC 与成交量。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Candlestick("candle-demo", s.candles)
				return s.respond("candlestick", fmt.Sprintf("悬停=%d，共 %d 根", r, len(s.candles)))
			},
		},
		{
			Name: "funnel", Title: "漏斗图",
			Desc: "按阶段逐级收敛的漏斗图。",
			Hint: "悬停阶段查看转化率。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Funnel("funnel-demo", s.funnelStages)
				return s.respond("funnel", fmt.Sprintf("悬停阶段=%d", r))
			},
		},
		{
			Name: "treemap", Title: "矩形树图",
			Desc: "按面积占比排布的矩形树图。",
			Hint: "悬停矩形查看标签与数值。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Treemap("treemap-demo", s.treemapItems)
				return s.respond("treemap", fmt.Sprintf("悬停项=%d", r))
			},
		},
		{
			Name: "bar_list", Title: "条形排行",
			Desc: "带百分比条的水平排名列表。",
			Hint: "悬停条目查看占比。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.BarList("bar-list-demo", s.barListItems)
				return s.respond("bar_list", fmt.Sprintf("悬停项=%d", r))
			},
		},
		{
			Name: "split_bar", Title: "分段条",
			Desc: "单条内按比例分段的构成条。",
			Hint: "悬停分段查看占比。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SplitBar("split-bar-demo", s.splitBarItems)
				return s.respond("split_bar", fmt.Sprintf("悬停分段=%d", r))
			},
		},
		{
			Name: "activity_rings", Title: "活动圆环",
			Desc: "三个同心圆环展示活动、锻炼与站立目标。",
			Hint: "悬停圆环查看分类完成度。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ActivityRings("rings-demo", s.rings)
				return s.respond("activity_rings", fmt.Sprintf("悬停环=%d", r))
			},
		},
		{
			Name: "sankey", Title: "桑基图",
			Desc: "展示流量从来源到去向的桑基图。",
			Hint: "悬停节点或连线查看流量。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Sankey("sankey-demo", s.sankeyNodes, s.sankeyLinks)
				return s.respond("sankey", fmt.Sprintf("悬停=%d，节点=%d，连线=%d",
					r, len(s.sankeyNodes), len(s.sankeyLinks)))
			},
		},
	}
}
