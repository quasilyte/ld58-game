package gui

import "github.com/ebitenui/ebitenui/widget"

func (b *Builder) NewTopLevelGridRows() *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.Layout(
			widget.NewGridLayout(
				widget.GridLayoutOpts.Columns(1),
				widget.GridLayoutOpts.Spacing(8, 8),
			),
		),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)
}

func (b *Builder) NewPanelGridRows(minWidth int) *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.Layout(
			widget.NewGridLayout(
				widget.GridLayoutOpts.Columns(1),
				widget.GridLayoutOpts.Spacing(8, 8),
				widget.GridLayoutOpts.DefaultStretch(true, false),
			),
		),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionStart,
			}),
			widget.WidgetOpts.MinSize(minWidth, 0),
		),
	)
}

func (b *Builder) NewTextGridRows(minWidth int) *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.Layout(
			widget.NewGridLayout(
				widget.GridLayoutOpts.Columns(1),
				widget.GridLayoutOpts.Spacing(8, 2),
				widget.GridLayoutOpts.DefaultStretch(true, false),
			),
		),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionStart,
			}),
			widget.WidgetOpts.MinSize(minWidth, 0),
		),
	)
}

type HRowGridContainerConfig struct {
	MinWidth   int
	ColSpacing int
	RowSpacing int
	Columns    int
	ColScale   []bool
	LayoutData any
}

func (b *Builder) NewHRowGridContainer(config HRowGridContainerConfig) *widget.Container {
	ld := config.LayoutData
	if ld == nil {
		ld = widget.AnchorLayoutData{
			StretchHorizontal:  true,
			HorizontalPosition: widget.AnchorLayoutPositionCenter,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		}
	}
	return widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(ld),
		),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(config.MinWidth, 0)),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(config.Columns),
			widget.GridLayoutOpts.Stretch(config.ColScale, []bool{true}),
			widget.GridLayoutOpts.Spacing(config.ColSpacing, config.RowSpacing),
		)),
	)
}
