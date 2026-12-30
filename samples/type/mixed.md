# Markdown 阅读器 Typography

中文与 English 混排时，汉字和 Latin 字母之间要留一点空隙。用Go写文档，导出 3 个 PNG 文件。

## Mixed 文本

普通段落支持 **粗体**、*斜体*、`inline code` 和 [示例链接](https://example.com)。数字 128 GB 应尽量留在同一行。

他说：“Export 完成。”然后写下省略号……

### Heading 三级

Inter 与微软雅黑混排，检查字号和字重是否接近。

#### H4 与 body

h4 的字号与正文相同，靠间距区分。

- 列表 item with English
- 第二项 2

1. 有序 one
2. 有序 two

> 引用 mixed quote.
>
> > Nested 嵌套引用。

| 名称 Name | 数量 Count |
| --- | --- |
| 阅读器 Reader | 12 |
| 查找 Find | 3 |

```go
fmt.Println("mixed")
```

行内公式 $E = mc^2$，中文公式 $\text{速度} = \frac{\text{路程}}{\text{时间}}$。

宽表：

| Alpha column | Bravo column | Charlie column | Delta column | Echo column | Foxtrot column |
| --- | --- | --- | --- | --- | --- |
| one | two | three | four | five | six |

---

脚注 mixed[^mix]。

[^mix]: 脚注 body.
