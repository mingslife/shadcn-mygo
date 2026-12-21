![shadcn-mygo](./.github/banner.png)

# shadcn-mygo

English | [中文](README.zh.md)

shadcn/ui, ported to Go for [MyGo](https://github.com/egoist/mygo)'s native UI.

Beautifully designed, accessible components with thoughtful defaults — drawn on the GPU by MyGo, with no HTML, no JavaScript and no webview. Each component follows the shadcn/ui `new-york-v4` design (variants, sizes, spacing, semantic tokens) and is written in plain Go.

## Features

- **65 components** covering shadcn/ui's form, display, navigation, overlay and layout primitives.
- **Immediate-mode API**: components are ordinary Go functions taking a `*ui.Context`, a props struct and pointers to your state. Events are per-frame queries on the returned element (`Clicked()`, `Hovered()`, `Pressed()`, `Focused()`).
- **Two import styles**: one facade package (`components`) with every component, and small per-component packages when you prefer aliased imports.
- **Semantic theme tokens**: `theme` converts shadcn's OKLCH CSS variables into `ui.Color` values; light and dark token sets follow the system appearance automatically.
- **Pixel-tested**: most components have rendering tests built on `ui.Tester`, covering layout, colors and interaction.
- **Everywhere MyGo runs**: macOS, Linux, Windows, iOS, Android and the browser via WebAssembly.

## Requirements

- Go **1.27.3** or later
- [MyGo](https://github.com/egoist/mygo) **v1.0.0-beta.14** (pulled in automatically as a dependency)

## Installation

```bash
go get github.com/mingslife/shadcn-mygo
```

## Quick start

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

## Import styles

### One facade package

Import `components` once and prefix everything with the component name. Props, option types and enum constants are re-exported as type aliases and constants so they stay interchangeable with the per-component packages:

```go
import "github.com/mingslife/shadcn-mygo/components"

components.Button(c, "Save", components.ButtonProps{
	Variant: components.ButtonOutline,
	Size:    components.ButtonSizeSM,
})
```

### Per-component packages

Import only what you use, with a short alias:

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

## State and events

MyGo is immediate mode: there is no component state stored inside widgets. Keep state in your own struct or variables, pass a pointer for controls that edit values (inputs, checkboxes, switches, sliders, selects, toggles), and query the returned element for events each frame:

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

Notes:

- Call `theme.Apply(c)` once at the top of each view; components read the active tokens through `theme.TokensOf(c)`.
- Pass `Title` (or a visible label) on controls so they are named for assistive technology.
- Dark mode follows the system appearance. Use `mygo.Theme.SetSource(mygo.ThemeDark)`, `mygo.ThemeLight` or `mygo.ThemeSystem` to force it.

## Theming

Tokens mirror shadcn/ui's semantic variables — `Background`, `Foreground`, `Primary`, `Secondary`, `Muted`, `Accent`, `Destructive`, `Border`, `Input`, `Ring`, `Sidebar`, `Chart` (5 colors) and `Radius`:

```go
tk := theme.TokensOf(c)

ui.Column(c).Fill().Background(tk.Background).Children(func() {
	ui.Text(c, "Hello").TextColor(tk.Foreground)
})
```

- `theme.Over(base, top)` composites a translucent color onto an opaque one, as CSS alpha compositing does.
- `theme.OKLCH(l, c, h)` converts shadcn's `oklch()` literals to sRGB, so token values keep the same source numbers as the CSS theme.
- The default light and dark token sets live in `theme/tokens.go`. Edit values there to rebrand the whole library; `theme.Light()` and `theme.Dark()` return copies of the current sets for code that draws outside a view.

## Components

### Form and input

`calendar` · `checkbox` · `combobox` · `datepicker` · `field` · `input` · `inputgroup` · `inputotp` · `label` · `nativeselect` · `radiogroup` · `selectui` · `slider` · `switchui` · `textarea` · `toggle` · `togglegroup`

### Display and feedback

`alert` · `alertdialog` · `attachment` · `avatar` · `badge` · `bubble` · `card` · `chart` · `empty` · `item` · `kbd` · `marker` · `message` · `progress` · `questionnaire` · `skeleton` · `spinner` · `toast` · `trace` · `typography`

### Navigation and overlays

`accordion` · `breadcrumb` · `button` · `buttongroup` · `carousel` · `collapsible` · `command` · `contextmenu` · `dialog` · `direction` · `drawer` · `dropdownmenu` · `hovercard` · `menubar` · `navigationmenu` · `pagination` · `popover` · `sheet` · `sidebar` · `tabs` · `tooltip`

### AI Elements

`chainofthought` · `chat` · `checkpoint` · `confirmation` · `contextcard` · `filetree` · `inlinecitation` · `modelselector` · `plan` · `promptinput` · `queue` · `reasoning` · `sources` · `stacktrace` · `subagent` · `suggestion` · `task` · `terminal` · `testresults` · `tool`

### Utilities

`scrollfade` · `shimmer`

### Layout and data

`aspectratio` · `codeblock` · `datatable` · `messagescroller` · `resizable` · `scrollarea` · `separator` · `table`

## Development

```bash
# Run the test suite (rendering tests use ui.Tester, no display required)
go test ./...

# Format and vet
gofmt -w .
go vet ./...
```

The components' demos and documentation live in the sibling `shadcn-mygo-website` repository: each component is demonstrated by a Go program that can be run natively (`cd catalog && go run . button/default`) or compiled to WebAssembly for the docs site.

## License

[MIT](LICENSE)

## Acknowledgements

- [shadcn/ui](https://ui.shadcn.com) by shadcn — design, tokens, component APIs and documentation.
- [MyGo](https://github.com/egoist/mygo) by egoist — the GPU-accelerated Go UI toolkit this library is built on.
