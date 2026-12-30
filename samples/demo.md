# Markdown 阅读器演示

这是一份覆盖常用语法的阅读样例。打开后可以直接滚动、查找和跳转大纲。

## 文本

普通段落支持 **粗体**、*斜体*、~~删除线~~、==高亮==、`行内代码` 和 [示例链接](https://example.com)。

中文与 English 混排时，行距保持舒适。

## 列表与任务

- 第一项
- 第二项
  - 嵌套项

1. 有序一
2. 有序二

- [x] 已完成的任务
- [ ] 未完成的任务

## 引用与提示

> 引用一段话。

> [!NOTE]
> 提示块。

> [!WARNING]
> 警告块。

## 表格

| 名称 | 说明 |
| --- | --- |
| 阅读器 | 只读浏览 |
| 查找 | Ctrl+F |

## 代码

```go
package main

func main() {
    println("hello")
}
```

## 公式

行内公式 $a^2 + b^2 = c^2$。

矩阵：

$$
\begin{pmatrix}
1 & 2 \\
3 & 4
\end{pmatrix}
$$

对齐方程：

$$
\begin{aligned}
x + y &= 3 \\
2x - y &= 0
\end{aligned}
$$

含中文的文本公式：$\text{速度} = \frac{\text{路程}}{\text{时间}}$。

## 图表

```mermaid
flowchart TD
    开始 --> 读取文件
    读取文件 --> 渲染
    渲染 --> 结束
```

```mermaid
sequenceDiagram
    读者->>阅读器: 打开文档
    阅读器-->>读者: 显示内容
```

## 图片

本地图片：

![演示图](demo.png)

百分号路径：

![演示图](%E6%BC%94%E7%A4%BA%E5%9B%BE.png)

## HTML

<!-- 这条注释不应出现 -->

<p align="center">居中的 HTML 段落</p>

<img src="demo.png" alt="HTML 图片">

第一行<br>第二行

<details>
<summary>展开更多</summary>

隐藏的说明文字。

</details>

## 脚注

参见脚注[^demo]。

[^demo]: 脚注正文。

## 标题锚点

跳到 [文本](#文本)。
