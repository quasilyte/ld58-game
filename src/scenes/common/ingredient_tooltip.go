package common

import (
	"fmt"
	"strings"

	graphics "github.com/quasilyte/ebitengine-graphics"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/gui"
)

func IngredientTooltip(ing *dat.Ingredient) func() gui.AnyWidget {
	return func() gui.AnyWidget {
		rows := game.G.UI.NewTextGridRows(0)
		clrCode := graphics.FormatRGB(ing.Element.Color().Color())
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text: ing.Name + " ([color=#" + clrCode + "]" + ing.Element.Name() + "[/color])",
		}))
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{}))
		for _, bonus := range ing.BaseBonuses {
			format := strings.ReplaceAll(bonus.Template.Description, "[b]", "[color=#0ba602]")
			format = strings.ReplaceAll(format, "[r]", "[color=#e42727]")
			format = strings.ReplaceAll(format, "[/b]", "[/color]")
			format = strings.ReplaceAll(format, "[/r]", "[/color]")
			var s string
			if strings.Contains(format, "%") {
				s = "● " + fmt.Sprintf(format, bonus.Value)
			} else {
				s = "● " + format
			}
			rows.AddChild(game.G.UI.NewText(gui.TextConfig{
				Text:      s,
				AlignLeft: true,
			}))
		}
		return rows
	}
}
