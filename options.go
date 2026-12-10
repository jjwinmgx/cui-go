package cuigo

// Change describes a value change reported by a widget.
// Depending on the widget, Int, Float, Float64 or Bool carries the new value.
type Change struct {
	Int     int
	Float   float32
	Float64 float64
	Bool    bool
}

// Series is one named line/bar in a chart.
type Series struct {
	Name   string
	Values []float32
}

// VizItem is a labelled value used by waffle charts and similar widgets.
type VizItem struct {
	Label string
	Value float32
}

// Date is a calendar date used by date pickers.
type Date struct {
	Year  int
	Month int
	Day   int
}

// DateRange is a start/end pair of dates.
type DateRange struct {
	Start Date
	End   Date
}

// DocTab describes one tab in a DocTabs strip. A title ending in "##key" gets
// a stable identity, which matters when two tabs share the same label.
type DocTab struct {
	Title   string
	Icon    string
	Tooltip string
	Dirty   bool
}

type nodeConfig struct {
	id         string
	label      string
	secondary  string
	tertiary   string
	icon       string
	inputValue string
	items      []string

	size [2]Size

	pad       float32
	gap       float32
	value     float32
	minValue  float32
	maxValue  float32
	delta     float32
	barHeight float32

	state  int
	level  int
	maxInt int
	columns    int
	minColumnW float32

	boolValue bool

	align     Align
	direction Direction
	variant   ButtonVariant
	control   ControlSize
	tone      Tone
	tabs      TabsVariant

	fullWidth     bool
	disabled      bool
	muted         bool
	selected      bool
	hoverable     bool
	wrap          bool
	showValue     bool
	lowerIsBetter bool
	dot           bool
	solid         bool

	series    []Series
	viz       []VizItem
	rows      [][]string
	bools     []bool
	date      Date
	dateRange DateRange
	num       float64
	open      bool
	ratio     float32
	duration  float32
	step      float32
	unit      string
	lang      string
	titleText string
	placement Placement
	side      Side
	tagStatus TagStatus
	status    Status
	spinner   SpinnerStyle
	maxTags   int
	decimals  int
	gridRows  int
	gridCols  int

	onClick    func()
	onChange   func(Change)
	onText     func(string)
	onTabClose func(int)
	onTabMove  func(int, int)
	onCanvas   func(string)

	focusable      bool
	componentInput bool

	docTabs   []DocTab
	leaf      bool
	password  bool
	noBorder  bool
	noClose   bool
	noReorder bool
	shortcuts bool
	mnemonic  byte
	menuWidth float32
}

// Option customizes a widget or container.
type Option func(*nodeConfig)

// ID sets the stable identity of a widget. Interactive widgets need unique IDs.
func ID(s string) Option { return func(c *nodeConfig) { c.id = s } }

// Label sets the primary text of a widget.
func Label(s string) Option { return func(c *nodeConfig) { c.label = s } }

// Placeholder sets the placeholder text of an input.
func Placeholder(s string) Option { return func(c *nodeConfig) { c.secondary = s } }

// Description sets secondary descriptive text.
func Description(s string) Option { return func(c *nodeConfig) { c.secondary = s } }

// Hint sets helper text below an input.
func Hint(s string) Option { return func(c *nodeConfig) { c.tertiary = s } }

// Tooltip sets the tooltip of a button or icon button.
func Tooltip(s string) Option { return func(c *nodeConfig) { c.tertiary = s } }

// Action sets the action button label of a toast.
func Action(s string) Option { return func(c *nodeConfig) { c.tertiary = s } }

// Icon sets a leading icon glyph. Use one of the Icon* constants.
func Icon(s string) Option { return func(c *nodeConfig) { c.icon = s } }

// Items supplies the options of a select, segmented control or tab bar.
func Items(items ...string) Option { return func(c *nodeConfig) { c.items = items } }

// Pad sets the inner padding of a container.
func Pad(v float32) Option { return func(c *nodeConfig) { c.pad = v } }

// Gap sets the space between children.
func Gap(v float32) Option { return func(c *nodeConfig) { c.gap = v } }

// Width sets the width of a widget.
func Width(s Size) Option { return func(c *nodeConfig) { c.size[0] = s } }

// Height sets the height of a widget.
func Height(s Size) Option { return func(c *nodeConfig) { c.size[1] = s } }

// WithAlign sets cross-axis alignment.
func WithAlign(a Align) Option { return func(c *nodeConfig) { c.align = a } }

// WithDirection sets the main axis of a box or card.
func WithDirection(d Direction) Option { return func(c *nodeConfig) { c.direction = d } }

// Columns sets the column count of a grid box (WithDirection(DirectionGrid)).
func Columns(n int) Option { return func(c *nodeConfig) { c.columns = n } }

// MinColumnWidth makes a grid fit as many columns of at least w points as
// possible, at least one.
func MinColumnWidth(w float32) Option { return func(c *nodeConfig) { c.minColumnW = w } }

// Wrap lets row children flow onto multiple lines.
func Wrap(on bool) Option { return func(c *nodeConfig) { c.wrap = on } }

// Muted gives a card a muted surface.
func Muted(on bool) Option { return func(c *nodeConfig) { c.muted = on } }

// Selected gives a card an accent border.
func Selected(on bool) Option { return func(c *nodeConfig) { c.selected = on } }

// Hoverable makes a card respond to clicks with a lift effect.
func Hoverable(on bool) Option { return func(c *nodeConfig) { c.hoverable = on } }

// Variant sets the button style.
func Variant(v ButtonVariant) Option { return func(c *nodeConfig) { c.variant = v } }

// WithControlSize sets the size of a button, segmented control or badge.
func WithControlSize(v ControlSize) Option { return func(c *nodeConfig) { c.control = v } }

// WithTone sets the semantic color of a badge, alert, progress bar or toast.
func WithTone(t Tone) Option { return func(c *nodeConfig) { c.tone = t } }

// WithTabsVariant selects underline or pill tabs.
func WithTabsVariant(v TabsVariant) Option { return func(c *nodeConfig) { c.tabs = v } }

// State sets the selected index of a select, segmented control, tab bar or rating.
func State(v int) Option { return func(c *nodeConfig) { c.state = v } }

// Level sets the heading level (1..4).
func Level(v int) Option { return func(c *nodeConfig) { c.level = v } }

// Max sets the maximum value of a rating control.
func Max(v int) Option { return func(c *nodeConfig) { c.maxInt = v } }

// Bool sets the initial state of a checkbox or switch.
func Bool(v bool) Option { return func(c *nodeConfig) { c.boolValue = v } }

// Value sets the value of a slider, progress bar or chart control.
func Value(v float32) Option { return func(c *nodeConfig) { c.value = v } }

// MaxValue sets the upper bound of a radar chart or gauge.
func MaxValue(v float32) Option { return func(c *nodeConfig) { c.maxValue = v } }

// Range sets the minimum and maximum of a slider.
func Range(lo, hi float32) Option {
	return func(c *nodeConfig) { c.minValue, c.maxValue = lo, hi }
}

// Delta sets the trend percentage of a metric.
func Delta(v float32) Option { return func(c *nodeConfig) { c.delta = v } }

// BarHeight sets the height of a progress bar in points.
func BarHeight(v float32) Option { return func(c *nodeConfig) { c.barHeight = v } }

// FullWidth makes a button fill its container.
func FullWidth(on bool) Option { return func(c *nodeConfig) { c.fullWidth = on } }

// Disabled greys out a button or check control.
func Disabled(on bool) Option { return func(c *nodeConfig) { c.disabled = on } }

// ShowValue shows the percentage next to a progress bar or slider.
func ShowValue(on bool) Option { return func(c *nodeConfig) { c.showValue = on } }

// LowerIsBetter marks a metric where a fall is good news.
func LowerIsBetter(on bool) Option { return func(c *nodeConfig) { c.lowerIsBetter = on } }

// Dot shows a small colored dot before a badge.
func Dot(on bool) Option { return func(c *nodeConfig) { c.dot = on } }

// Solid makes a badge filled instead of tinted.
func Solid(on bool) Option { return func(c *nodeConfig) { c.solid = on } }

// OnClick registers a callback fired when a button or nav item is clicked.
func OnClick(fn func()) Option { return func(c *nodeConfig) { c.onClick = fn } }

// OnChange registers a callback fired when a value changes.
func OnChange(fn func(Change)) Option { return func(c *nodeConfig) { c.onChange = fn } }

// OnText registers a callback fired when an input's text changes.
func OnText(fn func(string)) Option { return func(c *nodeConfig) { c.onText = fn } }

// OnTabClose fires when a DocTabs tab's close button or middle click is used.
func OnTabClose(fn func(int)) Option { return func(c *nodeConfig) { c.onTabClose = fn } }

// OnTabMove fires when a DocTabs tab is dragged or moved with the keyboard.
func OnTabMove(fn func(from, to int)) Option { return func(c *nodeConfig) { c.onTabMove = fn } }

// Shortcut sets the small right-aligned hint shown on a menu item.
func Shortcut(s string) Option { return func(c *nodeConfig) { c.tertiary = s } }

// Password masks an input's value and adds a reveal button.
func Password(on bool) Option { return func(c *nodeConfig) { c.password = on } }

// Leaf marks a Tree node as having no children.
func Leaf(on bool) Option { return func(c *nodeConfig) { c.leaf = on } }

// NoBorder removes the border from a menu bar or status bar.
func NoBorder(on bool) Option { return func(c *nodeConfig) { c.noBorder = on } }

// NoClose hides the close buttons of a DocTabs strip.
func NoClose(on bool) Option { return func(c *nodeConfig) { c.noClose = on } }

// NoReorder disables dragging and keyboard moves in a DocTabs strip.
func NoReorder(on bool) Option { return func(c *nodeConfig) { c.noReorder = on } }

// TabShortcuts enables window-wide Ctrl+Tab / Ctrl+W handling for DocTabs.
func TabShortcuts(on bool) Option { return func(c *nodeConfig) { c.shortcuts = on } }

// Mnemonic sets the Alt key that opens a menu bar menu.
func Mnemonic(b byte) Option { return func(c *nodeConfig) { c.mnemonic = b } }

// MenuWidth sets the dropdown width of a menu bar menu.
func MenuWidth(v float32) Option { return func(c *nodeConfig) { c.menuWidth = v } }

// DocTabData supplies the tabs of a DocTabs strip.
func DocTabData(tabs []DocTab) Option { return func(c *nodeConfig) { c.docTabs = tabs } }

// Series supplies data series for line, bar and radar charts.
func SeriesData(s ...Series) Option { return func(c *nodeConfig) { c.series = s } }

// Viz supplies labelled values for waffle charts.
func Viz(items ...VizItem) Option { return func(c *nodeConfig) { c.viz = items } }

// Rows supplies table rows; each row is a slice of cell strings.
func Rows(rows ...[]string) Option { return func(c *nodeConfig) { c.rows = rows } }

// Checks supplies the initial selection of a multi-select control.
func Checks(v ...bool) Option { return func(c *nodeConfig) { c.bools = v } }

// DateValue sets the date of a date picker.
func DateValue(d Date) Option { return func(c *nodeConfig) { c.date = d } }

// DateRangeValue sets the range of a date range picker.
func DateRangeValue(r DateRange) Option { return func(c *nodeConfig) { c.dateRange = r } }

// Num sets a double-precision value (number, money, counter, countdown).
func Num(v float64) Option { return func(c *nodeConfig) { c.num = v } }

// Open sets the initial open state of a dialog, sheet or banner.
func Open(v bool) Option { return func(c *nodeConfig) { c.open = v } }

// Ratio sets the initial split position (0..1).
func Ratio(v float32) Option { return func(c *nodeConfig) { c.ratio = v } }

// Duration sets the hold time of a hold button.
func Duration(v float32) Option { return func(c *nodeConfig) { c.duration = v } }

// Step sets the increment of a number field or knob.
func Step(v float32) Option { return func(c *nodeConfig) { c.step = v } }

// Decimals sets the decimal places of a number or money field.
func Decimals(v int) Option { return func(c *nodeConfig) { c.decimals = v } }

// MaxTags limits the number of tags in a tag input.
func MaxTags(v int) Option { return func(c *nodeConfig) { c.maxTags = v } }

// Unit sets the unit shown by a knob or gauge.
func Unit(s string) Option { return func(c *nodeConfig) { c.unit = s } }

// Lang sets the language hint of a code block.
func Lang(s string) Option { return func(c *nodeConfig) { c.lang = s } }

// Title sets the title of a code block.
func Title(s string) Option { return func(c *nodeConfig) { c.titleText = s } }

// ChartHeight sets the height of charts and data views.
func ChartHeight(v float32) Option { return func(c *nodeConfig) { c.barHeight = v } }

// Grid sets the row/column counts of a heatmap or waffle chart.
func Grid(rows, cols int) Option {
	return func(c *nodeConfig) { c.gridRows, c.gridCols = rows, cols }
}

// WithPlacement sets where a popover, menu or confirm popover opens.
func WithPlacement(p Placement) Option { return func(c *nodeConfig) { c.placement = p } }

// WithSide sets the edge a sheet slides in from.
func WithSide(s Side) Option { return func(c *nodeConfig) { c.side = s } }

// WithTagStatus sets the state of a status tag.
func WithTagStatus(s TagStatus) Option { return func(c *nodeConfig) { c.tagStatus = s } }

// WithStatus sets the state of a status button.
func WithStatus(s Status) Option { return func(c *nodeConfig) { c.status = s } }

// WithSpinnerStyle selects a spinner animation.
func WithSpinnerStyle(s SpinnerStyle) Option { return func(c *nodeConfig) { c.spinner = s } }

// Focusable makes a canvas a tab stop.
func Focusable(on bool) Option { return func(c *nodeConfig) { c.focusable = on } }

// ComponentInput routes keyboard input to a focused canvas component.
func ComponentInput(on bool) Option { return func(c *nodeConfig) { c.componentInput = on } }
