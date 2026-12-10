#ifndef CUIGO_SHIM_H
#define CUIGO_SHIM_H

#include "cui.h"

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

typedef struct CuigoApp CuigoApp;
typedef struct CuigoTree CuigoTree;

/* Node kinds replayed by shim.c. Keep in sync with kind.go. */
typedef enum {
    CUIGO_ROW = 0,
    CUIGO_COLUMN,
    CUIGO_BOX,
    CUIGO_CARD,
    CUIGO_SCROLL,
    CUIGO_TEXT,
    CUIGO_HEADING,
    CUIGO_LABEL,
    CUIGO_SECONDARY,
    CUIGO_MUTED,
    CUIGO_SPACER,
    CUIGO_GAP,
    CUIGO_SEPARATOR,
    CUIGO_BUTTON,
    CUIGO_CHECKBOX,
    CUIGO_SWITCH,
    CUIGO_INPUT,
    CUIGO_SLIDER,
    CUIGO_SELECT,
    CUIGO_SEGMENTED,
    CUIGO_TABS,
    CUIGO_RATING,
    CUIGO_PROGRESS,
    CUIGO_BADGE,
    CUIGO_METRIC,
    CUIGO_TOAST,
    CUIGO_ALERT,
    CUIGO_NAV_SECTION,
    CUIGO_NAV_ITEM,

    CUIGO_CODE,
    CUIGO_LINK,
    CUIGO_KBD,
    CUIGO_ICON,
    CUIGO_ICON_BUTTON,
    CUIGO_HOLD_BUTTON,
    CUIGO_SPLIT_BUTTON,
    CUIGO_CONFIRM_BUTTON,
    CUIGO_TEXTAREA,
    CUIGO_SEARCH,
    CUIGO_NUMBER,
    CUIGO_MONEY,
    CUIGO_TAG_INPUT,
    CUIGO_CHIP,
    CUIGO_MULTI_SELECT,
    CUIGO_KNOB,
    CUIGO_DATE_PICKER,
    CUIGO_TIME_PICKER,
    CUIGO_AVATAR,
    CUIGO_AVATAR_GROUP,
    CUIGO_STATUS_TAG,
    CUIGO_TIMELINE_ITEM,
    CUIGO_LIST_ITEM,
    CUIGO_TREE,
    CUIGO_EMPTY_STATE,
    CUIGO_BANNER,
    CUIGO_SPINNER,
    CUIGO_READOUT,
    CUIGO_COUNTER,
    CUIGO_COUNTDOWN,
    CUIGO_LINE_CHART,
    CUIGO_BAR_CHART,
    CUIGO_DONUT_CHART,
    CUIGO_HEATMAP,
    CUIGO_RADAR_CHART,
    CUIGO_RADIAL_GAUGE,
    CUIGO_WAFFLE,
    CUIGO_TABLE,
    CUIGO_JSON_VIEW,
    CUIGO_CODE_BLOCK,
    CUIGO_MARKDOWN,
    CUIGO_DIALOG,
    CUIGO_SHEET,
    CUIGO_POPOVER,
    CUIGO_MENU,
    CUIGO_CONFIRM_POPOVER,
    CUIGO_SPLIT,
    CUIGO_TOOLBAR,
    CUIGO_TOOL_BUTTON,
    CUIGO_STATUS_ITEM,
    CUIGO_MENU_ITEM,
    CUIGO_STATUS_BAR,
    CUIGO_SPLIT_NEXT,

    CUIGO_MENU_BAR,
    CUIGO_MENU_BAR_MENU,
    CUIGO_CONTEXT_MENU,
    CUIGO_DOC_TABS,
    CUIGO_MENU_SEPARATOR,

    CUIGO_CANVAS
} CuigoKind;

typedef enum {
    CUIGO_EV_CLICK = 0,
    CUIGO_EV_CHANGED,
    CUIGO_EV_TEXT,
    CUIGO_EV_DOUBLE,
    CUIGO_EV_TAB_CLOSE,
    CUIGO_EV_TAB_MOVE,
    CUIGO_EV_CANVAS, /* ival: buttons bitmask; fval: mouse x; sval: "x,y,w,h,mx,my" */
    CUIGO_EV_CANVAS_KEY /* ival: key; fval: mods; sval: down + utf8 text */
} CuigoEventType;

typedef void (*CuigoEventFn)(int node_index, int event_type, int ival, float fval, const char *sval);
/* Event kinds mirroring cui_input_event_kind. */
typedef enum {
    CUIGO_INPUT_MOUSE_MOVE = 0,
    CUIGO_INPUT_MOUSE_BUTTON,
    CUIGO_INPUT_MOUSE_LEAVE,
    CUIGO_INPUT_SCROLL,
    CUIGO_INPUT_KEY,
    CUIGO_INPUT_TEXT,
    CUIGO_INPUT_FOCUS
} CuigoInputKind;

/* Return true to consume an input event (keep it away from CUI widgets). */
typedef bool (*CuigoInputFn)(int kind, float x, float y, float dx, float dy,
                             int button, int key, int mods, int down, const char *text);

typedef struct {
    int kind;      /* 0 fit, 1 grow, 2 fixed, 3 percent */
    float value;
} CuigoSize;

/* ---------- Application ---------- */

CuigoApp *cuigo_app_create(const char *title, int width, int height,
                           int min_width, int min_height, int theme, int accent,
                           int continuous);
void cuigo_app_destroy(CuigoApp *app);
bool cuigo_app_frame(CuigoApp *app, CuigoTree *tree);
/* Direct bindings: begin a new frame and return the cui_ctx handle as an
 * integer. Returns 0 once the window is closed. Go uses this handle to call
 * cui_*_ex functions directly through cgo. */
void *cuigo_direct_begin(CuigoApp *app);
/* Ask for one more frame. CUI is event-driven and otherwise sleeps when idle;
 * background producers (video, network streams) must call this every frame
 * they want to keep updating. Safe to call from inside the frame callback. */
void cuigo_app_request_redraw(CuigoApp *app);
void cuigo_app_set_theme(CuigoApp *app, int theme);
void cuigo_app_set_accent(CuigoApp *app, int accent);
void cuigo_app_set_event_handler(CuigoApp *app, CuigoEventFn handler);
void cuigo_app_quit(CuigoApp *app);
bool cuigo_app_init_zh(CuigoApp *app, const char *font_path);
void cuigo_app_set_input_handler(CuigoApp *app, CuigoInputFn handler);
void cuigo_app_mouse_pos(CuigoApp *app, float *x, float *y);
void cuigo_request_focus(CuigoApp *app, const char *id);
bool cuigo_app_has_input(CuigoApp *app, const char *id);

/* ---------- Textures ---------- */
typedef uintptr_t CuigoTexture;
CuigoTexture cuigo_texture_create(CuigoApp *app, int w, int h, const void *rgba);
void cuigo_texture_update(CuigoApp *app, CuigoTexture tex, int x, int y,
                          int w, int h, const void *rgba, int stride);
void cuigo_texture_destroy(CuigoApp *app, CuigoTexture tex);

/* ---------- UI tree ---------- */

CuigoTree *cuigo_tree_new(void);
void cuigo_tree_free(CuigoTree *tree);

int cuigo_tree_add(CuigoTree *tree, int parent, int kind);
void cuigo_set_text(CuigoTree *tree, int index, int slot, const char *value);
const char *cuigo_get_text(CuigoTree *tree, int index, int slot);
void cuigo_set_size(CuigoTree *tree, int index, int slot, int kind, float value);
void cuigo_set_float(CuigoTree *tree, int index, int slot, float value);
void cuigo_set_int(CuigoTree *tree, int index, int slot, int value);
void cuigo_set_bool(CuigoTree *tree, int index, int slot, bool value);
void cuigo_add_item(CuigoTree *tree, int index, const char *item);
void cuigo_set_input_buffer(CuigoTree *tree, int index, const char *initial, size_t capacity);
const char *cuigo_input_text(CuigoTree *tree, int index);

/* Extended data used by charts, tables and compound widgets. */
void cuigo_add_series(CuigoTree *tree, int index, const char *name, const float *values, int count);
void cuigo_add_viz(CuigoTree *tree, int index, const char *label, float value);
void cuigo_add_row(CuigoTree *tree, int index, const char *const *cells, int count);
void cuigo_set_bools(CuigoTree *tree, int index, const bool *values, int count);
void cuigo_set_date(CuigoTree *tree, int index, int year, int month, int day);
void cuigo_set_date_range(CuigoTree *tree, int index, int sy, int sm, int sd, int ey, int em, int ed);
void cuigo_set_double(CuigoTree *tree, int index, int slot, double value);
void cuigo_set_handle(CuigoTree *tree, int index, uintptr_t handle);

/* Document tabs: each tab carries its own title, icon, tooltip and dirty flag. */
void cuigo_add_doc_tab(CuigoTree *tree, int index, const char *title,
                       const char *icon, const char *tooltip, bool dirty);

#endif /* CUIGO_SHIM_H */

/* ---------- Raw API bridges ---------- */
void *cuigo_app_raw(CuigoApp *app);
void *cuigo_app_ctx(CuigoApp *app);
void cuigo_textf(cui_ctx *ui, const char *s);
void cuigo_table_cell_textf(cui_ctx *ui, const char *s);
void cuigo_terminal_printf(cui_terminal_buffer *t, const char *s);
void cuigo_log_append(cui_log_buffer *b, int level, const char *s);
void cuigo_log_appendv(cui_log_buffer *b, int level, const char *s);
cui_canvas_result cuigo_canvas(cui_ctx *ui, const char *id, float w, float h, int handle);
cui_canvas_result cuigo_canvas_ex(cui_ctx *ui, const char *id, float w, float h, int handle,
                                  bool focusable, bool component_input);
int cuigo_tree_sort(cui_tree_node *nodes, int node_count, int root, int handle);
void cuigo_state_on_free(cui_ctx *ui, cui_id id, int handle);
void cuigo_set_input_hook(cui_ctx *ui, int handle);
void *cuigo_gl_create(void);
void *cuigo_sw_iface_ptr(void *r);
void *cuigo_gl_iface_ptr(void *r);
void *cuigo_gpu_iface_ptr(void *r);
int cuigo_raw_run(cui_app_desc *desc, int handle);
void cuigo_dispatch_input(cui_ctx *ui, cui_input_event *event, int handle);
