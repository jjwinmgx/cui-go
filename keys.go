package cuigo

// Key is a keyboard key, matching CUI's cui_key enum.
type Key int

// Keys. The values match cui_key so they can be passed straight to CUI.
const (
	KeyNone Key = 0
	KeyTab Key = 1
	KeyEnter Key = 2
	KeyEscape Key = 3
	KeyBackspace Key = 4
	KeyDelete Key = 5
	KeySpace Key = 6
	KeyLeft Key = 7
	KeyRight Key = 8
	KeyUp Key = 9
	KeyDown Key = 10
	KeyHome Key = 11
	KeyEnd Key = 12
	KeyPageUp Key = 13
	KeyPageDown Key = 14
	KeyA Key = 15
	KeyB Key = 16
	KeyC Key = 17
	KeyD Key = 18
	KeyE Key = 19
	KeyF Key = 20
	KeyG Key = 21
	KeyH Key = 22
	KeyI Key = 23
	KeyJ Key = 24
	KeyK Key = 25
	KeyL Key = 26
	KeyM Key = 27
	KeyN Key = 28
	KeyO Key = 29
	KeyP Key = 30
	KeyQ Key = 31
	KeyR Key = 32
	KeyS Key = 33
	KeyT Key = 34
	KeyU Key = 35
	KeyV Key = 36
	KeyW Key = 37
	KeyX Key = 38
	KeyY Key = 39
	KeyZ Key = 40
	Key0 Key = 41
	Key1 Key = 42
	Key2 Key = 43
	Key3 Key = 44
	Key4 Key = 45
	Key5 Key = 46
	Key6 Key = 47
	Key7 Key = 48
	Key8 Key = 49
	Key9 Key = 50
	KeyMinus Key = 51
	KeyEqual Key = 52
	KeyComma Key = 53
	KeyPeriod Key = 54
	KeySlash Key = 55
	KeyF1 Key = 56
	KeyF2 Key = 57
	KeyF3 Key = 58
	KeyF4 Key = 59
	KeyF5 Key = 60
	KeyF6 Key = 61
	KeyF7 Key = 62
	KeyF8 Key = 63
	KeyF9 Key = 64
	KeyF10 Key = 65
	KeyF11 Key = 66
	KeyF12 Key = 67
)

// KeyMod is a modifier bitmask, matching CUI's cui_mod enum.
type KeyMod int

// Modifier bits.
const (
	ModShift KeyMod = 1 << 0
	ModCtrl  KeyMod = 1 << 1
	ModAlt   KeyMod = 1 << 2
	ModSuper KeyMod = 1 << 3
)

// MouseButton identifies a pointer button.
type MouseButton int

// Mouse buttons, matching cui_mouse_button.
const (
	MouseLeft MouseButton = 0
	MouseRight MouseButton = 1
	MouseMiddle MouseButton = 2
)

// FontRole is one of CUI's built-in font roles.
type FontRole int

// Font roles, matching the CUI_FONT_* constants.
const (
	FontBody FontRole = 0
	FontMedium FontRole = 1
	FontDisplay FontRole = 2
	FontMono FontRole = 3
	FontIcons FontRole = 4
)

// Font is a loaded font id.
type Font = int

// Cursor is a mouse cursor shape, matching cui_cursor.
type Cursor int

// Cursor shapes.
const (
	CursorArrow Cursor = 0
	CursorHand Cursor = 1
	CursorText Cursor = 2
	CursorResizeEW Cursor = 3
	CursorResizeNS Cursor = 4
	CursorMove Cursor = 5
	CursorNotAllowed Cursor = 6
)
