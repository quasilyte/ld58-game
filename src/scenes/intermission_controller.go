package scenes

import (
	"fmt"

	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/controls"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/gui"
	"github.com/quasilyte/ld58-game/src/styles"
)

type IntermissionController struct {
	scene *gscene.Scene
}

func NewIntermissionController() *IntermissionController {
	return &IntermissionController{}
}

func (c *IntermissionController) Init(ctx gscene.InitContext) {
	c.scene = ctx.Scene

	c.initUI()
}

func (c *IntermissionController) initUI() {
	topRows := game.G.UI.NewTopLevelGridRows()

	mission := game.G.Session.Mission()

	panel := game.G.UI.NewPanel(gui.PanelConfig{
		MinWidth:  240,
		MinHeight: 100,
	})
	topRows.AddChild(panel)

	panelRows := game.G.UI.NewPanelGridRows(120)
	panel.AddChild(panelRows)

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text: mission.IntermissionTitle,
		Font: assets.Font1,
	}))
	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text:  fmt.Sprintf("Mission %d/%d", game.G.Session.Campaign.Mission+1, len(dat.MissionList)),
		Color: styles.ImportantTextColor.Color(),
		Font:  assets.FontTiny,
	}))

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text: mission.IntermissionText,
		Font: assets.FontTiny,
	}))

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

	panelRows.AddChild(game.G.UI.NewButton(gui.ButtonConfig{
		Text: "Start",
		OnClick: func() {
			c.start()
		},
	}))

	game.G.UI.Build(c.scene, topRows)
}

func (c *IntermissionController) start() {
	mission := game.G.Session.Mission()
	if !mission.SkipRoster {
		game.ChangeScene(NewRosterController())
		return
	}
	enterCombat()
}

func (c *IntermissionController) Update(delta float64) {
	if game.G.Input.ActionIsJustPressed(controls.ActionConfirm) {
		c.start()
	}
}
