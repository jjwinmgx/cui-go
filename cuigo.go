// Package cuigo provides Go bindings for yappologistic/CUI, an immediate-mode
// GUI library written in C.
//
// CUI's public API is macro-based, so cgo cannot call it directly. This
// package builds a small node tree in Go on each frame and hands it to a C
// shim that replays the tree using the original CUI macros. Widget events are
// delivered synchronously back to Go callbacks while the frame is replayed.
package cuigo

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo darwin CFLAGS: -fobjc-arc
#cgo darwin LDFLAGS: -framework Cocoa -framework QuartzCore -framework OpenGL
#cgo linux LDFLAGS: -lX11 -ldl -lm -lpthread
#cgo windows CFLAGS: -D_WIN32_WINNT=0x0A00 -DWINVER=0x0A00
// MinGW-w64 is built with the posix thread model, so cgo pulls in
// libwinpthread-1.dll. That DLL is not a Windows system component and is
// absent on clean Windows Server installs. -static folds the MinGW runtime
// (libgcc / winpthread) into the exe; system DLLs (UCRT, KERNEL32, USER32,
// GDI32, ...) stay dynamically imported and ship with Windows itself.
#cgo windows LDFLAGS: -luser32 -lgdi32 -lcomdlg32 -lshell32 -lole32 -lopengl32 -limm32 -static
#include "shim.h"
*/
import "C"

// Theme selects the light or dark palette.
type Theme int

const (
	ThemeLight Theme = 0
	ThemeDark  Theme = 1
)

// Accent selects the accent color.
type Accent int

const (
	AccentNeutral Accent = iota
	AccentViolet
	AccentBlue
	AccentGreen
	AccentAmber
	AccentOrange
	AccentCoral
	AccentRose
)

// Align controls the cross-axis alignment of children in a container.
type Align int

const (
	AlignDefault Align = iota
	AlignStart
	AlignCenter
	AlignEnd
	AlignStretch
)

// Direction selects the main axis of a box or card.
type Direction int

const (
	DirectionColumn Direction = iota
	DirectionRow
	DirectionStack
	DirectionGrid
)

// ButtonVariant controls the visual style of a button.
type ButtonVariant int

const (
	ButtonDefault ButtonVariant = iota
	ButtonSecondary
	ButtonPrimary
	ButtonOutline
	ButtonGhost
	ButtonDanger
	ButtonLink
)

// ControlSize is the size of a button, segmented control or badge.
type ControlSize int

const (
	SizeMD ControlSize = iota
	SizeSM
	SizeLG
)

// Tone is the semantic color of badges, alerts, progress bars and toasts.
type Tone int

const (
	ToneNeutral Tone = iota
	ToneInfo
	ToneSuccess
	ToneWarning
	ToneDanger
	ToneViolet
	ToneTeal
	ToneRose
	ToneAccent
)

// TabsVariant selects underline or pill tabs.
type TabsVariant int

const (
	TabsUnderline TabsVariant = iota
	TabsPill
)

// Placement controls where a popover, menu or confirm popover opens.
type Placement int

const (
	PlaceBottomStart Placement = iota
	PlaceBottom
	PlaceBottomEnd
	PlaceTopStart
	PlaceTop
	PlaceTopEnd
	PlaceRightStart
	PlaceLeftStart
	PlaceRight
	PlaceLeft
)

// Side selects the edge a sheet slides in from.
type Side int

const (
	SideRight Side = iota
	SideLeft
	SideBottom
	SideTop
)

// TagStatus is the semantic state of a status tag.
type TagStatus int

const (
	TagPending TagStatus = iota
	TagInProgress
	TagSubmitted
	TagInReview
	TagSuccess
	TagFailed
	TagExpired
	TagCustom
)

// Status is the state shown by a status button or spinner.
type Status int

const (
	StatusIdle Status = iota
	StatusBusy
	StatusSuccess
	StatusError
)

// SpinnerStyle selects one of CUI's spinner animations.
type SpinnerStyle int

const (
	SpinnerArc SpinnerStyle = iota
	SpinnerComet
	SpinnerDotMatrix
	SpinnerFillDrain
	SpinnerRadar
	SpinnerRipple
	SpinnerUpload
	SpinnerDownload
	SpinnerTransfer
	SpinnerOrbit
	SpinnerBounce
	SpinnerScan
	SpinnerPulse
	SpinnerSpiral
	SpinnerPlasma
)

// Size describes a CUI size: fit content, grow, fixed pixels or percent.
type Size struct {
	kind  int32
	value float32
}

// Fit lets the widget size itself to its content.
func Fit() Size { return Size{kind: 0} }

// Fill makes the widget fill all remaining space on its axis.
func Fill() Size { return Size{kind: 1, value: 1} }

// Grow makes the widget take a weighted share of the remaining space.
func Grow(weight float32) Size { return Size{kind: 1, value: weight} }

// Px sets a fixed size in points.
func Px(v float32) Size { return Size{kind: 2, value: v} }

// Pct sets a percentage (0..100) of the parent's size.
func Pct(v float32) Size { return Size{kind: 3, value: v} }

// Icons are private-use glyphs from CUI's embedded Lucide font.
const (
	IconPlus       = "\uE13D"
	IconSearch     = "\uE151"
	IconMoon       = "\uE11E"
	IconSun        = "\uE178"
	IconBell       = "\uE059"
	IconDownload   = "\uE0B2"
	IconSettings   = "\uE154"
	IconSparkles   = "\uE412"
	IconCheck      = "\uE06C"
	IconArrowRight = "\uE049"
	IconGrid3x3    = "\uE0E9"
	IconUsers      = "\uE1A4"
	IconZap        = "\uE1B4"
	IconMail       = "\uE10F"
	IconRotateCcw  = "\uE148"
	IconX          = "\uE1B2"
	IconLock       = "\uE10B"
	IconUnlock     = "\uE10C"
	IconServer     = "\uE153"
	IconMonitor    = "\uE11D"
	IconFolder     = "\uE0D7"
	IconFile       = "\uE0C0"
	IconPencil     = "\uE1F9"
	IconCopy       = "\uE09E"
	IconEye        = "\uE0BA"
	IconInfo       = "\uE0F9"
	IconHelp       = "\uE082"
	IconTerminal   = "\uE181"
	IconShield     = "\uE158"
	IconPlay       = "\uE13C"
	IconSquare     = "\uE167"
	IconLogOut     = "\uE10E"
)

// Node kinds. Keep in sync with CuigoKind in shim.h.
type kind int

const (
	kindRow kind = iota
	kindColumn
	kindBox
	kindCard
	kindScroll
	kindText
	kindHeading
	kindLabel
	kindSecondary
	kindMuted
	kindSpacer
	kindGap
	kindSeparator
	kindButton
	kindCheckbox
	kindSwitch
	kindInput
	kindSlider
	kindSelect
	kindSegmented
	kindTabs
	kindRating
	kindProgress
	kindBadge
	kindMetric
	kindToast
	kindAlert
	kindNavSection
	kindNavItem

	kindCode
	kindLink
	kindKbd
	kindIcon
	kindIconButton
	kindHoldButton
	kindSplitButton
	kindConfirmButton
	kindTextarea
	kindSearch
	kindNumber
	kindMoney
	kindTagInput
	kindChip
	kindMultiSelect
	kindKnob
	kindDatePicker
	kindTimePicker
	kindAvatar
	kindAvatarGroup
	kindStatusTag
	kindTimelineItem
	kindListItem
	kindTree
	kindEmptyState
	kindBanner
	kindSpinner
	kindReadout
	kindCounter
	kindCountdown
	kindLineChart
	kindBarChart
	kindDonutChart
	kindHeatmap
	kindRadarChart
	kindRadialGauge
	kindWaffle
	kindTable
	kindJsonView
	kindCodeBlock
	kindMarkdown
	kindDialog
	kindSheet
	kindPopover
	kindMenu
	kindConfirmPopover
	kindSplit
	kindToolbar
	kindToolButton
	kindStatusItem
	kindMenuItem
	kindStatusBar
	kindSplitNext
	kindMenuBar
	kindMenuBarMenu
	kindContextMenu
	kindDocTabs
	kindMenuSeparator
	kindCanvas
)
