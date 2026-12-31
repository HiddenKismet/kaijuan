# 开卷

开卷是原生 GPU 绘制的只读 Markdown 阅读器。界面外观跟随 Typora 2.0，排版参照 [字体排版](https://cuvii.dev/notes/zh/typography/)。使用 MyGo 的 native `ui`，不使用 webview。

## 构建

需要 Go 1.27.5，且 `CGO_ENABLED=0`。`build.ps1` 依次查找 PATH 上的 `go`、环境变量 `MDREADER_GO`，以及 `D:\admin\desktop\code\pi-desktop\.native-tools\go`。

```powershell
.\build.ps1
.\build.ps1 -Test
.\build.ps1 -Shots
```

产物是 `build\mdreader.exe`。截图写到 `build\shots`，对照图写到 `build\compare`。

## 运行

```powershell
.\build\mdreader.exe
.\build\mdreader.exe samples\demo.md
.\build\mdreader.exe samples
```

没有路径时，如果上次打开的文件还在，就重新打开它。否则如果上次打开的文件夹还在，就打开那个文件夹并显示欢迎页。再否则显示打开一份 Markdown 的欢迎页。欢迎页列出最近打开的文件。可以把 `.md` 文件或文件夹拖进窗口。侧栏列出当前文件夹，点文件夹会在原处展开子项。文件菜单里的“关联 Markdown 文件”会向当前用户注册 `.md`、`.markdown` 和 `.mdown`。资源管理器的“打开方式”里会出现本程序。若该扩展名还没有默认程序，双击会用本程序打开。Windows 已指定其它默认程序时，可在菜单里打开默认应用设置后改过来。

## 快捷键

| 快捷键 | 作用 |
| --- | --- |
| Ctrl+O | 打开文件 |
| Ctrl+Shift+O | 打开文件夹 |
| Ctrl+F | 查找 |
| Ctrl+Shift+L | 显示或隐藏两侧栏 |
| Ctrl+Shift+B | 显示或隐藏文件列表 |
| Ctrl+Shift+E | 显示或隐藏大纲 |
| Ctrl+T | 切换浅色 / 深色主题 |
| Ctrl+= / Ctrl+- / Ctrl+0 | 放大、缩小、重置缩放 |
| Ctrl+滚轮 | 缩放 |
| Alt+Left / Alt+Right | 后退、前进 |
| F1 | 快捷键列表 |
| Esc | 关闭查找或快捷键面板 |

方向键、PgUp/PgDn、Space、Home/End 滚动正文。查找框打开时这些键留给输入。

主题、缩放、侧栏、上次打开的文件、上次打开的文件夹和最近文件写在用户配置目录的 `mdreader\settings.json`。窗口位置和大小写在同一目录的 `window-state.json`。测试通过 `MDREADER_CONFIG` 改到临时目录。

## 限制

- 默认只读。按 Ctrl+E 编辑源码，详见 `docs/features/editor.md`。
- 打开 `http`、`https`、`mailto` 和 Markdown 链接。其它协议、UNC 路径和本地可执行文件会被拒绝。
- 远程图片有超时、体积和像素上限。失败时显示替代文字。
- 公式使用内嵌的 Latin Modern Math。`\text{}` 中的汉字依赖本机微软雅黑或宋体。
- HTML 支持注释、图片、链接、换行、粗体、斜体、标题、表格、`<kbd>`、居中段落和 `<details>`。
- 左右侧栏可分别开关。窗口变窄时侧栏会收起。

## 计划

后续的阅读和编辑功能见 [功能清单](ROADMAP.md)。
