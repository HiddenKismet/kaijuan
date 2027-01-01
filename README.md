# 开卷

开卷是一个拿起来就能读、想改也能顺手改两行的原生 Markdown 阅读器。没有 webview，没有浏览器壳子，直接靠 MyGo 的 native `ui` 在 GPU 上把字、公式、图表和图片画出来。

打开快，翻着顺。打开文件后默认就可以改。右上角可以在编辑和只读之间切换，旁边是主题。

![开卷打开 samples/demo.md，左边是文件列表，右边是大纲](docs/images/read.png)

当前版本是 [v0.3.0](https://github.com/HiddenKismet/kaijuan/releases/tag/v0.3.0)，macOS、Windows 和 Linux 都能装。

---

## 下载安装

到 [发布页](https://github.com/HiddenKismet/kaijuan/releases/tag/v0.3.0) 下载对应系统的文件。校验值在 `SHA256SUMS` 里。

| 系统 | 安装包 | 怎么装 |
| --- | --- | --- |
| Windows 64 位 | `kaijuan-setup-0.3.0-amd64.exe` | 运行安装程序。它装到当前用户目录，并加入开始菜单。 |
| Debian / Ubuntu | `kaijuan_0.3.0_amd64.deb` | `sudo apt install ./kaijuan_0.3.0_amd64.deb` |
| Fedora / openSUSE 等 | `kaijuan-0.3.0-1.x86_64.rpm` | 用系统的软件包工具安装这个 rpm。 |
| Linux，不需要管理员 | `install.sh` 和 `kaijuan-0.3.0-linux-amd64.tar.gz` | 两个文件放在同一目录，运行 `sh install.sh`。 |
| macOS Apple 芯片 | `kaijuan-0.3.0-arm64.dmg` | 打开后把「开卷」拖到「应用程序」。 |
| macOS Intel | `kaijuan-0.3.0-amd64.dmg` | 打开后把「开卷」拖到「应用程序」。 |

Linux 需要 GTK 4.14 或更新。macOS 应用没有经过 Apple 签名或公证；如果系统拦截，在访达里右键应用，选择「打开」。

同一页还有免安装压缩包：`kaijuan-v0.3.0-windows-amd64.zip`、`kaijuan-v0.3.0-darwin-arm64.zip`、`kaijuan-v0.3.0-darwin-amd64.zip` 和 `kaijuan-v0.3.0-linux-amd64.tar.gz`。

---

## 能做什么

### 推开窗就能读

还没打开文件时，欢迎页会请你选一份 Markdown，或者选一个文件夹。

![开卷的欢迎页](docs/images/welcome.png)

把 `.md` 文件或者整个文件夹拖进窗口就能看。侧栏按自然顺序排文件，所以「第2章」不会排在「第10章」后面；也可以改成按修改时间排。

读到一半关掉程序、重启，或者从侧栏切去别的文章再回来，它会记得你停在哪个章节。点大纲、点页内 `#锚点` 链接后，`Alt+Left` 退回刚才那儿。

浅色、深色和跟随系统都可以。右上角的「主题」可以选，`Ctrl+T` 仍可切换。

![开卷的深色主题](docs/images/dark.png)

提示块用整块底色和圆角标出来，引用也可以一层套一层。

![提示块和嵌套引用](docs/images/alerts.png)

公式、表格、代码和 Mermaid 图直接画在正文里。点图片或图，可以铺满窗口查看。

![正文里的 Mermaid 图和本地图片](docs/images/diagram.png)

![图片查看器，右上角可以重置或关闭](docs/images/viewer.png)

### 找东西

**快速打开（`Ctrl+P`）** 在当前文件夹里搜文件名。中文支持拼音首字母和全拼。

![快速打开，输入 demo 后找到 demo.md](docs/images/quick.png)

**文件夹全文搜索（`Ctrl+Shift+F`）** 在后台扫整个文件夹。UTF-8、UTF-16、GB18030 都认得。结果按文件分组，只显示正文里看得到的字。

![文件夹搜索「对齐方程」，结果落在 demo.md](docs/images/search.png)

双链支持 `[[笔记]]`、`[[笔记|显示名]]`、`[[笔记#标题]]`。鼠标停在链接或脚注上，会先看到一小段预览。找不到目标的链接会变灰。

### 记号、长图和标签页

- **书签和划线**：`Ctrl+Shift+D` 给当前段落夹书签，或者选中一句话右键「划线」。这些记号存在你自己的配置目录里，不写进 Markdown 原文。
- **导出长图（`Ctrl+Shift+X`）**：把整篇或选中的一段，按当前主题和字号导出成 PNG。超过 16384 像素会拒绝，避免生成打不开的图。
- **多标签页**：按住 `Ctrl` 点、中键点，或右键「在新标签页打开」。同一文件已经开着，就直接切过去。只有一个标签页时，标签栏会藏起来。

### 想改字的时候

打开文件后默认就可以改。要只看不改，用右上角的「只读」。

- `Ctrl+/`：切到只读源码视图（带行号、等宽字体），停在同一章节。
- 打开文件后默认进入编辑。右上角的「只读」和「编辑」用来切换。两边排版一样，编辑时直接在正文里改：只有光标所在的那一处显示 Markdown 标记，标题、列表、引用、代码块、表格、公式和图都保持排版后的样子。
- 正文栏随窗口变宽。想让正文用满整个窗口，在「主题」菜单里勾选「正文铺满窗口」。
- `Ctrl+N` / `Ctrl+S` / `Ctrl+Shift+S`：新建、保存、另存为。

保存时先写临时文件再替换，尽量保留原来的编码、BOM、换行符和权限。有未保存修改时，切标签页、关窗口、点链接都会先问你。意外退出后，草稿还在配置目录的 `drafts` 里。

更多细节按功能拆开写在 [`docs/features/`](docs/features/) 里。

---

## 常用快捷键

| 快捷键 | 作用 |
| --- | --- |
| `Ctrl+O` / `Ctrl+Shift+O` | 打开文件 / 打开文件夹 |
| `Ctrl+P` | 快速打开（文件、拼音、本文标题） |
| `Ctrl+Shift+F` | 文件夹全文搜索 |
| `Ctrl+F` | 文内查找（编辑模式下为编辑器查找） |
| `Ctrl+/` | 切换排版 / 只读源码 |
| `Ctrl+N` / `Ctrl+S` / `Ctrl+Shift+S` | 新建 / 保存 / 另存为 |
| `Ctrl+W` / `Ctrl+Tab` / `Ctrl+Shift+Tab` | 关闭标签页 / 切换标签页 |
| `Alt+PageUp` / `Alt+PageDown` | 侧栏上一篇 / 下一篇 |
| `Alt+Left` / `Alt+Right` | 后退 / 前进 |
| `Ctrl+Shift+D` | 给当前段落添加 / 取消书签 |
| `Ctrl+Shift+X` | 导出整篇（或选区）为 PNG |
| `Ctrl+Shift+L` / `B` / `E` | 开关两侧栏 / 文件列表 / 大纲 |
| `Ctrl+T` / `Ctrl+Shift+T` / `F11` | 切换主题 / 窗口置顶 / 全屏 |
| `Alt+Z` / `Alt+Shift+Z` | 代码自动换行 / 保留段内单个换行 |
| `Ctrl+=` / `Ctrl+-` / `Ctrl+0` / `Ctrl+滚轮` | 放大、缩小、重置缩放 |
| `F1` / `Esc` | 快捷键列表 / 关闭浮层、查看器或搜索 |

方向键、`PgUp`/`PgDn`、`Space`、`Home`/`End` 用来滚动正文。查找框或编辑器开着时，按键留给输入。

---

## 构建和运行

需要 Go 1.27.5，且 `CGO_ENABLED=0`。`build.ps1` 会依次找 PATH 上的 `go`、环境变量 `MDREADER_GO`，以及 `D:\admin\desktop\code\pi-desktop\.native-tools\go`。

```powershell
.\build.ps1         # 编译出 build\mdreader.exe
.\build.ps1 -Test   # 跑 go vet 和 go test
.\build.ps1 -Shots  # 生成截图到 build\shots，对照图到 build\compare
```

安装包用 MyGo 打包。Linux 上要先装 NSIS，Windows 安装包才能做出来；macOS 的磁盘映像要在 Mac 上打。

```sh
GOFLAGS=-tags=mygo_nowebview go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.19 build -platform darwin/arm64,darwin/amd64,windows/amd64,linux/amd64
```

发布新版本：改 `mygo.json` 里的版本号，写好 `docs/releases/v版本号.md`，合并到 `main` 后推送同名标签，例如 `git push origin v0.4.0`。GitHub Actions 会打好三个平台的安装包并发布。改版本号的 PR 也会先试打一遍包，但不发布。

跑起来很简单：

```powershell
.\build\mdreader.exe
.\build\mdreader.exe samples\demo.md
.\build\mdreader.exe samples
```

什么都不传时，如果上次看的文件还在，就接着上次的地方打开。

文件菜单里的「关联 Markdown 文件」会把 `.md`、`.markdown`、`.mdown` 注册到当前用户的「打开方式」里。

---

## 数据存在哪，哪些事它不做

- **本地数据**：配置、阅读位置、书签、草稿和窗口状态放在用户配置目录的 `mdreader` 下面。测试时可用 `MDREADER_CONFIG` 指到临时目录。不会往笔记仓库里写配置。
- **链接**：只打开 `http`、`https`、`mailto` 和合法的 Markdown 链接。其他协议、UNC 路径、本地可执行文件和越界的双链都不会打开。
- **远程图片**：有超时、体积和像素上限。加载失败就显示替代文字。
- **公式和 HTML**：公式用内嵌的 Latin Modern Math。HTML 支持注释、图片、链接、换行、粗体、斜体、标题、表格、`<kbd>`、居中段落和 `<details>`。
- **侧栏**：左右侧栏可以单独开关。窗口变窄时会自动收起。

## 后续计划

已经做完和还在排队的功能都在 [功能清单](ROADMAP.md) 里。
