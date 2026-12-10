package cuigo

/*
#include <stdlib.h>
#include "shim.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

type tree struct {
	p *C.CuigoTree
}

// UI builds the widget tree for one frame.
//
// Do not keep a UI value after the frame callback returns: its tree is freed
// as soon as the frame has been replayed.
type UI struct {
	app      *App
	tree     *tree
	stack    []int
	bindings map[int]nodeConfig
}

func newUI(app *App) *UI {
	return &UI{
		app:      app,
		tree:     &tree{p: C.cuigo_tree_new()},
		bindings: make(map[int]nodeConfig),
	}
}

func withC(s string, fn func(*C.char)) {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	fn(cs)
}

func cb(v bool) C._Bool { return C._Bool(v) }

func makeConfig(opts ...Option) nodeConfig {
	var cfg nodeConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

func (ui *UI) addNode(k kind, cfg nodeConfig) int {
	parent := -1
	if n := len(ui.stack); n > 0 {
		parent = ui.stack[n-1]
	}
	idx := int(C.cuigo_tree_add(ui.tree.p, C.int(parent), C.int(k)))
	if idx < 0 {
		return -1
	}
	if cfg.id == "" {
		cfg.id = fmt.Sprintf("cuigo-%d", idx)
	}

	withC(cfg.id, func(p *C.char) { C.cuigo_set_text(ui.tree.p, C.int(idx), 0, p) })
	withC(cfg.label, func(p *C.char) { C.cuigo_set_text(ui.tree.p, C.int(idx), 1, p) })
	withC(cfg.secondary, func(p *C.char) { C.cuigo_set_text(ui.tree.p, C.int(idx), 2, p) })
	withC(cfg.tertiary, func(p *C.char) { C.cuigo_set_text(ui.tree.p, C.int(idx), 3, p) })
	withC(cfg.icon, func(p *C.char) { C.cuigo_set_text(ui.tree.p, C.int(idx), 4, p) })

	for _, item := range cfg.items {
		withC(item, func(p *C.char) { C.cuigo_add_item(ui.tree.p, C.int(idx), p) })
	}
	for slot, sz := range cfg.size {
		C.cuigo_set_size(ui.tree.p, C.int(idx), C.int(slot), C.int(sz.kind), C.float(sz.value))
	}

	switch k {
	case kindRow, kindColumn:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.pad))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.gap))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.align))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.wrap))
	case kindBox:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.pad))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.gap))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 2, C.float(cfg.minColumnW))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.direction))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.align))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 3, C.int(cfg.columns))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.wrap))
	case kindCard:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.pad))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.gap))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.direction))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.align))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.muted))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.selected))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 3, cb(cfg.hoverable))
	case kindScroll:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.pad))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.gap))
	case kindGap:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.pad))
	case kindHeading:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.level))
	case kindButton:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.variant))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.control))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.fullWidth))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.disabled))
	case kindCheckbox, kindSwitch:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 0, cb(cfg.boolValue))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.disabled))
	case kindInput:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 3, cb(cfg.password))
		capacity := len(cfg.inputValue)*2 + 128
		if capacity < 256 {
			capacity = 256
		}
		withC(cfg.inputValue, func(p *C.char) {
			C.cuigo_set_input_buffer(ui.tree.p, C.int(idx), p, C.size_t(capacity))
		})
	case kindSlider:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.minValue))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 2, C.float(cfg.maxValue))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 3, cb(cfg.showValue))
	case kindSelect:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 0, C.int(cfg.state))
	case kindSegmented:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 0, C.int(cfg.state))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.control))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.fullWidth))
	case kindTabs:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 0, C.int(cfg.state))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tabs))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.fullWidth))
	case kindRating:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 0, C.int(cfg.state))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.maxInt))
	case kindProgress:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.barHeight))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tone))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 3, cb(cfg.showValue))
	case kindBadge:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tone))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.control))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.dot))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.solid))
	case kindMetric:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.delta))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 3, cb(cfg.lowerIsBetter))
	case kindToast, kindAlert:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tone))
	case kindNavItem:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.selected))
	}

	switch k {
	case kindTextarea, kindSearch, kindTagInput:
		capacity := len(cfg.inputValue)*2 + 256
		if capacity < 512 {
			capacity = 512
		}
		withC(cfg.inputValue, func(p *C.char) {
			C.cuigo_set_input_buffer(ui.tree.p, C.int(idx), p, C.size_t(capacity))
		})
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.maxTags))
	case kindIcon:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
	case kindIconButton, kindHoldButton, kindSplitButton, kindConfirmButton:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.variant))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.control))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.disabled))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.duration))
	case kindNumber:
		C.cuigo_set_double(ui.tree.p, C.int(idx), 0, C.double(cfg.num))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.step))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 2, C.float(cfg.minValue))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 3, C.float(cfg.maxValue))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.decimals))
	case kindMoney, kindCounter, kindCountdown:
		C.cuigo_set_double(ui.tree.p, C.int(idx), 0, C.double(cfg.num))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.decimals))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.muted))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.selected))
	case kindChip:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 0, cb(cfg.boolValue))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.disabled))
	case kindMultiSelect:
		if len(cfg.bools) > 0 {
			values := make([]C._Bool, len(cfg.bools))
			for i, v := range cfg.bools {
				values[i] = cb(v)
			}
			C.cuigo_set_bools(ui.tree.p, C.int(idx), &values[0], C.int(len(values)))
		}
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.maxTags))
	case kindKnob:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.barHeight))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 2, C.float(cfg.step))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.minValue))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.maxValue))
	case kindDatePicker:
		C.cuigo_set_date(ui.tree.p, C.int(idx), C.int(cfg.date.Year),
			C.int(cfg.date.Month), C.int(cfg.date.Day))
	case kindTimePicker:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 0, C.int(cfg.state/100))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.state%100))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.decimals))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.maxInt != 0))
	case kindAvatar:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.selected))
	case kindAvatarGroup:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.maxInt))
	case kindStatusTag:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 0, C.int(cfg.tagStatus))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tone))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.control))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.selected))
	case kindTimelineItem:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tone))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.boolValue))
	case kindListItem:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.selected))
	case kindTree:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 0, cb(cfg.boolValue))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.selected))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.leaf))
	case kindBanner:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 0, cb(cfg.open))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tone))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.disabled))
	case kindSpinner:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.spinner))
	case kindReadout:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tone))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.control))
	case kindLineChart, kindBarChart, kindDonutChart, kindHeatmap,
		kindRadarChart, kindWaffle:
		for _, s := range cfg.series {
			values := make([]C.float, len(s.Values))
			for i, v := range s.Values {
				values[i] = C.float(v)
			}
			withC(s.Name, func(p *C.char) {
				C.cuigo_add_series(ui.tree.p, C.int(idx), p, &values[0], C.int(len(values)))
			})
		}
		for _, v := range cfg.viz {
			withC(v.Label, func(p *C.char) {
				C.cuigo_add_viz(ui.tree.p, C.int(idx), p, C.float(v.Value))
			})
		}
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.barHeight))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 2, C.float(cfg.maxValue))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.gridRows))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.gridCols))
	case kindRadialGauge:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.barHeight))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.minValue))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 2, C.int(cfg.maxValue))
	case kindTable:
		for _, row := range cfg.rows {
			cells := make([]*C.char, len(row))
			for i, cell := range row {
				cells[i] = C.CString(cell)
			}
			C.cuigo_add_row(ui.tree.p, C.int(idx), &cells[0], C.int(len(cells)))
			for _, p := range cells {
				C.free(unsafe.Pointer(p))
			}
		}
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.muted))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.selected))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 3, cb(cfg.hoverable))
	case kindJsonView:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.level))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.barHeight))
	case kindCodeBlock:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.barHeight))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.boolValue))
	case kindMarkdown:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.value))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.selected))
	case kindDialog, kindSheet:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 0, cb(cfg.open))
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.placement))
		if k == kindSheet {
			C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.side))
		}
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.barHeight))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.muted))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 3, cb(cfg.selected))
	case kindPopover, kindMenu:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.placement))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.barHeight))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.selected))
	case kindConfirmPopover:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.placement))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.boolValue))
	case kindSplit:
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.ratio))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 1, C.float(cfg.minValue))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 2, C.float(cfg.maxValue))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.wrap))
	case kindToolButton:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.disabled))
	case kindStatusItem:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.tone))
	case kindMenuBar:
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.noBorder))
	case kindMenuBarMenu:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 1, C.int(cfg.mnemonic))
		C.cuigo_set_float(ui.tree.p, C.int(idx), 0, C.float(cfg.menuWidth))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.disabled))
	case kindDocTabs:
		C.cuigo_set_int(ui.tree.p, C.int(idx), 0, C.int(cfg.state))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 0, cb(cfg.shortcuts))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 1, cb(cfg.noClose))
		C.cuigo_set_bool(ui.tree.p, C.int(idx), 2, cb(cfg.noReorder))
		for _, tab := range cfg.docTabs {
			withC(tab.Title, func(title *C.char) {
				withC(tab.Icon, func(icon *C.char) {
					withC(tab.Tooltip, func(tip *C.char) {
						C.cuigo_add_doc_tab(ui.tree.p, C.int(idx), title, icon, tip, cb(tab.Dirty))
					})
				})
			})
		}
	}

	ui.bindings[idx] = cfg
	return idx
}

func (ui *UI) container(k kind, body func(), opts ...Option) {
	idx := ui.addNode(k, makeConfig(opts...))
	if idx < 0 {
		return
	}
	ui.stack = append(ui.stack, idx)
	if body != nil {
		body()
	}
	ui.stack = ui.stack[:len(ui.stack)-1]
}

func (ui *UI) leaf(k kind, cfg nodeConfig) {
	ui.addNode(k, cfg)
}

// Row lays out its children horizontally.
func (ui *UI) Row(body func(), opts ...Option) { ui.container(kindRow, body, opts...) }

// Column lays out its children vertically.
func (ui *UI) Column(body func(), opts ...Option) { ui.container(kindColumn, body, opts...) }

// Box is a generic container. Use Direction and Align to configure its axis.
func (ui *UI) Box(body func(), opts ...Option) { ui.container(kindBox, body, opts...) }

// Grid draws a grid of the given column count.
func (ui *UI) Grid(columns int, body func(), opts ...Option) {
	ui.container(kindBox, body, append(opts, WithDirection(DirectionGrid), Columns(columns))...)
}

// Card draws a surface with padding and a gap between its children.
func (ui *UI) Card(body func(), opts ...Option) { ui.container(kindCard, body, opts...) }

// Scroll is a scrollable container.
func (ui *UI) Scroll(body func(), opts ...Option) { ui.container(kindScroll, body, opts...) }

// Spacer inserts flexible space.
func (ui *UI) Spacer() { ui.leaf(kindSpacer, nodeConfig{}) }

// Gap inserts a fixed amount of space.
func (ui *UI) Gap(v float32) {
	cfg := nodeConfig{}
	cfg.pad = v
	ui.leaf(kindGap, cfg)
}

// Separator draws a hairline along the parent axis.
func (ui *UI) Separator() { ui.leaf(kindSeparator, nodeConfig{}) }

// Text draws body text.
func (ui *UI) Text(s string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = s
	ui.leaf(kindText, cfg)
}

// Heading draws a heading at level 1..4.
func (ui *UI) Heading(s string, level int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = s
	cfg.level = level
	ui.leaf(kindHeading, cfg)
}

// Label draws medium-weight text.
func (ui *UI) Label(s string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = s
	ui.leaf(kindLabel, cfg)
}

// Secondary draws text in the secondary color.
func (ui *UI) Secondary(s string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = s
	ui.leaf(kindSecondary, cfg)
}

// Muted draws small, muted text.
func (ui *UI) Muted(s string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = s
	ui.leaf(kindMuted, cfg)
}

// Button draws a button. Use OnClick to receive the click.
func (ui *UI) Button(label string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.leaf(kindButton, cfg)
}

// Checkbox draws a checkbox bound to *value.
func (ui *UI) Checkbox(label string, value *bool, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	if value != nil {
		cfg.boolValue = *value
		prev := cfg.onChange
		cfg.onChange = func(ch Change) {
			*value = ch.Bool
			if prev != nil {
				prev(ch)
			}
		}
	}
	ui.leaf(kindCheckbox, cfg)
}

// Switch draws a switch bound to *value.
func (ui *UI) Switch(label string, value *bool, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	if value != nil {
		cfg.boolValue = *value
		prev := cfg.onChange
		cfg.onChange = func(ch Change) {
			*value = ch.Bool
			if prev != nil {
				prev(ch)
			}
		}
	}
	ui.leaf(kindSwitch, cfg)
}

// Input draws a single-line text field bound to *value.
func (ui *UI) Input(id string, value *string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	if value != nil {
		cfg.inputValue = *value
		prev := cfg.onText
		cfg.onText = func(s string) {
			*value = s
			if prev != nil {
				prev(s)
			}
		}
	}
	ui.leaf(kindInput, cfg)
}

// Slider draws a slider bound to *value.
func (ui *UI) Slider(label string, value *float32, lo, hi float32, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	cfg.value = 0
	if value != nil {
		cfg.value = *value
		prev := cfg.onChange
		cfg.onChange = func(ch Change) {
			*value = ch.Float
			if prev != nil {
				prev(ch)
			}
		}
	}
	cfg.minValue = lo
	cfg.maxValue = hi
	ui.leaf(kindSlider, cfg)
}

// Select draws a dropdown bound to *index.
func (ui *UI) Select(id string, items []string, index *int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.items = items
	bindInt(&cfg, index)
	ui.leaf(kindSelect, cfg)
}

// Segmented draws a segmented control bound to *index.
func (ui *UI) Segmented(id string, items []string, index *int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.items = items
	bindInt(&cfg, index)
	ui.leaf(kindSegmented, cfg)
}

// Tabs draws a tab bar bound to *index.
func (ui *UI) Tabs(id string, items []string, index *int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.items = items
	bindInt(&cfg, index)
	ui.leaf(kindTabs, cfg)
}

// Rating draws a star rating control bound to *value.
func (ui *UI) Rating(id string, value *int, max int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.maxInt = max
	bindInt(&cfg, value)
	ui.leaf(kindRating, cfg)
}

func bindInt(cfg *nodeConfig, target *int) {
	if target == nil {
		return
	}
	cfg.state = *target
	prev := cfg.onChange
	cfg.onChange = func(ch Change) {
		*target = ch.Int
		if prev != nil {
			prev(ch)
		}
	}
}

// Progress draws a progress bar. value is in the range 0..1.
func (ui *UI) Progress(value float32, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.value = value
	ui.leaf(kindProgress, cfg)
}

// Badge draws a small status badge.
func (ui *UI) Badge(text string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = text
	ui.leaf(kindBadge, cfg)
}

// Metric draws a label, large value and optional trend.
func (ui *UI) Metric(label, value string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	cfg.secondary = value
	ui.leaf(kindMetric, cfg)
}

// Toast queues a transient notification.
func (ui *UI) Toast(title string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = title
	ui.leaf(kindToast, cfg)
}

// Alert draws an inline callout.
func (ui *UI) Alert(title string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = title
	ui.leaf(kindAlert, cfg)
}

// NavSection draws a section heading in a sidebar.
func (ui *UI) NavSection(title string) {
	cfg := nodeConfig{}
	cfg.label = title
	ui.leaf(kindNavSection, cfg)
}

// NavItem draws a sidebar navigation item. Use OnClick and Selected.
func (ui *UI) NavItem(label string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.leaf(kindNavItem, cfg)
}

func bindBool(cfg *nodeConfig, target *bool) {
	if target == nil {
		return
	}
	cfg.boolValue, cfg.open = *target, *target
	prev := cfg.onChange
	cfg.onChange = func(ch Change) {
		*target = ch.Bool || ch.Int != 0
		if prev != nil {
			prev(ch)
		}
	}
}

func bindFloat(cfg *nodeConfig, target *float32) {
	if target == nil {
		return
	}
	cfg.value = *target
	prev := cfg.onChange
	cfg.onChange = func(ch Change) {
		*target = ch.Float
		if prev != nil {
			prev(ch)
		}
	}
}

func bindDouble(cfg *nodeConfig, target *float64) {
	if target == nil {
		return
	}
	cfg.num = *target
	prev := cfg.onChange
	cfg.onChange = func(ch Change) {
		*target = ch.Float64
		if prev != nil {
			prev(ch)
		}
	}
}

func bindString(cfg *nodeConfig, target *string) {
	if target == nil {
		return
	}
	cfg.inputValue = *target
	prev := cfg.onText
	cfg.onText = func(s string) {
		*target = s
		if prev != nil {
			prev(s)
		}
	}
}

// Code draws inline monospace code.
func (ui *UI) Code(s string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = s
	ui.leaf(kindCode, cfg)
}

// Link draws a clickable link.
func (ui *UI) Link(s string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = s
	ui.leaf(kindLink, cfg)
}

// Kbd draws a keyboard key cap.
func (ui *UI) Kbd(s string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = s
	ui.leaf(kindKbd, cfg)
}

// Icon draws a glyph from CUI's embedded icon font.
func (ui *UI) Icon(glyph string, size float32, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.icon = glyph
	cfg.value = size
	ui.leaf(kindIcon, cfg)
}

// IconButton draws an icon-only button.
func (ui *UI) IconButton(glyph string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.icon = glyph
	cfg.label = cfg.secondary
	ui.leaf(kindIconButton, cfg)
}

// HoldButton requires holding the pointer before it fires.
func (ui *UI) HoldButton(label string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.leaf(kindHoldButton, cfg)
}

// SplitButton is a button with a dropdown of actions.
func (ui *UI) SplitButton(label string, items []string, index *int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	cfg.items = items
	bindInt(&cfg, index)
	ui.leaf(kindSplitButton, cfg)
}

// ConfirmButton asks for confirmation before firing.
func (ui *UI) ConfirmButton(label string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.leaf(kindConfirmButton, cfg)
}

// Textarea draws a multi-line text field bound to *value.
func (ui *UI) Textarea(id string, value *string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	bindString(&cfg, value)
	ui.leaf(kindTextarea, cfg)
}

// Search draws a search field bound to *value.
func (ui *UI) Search(id string, value *string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	bindString(&cfg, value)
	ui.leaf(kindSearch, cfg)
}

// Number draws a numeric field bound to *value.
func (ui *UI) Number(id string, value *float64, lo, hi float32, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.minValue, cfg.maxValue = lo, hi
	bindDouble(&cfg, value)
	ui.leaf(kindNumber, cfg)
}

// Money draws a currency field bound to *value.
func (ui *UI) Money(id string, value *float64, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	bindDouble(&cfg, value)
	ui.leaf(kindMoney, cfg)
}

// TagInput draws a comma-separated tag field bound to *value.
func (ui *UI) TagInput(id string, value *string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	bindString(&cfg, value)
	ui.leaf(kindTagInput, cfg)
}

// Chip draws a toggle chip bound to *value.
func (ui *UI) Chip(label string, value *bool, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	bindBool(&cfg, value)
	ui.leaf(kindChip, cfg)
}

// MultiSelect draws a dropdown with checkboxes bound to values.
func (ui *UI) MultiSelect(id string, items []string, values []bool, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.items = items
	cfg.bools = values
	prev := cfg.onChange
	cfg.onChange = func(ch Change) {
		for i := range values {
			if i < 31 {
				values[i] = ch.Int&(1<<i) != 0
			}
		}
		if prev != nil {
			prev(ch)
		}
	}
	ui.leaf(kindMultiSelect, cfg)
}

// Knob draws a rotary control bound to *value.
func (ui *UI) Knob(id string, value *float32, lo, hi int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.minValue, cfg.maxValue = float32(lo), float32(hi)
	bindFloat(&cfg, value)
	ui.leaf(kindKnob, cfg)
}

// DatePicker draws a calendar date field bound to *value.
func (ui *UI) DatePicker(id string, value *Date, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	if value != nil {
		cfg.date = *value
		prev := cfg.onChange
		cfg.onChange = func(ch Change) {
			*value = Date{ch.Int / 10000, ch.Int / 100 % 100, ch.Int % 100}
			if prev != nil {
				prev(ch)
			}
		}
	}
	ui.leaf(kindDatePicker, cfg)
}

// TimePicker draws an hour/minute field bound to the two pointers.
func (ui *UI) TimePicker(id string, hour, minute *int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	if hour != nil && minute != nil {
		cfg.state = *hour*100 + *minute
		prev := cfg.onChange
		cfg.onChange = func(ch Change) {
			*hour, *minute = ch.Int/100, ch.Int%100
			if prev != nil {
				prev(ch)
			}
		}
	}
	ui.leaf(kindTimePicker, cfg)
}

// Avatar draws an initial-based avatar.
func (ui *UI) Avatar(name string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = name
	ui.leaf(kindAvatar, cfg)
}

// AvatarGroup draws overlapping avatars.
func (ui *UI) AvatarGroup(names []string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.items = names
	ui.leaf(kindAvatarGroup, cfg)
}

// StatusTag draws a status pill.
func (ui *UI) StatusTag(label string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.leaf(kindStatusTag, cfg)
}

// TimelineItem draws one entry in a timeline.
func (ui *UI) TimelineItem(title string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = title
	ui.leaf(kindTimelineItem, cfg)
}

// ListItem draws a selectable list row.
func (ui *UI) ListItem(title string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = title
	ui.leaf(kindListItem, cfg)
}

// Tree draws a collapsible tree node bound to *open.
func (ui *UI) Tree(label string, open *bool, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	bindBool(&cfg, open)
	idx := ui.addNode(kindTree, cfg)
	if idx >= 0 {
		ui.stack = append(ui.stack, idx)
		if body != nil {
			body()
		}
		ui.stack = ui.stack[:len(ui.stack)-1]
	}
}

// EmptyState draws an empty-state placeholder.
func (ui *UI) EmptyState(title string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = title
	ui.leaf(kindEmptyState, cfg)
}

// Banner draws a dismissible banner bound to *open.
func (ui *UI) Banner(text string, open *bool, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = text
	bindBool(&cfg, open)
	ui.leaf(kindBanner, cfg)
}

// Spinner draws an animated spinner.
func (ui *UI) Spinner(size float32, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.value = size
	ui.leaf(kindSpinner, cfg)
}

// Readout draws a compact label/value readout.
func (ui *UI) Readout(label, value string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	cfg.secondary = value
	ui.leaf(kindReadout, cfg)
}

// Counter draws an animated large number.
func (ui *UI) Counter(id string, value float64, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.num = value
	ui.leaf(kindCounter, cfg)
}

// Countdown draws a countdown timer.
func (ui *UI) Countdown(id string, seconds float64, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.num = seconds
	ui.leaf(kindCountdown, cfg)
}

// LineChart draws a line chart from one or more series.
func (ui *UI) LineChart(id string, series []Series, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.series = series
	ui.leaf(kindLineChart, cfg)
}

// BarChart draws a bar chart from one or more series.
func (ui *UI) BarChart(id string, series []Series, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.series = series
	ui.leaf(kindBarChart, cfg)
}

// DonutChart draws a donut chart from values and labels.
func (ui *UI) DonutChart(id string, values []float32, labels []string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.items = labels
	cfg.series = []Series{{Name: "values", Values: values}}
	ui.leaf(kindDonutChart, cfg)
}

// Heatmap draws a grid of colored cells. Each series is one row and its
// Name is used as the row label; Columns supplies the column labels.
func (ui *UI) Heatmap(id string, rows []Series, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.series = rows
	cfg.gridRows, cfg.gridCols = len(rows), 0
	if len(rows) > 0 {
		cfg.gridCols = len(rows[0].Values)
	}
	ui.leaf(kindHeatmap, cfg)
}

// RadarChart draws a radar chart from series and axis labels.
func (ui *UI) RadarChart(id string, series []Series, axes []string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.series = series
	cfg.items = axes
	ui.leaf(kindRadarChart, cfg)
}

// RadialGauge draws a circular gauge.
func (ui *UI) RadialGauge(id string, value float32, lo, hi int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.value = value
	cfg.minValue, cfg.maxValue = float32(lo), float32(hi)
	ui.leaf(kindRadialGauge, cfg)
}

// Waffle draws a waffle chart from labelled values.
func (ui *UI) Waffle(id string, items []VizItem, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.viz = items
	ui.leaf(kindWaffle, cfg)
}

// Table draws a sortable table with string cells.
func (ui *UI) Table(id string, columns []string, rows [][]string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.items = columns
	cfg.rows = rows
	ui.leaf(kindTable, cfg)
}

// JsonView draws an expandable JSON viewer.
func (ui *UI) JsonView(id, json string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.label = json
	ui.leaf(kindJsonView, cfg)
}

// CodeBlock draws syntax-highlighted code.
func (ui *UI) CodeBlock(id, code string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.label = code
	ui.leaf(kindCodeBlock, cfg)
}

// Markdown renders a Markdown document.
func (ui *UI) Markdown(id, text string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.label = text
	ui.leaf(kindMarkdown, cfg)
}

// Dialog draws a modal dialog when *open is true.
func (ui *UI) Dialog(title string, open *bool, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = title
	bindBool(&cfg, open)
	idx := ui.addNode(kindDialog, cfg)
	if idx >= 0 {
		ui.stack = append(ui.stack, idx)
		if body != nil {
			body()
		}
		ui.stack = ui.stack[:len(ui.stack)-1]
	}
}

// Sheet draws a side sheet when *open is true.
func (ui *UI) Sheet(title string, open *bool, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = title
	bindBool(&cfg, open)
	idx := ui.addNode(kindSheet, cfg)
	if idx >= 0 {
		ui.stack = append(ui.stack, idx)
		if body != nil {
			body()
		}
		ui.stack = ui.stack[:len(ui.stack)-1]
	}
}

// Popover draws a popover anchored to the previous widget.
func (ui *UI) Popover(id string, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	ui.containerWithID(kindPopover, cfg, body)
}

// Menu draws a dropdown menu.
func (ui *UI) Menu(label string, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.containerWithID(kindMenu, cfg, body)
}

func (ui *UI) containerWithID(k kind, cfg nodeConfig, body func()) {
	idx := ui.addNode(k, cfg)
	if idx < 0 {
		return
	}
	ui.stack = append(ui.stack, idx)
	if body != nil {
		body()
	}
	ui.stack = ui.stack[:len(ui.stack)-1]
}

// MenuItem draws one item inside a Menu.
func (ui *UI) MenuItem(label string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.leaf(kindMenuItem, cfg)
}

// MenuSeparator draws a hairline between menu items.
func (ui *UI) MenuSeparator() { ui.leaf(kindMenuSeparator, nodeConfig{}) }

// MenuBar draws the window's top-level menu strip.
func (ui *UI) MenuBar(id string, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	ui.containerWithID(kindMenuBar, cfg, body)
}

// MenuBarMenu draws one dropdown inside a MenuBar.
func (ui *UI) MenuBarMenu(label string, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.containerWithID(kindMenuBarMenu, cfg, body)
}

// ContextMenu attaches a right-click menu to the previously drawn widget.
func (ui *UI) ContextMenu(id string, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	ui.containerWithID(kindContextMenu, cfg, body)
}

// DocTabs draws IDE-style tabs with close buttons, middle-click close,
// dragging and Ctrl+W support. Selection is bound to *selected.
func (ui *UI) DocTabs(id string, tabs []DocTab, selected *int, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.docTabs = tabs
	if selected != nil {
		cfg.state = *selected
		prev := cfg.onChange
		cfg.onChange = func(ch Change) {
			*selected = ch.Int
			if prev != nil {
				prev(ch)
			}
		}
	}
	ui.leaf(kindDocTabs, cfg)
}

// ConfirmPopover asks for confirmation next to the previous widget.
func (ui *UI) ConfirmPopover(id, title, description, confirm string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	cfg.label = title
	cfg.secondary = description
	cfg.tertiary = confirm
	ui.leaf(kindConfirmPopover, cfg)
}

// Split lays out two children with a draggable divider.
func (ui *UI) Split(id string, ratio *float32, first, second func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	if ratio != nil {
		cfg.ratio = *ratio
		prev := cfg.onChange
		cfg.onChange = func(ch Change) {
			*ratio = ch.Float
			if prev != nil {
				prev(ch)
			}
		}
	}
	idx := ui.addNode(kindSplit, cfg)
	if idx >= 0 {
		ui.stack = append(ui.stack, idx)
		if first != nil {
			first()
		}
		ui.leaf(kindSplitNext, nodeConfig{})
		if second != nil {
			second()
		}
		ui.stack = ui.stack[:len(ui.stack)-1]
	}
}

// Toolbar draws a horizontal tool strip.
func (ui *UI) Toolbar(id string, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	ui.containerWithID(kindToolbar, cfg, body)
}

// ToolButton draws a button inside a Toolbar.
func (ui *UI) ToolButton(icon string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.icon = icon
	cfg.label = cfg.secondary
	ui.leaf(kindToolButton, cfg)
}

// StatusItem draws an item inside a status bar.
func (ui *UI) StatusItem(label string, opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.label = label
	ui.leaf(kindStatusItem, cfg)
}

// StatusBar draws a bottom status strip.
func (ui *UI) StatusBar(id string, body func(), opts ...Option) {
	cfg := makeConfig(opts...)
	cfg.id = id
	ui.containerWithID(kindStatusBar, cfg, body)
}
