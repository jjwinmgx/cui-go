package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

func catInputs() []Demo {
	return []Demo{
		{
			Name: "input", Title: "单行输入",
			Desc: "最常用的文本输入框，绑定一个 string。",
			Hint: "直接输入文字；内容会写回绑定的字符串。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Input("input-demo", &s.inputText)
				return s.respond("input", "当前内容："+s.inputText)
			},
		},
		{
			Name: "textarea", Title: "多行输入",
			Desc: "多行文本域，适合备注、说明与代码片段。",
			Hint: "回车换行；内容写回绑定的字符串。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Textarea("textarea-demo", &s.textareaText)
				return s.respond("textarea", fmt.Sprintf("%d 个字符", len([]rune(s.textareaText))))
			},
		},
		{
			Name: "search", Title: "搜索框",
			Desc: "带放大镜图标的搜索输入，适合列表过滤。",
			Hint: "输入关键字；返回本帧的变化标志。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Search("search-demo", &s.searchText)
				return s.respond("search", fmt.Sprintf("变化=%s，关键字=%q", yesno(r > 0), s.searchText))
			},
		},
		{
			Name: "number", Title: "数字输入",
			Desc: "带上下步进的数字输入框，可限制范围。",
			Hint: "输入或点击步进；值写回 float64。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.Number("number-demo", &s.numberValue, 0, 1000)
				return s.respond("number", fmt.Sprintf("变化=%s，值=%.0f", yesno(r), s.numberValue))
			},
		},
		{
			Name: "money_input", Title: "金额输入",
			Desc: "用于金额与预算的输入框，带货币格式。",
			Hint: "输入金额；值写回 float64。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.MoneyInput("money-demo", &s.moneyValue)
				return s.respond("money_input", fmt.Sprintf("变化=%s，金额=%.2f", yesno(r), s.moneyValue))
			},
		},
		{
			Name: "tag_input", Title: "标签输入",
			Desc: "逗号分隔的标签输入，适合分类与筛选条件。",
			Hint: "输入并以逗号分隔标签；字符串被回写。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.TagInput("tag-demo", &s.tagText)
				return s.respond("tag_input", fmt.Sprintf("变化=%s，标签=%q", yesno(r), s.tagText))
			},
		},
		{
			Name: "otp_input", Title: "验证码输入",
			Desc: "分段的一次性验证码输入框。",
			Hint: "逐位输入数字；返回是否填满。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.OtpInput("otp-demo", &s.otpCode, 6)
				return s.respond("otp_input", fmt.Sprintf("完成=%s，内容=%q", yesno(r), s.otpCode))
			},
		},
		{
			Name: "chat_composer", Title: "对话输入条",
			Desc: "聊天场景的输入条，带发送与附件按钮，返回动作码。",
			Hint: "输入后按回车或发送；返回 0 无动作，大于 0 表示发送。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ChatComposer("composer-demo", &s.composerText)
				if r > 0 {
					s.note("chat_composer", "已发送："+s.composerText)
					s.composerText = ""
				}
				return s.respond("chat_composer", fmt.Sprintf("动作=%d，草稿=%q", r, s.composerText))
			},
		},
		{
			Name: "inline_edit", Title: "就地编辑",
			Desc: "点击后在原位置编辑文本，适合标题与字段名。",
			Hint: "双击进入编辑，回车或失焦提交；返回变化标志。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.InlineEdit("inline-demo", &s.inlineText)
				return s.respond("inline_edit", fmt.Sprintf("变化=%d，文本=%q", r, s.inlineText))
			},
		},
		{
			Name: "code_editor", Title: "代码编辑器",
			Desc: "带行号、语法高亮与查找的代码编辑区。",
			Hint: "直接编辑；结果结构返回光标、行列与变更状态。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.CodeEditor("code-editor-demo", &s.codeText)
				return s.respond("code_editor", fmt.Sprintf("变更=%s，光标=%d，第 %d 行第 %d 列",
					yesno(r.Changed), r.Cursor, r.Line, r.Column))
			},
		},
		{
			Name: "format_bar", Title: "格式工具条",
			Desc: "富文本格式条：加粗、斜体、下划线、链接与对齐。",
			Hint: "选中文本后点击按钮；格式结构被就地修改，返回动作码。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.FormatBar("format-demo", &s.format)
				return s.respond("format_bar", fmt.Sprintf("动作=%d，加粗=%s，下划线=%s",
					r, onoff(s.format.Bold), onoff(s.format.Underline)))
			},
		},
		{
			Name: "prop_text", Title: "属性文本行",
			Desc: "检查器里的文本属性行，左侧标签右侧输入。",
			Hint: "编辑文本；内容写回字符串。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.PropText("名称", &s.propText)
				return s.respond("prop_text", fmt.Sprintf("变化=%s，值=%q", yesno(r), s.propText))
			},
		},
		{
			Name: "prop_int", Title: "属性整数行",
			Desc: "检查器里的整数属性行，带步进。",
			Hint: "点击步进或输入；值写回 int。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.PropInt("数量", &s.propInt)
				return s.respond("prop_int", fmt.Sprintf("变化=%s，值=%d", yesno(r), s.propInt))
			},
		},
		{
			Name: "prop_float", Title: "属性小数行",
			Desc: "检查器里的浮点属性行，可拖动调节。",
			Hint: "拖动或输入；值写回 float32。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.PropFloat("粗糙度", &s.propFloat)
				return s.respond("prop_float", fmt.Sprintf("变化=%s，值=%.2f", yesno(r), s.propFloat))
			},
		},
		{
			Name: "prop_bool", Title: "属性开关行",
			Desc: "检查器里的布尔属性行。",
			Hint: "点击开关；值写回 bool。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.PropBool("投射阴影", &s.propBool)
				return s.respond("prop_bool", fmt.Sprintf("变化=%s，值=%s", yesno(r), onoff(s.propBool)))
			},
		},
		{
			Name: "prop_color", Title: "属性颜色行",
			Desc: "检查器里的颜色属性行，点击打开取色器。",
			Hint: "点击色块取色；颜色写回 Color。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.PropColor("基色", &s.propColor)
				return s.respond("prop_color", fmt.Sprintf("变化=%s，颜色=#%02X%02X%02X",
					yesno(r), s.propColor.R, s.propColor.G, s.propColor.B))
			},
		},
		{
			Name: "prop_enum", Title: "属性枚举行",
			Desc: "检查器里的下拉枚举属性行。",
			Hint: "打开下拉选择；下标写回 int。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				items := []string{"标准", "高光", "透明", "自发光"}
				r := c.PropEnum("材质", items, &s.propEnumIdx)
				return s.respond("prop_enum", fmt.Sprintf("变化=%s，选择=%s",
					yesno(r), idxName(items, s.propEnumIdx)))
			},
		},
		{
			Name: "prop_vec", Title: "属性向量行",
			Desc: "二、三、四分量向量属性行，常用于位置、缩放与颜色。",
			Hint: "逐分量拖动或输入；三个切片都会被就地修改。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r2 := c.PropVec2("偏移", s.propVec2)
				r3 := c.PropVec3("缩放", s.propVec3)
				r4 := c.PropVec4("颜色", s.propVec4)
				return s.respond("prop_vec", fmt.Sprintf("变化=%s/%s/%s，v2=%v v3=%v v4=%v",
					yesno(r2), yesno(r3), yesno(r4), s.propVec2, s.propVec3, s.propVec4))
			},
		},
		{
			Name: "seed_field", Title: "随机种子",
			Desc: "带锁定按钮的随机种子输入，用于可复现的结果。",
			Hint: "输入种子或点击锁定/随机；种子与锁定状态写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.SeedField("seed", &s.seed, &s.seedLocked)
				return s.respond("seed_field", fmt.Sprintf("动作=%d，seed=%d，锁定=%s",
					r, s.seed, yesno(s.seedLocked)))
			},
		},
		{
			Name: "shortcut_recorder", Title: "快捷键录制",
			Desc: "点击后按下组合键即可录制快捷键。",
			Hint: "点击控件后按键；组合键写回，返回是否变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ShortcutRecorder("shortcut-demo", &s.keyCombo)
				return s.respond("shortcut_recorder", fmt.Sprintf("变化=%s，当前=%q",
					yesno(r), c.ShortcutLabel(s.keyCombo)))
			},
		},
		{
			Name: "password_strength", Title: "密码强度",
			Desc: "根据密码内容评估强度，返回 0–4 的等级。",
			Hint: "修改上面的密码输入框，观察强度等级变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				c.Input("password-demo", &s.password)
				r := c.PasswordStrength(s.password)
				return s.respond("password_strength", fmt.Sprintf("等级=%d/4", r))
			},
		},
		{
			Name: "color_picker", Title: "取色器",
			Desc: "色相、饱和度与明度取色，支持透明度。",
			Hint: "点击色块打开取色面板；颜色写回 Color。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.ColorPicker("color-demo", &s.colorValue)
				return s.respond("color_picker", fmt.Sprintf("变化=%s，颜色=#%02X%02X%02X",
					yesno(r), s.colorValue.R, s.colorValue.G, s.colorValue.B))
			},
		},
		{
			Name: "palette_strip", Title: "调色板",
			Desc: "一排可锁定与替换的色块，适合主题与标注色板。",
			Hint: "点击色块选色，点击锁改变锁定状态；颜色与锁定写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.PaletteStrip("palette-demo", s.palette, s.paletteLock)
				return s.respond("palette_strip", fmt.Sprintf("动作=%d，色板=%d 色", r, len(s.palette)))
			},
		},
		{
			Name: "kv_editor", Title: "键值编辑器",
			Desc: "环境变量式的键值对编辑，支持启用、密文与添加行。",
			Hint: "编辑键与值，勾选启用；返回变化标志。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.KvEditor("kv-demo", s.kvPairs, &s.kvCount)
				return s.respond("kv_editor", fmt.Sprintf("变化=%s，共 %d 项", yesno(r), s.kvCount))
			},
		},
		{
			Name: "query_builder", Title: "查询构建器",
			Desc: "可视化组合筛选条件，支持嵌套分组与字段类型。",
			Hint: "修改条件、添加分组；节点与计数写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.QueryBuilder("query-demo", s.queryFields, s.queryNodes, &s.queryCount)
				return s.respond("query_builder", fmt.Sprintf("变化=%s，条件数=%d", yesno(r), s.queryCount))
			},
		},
		{
			Name: "filter_bar", Title: "筛选条",
			Desc: "多字段筛选下拉加搜索框，适合列表页。",
			Hint: "选择字段与选项或输入搜索；选中项和搜索文本写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.FilterBar("filter-demo", s.filterFields, &s.filterSel, &s.filterSearch)
				return s.respond("filter_bar", fmt.Sprintf("变化=%s，选中=%d，搜索=%q",
					yesno(r), s.filterSel, s.filterSearch))
			},
		},
		{
			Name: "request_bar", Title: "请求条",
			Desc: "HTTP 方法、URL 与发送按钮组成的请求条。",
			Hint: "选择方法、编辑 URL 后发送；返回发送/取消/变化。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				r := c.RequestBarEx("request-demo", &s.reqMethod, &s.reqURL)
				return s.respond("request_bar", fmt.Sprintf("发送=%s，取消=%s，变化=%s，方法=%d %s",
					yesno(r.Send), yesno(r.Cancel), yesno(r.Changed), s.reqMethod, s.reqURL))
			},
		},
		{
			Name: "file_picker", Title: "文件选择器",
			Desc: "调用原生打开/保存对话框，结果写回路径。",
			Hint: "点击按钮打开对话框；确认后路径写回并返回 true。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if c.Button("打开文件选择器…") {
					s.pickerOpen = true
				}
				r := c.FilePicker("file-demo", &s.pickerOpen, &s.pickerOut)
				return s.respond("file_picker", fmt.Sprintf("打开=%s，结果=%s，路径=%q",
					yesno(s.pickerOpen), yesno(r), s.pickerOut))
			},
		},
		{
			Name: "file_browser", Title: "文件浏览器",
			Desc: "内置的文件浏览列表，可切换目录并选择文件。",
			Hint: "双击进入目录或选择文件；路径与结果写回。",
			Draw: func(c *cuigo.Ctx, s *State) string {
				if s.browserPath == "" {
					s.browserPath = "."
				}
				r := c.FileBrowser("browser-demo", &s.browserPath)
				return s.respond("file_browser", fmt.Sprintf("导航=%s，错误=%s，选中=%q",
					yesno(r.Navigated), yesno(r.Error), r.Selected))
			},
		},
	}
}
