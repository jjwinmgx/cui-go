package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catData() []Demo {
	people := [][4]string{
		{"林晓", "前端", "杭州", "128"},
		{"周航", "后端", "上海", "96"},
		{"陈默", "设计", "深圳", "73"},
		{"苏杭", "测试", "南京", "41"},
		{"何川", "运维", "成都", "35"},
	}
	modules := [][3]string{
		{"direct_widgets", "稳定", "91%"},
		{"direct_types", "稳定", "86%"},
		{"direct_scopes", "联调中", "74%"},
		{"direct_helpers", "稳定", "88%"},
		{"direct_special", "稳定", "93%"},
		{"examples", "整改中", "61%"},
	}
	return []Demo{
		{
			Name: "table", Title: "表格",
			Desc: "可排序、可选中行的传统表格，单元格由调用方填充。",
			Hint: "点击表头排序、点击行选中；返回选中行下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Table("table-demo", s.tableCols, func() {
					for i, p := range people {
						sel := i == s.tableSel
						if c.TableRow(sel) {
							s.tableSel = i
						}
						c.TableCellText(p[0])
						c.TableCellText(p[1])
						c.TableCellText(p[2])
						c.TableCellText(p[3])
					}
				})
				return s.respond("table", fmt.Sprintf("选中第 %d 行：%s", s.tableSel, people[s.tableSel][0]))
			},
		},
		{
			Name: "data_grid", Title: "数据网格",
			Desc: "只构建可视行的虚拟化网格，适合大量数据。",
			Hint: "滚动查看、点击单元格与行；首末行下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if s.gridLast == 0 {
					s.gridFirst, s.gridLast = 0, 12
				}
				c.DataGrid("grid-demo", s.gridCols, 48, &s.gridFirst, &s.gridLast, func() {
					for row := s.gridFirst; row < s.gridLast; row++ {
						if c.DataGridRow(row) {
							s.gridSel = row
						}
						m := modules[row%len(modules)]
						c.DataGridCellText(fmt.Sprintf("%s #%02d", m[0], row))
						c.DataGridCellText(m[1])
						c.DataGridCellText(m[2])
					}
				})
				return s.respond("data_grid", fmt.Sprintf("可视行 %d–%d，选中行 %d",
					s.gridFirst, s.gridLast, s.gridSel))
			},
		},
		{
			Name: "virtual_list", Title: "虚拟列表",
			Desc: "只渲染可视区间的长列表容器。",
			Hint: "滚动列表；首末可见下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if s.vlistLast == 0 {
					s.vlistFirst, s.vlistLast = 0, 12
				}
				c.VirtualList("vlist-demo", 500, 34, cuigo.Px(260), &s.vlistFirst, &s.vlistLast, func() {
					for i := s.vlistFirst; i < s.vlistLast; i++ {
						c.Row(func() {
							c.Badge(fmt.Sprintf("%03d", i+1))
							c.Text(fmt.Sprintf("第 %d 行记录 · 由虚拟列表按需构建", i+1))
						})
					}
				})
				return s.respond("virtual_list", fmt.Sprintf("可视 %d–%d / 500 行", s.vlistFirst, s.vlistLast))
			},
		},
		{
			Name: "tree_table", Title: "树表",
			Desc: "可展开、可选中的树形表格，节点用扁平数组加索引链接。",
			Hint: "点击箭头展开、点击行选中；节点标志与事件写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				titles := []string{"工作区", "cui-go", "README.md", "examples", "allwidgets"}
				cols := []cuigo.CuiGridColumn{
					{Title: "名称", Width: 240},
					{Title: "类型"},
					{Title: "大小", Width: 90},
				}
				ev := c.TreeTable("tree-table-demo", cols, s.treeNodes, func() {
					for {
						n := c.TreeTableRow()
						if n < 0 {
							break
						}
						icon := cuigo.IconFile
						if n == 0 || n == 1 || n == 3 {
							icon = cuigo.IconFolder
						}
						c.TreeTableName(titles[n], icon)
						c.DataGridCellText([]string{"目录", "目录", "文件", "目录", "目录"}[n])
						c.DataGridCellText([]string{"—", "—", "3.2 KB", "—", "—"}[n])
					}
				})
				return s.respond("tree_table", fmt.Sprintf("展开=%d，折叠=%d，选中变化=%s",
					ev.Expanded, ev.Collapsed, yesno(ev.SelectionChanged)))
			},
		},
		{
			Name: "path_bar", Title: "路径栏",
			Desc: "面包屑式路径栏，支持分段点击与就地编辑。",
			Hint: "点击分段跳转，双击编辑路径；结果结构返回点击与提交。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.PathBar("path-demo", s.pathSegments)
				return s.respond("path_bar", fmt.Sprintf("点击分段=%d，编辑=%s，提交=%q",
					r.Clicked, yesno(r.Editing), r.Submitted))
			},
		},
		{
			Name: "toc", Title: "目录",
			Desc: "根据滚动位置高亮当前章节的目录。",
			Hint: "点击目录项跳转；返回当前章节下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Scroll(func() {
					c.TocAnchor("intro")
					c.Heading("简介", 3)
					c.Text("目录会跟随滚动位置高亮当前章节。")
					c.TocAnchor("install")
					c.Heading("安装", 3)
					c.Text("go get github.com/jjwinmgx/cui-go")
					c.TocAnchor("widgets")
					c.Heading("控件一览", 3)
					c.Text("本页展示所有已绑定的控件。")
				})
				r := c.Toc("toc-scroll", s.tocItems)
				return s.respond("toc", fmt.Sprintf("当前章节=%d，共 %d 项", r, len(s.tocItems)))
			},
		},
		{
			Name: "checklist", Title: "检查清单",
			Desc: "带完成状态与操作按钮的步骤清单。",
			Hint: "点击操作按钮；返回被点步骤下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Checklist("checklist-demo", s.checkSteps)
				return s.respond("checklist", fmt.Sprintf("操作步骤=%d，完成 %d/%d",
					r, countDone(s.checkSteps), len(s.checkSteps)))
			},
		},
		{
			Name: "feature_flags", Title: "特性开关",
			Desc: "按环境管理开关与灰度比例的表格。",
			Hint: "切换环境开关、调整灰度；结果返回变化的行与环境。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.FeatureFlags("flags-demo", s.flags, s.flagEnvs)
				return s.respond("feature_flags", fmt.Sprintf("变化行=%d，环境=%d", r.Flag, r.Env))
			},
		},
		{
			Name: "problems", Title: "问题面板",
			Desc: "按文件分组展示编译错误、警告、提示与建议。",
			Hint: "点击行定位、上下键移动；结果返回选中与激活项。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Problems("problems-demo", s.diags)
				return s.respond("problems", fmt.Sprintf("选中=%d，激活=%d，显示 %d 条",
					r.Selected, r.Activated, r.Shown))
			},
		},
		{
			Name: "test_explorer", Title: "测试浏览器",
			Desc: "树状的测试用例列表，含状态、耗时与失败信息。",
			Hint: "点击用例运行或查看；结果返回运行项与统计。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.TestExplorer("tests-demo", s.tests)
				return s.respond("test_explorer", fmt.Sprintf("运行=%d，全部=%s，通过 %d / 失败 %d / 跳过 %d",
					r.Run, yesno(r.RunAll), r.Passed, r.Failed, r.Skipped))
			},
		},
		{
			Name: "coverage", Title: "覆盖率",
			Desc: "按文件展示行、分支与函数覆盖率的报告。",
			Hint: "点击文件行；返回激活项与总覆盖率。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Coverage("coverage-demo", s.covFiles)
				return s.respond("coverage", fmt.Sprintf("激活=%d，行覆盖率=%.1f%%", r.Activated, r.Lines))
			},
		},
		{
			Name: "selection_bar", Title: "选择操作条",
			Desc: "多选后浮出的批量操作工具条。",
			Hint: "点击操作按钮；返回被点动作下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SelectionBar("selection-demo", s.selCount, s.selActions)
				return s.respond("selection_bar", fmt.Sprintf("已选 %d 项，点击动作=%d", s.selCount, r))
			},
		},
		{
			Name: "doc_tabs", Title: "文档页签",
			Desc: "可关闭、可拖拽排序的编辑器页签。",
			Hint: "点击切换、点击关闭或拖动排序；结果结构报告变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.DocTabs("doc-tabs-demo", s.docTabs, &s.docSel)
				return s.respond("doc_tabs", fmt.Sprintf("当前=%d，关闭=%d，移动=%d→%d",
					s.docSel, r.Close, r.MoveFrom, r.MoveTo))
			},
		},
		{
			Name: "reorder", Title: "可排序列表",
			Desc: "拖动行重新排序的列表，顺序数组被就地重写。",
			Hint: "按住行拖动到新位置；顺序写回并返回是否变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				names := []string{"设计", "开发", "测试", "发布", "复盘"}
				changed := c.Reorder("reorder-demo", s.reorderOrder, func() {
					for pos := range s.reorderOrder {
						p := pos
						c.ReorderItem(p, func() {
							c.Row(func() {
								c.Badge(fmt.Sprintf("%d", p+1))
								c.Text(names[s.reorderOrder[p]])
							})
						})
					}
				})
				return s.respond("reorder", fmt.Sprintf("变化=%s，顺序=%v", yesno(changed), s.reorderOrder))
			},
		},
		{
			Name: "swipe_item", Title: "滑动操作",
			Desc: "左右滑动露出快捷操作的行，适合移动端列表。",
			Hint: "左右滑动行；返回被触发的动作下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SwipeItem("swipe-demo", s.swipeLeft, s.swipeRight, func() {
					c.Text("滑动我：左滑完成，右滑删除")
				})
				return s.respond("swipe_item", fmt.Sprintf("动作=%d（-1 表示未操作）", r))
			},
		},
		{
			Name: "card_stack", Title: "卡片堆叠",
			Desc: "层叠的卡片列表，可点击顶层卡片切换。",
			Hint: "点击卡片；返回被点卡片下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				names := []string{"第一张", "第二张", "第三张"}
				r := c.CardStack("stack-demo", s.cardStackN, func() {
					for d := 0; d < s.cardStackN; d++ {
						dd := d
						c.CardStackItem(dd, func() {
							c.Label(names[dd])
							c.Muted(fmt.Sprintf("第 %d 层", dd+1))
						})
					}
				})
				return s.respond("card_stack", fmt.Sprintf("被点卡片=%d", r))
			},
		},
		{
			Name: "kanban", Title: "看板",
			Desc: "分列展示任务卡片，支持跨列拖动。",
			Hint: "拖动卡片到其它列；移动结果结构写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				cols := []string{"待办", "进行中", "已完成"}
				moved := c.Kanban("kanban-demo", &s.kanbanMove, func() {
					for ci, col := range s.kanbanCols {
						cc, cards := ci, col
						c.KanbanColumn(cols[cc], len(cards), func() {
							for _, card := range cards {
								id := card
								c.KanbanCard(id, func() {
									c.Text(fmt.Sprintf("卡片 #%d", id))
									c.Muted(cols[cc])
								})
							}
						})
					}
				})
				if !moved {
					return s.respond("kanban", "未拖动卡片")
				}
				return s.respond("kanban", fmt.Sprintf("卡片 %d：列 %d → %d",
					s.kanbanMove.Card, s.kanbanMove.FromColumn, s.kanbanMove.ToColumn))
			},
		},
		{
			Name: "list_item", Title: "列表项",
			Desc: "带标题、说明与前后缀的通用列表行。",
			Hint: "点击行；返回是否被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ListItemEx("项目创建")
				return s.respond("list_item", fmt.Sprintf("点击=%s", yesno(r)))
			},
		},
		{
			Name: "nav_item", Title: "导航项",
			Desc: "侧边栏中的图标导航项。",
			Hint: "点击导航项；返回是否被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.NavItemEx("项目设置")
				return s.respond("nav_item", fmt.Sprintf("点击=%s", yesno(r)))
			},
		},
		{
			Name: "breadcrumb", Title: "面包屑",
			Desc: "层级路径导航，返回被点击的层级。",
			Hint: "点击任一层级；返回下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Breadcrumb([]string{"工作区", "cui-go", "examples", "allwidgets"})
				return s.respond("breadcrumb", fmt.Sprintf("点击层级=%d", r))
			},
		},
		{
			Name: "stepper", Title: "步骤条",
			Desc: "展示流程进度与当前位置的步骤条。",
			Hint: "当前步骤由参数决定，修改后高亮随之变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Stepper([]string{"填写信息", "确认配置", "执行部署", "完成"}, 2)
				return s.respond("stepper", "已绘制 4 步流程，当前第 3 步")
			},
		},
	}
}

func countDone(steps []cuigo.CuiCheckStep) int {
	n := 0
	for _, s := range steps {
		if s.Done {
			n++
		}
	}
	return n
}
