![shadcn-mygo](./.github/banner.png)

# shadcn-mygo

[![GoDoc](https://pkg.go.dev/badge/github.com/mingslife/shadcn-mygo?status.svg)](https://pkg.go.dev/github.com/mingslife/shadcn-mygo?tab=doc)
[![MIT License](https://img.shields.io/badge/license-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)
[![codecov](https://codecov.io/github/mingslife/shadcn-mygo/graph/badge.svg?token=HUS38zKJFX)](https://codecov.io/github/mingslife/shadcn-mygo)

English | [中文](README.zh.md)

[shadcn/ui](https://github.com/shadcn-ui/ui), ported to Go for [MyGo](https://github.com/egoist/mygo)'s native UI.

Beautifully designed, accessible components with thoughtful defaults — drawn on the GPU by MyGo, with no HTML, no JavaScript and no webview. Each component follows the shadcn/ui `new-york-v4` design (variants, sizes, spacing, semantic tokens) and is written in plain Go.

> This is not only a component library, but also a way to build your component library.

Documentation and live examples: **https://shadcn-mygo.com**

## Features

- **65 components** covering shadcn/ui's form, display, navigation, overlay and layout primitives.
- **AI Elements**: a rich set of AI Elements patterns — chat, message scroller, prompt input, chain of thought, tool calls, terminal, file tree and more — to build AI agent apps quickly.
- **Signal-based API**: components are ordinary Go functions returning `ui.Element`. State lives in `ui.Signal` values (`ui.NewSignal`), events are callbacks (`.OnClick`), and styles are declarative attributes from `github.com/egoist/mygo/style`.
- **Two import styles**: one facade package (`components`) with every component, and small per-component packages when you prefer aliased imports.
- **Semantic theme tokens**: `theme` converts shadcn's OKLCH CSS variables into `s.Color` values; light and dark token sets follow the system appearance automatically.
- **Pixel-tested**: most components have rendering tests built on `ui.Tester`, covering layout, colors and interaction.
- **Everywhere MyGo runs**: macOS, Linux, Windows, iOS, Android and the browser via WebAssembly.

## Requirements

- Go **1.27.3** or later
- [MyGo](https://github.com/egoist/mygo) **v1.0.0-beta.14** (pulled in automatically as a dependency)

## Installation

```bash
go get github.com/mingslife/shadcn-mygo
```

Or copy individual components into your project with the CLI, so you can own and customize them — see [Add components with the CLI](#add-components-with-the-cli).

## Quick start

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

## Import styles

### One facade package

Import `components` once and prefix everything with the component name. Props, option types and enum constants are re-exported as type aliases and constants so they stay interchangeable with the per-component packages:

```go
import "github.com/mingslife/shadcn-mygo/components"

components.Button("Save", components.ButtonProps{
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

func view() {
	theme.Apply()
	btn.Button("Save", btn.ButtonProps{Variant: btn.Outline, Size: btn.SizeSM})
}
```

## Add components with the CLI

Instead of depending on the whole library, copy individual components into your project under `pkg/` and customize them freely:

```bash
go install github.com/mingslife/shadcn-mygo/cmd/shadcn-mygo@latest
shadcn-mygo add buttongroup
```

Or run it without installing:

```bash
go run github.com/mingslife/shadcn-mygo/cmd/shadcn-mygo@latest add buttongroup
```

Sources are downloaded from this repository's `main` branch, together with the packages they depend on:

```
pkg/components/buttongroup/
pkg/components/button/          # pulled in as a dependency of buttongroup
pkg/theme/
pkg/viewport/
```

Imports are rewritten to your module's `pkg/` path, and the copied files are plain Go source you can edit in place. Existing files are left untouched unless you confirm overwriting.

## State and events

State lives in signals. A control that edits a value takes a `*ui.Signal` (`ui.NewSignal`) and writes to it, and the parts of the view that read the signal update when it changes. Events are registered as callbacks:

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

		// ui.Dynamic rebuilds this part whenever a signal it reads changes.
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

Notes:

- Call `theme.Apply()` once at the top of each view; components read the active tokens through `theme.TokensOf()`.
- Derive UI from signals with `ui.Dynamic`, `ui.Show` and `ui.For`; read values with `.Get()` (or `.Peek()` without subscribing).
- Pass `Title` (or a visible label) on controls so they are named for assistive technology.
- Dark mode follows the system appearance. Use `mygo.Theme.SetSource(mygo.ThemeDark)`, `mygo.ThemeLight` or `mygo.ThemeSystem` to force it.

## Theming

Tokens mirror shadcn/ui's semantic variables — `Background`, `Foreground`, `Primary`, `Secondary`, `Muted`, `Accent`, `Destructive`, `Border`, `Input`, `Ring`, `Sidebar`, `Chart` (5 colors) and `Radius`:

```go
tk := theme.TokensOf()

ui.Column().Style(s.Width(s.Fill), s.Background(tk.Background)).Children(func() {
	ui.Text("Hello").Style(s.TextColor(tk.Foreground))
})
```

- `theme.Over(base, top)` composites a translucent color onto an opaque one, as CSS alpha compositing does.
- `theme.OKLCH(l, c, h)` converts shadcn's `oklch()` literals to sRGB, so token values keep the same source numbers as the CSS theme.
- The default light and dark token sets live in `theme/tokens.go`. Edit values there to rebrand the whole library; `theme.Light()` and `theme.Dark()` return copies of the current sets for code that draws outside a view.

## Components

### Form and input

`calendar` · `checkbox` · `combobox` · `datepicker` · `field` · `input` · `inputgroup` · `inputotp` · `label` · `radiogroup` · `selectui` · `slider` · `switchui` · `textarea` · `toggle` · `togglegroup`

### Display and feedback

`alert` · `alertdialog` · `attachment` · `avatar` · `badge` · `bubble` · `card` · `chart` · `empty` · `item` · `kbd` · `marker` · `message` · `progress` · `questionnaire` · `skeleton` · `spinner` · `toast` · `trace` · `typography`

### Navigation and overlays

`accordion` · `breadcrumb` · `button` · `buttongroup` · `carousel` · `collapsible` · `command` · `contextmenu` · `dialog` · `direction` · `dropdownmenu` · `hovercard` · `menubar` · `navigationmenu` · `pagination` · `popover` · `sheet` · `sidebar` · `tabs` · `tooltip`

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
- [MyGo](https://mygo.run) by egoist — the GPU-accelerated Go UI toolkit this library is built on.
