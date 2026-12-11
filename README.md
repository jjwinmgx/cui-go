# cuigo

> **本项目由 [WorkBuddy](https://www.workbuddy.cn) 生成（Generated with WorkBuddy）。**
> 仓库中的 Go 绑定、C shim、示例代码、文档与截图主要由 WorkBuddy 生成；底层 GUI
> 能力来自 [yappologistic/CUI](https://github.com/yappologistic/CUI)（MIT 许可）。
> 本仓库自身代码采用 [MIT 许可](LICENSE)，第三方组件的版权归属与完整许可文本见
> [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

把 [yappologistic/CUI](https://github.com/yappologistic/CUI) 改造成 Go 可用库的实验实现。

CUI 是 C99 即时模式 GUI 库，但它的公开 API 大量使用宏和复合字面量，cgo 无法直接调用。本模块的办法是：

1. Go 每帧构建一棵轻量 UI 描述树；
2. C shim（`shim.c`）遍历这棵树，用**原始 CUI 宏**回放布局与组件；
3. 按钮点击、数值变化、文本输入等事件通过 cgo 回调同步送回 Go 闭包。

因此 Go 侧仍然可以写出接近即时模式的代码，而不需要维护控件树。

## 快速开始

```go
package main

import (
	"strconv"

	"github.com/jjwinmgx/cui-go"
)

func main() {
	app, err := cuigo.New(cuigo.Config{
		Title:  "我的 CUI 应用",
		Width:  900,
		Height: 600,
	})
	if err != nil {
		panic(err)
	}

	count := 0
	app.Run(func(ui *cuigo.UI) {
		ui.Column(func() {
			ui.Heading("你好，CUI + Go", 2)
			ui.Text("点击按钮，回调会直接改 Go 变量。")
			ui.Button("点击次数：" + strconv.Itoa(count),
				cuigo.Variant(cuigo.ButtonPrimary),
				cuigo.OnClick(func() { count++ }))
		}, cuigo.Width(cuigo.Fill()), cuigo.Height(cuigo.Fill()), cuigo.Pad(32), cuigo.Gap(12))
	})
}
```

`App.Run` 会把当前 goroutine 锁到固定 OS 线程（macOS AppKit 要求事件循环在主线程；锁线程对 Linux/Windows 同样安全），请从主 goroutine 调用。`New` 同样会锁线程；但如果程序在调用 `New` **之前**就启动了 goroutine，Go 调度器可能已把 main goroutine 迁走，此时请在 `main()` 第一行自己加 `runtime.LockOSThread()`，否则 AppKit 会以「setting the main menu on a non-main thread」终止进程。

CUI 默认是**事件驱动**的：没有输入事件也没有动画时，帧循环会休眠。若界面内容来自后台 goroutine（网络流、视频、远程桌面位图），必须主动让帧继续跑：用 `Config.Continuous: true` 始终按刷新率绘制，或在帧回调里调用 `app.RequestRedraw()` 按需续帧。`Texture.Update` 会附带请求一次重绘，但仅靠它不足以唤醒一个已经休眠的事件循环。

## 运行示例

```sh
cd cui-go
go build ./...
go run ./examples/workbench
```

也可以用环境变量直接进入某个页面或主题：

```sh
CUI_GO_PAGE=1 go run ./examples/workbench
CUI_GO_THEME=dark go run ./examples/workbench
```

截图：

```sh
CUI_GO_PAGE=0 CUI_SCREENSHOT=out.png CUI_SCREENSHOT_FRAMES=70 \
  go run ./examples/workbench
```

截图结果见 `screenshots/`，分主题示例的截图在 `screenshots/examples/`。

## 示例清单

| 示例 | 覆盖内容 |
| --- | --- |
| `examples/workbench` | 综合工作台：导航、指标、组件、数据、设置、主题切换（原有示例） |
| `examples/basics` | 文本样式、行内代码、快捷键、链接、图标、各类按钮、头像、徽章、状态标签、时间线、列表、空状态、Spinner |
| `examples/layout` | Row / Column / Box / Card / Scroll / Split 可拖拽分栏 / Toolbar / StatusBar |
| `examples/forms` | Input / Textarea / Search / Number / Money / TagInput / Slider / Knob / Checkbox / Switch / Chip / MultiSelect / Select / Segmented / Tabs / Rating / DatePicker / TimePicker |
| `examples/data` | 表格、进度条、Metric、Readout、Counter、Countdown、CodeBlock、JsonView、Markdown、Tree、Banner |
| `examples/charts` | 折线图、柱状图、圆环图、热力图、雷达图、径向仪表、Waffle 图 |
| `examples/overlays` | Dialog、Sheet、Popover、Menu、MenuItem、ConfirmPopover、SplitButton、ConfirmButton、Toast、Alert |
| `examples/themes` | 明暗主题、8 种强调色、9 种语义色徽章与进度条 |
| `examples/canvastest` | Canvas + Texture：创建 RGBA 纹理并绘制到画布（内嵌画面的最小示例） |
| `examples/allwidgets` | 控件总览：13 个分类、256 个示例，覆盖 `RunDirect` 绑定的全部 194 个 CUI 控件 |
| `examples/macshell` | macOS 风格的 Windows 桌面壳：菜单栏、自绘 Dock（悬停放大/启动弹跳）、真实文件桌面、启动台（开始菜单应用）、聚焦搜索、访达文件浏览器；`macshell.exe` 为 Win11 x64 产物 |

运行任意一个：

```sh
go run ./examples/charts
go run ./examples/forms
go run ./examples/allwidgets
```

控件总览可用环境变量直接定位到某个分类或控件：

```sh
CUI_GO_CAT=2 go run ./examples/allwidgets       # 第 3 个分类（文本输入）
CUI_GO_DEMO=ratio_slider go run ./examples/allwidgets
```

图表示例可用 `CUI_CHART_ONLY=heat` 单独隔离某个图表（取值 `line|bar|donut|radar|heat|gauge|waffle`）。

## 已实现的 Go API

两套 API 共用同一个 `App`：

- `App.Run(func(*UI))`：保留式构建器，控件以 Go 方法参数和 `Option` 暴露颜色、变体、尺寸等选项；适合常规页面。
- `App.RunDirect(func(*Ctx))`：直接 cgo 绑定，**逐一覆盖 CUI 头文件里的全部 194 个控件入口**（`cui_*_ex`），参数为位置式，返回值与回写结构均映射为 Go 类型；适合需要完整控件面的工具与总览。

两套 API 之外，`cui.h` 里 **576 个 `CUI_API` 函数全部有 Go 绑定**（559 个直接 cgo 调用 + 17 个经 `shim.c` 转发，后者是 C 变参或回调入口，cgo 无法直接调用）。覆盖情况可用下面的脚本复核：

`Ctx` 还提供 `ColumnFill` / `RowFill` / `BoxFill`、`DockspaceHeight`、`LogViewFill`、`TerminalFill` 等尺寸辅助方法；`Texture.Handle` 可把纹理交给 `Image`、`ImageViewerEx`、`Cropper` 等直接 API 控件。

容器：`Row`、`Column`、`Box`、`Card`、`Scroll`、`Grid`（`Grid(列数, ...)`，或 `Box` 配 `WithDirection(DirectionGrid)` + `Columns(n)` + `MinColumnWidth(w)`）、`Split`、`Toolbar`、`StatusBar`、`MenuBar`、`MenuBarMenu`、`ContextMenu`、`Spacer`、`Gap`、`Separator`。

文本：`Text`、`Heading`、`Label`、`Secondary`、`Muted`、`Code`、`Link`、`Kbd`、`Icon`。

按钮：`Button`、`IconButton`、`HoldButton`、`SplitButton`、`ConfirmButton`、`ToolButton`、`NavItem`。

输入：`Input`、`Textarea`、`Search`、`Number`、`Money`、`TagInput`、`Slider`、`Knob`。

选择：`Checkbox`、`Switch`、`Chip`、`MultiSelect`、`Select`、`Segmented`、`Tabs`、`Rating`、`DatePicker`、`TimePicker`。

展示：`Progress`、`Badge`、`Metric`、`Readout`、`Counter`、`Countdown`、`Avatar`、`AvatarGroup`、`StatusTag`、`TimelineItem`、`ListItem`、`Tree`、`EmptyState`、`Banner`、`Spinner`、`Toast`、`Alert`、`NavSection`。

图表：`LineChart`、`BarChart`、`DonutChart`、`Heatmap`、`RadarChart`、`RadialGauge`、`Waffle`。

自绘与输入：`Canvas`、`App.NewTexture`、`Texture.Update`、`Texture.Destroy`、`App.SetInputHandler`、`App.MousePos`、`App.RequestFocus`、`App.HasInput`。`Canvas` 把 RGBA 纹理画进一块可交互区域；`SetInputHandler` 提供原始键鼠/文本事件，返回 `true` 可阻止 CUI 默认处理（用于实现内嵌远程桌面等组件输入）。纹理的创建、更新与销毁应在 UI 线程（事件循环所在 goroutine）进行。

数据：`Table`、`JsonView`、`CodeBlock`、`Markdown`。

浮层：`Dialog`、`Sheet`、`Popover`、`Menu`、`MenuItem`、`MenuSeparator`、`ConfirmPopover`。

标签：`DocTabs`（带关闭按钮、中键关闭、拖动排序、Ctrl+W），配合 `DocTab`、`OnTabClose`、`OnTabMove`、`TabShortcuts` 使用。

状态绑定：`Checkbox`/`Switch`/`Chip`/`Banner`/`Tree`/`Dialog`/`Sheet` 绑定 `*bool`，`Input`/`Textarea`/`Search`/`TagInput` 绑定 `*string`，`Slider`/`Knob`/`Split` 绑定 `*float32`，`Number`/`Money` 绑定 `*float64`，`Select`/`Segmented`/`Tabs`/`Rating`/`SplitButton` 绑定 `*int`，`DatePicker` 绑定 `*Date`，`TimePicker` 绑定时分两个 `*int`，`MultiSelect` 绑定 `[]bool`。事件由 `OnClick`、`OnChange`、`OnText` 回调处理，回调在 CUI 回放该组件时同步触发。

样式通过 `Option` 传入，例如 `cuigo.Pad(16)`、`cuigo.Gap(12)`、`cuigo.Width(cuigo.Fill())`、`cuigo.Variant(cuigo.ButtonPrimary)`、`cuigo.WithTone(cuigo.ToneSuccess)`、`cuigo.Password(true)`、`cuigo.Leaf(true)`、`cuigo.OnClick(fn)`。

### 底层 API（576/576）

除控件外，下面这些 CUI 能力也已绑定，按用途分组：

| 领域 | 代表 API |
| --- | --- |
| 应用与窗口 | `App.SetTitle`/`SetSize`/`SetPosition`/`Minimize`/`Maximize`/`Restore`/`WindowState`/`Size`/`Placement`/`FollowSystemTheme`/`IsSoftware`/`Backend`/`NativeWindow`/`Screenshot`/`FileDialog`/`UICtx`；`RawApp` + `NewRawApp`/`Frame`/`Destroy`、`RunRawApp`；包级 `OpenURL` |
| 上下文与帧 | `Offscreen`（`cui_create`/`cui_destroy`）、`BeginFrame`/`EndFrame`/`DrawData`、`SetRenderer`/`SetPlatform`、`FrameCount`/`FrameAlloc`/`FrameStrdup`、`State`/`StateOnFree`、`SetViewport`、`ThemeHandle` |
| 输入注入与查询 | `InjectKey`/`InjectMouseMove`/`InjectMouseButton`/`InjectScroll`/`InjectText`/`InjectTouch*`/`InjectFileDrop`/`InjectFileHover`/`InjectFocus`；`KeyDown`/`KeyPressed`/`KeyActionDown`/`KeyMods`/`MouseDown`/`MouseClicked`/`Touch*`/`InputRepeated`；`SetInputHook`、`DispatchInput` |
| 文本与字体 | `MeasureText`、`Textf`、`TableCellTextf`、`LoadFontFile`/`LoadFontMemory`/`LoadEmojiFont*`/`SetFontRole`/`AddFontFallback`、`Strings`/`SetStrings`（`NewStringTable`）、`MarkdownApplyTask` |
| 图像与剪贴板 | `CreateImage`/`LoadImage`/`UpdateImage`/`DestroyImage`、`Clipboard`/`SetClipboard` |
| 绘制与离屏 | `Ctx.Canvas`/`CanvasEx`（Go 绘制回调）、`SoftRenderer`（`cui_sw_*`）、`GLRenderer`（`cui_gl_*`）、`GPURenderer`（`cui_gpu_*`，需 `-tags cui_gpu`）、`WritePNG`、`ListDir` |
| 数据工具 | `Alpha`/`Mix`/`OKLCH`/`AccentName`/`GradientAt`/`CurveAt`、`Today`/`DateToDays`/`DateFromDays`、`DiffCompute`/`DiffWords`、`RegexSearch`、`URLParams`/`URLSetParams`、`QueryMatch`/`QueryText`/`QueryOpName`、`CronNext`、`SortFlameSpans`/`SortTraceSpans`/`TreeSort`/`TreeMove`、`VoiceResample`、`KeyName`/`PathHasExtension`/`HTTPMethodName`/`HTTPReason` |
| 日志与终端 | `LogBuffer.Appendf`/`Appendvf`、`TerminalBuffer.Printf` |

离屏渲染示例（无需窗口，可直接产出 PNG）：

```go
o := cuigo.NewOffscreen(cuigo.ThemeLight, cuigo.AccentBlue)
defer o.Destroy()
sr := cuigo.NewSoftRenderer()
defer sr.Destroy()
o.SetRenderer(sr.Iface())

o.BeginFrame(1.0 / 60)
c := o.Ctx()
c.Heading("离屏渲染", 2)
c.Canvas("spark", 240, 80, func(cc *cuigo.Ctx, r cuigo.Rect) {
    // 只在绘制调用里画，不要构造控件
})
o.EndFrame()

px := make([]byte, 800*600*4)
sr.Render(o.DrawData(), px, 800, 600, 800*4, false)
cuigo.WritePNG("frame.png", px, 800, 600, 0)
```

## 中文支持

启动时会加载系统 CJK 字体作为内置 Latin 字体的 glyph fallback，并用 CUI 的 `cui_set_strings()` 本地化月份、星期和“今天”(`shim.c` 中统一处理，三个平台都生效)。`cui_darwin.m` / `cui_other.c` 中还保留了 CUI 工作台 Demo 的少量日期格式与命令面板汉化补丁。

自动探测的字体顺序：

- macOS：PingFang → Hiragino Sans GB → STHeiti → Arial Unicode
- Windows：`C:\Windows\Fonts\msyh.ttc` → `msyhbd.ttc` → `simhei.ttf` → `simsun.ttc` → `simsunb.ttf`
- Linux：Noto Sans/Serif CJK → 文泉驿微米黑/正黑 → Droid Sans Fallback → AR PL UMing

自定义字体（任意平台，也可通过 `cuigo.Config.Font` 设置）：

```sh
CUIGO_FONT=/path/to/font.ttf go run ./examples/workbench
```

若找不到中文字体，stderr 会给出提示；内置字体仍可正常显示拉丁字符与图标。

## 构建要求

- Go 1.24+，启用 cgo（`CGO_ENABLED=1`，默认启用）。
- 三个平台共用 `cui.h` + `shim.c` + `shim.h`；后端源文件按构建标签自动选择：
  - macOS：`cui_darwin.m`（Objective-C + ARC），链接 Cocoa / QuartzCore / OpenGL。需要 Xcode Command Line Tools。
  - Linux：`cui_other.c`（普通 C99），链接 `-lX11 -ldl -lm -lpthread`。需要 `libx11-dev`（X11 头文件与库）；OpenGL 由运行时 `dlopen("libGL.so.1")` 加载，无硬链接依赖。
  - Windows：`cui_other.c`（普通 C99），链接 `-luser32 -lgdi32 -lcomdlg32 -lshell32 -lole32 -lopengl32 -limm32`。需要 MinGW-w64 的 gcc（例如 MSYS2 `mingw-w64-x86_64-gcc` 或 Homebrew `mingw-w64`）。

## 跨平台构建

在本机平台直接构建：

```sh
go build ./...
go run ./examples/workbench
```

从 macOS 交叉编译 Windows 版（需 `brew install mingw-w64`）：

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 \
  CC=x86_64-w64-mingw32-gcc \
  go build -o workbench.exe ./examples/workbench
```

> Windows 上 cgo 使用 MinGW-w64 而不是 MSVC。若不想显示控制台窗口，可加
> `-ldflags="-H windowsgui"`（调试阶段建议保留控制台，便于看字体/错误提示）。
>
> **单文件分发**：`cuigo.go` 的 `#cgo windows LDFLAGS` 已带 `-static`，会把
> MinGW 运行时（libgcc / winpthread）静态链接进 exe。产物只依赖 Windows 自带的
> UCRT 与系统 DLL，不再要求 `libwinpthread-1.dll`。无需再显式加
> `-extldflags=-static`（重复无害，但没必要）。若目标机仍报缺 DLL，见下方。

### 故障排查：libwinpthread-1.dll 丢失

在干净的 Windows Server 2019/2022 上启动时若报「无法启动此程序，因为计算机中
丢失 libwinpthread-1.dll」，说明用的是**旧版动态链接的 exe**。Win11 开发机常装过
Git / MSYS2 / MinGW，PATH 里恰好有这个 DLL，所以本机看不出问题；服务器没有。
根因是 MinGW-w64 采用 posix 线程模型，cgo 默认把 winpthread 作为动态库链接，
而它并不是 Windows 系统组件。

两种解法，任选其一：

1. **推荐：使用静态链接重新编译 exe**。从源码重编时确认
   `cuigo.go` 的 windows LDFLAGS 带 `-static`，或对旧代码显式传参：
   ```sh
   GOOS=windows GOARCH=amd64 CGO_ENABLED=1 \
     CC=x86_64-w64-mingw32-gcc \
     go build -ldflags="-H windowsgui -extldflags=-static" -o app.exe .
   ```
2. **应急：把 DLL 与 exe 放同一目录**。将 MinGW 工具链
   `.../x86_64-w64-mingw32/bin/libwinpthread-1.dll` 复制到目标机 exe 所在目录
   即可，无需重编；但分发时必须一起带上。本仓库按 `.gitignore` 约定不收录该 DLL。

用下面的命令检查导入表，应只剩 `KERNEL32 / USER32 / GDI32 / ADVAPI32 /
SHELL32 / ole32 / comdlg32 / IMM32 / OPENGL32` 和 `api-ms-win-crt-*` 这些系统 DLL：

```sh
x86_64-w64-mingw32-objdump -p app.exe | grep "DLL Name"
```

三个平台的后端源码选择由构建标签自动完成，无需手动改代码：
`cui_darwin.m` 带 `//go:build darwin`，`cui_other.c` 带 `//go:build !darwin`。

## 模块路径

本模块的路径是 `github.com/jjwinmgx/cui-go`，因此各示例中的：

```go
import "github.com/jjwinmgx/cui-go"
```

指向本模块根目录的 `package cuigo`：

1. `go.mod` 第一行 `module github.com/jjwinmgx/cui-go` 声明了模块路径。
2. Go 规定包的导入路径 = 模块路径 + 相对目录；模块根目录的相对目录是 `.`，
   所以根目录包的导入路径就是模块路径本身。
3. 根目录下的 `.go` 文件都声明 `package cuigo`（`cuigo.go`、`app.go`、`ui.go`、
   `options.go`、`event.go`、`canvas.go`），共同组成这个包。
4. 在本仓库内构建 `./examples/workbench` 时，Go 发现导入路径以当前模块路径开头，
   直接解析到磁盘上的仓库根目录，**不会访问网络**。
5. 外部使用者可 `go get github.com/jjwinmgx/cui-go`；`examples/workbench` 自身的
   导入路径是 `github.com/jjwinmgx/cui-go/examples/workbench`（`package main`）。

若要 fork 到自己的账号，同时改这两处即可：

```sh
go mod edit -module github.com/你的账号/cui-go
# 再把所有 import "github.com/jjwinmgx/cui-go" 改成新的模块路径
```

## 当前限制

- CUI 有 200+ 个组件，本绑定覆盖了其中常用的 60 余个；命令面板、代码编辑器、Dock 布局、节点编辑器、终端、Git 图表等复杂组件尚未绑定。
- 回调执行期间不要再调用同一个 `UI` 的构建方法；只修改你自己的 Go 状态。
- 事件循环应在主 goroutine 运行；不要从多个 goroutine 同时构建同一个 `UI`。
- 每个应用是单窗口的；多窗口需要为 `CuigoApp` 增加窗口管理。

扩展方式很简单：在 `shim.h` 的 `CuigoKind` 和 `cuigo.go` 的 `kind` 中各加一个枚举值，在 `shim.c` 的 `cuigo__replay_node()` 里加一个 CUI 宏分支，再在 `ui.go` 中加一个 Go 方法即可。

## 许可与来源

- **本仓库自身的 Go 绑定、C shim、示例与文档：MIT 许可**，见 [LICENSE](LICENSE)。
  这部分内容由 **WorkBuddy 生成**。
- **`cui.h`、`cui_darwin.m`、`cui_other.c`：来自
  [yappologistic/CUI](https://github.com/yappologistic/CUI) 1.5.0，MIT 许可**，
  版权归 The CUI authors。这三个 amalgamated 文件末尾已内嵌完整的 MIT 许可文本、
  stb 库（MIT / Public Domain 双许可）许可文本与 Unicode License V3 文本，
  分发时必须原样保留。
- 完整的第三方清单见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
- 本仓库**不收录编译产物**（`.exe` / `.dll` / `.syso` 等，见 `.gitignore`），
  也不捆绑任何 GPL 许可组件。
- 字体在运行时从系统探测加载，仓库不分发字体文件；`CUI`、`WorkBuddy` 名称仅用于
  说明来源，不构成任何官方背书或商标授权。

> AI生成
