package scenes

import (
	"fmt"
	"os"
	"runtime"

	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/gui"
)

type MainMenuController struct {
	scene *gscene.Scene
}

func NewMainMenuController() *MainMenuController {
	return &MainMenuController{}
}

func (c *MainMenuController) Init(ctx gscene.InitContext) {
	c.scene = ctx.Scene

	c.initUI()

	{
		uses := map[string]int{}
		collisions := map[uint64]int{}
		for _, a := range dat.UnitArchetypeList {
			for _, ing := range a.Recipe.Elements {
				uses[ing.Name()]++
			}
			collisions[a.Recipe.Mask]++
		}

		for name, n := range uses {
			fmt.Printf("%s: %d\n", name, n)
		}
		for _, n := range collisions {
			if n > 1 {
				panic("collision!")
			}
		}

	}
}

func (c *MainMenuController) initUI() {
	topRows := game.G.UI.NewTopLevelGridRows()

	panel := game.G.UI.NewPanel(gui.PanelConfig{
		MinWidth:  240,
		MinHeight: 100,
	})
	topRows.AddChild(panel)

	panelRows := game.G.UI.NewPanelGridRows(120)
	panel.AddChild(panelRows)

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text: dat.GameTitle,
		Font: assets.Font2,
	}))

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

	panelRows.AddChild(game.G.UI.NewButton(gui.ButtonConfig{
		Text: "Play",
		OnClick: func() {
			game.ChangeScene(NewPlayMenuController())
		},
	}))

	{
		b := game.G.UI.NewButton(gui.ButtonConfig{Text: "Settings"})
		b.GetWidget().Disabled = true
		panelRows.AddChild(b)
	}

	{
		b := game.G.UI.NewButton(gui.ButtonConfig{
			Text: "Credits",
		})
		b.GetWidget().Disabled = true
		panelRows.AddChild(b)
	}

	if runtime.GOARCH != "wasm" {
		panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

		panelRows.AddChild(game.G.UI.NewButton(gui.ButtonConfig{
			Text: "Exit",
			OnClick: func() {
				os.Exit(0)
			},
		}))
	}

	game.G.UI.Build(c.scene, topRows)
}

func (c *MainMenuController) Update(delta float64) {}
