package scenes

import (
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/scenes/combat"
)

func enterCombat() {
	{
		live := game.G.Session.Campaign.Units[:0]
		for _, u := range game.G.Session.Campaign.Units {
			if u.Archetype == nil {
				if len(u.Ingredients) > 0 {
					game.G.Session.Campaign.Inventory.Ingredients = append(game.G.Session.Campaign.Inventory.Ingredients, u.Ingredients...)
				}
				continue
			}
			live = append(live, u)
		}
		game.G.Session.Campaign.Units = live
	}

	mission := game.G.Session.Mission()
	combatController := combat.NewController(combat.ControllerConfig{
		Template: mission.Combat,
		Back:     NewIntermissionController(),
	})
	game.ChangeScene(combatController)
}
