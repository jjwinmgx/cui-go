package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catOverlay() []Demo {
	return []Demo{
		{
			Name: "dialog", Title: "对话框",
			Desc: "模态对话框，带标题、内容与底部操作。",
			Hint: "点击按钮打开；关闭状态写回 bool。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if c.Button("打开对话框") {
					s.dialogOpen = true
				}
				c.Dialog("确认发布", &s.dialogOpen, func() {
					c.Text("发布后将立即对全部用户生效。")
					c.DialogFooter(func() {
						if c.Button("取消") {
							s.dialogOpen = false
						}
						if c.Button("发布") {
							s.dialogOpen = false
							s.note("dialog", "已发布")
						}
					})
				})
				return s.respond("dialog", fmt.Sprintf("打开=%s", onoff(s.dialogOpen)))
			},
		},
		{
			Name: "sheet", Title: "抽屉",
			Desc: "从侧边滑出的抽屉面板。",
			Hint: "点击按钮打开；关闭状态写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if c.Button("打开抽屉") {
					s.sheetOpen = true
				}
				c.Sheet("筛选条件", &s.sheetOpen, func() {
					c.Switch("只看未完成", &s.sw)
					c.PropInt("数量", &s.propInt)
				})
				return s.respond("sheet", fmt.Sprintf("打开=%s", onoff(s.sheetOpen)))
			},
		},
		{
			Name: "popover", Title: "弹出层",
			Desc: "锚定在触发控件旁的浮层。",
			Hint: "点击按钮开关弹层；打开状态可查询。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if c.Button("切换弹出层") {
					c.PopoverToggle("pop-demo")
				}
				c.Popover("pop-demo", func() {
					c.Label("弹出层内容")
					c.Muted("可以放任意控件。")
					c.PropBool("启用", &s.propBool)
				})
				return s.respond("popover", fmt.Sprintf("打开=%s", yesno(c.PopoverIsOpen("pop-demo"))))
			},
		},
		{
			Name: "menu", Title: "菜单",
			Desc: "点击展开的下拉菜单，可放标签、分隔线与菜单项。",
			Hint: "点击菜单按钮展开并选择；返回是否选择。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				picked := ""
				c.Menu("更多操作", func() {
					c.MenuLabel("文件")
					if c.MenuItemEx("新建") {
						picked = "新建"
					}
					if c.MenuItemEx("打开") {
						picked = "打开"
					}
					c.MenuSeparator()
					if c.MenuItemEx("退出") {
						picked = "退出"
					}
				})
				if picked != "" {
					s.menuPick = picked
					s.note("menu", "选择："+picked)
				}
				return s.respond("menu", fmt.Sprintf("本帧选择=%q，最近=%q", picked, s.menuPick))
			},
		},
		{
			Name: "context_menu", Title: "右键菜单",
			Desc: "在目标区域上右键弹出的上下文菜单。",
			Hint: "在卡片上右键；选择项写入状态。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				picked := ""
				c.Card(func() {
					c.Label("在此处点击右键")
					c.Muted("会弹出上下文菜单。")
				})
				c.ContextMenu("ctx-demo", func() {
					if c.MenuItemEx("复制") {
						picked = "复制"
					}
					if c.MenuItemEx("重命名") {
						picked = "重命名"
					}
					if c.MenuItemEx("删除") {
						picked = "删除"
					}
				})
				if picked != "" {
					s.contextPick = picked
				}
				return s.respond("context_menu", fmt.Sprintf("本帧=%q，最近=%q", picked, s.contextPick))
			},
		},
		{
			Name: "confirm_popover", Title: "确认弹层",
			Desc: "轻量的二次确认浮层，适合危险操作。",
			Hint: "在浮层中确认或取消；返回是否确认。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ConfirmPopover("confirm-pop-demo")
				return s.respond("confirm_popover", fmt.Sprintf("确认=%s", yesno(r)))
			},
		},
		{
			Name: "command_palette", Title: "命令面板",
			Desc: "可搜索的命令列表，适合全局快捷操作。",
			Hint: "按钮打开后输入关键字并回车；返回被选命令下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if c.Button("打开命令面板") {
					s.cmdOpen = true
				}
				r := c.CommandPalette(&s.cmdOpen, s.commands)
				return s.respond("command_palette", fmt.Sprintf("打开=%s，选择=%d", yesno(s.cmdOpen), r))
			},
		},
		{
			Name: "veil", Title: "聚焦遮罩",
			Desc: "遮住其余界面、突出当前区域的帘幕。",
			Hint: "点击按钮揭示；状态写回 bool。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if c.Button("切换聚焦遮罩") {
					s.veilRevealed = !s.veilRevealed
				}
				c.Veil("veil-demo", &s.veilRevealed, func() {
					c.Card(func() {
						c.Label("被聚焦的内容")
						c.Muted("其余界面会被压暗。")
					})
				})
				return s.respond("veil", fmt.Sprintf("揭示=%s", yesno(s.veilRevealed)))
			},
		},
		{
			Name: "spotlight", Title: "聚光灯",
			Desc: "产品引导用的聚光遮罩容器。",
			Hint: "按提示点击继续。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Spotlight("spotlight-demo", func() {
					c.Card(func() {
						c.Label("新功能")
						c.Muted("这里可以放引导说明。")
					})
				})
				return s.respond("spotlight", "已绘制聚光灯容器")
			},
		},
		{
			Name: "hover_card", Title: "悬停卡片",
			Desc: "鼠标悬停在触发项上时出现的详情卡片。",
			Hint: "悬停在卡片上查看。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Button("悬停查看详情")
				c.HoverCard("hover-demo", func() {
					c.Label("悬停卡片")
					c.Muted("用于展示用户、链接或指标的补充信息。")
				})
				return s.respond("hover_card", "已绘制悬停卡片")
			},
		},
		{
			Name: "user_menu", Title: "用户菜单",
			Desc: "点击头像展开的账户菜单。",
			Hint: "点击头像展开并选择。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.UserMenu("李晓", func() {
					c.MenuItemEx("个人资料")
					c.MenuItemEx("偏好设置")
					c.MenuSeparator()
					c.MenuItemEx("退出登录")
				})
				return s.respond("user_menu", "已绘制用户菜单")
			},
		},
		{
			Name: "menu_bar", Title: "菜单栏",
			Desc: "桌面应用风格的顶部菜单栏。",
			Hint: "点击菜单展开并选择条目。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.MenuBar("menubar-demo", func() {
					c.MenuBarMenu("文件", func() {
						c.MenuItemEx("新建")
						c.MenuItemEx("打开")
						c.MenuSeparator()
						c.MenuItemEx("保存")
					})
					c.MenuBarMenu("编辑", func() {
						c.MenuItemEx("撤销")
						c.MenuItemEx("重做")
					})
				})
				return s.respond("menu_bar", "已绘制菜单栏")
			},
		},
		{
			Name: "path_bar_menu", Title: "路径菜单",
			Desc: "路径栏分段上的跳转菜单。",
			Hint: "右键路径分段选择跳转。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.PathBar("path-menu-bar", []string{"工作区", "cui-go", "examples"})
				c.PathBarMenu("path-menu-bar", &s.pathMenuSeg, func() {
					c.MenuItemEx("上一级")
					c.MenuItemEx("工作区根目录")
				})
				return s.respond("path_bar_menu", fmt.Sprintf("分段=%d", s.pathMenuSeg))
			},
		},
		{
			Name: "tree_table_menu", Title: "树表菜单",
			Desc: "树形表格行上的上下文菜单。",
			Hint: "在树表行上右键选择。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				cols := []cuigo.CuiGridColumn{
					{Title: "名称", Width: 260},
					{Title: "大小", Width: 90},
				}
				names := []string{"工作区", "cui-go", "examples"}
				c.TreeTable("tree-menu-table", cols, s.treeNodes, func() {
					for {
						n := c.TreeTableRow()
						if n < 0 || n >= len(names) {
							break
						}
						c.TreeTableName(names[n], cuigo.IconFolder)
						c.DataGridCellText("—")
					}
				})
				c.TreeTableMenu("tree-menu-table", &s.ttMenuNode, func() {
					c.MenuItemEx("新建文件")
					c.MenuItemEx("重命名")
					c.MenuItemEx("删除")
				})
				return s.respond("tree_table_menu", fmt.Sprintf("节点=%d", s.ttMenuNode))
			},
		},
	}
}
