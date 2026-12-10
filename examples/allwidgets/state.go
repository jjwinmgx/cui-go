package main

import (
	"fmt"

	cuigo "github.com/jjwinmgx/cui-go"
)

// State holds every value the demos bind to. CUI is immediate-mode, so the
// gallery keeps all widget state here and passes pointers into it each frame;
// whatever the widget writes back is what the next frame shows.
type State struct {
	// navigation
	cat       int
	rootSplit float32
	mainSplit float32
	responses int
	lastResp  map[string]string
	logSeq    int
	log       *cuigo.LogBuffer

	// 文本与基础
	linkClicks     int
	toastHandle    int
	bannerOpen     bool
	alertDismissed bool
	chipSelected   bool
	tileOn         bool
	statusBtn      int
	statusSpin     int
	statusTag      int
	resultCard     bool
	typingName     string
	emojiPicked    string
	avatarImage    uintptr

	// 按钮与动作
	btnClicks     int
	holdFired     bool
	confirmArmed  bool
	splitBtnIdx   int
	optActionIdx  int
	speedDialIdx  int
	respActionIdx int
	copyClicks    int
	dropCount     int
	sigChanged    bool
	tbRadioIdx    int
	tbCycleIdx    int
	page          int
	pageCount     int

	// 文本输入
	inputText    string
	textareaText string
	searchText   string
	inlineText   string
	tagText      string
	composerText string
	otpCode      string
	numberValue  float64
	moneyValue   float64
	propText     string
	propInt      int
	propFloat    float32
	propBool     bool
	propColor    cuigo.Color
	propEnumIdx  int
	propVec2     []float32
	propVec3     []float32
	propVec4     []float32
	seed         uint32
	seedLocked   bool
	keyCombo     cuigo.CuiKeyCombo
	pickerOpen   bool
	pickerOut    string
	browserPath  string
	colorValue   cuigo.Color
	palette      []cuigo.Color
	paletteLock  []bool
	format       cuigo.CuiTextFormat
	password     string

	// 开关与选择
	chk           bool
	sw            bool
	radioVal      int
	radioGroupIdx int
	radioCardIdx  int
	selectIdx     int
	segmentedIdx  int
	tabsIdx       int
	tabBarSel     int
	wheelIdx      int
	toggleValues  []bool
	multiSel      []bool
	aspectIdx     int
	modelSel      int
	themeMode     int
	rating        int
	reactions     []cuigo.CuiReaction

	// 数值调节
	sliderV  float32
	rangeLo  float32
	rangeHi  float32
	knobV    float32
	faderV   float32
	scrubV   float32
	rulerV   float32
	gradV    float32
	stepV    int
	ratioV   float32
	histBins []float32
	histLo   float32
	histHi   float32
	curveKeys  []cuigo.CuiCurveKey
	curveCount int
	gradStops  []cuigo.CuiGradientStop
	gradCount  int
	waveProgress float32
	counterV float64
	countdnV float64
	ctxUsed  float32
	ctxLimit float32
	meterUsed  float32
	meterTotal float32
	gaugeV     float32
	ringV      float32
	radialV    float32
	spark      []float32
	levels     []float32

	// 日期与时间
	date        cuigo.Date
	dateRange   cuigo.DateRange
	hour        int
	minute      int
	calDate     cuigo.Date
	rangeCal    cuigo.DateRange
	month       cuigo.Date
	monthEvents []cuigo.CuiMonthEvent
	weekStart   cuigo.Date
	weekEvents  []cuigo.CuiCalEvent
	calHeatStart  cuigo.Date
	calHeatValues []float32
	ganttTasks  []cuigo.CuiGanttTask
	cron        string
	eventTimes  []float64
	eventCount  int
	tlTracks    []cuigo.CuiTimelineTrack
	tlTime      float32
	tourStep    int

	// 表格与列表
	tableCols     []cuigo.CuiTableColumn
	tableSel      int
	gridCols      []cuigo.CuiGridColumn
	gridFirst     int
	gridLast      int
	gridSel       int
	gridEdit      string
	treeOpen      []bool
	treeNodes     []cuigo.CuiTreeNode
	vlistFirst    int
	vlistLast     int
	pathSegments  []string
	tocItems      []cuigo.CuiTocItem
	kvPairs       []cuigo.CuiKvPair
	kvCount       int
	queryFields   []cuigo.CuiQueryField
	queryNodes    []cuigo.CuiQueryNode
	queryCount    int
	filterFields  []cuigo.CuiFilterField
	filterSel     uint32
	filterSearch  string
	selActions    []cuigo.CuiSelectionAction
	selCount      int
	checkSteps    []cuigo.CuiCheckStep
	flags         []cuigo.CuiFeatureFlag
	flagEnvs      []string
	docTabs       []cuigo.CuiDocTab
	docSel        int
	reorderOrder  []int
	swipeLeft     []cuigo.CuiSwipeAction
	swipeRight    []cuigo.CuiSwipeAction
	cardStackN    int
	kanbanCols    [][]int
	kanbanMove    cuigo.CuiKanbanMove
	listItemSel   int
	navSel        int

	// 代码与文本处理
	codeText    string
	jsonText    string
	hexData     []uint8
	hexSel      cuigo.CuiHexSelection
	diffOld     string
	diffNew     string
	blameLines  []string
	blameCommit []int
	blameCmts   []cuigo.CuiBlameCommit
	frames      []cuigo.CuiStackFrame
	diags       []cuigo.CuiDiagnostic
	tests       []cuigo.CuiTestItem
	covFiles    []cuigo.CuiCoverageFile
	keymap      []cuigo.CuiKeymapBinding
	regexPat    string
	regexText   string
	mdText      string
	expandText  string
	appLog      *cuigo.LogBuffer
	term        *cuigo.TerminalBuffer

	// 图表与可视化
	series        []cuigo.CuiSeries
	donutValues   []float32
	donutLabels   []string
	radarAxes     []string
	scatter       []cuigo.CuiScatterSeries
	dotSeries     []cuigo.CuiDotSeries
	dotCount      int
	heatValues    []float32
	heatRows      int
	heatCols      int
	candles       []cuigo.CuiCandle
	funnelStages  []cuigo.CuiVizItem
	treemapItems  []cuigo.CuiVizItem
	waffleItems   []cuigo.CuiVizItem
	barListItems  []cuigo.CuiVizItem
	splitBarItems []cuigo.CuiVizItem
	rings         []cuigo.CuiVizItem
	meterParts    []cuigo.CuiMeterPart
	tickerItems   []cuigo.CuiTickerItem
	uptime        []cuigo.CuiUptimeService
	histSeries    []cuigo.CuiHistogramSeries
	histSelStart  float64
	histSelEnd    float64
	netRequests   []cuigo.CuiNetRequest
	flameSpans    []cuigo.CuiFlameSpan
	flameView     cuigo.CuiFlameView
	flameSel      int
	traceTracks   []cuigo.CuiTraceTrack
	traceSpans    []cuigo.CuiTraceSpan
	traceView     cuigo.CuiTraceView
	traceSel      int
	pipeStages    []string
	pipeJobs      []cuigo.CuiPipelineJob
	graphNodes    []cuigo.CuiGraphNode
	graphEdges    []cuigo.CuiGraphEdge
	sankeyNodes   []string
	sankeyLinks   []cuigo.CuiSankeyLink

	// AI 与协作
	planSteps  []cuigo.CuiPlanStep
	voiceState int
	voiceNote  cuigo.CuiVoiceNote
	nowPlaying cuigo.CuiNowPlaying
	liveUsers  []cuigo.CuiLiveUser
	sources    []cuigo.CuiSource
	apiEnds    []cuigo.CuiApiEndpoint
	commits    []cuigo.CuiCommit
	models     []cuigo.CuiModel

	// 布局容器
	accOpen      bool
	expOpen      bool
	dockOpen     bool
	carouselIdx  int
	innerSplit   float32
	statusText   string
	nodeView     cuigo.CuiNodeView
	nodeX        []float32
	nodeY        []float32
	nodeSel      int
	canvasView   cuigo.CuiNodeView
	crop         cuigo.Rect
	imgView      cuigo.CuiImageView
	imgCompare   float32
	inspectorSel int

	// 请求条
	reqMethod int
	reqURL    string

	// 浮层与菜单
	dialogOpen    bool
	sheetOpen     bool
	veilRevealed  bool
	popoverOpen   bool
	cmdOpen       bool
	commands      []cuigo.CuiCommand
	pathMenuSeg   int
	ttMenuNode    int
	menuPick      string
	contextPick   string
}

func newState() *State {
	s := &State{
		rootSplit: 0.16,
		mainSplit: 0.70,
		lastResp:  map[string]string{},
		log:       cuigo.NewLogBuffer(4096, 512*1024),
		appLog:    cuigo.NewLogBuffer(2048, 256*1024),
		term:      cuigo.NewTerminalBuffer(4096, 256*1024),
	}

	// 文本与基础
	s.typingName = "林晓"
	s.statusBtn = 0
	s.statusSpin = 1
	s.statusTag = 1

	// 按钮与动作
	s.page = 1
	s.pageCount = 12
	s.confirmArmed = false

	// 文本输入
	s.inputText = "张三"
	s.textareaText = "第一行\n第二行\n第三行"
	s.searchText = ""
	s.inlineText = "双击可编辑"
	s.tagText = "go,cui,即时模式"
	s.composerText = ""
	s.otpCode = ""
	s.numberValue = 42
	s.moneyValue = 1280.5
	s.propText = "材质名称"
	s.propInt = 3
	s.propFloat = 0.5
	s.propBool = true
	s.propColor = cuigo.RGB(0x3B82F6)
	s.propEnumIdx = 1
	s.propVec2 = []float32{0.25, 0.75}
	s.propVec3 = []float32{0.2, 0.4, 0.6}
	s.propVec4 = []float32{0.1, 0.2, 0.3, 0.4}
	s.seed = 20241202
	s.seedLocked = false
	s.colorValue = cuigo.RGB(0x10B981)
	s.palette = []cuigo.Color{
		cuigo.RGB(0xEF4444), cuigo.RGB(0xF59E0B), cuigo.RGB(0x10B981),
		cuigo.RGB(0x3B82F6), cuigo.RGB(0x8B5CF6),
	}
	s.paletteLock = make([]bool, len(s.palette))
	s.password = "Cui#2024"

	// 开关与选择
	s.chk = true
	s.sw = false
	s.radioVal = 1
	s.radioGroupIdx = 0
	s.radioCardIdx = 1
	s.selectIdx = 2
	s.segmentedIdx = 0
	s.tabsIdx = 1
	s.tabBarSel = 0
	s.wheelIdx = 3
	s.toggleValues = []bool{true, false, true, false}
	s.multiSel = []bool{true, false, false, true, false}
	s.aspectIdx = 0
	s.modelSel = 0
	s.rating = 3
	s.reactions = []cuigo.CuiReaction{
		{Icon: cuigo.IconCheck, Count: 12, Active: true},
		{Icon: cuigo.IconSparkles, Count: 3, Active: false},
		{Icon: cuigo.IconZap, Count: 7, Active: false},
	}

	// 数值调节
	s.sliderV = 0.4
	s.rangeLo, s.rangeHi = 0.2, 0.8
	s.knobV = 0.6
	s.faderV = 0.35
	s.scrubV = 12.5
	s.rulerV = 0.55
	s.gradV = 0.5
	s.stepV = 3
	s.ratioV = 0.4
	s.histBins = []float32{2, 5, 9, 14, 18, 12, 7, 4, 2, 1}
	s.histLo, s.histHi = 0.25, 0.75
	s.counterV = 1280
	s.countdnV = 90
	s.ctxUsed, s.ctxLimit = 6200, 8000
	s.meterUsed, s.meterTotal = 3.2, 8
	s.gaugeV = 0.72
	s.ringV = 0.45
	s.radialV = 68
	s.spark = []float32{0.2, 0.5, 0.3, 0.8, 0.6, 0.9, 0.4, 0.7}
	s.levels = []float32{0.2, 0.6, 0.9, 0.4}

	// 日期与时间
	s.date = cuigo.Date{Year: 2026, Month: 12, Day: 2}
	s.dateRange = cuigo.DateRange{
		Start: cuigo.Date{Year: 2026, Month: 12, Day: 1},
		End:   cuigo.Date{Year: 2026, Month: 12, Day: 10},
	}
	s.hour, s.minute = 9, 30
	s.calDate = s.date
	s.rangeCal = s.dateRange
	s.month = cuigo.Date{Year: 2026, Month: 12, Day: 1}
	s.monthEvents = []cuigo.CuiMonthEvent{
		{Title: "版本评审", Start: cuigo.Date{Year: 2026, Month: 12, Day: 3}, End: cuigo.Date{Year: 2026, Month: 12, Day: 3}, Time: 9.5, Tone: 1},
		{Title: "发布窗口", Start: cuigo.Date{Year: 2026, Month: 12, Day: 8}, End: cuigo.Date{Year: 2026, Month: 12, Day: 10}, AllDay: true, Tone: 4},
		{Title: "团队复盘", Start: cuigo.Date{Year: 2026, Month: 12, Day: 15}, End: cuigo.Date{Year: 2026, Month: 12, Day: 15}, Time: 14, Tone: 2},
	}
	s.weekStart = cuigo.Date{Year: 2026, Month: 11, Day: 30}
	s.weekEvents = []cuigo.CuiCalEvent{
		{Title: "站会", Detail: "同步进度", Day: 0, Start: 9.5, End: 10, Tone: 1},
		{Title: "设计评审", Detail: "新控件", Day: 1, Start: 14, End: 15.5, Tone: 5},
		{Title: "代码走查", Detail: "绑定层", Day: 3, Start: 10, End: 12, Tone: 2},
		{Title: "周会", Detail: "全员", Day: 4, Start: 16, End: 17, Tone: 3},
	}
	s.calHeatStart = cuigo.Date{Year: 2026, Month: 11, Day: 1}
	s.curveKeys = []cuigo.CuiCurveKey{
		{X: 0, Y: 0.2, InDx: -0.2, OutDx: 0.2, Mode: 2},
		{X: 1, Y: 0.8, InDx: -0.2, OutDx: 0.2, Mode: 2},
		{X: 2, Y: 0.5, InDx: -0.2, OutDx: 0.2, Mode: 2},
	}
	s.curveCount = len(s.curveKeys)
	s.gradStops = []cuigo.CuiGradientStop{
		{Pos: 0, Color: cuigo.RGB(0x3B82F6)},
		{Pos: 0.5, Color: cuigo.RGB(0x8B5CF6)},
		{Pos: 1, Color: cuigo.RGB(0xF59E0B)},
	}
	s.gradCount = len(s.gradStops)
	s.waveProgress = 0.35
	s.calHeatValues = make([]float32, 60)
	for i := range s.calHeatValues {
		s.calHeatValues[i] = float32((i*7)%13) / 12
	}
	s.ganttTasks = []cuigo.CuiGanttTask{
		{Name: "需求梳理", Owner: "林晓", Start: 0, End: 3, Progress: 1, Tone: 2, State: 1},
		{Name: "绑定层重写", Owner: "周航", Start: 2, End: 8, Progress: 0.6, Tone: 1, State: 2, DependsOn: -1},
		{Name: "示例重写", Owner: "陈默", Start: 6, End: 12, Progress: 0.2, Tone: 5, State: 3, DependsOn: -1},
		{Name: "验收发布", Owner: "全员", Start: 12, End: 14, Progress: 0, Tone: 3, State: 0, Milestone: true},
	}
	s.cron = "0 9 * * 1-5"
	s.eventTimes = []float64{0.5, 1.25, 2.0, 3.5, 4.25}
	s.eventCount = len(s.eventTimes)
	s.tlTracks = []cuigo.CuiTimelineTrack{
		{
			Name: "位置", Icon: cuigo.IconGrid3x3, Depth: 0, Color: 0,
			Keys: []cuigo.CuiCurveKey{
				{X: 0, Y: 0, InDx: -0.2, InDy: 0, OutDx: 0.2, OutDy: 0, Mode: 0},
				{X: 2, Y: 1, InDx: -0.2, InDy: 0, OutDx: 0.2, OutDy: 0, Mode: 0},
				{X: 4, Y: 0.4, InDx: -0.2, InDy: 0, OutDx: 0.2, OutDy: 0, Mode: 0},
			},
			KeySelected: []bool{false, false, false},
		},
		{
			Name: "缩放", Icon: cuigo.IconSparkles, Depth: 0, Color: 2,
			Keys: []cuigo.CuiCurveKey{
				{X: 0, Y: 1, Mode: 2},
				{X: 3, Y: 1.6, Mode: 2},
			},
			KeySelected: []bool{false, false},
			Clips: []cuigo.CuiTimelineClip{
				{Start: 1, End: 2.5, Name: "推镜"},
			},
		},
	}
	s.tlTime = 1.0
	s.tourStep = -1

	// 表格与列表
	s.tableCols = []cuigo.CuiTableColumn{
		{Title: "姓名", Width: cuigo.Px(140), Sortable: true},
		{Title: "角色", Width: cuigo.Px(120)},
		{Title: "城市", Width: cuigo.Px(120), Sortable: true},
		{Title: "提交数", Width: cuigo.Px(100), Align: 3, Sortable: true},
	}
	s.gridCols = []cuigo.CuiGridColumn{
		{Title: "模块", Width: 180, Sortable: true},
		{Title: "状态", Width: 120},
		{Title: "覆盖率", Width: 110, Align: 3, Sortable: true},
	}
	s.treeOpen = []bool{true, true, false, false, false}
	s.treeNodes = []cuigo.CuiTreeNode{
		{Parent: -1, FirstChild: 1, NextSibling: -1, Flags: 2},
		{Parent: 0, FirstChild: 2, NextSibling: 3, Flags: 2},
		{Parent: 1, FirstChild: -1, NextSibling: -1, Flags: 0},
		{Parent: 0, FirstChild: 4, NextSibling: -1, Flags: 2},
		{Parent: 3, FirstChild: -1, NextSibling: -1, Flags: 0},
	}
	s.pathSegments = []string{"工作区", "cui-go", "examples", "allwidgets"}
	s.tocItems = []cuigo.CuiTocItem{
		{Title: "简介", Anchor: "intro", Level: 1},
		{Title: "安装", Anchor: "install", Level: 1},
		{Title: "快速开始", Anchor: "quickstart", Level: 2},
		{Title: "控件一览", Anchor: "widgets", Level: 1},
	}
	s.kvPairs = []cuigo.CuiKvPair{
		{Key: "DATABASE_URL", Value: "postgres://localhost/app", Enabled: true},
		{Key: "API_TOKEN", Value: "sk-********", Enabled: true, Secret: true},
		{Key: "LOG_LEVEL", Value: "info", Enabled: false},
	}
	s.kvCount = len(s.kvPairs)
	s.queryFields = []cuigo.CuiQueryField{
		{Name: "标题", Type: 0},
		{Name: "状态", Type: 2, Choices: []string{"待办", "进行中", "已完成"}},
		{Name: "估算工时", Type: 1},
		{Name: "已归档", Type: 3},
	}
	s.queryNodes = []cuigo.CuiQueryNode{
		{Depth: 0, Group: true, Any: true},
		{Depth: 1, Field: 0, Op: 0, Value: "绑定层"},
		{Depth: 1, Field: 1, Op: 1, Value: "进行中"},
	}
	s.queryCount = len(s.queryNodes)
	s.filterFields = []cuigo.CuiFilterField{
		{Name: "状态", Icon: cuigo.IconCheck, Options: []string{"全部", "进行中", "已完成"}},
		{Name: "负责人", Icon: cuigo.IconUsers, Options: []string{"全部", "林晓", "周航", "陈默"}},
	}
	s.selActions = []cuigo.CuiSelectionAction{
		{Icon: cuigo.IconCheck, Label: "标记完成", Tone: 2},
		{Icon: cuigo.IconCopy, Label: "复制", Tone: 1},
		{Icon: cuigo.IconX, Label: "删除", Tone: 4},
	}
	s.selCount = 3
	s.checkSteps = []cuigo.CuiCheckStep{
		{Title: "拉取分支", Description: "git pull --rebase", Action: "拉取", Done: true},
		{Title: "运行测试", Description: "go test ./...", Action: "运行", Done: false},
		{Title: "生成文档", Description: "go doc -all", Action: "生成", Done: false},
	}
	s.flagEnvs = []string{"开发", "预发", "生产"}
	s.flags = []cuigo.CuiFeatureFlag{
		{Key: "new_gallery", Description: "新版控件总览", On: []bool{true, true, false}, Rollout: []int{100, 50, 0}},
		{Key: "gpu_canvas", Description: "GPU 加速画布", On: []bool{true, false, false}, Rollout: []int{100, 10, 0}},
	}
	s.docTabs = []cuigo.CuiDocTab{
		{Title: "main.go", Icon: cuigo.IconFile, Dirty: true},
		{Title: "state.go", Icon: cuigo.IconFile},
		{Title: "README.md", Icon: cuigo.IconFile, Tooltip: "说明文档"},
	}
	s.reorderOrder = []int{0, 1, 2, 3, 4}
	s.swipeLeft = []cuigo.CuiSwipeAction{
		{Icon: cuigo.IconCheck, Label: "完成", Tone: 2},
	}
	s.swipeRight = []cuigo.CuiSwipeAction{
		{Icon: cuigo.IconX, Label: "删除", Tone: 4},
	}
	s.cardStackN = 3
	s.kanbanCols = [][]int{{1, 2}, {3}, {4}}
	s.kanbanMove = cuigo.CuiKanbanMove{Card: -1, FromColumn: -1, ToColumn: -1, ToIndex: -1}
	s.listItemSel = 0
	s.navSel = 1

	// 代码与文本处理
	s.codeText = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"你好，CUI\")\n}\n"
	s.jsonText = `{"name":"cui-go","stars":1280,"tags":["gui","cgo","immediate"],"nested":{"ok":true}}`
	s.hexData = []uint8{
		0x7F, 0x45, 0x4C, 0x46, 0x02, 0x01, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x02, 0x00, 0x3E, 0x00, 0x01, 0x00, 0x00, 0x00,
		0x40, 0x10, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}
	s.diffOld = "func add(a, b int) int {\n\treturn a - b\n}\n"
	s.diffNew = "func add(a, b int) int {\n\treturn a + b\n}\n"
	s.blameLines = []string{
		"package cuigo",
		"",
		"// Ctx 是一帧的 CUI 上下文。",
		"type Ctx struct { ui *C.cui_ctx }",
		"",
		"func (c *Ctx) Button(label string) bool {",
		"\treturn false",
		"}",
	}
	s.blameCommit = []int{0, 0, 1, 1, 1, 2, 2, 2}
	s.blameCmts = []cuigo.CuiBlameCommit{
		{Hash: "a1b2c3d", Author: "林晓", Summary: "初始化包结构", Time: 1730000000},
		{Hash: "e4f5a6b", Author: "周航", Summary: "加入 Ctx 与基础控件", Time: 1731000000},
		{Hash: "c7d8e9f", Author: "陈默", Summary: "补全按钮绑定", Time: 1732000000},
	}
	s.frames = []cuigo.CuiStackFrame{
		{Function: "main.main", File: "main.go", Line: 42, Column: 5,
			Source: []string{"func main() {", "\tapp.RunDirect(draw)", "}"}, SourceFirst: 40},
		{Function: "cuigo.(*App).RunDirect", File: "app.go", Line: 131, Column: 3,
			Source: []string{"for {", "\th := C.cuigo_direct_begin(a.p)", "}"}, SourceFirst: 129},
		{Function: "cui_frame", File: "cui_other.c", Line: 8123, Column: 1, External: true},
	}
	s.diags = []cuigo.CuiDiagnostic{
		{Severity: 0, Message: "未使用的变量 n", File: "main.go", Line: 12, Column: 5, Code: "unusedvar"},
		{Severity: 1, Message: "返回值未处理", File: "state.go", Line: 88, Column: 9, Code: "unhandled"},
		{Severity: 2, Message: "建议改用 slices.Contains", File: "util.go", Line: 30, Column: 11, Code: "modernize"},
		{Severity: 3, Message: "可提取为常量", File: "util.go", Line: 44, Column: 2, Code: "constify"},
	}
	s.tests = []cuigo.CuiTestItem{
		{Name: "binding", Depth: 0, Status: 2, Duration: 1.2},
		{Name: "TestToC", Depth: 1, Status: 2, Duration: 0.3},
		{Name: "TestFromC", Depth: 1, Status: 3, Duration: 0.4, Message: "count 未回写"},
		{Name: "gallery", Depth: 0, Status: 1, Duration: -1},
		{Name: "TestEveryWidget", Depth: 1, Status: 0, Duration: -1},
	}
	s.covFiles = []cuigo.CuiCoverageFile{
		{Path: "direct_widgets.go", Lines: 1714, LinesHit: 1690, Branches: 240, BranchesHit: 221, Functions: 168, FunctionsHit: 168},
		{Path: "direct_scopes.go", Lines: 388, LinesHit: 372, Branches: 60, BranchesHit: 52, Functions: 50, FunctionsHit: 49},
		{Path: "direct_types.go", Lines: 2235, LinesHit: 1980, Branches: 310, BranchesHit: 260, Functions: 208, FunctionsHit: 190},
	}
	s.keymap = []cuigo.CuiKeymapBinding{
		{Combo: cuigo.CuiKeyCombo{Mods: 1, Key: 15}, Action: "全选", Category: 0},
		{Combo: cuigo.CuiKeyCombo{Mods: 1, Key: 32}, Action: "保存", Category: 0},
		{Combo: cuigo.CuiKeyCombo{Mods: 2, Key: 18}, Action: "搜索", Category: 1},
	}
	s.regexPat = `(?<year>\d{4})-(?<month>\d{2})`
	s.regexText = "发布于 2026-12，随后 2027-01 跟进"
	s.mdText = "# 标题\n\n这是一段 **加粗** 与 `行内代码`。\n\n- [x] 已完成\n- [ ] 待办\n\n[链接](https://example.com)"
	s.expandText = "这是一段很长的说明文字，默认折叠为两行，点击后展开全部内容，用于详情、备注与补充说明等场景。"

	// 图表与可视化
	s.series = []cuigo.CuiSeries{
		{Name: "本周", Values: []float32{12, 18, 15, 24, 30, 26, 33}, Color: cuigo.RGB(0x3B82F6)},
		{Name: "上周", Values: []float32{9, 14, 12, 18, 22, 20, 25}, Color: cuigo.RGB(0x94A3B8)},
	}
	s.donutValues = []float32{42, 28, 18, 12}
	s.donutLabels = []string{"桌面", "移动", "平板", "其它"}
	s.radarAxes = []string{"性能", "易用", "文档", "生态", "稳定"}
	s.scatter = []cuigo.CuiScatterSeries{
		{
			Name:   "实验组",
			Points: []cuigo.Vec2{{X: 1, Y: 2}, {X: 2, Y: 3.5}, {X: 3, Y: 2.8}, {X: 4, Y: 4.6}},
			Sizes:  []float32{6, 9, 7, 12},
			Color:  cuigo.RGB(0x3B82F6),
		},
		{
			Name:   "对照组",
			Points: []cuigo.Vec2{{X: 1, Y: 1.2}, {X: 2, Y: 2.1}, {X: 3, Y: 1.9}, {X: 4, Y: 2.6}},
			Sizes:  []float32{5, 7, 6, 8},
			Color:  cuigo.RGB(0xF59E0B),
		},
	}
	s.dotSeries = []cuigo.CuiDotSeries{
		{Values: []float32{0.2, 0.5, 0.3, 0.8, 0.6, 0.9, 0.4}, Name: "响应延迟", Accent: true},
		{Values: []float32{0.1, 0.3, 0.2, 0.5, 0.4, 0.6, 0.3}, Name: "排队时间"},
	}
	s.dotCount = 7
	s.heatRows, s.heatCols = 6, 12
	s.heatValues = make([]float32, s.heatRows*s.heatCols)
	for i := range s.heatValues {
		s.heatValues[i] = float32((i*5 + i/3) % 17) / 16
	}
	s.candles = []cuigo.CuiCandle{
		{Open: 100, High: 106, Low: 98, Close: 104, Volume: 1200},
		{Open: 104, High: 108, Low: 101, Close: 102, Volume: 980},
		{Open: 102, High: 111, Low: 100, Close: 109, Volume: 1500},
		{Open: 109, High: 112, Low: 105, Close: 107, Volume: 860},
		{Open: 107, High: 116, Low: 106, Close: 115, Volume: 1700},
	}
	s.funnelStages = []cuigo.CuiVizItem{
		{Label: "访问", Value: 10000, Color: cuigo.RGB(0x3B82F6)},
		{Label: "注册", Value: 4200, Color: cuigo.RGB(0x6366F1)},
		{Label: "激活", Value: 1800, Color: cuigo.RGB(0x8B5CF6)},
		{Label: "付费", Value: 620, Color: cuigo.RGB(0xA855F7)},
	}
	s.treemapItems = []cuigo.CuiVizItem{
		{Label: "direct_widgets.go", Value: 1714, Color: cuigo.RGB(0x3B82F6)},
		{Label: "direct_types.go", Value: 2235, Color: cuigo.RGB(0x10B981)},
		{Label: "direct_scopes.go", Value: 388, Color: cuigo.RGB(0xF59E0B)},
		{Label: "direct_helpers.go", Value: 900, Color: cuigo.RGB(0xEF4444)},
	}
	s.waffleItems = []cuigo.CuiVizItem{
		{Label: "已完成", Value: 62, Color: cuigo.RGB(0x10B981)},
		{Label: "进行中", Value: 24, Color: cuigo.RGB(0x3B82F6)},
		{Label: "未开始", Value: 14, Color: cuigo.RGB(0x94A3B8)},
	}
	s.barListItems = []cuigo.CuiVizItem{
		{Label: "Go", Value: 62, Color: cuigo.RGB(0x3B82F6)},
		{Label: "C", Value: 21, Color: cuigo.RGB(0x10B981)},
		{Label: "Python", Value: 11, Color: cuigo.RGB(0xF59E0B)},
		{Label: "其它", Value: 6, Color: cuigo.RGB(0x94A3B8)},
	}
	s.splitBarItems = []cuigo.CuiVizItem{
		{Label: "通过", Value: 78, Color: cuigo.RGB(0x10B981)},
		{Label: "失败", Value: 14, Color: cuigo.RGB(0xEF4444)},
		{Label: "跳过", Value: 8, Color: cuigo.RGB(0x94A3B8)},
	}
	s.rings = []cuigo.CuiVizItem{
		{Label: "活动", Value: 0.82, Color: cuigo.RGB(0xEF4444)},
		{Label: "锻炼", Value: 0.64, Color: cuigo.RGB(0x10B981)},
		{Label: "站立", Value: 0.45, Color: cuigo.RGB(0x3B82F6)},
	}
	s.meterParts = []cuigo.CuiMeterPart{
		{Name: "指令", Value: 0.42, Color: cuigo.RGB(0x3B82F6), Density: 1},
		{Name: "缓存", Value: 0.26, Color: cuigo.RGB(0x10B981), Density: 1},
		{Name: "分支", Value: 0.18, Color: cuigo.RGB(0xF59E0B), Density: 1},
		{Name: "其它", Value: 0.14, Color: cuigo.RGB(0x94A3B8), Density: 1},
	}
	s.tickerItems = []cuigo.CuiTickerItem{
		{Label: "请求量", Value: "12.4k", Delta: 0.08},
		{Label: "错误率", Value: "0.42%", Delta: -0.15, LowerIsBetter: true},
		{Label: "P95 延迟", Value: "186ms", Delta: 0.04, LowerIsBetter: true},
		{Label: "缓存命中", Value: "94.1%", Delta: 0.02},
	}
	s.uptime = []cuigo.CuiUptimeService{
		{Name: "API 网关", Days: uptimeDays(0.995)},
		{Name: "任务队列", Days: uptimeDays(0.97)},
		{Name: "对象存储", Days: uptimeDays(0.999)},
	}
	s.histSeries = []cuigo.CuiHistogramSeries{
		{Name: "成功", Counts: []float32{4, 9, 15, 22, 18, 11, 6, 3}, Tone: 2},
		{Name: "失败", Counts: []float32{1, 2, 3, 4, 3, 2, 1, 1}, Tone: 4},
	}
	s.histSelStart, s.histSelEnd = 2, 5
	s.netRequests = []cuigo.CuiNetRequest{
		{Name: "GET /api/Widgets", Method: "GET", Status: 200, Type: "json", Size: 18432, Start: 0,
			Timing: []float32{0.05, 0.12, 0.02, 0.01}},
		{Name: "POST /api/Events", Method: "POST", Status: 201, Type: "json", Size: 512, Start: 0.18,
			Timing: []float32{0.02, 0.08, 0.01, 0.01}},
		{Name: "GET /api/Icons.woff2", Method: "GET", Status: 304, Type: "font", Size: 0, Start: 0.3,
			Timing: []float32{0.01, 0.03, 0.01, 0.0}},
		{Name: "GET /api/Stats", Method: "GET", Status: 500, Type: "json", Size: 128, Start: 0.42,
			Timing: []float32{0.03, 0.4, 0.01, 0.02}},
	}
	s.flameSpans = []cuigo.CuiFlameSpan{
		{Name: "main", Start: 0, End: 10, Depth: 0, ColorKey: 0},
		{Name: "parse", Start: 0, End: 3, Depth: 1, ColorKey: 1},
		{Name: "layout", Start: 3, End: 7, Depth: 1, ColorKey: 2},
		{Name: "paint", Start: 7, End: 10, Depth: 1, ColorKey: 3},
		{Name: "tokenize", Start: 0, End: 1.5, Depth: 2, ColorKey: 4},
		{Name: "build", Start: 1.5, End: 3, Depth: 2, ColorKey: 5},
		{Name: "measure", Start: 3, End: 5, Depth: 2, ColorKey: 6},
		{Name: "place", Start: 5, End: 7, Depth: 2, ColorKey: 7},
	}
	s.flameView = cuigo.CuiFlameView{Start: 0, End: 10, Scroll: 0}
	s.traceTracks = []cuigo.CuiTraceTrack{
		{Name: "主线程", Collapsed: false},
		{Name: "渲染线程", Collapsed: false},
	}
	s.traceSpans = []cuigo.CuiTraceSpan{
		{Name: "frame", Start: 0, End: 16, Track: 0, Depth: 0, ColorKey: 0},
		{Name: "input", Start: 0, End: 2, Track: 0, Depth: 1, ColorKey: 1},
		{Name: "update", Start: 2, End: 9, Track: 0, Depth: 1, ColorKey: 2},
		{Name: "draw", Start: 9, End: 16, Track: 1, Depth: 0, ColorKey: 3},
		{Name: "batch", Start: 9, End: 13, Track: 1, Depth: 1, ColorKey: 4},
		{Name: "present", Start: 13, End: 16, Track: 1, Depth: 1, ColorKey: 5},
	}
	s.traceView = cuigo.CuiTraceView{Start: 0, End: 16, Scroll: 0}
	s.pipeStages = []string{"构建", "测试", "发布"}
	s.pipeJobs = []cuigo.CuiPipelineJob{
		{Name: "编译", Stage: 0, Status: 2, Duration: 42},
		{Name: "静态检查", Stage: 0, Status: 2, Duration: 12},
		{Name: "单元测试", Stage: 1, Status: 3, Duration: 68},
		{Name: "集成测试", Stage: 1, Status: 1, Duration: 0},
		{Name: "灰度发布", Stage: 2, Status: 0, Duration: 0},
	}
	s.graphNodes = []cuigo.CuiGraphNode{
		{Label: "parse", Detail: "解析头文件", Tone: 1},
		{Label: "gen", Detail: "生成绑定", Tone: 2},
		{Label: "build", Detail: "编译校验", Tone: 3},
		{Label: "gallery", Detail: "示例总览", Tone: 5},
	}
	s.graphEdges = []cuigo.CuiGraphEdge{
		{From: 0, To: 1}, {From: 1, To: 2}, {From: 2, To: 3},
	}
	s.sankeyNodes = []string{"访问", "注册", "激活", "付费", "流失"}
	s.sankeyLinks = []cuigo.CuiSankeyLink{
		{From: 0, To: 1, Value: 4200},
		{From: 0, To: 4, Value: 5800},
		{From: 1, To: 2, Value: 1800},
		{From: 1, To: 4, Value: 2400},
		{From: 2, To: 3, Value: 620},
		{From: 2, To: 4, Value: 1180},
	}

	// AI 与协作
	s.planSteps = []cuigo.CuiPlanStep{
		{Title: "读取头文件", Detail: "解析 576 个声明", Status: 2},
		{Title: "生成类型镜像", Detail: "104 个结构体", Status: 2},
		{Title: "生成方法层", Detail: "384 个方法", Status: 2},
		{Title: "重写示例", Detail: "中文说明与完整响应", Status: 1},
	}
	s.voiceState = 1
	s.voiceNote = cuigo.CuiVoiceNote{
		Levels:   []float32{0.2, 0.5, 0.8, 0.4, 0.9, 0.3, 0.6, 0.7, 0.2, 0.5},
		Position: 3.2, Duration: 12, Speed: 1, Playing: true,
	}
	s.nowPlaying = cuigo.CuiNowPlaying{
		Title: "即时模式", Artist: "CUI 乐团", Position: 42, Duration: 180,
		Playing: true, ArtColor: cuigo.RGB(0x8B5CF6),
	}
	s.liveUsers = []cuigo.CuiLiveUser{
		{Name: "林晓", Color: cuigo.RGB(0x3B82F6), X: 0.25, Y: 0.35, Says: "这里要改一下", Speaking: true},
		{Name: "周航", Color: cuigo.RGB(0x10B981), X: 0.62, Y: 0.55},
		{Name: "陈默", Color: cuigo.RGB(0xF59E0B), X: 0.8, Y: 0.2, Away: true},
	}
	s.sources = []cuigo.CuiSource{
		{Title: "CUI 头文件", Url: "https://example.com/cui.h", Snippet: "211 个控件宏"},
		{Title: "绑定层说明", Url: "https://example.com/binding", Snippet: "direct cgo 绑定"},
	}
	s.apiEnds = []cuigo.CuiApiEndpoint{
		{Method: "GET", Path: "/api/widgets", Summary: "列出全部控件", Tag: "控件",
			Params: []cuigo.CuiApiParam{
				{Name: "page", In: "query", Type: "int", Description: "页码"},
				{Name: "q", In: "query", Type: "string", Description: "关键字"},
			}},
		{Method: "POST", Path: "/api/widgets/{id}/run", Summary: "运行一个控件示例", Tag: "控件",
			Params: []cuigo.CuiApiParam{
				{Name: "id", In: "path", Type: "string", Required: true, Description: "控件标识"},
			}},
		{Method: "DELETE", Path: "/api/widgets/{id}", Summary: "删除控件", Tag: "管理", Deprecated: true},
	}
	s.commits = []cuigo.CuiCommit{
		{Hash: "a1b2c3d", Message: "初始化仓库", Author: "林晓", Date: "2026-11-01", Parent: []int{-1}},
		{Hash: "e4f5a6b", Message: "加入绑定层", Author: "周航", Date: "2026-11-12", Parent: []int{0}, Refs: "HEAD -> main"},
		{Hash: "c7d8e9f", Message: "重写示例总览", Author: "陈默", Date: "2026-12-02", Parent: []int{1}, Refs: "tag: v0.2.0"},
	}
	s.models = []cuigo.CuiModel{
		{Name: "MiniMax-M4", Detail: "默认模型", Badge: "推荐", Icon: cuigo.IconSparkles},
		{Name: "MiniMax-M4-Lite", Detail: "更快更省", Icon: cuigo.IconZap},
		{Name: "MiniMax-M4-Reasoning", Detail: "深度推理", Icon: cuigo.IconShield},
	}

	// 布局容器
	s.accOpen = true
	s.expOpen = false
	s.dockOpen = true
	s.carouselIdx = 0
	s.innerSplit = 0.5
	s.statusText = "就绪"
	s.nodeView = cuigo.CuiNodeView{X: 0, Y: 0, Zoom: 1}
	s.nodeX = []float32{40, 300, 40}
	s.nodeY = []float32{40, 40, 220}
	s.nodeSel = 0
	s.canvasView = cuigo.CuiNodeView{X: 0, Y: 0, Zoom: 1}
	s.crop = cuigo.Rect{X: 40, Y: 30, W: 200, H: 110}
	s.imgView = cuigo.CuiImageView{Zoom: 0, Cx: 0, Cy: 0}
	s.imgCompare = 0.5

	// 浮层与菜单
	s.dialogOpen = false
	s.sheetOpen = false
	s.veilRevealed = false
	s.popoverOpen = false
	s.cmdOpen = false
	s.commands = []cuigo.CuiCommand{
		{Title: "切换深色主题", Icon: cuigo.IconMoon, Group: "外观", Shortcut: "Ctrl+D"},
		{Title: "打开文件", Icon: cuigo.IconFolder, Group: "文件", Shortcut: "Ctrl+O"},
		{Title: "清空日志", Icon: cuigo.IconRotateCcw, Group: "日志"},
		{Title: "退出", Icon: cuigo.IconLogOut, Group: "文件", Shortcut: "Ctrl+Q"},
	}
	s.reqMethod = 0
	s.reqURL = "https://api.example.com/widgets"
	s.pathMenuSeg = -1
	s.ttMenuNode = -1
	s.menuPick = "尚未选择"
	s.contextPick = "尚未选择"

	s.appLog.Append(cuigo.LogInfo, "应用启动完成")
	s.appLog.Append(cuigo.LogWarn, "磁盘空间低于 20%")
	s.appLog.Append(cuigo.LogError, "连接上游服务失败：超时")
	s.term.WriteLine("$ go build ./...")
	s.term.WriteLine("ok  \tgithub.com/jjwinmgx/cui-go\t0.412s")
	s.term.Write("$ ")
	return s
}

// note appends one line to the response log.
func (s *State) note(source, msg string) {
	s.logSeq++
	s.responses++
	s.log.AppendAt(cuigo.LogInfo, float64(s.logSeq), fmt.Sprintf("[%s] %s", source, msg))
}

// respond records a demo's response when it changed, then returns it so the
// caller can render it. Keeping the last value per demo stops the log from
// filling with identical lines while the UI is idle.
func (s *State) respond(name, resp string) string {
	if s.lastResp[name] != resp {
		s.lastResp[name] = resp
		s.note(name, resp)
	}
	return resp
}

func uptimeDays(ratio float32) []float32 {
	days := make([]float32, 90)
	for i := range days {
		if float32(i*37%100)/100 > ratio {
			days[i] = 0
		} else {
			days[i] = 1
		}
	}
	return days
}

func yesno(b bool) string {
	if b {
		return "是"
	}
	return "否"
}

func onoff(b bool) string {
	if b {
		return "开"
	}
	return "关"
}

func idxName(items []string, i int) string {
	if i < 0 || i >= len(items) {
		return "无"
	}
	return items[i]
}
