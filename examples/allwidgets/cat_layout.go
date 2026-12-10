package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catLayout() []Demo {
	return []Demo{
		{
			Name: "accordion", Title: "折叠面板",
			Desc: "点击标题展开或收起的内容面板。",
			Hint: "点击标题切换；展开状态写回 bool。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Accordion("高级选项", &s.accOpen, func() {
					c.Text("这里放次要设置，默认收起以节省空间。")
					c.Switch("启用缓存", &s.sw)
				})
				return s.respond("accordion", fmt.Sprintf("展开=%s", onoff(s.accOpen)))
			},
		},
		{
			Name: "expandable_card", Title: "可展开卡片",
			Desc: "卡片头部可点击展开更多内容。",
			Hint: "点击卡片标题切换；展开状态写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.ExpandableCard("构建详情", &s.expOpen, func() {
					c.Muted("编译耗时 0.412s")
					c.Muted("测试通过 104 项")
				})
				return s.respond("expandable_card", fmt.Sprintf("展开=%s", onoff(s.expOpen)))
			},
		},
		{
			Name: "expandable_text", Title: "可展开文本",
			Desc: "超过两行时折叠，并提供展开/收起按钮。",
			Hint: "点击展开；返回是否切换。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ExpandableText("expand-text-demo", s.expandText)
				return s.respond("expandable_text", fmt.Sprintf("切换=%s", yesno(r)))
			},
		},
		{
			Name: "dock", Title: "停靠区",
			Desc: "可拖拽停靠的面板区域，适合编辑器布局。",
			Hint: "拖动面板标题改变停靠位置。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Dock("dock-demo", func() {
					c.DockItemEx(cuigo.IconFile, "文件")
					c.DockItemEx(cuigo.IconSearch, "搜索")
					c.DockSeparator()
					c.DockItemEx(cuigo.IconSettings, "设置")
				})
				return s.respond("dock", "已绘制 Dock 图标栏")
			},
		},
		{
			Name: "dockspace", Title: "停靠空间",
			Desc: "多面板组合的停靠空间。",
			Hint: "拖动分隔条与面板调整布局。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.DockspaceHeight("dockspace-demo", 210, func() {
					c.DockPanel("构建输出", &s.dockOpen, func() {
						c.Muted("$ go build ./...")
						c.Muted("ok   github.com/jjwinmgx/cui-go   0.412s")
						c.Muted("$ go vet ./...")
						c.Muted("ok   github.com/jjwinmgx/cui-go   0.083s")
						c.Muted("$ go test ./...")
						c.Muted("ok   13 个分类 / 256 个示例渲染通过")
					})
					c.DockPanel("问题", &s.dockOpen, func() {
						c.Muted("0 个错误 · 0 个警告")
						c.Muted("最近扫描：2026-12-10 17:20")
						c.Muted("检查范围：194 个控件、576 个 API")
					})
				})
				return s.respond("dockspace", "已绘制停靠空间")
			},
		},
		{
			Name: "dock_item", Title: "停靠项",
			Desc: "停靠面板中的图标+文字条目。",
			Hint: "点击条目；返回是否激活。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.DockItemEx(cuigo.IconFile, "main.go")
				c.DockSeparator()
				r2 := c.DockItemEx(cuigo.IconSettings, "配置")
				return s.respond("dock_item", fmt.Sprintf("main.go=%s，配置=%s", yesno(r), yesno(r2)))
			},
		},
		{
			Name: "inspector", Title: "检查器",
			Desc: "右侧属性检查器容器，可分组折叠。",
			Hint: "编辑属性、折叠分组。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Inspector("inspector-demo", func() {
					c.InspectorGroup("变换", &s.accOpen)
					c.PropFloat("X", &s.propFloat)
					c.PropBool("可见", &s.propBool)
				})
				return s.respond("inspector", "已绘制检查器")
			},
		},
		{
			Name: "node_editor", Title: "节点编辑器",
			Desc: "可平移缩放的节点画布，节点带输入输出端口。",
			Hint: "拖动节点、拖线连接端口；视图与连线结果写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				var linked bool
				c.NodeEditor("node-editor-demo", &s.nodeView, func() {
					for i := range s.nodeX {
						idx := i
						c.Node(idx+1, &s.nodeX[idx], &s.nodeY[idx], fmt.Sprintf("节点 %d", idx+1), func() {
							c.NodeInput(idx*10+1, "输入")
							c.NodeContent(func() { c.Muted("处理逻辑") })
							c.NodeOutput(idx*10+2, "输出")
						})
					}
				})
				return s.respond("node_editor", fmt.Sprintf("缩放=%.2f，偏移=(%.0f, %.0f)，连线=%s",
					s.nodeView.Zoom, s.nodeView.X, s.nodeView.Y, yesno(linked)))
			},
		},
		{
			Name: "node_links", Title: "节点连线",
			Desc: "节点编辑器的连线添加、删除与节点删除事件。",
			Hint: "拖动端口连线；事件结果写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				from, to := -1, -1
				created := c.NodeLinkCreated(&from, &to)
				link := 3
				removed := c.NodeLinkRemoved(&link)
				node := 2
				deleted := c.NodeDeleted(&node)
				ok := c.NodeLink(1, 10, 22)
				return s.respond("node_links", fmt.Sprintf("新建=%s(%d→%d)，删除连线=%s(%d)，删除节点=%s(%d)，合法=%s",
					yesno(created), from, to, yesno(removed), link, yesno(deleted), node, yesno(ok)))
			},
		},
		{
			Name: "canvas_controls", Title: "画布控制",
			Desc: "画布角落的缩放、适应与开关控制条。",
			Hint: "点击缩放与适应按钮；视图写回并返回标志位。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.CanvasControls("canvas-ctrl-demo", &s.canvasView)
				return s.respond("canvas_controls", fmt.Sprintf("标志=%d，缩放=%.2f", r, s.canvasView.Zoom))
			},
		},
		{
			Name: "split", Title: "可拖拽分栏",
			Desc: "左右两栏之间可拖动调整比例的分栏容器。",
			Hint: "拖动中间分隔条；比例写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Split("split-demo", &s.innerSplit, func() {
					c.Card(func() { c.Label("左栏"); c.Muted("拖动右侧分隔条") })
					c.SplitNext()
					c.Card(func() { c.Label("右栏"); c.Muted("比例随拖动变化") })
				})
				return s.respond("split", fmt.Sprintf("比例=%.0f%%", s.innerSplit*100))
			},
		},
		{
			Name: "carousel", Title: "轮播",
			Desc: "分页轮播容器，带页码与切换按钮。",
			Hint: "点击下一页或圆点；下标写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Carousel("carousel-demo", 3, &s.carouselIdx, func() {
					for i := 0; i < 3; i++ {
						page := i
						c.CarouselSlide(func() {
							c.Card(func() {
								c.Label(fmt.Sprintf("第 %d 页", page+1))
								c.Muted("轮播内容由调用方绘制")
							})
						})
					}
				})
				return s.respond("carousel", fmt.Sprintf("当前页=%d，翻页=%s", s.carouselIdx, yesno(c.BeginResult())))
			},
		},
		{
			Name: "status_bar", Title: "状态栏",
			Desc: "窗口底部的状态栏，可放文本、进度与可点条目。",
			Hint: "点击状态项；返回是否被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				var clicked bool
				c.StatusBar("status-bar-demo", func() {
					c.StatusBarText("就绪")
					c.StatusBarSpacer()
					c.StatusBarProgress(0.72)
					clicked = c.StatusBarItemEx("Go 1.24")
				})
				return s.respond("status_bar", fmt.Sprintf("状态项点击=%s", yesno(clicked)))
			},
		},
		{
			Name: "image_viewer", Title: "图片查看器",
			Desc: "可缩放平移的图片查看器。",
			Hint: "滚轮缩放、拖动平移；视图写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ImageViewerEx("viewer-demo", s.avatarImage, 320, 180, &s.imgView)
				return s.respond("image_viewer", fmt.Sprintf("交互=%s，缩放=%.2f", yesno(r), s.imgView.Zoom))
			},
		},
		{
			Name: "image_compare", Title: "图片对比",
			Desc: "拖动分割线对比两张图片的前后效果。",
			Hint: "拖动分割线；位置写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ImageCompareEx("compare-demo", s.avatarImage, s.avatarImage, &s.imgCompare)
				return s.respond("image_compare", fmt.Sprintf("交互=%s，位置=%.0f%%", yesno(r), s.imgCompare*100))
			},
		},
		{
			Name: "cropper", Title: "图片裁剪",
			Desc: "在图片上框选裁剪区域并拖动调整。",
			Hint: "拖动裁剪框；矩形写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Cropper("cropper-demo", s.avatarImage, 320, 180, &s.crop)
				return s.respond("cropper", fmt.Sprintf("交互=%s，裁剪=(%.0f, %.0f, %.0f, %.0f)",
					yesno(r), s.crop.X, s.crop.Y, s.crop.W, s.crop.H))
			},
		},
	}
}
