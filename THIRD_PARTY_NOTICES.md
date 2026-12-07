# 第三方声明 / Third-Party Notices

本仓库由 **WorkBuddy 生成**（Generated with WorkBuddy）。本文件列出仓库内包含的
第三方代码与数据的版权归属、许可及声明保留要求。

本仓库自身代码（Go 绑定、C shim、示例、文档）采用 [MIT 许可](LICENSE)。
**以下第三方内容不适用本仓库的 MIT 许可，其版权归各自权利人所有。**

## 1. CUI 1.5.0

- 来源：<https://github.com/yappologistic/CUI>
- 文件：`cui.h`、`cui_darwin.m`、`cui_other.c`（CUI 的 amalgamated 单文件发行版）
- 版权：Copyright (c) 2026 The CUI authors
- 许可：**MIT License**
- 说明：这三个文件为第三方合并产物，仅额外添加了 `//go:build` 构建标签与少量
  中文本地化文案。各文件末尾的 `/* ---- LICENSE ---- */` 段落保留了完整 MIT
  许可文本，分发时必须原样保留。

## 2. stb 系列单文件库（由 CUI 捆绑）

- 内容：内嵌于 `cui_darwin.m` / `cui_other.c` 中的 `stb_truetype.h`、
  `stb_rect_pack.h`、`stb_image_write.h` 等
- 版权：Copyright (c) 2017 Sean Barrett 及各自贡献者
- 许可：**双许可，任选其一** —— MIT License 或 Public Domain (unlicense.org)
- 说明：完整许可文本已内嵌在上述文件中（`ALTERNATIVE A - MIT License` /
  `ALTERNATIVE B - Public Domain` 段落），分发时必须原样保留。文件内还含有
  public domain 的 JPEG writer（Jon Olick）等片段，同样已在原处标注。

## 3. Unicode 数据

- 来源：Unicode, Inc. / <https://www.unicode.org>
- 版权：Copyright © 1991-2026 Unicode, Inc.
- 许可：**UNICODE LICENSE V3**
- 说明：CUI 捆绑的 Unicode 数据用于字符分类与字形查询。完整许可文本已内嵌在
  `cui_darwin.m` / `cui_other.c` 末尾的
  `/* ---- third_party/LICENSE-Unicode.txt ---- */` 段落，分发时必须原样保留。
  该许可另有要求：未经版权持有人书面授权，不得以其名义进行宣传或推广。

## 4. 运行时依赖（本仓库不分发）

- Go 标准库（BSD-3-Clause）与 Go 工具链：仅构建期依赖，未随仓库分发。
- 系统 CJK 字体（PingFang / 微软雅黑 / Noto Sans CJK 等）：程序运行时从操作系统
  探测并加载，**仓库不包含任何字体文件**，不涉及字体再分发许可。
- 平台原生库（Cocoa / QuartzCore / OpenGL、X11、Win32 / UCRT）：由操作系统提供。
- MinGW-w64：仅用于交叉编译 Windows 版，属构建工具；其 `libwinpthread-1.dll`
  不收录（见 `.gitignore`）。

## 5. 明确不包含的内容

- 本仓库**不含任何 GPL / LGPL / AGPL 许可的组件**，也不含 copyleft 依赖。
- 本仓库**不收录编译产物**（`.exe` / `.dll` / `.o` / `.syso` 等）；二进制请通过
  GitHub Releases 自行分发，并另行履行对应义务。
- 早期实验中的 `examples/rdpgowalk`（曾依赖 GPL-3.0 的 grdp）已从本工程移除，
  不在本仓库内，也不属于本许可范围。

## 6. 名称与商标

`CUI` 归原项目所有，`WorkBuddy` 为相应产品名称。本文提及这些名称仅用于说明来源，
不构成商标授权，也不表示任何官方背书或关联。
