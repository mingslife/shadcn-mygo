![shadcn-mygo](./.github/banner.png)

# shadcn-mygo

[English](README.md) | 中文

将 shadcn/ui 移植到 Go，基于 [MyGo](https://github.com/egoist/mygo) 原生 UI 绘制。

这是一套精心设计、兼顾可访问性的组件，默认样式考究——由 MyGo 直接 GPU 绘制，没有 HTML、没有 JavaScript、没有 WebView。每个组件都遵循 shadcn/ui 的 `new-york-v4` 设计（变体、尺寸、间距、语义 token），并用纯 Go 编写。

## 特性

- **65 个组件**，覆盖 shadcn/ui 的表单、展示、导航、浮层与布局基础件。
- **即时模式 API**：组件就是普通 Go 函数，接收 `*ui.Context`、Props struct 和指向你状态的指针；事件是对返回元素的逐帧查询（`Clicked()`、`Hovered()`、`Pressed()`、`Focused()`）。
- **两种导入方式**：可以用统一门面包 `components` 一次导入全部组件，也可以按需导入单个组件包并使用短别名。
- **语义主题 token**：`theme` 把 shadcn 的 OKLCH CSS 变量转换为 `ui.Color`；明暗两套 token 自动跟随系统外观。
- **像素级测试**：大多数组件都有基于 `ui.Tester` 的渲染测试，覆盖布局、颜色与交互。
- **MyGo 能跑的地方都能用**：macOS、Linux、Windows、iOS、Android，以及通过 WebAssembly 运行在浏览器中。

## 环境要求

- Go **1.27.3** 及以上
- [MyGo](https://github.com/egoist/mygo) **v1.0.0-beta.14**（作为依赖自动引入）

## 安装

```bash
go get github.com/mingslife/shadcn-mygo
```

## 快速开始

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type app struct {
	enabled bool
	name    string
}

func (a *app) view(c *ui.Context) {
	theme.Apply(c)

	ui.Column(c).Fill().Padding(24).Gap(16).Children(func() {
		components.Card(c, func() {
			components.CardHeader(c, "Notifications", "Choose how you want to be notified.")
			components.CardContent(c, func() {
				ui.Column(c).Gap(12).Children(func() {
					components.Input(c, &a.name, components.InputProps{Placeholder: "Your name"})
					components.Switch(c, &a.enabled, components.SwitchProps{Title: "Enable notifications"})
				})
			})
			components.CardFooter(c, func() {
				if components.Button(c, "Save", components.ButtonProps{}).Clicked() {
					log.Println("saved for", a.name)
				}
			})
		})
	})
}

func main() {
	a := &app{enabled: true}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "shadcn-mygo",
			Content: ui.View(a.view),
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

components.Button(c, "Save", components.ButtonProps{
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

func view(c *ui.Context) {
	theme.Apply(c)
	btn.Button(c, "Save", btn.ButtonProps{Variant: btn.Outline, Size: btn.SizeSM})
}
```

## 状态与事件

MyGo 是即时模式：组件内部不保存状态。状态放在你自己的 struct 或变量中，需要编辑值的控件（输入框、复选框、开关、滑块、选择器等）传入指针，事件则在每一帧查询返回的元素：

```go
type form struct {
	email      string
	agree      bool
	submitting bool
}

func (f *form) view(c *ui.Context) {
	theme.Apply(c)
	tk := theme.TokensOf(c)

	ui.Column(c).Fill().Padding(24).Gap(12).Children(func() {
		components.Label(c, "Email", components.LabelProps{})
		components.Input(c, &f.email, components.InputProps{Placeholder: "m@example.com"})

		components.CheckboxWithLabel(c, &f.agree, "I agree to the terms", components.CheckboxProps{Title: "Agree"})

		button := components.Button(c, "Continue", components.ButtonProps{
			Disabled: !f.agree || f.submitting,
		})
		if button.Clicked() {
			f.submitting = true
		}
	}).Background(tk.Background)
}
```

注意：

- 在每个视图顶部调用一次 `theme.Apply(c)`；组件通过 `theme.TokensOf(c)` 读取当前生效的 token。
- 为控件设置 `Title`（或提供可见标签），保证辅助技术能识别它们。
- 暗色模式跟随系统外观；可用 `mygo.Theme.SetSource(mygo.ThemeDark)`、`mygo.ThemeLight` 或 `mygo.ThemeSystem` 强制指定。

## 主题

Token 与 shadcn/ui 的语义变量一一对应——`Background`、`Foreground`、`Primary`、`Secondary`、`Muted`、`Accent`、`Destructive`、`Border`、`Input`、`Ring`、`Sidebar`、`Chart`（5 色）以及 `Radius`：

```go
tk := theme.TokensOf(c)

ui.Column(c).Fill().Background(tk.Background).Children(func() {
	ui.Text(c, "Hello").TextColor(tk.Foreground)
})
```

- `theme.Over(base, top)` 将半透明颜色叠加到不透明颜色上，等同 CSS alpha 合成。
- `theme.OKLCH(l, c, h)` 把 shadcn 的 `oklch()` 字面量转换为 sRGB，token 数值与 CSS 主题保持一致。
- 默认的明暗 token 集位于 `theme/tokens.go`，修改即可整体换肤；`theme.Light()` 与 `theme.Dark()` 返回当前集合的副本，供视图之外的绘制代码使用。

## 组件列表

### 表单与输入

`calendar` · `checkbox` · `combobox` · `datepicker` · `field` · `input` · `inputgroup` · `inputotp` · `label` · `nativeselect` · `radiogroup` · `selectui` · `slider` · `switchui` · `textarea` · `toggle` · `togglegroup`

### 展示与反馈

`alert` · `alertdialog` · `attachment` · `avatar` · `badge` · `bubble` · `card` · `chart` · `empty` · `item` · `kbd` · `marker` · `message` · `progress` · `questionnaire` · `skeleton` · `spinner` · `toast` · `trace` · `typography`

### 导航与浮层

`accordion` · `breadcrumb` · `button` · `buttongroup` · `carousel` · `collapsible` · `command` · `contextmenu` · `dialog` · `direction` · `drawer` · `dropdownmenu` · `hovercard` · `menubar` · `navigationmenu` · `pagination` · `popover` · `sheet` · `sidebar` · `tabs` · `tooltip`

### AI 组件

`chainofthought` · `chat` · `checkpoint` · `confirmation` · `contextcard` · `filetree` · `inlinecitation` · `modelselector` · `plan` · `promptinput` · `queue` · `reasoning` · `sources` · `stacktrace` · `subagent` · `suggestion` · `task` · `terminal` · `testresults` · `tool`

### 工具组件

`scrollfade` · `shimmer`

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
- [MyGo](https://github.com/egoist/mygo)（作者 egoist）——本库所依赖的 GPU 加速 Go UI 工具包。
