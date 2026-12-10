// Command allwidgets is a gallery of every CUI control exposed by the cuigo
// direct bindings. Every entry shows a Chinese title, a Chinese description of
// what the control is for, a Chinese note on how to interact with it, and a
// live "响应" line that reports everything the control returned or wrote back
// this frame. Every interaction is also appended to the response log on the
// right.
package main

import (
	"fmt"
	"os"
	"strconv"

	cuigo "github.com/jjwinmgx/cui-go"
)

// Demo is one control demonstration.
type Demo struct {
	// Name is the CUI widget name, shown as a badge so the gallery doubles as
	// an index of the binding surface.
	Name string
	// Title is the Chinese name of the control.
	Title string
	// Desc explains in Chinese what the control is for.
	Desc string
	// Hint explains in Chinese how to interact with it and what comes back.
	Hint string
	// Draw renders the control with real data and returns a Chinese summary of
	// everything the control returned or wrote back this frame.
	Draw func(c *cuigo.Ctx, s *State) string
}

// Category groups demos under one Chinese heading.
type Category struct {
	Name  string
	Brief string
	Demos []Demo
}

var categories = []Category{
	{"文本与基础", "文本、图标、徽标、头像、提示与状态展示", catBasic()},
	{"按钮与动作", "按钮、工具栏、动作面板与文件/签名类动作", catButtons()},
	{"文本输入", "单行、多行、数字、金额、标签与属性编辑器", catInputs()},
	{"开关与选择", "复选、开关、单选、下拉、分段、页签与多选", catChoice()},
	{"数值调节", "滑块、旋钮、推子、刻度条与仪表", catSliders()},
	{"日期与时间", "日期、时间、日历、甘特、排程与时间轴", catDateTime()},
	{"表格与列表", "表格、树、虚拟列表、看板与结构化编辑器", catData()},
	{"代码与文本处理", "代码、JSON、十六进制、差异、堆栈与日志终端", catDev()},
	{"图表与可视化", "折线、柱状、散点、热力、桑基、火焰图与瀑布图", catCharts()},
	{"AI 与协作", "智能体计划、工具调用、语音、在线光标与引用", catAI()},
	{"动效文字", "渐变、闪烁、滚动数字与打字机等文字动效", catFX()},
	{"布局容器", "盒、行、列、卡片、滚动、分割、停靠与节点编辑器", catLayout()},
	{"浮层与菜单", "对话框、抽屉、弹出层、菜单、命令面板与聚焦遮罩", catOverlay()},
}

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:      "CUI Go 控件总览",
		Width:      1640,
		Height:     980,
		MinWidth:   1100,
		MinHeight:  720,
		Theme:      cuigo.ThemeLight,
		Accent:     cuigo.AccentBlue,
		Continuous: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "无法创建窗口:", err)
		os.Exit(1)
	}
	s := newState()
	var demoTex *cuigo.Texture
	if v := os.Getenv("CUI_GO_CAT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < len(categories) {
			s.cat = n
		}
	}
	if v := os.Getenv("CUI_GO_CAT_NAME"); v != "" {
		for i, cat := range categories {
			if cat.Name == v {
				s.cat = i
			}
		}
	}
	if v := os.Getenv("CUI_GO_DEMO"); v != "" {
		for i := range categories {
			for j := range categories[i].Demos {
				if categories[i].Demos[j].Name == v {
					d := categories[i].Demos[j]
					categories[i].Demos = append([]Demo{d}, append(categories[i].Demos[:j:j], categories[i].Demos[j+1:]...)...)
					s.cat = i
				}
			}
		}
	}
	demoTex = app.NewTexture(320, 180, demoImage(320, 180))
	if demoTex != nil {
		s.avatarImage = demoTex.Handle()
	}
	app.RunDirect(func(c *cuigo.Ctx) {
		if demoTex == nil {
			demoTex = app.NewTexture(320, 180, demoImage(320, 180))
			if demoTex != nil {
				s.avatarImage = demoTex.Handle()
			}
		}
		draw(c, s)
	})
}

func draw(c *cuigo.Ctx, s *State) {
	c.Split("root", &s.rootSplit, func() {
		drawSidebar(c, s)
		c.SplitNext()
		c.Split("main", &s.mainSplit, func() {
			drawMain(c, s)
			c.SplitNext()
			drawLog(c, s)
		})
	})
}

func drawSidebar(c *cuigo.Ctx, s *State) {
	c.Column(func() {
		c.Heading("CUI Go 控件总览", 2)
		c.Muted(fmt.Sprintf("%d 个分类 · %d 个控件示例", len(categories), totalDemos()))
		c.Separator()
		c.Scroll(func() {
			for i, cat := range categories {
				label := fmt.Sprintf("%s（%d）", cat.Name, len(cat.Demos))
				if i == s.cat {
					label = "▶ " + label
				}
				if c.Button(label) {
					if s.cat != i {
						s.cat = i
						s.note("导航", "切换到分类「"+cat.Name+"」")
					}
				}
			}
			c.Separator()
			if c.Button("清空响应日志") {
				s.log.Clear()
				s.responses = 0
			}
			c.Muted(fmt.Sprintf("累计交互响应：%d 次", s.responses))
		})
	})
}

func drawMain(c *cuigo.Ctx, s *State) {
	cat := categories[s.cat]
	c.Column(func() {
		c.Heading(cat.Name, 2)
		c.Muted(cat.Brief)
		c.Separator()
		c.Scroll(func() {
			for _, d := range cat.Demos {
				drawDemo(c, s, d)
			}
		})
	})
}

func drawDemo(c *cuigo.Ctx, s *State, d Demo) {
	c.Card(func() {
		c.Row(func() {
			c.Heading(d.Title, 4)
			c.Badge(d.Name)
		})
		c.Muted(d.Desc)
		c.Secondary("交互：" + d.Hint)
		c.Separator()
		resp := d.Draw(c, s)
		if resp == "" {
			resp = "本帧无变化"
		}
		c.Secondary("响应：" + resp)
	})
	c.Gap(10)
}

func drawLog(c *cuigo.Ctx, s *State) {
	c.ColumnFill(func() {
		c.Heading("交互响应日志", 3)
		c.Muted("控件的返回值与回写状态变化时追加一行")
		c.LogViewFill("response-log", s.log)
	})
}

func totalDemos() int {
	n := 0
	for _, c := range categories {
		n += len(c.Demos)
	}
	return n
}

// demoImage builds a small RGBA gradient used to exercise the image widgets.
func demoImage(w, h int) []byte {
	pix := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			pix[i+0] = uint8(60 + 120*x/w)
			pix[i+1] = uint8(120 + 80*y/h)
			pix[i+2] = uint8(200 - 100*x/w)
			pix[i+3] = 255
		}
	}
	return pix
}
