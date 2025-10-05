package scenes

import (
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/controls"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/gui"
)

type PlayMenuController struct {
	scene *gscene.Scene
}

func NewPlayMenuController() *PlayMenuController {
	return &PlayMenuController{}
}

func (c *PlayMenuController) Init(ctx gscene.InitContext) {
	c.scene = ctx.Scene

	c.initUI()
}

func (c *PlayMenuController) initUI() {
	topRows := game.G.UI.NewTopLevelGridRows()

	panel := game.G.UI.NewPanel(gui.PanelConfig{
		MinWidth:  240,
		MinHeight: 100,
	})
	topRows.AddChild(panel)

	panelRows := game.G.UI.NewPanelGridRows(120)
	panel.AddChild(panelRows)

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text: "Select Difficulty",
		Font: assets.Font1,
	}))

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

	panelRows.AddChild(game.G.UI.NewButton(gui.ButtonConfig{
		Text: "🗡 LD stroll",
		OnClick: func() {
			c.startGame(0)
		},
	}))

	panelRows.AddChild(game.G.UI.NewButton(gui.ButtonConfig{
		Text: "🗡🗡 Tactics enjoyer",
		OnClick: func() {
			c.startGame(1)
		},
	}))

	panelRows.AddChild(game.G.UI.NewButton(gui.ButtonConfig{
		Text: "🗡🗡🗡 Fantasy general",
		OnClick: func() {
			c.startGame(2)
		},
	}))

	panelRows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

	panelRows.AddChild(game.G.UI.NewButton(gui.ButtonConfig{
		Text: "Back",
		OnClick: func() {
			game.ChangeScene(NewMainMenuController())
		},
	}))

	game.G.UI.Build(c.scene, topRows)
}

func (c *PlayMenuController) startGame(difficulty int) {
	session := game.G.Session

	session.Campaign = &dat.Campaign{
		Difficulty:    difficulty,
		RunesUnlocked: 1,
		Inventory:     &dat.Inventory{},
	}

	session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Candle"))
	session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Skull"))

	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Cursed Bone"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Cursed Bone"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Vampire Fang"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Vampire Fang"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Necklace of Faith"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Holy Dagger"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Holy Dagger"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Arcane Dust"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Arcane Dust"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Bomberry"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Fire Shards"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Greenberry"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Icicle"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Azurite"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Winter Essence"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Azurite"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Glyph of Wind"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Sylph Favor"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Lavium"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Lavium"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Lich Phylactery"))
	// session.Campaign.Inventory.PushIngredient(dat.GetIngredient("Lich Phylactery"))

	session.Campaign.Units = []*dat.UnitSlot{
		{},
	}

	game.ChangeScene(NewIntermissionController())
}

func (c *PlayMenuController) Update(delta float64) {
	if game.G.Input.ActionIsJustPressed(controls.ActionBack) {
		game.ChangeScene(NewMainMenuController())
	}
}
