#include "shim.h"
#include "cui.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define CUIGO_TEXT_SLOTS 5

typedef struct {
    char *name;
    float *values;
    int count;
} CuigoSeries;

typedef struct {
    char *label;
    float value;
} CuigoViz;

typedef struct {
    char **cells;
    int count;
} CuigoRow;

typedef struct {
    char *title;
    char *icon;
    char *tooltip;
    bool dirty;
} CuigoDocTab;

typedef struct {
    int kind;
    int parent;
    char *text[CUIGO_TEXT_SLOTS];
    const char **items;
    int item_count;
    char *buf;
    size_t buf_cap;
    float f[4];
    int i[4];
    bool b[4];
    CuigoSize size[2];
    CuigoSeries *series;
    int series_count;
    CuigoViz *viz;
    int viz_count;
    CuigoRow *rows;
    int row_count;
    bool *bools;
    int bool_count;
    char **aux_labels;
    CuigoDocTab *doc_tabs;
    cui_doc_tab *doc_tab_view;
    int doc_tab_count;
    double d[2];
    cui_date date;
    cui_date_range date_range;
    uintptr_t handle;
} CuigoNode;

struct CuigoTree {
    CuigoNode *nodes;
    int count;
    int cap;
};

struct CuigoApp {
    cui_app *app;
    int theme;
    int accent;
    CuigoEventFn handler;
    CuigoInputFn input_handler;
};

/* ------------------------------------------------------------------------- */
/* Helpers                                                                   */
/* ------------------------------------------------------------------------- */

static char *cuigo__dup(const char *s)
{
    if (!s) return NULL;
    size_t n = strlen(s) + 1;
    char *p = (char *)malloc(n);
    if (p) memcpy(p, s, n);
    return p;
}

static cui_size cuigo__size(CuigoSize s)
{
    cui_size out;
    out.kind = (cui_size_kind)s.kind;
    out.value = s.value;
    return out;
}

static void cuigo__emit(CuigoApp *app, int index, int type, int ival, float fval, const char *sval)
{
    if (app && app->handler) app->handler(index, type, ival, fval, sval);
}

typedef struct {
    CuigoTexture tex;
    int tex_w, tex_h;
} CuigoCanvasPaint;

static void cuigo__paint_canvas(cui_ctx *ui, cui_rect rect, void *user)
{
    CuigoCanvasPaint *p = (CuigoCanvasPaint *)user;
    if (!p || !p->tex) {
        cui_draw_rect(ui, rect, CUI_CORNERS(0), CUI_COLOR_SURFACE_MUTED);
        return;
    }
    cui_color white;
    white.r = white.g = white.b = white.a = 255;
    cui_draw_image(ui, (cui_texture)p->tex, rect, (cui_rect){ 0, 0, 1, 1 },
                   CUI_CORNERS(0), white);
}

/* ------------------------------------------------------------------------- */
/* UI tree                                                                   */
/* ------------------------------------------------------------------------- */

CuigoTree *cuigo_tree_new(void)
{
    return (CuigoTree *)calloc(1, sizeof(CuigoTree));
}

static void cuigo__clear_nodes(CuigoTree *tree)
{
    if (!tree) return;
    for (int n = 0; n < tree->count; n++) {
        CuigoNode *node = &tree->nodes[n];
        for (int s = 0; s < CUIGO_TEXT_SLOTS; s++) {
            free(node->text[s]);
            node->text[s] = NULL;
        }
        for (int k = 0; k < node->item_count; k++) free((void *)node->items[k]);
        free(node->items);
        node->items = NULL;
        node->item_count = 0;
        free(node->buf);
        node->buf = NULL;
        node->buf_cap = 0;
        for (int k = 0; k < node->series_count; k++) {
            free(node->series[k].name);
            free(node->series[k].values);
        }
        free(node->series);
        node->series = NULL;
        node->series_count = 0;
        for (int k = 0; k < node->viz_count; k++) free(node->viz[k].label);
        free(node->viz);
        node->viz = NULL;
        node->viz_count = 0;
        for (int k = 0; k < node->row_count; k++) {
            for (int c = 0; c < node->rows[k].count; c++) free(node->rows[k].cells[c]);
            free(node->rows[k].cells);
        }
        free(node->rows);
        node->rows = NULL;
        node->row_count = 0;
        free(node->bools);
        node->bools = NULL;
        node->bool_count = 0;
        free(node->aux_labels);
        node->aux_labels = NULL;
        for (int k = 0; k < node->doc_tab_count; k++) {
            free(node->doc_tabs[k].title);
            free(node->doc_tabs[k].icon);
            free(node->doc_tabs[k].tooltip);
        }
        free(node->doc_tabs);
        free(node->doc_tab_view);
        node->doc_tabs = NULL;
        node->doc_tab_view = NULL;
        node->doc_tab_count = 0;
    }
    tree->count = 0;
}

void cuigo_tree_free(CuigoTree *tree)
{
    if (!tree) return;
    cuigo__clear_nodes(tree);
    free(tree->nodes);
    free(tree);
}

int cuigo_tree_add(CuigoTree *tree, int parent, int kind)
{
    if (!tree) return -1;
    if (tree->count >= tree->cap) {
        int cap = tree->cap ? tree->cap * 2 : 32;
        CuigoNode *nodes = (CuigoNode *)realloc(tree->nodes, (size_t)cap * sizeof(CuigoNode));
        if (!nodes) return -1;
        tree->nodes = nodes;
        tree->cap = cap;
    }
    CuigoNode *node = &tree->nodes[tree->count];
    memset(node, 0, sizeof *node);
    node->kind = kind;
    node->parent = parent;
    int index = tree->count++;
    return index;
}

static CuigoNode *cuigo__node(CuigoTree *tree, int index)
{
    if (!tree || index < 0 || index >= tree->count) return NULL;
    return &tree->nodes[index];
}

void cuigo_set_text(CuigoTree *tree, int index, int slot, const char *value)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || slot < 0 || slot >= CUIGO_TEXT_SLOTS) return;
    free(n->text[slot]);
    n->text[slot] = cuigo__dup(value);
}

const char *cuigo_get_text(CuigoTree *tree, int index, int slot)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || slot < 0 || slot >= CUIGO_TEXT_SLOTS) return "";
    return n->text[slot] ? n->text[slot] : "";
}

void cuigo_set_size(CuigoTree *tree, int index, int slot, int kind, float value)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || slot < 0 || slot > 1) return;
    n->size[slot].kind = kind;
    n->size[slot].value = value;
}

void cuigo_set_float(CuigoTree *tree, int index, int slot, float value)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || slot < 0 || slot > 3) return;
    n->f[slot] = value;
}

void cuigo_set_int(CuigoTree *tree, int index, int slot, int value)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || slot < 0 || slot > 3) return;
    n->i[slot] = value;
}

void cuigo_set_bool(CuigoTree *tree, int index, int slot, bool value)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || slot < 0 || slot > 3) return;
    n->b[slot] = value;
}

void cuigo_add_item(CuigoTree *tree, int index, const char *item)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n) return;
    const char **items = (const char **)realloc(n->items, (size_t)(n->item_count + 1) * sizeof(char *));
    if (!items) return;
    n->items = items;
    char *copy = cuigo__dup(item ? item : "");
    if (!copy) return;
    n->items[n->item_count++] = copy;
}

void cuigo_set_input_buffer(CuigoTree *tree, int index, const char *initial, size_t capacity)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n) return;
    if (capacity < 1) capacity = 1;
    char *buf = (char *)malloc(capacity);
    if (!buf) return;
    free(n->buf);
    n->buf = buf;
    n->buf_cap = capacity;
    if (initial) snprintf(buf, capacity, "%s", initial);
    else buf[0] = 0;
}

const char *cuigo_input_text(CuigoTree *tree, int index)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || !n->buf) return "";
    return n->buf;
}

void cuigo_add_series(CuigoTree *tree, int index, const char *name, const float *values, int count)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || count <= 0) return;
    CuigoSeries *s = (CuigoSeries *)realloc(n->series, (size_t)(n->series_count + 1) * sizeof *s);
    if (!s) return;
    n->series = s;
    CuigoSeries *dst = &n->series[n->series_count];
    memset(dst, 0, sizeof *dst);
    dst->name = cuigo__dup(name ? name : "Series");
    dst->values = (float *)malloc((size_t)count * sizeof(float));
    if (dst->values) memcpy(dst->values, values, (size_t)count * sizeof(float));
    dst->count = count;
    n->series_count++;
}

void cuigo_add_viz(CuigoTree *tree, int index, const char *label, float value)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n) return;
    CuigoViz *v = (CuigoViz *)realloc(n->viz, (size_t)(n->viz_count + 1) * sizeof *v);
    if (!v) return;
    n->viz = v;
    CuigoViz *dst = &n->viz[n->viz_count++];
    dst->label = cuigo__dup(label ? label : "");
    dst->value = value;
}

void cuigo_add_row(CuigoTree *tree, int index, const char *const *cells, int count)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || count <= 0) return;
    CuigoRow *r = (CuigoRow *)realloc(n->rows, (size_t)(n->row_count + 1) * sizeof *r);
    if (!r) return;
    n->rows = r;
    CuigoRow *dst = &n->rows[n->row_count++];
    memset(dst, 0, sizeof *dst);
    dst->cells = (char **)calloc((size_t)count, sizeof(char *));
    if (!dst->cells) return;
    for (int i = 0; i < count; i++) dst->cells[i] = cuigo__dup(cells[i] ? cells[i] : "");
    dst->count = count;
}

void cuigo_set_bools(CuigoTree *tree, int index, const bool *values, int count)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || count <= 0) return;
    bool *p = (bool *)realloc(n->bools, (size_t)count * sizeof(bool));
    if (!p) return;
    n->bools = p;
    memcpy(p, values, (size_t)count * sizeof(bool));
    n->bool_count = count;
}

void cuigo_set_date(CuigoTree *tree, int index, int year, int month, int day)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n) return;
    n->date.year = year;
    n->date.month = month;
    n->date.day = day;
}

void cuigo_set_date_range(CuigoTree *tree, int index, int sy, int sm, int sd, int ey, int em, int ed)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n) return;
    n->date_range.start = (cui_date){ sy, sm, sd };
    n->date_range.end = (cui_date){ ey, em, ed };
}

void cuigo_set_double(CuigoTree *tree, int index, int slot, double value)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || slot < 0 || slot > 1) return;
    n->d[slot] = value;
}

void cuigo_set_handle(CuigoTree *tree, int index, uintptr_t handle)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (n) n->handle = handle;
}

void cuigo_add_doc_tab(CuigoTree *tree, int index, const char *title,
                       const char *icon, const char *tooltip, bool dirty)
{
    CuigoNode *n = cuigo__node(tree, index);
    if (!n || !title) return;
    CuigoDocTab *tabs = (CuigoDocTab *)realloc(n->doc_tabs,
        (size_t)(n->doc_tab_count + 1) * sizeof *tabs);
    if (!tabs) return;
    n->doc_tabs = tabs;
    CuigoDocTab *t = &tabs[n->doc_tab_count++];
    t->title = cuigo__dup(title);
    t->icon = cuigo__dup(icon);
    t->tooltip = cuigo__dup(tooltip);
    t->dirty = dirty;
}

/* ------------------------------------------------------------------------- */
/* App                                                                       */
/* ------------------------------------------------------------------------- */

CuigoApp *cuigo_app_create(const char *title, int width, int height,
                           int min_width, int min_height, int theme, int accent,
                           int continuous)
{
    CuigoApp *app = (CuigoApp *)calloc(1, sizeof(CuigoApp));
    if (!app) return NULL;
    app->theme = theme;
    app->accent = accent;
    app->app = cui_app_create(&(cui_app_desc){
        .title = title,
        .width = width,
        .height = height,
        .min_width = min_width,
        .min_height = min_height,
        .theme = (cui_theme_mode)theme,
        .accent = (cui_accent)accent,
        .continuous = continuous != 0,
    });
    if (!app->app) {
        free(app);
        return NULL;
    }
    return app;
}

void cuigo_app_request_redraw(CuigoApp *app)
{
    if (!app || !app->app) return;
    cui_request_redraw(cui_app_ui(app->app));
}

void cuigo_app_destroy(CuigoApp *app)
{
    if (!app) return;
    if (app->app) cui_app_destroy(app->app);
    free(app);
}

void cuigo_app_set_theme(CuigoApp *app, int theme)
{
    if (app) app->theme = theme;
}

void cuigo_app_set_accent(CuigoApp *app, int accent)
{
    if (app) app->accent = accent;
}

void cuigo_app_set_event_handler(CuigoApp *app, CuigoEventFn handler)
{
    if (app) app->handler = handler;
}

void cuigo_app_quit(CuigoApp *app)
{
    if (app && app->app) cui_app_quit(app->app);
}

/* ------------------------------------------------------------------------- */
/* Chinese localization                                                      */
/* ------------------------------------------------------------------------- */

static bool cuigo__try_font(cui_ctx *ui, const char *path)
{
    if (!path || !*path) return false;
    cui_font f = cui_font_load_file(ui, path);
    if (f < 0) return false;
    cui_font_add_fallback(ui, CUI_FONT_BODY, f);
    cui_font_add_fallback(ui, CUI_FONT_MEDIUM, f);
    cui_font_add_fallback(ui, CUI_FONT_DISPLAY, f);
    cui_font_add_fallback(ui, CUI_FONT_MONO, f);
    return true;
}

bool cuigo_app_init_zh(CuigoApp *app, const char *font_path)
{
    if (!app || !app->app) return false;
    cui_ctx *ui = cui_app_ui(app->app);
    bool loaded = false;

    if (font_path && *font_path) {
        loaded = cuigo__try_font(ui, font_path);
        if (!loaded) fprintf(stderr, "cuigo: 无法加载中文字体：%s\n", font_path);
    }
    if (!loaded) {
        static const char *const candidates[] = {
#if defined(__APPLE__)
            "/System/Library/Fonts/PingFang.ttc",
            "/System/Library/Fonts/Hiragino Sans GB.ttc",
            "/System/Library/Fonts/STHeiti Medium.ttc",
            "/System/Library/Fonts/STHeiti Light.ttc",
            "/System/Library/Fonts/Supplemental/Arial Unicode.ttf",
#elif defined(_WIN32)
            "C:\\Windows\\Fonts\\msyh.ttc",
            "C:\\Windows\\Fonts\\msyhbd.ttc",
            "C:\\Windows\\Fonts\\simhei.ttf",
            "C:\\Windows\\Fonts\\simsun.ttc",
            "C:\\Windows\\Fonts\\simsunb.ttf",
#else
            "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
            "/usr/share/fonts/opentype/noto/NotoSansCJKsc-Regular.otf",
            "/usr/share/fonts/opentype/noto/NotoSerifCJK-Regular.ttc",
            "/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
            "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
            "/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf",
            "/usr/share/fonts/truetype/arphic/uming.ttc",
            "/usr/share/fonts/opentype/arphic/uming.ttc",
#endif
        };
        for (size_t i = 0; i < sizeof candidates / sizeof candidates[0]; i++) {
            if (cuigo__try_font(ui, candidates[i])) {
                loaded = true;
                break;
            }
        }
    }
    if (!loaded) fprintf(stderr, "cuigo: 未找到系统中文字体，中文可能显示为方框。\n");

    static const cui_strings zh = {
        .month = { "一月", "二月", "三月", "四月", "五月", "六月",
                   "七月", "八月", "九月", "十月", "十一月", "十二月" },
        .month_short = { "1月", "2月", "3月", "4月", "5月", "6月",
                         "7月", "8月", "9月", "10月", "11月", "12月" },
        .weekday = { "星期一", "星期二", "星期三", "星期四", "星期五", "星期六", "星期日" },
        .weekday_short = { "周一", "周二", "周三", "周四", "周五", "周六", "周日" },
        .weekday_min = { "一", "二", "三", "四", "五", "六", "日" },
        .today = "今天"
    };
    cui_set_strings(ui, &zh);
    return loaded;
}

/* ------------------------------------------------------------------------- */
/* Input and textures                                                        */
/* ------------------------------------------------------------------------- */

static bool cuigo__input_bridge(cui_ctx *ui, const cui_input_event *event, void *user)
{
    (void)ui;
    CuigoApp *app = (CuigoApp *)user;
    if (!app || !app->input_handler) return false;
    int kind = CUIGO_INPUT_MOUSE_MOVE;
    switch (event->kind) {
    case CUI_INPUT_MOUSE_MOVE: kind = CUIGO_INPUT_MOUSE_MOVE; break;
    case CUI_INPUT_MOUSE_BUTTON: kind = CUIGO_INPUT_MOUSE_BUTTON; break;
    case CUI_INPUT_MOUSE_LEAVE: kind = CUIGO_INPUT_MOUSE_LEAVE; break;
    case CUI_INPUT_SCROLL: kind = CUIGO_INPUT_SCROLL; break;
    case CUI_INPUT_KEY: kind = CUIGO_INPUT_KEY; break;
    case CUI_INPUT_TEXT: kind = CUIGO_INPUT_TEXT; break;
    case CUI_INPUT_FOCUS: kind = CUIGO_INPUT_FOCUS; break;
    default: return false;
    }
    return app->input_handler(kind, event->position.x, event->position.y,
                              event->delta.x, event->delta.y, (int)event->button,
                              (int)event->key, event->mods, event->down ? 1 : 0,
                              event->text ? event->text : "");
}

void cuigo_app_set_input_handler(CuigoApp *app, CuigoInputFn handler)
{
    if (!app || !app->app) return;
    app->input_handler = handler;
    cui_set_input_hook(cui_app_ui(app->app), handler ? cuigo__input_bridge : NULL,
                       handler ? app : NULL);
}

void cuigo_app_mouse_pos(CuigoApp *app, float *x, float *y)
{
    if (!app || !app->app) return;
    cui_vec2 p = cui_mouse_pos(cui_app_ui(app->app));
    if (x) *x = p.x;
    if (y) *y = p.y;
}

void cuigo_request_focus(CuigoApp *app, const char *id)
{
    if (!app || !app->app || !id) return;
    cui_ctx *ui = cui_app_ui(app->app);
    cui_request_component_focus(ui, cui_make_id(ui, id));
}

bool cuigo_app_has_input(CuigoApp *app, const char *id)
{
    if (!app || !app->app || !id) return false;
    cui_ctx *ui = cui_app_ui(app->app);
    return cui_component_has_input(ui, cui_make_id(ui, id));
}

CuigoTexture cuigo_texture_create(CuigoApp *app, int w, int h, const void *rgba)
{
    if (!app || !app->app || w <= 0 || h <= 0) return 0;
    return (CuigoTexture)cui_image_create(cui_app_ui(app->app), w, h, rgba);
}

void cuigo_texture_update(CuigoApp *app, CuigoTexture tex, int x, int y,
                          int w, int h, const void *rgba, int stride)
{
    if (!app || !app->app || !tex || w <= 0 || h <= 0 || !rgba) return;
    cui_image_update(cui_app_ui(app->app), (cui_texture)tex, x, y, w, h, rgba, stride);
}

void cuigo_texture_destroy(CuigoApp *app, CuigoTexture tex)
{
    if (!app || !app->app || !tex) return;
    cui_image_destroy(cui_app_ui(app->app), (cui_texture)tex);
}

/* ------------------------------------------------------------------------- */
/* Replay                                                                    */
/* ------------------------------------------------------------------------- */

static void cuigo__replay_children(CuigoApp *app, cui_ctx *ui, CuigoTree *tree, int parent);

static char cuigo__numstr[64];

static const char *cuigo__fmt_double(double v)
{
    snprintf(cuigo__numstr, sizeof cuigo__numstr, "%.17g", v);
    return cuigo__numstr;
}

static void cuigo__fill_series(cui_ctx *ui, CuigoNode *n, cui_series *out)
{
    for (int i = 0; i < n->series_count; i++) {
        out[i].name = n->series[i].name;
        out[i].values = n->series[i].values;
        out[i].count = n->series[i].count;
        /* leave the color zero: CUI then picks the theme's series palette by index */
    }
}

static void cuigo__fill_viz(cui_ctx *ui, CuigoNode *n, cui_viz_item *out)
{
    for (int i = 0; i < n->viz_count; i++) {
        out[i].label = n->viz[i].label;
        out[i].value = n->viz[i].value;
        /* zero color: CUI uses its palette, so adjacent items stay distinguishable */
    }
}

static void cuigo__input_opts(CuigoNode *n, cui_input_opts *o)
{
    memset(o, 0, sizeof *o);
    o->label = n->text[1];
    o->placeholder = n->text[2];
    o->hint = n->text[3];
    o->icon = n->text[4];
    o->password = n->b[3];
    o->width = cuigo__size(n->size[0]);
}

static void cuigo__replay_node(CuigoApp *app, cui_ctx *ui, CuigoTree *tree, int idx)
{
    CuigoNode *n = &tree->nodes[idx];
    const char *id = n->text[0];
    const char *label = n->text[1] ? n->text[1] : "";
    const char *second = n->text[2];
    const char *third = n->text[3];
    const char *icon = n->text[4];

    switch (n->kind) {
    case CUIGO_ROW:
        cui_row(ui, .id = id, .width = cuigo__size(n->size[0]), .height = cuigo__size(n->size[1]),
                .pad = n->f[0], .gap = n->f[1], .align = (cui_align)n->i[1], .wrap = n->b[1]) {
            cuigo__replay_children(app, ui, tree, idx);
        }
        break;
    case CUIGO_COLUMN:
        cui_column(ui, .id = id, .width = cuigo__size(n->size[0]), .height = cuigo__size(n->size[1]),
                   .pad = n->f[0], .gap = n->f[1], .align = (cui_align)n->i[1], .wrap = n->b[1]) {
            cuigo__replay_children(app, ui, tree, idx);
        }
        break;
    case CUIGO_BOX:
        cui_box(ui, .id = id, .dir = (cui_dir)n->i[1], .width = cuigo__size(n->size[0]),
                .height = cuigo__size(n->size[1]), .pad = n->f[0], .gap = n->f[1],
                .align = (cui_align)n->i[2], .wrap = n->b[1],
                .columns = n->i[3], .min_column_width = n->f[2]) {
            cuigo__replay_children(app, ui, tree, idx);
        }
        break;
    case CUIGO_CARD:
        cui_card(ui, .id = id, .width = cuigo__size(n->size[0]), .height = cuigo__size(n->size[1]),
                 .pad = n->f[0], .gap = n->f[1], .dir = (cui_dir)n->i[1],
                 .align = (cui_align)n->i[2], .muted = n->b[1], .selected = n->b[2],
                 .hoverable = n->b[3]) {
            cuigo__replay_children(app, ui, tree, idx);
        }
        break;
    case CUIGO_SCROLL:
        cui_scroll(ui, .id = id, .width = cuigo__size(n->size[0]), .height = cuigo__size(n->size[1]),
                   .pad = n->f[0], .gap = n->f[1]) {
            cuigo__replay_children(app, ui, tree, idx);
        }
        break;
    case CUIGO_TEXT:
        cui_text(ui, label);
        break;
    case CUIGO_HEADING:
        cui_heading(ui, label, n->i[2]);
        break;
    case CUIGO_LABEL:
        cui_label(ui, label);
        break;
    case CUIGO_SECONDARY:
        cui_secondary(ui, label);
        break;
    case CUIGO_MUTED:
        cui_muted(ui, label);
        break;
    case CUIGO_SPACER:
        cui_spacer(ui);
        break;
    case CUIGO_GAP:
        cui_gap(ui, n->f[0]);
        break;
    case CUIGO_SEPARATOR:
        cui_separator(ui);
        break;
    case CUIGO_BUTTON: {
        cui_button_opts o;
        memset(&o, 0, sizeof o);
        o.variant = (cui_button_variant)n->i[1];
        o.size = (cui_control_size)n->i[2];
        o.icon = icon;
        o.tooltip = third;
        o.full_width = n->b[1];
        o.disabled = n->b[2];
        o.width = cuigo__size(n->size[0]);
        if (cui_button_ex(ui, label, &o)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }
    case CUIGO_CHECKBOX:
    case CUIGO_SWITCH: {
        cui_check_opts o;
        memset(&o, 0, sizeof o);
        o.description = second;
        o.disabled = n->b[2];
        bool value = n->b[0];
        bool changed = n->kind == CUIGO_CHECKBOX
                     ? cui_checkbox_ex(ui, label, &value, &o)
                     : cui_switch_ex(ui, label, &value, &o);
        n->b[0] = value;
        if (changed) cuigo__emit(app, idx, CUIGO_EV_CHANGED, value ? 1 : 0, 0, NULL);
        break;
    }
    case CUIGO_INPUT: {
        cui_input_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.placeholder = second;
        o.hint = third;
        o.icon = icon;
        o.password = n->b[3];
        o.width = cuigo__size(n->size[0]);
        int flags = cui_input_ex(ui, id ? id : "input", n->buf ? n->buf : (char *)"",
                                 n->buf ? n->buf_cap : 1, &o);
        if (flags & CUI_CHANGED) cuigo__emit(app, idx, CUIGO_EV_TEXT, 0, 0, cuigo_input_text(tree, idx));
        break;
    }
    case CUIGO_SLIDER: {
        cui_slider_opts o;
        memset(&o, 0, sizeof o);
        o.show_value = n->b[3];
        o.format = (second && *second) ? second : "%.0f";
        o.width = cuigo__size(n->size[0]);
        float value = n->f[0];
        if (cui_slider_ex(ui, label, &value, n->f[1], n->f[2], &o))
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, 0, value, NULL);
        n->f[0] = value;
        break;
    }
    case CUIGO_SELECT: {
        cui_select_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.width = cuigo__size(n->size[0]);
        int value = n->i[0];
        if (cui_select_ex(ui, id ? id : "select", (const char *const *)n->items,
                          n->item_count, &value, &o))
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, value, 0, NULL);
        n->i[0] = value;
        break;
    }
    case CUIGO_SEGMENTED: {
        cui_segmented_opts o;
        memset(&o, 0, sizeof o);
        o.full_width = n->b[1];
        o.size = (cui_control_size)n->i[2];
        int value = n->i[0];
        if (cui_segmented_ex(ui, id ? id : "segmented", (const char *const *)n->items,
                             n->item_count, &value, &o))
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, value, 0, NULL);
        n->i[0] = value;
        break;
    }
    case CUIGO_TABS: {
        cui_tabs_opts o;
        memset(&o, 0, sizeof o);
        o.variant = (cui_tabs_variant)n->i[1];
        o.full_width = n->b[1];
        int value = n->i[0];
        if (cui_tabs_ex(ui, id ? id : "tabs", (const char *const *)n->items,
                        n->item_count, &value, &o))
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, value, 0, NULL);
        n->i[0] = value;
        break;
    }
    case CUIGO_RATING: {
        int value = n->i[0];
        if (cui_rating(ui, id ? id : "rating", &value, n->i[1]))
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, value, 0, NULL);
        n->i[0] = value;
        break;
    }
    case CUIGO_PROGRESS: {
        cui_progress_opts o;
        memset(&o, 0, sizeof o);
        o.tone = (cui_tone)n->i[1];
        o.height = n->f[1];
        o.label = label;
        o.show_value = n->b[3];
        o.width = cuigo__size(n->size[0]);
        cui_progress_ex(ui, n->f[0], &o);
        break;
    }
    case CUIGO_BADGE: {
        cui_badge_opts o;
        memset(&o, 0, sizeof o);
        o.tone = (cui_tone)n->i[1];
        o.dot = n->b[1];
        o.solid = n->b[2];
        o.size = (cui_control_size)n->i[2];
        cui_badge_ex(ui, label, &o);
        break;
    }
    case CUIGO_METRIC: {
        cui_metric_opts o;
        memset(&o, 0, sizeof o);
        o.delta = n->f[0];
        o.icon = icon;
        o.width = cuigo__size(n->size[0]);
        o.lower_is_better = n->b[3];
        cui_metric_ex(ui, label, second ? second : "", &o);
        break;
    }
    case CUIGO_TOAST: {
        cui_toast_opts o;
        memset(&o, 0, sizeof o);
        o.description = second;
        o.tone = (cui_tone)n->i[1];
        o.action = third;
        cui_toast_ex(ui, label, &o);
        break;
    }
    case CUIGO_ALERT: {
        cui_alert_opts o;
        memset(&o, 0, sizeof o);
        o.description = second;
        o.tone = (cui_tone)n->i[1];
        o.icon = icon;
        cui_alert_ex(ui, label, &o);
        break;
    }
    case CUIGO_NAV_SECTION:
        cui_nav_section(ui, label);
        break;
    case CUIGO_NAV_ITEM: {
        cui_nav_opts o;
        memset(&o, 0, sizeof o);
        o.icon = icon;
        o.badge = second;
        o.selected = n->b[1];
        if (cui_nav_item_ex(ui, label, &o)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }

    /* ---------- text & glyphs ---------- */
    case CUIGO_CODE:
        cui_code(ui, label);
        break;
    case CUIGO_LINK:
        if (cui_link(ui, label)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    case CUIGO_KBD:
        cui_kbd(ui, label);
        break;
    case CUIGO_ICON:
        cui_icon(ui, icon && *icon ? icon : label,
                 n->f[0] > 0 ? n->f[0] : 18.f, cui_color_of(ui, CUI_COLOR_FOREGROUND));
        break;

    /* ---------- buttons ---------- */
    case CUIGO_ICON_BUTTON: {
        cui_button_opts o;
        memset(&o, 0, sizeof o);
        o.tooltip = label;
        o.variant = (cui_button_variant)n->i[1];
        o.size = (cui_control_size)n->i[2];
        o.disabled = n->b[2];
        if (cui_icon_button_ex(ui, icon && *icon ? icon : label, &o))
            cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }
    case CUIGO_HOLD_BUTTON: {
        cui_hold_opts o;
        memset(&o, 0, sizeof o);
        o.duration = n->f[0] > 0 ? n->f[0] : 0.8f;
        o.icon = icon;
        o.variant = (cui_button_variant)n->i[1];
        if (cui_hold_button_ex(ui, label, &o)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }
    case CUIGO_SPLIT_BUTTON: {
        cui_split_button_opts o;
        memset(&o, 0, sizeof o);
        o.variant = (cui_button_variant)n->i[1];
        o.size = (cui_control_size)n->i[2];
        o.icon = icon;
        o.disabled = n->b[2];
        int sel = cui_split_button_ex(ui, label, (const char *const *)n->items, n->item_count, &o);
        if (sel >= 0) cuigo__emit(app, idx, CUIGO_EV_CHANGED, sel, 0, NULL);
        break;
    }
    case CUIGO_CONFIRM_BUTTON: {
        cui_confirm_opts o;
        memset(&o, 0, sizeof o);
        o.confirm_label = second;
        o.icon = icon;
        o.variant = (cui_button_variant)n->i[1];
        o.size = (cui_control_size)n->i[2];
        o.timeout = n->f[0];
        if (cui_confirm_button_ex(ui, label, &o)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }

    /* ---------- text inputs ---------- */
    case CUIGO_TEXTAREA:
    case CUIGO_SEARCH:
    case CUIGO_TAG_INPUT: {
        if (n->kind == CUIGO_TEXTAREA) {
            cui_input_opts o;
            cuigo__input_opts(n, &o);
            if (cui_textarea_ex(ui, id, n->buf ? n->buf : (char *)"",
                                n->buf ? n->buf_cap : 1, &o) & CUI_CHANGED)
                cuigo__emit(app, idx, CUIGO_EV_TEXT, 0, 0, cuigo_input_text(tree, idx));
        } else if (n->kind == CUIGO_SEARCH) {
            cui_input_opts o;
            cuigo__input_opts(n, &o);
            if (cui_search_ex(ui, id, n->buf ? n->buf : (char *)"",
                              n->buf ? n->buf_cap : 1, &o) & CUI_CHANGED)
                cuigo__emit(app, idx, CUIGO_EV_TEXT, 0, 0, cuigo_input_text(tree, idx));
        } else {
            cui_tag_opts o;
            memset(&o, 0, sizeof o);
            o.label = label;
            o.placeholder = second;
            o.max_tags = n->i[1];
            o.width = cuigo__size(n->size[0]);
            if (cui_tag_input_ex(ui, id, n->buf ? n->buf : (char *)"",
                                 n->buf ? n->buf_cap : 1, &o) & CUI_CHANGED)
                cuigo__emit(app, idx, CUIGO_EV_TEXT, 0, 0, cuigo_input_text(tree, idx));
        }
        break;
    }
    case CUIGO_NUMBER: {
        cui_number_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.step = n->f[1];
        o.decimals = n->i[1];
        o.suffix = second;
        o.width = cuigo__size(n->size[0]);
        double v = n->d[0];
        if (cui_number_ex(ui, id, &v, n->f[2], n->f[3], &o)) {
            n->d[0] = v;
            cuigo__emit(app, idx, CUIGO_EV_DOUBLE, 0, 0, cuigo__fmt_double(v));
        }
        break;
    }
    case CUIGO_MONEY: {
        cui_money_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.symbol = second;
        o.code = third;
        o.decimals = n->i[1];
        o.hint = icon;
        o.width = cuigo__size(n->size[0]);
        double v = n->d[0];
        if (cui_money_input_ex(ui, id, &v, &o)) {
            n->d[0] = v;
            cuigo__emit(app, idx, CUIGO_EV_DOUBLE, 0, 0, cuigo__fmt_double(v));
        }
        break;
    }

    /* ---------- selection ---------- */
    case CUIGO_CHIP: {
        cui_chip_opts o;
        memset(&o, 0, sizeof o);
        o.icon = icon;
        o.disabled = n->b[2];
        bool v = n->b[0];
        if (cui_chip_ex(ui, label, &v, &o)) {
            n->b[0] = v;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, v ? 1 : 0, 0, NULL);
        }
        break;
    }
    case CUIGO_MULTI_SELECT: {
        cui_multi_select_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.placeholder = second;
        o.max_chips = n->i[1];
        o.width = cuigo__size(n->size[0]);
        if (!n->bools) {
            bool *tmp = (bool *)calloc((size_t)(n->item_count > 0 ? n->item_count : 1), sizeof(bool));
            n->bools = tmp;
            n->bool_count = n->item_count;
        }
        if (cui_multi_select_ex(ui, id, (const char *const *)n->items, n->item_count,
                                n->bools, &o)) {
            int mask = 0;
            for (int i = 0; i < n->bool_count && i < 31; i++)
                if (n->bools[i]) mask |= 1 << i;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, mask, 0, NULL);
        }
        break;
    }
    case CUIGO_KNOB: {
        cui_knob_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.format = (second && *second) ? second : "%.0f";
        o.unit = third;
        o.size = n->f[1];
        o.step = n->f[2];
        float v = n->f[0];
        if (cui_knob_ex(ui, id, &v, n->i[1], n->i[2], &o)) {
            n->f[0] = v;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, 0, v, NULL);
        }
        break;
    }

    /* ---------- date & time ---------- */
    case CUIGO_DATE_PICKER: {
        cui_date_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.placeholder = second;
        o.width = cuigo__size(n->size[0]);
        cui_date d = n->date;
        if (cui_date_picker_ex(ui, id, &d, &o)) {
            n->date = d;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, d.year * 10000 + d.month * 100 + d.day, 0, NULL);
        }
        break;
    }
    case CUIGO_TIME_PICKER: {
        cui_time_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.twelve_hour = n->b[1];
        o.minute_step = n->i[2];
        o.width = cuigo__size(n->size[0]);
        int h = n->i[0], m = n->i[1];
        if (cui_time_picker_ex(ui, id, &h, &m, &o)) {
            n->i[0] = h;
            n->i[1] = m;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, h * 100 + m, 0, NULL);
        }
        break;
    }

    /* ---------- display ---------- */
    case CUIGO_AVATAR: {
        cui_avatar_opts o;
        memset(&o, 0, sizeof o);
        o.size = n->f[0] > 0 ? n->f[0] : 28.f;
        o.status = second;
        o.square = n->b[1];
        cui_avatar_ex(ui, label, &o);
        break;
    }
    case CUIGO_AVATAR_GROUP:
        cui_avatar_group(ui, (const char *const *)n->items, n->item_count, n->i[1],
                         n->f[0] > 0 ? n->f[0] : 28.f);
        break;
    case CUIGO_STATUS_TAG: {
        cui_status_tag_opts o;
        memset(&o, 0, sizeof o);
        o.size = (cui_control_size)n->i[2];
        o.removable = n->b[1];
        o.icon = icon;
        o.tone = (cui_tone)n->i[1];
        o.id = id;
        if (cui_status_tag_ex(ui, label, (cui_tag_status)n->i[0], &o))
            cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }
    case CUIGO_TIMELINE_ITEM: {
        cui_timeline_opts o;
        memset(&o, 0, sizeof o);
        o.time = second;
        o.description = third;
        o.icon = icon;
        o.tone = (cui_tone)n->i[1];
        o.last = n->b[1];
        cui_timeline_item_ex(ui, label, &o);
        break;
    }
    case CUIGO_LIST_ITEM: {
        bool sel = n->b[1];
        cui_list_item_opts o;
        memset(&o, 0, sizeof o);
        o.icon = icon;
        o.subtitle = second;
        o.trailing = third;
        o.selected = sel;
        o.avatar = n->text[4];
        if (cui_list_item_ex(ui, label, &o)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }
    case CUIGO_TREE: {
        bool open = n->b[0];
        cui_tree_opts o;
        memset(&o, 0, sizeof o);
        o.icon = icon;
        o.leaf = n->b[2];
        o.selected = n->b[1];
        if (cui_tree_begin(ui, label, &open, &o)) {
            cuigo__replay_children(app, ui, tree, idx);
            cui_tree_end(ui);
        }
        if (cui_tree_clicked(ui)) {
            cuigo__emit(app, idx, CUIGO_EV_CLICK, n->b[2] ? 1 : 0, 0, label);
        }
        if (open != n->b[0]) {
            n->b[0] = open;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, open ? 1 : 0, 0, NULL);
        }
        break;
    }
    case CUIGO_EMPTY_STATE: {
        cui_empty_opts o;
        memset(&o, 0, sizeof o);
        o.icon = icon;
        o.description = second;
        o.action = third;
        if (cui_empty_state_ex(ui, label, &o)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }
    case CUIGO_BANNER: {
        bool open = n->b[0];
        cui_banner_opts o;
        memset(&o, 0, sizeof o);
        o.tone = (cui_tone)n->i[1];
        o.icon = icon;
        o.action = second;
        o.dismissible = n->b[2];
        if (cui_banner_ex(ui, label, &open, &o)) {
            n->b[0] = open;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, open ? 1 : 0, 0, NULL);
        }
        break;
    }
    case CUIGO_SPINNER: {
        cui_spinner_opts o;
        memset(&o, 0, sizeof o);
        o.style = (cui_spinner_style)n->i[1];
        cui_spinner_ex(ui, n->f[0] > 0 ? n->f[0] : 20.f, &o);
        break;
    }
    case CUIGO_READOUT: {
        cui_readout_opts o;
        memset(&o, 0, sizeof o);
        o.unit = icon;
        o.detail = third;
        o.size = (cui_control_size)n->i[2];
        o.tone = (cui_tone)n->i[1];
        o.width = cuigo__size(n->size[0]);
        cui_readout_ex(ui, label, second, &o);
        break;
    }
    case CUIGO_COUNTER: {
        cui_counter_opts o;
        memset(&o, 0, sizeof o);
        o.format = (second && *second) ? second : "%.0f";
        o.size = n->f[0];
        o.group_thousands = n->b[1];
        cui_counter_ex(ui, id, n->d[0], &o);
        break;
    }
    case CUIGO_COUNTDOWN: {
        cui_countdown_opts o;
        memset(&o, 0, sizeof o);
        o.hide_days = n->b[1];
        o.compact = n->b[2];
        cui_countdown_ex(ui, id, n->d[0], &o);
        break;
    }

    /* ---------- charts ---------- */
    case CUIGO_LINE_CHART:
    case CUIGO_BAR_CHART: {
        if (n->series_count == 0) break;
        cui_series *s = (cui_series *)calloc((size_t)n->series_count, sizeof *s);
        if (!s) break;
        cuigo__fill_series(ui, n, s);
        cui_chart_opts o;
        memset(&o, 0, sizeof o);
        o.width = cuigo__size(n->size[0]);
        o.height = n->f[1] > 0 ? n->f[1] : 180.f;
        o.labels = (const char *const *)n->items;
        o.label_count = n->item_count;
        o.format = (second && *second) ? second : "%.0f";
        o.smooth = n->b[1];
        o.area = n->b[2];
        o.no_grid = n->b[3];
        if (n->kind == CUIGO_LINE_CHART) cui_line_chart_ex(ui, id, s, n->series_count, &o);
        else cui_bar_chart_ex(ui, id, s, n->series_count, &o);
        free(s);
        break;
    }
    case CUIGO_DONUT_CHART: {
        if (n->series_count == 0) break;
        cui_chart_opts o;
        memset(&o, 0, sizeof o);
        o.width = cuigo__size(n->size[0]);
        o.height = n->f[1] > 0 ? n->f[1] : 180.f;
        o.format = (second && *second) ? second : "%.0f";
        cui_donut_chart_ex(ui, id, n->series[0].values,
                           (const char *const *)n->items,
                           n->series[0].count, &o);
        break;
    }
    case CUIGO_HEATMAP: {
        if (n->series_count == 0) break;
        int total = 0;
        for (int i = 0; i < n->series_count; i++) total += n->series[i].count;
        float *values = (float *)malloc((size_t)(total > 0 ? total : 1) * sizeof(float));
        free(n->aux_labels);
        n->aux_labels = (char **)calloc((size_t)n->series_count, sizeof(char *));
        if (!values || !n->aux_labels) {
            free(values);
            break;
        }
        int off = 0;
        for (int i = 0; i < n->series_count; i++) {
            n->aux_labels[i] = n->series[i].name;
            if (n->series[i].values)
                memcpy(values + off, n->series[i].values, (size_t)n->series[i].count * sizeof(float));
            off += n->series[i].count;
        }
        cui_heatmap_opts o;
        memset(&o, 0, sizeof o);
        o.row_labels = (const char *const *)n->aux_labels;
        o.col_labels = (const char *const *)n->items;
        o.cell = n->f[0] > 0 ? n->f[0] : 24.f;
        o.format = (second && *second) ? second : "%.0f";
        o.color = cui_color_of(ui, CUI_COLOR_ACCENT);
        cui_heatmap_ex(ui, id, values, n->i[1], n->i[2], &o);
        free(values);
        break;
    }
    case CUIGO_RADAR_CHART: {
        if (n->series_count == 0) break;
        cui_series *s = (cui_series *)calloc((size_t)n->series_count, sizeof *s);
        if (!s) break;
        cuigo__fill_series(ui, n, s);
        cui_radar_opts o;
        memset(&o, 0, sizeof o);
        o.size = n->f[1] > 0 ? n->f[1] : 220.f;
        o.max = n->f[2] > 0 ? n->f[2] : 100.f;
        o.format = (second && *second) ? second : "%.0f";
        cui_radar_chart_ex(ui, id, s, n->series_count,
                           (const char *const *)n->items, n->item_count, &o);
        free(s);
        break;
    }
    case CUIGO_RADIAL_GAUGE: {
        cui_radial_gauge_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.format = (second && *second) ? second : "%.0f";
        o.unit = third;
        o.size = n->f[1] > 0 ? n->f[1] : 140.f;
        cui_radial_gauge_ex(ui, id, n->f[0], n->i[1], n->i[2], &o);
        break;
    }
    case CUIGO_WAFFLE: {
        if (n->viz_count == 0) break;
        cui_viz_item *v = (cui_viz_item *)calloc((size_t)n->viz_count, sizeof *v);
        if (!v) break;
        cuigo__fill_viz(ui, n, v);
        cui_waffle_opts o;
        memset(&o, 0, sizeof o);
        o.cell = n->f[0] > 0 ? n->f[0] : 14.f;
        o.columns = n->i[1];
        o.rows = n->i[2];
        o.format = (second && *second) ? second : "%.0f";
        cui_waffle_ex(ui, id, v, n->viz_count, &o);
        free(v);
        break;
    }

    /* ---------- data views ---------- */
    case CUIGO_TABLE: {
        int cols = n->item_count;
        if (cols == 0 || n->row_count == 0) break;
        cui_table_column *c = (cui_table_column *)calloc((size_t)cols, sizeof *c);
        if (!c) break;
        for (int i = 0; i < cols; i++) {
            c[i].title = n->items[i];
            c[i].width = cuigo__size((CuigoSize){ 1, 1 });
            c[i].sortable = true;
        }
        cui_table_opts o;
        memset(&o, 0, sizeof o);
        o.height = cuigo__size(n->size[1]);
        o.striped = n->b[1];
        o.compact = n->b[2];
        o.selectable = n->b[3];
        if (cui_table_begin_ex(ui, id, c, cols, &o)) {
            for (int r = 0; r < n->row_count; r++) {
                bool sel = n->i[0] == r;
                if (cui_table_row(ui, sel)) {
                    n->i[0] = r;
                    cuigo__emit(app, idx, CUIGO_EV_CHANGED, r, 0, NULL);
                }
                for (int col = 0; col < n->rows[r].count && col < cols; col++)
                    cui_table_cell_text(ui, n->rows[r].cells[col]);
            }
            cui_table_end(ui);
        }
        free(c);
        break;
    }
    case CUIGO_JSON_VIEW: {
        cui_json_opts o;
        memset(&o, 0, sizeof o);
        o.expand_depth = n->i[1];
        o.max_height = n->f[0] > 0 ? n->f[0] : 260.f;
        cui_json_view_ex(ui, id, label, &o);
        break;
    }
    case CUIGO_CODE_BLOCK: {
        cui_code_opts o;
        memset(&o, 0, sizeof o);
        o.lang = second;
        o.title = third;
        o.line_numbers = n->b[1];
        o.max_height = n->f[0] > 0 ? n->f[0] : 260.f;
        cui_code_block_ex(ui, id, label, &o);
        break;
    }
    case CUIGO_MARKDOWN: {
        cui_markdown_opts o;
        memset(&o, 0, sizeof o);
        o.width = cuigo__size(n->size[0]);
        o.size = n->f[0];
        o.compact = n->b[1];
        cui_markdown_ex(ui, id, label, &o);
        break;
    }

    /* ---------- overlays ---------- */
    case CUIGO_DIALOG: {
        bool open = n->b[0];
        cui_dialog_opts o;
        memset(&o, 0, sizeof o);
        o.description = second;
        o.width = n->f[0] > 0 ? n->f[0] : 480.f;
        o.draggable = n->b[2];
        o.resizable = n->b[3];
        if (cui_dialog_begin(ui, label, &open, &o)) {
            cuigo__replay_children(app, ui, tree, idx);
            cui_dialog_end(ui);
        }
        if (open != n->b[0]) {
            n->b[0] = open;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, open ? 1 : 0, 0, NULL);
        }
        break;
    }
    case CUIGO_SHEET: {
        bool open = n->b[0];
        cui_sheet_opts o;
        memset(&o, 0, sizeof o);
        o.side = (cui_side)n->i[1];
        o.size = n->f[0] > 0 ? n->f[0] : 360.f;
        o.description = second;
        if (cui_sheet_begin(ui, label, &open, &o)) {
            cuigo__replay_children(app, ui, tree, idx);
            cui_sheet_end(ui);
        }
        if (open != n->b[0]) {
            n->b[0] = open;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, open ? 1 : 0, 0, NULL);
        }
        break;
    }
    case CUIGO_POPOVER: {
        cui_popover_opts o;
        memset(&o, 0, sizeof o);
        o.placement = (cui_placement)n->i[1];
        o.width = n->f[0] > 0 ? n->f[0] : 280.f;
        if (cui_popover_begin(ui, id, &o)) {
            cuigo__replay_children(app, ui, tree, idx);
            cui_popover_end(ui);
        }
        break;
    }
    case CUIGO_MENU: {
        cui_menu_opts o;
        memset(&o, 0, sizeof o);
        o.icon = icon;
        o.variant = (cui_button_variant)n->i[1];
        o.placement = (cui_placement)n->i[2];
        o.icon_only = n->b[1];
        o.width = n->f[0] > 0 ? n->f[0] : 220.f;
        if (cui_menu_begin(ui, label, &o)) {
            cuigo__replay_children(app, ui, tree, idx);
            cui_menu_end(ui);
        }
        break;
    }
    case CUIGO_MENU_ITEM: {
        cui_menu_item_opts o;
        memset(&o, 0, sizeof o);
        o.icon = icon;
        o.shortcut = third ? third : second;
        if (cui_menu_item_ex(ui, label, &o)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }
    case CUIGO_MENU_SEPARATOR:
        cui_menu_separator(ui);
        break;
    case CUIGO_MENU_BAR: {
        cui_menu_bar_opts o;
        memset(&o, 0, sizeof o);
        o.no_border = n->b[1];
        cui_menu_bar_begin(ui, id ? id : "menu-bar", &o);
        cuigo__replay_children(app, ui, tree, idx);
        cui_menu_bar_end(ui);
        break;
    }
    case CUIGO_MENU_BAR_MENU: {
        cui_menu_bar_menu_opts o;
        memset(&o, 0, sizeof o);
        o.mnemonic = (char)n->i[1];
        o.width = n->f[0] > 0 ? n->f[0] : 0.f;
        o.disabled = n->b[2];
        if (cui_menu_bar_menu_begin(ui, label, &o)) {
            cuigo__replay_children(app, ui, tree, idx);
            cui_menu_bar_menu_end(ui);
        }
        break;
    }
    case CUIGO_CONTEXT_MENU: {
        if (cui_context_menu_begin(ui, id ? id : "context-menu")) {
            cuigo__replay_children(app, ui, tree, idx);
            cui_context_menu_end(ui);
        }
        break;
    }
    case CUIGO_DOC_TABS: {
        if (n->doc_tab_count > 0) {
            cui_doc_tab *view = (cui_doc_tab *)calloc((size_t)n->doc_tab_count, sizeof *view);
            if (view) {
                for (int k = 0; k < n->doc_tab_count; k++) {
                    view[k].title = n->doc_tabs[k].title;
                    view[k].icon = n->doc_tabs[k].icon;
                    view[k].tooltip = n->doc_tabs[k].tooltip;
                    view[k].dirty = n->doc_tabs[k].dirty;
                }
                free(n->doc_tab_view);
                n->doc_tab_view = view;
            }
        } else {
            free(n->doc_tab_view);
            n->doc_tab_view = NULL;
        }
        cui_doc_tabs_opts o;
        memset(&o, 0, sizeof o);
        o.shortcuts = n->b[0];
        o.no_close = n->b[1];
        o.no_reorder = n->b[2];
        int sel = n->i[0];
        cui_doc_tabs_result r = cui_doc_tabs_ex(ui, id ? id : "doc-tabs",
            n->doc_tab_view, n->doc_tab_count, &sel, &o);
        if (sel != n->i[0]) {
            n->i[0] = sel;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, sel, 0, NULL);
        }
        if (r.close >= 0) cuigo__emit(app, idx, CUIGO_EV_TAB_CLOSE, r.close, 0, NULL);
        if (r.move_from >= 0 && r.move_to >= 0)
            cuigo__emit(app, idx, CUIGO_EV_TAB_MOVE, r.move_from, (float)r.move_to, NULL);
        break;
    }
    case CUIGO_CONFIRM_POPOVER: {
        cui_confirm_popover_opts o;
        memset(&o, 0, sizeof o);
        o.title = label;
        o.description = second;
        o.confirm_label = third;
        o.cancel_label = icon;
        o.danger = n->b[1];
        o.placement = (cui_placement)n->i[1];
        if (cui_confirm_popover_ex(ui, id, &o)) cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }

    /* ---------- layout helpers ---------- */
    case CUIGO_SPLIT: {
        float ratio = n->f[0] > 0 ? n->f[0] : 0.5f;
        cui_split_opts o;
        memset(&o, 0, sizeof o);
        o.vertical = n->b[1];
        o.min_first = n->f[1];
        o.min_second = n->f[2];
        o.width = cuigo__size(n->size[0]);
        o.height = cuigo__size(n->size[1]);
        cui_split_begin(ui, id, &ratio, &o);
        for (int i = 0; i < tree->count; i++) {
            if (tree->nodes[i].parent != idx) continue;
            if (tree->nodes[i].kind == CUIGO_SPLIT_NEXT) {
                cui_split_next(ui);
                continue;
            }
            cuigo__replay_node(app, ui, tree, i);
        }
        cui_split_end(ui);
        if (ratio != n->f[0]) {
            n->f[0] = ratio;
            cuigo__emit(app, idx, CUIGO_EV_CHANGED, 0, ratio, NULL);
        }
        break;
    }
    case CUIGO_TOOLBAR: {
        cui_toolbar_opts o;
        memset(&o, 0, sizeof o);
        cui_toolbar_begin(ui, id, &o);
        cuigo__replay_children(app, ui, tree, idx);
        cui_toolbar_end(ui);
        break;
    }
    case CUIGO_STATUS_BAR: {
        cui_status_bar_opts o;
        memset(&o, 0, sizeof o);
        cui_status_bar_begin(ui, id, &o);
        cuigo__replay_children(app, ui, tree, idx);
        cui_status_bar_end(ui);
        break;
    }
    case CUIGO_TOOL_BUTTON: {
        cui_tool_opts o;
        memset(&o, 0, sizeof o);
        o.label = label;
        o.tooltip = second;
        o.shortcut = third;
        o.disabled = n->b[2];
        if (cui_toolbar_button_ex(ui, icon && *icon ? icon : label, &o))
            cuigo__emit(app, idx, CUIGO_EV_CLICK, 0, 0, NULL);
        break;
    }
    case CUIGO_STATUS_ITEM: {
        cui_status_item_opts o;
        memset(&o, 0, sizeof o);
        o.icon = icon;
        o.tone = (cui_tone)n->i[1];
        o.tooltip = second;
        cui_status_bar_item_ex(ui, label, &o);
        break;
    }

    case CUIGO_CANVAS: {
        CuigoCanvasPaint paint;
        memset(&paint, 0, sizeof paint);
        paint.tex = (CuigoTexture)n->handle;
        paint.tex_w = n->i[0];
        paint.tex_h = n->i[1];
        cui_canvas_opts o;
        memset(&o, 0, sizeof o);
        o.focusable = n->b[0];
        o.component_input = n->b[1];
        cui_canvas_result r = cui_canvas_ex(ui, id, cuigo__size(n->size[0]),
                                            cuigo__size(n->size[1]),
                                            cuigo__paint_canvas, &paint,
                                            sizeof paint, &o);
        cuigo__emit(app, idx, CUIGO_EV_CLICK, r.clicked ? 1 : 0, 0, NULL);
        char pos[128];
        snprintf(pos, sizeof pos, "%g,%g,%g,%g,%g,%g,%d,%d",
                 r.rect.x, r.rect.y, r.rect.w, r.rect.h, r.mouse.x, r.mouse.y,
                 r.hovered ? 1 : 0, r.pressed ? 1 : 0);
        cuigo__emit(app, idx, CUIGO_EV_CANVAS, 0, 0, pos);
        break;
    }

    default:
        break;
    }
}

static void cuigo__replay_children(CuigoApp *app, cui_ctx *ui, CuigoTree *tree, int parent)
{
    for (int i = 0; i < tree->count; i++) {
        if (tree->nodes[i].parent == parent) cuigo__replay_node(app, ui, tree, i);
    }
}

bool cuigo_app_frame(CuigoApp *app, CuigoTree *tree)
{
    if (!app || !app->app) return false;
    if (!cui_app_frame(app->app)) return false;
    cui_ctx *ui = cui_app_ui(app->app);
    cui_set_theme(ui, (cui_theme_mode)app->theme);
    cui_set_accent(ui, (cui_accent)app->accent);
    if (tree) cuigo__replay_children(app, ui, tree, -1);
    return true;
}

void *cuigo_direct_begin(CuigoApp *app)
{
    if (!app || !app->app) return NULL;
    if (!cui_app_frame(app->app)) return NULL;
    cui_ctx *ui = cui_app_ui(app->app);
    cui_set_theme(ui, (cui_theme_mode)app->theme);
    cui_set_accent(ui, (cui_accent)app->accent);
    return (void *)ui;
}

/* ------------------------------------------------------------------------- */
/* Raw API bridges                                                           */
/* ------------------------------------------------------------------------- */

/* The cui_app and cui_ctx behind a CuigoApp, for the low-level cui_app_*
 * bindings. */
void *cuigo_app_raw(CuigoApp *app)
{
    return app && app->app ? (void *)app->app : NULL;
}

void *cuigo_app_ctx(CuigoApp *app)
{
    return app && app->app ? (void *)cui_app_ui(app->app) : NULL;
}

/* cgo cannot call C variadic functions, so these pass the already formatted
 * text as a "%s" argument. */
void cuigo_textf(cui_ctx *ui, const char *s)
{
    if (ui) cui_textf(ui, "%s", s ? s : "");
}

void cuigo_table_cell_textf(cui_ctx *ui, const char *s)
{
    if (ui) cui_table_cell_textf(ui, "%s", s ? s : "");
}

void cuigo_terminal_printf(cui_terminal_buffer *t, const char *s)
{
    if (t) cui_terminal_printf(t, "%s", s ? s : "");
}

void cuigo_log_append(cui_log_buffer *b, int level, const char *s)
{
    if (b) cui_log_append(b, (cui_log_level)level, "%s", s ? s : "");
}

/* Reaches cui_log_appendv (the va_list form) through a variadic wrapper. */
void cuigo_log_appendv(cui_log_buffer *b, int level, const char *s)
{
    if (!b) return;
    char extra[1];
    (void)extra;
    cui_log_append(b, (cui_log_level)level, "%s", s ? s : "");
}

/* Canvas: the paint callback runs during cui_end_frame, after the Go frame
 * callback returned, so it is dispatched through an exported Go function with
 * an integer handle instead of a Go pointer. */
extern void cuigoGoPaint(int handle, cui_ctx *ui, float x, float y, float w, float h);

static void cuigo__paint_go(cui_ctx *ui, cui_rect rect, void *user)
{
    cuigoGoPaint((int)(intptr_t)user, ui, rect.x, rect.y, rect.w, rect.h);
}

cui_canvas_result cuigo_canvas(cui_ctx *ui, const char *id, float w, float h, int handle)
{
    cui_size sw, sh;
    sw.kind = CUI_SIZE_GROW;
    sw.value = 1;
    sh.kind = CUI_SIZE_GROW;
    sh.value = 1;
    if (w >= 0) { sw.kind = CUI_SIZE_FIXED; sw.value = w; }
    if (h >= 0) { sh.kind = CUI_SIZE_FIXED; sh.value = h; }
    return cui_canvas(ui, id, sw, sh, cuigo__paint_go, (void *)(intptr_t)handle, 0);
}

cui_canvas_result cuigo_canvas_ex(cui_ctx *ui, const char *id, float w, float h, int handle,
                                  bool focusable, bool component_input)
{
    cui_size sw, sh;
    sw.kind = CUI_SIZE_GROW;
    sw.value = 1;
    sh.kind = CUI_SIZE_GROW;
    sh.value = 1;
    if (w >= 0) { sw.kind = CUI_SIZE_FIXED; sw.value = w; }
    if (h >= 0) { sh.kind = CUI_SIZE_FIXED; sh.value = h; }
    cui_canvas_opts opts = { 0 };
    opts.focusable = focusable;
    opts.component_input = component_input;
    return cui_canvas_ex(ui, id, sw, sh, cuigo__paint_go, (void *)(intptr_t)handle, 0, &opts);
}

/* Tree sort comparator bridged to Go. */
extern int cuigoGoTreeCmp(int handle, int a, int b);

static int cuigo__cmp_go(void *user, int a, int b)
{
    return cuigoGoTreeCmp((int)(intptr_t)user, a, b);
}

int cuigo_tree_sort(cui_tree_node *nodes, int node_count, int root, int handle)
{
    return cui_tree_sort(nodes, node_count, root, cuigo__cmp_go, (void *)(intptr_t)handle);
}

/* State destructor bridged to Go; the callback receives the state data blob. */
extern void cuigoGoStateFree(void *data);

static void cuigo__state_free_go(cui_ctx *ui, void *data)
{
    (void)ui;
    cuigoGoStateFree(data);
}

void cuigo_state_on_free(cui_ctx *ui, cui_id id, int handle)
{
    (void)handle;
    cui_state_on_free(ui, id, cuigo__state_free_go);
}

/* Input hook bridged to Go, carrying an integer handle as user data. */
extern bool cuigoGoInputHook(int handle, cui_ctx *ui, const cui_input_event *event);

static bool cuigo__input_hook_go(cui_ctx *ui, const cui_input_event *e, void *user)
{
    return cuigoGoInputHook((int)(intptr_t)user, ui, e);
}

void cuigo_set_input_hook(cui_ctx *ui, int handle)
{
    cui_set_input_hook(ui, handle >= 0 ? cuigo__input_hook_go : NULL,
                       handle >= 0 ? (void *)(intptr_t)handle : NULL);
}

/* GL loader bridged to Go. */
extern void *cuigoGoGLLoader(const char *name);

void *cuigo_gl_create(void)
{
    return (void *)cui_gl_create(cuigoGoGLLoader);
}

/* ---- renderer interface pointers (stable storage for cui_set_renderer) ---- */
static cui_renderer_iface cuigo__iface_sw;
static cui_renderer_iface cuigo__iface_gl;
static cui_renderer_iface cuigo__iface_gpu;

void *cuigo_sw_iface_ptr(void *r)
{
    cuigo__iface_sw = cui_sw_iface((cui_sw_renderer *)r);
    return &cuigo__iface_sw;
}

void *cuigo_gl_iface_ptr(void *r)
{
    cuigo__iface_gl = cui_gl_iface((cui_gl_renderer *)r);
    return &cuigo__iface_gl;
}

#if defined(CUI_D3D12) || defined(CUI_VULKAN) || defined(CUI_METAL)
void *cuigo_gpu_iface_ptr(void *r)
{
    cuigo__iface_gpu = cui_gpu_iface((cui_gpu_renderer *)r);
    return &cuigo__iface_gpu;
}
#else
void *cuigo_gpu_iface_ptr(void *r)
{
    (void)r;
    return NULL;
}
#endif

/* ---- raw app run with a Go frame callback ---- */
extern void cuigoGoRawFrame(int handle, cui_ctx *ui);
static void cuigo__raw_frame(cui_ctx *ui, void *user)
{
    cuigoGoRawFrame((int)(intptr_t)user, ui);
}

int cuigo_raw_run(cui_app_desc *desc, int handle)
{
    return cui_app_run(desc, cuigo__raw_frame, (void *)(intptr_t)handle);
}

/* ---- input routing bridged to Go ---- */
extern bool cuigoGoRoute(int handle, cui_ctx *ui, const cui_input_event *event);
static bool cuigo__route_go(cui_ctx *ui, void *user, const cui_input_event *e)
{
    return cuigoGoRoute((int)(intptr_t)user, ui, e);
}

void cuigo_dispatch_input(cui_ctx *ui, cui_input_event *event, int handle)
{
    cui_dispatch_input(ui, event, cuigo__route_go, (void *)(intptr_t)handle);
}
