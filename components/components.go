// Package components re-exports every shadcn-mygo component from one import:
// components.Button("Save", components.ButtonProps{}).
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
	"github.com/mingslife/shadcn-mygo/components/chainofthought"
	"github.com/mingslife/shadcn-mygo/components/chart"
	"github.com/mingslife/shadcn-mygo/components/chat"
	"github.com/mingslife/shadcn-mygo/components/checkbox"
	"github.com/mingslife/shadcn-mygo/components/checkpoint"
	"github.com/mingslife/shadcn-mygo/components/codeblock"
	"github.com/mingslife/shadcn-mygo/components/collapsible"
	"github.com/mingslife/shadcn-mygo/components/combobox"
	"github.com/mingslife/shadcn-mygo/components/command"
	"github.com/mingslife/shadcn-mygo/components/confirmation"
	"github.com/mingslife/shadcn-mygo/components/contextcard"
	"github.com/mingslife/shadcn-mygo/components/contextmenu"
	"github.com/mingslife/shadcn-mygo/components/datatable"
	"github.com/mingslife/shadcn-mygo/components/datepicker"
	"github.com/mingslife/shadcn-mygo/components/dialog"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/components/drawer"
	"github.com/mingslife/shadcn-mygo/components/dropdownmenu"
	"github.com/mingslife/shadcn-mygo/components/empty"
	"github.com/mingslife/shadcn-mygo/components/field"
	"github.com/mingslife/shadcn-mygo/components/filetree"
	"github.com/mingslife/shadcn-mygo/components/hovercard"
	"github.com/mingslife/shadcn-mygo/components/inlinecitation"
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
	"github.com/mingslife/shadcn-mygo/components/modelselector"
	"github.com/mingslife/shadcn-mygo/components/nativeselect"
	"github.com/mingslife/shadcn-mygo/components/navigationmenu"
	"github.com/mingslife/shadcn-mygo/components/pagination"
	"github.com/mingslife/shadcn-mygo/components/plan"
	"github.com/mingslife/shadcn-mygo/components/popover"
	"github.com/mingslife/shadcn-mygo/components/progress"
	"github.com/mingslife/shadcn-mygo/components/promptinput"
	"github.com/mingslife/shadcn-mygo/components/questionnaire"
	"github.com/mingslife/shadcn-mygo/components/queue"
	"github.com/mingslife/shadcn-mygo/components/radiogroup"
	"github.com/mingslife/shadcn-mygo/components/reasoning"
	"github.com/mingslife/shadcn-mygo/components/resizable"
	"github.com/mingslife/shadcn-mygo/components/scrollarea"
	"github.com/mingslife/shadcn-mygo/components/scrollfade"
	"github.com/mingslife/shadcn-mygo/components/selectui"
	"github.com/mingslife/shadcn-mygo/components/separator"
	"github.com/mingslife/shadcn-mygo/components/sheet"
	"github.com/mingslife/shadcn-mygo/components/shimmer"
	"github.com/mingslife/shadcn-mygo/components/sidebar"
	"github.com/mingslife/shadcn-mygo/components/skeleton"
	"github.com/mingslife/shadcn-mygo/components/slider"
	"github.com/mingslife/shadcn-mygo/components/sources"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/components/stacktrace"
	"github.com/mingslife/shadcn-mygo/components/subagent"
	"github.com/mingslife/shadcn-mygo/components/suggestion"
	"github.com/mingslife/shadcn-mygo/components/switchui"
	"github.com/mingslife/shadcn-mygo/components/table"
	"github.com/mingslife/shadcn-mygo/components/tabs"
	"github.com/mingslife/shadcn-mygo/components/task"
	"github.com/mingslife/shadcn-mygo/components/terminal"
	"github.com/mingslife/shadcn-mygo/components/testresults"
	"github.com/mingslife/shadcn-mygo/components/textarea"
	"github.com/mingslife/shadcn-mygo/components/toast"
	"github.com/mingslife/shadcn-mygo/components/toggle"
	"github.com/mingslife/shadcn-mygo/components/togglegroup"
	"github.com/mingslife/shadcn-mygo/components/tool"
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
	AvatarDefault = avatar.Default
	AvatarSmall   = avatar.Small
	AvatarLarge   = avatar.Large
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
var (
	Calendar                 = calendar.Calendar
	NewCalendarDropdownState = calendar.NewDropdownState
)

type CalendarProps = calendar.Props

type CalendarDropdownState = calendar.DropdownState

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
	NewComboboxState = combobox.NewState
)

type (
	ComboboxProps = combobox.Props
	ComboboxState = combobox.State
)

// Command
var (
	Command         = command.Command
	NewCommandState = command.NewState
	CommandGroup    = command.Group
	CommandItem     = command.Item
)

type (
	CommandProps = command.Props
	CommandState = command.State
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
	DropdownMenu          = dropdownmenu.Menu
	DropdownMenuItem      = dropdownmenu.Item
	DropdownMenuSubMenu   = dropdownmenu.SubMenu
	DropdownMenuSeparator = dropdownmenu.Separator
	DropdownMenuLabel     = dropdownmenu.Label
)

type (
	DropdownMenuProps     = dropdownmenu.Props
	DropdownMenuItemProps = dropdownmenu.ItemProps
)

// Empty
var Empty = empty.Empty

type EmptyProps = empty.Props

// Field
var (
	Field      = field.Field
	FieldGroup = field.Group
	FieldSet   = field.Set
)

type FieldProps = field.Props

// Hover Card
var HoverCard = hovercard.Card

type HoverCardProps = hovercard.Props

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
	ItemMedia       = item.Media
	ItemContent     = item.Content
	ItemTitle       = item.Title
	ItemDescription = item.Description
	ItemActions     = item.Actions
	ItemHeader      = item.Header
	ItemFooter      = item.Footer
	ItemSeparator   = item.Separator
)

type (
	ItemProps   = item.Props
	ItemVariant = item.Variant
	ItemGroup   = item.Group
	ItemSize    = item.Size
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
)

// Kbd
var (
	Kbd      = kbd.Kbd
	KbdGroup = kbd.Group
)

// Label
var (
	Label    = label.Label
	LabelFor = label.For
)

type LabelProps = label.Props

// Marker
var (
	Marker        = marker.Marker
	MarkerIcon    = marker.Icon
	MarkerContent = marker.Content
)

type MarkerVariant = marker.Variant

const (
	MarkerDefault   = marker.Default
	MarkerSeparator = marker.Separator
	MarkerBorder    = marker.Border
)

// Menubar
var (
	Menubar          = menubar.Bar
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
	Message        = message.Message
	MessageGroup   = message.Group
	MessageAvatar  = message.Avatar
	MessageContent = message.Content
	MessageHeader  = message.Header
	MessageFooter  = message.Footer
)

type MessageAlign = message.Align

const (
	MessageStart = message.Start
	MessageEnd   = message.End
)

// Message Scroller
var MessageScroller = messagescroller.Scroller

// Native Select
var NativeSelect = nativeselect.Select

type NativeSelectProps = nativeselect.Props

// Navigation Menu
var (
	NavigationMenu       = navigationmenu.Menu
	NavigationMenuLink   = navigationmenu.Link
	NavigationMenuColumn = navigationmenu.Column
)

type NavigationMenuItem = navigationmenu.Item

// Pagination
var Pagination = pagination.Pagination

type PaginationProps = pagination.Props

// Popover
var Popover = popover.Popover

type PopoverProps = popover.Props

// Progress
func Progress[V ui.FloatValue](value V) ui.Element {
	return progress.Progress(value)
}

// Questionnaire
var (
	Questionnaire         = questionnaire.Questionnaire
	NewQuestionnaireState = questionnaire.NewState
)

type (
	QuestionnaireQuestion = questionnaire.Question
	QuestionnaireState    = questionnaire.State
)

// Radio Group
var (
	RadioGroup     = radiogroup.Group
	RadioGroupItem = radiogroup.Item
)

type RadioGroupProps = radiogroup.Props

// Resizable
var (
	ResizableGroup      = resizable.Group
	ResizablePane       = resizable.Pane
	ResizableHandleIcon = resizable.HandleIcon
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

type SelectProps = selectui.Props

// Separator
var Separator = separator.Separator

type SeparatorOrientation = separator.Orientation

const (
	SeparatorHorizontal = separator.Horizontal
	SeparatorVertical   = separator.Vertical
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
)

type (
	SidebarProps     = sidebar.Props
	SidebarItemProps = sidebar.ItemProps
)

// Skeleton
var Skeleton = skeleton.Skeleton

// Slider
var Slider = slider.Slider

type SliderProps = slider.Props

// Spinner
var Spinner = spinner.Spinner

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
	TableSelectedRow = table.SelectedRow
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
	ToggleGroup     = togglegroup.Group
	ToggleGroupItem = togglegroup.Item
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
var Tooltip = tooltip.Tooltip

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

func ContextMenuCheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	return contextmenu.CheckItem(label, checked)
}

func DropdownMenuCheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	return dropdownmenu.CheckItem(label, checked)
}

func MenubarCheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	return menubar.CheckItem(label, checked)
}

// Drawer
var (
	Drawer       = drawer.Drawer
	DrawerHeader = drawer.Header
	DrawerFooter = drawer.Footer
)

type (
	DrawerProps = drawer.Props
	DrawerSide  = drawer.Side
)

const (
	DrawerBottom = drawer.Bottom
	DrawerTop    = drawer.Top
	DrawerLeft   = drawer.Left
	DrawerRight  = drawer.Right
)

// Scroll Fade
var ScrollFade = scrollfade.ScrollFade

type ScrollFadeProps = scrollfade.Props

// Shimmer
var Shimmer = shimmer.Shimmer

type ShimmerProps = shimmer.Props

// Chain of Thought
var (
	ChainOfThought              = chainofthought.ChainOfThought
	ChainOfThoughtStep          = chainofthought.Step
	ChainOfThoughtSearchResults = chainofthought.SearchResults
)

type ChainOfThoughtStepStatus = chainofthought.StepStatus

const (
	ChainOfThoughtComplete = chainofthought.Complete
	ChainOfThoughtActive   = chainofthought.Active
	ChainOfThoughtPending  = chainofthought.Pending
)

// Chat
var (
	Chat       = chat.Chat
	ChatHeader = chat.Header
	ChatBody   = chat.Body
	ChatFooter = chat.Footer
)

type ChatProps = chat.Props

// Checkpoint
var (
	Checkpoint       = checkpoint.Checkpoint
	CheckpointAction = checkpoint.Action
)

type CheckpointProps = checkpoint.Props

// Confirmation
var Confirmation = confirmation.Confirmation

type (
	ConfirmationProps = confirmation.Props
	ConfirmationState = confirmation.State
)

const (
	ConfirmationPending  = confirmation.Pending
	ConfirmationApproved = confirmation.Approved
	ConfirmationRejected = confirmation.Rejected
)

// Context (AI Elements)
var ContextCard = contextcard.Context

type ContextUsage = contextcard.Usage

// File Tree
var (
	FileTree       = filetree.FileTree
	FileTreeFolder = filetree.Folder
	FileTreeFile   = filetree.File
)

// Inline Citation
var InlineCitation = inlinecitation.InlineCitation

type InlineCitationSource = inlinecitation.Source

// Model Selector
var ModelSelector = modelselector.ModelSelector

type (
	ModelSelectorModel = modelselector.Model
	ModelSelectorProps = modelselector.Props
)

// Plan
var Plan = plan.Plan

type PlanProps = plan.Props

// Prompt Input
var PromptInput = promptinput.PromptInput

type PromptInputProps = promptinput.Props

// Queue
var (
	Queue        = queue.Queue
	QueueSection = queue.Section
	QueueItem    = queue.Item
)

// Reasoning
var Reasoning = reasoning.Reasoning

type ReasoningProps = reasoning.Props

// Sources
var Sources = sources.Sources

type SourceItem = sources.Source

// Stack Trace
var StackTrace = stacktrace.StackTrace

type (
	StackTraceFrame = stacktrace.Frame
	StackTraceProps = stacktrace.Props
)

// Subagent
var Subagent = subagent.Subagent

type (
	SubagentProps  = subagent.Props
	SubagentStatus = subagent.Status
)

const (
	SubagentRunning = subagent.Running
	SubagentDone    = subagent.Done
	SubagentError   = subagent.Error
)

// Suggestion
var (
	Suggestions = suggestion.Suggestions
	Suggestion  = suggestion.Suggestion
)

// Task
var (
	Task     = task.Task
	TaskItem = task.Item
	TaskFile = task.File
)

// Terminal
var Terminal = terminal.Terminal

type TerminalProps = terminal.Props

// Test Results
var TestResults = testresults.TestResults

type (
	TestResultsSuite  = testresults.Suite
	TestResultsCase   = testresults.Case
	TestResultsStatus = testresults.Status
)

const (
	TestPassed  = testresults.Passed
	TestFailed  = testresults.Failed
	TestSkipped = testresults.Skipped
)

// Tool
var Tool = tool.Tool

type (
	ToolProps = tool.Props
	ToolState = tool.State
)

const (
	ToolPending   = tool.Pending
	ToolRunning   = tool.Running
	ToolCompleted = tool.Completed
	ToolError     = tool.Error
)
