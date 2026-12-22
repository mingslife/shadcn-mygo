// Package components re-exports every shadcn-mygo component from one import:
// components.Button(c, "Save", components.ButtonProps{}).
//
// Component entry points are functions, so they are re-exported as aliases to
// the package functions; Props and option types are type aliases. Symbols
// that collide across the per-component packages carry their component prefix
// (ButtonProps, CardHeader, DropdownMenuItem).
package components

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/accordion"
	"github.com/mingslife/shadcn-mygo/components/alert"
	"github.com/mingslife/shadcn-mygo/components/alertdialog"
	"github.com/mingslife/shadcn-mygo/components/aspectratio"
	"github.com/mingslife/shadcn-mygo/components/attachment"
	"github.com/mingslife/shadcn-mygo/components/avatar"
	"github.com/mingslife/shadcn-mygo/components/badge"
	"github.com/mingslife/shadcn-mygo/components/breadcrumb"
	"github.com/mingslife/shadcn-mygo/components/bubble"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/buttongroup"
	"github.com/mingslife/shadcn-mygo/components/calendar"
	"github.com/mingslife/shadcn-mygo/components/card"
	"github.com/mingslife/shadcn-mygo/components/carousel"
	"github.com/mingslife/shadcn-mygo/components/chart"
	"github.com/mingslife/shadcn-mygo/components/checkbox"
	"github.com/mingslife/shadcn-mygo/components/codeblock"
	"github.com/mingslife/shadcn-mygo/components/collapsible"
	"github.com/mingslife/shadcn-mygo/components/combobox"
	"github.com/mingslife/shadcn-mygo/components/command"
	"github.com/mingslife/shadcn-mygo/components/contextmenu"
	"github.com/mingslife/shadcn-mygo/components/datatable"
	"github.com/mingslife/shadcn-mygo/components/datepicker"
	"github.com/mingslife/shadcn-mygo/components/dialog"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/components/drawer"
	"github.com/mingslife/shadcn-mygo/components/dropdownmenu"
	"github.com/mingslife/shadcn-mygo/components/empty"
	"github.com/mingslife/shadcn-mygo/components/field"
	"github.com/mingslife/shadcn-mygo/components/hovercard"
	"github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/components/inputgroup"
	"github.com/mingslife/shadcn-mygo/components/inputotp"
	"github.com/mingslife/shadcn-mygo/components/item"
	"github.com/mingslife/shadcn-mygo/components/kbd"
	"github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/components/marker"
	"github.com/mingslife/shadcn-mygo/components/menubar"
	"github.com/mingslife/shadcn-mygo/components/message"
	"github.com/mingslife/shadcn-mygo/components/messagescroller"
	"github.com/mingslife/shadcn-mygo/components/navigationmenu"
	"github.com/mingslife/shadcn-mygo/components/pagination"
	"github.com/mingslife/shadcn-mygo/components/popover"
	"github.com/mingslife/shadcn-mygo/components/progress"
	"github.com/mingslife/shadcn-mygo/components/questionnaire"
	"github.com/mingslife/shadcn-mygo/components/radiogroup"
	"github.com/mingslife/shadcn-mygo/components/resizable"
	"github.com/mingslife/shadcn-mygo/components/scrollarea"
	"github.com/mingslife/shadcn-mygo/components/selectui"
	"github.com/mingslife/shadcn-mygo/components/separator"
	"github.com/mingslife/shadcn-mygo/components/sheet"
	"github.com/mingslife/shadcn-mygo/components/sidebar"
	"github.com/mingslife/shadcn-mygo/components/skeleton"
	"github.com/mingslife/shadcn-mygo/components/slider"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/components/switchui"
	"github.com/mingslife/shadcn-mygo/components/table"
	"github.com/mingslife/shadcn-mygo/components/tabs"
	"github.com/mingslife/shadcn-mygo/components/textarea"
	"github.com/mingslife/shadcn-mygo/components/toast"
	"github.com/mingslife/shadcn-mygo/components/toggle"
	"github.com/mingslife/shadcn-mygo/components/togglegroup"
	"github.com/mingslife/shadcn-mygo/components/tooltip"
	"github.com/mingslife/shadcn-mygo/components/trace"
	"github.com/mingslife/shadcn-mygo/components/typography"
)

// Accordion
var (
	Accordion       = accordion.Accordion
	AccordionSingle = accordion.Single
)

type AccordionItem = accordion.Item

// Alert
var Alert = alert.Alert

type (
	AlertProps   = alert.Props
	AlertVariant = alert.Variant
)

const (
	AlertDefault     = alert.Default
	AlertDestructive = alert.Destructive
)

// Alert Dialog
var (
	AlertDialog     = alertdialog.AlertDialog
	AlertDialogWith = alertdialog.With
)

type AlertDialogProps = alertdialog.Props

// Aspect Ratio
var AspectRatio = aspectratio.Box

// Attachment
var (
	Attachment       = attachment.Attachment
	AttachmentAction = attachment.Action
	AttachmentGroup  = attachment.Group
)

type (
	AttachmentProps = attachment.Props
	AttachmentState = attachment.State
	AttachmentSize  = attachment.Size
)

const (
	AttachmentDone       = attachment.Done
	AttachmentIdle       = attachment.Idle
	AttachmentUploading  = attachment.Uploading
	AttachmentProcessing = attachment.Processing
	AttachmentError      = attachment.Error

	AttachmentSizeDefault = attachment.SizeDefault
	AttachmentSizeSM      = attachment.SizeSM
	AttachmentSizeXS      = attachment.SizeXS
)

// Avatar
var (
	Avatar      = avatar.Avatar
	AvatarGroup = avatar.Group

	AvatarGroupCount = avatar.GroupCount
)

type (
	AvatarProps      = avatar.Props
	AvatarSize       = avatar.Size
	AvatarCountProps = avatar.CountProps
)

const (
	AvatarDefault    = avatar.Default
	AvatarSmall      = avatar.Small
	AvatarLarge      = avatar.Large
	AvatarExtraLarge = avatar.ExtraLarge
)

// Badge
var Badge = badge.Badge

type (
	BadgeProps   = badge.Props
	BadgeVariant = badge.Variant
)

const (
	BadgeDefault     = badge.Default
	BadgeSecondary   = badge.Secondary
	BadgeDestructive = badge.Destructive
	BadgeOutline     = badge.Outline
	BadgeGhost       = badge.Ghost
	BadgeLink        = badge.Link
)

// Breadcrumb
var Breadcrumb = breadcrumb.Breadcrumb

type BreadcrumbItem = breadcrumb.Item

type BreadcrumbProps = breadcrumb.Props

// Bubble
var (
	Bubble      = bubble.Bubble
	BubbleGroup = bubble.Group
)

type (
	BubbleProps   = bubble.Props
	BubbleVariant = bubble.Variant
	BubbleAlign   = bubble.Align
)

const (
	BubbleDefault        = bubble.Default
	BubbleSecondary      = bubble.Secondary
	BubbleMuted          = bubble.Muted
	BubbleTinted         = bubble.Tinted
	BubbleOutline        = bubble.Outline
	BubbleGhost          = bubble.Ghost
	BubbleDestructive    = bubble.Destructive
	BubbleStart          = bubble.Start
	BubbleEnd            = bubble.End
	BubbleBottom         = bubble.Bottom
	BubbleTop            = bubble.Top
	BubbleReactionsEnd   = bubble.ReactionsEnd
	BubbleReactionsStart = bubble.ReactionsStart
)

// Button
var (
	Button      = button.Button
	StyleButton = button.StyleButton
)

type (
	ButtonProps   = button.ButtonProps
	ButtonVariant = button.Variant
	ButtonSize    = button.Size
)

const (
	ButtonDefault     = button.Default
	ButtonDestructive = button.Destructive
	ButtonOutline     = button.Outline
	ButtonSecondary   = button.Secondary
	ButtonGhost       = button.Ghost
	ButtonLink        = button.Link

	ButtonSizeDefault = button.SizeDefault
	ButtonSizeXS      = button.SizeXS
	ButtonSizeSM      = button.SizeSM
	ButtonSizeLG      = button.SizeLG
	ButtonSizeIcon    = button.SizeIcon
	ButtonSizeIconXS  = button.SizeIconXS
	ButtonSizeIconSM  = button.SizeIconSM
	ButtonSizeIconLG  = button.SizeIconLG
)

// Button Group
var (
	ButtonGroup          = buttongroup.Group
	ButtonGroupButton    = buttongroup.Button
	ButtonGroupStyleItem = buttongroup.StyleItem
	ButtonGroupText      = buttongroup.Text
	ButtonGroupSeparator = buttongroup.Separator
)

type (
	ButtonGroupProps       = buttongroup.Props
	ButtonGroupItem        = buttongroup.Item
	ButtonGroupKind        = buttongroup.Kind
	ButtonGroupOrientation = buttongroup.Orientation
)

const (
	ButtonGroupHorizontal = buttongroup.Horizontal
	ButtonGroupVertical   = buttongroup.Vertical
	ButtonGroupButtonItem = buttongroup.ButtonItem
	ButtonGroupTextItem   = buttongroup.TextItem
	ButtonGroupGroupItem  = buttongroup.GroupItem
)

// Calendar
var Calendar = calendar.Calendar

type CalendarProps = calendar.Props

type CalendarDropdownState = calendar.DropdownState

// CalendarNewDropdownState creates an initialized CalendarDropdownState.
func CalendarNewDropdownState() *calendar.DropdownState { return calendar.NewDropdownState() }

const (
	CalendarSingle   = calendar.Single
	CalendarRange    = calendar.Range
	CalendarLabel    = calendar.Label
	CalendarDropdown = calendar.Dropdown
)

// Card
var (
	Card              = card.Card
	CardWith          = card.With
	CardHeader        = card.Header
	CardHeaderAction  = card.HeaderAction
	CardContent       = card.Content
	CardContentEdge   = card.ContentEdge
	CardFooter        = card.Footer
	CardWithFooter    = card.WithFooter
	CardFooterCorners = card.FooterCorners
	CardSpacingOf     = card.SpacingOf
)

type CardProps = card.Props

// Carousel
var (
	Carousel     = carousel.Carousel
	CarouselPrev = carousel.Prev
	CarouselNext = carousel.Next
)

type CarouselProps = carousel.Props

// Chart
var (
	ChartBar    = chart.Bar
	ChartArea   = chart.Area
	ChartDonut  = chart.Donut
	ChartLegend = chart.Legend
)

type (
	ChartProps  = chart.Props
	ChartSeries = chart.Series
	ChartSlice  = chart.Slice
)

// Checkbox
var (
	Checkbox          = checkbox.Checkbox
	CheckboxWithLabel = checkbox.WithLabel
	CheckboxWith      = checkbox.With
)

type (
	CheckboxProps      = checkbox.Props
	CheckboxLabelProps = checkbox.LabelProps
)

// Code Block
var (
	CodeBlock                = codeblock.CodeBlock
	CodeBlockWith            = codeblock.With
	CodeBlockHeader          = codeblock.Header
	CodeBlockCopyButton      = codeblock.CopyButton
	CodeBlockContent         = codeblock.Content
	CodeBlockFooter          = codeblock.Footer
	CodeBlockFloatingActions = codeblock.FloatingActions
	CodeBlockActionButton    = codeblock.ActionButton
)

type (
	CodeBlockProps        = codeblock.Props
	CodeBlockLineState    = codeblock.LineState
	CodeBlockContentProps = codeblock.ContentProps
)

const (
	CodeBlockPlain       = codeblock.Plain
	CodeBlockAdded       = codeblock.Added
	CodeBlockRemoved     = codeblock.Removed
	CodeBlockHighlighted = codeblock.Highlighted
)

// Collapsible
var (
	Collapsible    = collapsible.Collapsible
	CollapsibleNew = collapsible.New
)

type CollapsibleParts = collapsible.Parts

// Combobox
var (
	Combobox         = combobox.Combobox
	ComboboxMultiple = combobox.Multiple
)

// ComboboxNewState creates an initialized ComboboxState.
func ComboboxNewState() *combobox.State { return combobox.NewState() }

type (
	ComboboxProps = combobox.Props
	ComboboxState = combobox.State
	ComboboxGroup = combobox.Group
)

// Command
var (
	Command          = command.Command
	CommandDialog    = command.Dialog
	CommandGroup     = command.Group
	CommandItem      = command.Item
	CommandEmpty     = command.Empty
	CommandSeparator = command.Separator
)

// CommandNewState creates an initialized CommandState.
func CommandNewState() *command.State { return command.NewState() }

type (
	CommandProps     = command.Props
	CommandState     = command.State
	CommandItemProps = command.ItemProps
)

// Context Menu
var (
	ContextMenu          = contextmenu.Area
	ContextMenuItem      = contextmenu.Item
	ContextMenuSubMenu   = contextmenu.SubMenu
	ContextMenuSeparator = contextmenu.Separator
	ContextMenuLabel     = contextmenu.Label
)

type (
	ContextMenuProps     = contextmenu.Props
	ContextMenuItemProps = contextmenu.ItemProps
	ContextMenuSide      = contextmenu.Side
)

const (
	ContextMenuSidePointer = contextmenu.SidePointer
	ContextMenuSideTop     = contextmenu.SideTop
	ContextMenuSideRight   = contextmenu.SideRight
	ContextMenuSideBottom  = contextmenu.SideBottom
	ContextMenuSideLeft    = contextmenu.SideLeft
)

// Data Table
var DataTableSortHeader = datatable.SortHeader

type DataTableSort = datatable.Sort

// Date Picker
var DatePicker = datepicker.Picker

type DatePickerProps = datepicker.Props

// Dialog
var (
	Dialog       = dialog.Dialog
	DialogHeader = dialog.Header
	DialogFooter = dialog.Footer
)

type DialogProps = dialog.Props

// Direction
var (
	DirectionProvider = direction.Provider
	DirectionOf       = direction.Of
	DirectionRTL      = direction.RTL
)

type Direction = direction.Dir

const (
	DirectionLeftToRight = direction.LeftToRight
	DirectionRightToLeft = direction.RightToLeft
)

// Dropdown Menu
var (
	DropdownMenu            = dropdownmenu.Menu
	DropdownMenuItem        = dropdownmenu.Item
	DropdownMenuSubMenu     = dropdownmenu.SubMenu
	DropdownMenuSubMenuWith = dropdownmenu.SubMenuWith
	DropdownMenuSeparator   = dropdownmenu.Separator
	DropdownMenuLabel       = dropdownmenu.Label
)

type (
	DropdownMenuProps        = dropdownmenu.Props
	DropdownMenuItemProps    = dropdownmenu.ItemProps
	DropdownMenuSubMenuProps = dropdownmenu.SubMenuProps
)

// Empty
var (
	Empty            = empty.Empty
	EmptyRoot        = empty.Root
	EmptyHeader      = empty.Header
	EmptyMedia       = empty.Media
	EmptyTitle       = empty.Title
	EmptyDescription = empty.Description
	EmptyContent     = empty.Content
)

type (
	EmptyProps        = empty.Props
	EmptyMediaVariant = empty.MediaVariant
)

const (
	EmptyMediaDefault = empty.MediaDefault
	EmptyMediaIcon    = empty.MediaIcon
)

// Field
var (
	Field            = field.Field
	FieldRoot        = field.Root
	FieldContent     = field.Content
	FieldLabel       = field.Label
	FieldTitle       = field.Title
	FieldDescription = field.Description
	FieldError       = field.Error
	FieldLegend      = field.Legend
	FieldSeparator   = field.Separator
	FieldGroup       = field.Group
	FieldSet         = field.Set
	FieldSetWith     = field.SetWith
	FieldResponsive  = field.Responsive
)

type (
	FieldProps       = field.Props
	FieldSetProps    = field.SetProps
	FieldOrientation = field.Orientation
)

const (
	FieldVertical   = field.Vertical
	FieldHorizontal = field.Horizontal
)

// Hover Card
var HoverCard = hovercard.Card

type (
	HoverCardProps = hovercard.Props
	HoverCardSide  = hovercard.Side
	HoverCardAlign = hovercard.Align
)

const (
	HoverCardSideBottom      = hovercard.SideBottom
	HoverCardSideTop         = hovercard.SideTop
	HoverCardSideLeft        = hovercard.SideLeft
	HoverCardSideRight       = hovercard.SideRight
	HoverCardSideInlineStart = hovercard.SideInlineStart
	HoverCardSideInlineEnd   = hovercard.SideInlineEnd
	HoverCardAlignCenter     = hovercard.AlignCenter
	HoverCardAlignStart      = hovercard.AlignStart
	HoverCardAlignEnd        = hovercard.AlignEnd
)

// Input
var Input = input.Input

type InputProps = input.Props

// Input Group
var (
	InputGroup     = inputgroup.InputGroup
	InputGroupText = inputgroup.Text
	InputGroupIcon = inputgroup.Icon
	InputGroupTime = inputgroup.TimeInput
)

type InputGroupProps = inputgroup.Props

// Input OTP
var (
	InputOTP       = inputotp.Input
	InputOTPDigits = inputotp.Digits
)

type InputOTPProps = inputotp.Props

// Item
var (
	Item            = item.Item
	ItemGroup       = item.Group
	ItemMedia       = item.Media
	ItemMediaWith   = item.MediaWith
	ItemContent     = item.Content
	ItemTitle       = item.Title
	ItemDescription = item.Description
	ItemActions     = item.Actions
	ItemHeader      = item.Header
	ItemFooter      = item.Footer
	ItemSeparator   = item.Separator
)

type (
	ItemProps        = item.Props
	ItemVariant      = item.Variant
	ItemLayout       = item.Layout
	ItemSize         = item.Size
	ItemMediaProps   = item.MediaProps
	ItemMediaVariant = item.MediaVariant
)

const (
	ItemDefault = item.Default
	ItemOutline = item.Outline
	ItemMuted   = item.Muted

	ItemRow    = item.Row
	ItemColumn = item.Column

	ItemSizeDefault = item.SizeDefault
	ItemSizeSM      = item.SizeSM
	ItemSizeXS      = item.SizeXS

	ItemMediaDefault = item.MediaDefault
	ItemMediaIcon    = item.MediaIcon
	ItemMediaImage   = item.MediaImage
)

// Kbd
var (
	Kbd      = kbd.Kbd
	KbdWith  = kbd.KbdWith
	KbdGroup = kbd.Group
)

type KbdProps = kbd.Props

// Label
var (
	Label    = label.Label
	LabelFor = label.For
)

type LabelProps = label.Props

// Marker
var (
	Marker            = marker.Marker
	MarkerWith        = marker.With
	MarkerIcon        = marker.Icon
	MarkerContent     = marker.Content
	MarkerContentWith = marker.ContentWith
)

type (
	MarkerVariant      = marker.Variant
	MarkerProps        = marker.Props
	MarkerContentProps = marker.ContentProps
)

const (
	MarkerDefault   = marker.Default
	MarkerSeparator = marker.Separator
	MarkerBorder    = marker.Border
)

// Menubar
var (
	Menubar          = menubar.Bar
	MenubarWidth     = menubar.BarWidth
	MenubarItem      = menubar.Item
	MenubarSubMenu   = menubar.SubMenu
	MenubarSeparator = menubar.Separator
	MenubarLabel     = menubar.Label
)

type (
	MenubarMenu      = menubar.Menu
	MenubarItemProps = menubar.ItemProps
)

// Message
var (
	Message           = message.Message
	MessageGroup      = message.Group
	MessageAvatar     = message.Avatar
	MessageAvatarWith = message.AvatarWith
	MessageContent    = message.Content
	MessageHeader     = message.Header
	MessageFooter     = message.Footer
	MessageFooterWith = message.FooterWith
)

type (
	MessageAlign       = message.Align
	MessageAvatarProps = message.AvatarProps
)

const (
	MessageStart = message.Start
	MessageEnd   = message.End
)

// Message Scroller
var (
	MessageScroller          = messagescroller.Scroller
	MessageScrollerWith      = messagescroller.With
	MessageScrollerItem      = messagescroller.Item
	MessageScrollerRelease   = messagescroller.Release
	MessageScrollerReset     = messagescroller.Reset
	MessageScrollerToMessage = messagescroller.ScrollToMessage
	MessageScrollerToEnd     = messagescroller.ScrollToEnd
	MessageScrollerToStart   = messagescroller.ScrollToStart
	MessageScrollerAnchor    = messagescroller.CurrentAnchor
	MessageScrollerVisible   = messagescroller.Visible
)

type (
	MessageScrollerProps    = messagescroller.Props
	MessageScrollerPosition = messagescroller.Position
)

const (
	MessageScrollerEnd        = messagescroller.End
	MessageScrollerStart      = messagescroller.Start
	MessageScrollerLastAnchor = messagescroller.LastAnchor
)

// Navigation Menu
var (
	NavigationMenu       = navigationmenu.Menu
	NavigationMenuLink   = navigationmenu.Link
	NavigationMenuColumn = navigationmenu.Column
)

type NavigationMenuItem = navigationmenu.Item

// Pagination
var (
	Pagination         = pagination.Pagination
	PaginationRoot     = pagination.Root
	PaginationContent  = pagination.Content
	PaginationItem     = pagination.Item
	PaginationLink     = pagination.Link
	PaginationPrevious = pagination.Previous
	PaginationNext     = pagination.Next
	PaginationEllipsis = pagination.Ellipsis
)

type (
	PaginationProps     = pagination.Props
	PaginationLinkProps = pagination.LinkProps
)

// Popover
var Popover = popover.Popover

type PopoverProps = popover.Props

// Progress
var (
	Progress     = progress.Progress
	ProgressWith = progress.With
)

type ProgressProps = progress.Props

// Questionnaire
var (
	Questionnaire          = questionnaire.Questionnaire
	QuestionnaireWithProps = questionnaire.WithProps
)

type (
	QuestionnaireQuestion = questionnaire.Question
	QuestionnaireState    = questionnaire.State
	QuestionnaireProps    = questionnaire.Props
)

// Radio Group
var (
	RadioGroup                    = radiogroup.Group
	RadioGroupItem                = radiogroup.Item
	RadioGroupItemWith            = radiogroup.With
	RadioGroupItemWithLabelWeight = radiogroup.ItemWithLabelWeight
	RadioGroupControl             = radiogroup.Control
)

type (
	RadioGroupProps      = radiogroup.Props
	RadioGroupLabelProps = radiogroup.LabelProps
)

// Resizable
var (
	ResizableGroup           = resizable.Group
	ResizableGroupWithHandle = resizable.GroupWithHandle
	ResizablePane            = resizable.Pane
	ResizableHandleIcon      = resizable.HandleIcon
)

type ResizableOrientation = resizable.Orientation

const (
	ResizableHorizontal = resizable.Horizontal
	ResizableVertical   = resizable.Vertical
)

// Scroll Area
var ScrollArea = scrollarea.ScrollArea

type ScrollAreaProps = scrollarea.Props

// Select
var Select = selectui.Select

type (
	SelectProps = selectui.Props
	SelectItem  = selectui.Item
	SelectGroup = selectui.Group
)

// Separator
var Separator = separator.Separator

type SeparatorOrientation = separator.Orientation

const (
	SeparatorHorizontal = separator.Horizontal
	SeparatorVertical   = separator.Vertical
)

// Drawer
var (
	Drawer       = drawer.Drawer
	DrawerHeader = drawer.Header
	DrawerFooter = drawer.Footer
)

type (
	DrawerProps          = drawer.Props
	DrawerSwipeDirection = drawer.SwipeDirection
)

const (
	DrawerDown  = drawer.Down
	DrawerUp    = drawer.Up
	DrawerLeft  = drawer.Left
	DrawerRight = drawer.Right
)

// Sheet
var (
	Sheet       = sheet.Slide
	SheetHeader = sheet.Header
)

type (
	SheetProps = sheet.Props
	SheetSide  = sheet.Side
)

const (
	SheetRight  = sheet.Right
	SheetLeft   = sheet.Left
	SheetTop    = sheet.Top
	SheetBottom = sheet.Bottom
)

// Sidebar
var (
	Sidebar          = sidebar.Sidebar
	SidebarHeader    = sidebar.Header
	SidebarHeaderBar = sidebar.HeaderBar
	SidebarContent   = sidebar.Content
	SidebarFooter    = sidebar.Footer
	SidebarGroup     = sidebar.Group
	SidebarItem      = sidebar.Item
	SidebarSub       = sidebar.Sub
	SidebarSubItem   = sidebar.SubItem
	SidebarSeparator = sidebar.Separator
	SidebarFold      = sidebar.Fold
	SidebarTrigger   = sidebar.Trigger
	SidebarShortcut  = sidebar.Shortcut
)

type (
	SidebarProps     = sidebar.Props
	SidebarItemProps = sidebar.ItemProps
)

// Skeleton
var Skeleton = skeleton.Skeleton

// Slider
var (
	Slider      = slider.Slider
	SliderMulti = slider.Multi
)

type SliderProps = slider.Props

// Spinner
var (
	Spinner     = spinner.Spinner
	SpinnerWith = spinner.With
)

// Switch
var Switch = switchui.Switch

type (
	SwitchProps = switchui.Props
	SwitchSize  = switchui.Size
)

const (
	SwitchDefault = switchui.Default
	SwitchSmall   = switchui.Small
)

// Table
var (
	Table            = table.Table
	TableHeader      = table.Header
	TableBody        = table.Body
	TableFooter      = table.Footer
	TableRow         = table.Row
	TableHeaderCell  = table.HeaderCell
	TableCell        = table.Cell
	TableCellElement = table.CellElement
	TableCaption     = table.Caption
)

type TableProps = table.Props

// Tabs
var Tabs = tabs.Tabs

// Textarea
var Textarea = textarea.Textarea

type TextareaProps = textarea.Props

// Toast
var (
	ToastShow = toast.Show
	ToastHost = toast.Host
)

// Toggle
var Toggle = toggle.Toggle

type (
	ToggleProps   = toggle.Props
	ToggleVariant = toggle.Variant
	ToggleSize    = toggle.Size
)

const (
	ToggleDefault = toggle.Default
	ToggleOutline = toggle.Outline

	ToggleSizeDefault = toggle.SizeDefault
	ToggleSizeSM      = toggle.SizeSM
	ToggleSizeLG      = toggle.SizeLG
)

// Toggle Group
var (
	ToggleGroup            = togglegroup.Group
	ToggleGroupItem        = togglegroup.Item
	ToggleGroupItemContent = togglegroup.ItemContent
)

type (
	ToggleGroupProps       = togglegroup.Props
	ToggleGroupOrientation = togglegroup.Orientation
)

const (
	ToggleGroupHorizontal = togglegroup.Horizontal
	ToggleGroupVertical   = togglegroup.Vertical
)

// Tooltip
var (
	Tooltip         = tooltip.Tooltip
	TooltipWith     = tooltip.TooltipWith
	TooltipWithText = tooltip.TooltipWithText
)

// Trace
var (
	Trace            = trace.Trace
	TraceLine        = trace.Line
	TraceCollapsible = trace.Collapsible
)

type TraceStatus = trace.Status

const (
	TraceDone    = trace.Done
	TraceRunning = trace.Running
	TraceError   = trace.Error
	TracePending = trace.Pending
)

// Typography
var (
	H1         = typography.H1
	H2         = typography.H2
	H3         = typography.H3
	H4         = typography.H4
	H5         = typography.H5
	H6         = typography.H6
	P          = typography.P
	Lead       = typography.Lead
	Large      = typography.Large
	Small      = typography.Small
	Muted      = typography.Muted
	InlineCode = typography.InlineCode
	Blockquote = typography.Blockquote
)

// Check and radio items take a bool or a function reading signals.
func ContextMenuCheckItem(label string, checked any) ui.Element {
	if c, ok := checked.(bool); ok {
		return contextmenu.CheckItem(label, c)
	}
	if c, ok := checked.(func() bool); ok {
		return contextmenu.CheckItem(label, c)
	}
	return contextmenu.CheckItem(label, false)
}

func ContextMenuRadioItem(label string, selected any) ui.Element {
	if c, ok := selected.(bool); ok {
		return contextmenu.RadioItem(label, c)
	}
	if c, ok := selected.(func() bool); ok {
		return contextmenu.RadioItem(label, c)
	}
	return contextmenu.RadioItem(label, false)
}

func DropdownMenuCheckItem(label string, checked any) ui.Element {
	if c, ok := checked.(bool); ok {
		return dropdownmenu.CheckItem(label, c)
	}
	if c, ok := checked.(func() bool); ok {
		return dropdownmenu.CheckItem(label, c)
	}
	return dropdownmenu.CheckItem(label, false)
}

func DropdownMenuCheckItemWith(label string, checked any, p dropdownmenu.ItemProps) ui.Element {
	if c, ok := checked.(bool); ok {
		return dropdownmenu.CheckItemWith(label, c, p)
	}
	if c, ok := checked.(func() bool); ok {
		return dropdownmenu.CheckItemWith(label, c, p)
	}
	return dropdownmenu.CheckItemWith(label, false, p)
}

func DropdownMenuRadioItem(label string, selected any, p dropdownmenu.ItemProps) ui.Element {
	if c, ok := selected.(bool); ok {
		return dropdownmenu.RadioItem(label, c, p)
	}
	if c, ok := selected.(func() bool); ok {
		return dropdownmenu.RadioItem(label, c, p)
	}
	return dropdownmenu.RadioItem(label, false, p)
}

func MenubarCheckItem(label string, checked any) ui.Element {
	if c, ok := checked.(bool); ok {
		return menubar.CheckItem(label, c)
	}
	if c, ok := checked.(func() bool); ok {
		return menubar.CheckItem(label, c)
	}
	return menubar.CheckItem(label, false)
}

func MenubarRadioItem(label string, selected any, p menubar.ItemProps) ui.Element {
	if c, ok := selected.(bool); ok {
		return menubar.RadioItem(label, c, p)
	}
	if c, ok := selected.(func() bool); ok {
		return menubar.RadioItem(label, c, p)
	}
	return menubar.RadioItem(label, false, p)
}

// TableSelectedRow is table.SelectedRow, taking a bool or a function reading signals.
func TableSelectedRow[V ui.BoolValue](selected V, content func()) ui.Element {
	return table.SelectedRow(selected, content)
}
