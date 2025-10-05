package combat

import (
	"strconv"

	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/gui"
	"github.com/quasilyte/ld58-game/src/scenes/common"
)

type rewardController struct {
	rewardLevel int
	back        gscene.Controller
}

func newRewardController(back gscene.Controller, rewardLevel int) *rewardController {
	return &rewardController{
		back:        back,
		rewardLevel: rewardLevel,
	}
}

func (c *rewardController) Init(ctx gscene.InitContext) {
	topRows := game.G.UI.NewTopLevelGridRows()

	panel := game.G.UI.NewPanel(gui.PanelConfig{})
	topRows.AddChild(panel)

	panelRows := game.G.UI.NewPanelGridRows(0)
	panel.AddChild(panelRows)

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text: "Victory!",
		Font: assets.Font1,
	}))
	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text: "Choose your reward",
		Font: assets.FontTiny,
	}))

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

	ingPicker := gmath.NewRandPicker[*dat.Ingredient](&game.G.Rand)
	for _, ing := range dat.IngredientList {
		chance := 1.0 - (float64(ing.Level-1) * 0.125)
		ingPicker.AddOption(ing, chance)
	}

	// level | num ing | num sets |
	// 1     | 2       | 3        |
	// 2     | 3       | 3        |
	// 3     | 3       | 4        |
	// 4     | 4       | 4        |

	numIngredients := 2
	switch c.rewardLevel {
	case 2, 3:
		numIngredients = 3
	case 4:
		numIngredients = 4
	}
	numSets := 3
	if c.rewardLevel >= 3 {
		numSets = 4
	}
	rewardSetList := make([][]*dat.Ingredient, numSets)
	for i := range rewardSetList {
		list := make([]*dat.Ingredient, numIngredients)
		for j := range list {
			list[j] = ingPicker.Pick()
		}
		rewardSetList[i] = list
	}

	rewardCols := game.G.UI.NewHRowGridContainer(gui.HRowGridContainerConfig{
		Columns:    numSets,
		ColSpacing: 40,
	})

	panelRows.AddChild(rewardCols)

	for i, list := range rewardSetList {
		rewardSetRows := game.G.UI.NewTextGridRows(0)
		for _, ing := range list {
			b := game.G.UI.NewIconButton(gui.IconButtonConfig{
				Icon:    game.G.Loader.LoadImage(ing.Icon).Data,
				Tooltip: common.IngredientTooltip(ing),
			})
			b.Button.GetWidget().Disabled = true
			rewardSetRows.AddChild(b.Root)
		}

		accept := game.G.UI.NewButton(gui.ButtonConfig{
			Text: strconv.Itoa(i + 1),
			OnClick: func() {
				game.G.Session.Campaign.Inventory.Ingredients = append(game.G.Session.Campaign.Inventory.Ingredients, list...)
				game.ChangeScene(c.back)
			},
		})
		rewardSetRows.AddChild(accept)

		rewardCols.AddChild(rewardSetRows)
	}

	game.G.UI.Build(ctx.Scene, topRows)
}

func (c *rewardController) Update(delta float64) {}
