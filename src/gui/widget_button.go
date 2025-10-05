package gui

import (
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/styles"
)

type buttonDefaults struct {
	image      *widget.ButtonImage
	padding    widget.Insets
	textColors *widget.ButtonTextColor
}

func (b *Builder) loadButtonWidget() {
	disabled := loadNineSliced(b.loader, assets.ImageUIButtonDisabled, 5, 5)
	idle := loadNineSliced(b.loader, assets.ImageUIButtonIdle, 5, 5)
	hover := loadNineSliced(b.loader, assets.ImageUIButtonHover, 5, 5)
	pressed := loadNineSliced(b.loader, assets.ImageUIButtonPressed, 5, 5)
	buttonPadding := widget.Insets{
		Left:   8,
		Right:  8,
		Top:    6,
		Bottom: 8,
	}
	b.button = &buttonDefaults{
		image: &widget.ButtonImage{
			Idle:     idle,
			Hover:    hover,
			Pressed:  pressed,
			Disabled: disabled,
		},
		padding: buttonPadding,
		textColors: &widget.ButtonTextColor{
			Idle:     styles.NormalTextColor.Color(),
			Disabled: styles.DisabledTextColor.Color(),
		},
	}
}

type ButtonConfig struct {
	Text       string
	OnClick    func()
	Tooltip    func() AnyWidget
	MinWidth   int
	MinHeight  int
	Font       *text.GoXFace
	LayoutData any
}

func (b *Builder) NewButton(config ButtonConfig) *widget.Button {
	ff := config.Font
	if ff == nil {
		ff = assets.Font1
	}

	defaults := b.button

	colors := b.button.textColors
	padding := defaults.padding
	options := []widget.ButtonOpt{
		widget.ButtonOpts.Image(defaults.image),
	}

	if config.Text != "" {
		options = append(options,
			widget.ButtonOpts.Text(config.Text, ff, colors),
			widget.ButtonOpts.TextPadding(padding))
	}

	if strings.Contains(config.Text, "[color=") {
		options = append(options, widget.ButtonOpts.TextProcessBBCode(true))
	}

	options = append(options, widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
		if config.OnClick != nil {
			config.OnClick()
		}
	}))

	if config.MinWidth != 0 || config.MinHeight != 0 {
		options = append(options, widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(config.MinWidth, config.MinHeight)))
	}

	if config.Tooltip != nil {
		needRefresh := true // Need to create it first, so start with true
		options = append(options, widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.CursorExitHandler(func(args *widget.WidgetCursorExitEventArgs) {
				needRefresh = true
			}),
		))
		tooltipPanel := b.NewPanel(PanelConfig{})
		var content AnyWidget
		tt := widget.NewToolTip(
			widget.ToolTipOpts.Content(tooltipPanel),
			widget.ToolTipOpts.ToolTipUpdater(func(c *widget.Container) {
				if needRefresh {
					needRefresh = false
					content = config.Tooltip()
					c.RemoveChildren() // Make it re-entrant
					c.AddChild(content)
				}
			}),
		)
		options = append(options, widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.ToolTip(tt),
		))
	}

	buttonWidget := widget.NewButton(options...)
	return buttonWidget
}

type IconButtonConfig struct {
	Icon       *ebiten.Image
	OnClick    func()
	Tooltip    func() AnyWidget
	MinWidth   int
	MinHeight  int
	Font       *text.GoXFace
	LayoutData any
}

type IconButton struct {
	Button *widget.Button
	Root   *widget.Container
}

func (b *Builder) NewIconButton(config IconButtonConfig) IconButton {
	button := b.NewButton(ButtonConfig{
		OnClick:    config.OnClick,
		Tooltip:    config.Tooltip,
		MinWidth:   config.MinWidth,
		MinHeight:  config.MinHeight,
		LayoutData: config.LayoutData,
	})

	combo := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewStackedLayout()))
	combo.GetWidget().LayoutData = config.LayoutData

	iconWidget := widget.NewGraphic(widget.GraphicOpts.Image(config.Icon))

	combo.AddChild(button)
	combo.AddChild(iconWidget)

	return IconButton{
		Button: button,
		Root:   combo,
	}
}
