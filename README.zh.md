![shadcn-mygo](./.github/banner.png)

# shadcn-mygo

[![GoDoc](https://pkg.go.dev/badge/github.com/mingslife/shadcn-mygo?status.svg)](https://pkg.go.dev/github.com/mingslife/shadcn-mygo?tab=doc)
[![MIT License](https://img.shields.io/badge/license-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)
[![codecov](https://codecov.io/github/mingslife/shadcn-mygo/graph/badge.svg?token=HUS38zKJFX)](https://codecov.io/github/mingslife/shadcn-mygo)

[English](README.md) | 中文

将 [shadcn/ui](https://github.com/shadcn-ui/ui) 移植到 Go，基于 [MyGo](https://github.com/egoist/mygo) 原生 UI 绘制。

这是一套精心设计、兼顾可访问性的组件，默认样式考究——由 MyGo 直接 GPU 绘制，没有 HTML、没有 JavaScript、没有 WebView。每个组件都遵循 shadcn/ui 的 `new-york-v4` 设计（变体、尺寸、间距、语义 token），并用纯 Go 编写。

> 这不仅是一个组件库，更是一种构建你自己组件库的方式。

文档与在线示例：**https://shadcn-mygo.com**

## 特性

- **65 个组件**，覆盖 shadcn/ui 的表单、展示、导航、浮层与布局基础件。
- **AI Elements**：内置丰富的 AI Elements 组件——对话、消息滚动、提示输入、思维链、工具调用、终端、文件树等，可快速搭建你的 AI Agent 应用。
- **信号式 API**：组件就是返回 `ui.Element` 的普通 Go 函数。状态保存在 `ui.Signal`（`ui.NewSignal`）中，事件用回调（`.OnClick`）注册，样式用 `github.com/egoist/mygo/style` 的声明式属性设置。
- **两种导入方式**：可以用统一门面包 `components` 一次导入全部组件，也可以按需导入单个组件包并使用短别名。
- **语义主题 token**：`theme` 把 shadcn 的 OKLCH CSS 变量转换为 `s.Color`；明暗两套 token 自动跟随系统外观。
- **像素级测试**：大多数组件都有基于 `ui.Tester` 的渲染测试，覆盖布局、颜色与交互。
- **MyGo 能跑的地方都能用**：macOS、Linux、Windows、iOS、Android，以及通过 WebAssembly 运行在浏览器中。

## 环境要求

- Go **1.27.3** 及以上
- [MyGo](https://github.com/egoist/mygo) **v1.0.0-beta.14**（作为依赖自动引入）

## 安装

```bash
go get github.com/mingslife/shadcn-mygo
```

也可以用 CLI 把单个组件复制到自己的项目中，自行拥有并定制它们——见 [通过 CLI 添加组件](#通过-cli-添加组件)。

## 快速开始

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	enabled = ui.NewSignal(true)
	name    = ui.NewSignal("")
)

func view() {
	theme.Apply()

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
		components.Card(func() {
			components.CardHeader("Notifications", "Choose how you want to be notified.")
			components.CardContent(func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					components.Input(name, components.InputProps{Placeholder: "Your name"})
					components.Switch(enabled, components.SwitchProps{Title: "Enable notifications"})
				})
			})
			components.CardFooter(func() {
				components.Button("Save", components.ButtonProps{}).OnClick(func() {
					log.Println("saved for", name.Get())
				})
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "shadcn-mygo",
			Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## 导入方式

### 统一门面包

只需导入一次 `components`，所有符号以组件名为前缀。Props、选项类型和枚举常量都以类型别名与常量的形式重新导出，与各组件原包完全等价、可互换：

```go
import "github.com/mingslife/shadcn-mygo/components"

components.Button("Save", components.ButtonProps{
	Variant: components.ButtonOutline,
	Size:    components.ButtonSizeSM,
})
```

### 按组件包导入

只导入用到的组件，配合短别名：

```go
import (
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func view() {
	theme.Apply()
	btn.Button("Save", btn.ButtonProps{Variant: btn.Outline, Size: btn.SizeSM})
}
```

## 通过 CLI 添加组件

如果不想完整引入整个库，可以用 CLI 把单个组件复制到项目的 `pkg/` 目录下，自由定制：

```bash
go install github.com/mingslife/shadcn-mygo/cmd/shadcn-mygo@latest
shadcn-mygo add buttongroup
```

也可以不安装直接运行：

```bash
go run github.com/mingslife/shadcn-mygo/cmd/shadcn-mygo@latest add buttongroup
```

它会从本仓库 `main` 分支下载源码，并附带所依赖的包：

```
pkg/components/buttongroup/
pkg/components/button/          # 作为 buttongroup 的依赖自动带入
pkg/theme/
pkg/viewport/
```

导入路径会被改写为你模块的 `pkg/` 路径，复制出的文件是普通 Go 源码，可就地修改。已存在的文件会先询问是否覆盖，默认不覆盖。

## 状态与事件

状态保存在信号里。需要编辑值的控件接收 `*ui.Signal`（`ui.NewSignal`）并写入它，读取该信号的视图部分会随变化更新；事件用回调注册：

```go
var (
	email      = ui.NewSignal("")
	agree      = ui.NewSignal(false)
	submitting = ui.NewSignal(false)
)

func form() {
	theme.Apply()
	tk := theme.TokensOf()

	ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(12), s.Background(tk.Background)).Children(func() {
		components.Label("Email", components.LabelProps{})
		components.Input(email, components.InputProps{Placeholder: "m@example.com"})

		components.CheckboxWithLabel(agree, "I agree to the terms", components.CheckboxProps{Title: "Agree"})

		// ui.Dynamic 会在它读取的信号变化时重建这一部分。
		ui.Dynamic(func() {
			components.Button("Continue", components.ButtonProps{
				Disabled: !agree.Get() || submitting.Get(),
			}).OnClick(func() {
				submitting.Set(true)
			})
		})
	})
}
```

注意：

- 在每个视图顶部调用一次 `theme.Apply()`；组件通过 `theme.TokensOf()` 读取当前生效的 token。
- 用 `ui.Dynamic`、`ui.Show`、`ui.For` 根据信号派生界面；读取值用 `.Get()`（不订阅用 `.Peek()`）。
- 为控件设置 `Title`（或提供可见标签），保证辅助技术能识别它们。
- 暗色模式跟随系统外观；可用 `mygo.Theme.SetSource(mygo.ThemeDark)`、`mygo.ThemeLight` 或 `mygo.ThemeSystem` 强制指定。

## 主题

Token 与 shadcn/ui 的语义变量一一对应——`Background`、`Foreground`、`Primary`、`Secondary`、`Muted`、`Accent`、`Destructive`、`Border`、`Input`、`Ring`、`Sidebar`、`Chart`（5 色）以及 `Radius`：

```go
tk := theme.TokensOf()

ui.Column().Style(s.Width(s.Fill), s.Background(tk.Background)).Children(func() {
	ui.Text("Hello").Style(s.TextColor(tk.Foreground))
})
```

- `theme.Over(base, top)` 将半透明颜色叠加到不透明颜色上，等同 CSS alpha 合成。
- `theme.OKLCH(l, c, h)` 把 shadcn 的 `oklch()` 字面量转换为 sRGB，token 数值与 CSS 主题保持一致。
- 默认的明暗 token 集位于 `theme/tokens.go`，修改即可整体换肤；`theme.Light()` 与 `theme.Dark()` 返回当前集合的副本，供视图之外的绘制代码使用。

## 组件列表

### 表单与输入

`calendar` · `checkbox` · `combobox` · `datepicker` · `field` · `input` · `inputgroup` · `inputotp` · `label` · `radiogroup` · `selectui` · `slider` · `switchui` · `textarea` · `toggle` · `togglegroup`

### 展示与反馈

`alert` · `alertdialog` · `attachment` · `avatar` · `badge` · `bubble` · `card` · `chart` · `empty` · `item` · `kbd` · `marker` · `message` · `progress` · `questionnaire` · `skeleton` · `spinner` · `toast` · `trace` · `typography`

### 导航与浮层

`accordion` · `breadcrumb` · `button` · `buttongroup` · `carousel` · `collapsible` · `command` · `contextmenu` · `dialog` · `direction` · `dropdownmenu` · `hovercard` · `menubar` · `navigationmenu` · `pagination` · `popover` · `sheet` · `sidebar` · `tabs` · `tooltip`

### 布局与数据

`aspectratio` · `codeblock` · `datatable` · `messagescroller` · `resizable` · `scrollarea` · `separator` · `table`

## 开发

```bash
# 运行测试（渲染测试基于 ui.Tester，无需显示器）
go test ./...

# 格式化与静态检查
gofmt -w .
go vet ./...
```

组件的演示与文档位于同工作区的 `shadcn-mygo-website` 仓库：每个组件都对应一个 Go 演示程序，既可在本地原生运行（`cd catalog && go run . button/default`），也可编译为 WebAssembly 供文档站预览。

## 许可证

[MIT](LICENSE)

## 致谢

- [shadcn/ui](https://ui.shadcn.com)（作者 shadcn）——设计、token、组件 API 与文档。
- [MyGo](https://mygo.run)（作者 egoist）——本库所依赖的 GPU 加速 Go UI 工具包。
