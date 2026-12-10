package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catButtons() []Demo {
	splitItems := []string{"保存为草稿", "保存并发布", "导出为 PDF"}
	speedActions := []cuigo.CuiSpeedAction{
		{Icon: cuigo.IconPlus, Label: "新建"},
		{Icon: cuigo.IconCopy, Label: "复制"},
		{Icon: cuigo.IconDownload, Label: "导出"},
	}
	tbIcons := []string{cuigo.IconGrid3x3, cuigo.IconSearch, cuigo.IconBell, cuigo.IconSettings}
	tbCycle := []string{"列表", "网格", "看板"}

	return []Demo{
		{
			Name: "button", Title: "按钮",
			Desc: "最基础的按钮，点击当帧返回 true。",
			Hint: "点击按钮；每次点击累计计数。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if c.Button("点我一下") {
					s.btnClicks++
				}
				return s.respond("button", fmt.Sprintf("累计点击 %d 次", s.btnClicks))
			},
		},
		{
			Name: "icon_button", Title: "图标按钮",
			Desc: "只有图标的按钮，用于工具条与卡片角落。",
			Hint: "点击图标；返回 true 表示本帧被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				a := c.IconButton(cuigo.IconPlus)
				b := c.IconButton(cuigo.IconSearch)
				cc := c.IconButton(cuigo.IconSettings)
				return s.respond("icon_button", fmt.Sprintf("新增=%s 搜索=%s 设置=%s", yesno(a), yesno(b), yesno(cc)))
			},
		},
		{
			Name: "hold_button", Title: "长按按钮",
			Desc: "需要按住一段时间才触发的按钮，用于危险操作。",
			Hint: "按住按钮直到进度走完；触发当帧返回 true。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.HoldButton("长按删除")
				if r {
					s.holdFired = true
				}
				return s.respond("hold_button", fmt.Sprintf("本帧触发=%s，%s", yesno(r),
					map[bool]string{true: "已触发过删除", false: "尚未触发"}[s.holdFired]))
			},
		},
		{
			Name: "confirm_button", Title: "二次确认按钮",
			Desc: "点击后进入确认态，再点一次才真正执行。",
			Hint: "点第一次进入确认态，点第二次确认；返回 true 表示确认完成。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ConfirmButton("清空缓存")
				if r {
					s.confirmArmed = false
				}
				return s.respond("confirm_button", fmt.Sprintf("本帧确认=%s", yesno(r)))
			},
		},
		{
			Name: "split_button", Title: "分裂按钮",
			Desc: "主按钮加一个下拉菜单，返回被选中的菜单项下标。",
			Hint: "点击右侧箭头展开菜单并选择一项；返回值是下标，未选为 -1。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SplitButton("保存", splitItems)
				if r >= 0 {
					s.splitBtnIdx = r
				}
				return s.respond("split_button", fmt.Sprintf("本帧选中=%d，最近选中=%s", r, idxName(splitItems, s.splitBtnIdx)))
			},
		},
		{
			Name: "button_group", Title: "按钮组",
			Desc: "把一组按钮连成一体，用于互斥或成组的操作。",
			Hint: "点击组内任一按钮；返回 true 表示本帧被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				picked := ""
				c.ButtonGroup(func() {
					if c.Button("左") {
						picked = "左"
					}
					if c.Button("中") {
						picked = "中"
					}
					if c.Button("右") {
						picked = "右"
					}
				})
				if picked != "" {
					s.optActionIdx = -1
				}
				return s.respond("button_group", fmt.Sprintf("本帧点击=%s", map[bool]string{true: picked, false: "无"}[picked != ""]))
			},
		},
		{
			Name: "option_action", Title: "选项动作",
			Desc: "一个按钮展开若干选项，返回被选项下标并回写 index。",
			Hint: "点击展开并选择一项；index 会被写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.OptionAction("更多操作", splitItems, &s.optActionIdx, cuigo.IconSettings)
				return s.respond("option_action", fmt.Sprintf("返回值=%d，index 回写=%s", r, idxName(splitItems, s.optActionIdx)))
			},
		},
		{
			Name: "speed_dial", Title: "快捷拨号",
			Desc: "右下角悬浮的快捷动作按钮，展开后返回被选动作下标。",
			Hint: "点击主按钮展开，再点一个动作；返回值是下标。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SpeedDial("speed-dial", speedActions)
				if r >= 0 {
					s.speedDialIdx = r
				}
				return s.respond("speed_dial", fmt.Sprintf("本帧选中=%d，最近选中=%s", r, idxName(actionLabels(speedActions), s.speedDialIdx)))
			},
		},
		{
			Name: "response_actions", Title: "回复动作条",
			Desc: "消息下方的动作条（复制、重新生成、点赞等），返回被点动作下标。",
			Hint: "点击任一动作；返回值是下标，未点为 -1。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ResponseActions("response-actions")
				if r >= 0 {
					s.respActionIdx = r
				}
				return s.respond("response_actions", fmt.Sprintf("本帧选中=%d，最近选中下标=%d", r, s.respActionIdx))
			},
		},
		{
			Name: "copy_button", Title: "复制按钮",
			Desc: "点击后把文本写入剪贴板，返回是否成功。",
			Hint: "点击按钮；返回 true 表示本帧已复制。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.CopyButton("copy", "go get github.com/jjwinmgx/cui-go")
				if r {
					s.copyClicks++
				}
				return s.respond("copy_button", fmt.Sprintf("本帧复制=%s，累计 %d 次", yesno(r), s.copyClicks))
			},
		},
		{
			Name: "dropzone", Title: "拖放区",
			Desc: "把文件拖进来，返回本帧拖入的文件数量。",
			Hint: "把文件拖到虚线框内；返回值是本帧新增文件数。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Dropzone("dropzone")
				s.dropCount += r
				return s.respond("dropzone", fmt.Sprintf("本帧拖入 %d 个，累计 %d 个", r, s.dropCount))
			},
		},
		{
			Name: "signature_pad", Title: "签名板",
			Desc: "手写签名区域，返回本帧是否有笔迹变化。",
			Hint: "在区域内拖动鼠标书写；返回 true 表示本帧笔迹变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SignaturePad("signature")
				if r {
					s.sigChanged = true
				}
				if c.Button("清除签名") {
					c.SignatureClear("signature")
					s.sigChanged = false
				}
				return s.respond("signature_pad", fmt.Sprintf("本帧变化=%s，是否已有笔迹=%s", yesno(r), yesno(s.sigChanged)))
			},
		},
		{
			Name: "toolbar", Title: "工具栏",
			Desc: "顶部工具栏容器，内部可放按钮、分隔与弹性空白。",
			Hint: "点击工具栏内的按钮；各按钮返回值会汇总到响应里。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				picked := ""
				c.Toolbar("toolbar", func() {
					if c.ToolbarButton(cuigo.IconPlus) {
						picked = "新增"
					}
					c.ToolbarSeparator()
					if c.ToolbarButton(cuigo.IconSearch) {
						picked = "搜索"
					}
					c.ToolbarSpacer()
					if c.ToolbarPrimary(cuigo.IconDownload) {
						picked = "导出"
					}
				})
				return s.respond("toolbar", fmt.Sprintf("本帧点击=%s", map[bool]string{true: picked, false: "无"}[picked != ""]))
			},
		},
		{
			Name: "toolbar_group", Title: "工具栏分组",
			Desc: "把工具栏里的按钮再分成一组。",
			Hint: "点击组内按钮。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				picked := ""
				c.Toolbar("toolbar-group-host", func() {
					c.ToolbarGroup(func() {
						if c.ToolbarButton(cuigo.IconGrid3x3) {
							picked = "网格"
						}
						if c.ToolbarButton(cuigo.IconFile) {
							picked = "文件"
						}
					})
					c.ToolbarGroup(func() {
						if c.ToolbarButton(cuigo.IconSettings) {
							picked = "设置"
						}
					})
				})
				return s.respond("toolbar_group", fmt.Sprintf("本帧点击=%s", map[bool]string{true: picked, false: "无"}[picked != ""]))
			},
		},
		{
			Name: "toolbar_button", Title: "工具栏按钮",
			Desc: "工具栏里的图标按钮，点击返回 true。",
			Hint: "点击按钮；返回 true 表示本帧被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ToolbarButton(cuigo.IconBell)
				return s.respond("toolbar_button", fmt.Sprintf("本帧点击=%s", yesno(r)))
			},
		},
		{
			Name: "toolbar_primary", Title: "工具栏主按钮",
			Desc: "工具栏里的主强调按钮。",
			Hint: "点击按钮；返回 true 表示本帧被点击。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ToolbarPrimary(cuigo.IconSparkles)
				return s.respond("toolbar_primary", fmt.Sprintf("本帧点击=%s", yesno(r)))
			},
		},
		{
			Name: "toolbar_radio", Title: "工具栏单选",
			Desc: "工具栏里的图标单选组，index 绑定当前选中项。",
			Hint: "点击任一图标；index 会被写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ToolbarRadio("tb-radio", tbIcons, &s.tbRadioIdx)
				return s.respond("toolbar_radio", fmt.Sprintf("返回值=%s，index 回写=%d", yesno(r), s.tbRadioIdx))
			},
		},
		{
			Name: "toolbar_cycle", Title: "工具栏循环切换",
			Desc: "工具栏里的循环切换按钮，每点一次前进一项。",
			Hint: "点击按钮；index 会被写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ToolbarCycle("tb-cycle", tbCycle, &s.tbCycleIdx)
				return s.respond("toolbar_cycle", fmt.Sprintf("返回值=%s，index 回写=%s", yesno(r), idxName(tbCycle, s.tbCycleIdx)))
			},
		},
		{
			Name: "pagination", Title: "分页器",
			Desc: "页码切换条，page 绑定当前页，返回是否发生变化。",
			Hint: "点击页码或前后箭头；page 会被写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Pagination("pagination", &s.page, s.pageCount)
				return s.respond("pagination", fmt.Sprintf("返回值=%s，当前页=%d / %d", yesno(r), s.page, s.pageCount))
			},
		},
	}
}

func actionLabels(actions []cuigo.CuiSpeedAction) []string {
	out := make([]string, len(actions))
	for i, a := range actions {
		out[i] = a.Label
	}
	return out
}
