# 外观

主题、窗口和排版开关写在配置目录的 `appearance.json`。测试用 `MDREADER_CONFIG` 改到临时目录。原先 `settings.json` 里的浅色或深色主题仍然有效。没有 `appearance.json` 时，阅读器继续读那份主题。

## 主题

查看菜单和标题栏右上角的「主题」提供浅色主题、深色主题和跟随系统。跟随系统时，阅读器把 MyGo 的外观设为 `ThemeSystem`，用 `Theme.IsDark` 选出浅色或深色配色，并在 `Theme.OnUpdated` 时重算。Ctrl+T 仍切换浅色和深色。当前若是跟随系统，Ctrl+T 会改成与此刻配色相反的固定主题。

## 窗口

Ctrl+Shift+T 切换窗口置顶。F11 进入或离开全屏。全屏期间两侧栏收起，离开后按原来的侧栏设置恢复。全屏不会改写 `settings.json` 里的侧栏开关。

## 排版

正文栏随窗口变宽：窗口窄时占满，变宽后占窗格的 58%，最少 44 个字，最多 72 个字。「主题」菜单和查看菜单里的「正文铺满窗口」让正文用满整个窗格，写在 `fullWidth`。只读、编辑和 PNG 导出都用同一栏宽。

Alt+Z 切换代码自动换行，对应 Markdown 视图的 `WrapCode`。Alt+Shift+Z 切换是否保留段内单个换行，对应 `PreserveLineBreaks`。这两项对正文、嵌套的 `<details>` 和 HTML 视图都生效。HTML 在开启保留换行时，文本里的换行不再收成空格。

这些命令都在标题栏菜单和原生查看菜单里。
