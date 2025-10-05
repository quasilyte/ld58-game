package scenes

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	graphics "github.com/quasilyte/ebitengine-graphics"
	resource "github.com/quasilyte/ebitengine-resource"
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/gslices"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/controls"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/gui"
	"github.com/quasilyte/ld58-game/src/scenes/common"
	"github.com/quasilyte/ld58-game/src/styles"
)

type RosterController struct {
	scene *gscene.Scene

	stats     *dat.UnitStatsContainer
	archetype *dat.UnitArchetype
	slot      *dat.UnitSlot

	scaledPreview *ebiten.Image

	unitStatRows *widget.Container

	initialized bool

	circleRotation gmath.Rad
	runeCircle     *graphics.Circle

	runeIndex   int
	runeButtons []*widget.Button

	ingredientQueue *widget.Container
	unitTitle       *widget.Text

	confirmButton *widget.Button
	inventoryGrid *widget.Container
}

func NewRosterController() *RosterController {
	return &RosterController{}
}

func (c *RosterController) Init(ctx gscene.InitContext) {
	c.scene = ctx.Scene

	c.scaledPreview = ebiten.NewImage(24*2, 24*2)

	for len(game.G.Session.Campaign.Units) < 6 {
		game.G.Session.Campaign.Units = append(game.G.Session.Campaign.Units, &dat.UnitSlot{})
	}

	c.initUI()

	r := 20.0
	c.runeCircle = graphics.NewCircle(r)
	c.runeCircle.SetVisibility(false)
	c.runeCircle.SetOutlineWidth(2)
	c.runeCircle.SetOutlineColorScale(styles.SelectionColor)
	numDashes := float64(6)
	dashLen := float64(10)
	c.runeCircle.SetOutlineDash(dashLen, (r/numDashes*math.Pi)+(r/numDashes*math.Pi-dashLen))
	c.runeCircle.Rotation = &c.circleRotation
	c.scene.AddGraphics(c.runeCircle, 1)

	c.selectRune(0)
}

func (c *RosterController) selectRune(i int) {
	c.runeIndex = i
	c.slot = game.G.Session.Campaign.Units[i]
	c.updateGrids()
}

func (c *RosterController) initUI() {
	topRows := game.G.UI.NewTopLevelGridRows()

	c.unitStatRows = game.G.UI.NewTextGridRows(0)

	topCols := game.G.UI.NewHRowGridContainer(gui.HRowGridContainerConfig{
		Columns:    2,
		ColSpacing: 8,
	})
	topRows.AddChild(topCols)

	rightRows := game.G.UI.NewPanelGridRows(0)

	{
		anchor := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		)
		cols := game.G.UI.NewHRowGridContainer(gui.HRowGridContainerConfig{
			Columns:    2,
			ColSpacing: 8,
		})
		b := game.G.UI.NewIconButton(gui.IconButtonConfig{
			Icon:      c.scaledPreview,
			MinWidth:  90,
			MinHeight: 90,
		})
		cols.AddChild(b.Root)
		// c.setPreviewImage(assets.ImageUnitElfScout)
		b.Button.GetWidget().Disabled = true
		{
			info := game.G.UI.NewButton(gui.ButtonConfig{
				Text: "Book\nOf\nRituals",
				Font: assets.FontTiny,
				Tooltip: func() gui.AnyWidget {
					rows := game.G.UI.NewTextGridRows(0)
					rows.AddChild(game.G.UI.NewText(gui.TextConfig{
						Text: "How to summon a minion",
						Font: assets.Font1,
					}))
					rows.AddChild(game.G.UI.NewText(gui.TextConfig{Text: "\n"}))

					for _, a := range dat.UnitArchetypeList {
						if a.Name == "" {
							continue
						}
						s := fmt.Sprintf("%s %s\n", a.Name, a.Recipe.Signature())
						rows.AddChild(game.G.UI.NewText(gui.TextConfig{
							Text:      s,
							Font:      assets.FontTiny,
							AlignLeft: true,
						}))
					}

					rows.AddChild(game.G.UI.NewText(gui.TextConfig{Text: "\n"}))
					{
						s := strings.Join([]string{
							"[color=#0c61b7]● Water[/color]",
							"[color=#a10e02]● Fire[/color]",
							"[color=#747919]● Air[/color]",
							"[color=#9e65d2]● Death[/color]",
							"[color=#458190]● Life[/color]",
						}, " ")
						rows.AddChild(game.G.UI.NewText(gui.TextConfig{
							Text:  s,
							Color: styles.ImportantTextColor.Color(),
						}))
					}

					rows.AddChild(game.G.UI.NewText(gui.TextConfig{Text: "\n"}))
					rows.AddChild(game.G.UI.NewText(gui.TextConfig{
						Text:  "Some servitors have more than one recipe...",
						Color: styles.ImportantTextColor.Color(),
					}))

					return rows
				},
			})
			cols.AddChild(info)
		}
		anchor.AddChild(cols)
		rightRows.AddChild(anchor)
	}

	{
		statsPanel := game.G.UI.NewPanel(gui.PanelConfig{
			MinWidth:  240,
			MinHeight: 306,
		})
		statRows := game.G.UI.NewPanelGridRows(0)
		statRows.GetWidget().LayoutData = widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionCenter,
			VerticalPosition:   widget.AnchorLayoutPositionStart,
			StretchHorizontal:  true,
		}
		statsPanel.AddChild(statRows)
		c.unitTitle = game.G.UI.NewText(gui.TextConfig{
			Text:        "?",
			ForceBBCode: true,
		})
		statRows.AddChild(c.unitTitle)
		statRows.AddChild(c.unitStatRows)
		rightRows.AddChild(statsPanel)
	}

	craftRows := game.G.UI.NewPanelGridRows(0)
	topCols.AddChild(craftRows)
	topCols.AddChild(rightRows)

	ingredientQueuePanel := game.G.UI.NewPanel(gui.PanelConfig{})
	ingredientPanelRows := game.G.UI.NewPanelGridRows(0)
	ingredientQueuePanel.AddChild(ingredientPanelRows)
	c.ingredientQueue = game.G.UI.NewHRowGridContainer(gui.HRowGridContainerConfig{
		ColSpacing: 4,
		Columns:    6,
	})
	ingredientPanelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text: "Ritual Ingredients",
	}))
	ingredientPanelRows.AddChild(c.ingredientQueue)
	craftRows.AddChild(ingredientQueuePanel)

	inventoryPanel := game.G.UI.NewPanel(gui.PanelConfig{})
	inventoryPanelRows := game.G.UI.NewPanelGridRows(0)
	inventoryPanel.AddChild(inventoryPanelRows)
	c.inventoryGrid = game.G.UI.NewHRowGridContainer(gui.HRowGridContainerConfig{
		ColSpacing: 4,
		RowSpacing: 4,
		Columns:    6,
	})
	inventoryPanelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text: "Inventory",
	}))
	inventoryPanelRows.AddChild(c.inventoryGrid)
	craftRows.AddChild(inventoryPanel)

	if game.G.Session.Campaign.RunesUnlocked > 1 {
		colsAnchor := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
		cols := game.G.UI.NewHRowGridContainer(gui.HRowGridContainerConfig{
			Columns:    6,
			ColSpacing: 8,
			LayoutData: widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			},
		})
		colsAnchor.AddChild(cols)
		for i := 0; i < 6; i++ {
			runeButton := game.G.UI.NewButton(gui.ButtonConfig{
				Text: strconv.Itoa(i + 1),
				OnClick: func() {
					c.selectRune(i)
				},
			})
			if i >= game.G.Session.Campaign.RunesUnlocked {
				runeButton.GetWidget().Disabled = true
			}
			c.runeButtons = append(c.runeButtons, runeButton)
			cols.AddChild(runeButton)
		}
		craftRows.AddChild(colsAnchor)
	}

	c.confirmButton = game.G.UI.NewButton(gui.ButtonConfig{
		Text: "Confirm",
		OnClick: func() {
			mission := game.G.Session.Mission()
			if mission.Combat == nil {
				if mission.PostHook != nil {
					mission.PostHook(game.G.Session.Campaign)
				}
				game.G.Session.Campaign.Mission++
				game.ChangeScene(NewIntermissionController())
				return
			}
			enterCombat()
		},
	})
	craftRows.AddChild(c.confirmButton)

	game.G.UI.Build(c.scene, topRows)
}

func (c *RosterController) recalcUnitSlot() {
	mask := uint64(0)
	for _, ing := range c.slot.Ingredients {
		mask |= uint64(1 << ing.Element)
		mask <<= 8
	}
	c.slot.Archetype = nil
	for _, a := range dat.UnitArchetypeList {
		if a.Recipe.Mask == mask {
			if a.AliasFor != "" {
				a = gslices.FindFunc(dat.UnitArchetypeList, func(a2 *dat.UnitArchetype) bool {
					return a.AliasFor == a2.Name
				})
			}
			c.slot.Archetype = a
			break
		}
	}
	if c.archetype != c.slot.Archetype || c.slot.Archetype == nil {
		c.archetype = c.slot.Archetype
		c.updateUnitPreview()
	}

	numUnits := 0
	for _, slot := range game.G.Session.Campaign.Units {
		if slot.Archetype != nil {
			numUnits++
		}
	}
	c.confirmButton.GetWidget().Disabled = numUnits == 0
}

func (c *RosterController) updateUnitPreview() {
	c.unitStatRows.RemoveChildren()

	if c.slot.Archetype == nil {
		c.unitTitle.Label = "(bad ingredients combination)"
		c.scaledPreview.Clear()
		return
	}
	c.unitTitle.Label = c.slot.Archetype.Name + " " + c.archetype.Recipe.Signature()
	c.setPreviewImage(c.slot.Archetype.Image)

	c.stats = c.slot.CalcStats()
	if c.stats.RegenHP == 0 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("HP: %d", c.stats.MaxHP),
			AlignLeft: true,
		}))
	} else {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("HP: %d (%+d/turn)", c.stats.MaxHP, c.stats.RegenHP),
			AlignLeft: true,
		}))
	}

	c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text:      fmt.Sprintf("Speed: %d %s", c.stats.BaseSpeed, strings.Repeat("🗡", c.stats.AttackCost)),
		AlignLeft: true,
	}))
	c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text:      fmt.Sprintf("Wait: %d rounds", c.stats.WaitRecovery),
		AlignLeft: true,
	}))
	if c.stats.AttackRange == 1 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Attack: %s %d (melee)", strings.Repeat("○", c.stats.AttackRecovery), c.stats.Attack),
			AlignLeft: true,
		}))
	} else {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Attack: %s %d (range %d)", strings.Repeat("○", c.stats.AttackRecovery), c.stats.Attack, c.stats.AttackRange),
			AlignLeft: true,
		}))
	}

	c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

	if c.stats.Lifesteal > 0 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%d%% lifesteal", int(100*c.stats.Lifesteal)),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if c.stats.HolyAttack > 0 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("+%d Attack vs Death", c.stats.HolyAttack),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	pickColor := func(v int) graphics.ColorScale {
		if v > 0 {
			return styles.ImportantTextColor
		}
		return styles.RedTextColor
	}
	if c.stats.AirResist != 0 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%+d armor against Air", c.stats.AirResist),
			AlignLeft: true,
			Color:     pickColor(c.stats.AirResist).Color(),
		}))
	}
	if c.stats.Armor != 0 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%d global damage reduction", c.stats.Armor),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if c.stats.FireResist != 0 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%+d armor against Fire", c.stats.FireResist),
			AlignLeft: true,
			Color:     pickColor(c.stats.FireResist).Color(),
		}))
	}
	if c.stats.WaterResist != 0 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%+d armor against Water", c.stats.WaterResist),
			AlignLeft: true,
			Color:     pickColor(c.stats.WaterResist).Color(),
		}))
	}
	if c.stats.ApplySlow > 0 {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Applies slow (%d turns)", c.stats.ApplySlow),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if c.stats.Forester {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Fast forest movement"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if c.stats.Mountainer {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Fast mountain movement"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if c.stats.Flying {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Flying - unrestricted movement"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}

	switch c.stats.AttackArea {
	case dat.AttackAreaAround:
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Attacks damage all surrounding tiles"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	case dat.AttackAreaRow:
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Also damages left and right tiles"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}

	if c.stats.Archer {
		c.unitStatRows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      "50% melee damage penalty",
			AlignLeft: true,
			Color:     styles.RedTextColor.Color(),
		}))
	}
}

func (c *RosterController) setPreviewImage(id resource.ImageID) {
	c.scaledPreview.Clear()
	img := game.G.Loader.LoadImage(id).Data
	var opts ebiten.DrawImageOptions
	opts.GeoM.Scale(2, 2)
	c.scaledPreview.DrawImage(img, &opts)
}

func (c *RosterController) updateGrids() {
	gslices.SortFunc(game.G.Session.Campaign.Inventory.Ingredients, func(x, y *dat.Ingredient) bool {
		if x.Element != y.Element {
			return x.Element < y.Element
		}
		if x.Level != y.Level {
			return x.Level < y.Level
		}
		return x.Name > y.Name
	})
	c.fillIngredientQueue()
	c.fillInventory()
	c.recalcUnitSlot()
}

func (c *RosterController) ingredientTooltip(ing *dat.Ingredient) func() gui.AnyWidget {
	return common.IngredientTooltip(ing)
}

func (c *RosterController) fillIngredientQueue() {
	c.ingredientQueue.RemoveChildren()

	maxItems := 6

	for i, ing := range c.slot.Ingredients {
		b := game.G.UI.NewIconButton(gui.IconButtonConfig{
			Icon:      game.G.Loader.LoadImage(ing.Icon).Data,
			MinWidth:  32,
			MinHeight: 32,
			Tooltip:   c.ingredientTooltip(ing),
			OnClick: func() {
				gslices.DeleteAt(&c.slot.Ingredients, i)
				game.G.Session.Campaign.Inventory.Ingredients = append(game.G.Session.Campaign.Inventory.Ingredients, ing)
				c.updateGrids()
			},
		})
		c.ingredientQueue.AddChild(b.Root)
	}

	// Pad the rest.
	n := len(c.slot.Ingredients)
	for n < maxItems {
		b := game.G.UI.NewButton(gui.ButtonConfig{
			MinWidth:  32,
			MinHeight: 32,
		})
		b.GetWidget().Disabled = true
		c.ingredientQueue.AddChild(b)
		n++
	}
}

func (c *RosterController) fillInventory() {
	c.inventoryGrid.RemoveChildren()

	maxItems := 5 * 6

	for i, ing := range game.G.Session.Campaign.Inventory.Ingredients {
		b := game.G.UI.NewIconButton(gui.IconButtonConfig{
			Icon:      game.G.Loader.LoadImage(ing.Icon).Data,
			MinWidth:  32,
			MinHeight: 32,
			Tooltip:   c.ingredientTooltip(ing),
			OnClick: func() {
				if len(c.slot.Ingredients) >= 6 {
					return
				}
				gslices.DeleteAt(&game.G.Session.Campaign.Inventory.Ingredients, i)
				c.slot.Ingredients = append(c.slot.Ingredients, ing)
				c.updateGrids()
			},
		})
		c.inventoryGrid.AddChild(b.Root)
	}

	// Pad the rest.
	n := len(game.G.Session.Campaign.Inventory.Ingredients)
	for n < maxItems {
		b := game.G.UI.NewButton(gui.ButtonConfig{
			MinWidth:  32,
			MinHeight: 32,
		})
		b.GetWidget().Disabled = true
		c.inventoryGrid.AddChild(b)
		n++
	}
}

func (c *RosterController) Update(delta float64) {
	c.circleRotation += gmath.Rad(delta)

	if len(c.runeButtons) > 0 {
		pos := c.runeButtons[c.runeIndex].GetWidget().Rect.Min
		if pos == (image.Point{}) {
			return
		}
		c.runeCircle.SetVisibility(true)
		c.runeCircle.Pos.Offset = gmath.VecFromStd(pos).Add(gmath.Vec{X: 12, Y: 15})
	}

	if game.G.Input.ActionIsJustPressed(controls.ActionConfirm) {
		if !c.confirmButton.GetWidget().Disabled {
			c.confirmButton.Click()
		}
	}
}
