package dat

import (
	graphics "github.com/quasilyte/ebitengine-graphics"
	resource "github.com/quasilyte/ebitengine-resource"
	"github.com/quasilyte/gslices"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/styles"
)

type MagicElement uint8

const (
	MagicElementWater MagicElement = iota
	MagicElementFire
	MagicElementAir
	MagicElementDeath
	MagicElementLife
	MagicElementArcane

	NumMagicElements
)

func (e MagicElement) Name() string {
	switch e {
	case MagicElementWater:
		return "Water"
	case MagicElementFire:
		return "Fire"
	case MagicElementAir:
		return "Air"
	case MagicElementDeath:
		return "Death"
	case MagicElementLife:
		return "Life"
	case MagicElementArcane:
		return "Arcane"
	default:
		return "?"
	}
}

func (e MagicElement) Color() graphics.ColorScale {
	switch e {
	case MagicElementDeath:
		return graphics.RGB(0x9e65d2)
	case MagicElementLife:
		return graphics.RGB(0x458190)
	case MagicElementFire:
		return graphics.RGB(0xa10e02)
	case MagicElementAir:
		return graphics.RGB(0x747919)
	case MagicElementWater:
		return graphics.RGB(0x0c61b7)
	case MagicElementArcane:
		return styles.NormalTextColor
	}
	return graphics.ColorScale{}
}

type Ingredient struct {
	Name        string
	Level       int
	Icon        resource.ImageID
	Element     MagicElement
	BaseBonuses []Bonus
}

func GetIngredient(name string) *Ingredient {
	return gslices.FindFunc(IngredientList, func(i *Ingredient) bool {
		return i.Name == name
	})
}

var IngredientList = []*Ingredient{
	{
		Name:    "Bomberry",
		Level:   1,
		Icon:    assets.ImageIngBomberry,
		Element: MagicElementFire,
		BaseBonuses: []Bonus{
			MakeBonus("Speed increase", 1),
			MakeBonus("Attack decrease", 1),
		},
	},
	{
		Name:    "Fire Shards",
		Level:   2,
		Icon:    assets.ImageIngFireShards,
		Element: MagicElementFire,
		BaseBonuses: []Bonus{
			MakeBonus("Attack cost decrease", 1),
		},
	},
	{
		Name:    "Lavium",
		Level:   3,
		Icon:    assets.ImageIngLavium,
		Element: MagicElementFire,
		BaseBonuses: []Bonus{
			MakeBonus("Mountain speed", 1),
			MakeBonus("Attack recovery decrease", 1),
			MakeBonus("Water resist decrease", 2),
		},
	},

	{
		Name:    "Icicle",
		Level:   1,
		Icon:    assets.ImageIngIcicle,
		Element: MagicElementWater,
		BaseBonuses: []Bonus{
			MakeBonus("HP multiplier", 20),
			MakeBonus("Speed decrease", 1),
		},
	},
	{
		Name:    "Azurite",
		Level:   2,
		Icon:    assets.ImageIngAzurite,
		Element: MagicElementWater,
		BaseBonuses: []Bonus{
			MakeBonus("Slow", 1),
		},
	},
	{
		Name:    "Winter Essence",
		Level:   3,
		Icon:    assets.ImageIngWinterEssence,
		Element: MagicElementWater,
		BaseBonuses: []Bonus{
			MakeBonus("HP multiplier", 10),
			MakeBonus("Fire resist", 1),
		},
	},
	{
		Name:    "Sea Charm",
		Level:   4,
		Icon:    assets.ImageIngSeaCharm,
		Element: MagicElementWater,
		BaseBonuses: []Bonus{
			MakeBonus("Slow", 2),
			MakeBonus("Wait recovery increase", 1),
		},
	},

	{
		Name:    "Greenberry",
		Level:   1,
		Icon:    assets.ImageIngGreenberry,
		Element: MagicElementAir,
		BaseBonuses: []Bonus{
			MakeBonus("Range increase", 2),
			MakeBonus("HP divisor", 15),
		},
	},
	{
		Name:    "Glyph of Wind",
		Level:   2,
		Icon:    assets.ImageIngGlyphOfWind,
		Element: MagicElementAir,
		BaseBonuses: []Bonus{
			MakeBonus("Forest speed", 1),
		},
	},
	{
		Name:    "Sylph Favor",
		Level:   3,
		Icon:    assets.ImageIngSylphFavor,
		Element: MagicElementAir,
		BaseBonuses: []Bonus{
			MakeBonus("Range increase", 1),
			MakeBonus("Air resist", 1),
		},
	},

	{
		Name:    "Skull",
		Level:   1,
		Icon:    assets.ImageIngSkull,
		Element: MagicElementDeath,
		BaseBonuses: []Bonus{
			MakeBonus("Attack increase", 1),
		},
	},
	{
		Name:    "Cursed Bone",
		Level:   2,
		Icon:    assets.ImageIngCursedBone,
		Element: MagicElementDeath,
		BaseBonuses: []Bonus{
			MakeBonus("Attack increase", 3),
			MakeBonus("Attack cost increase", 1),
		},
	},
	{
		Name:    "Vampire Fang",
		Level:   3,
		Icon:    assets.ImageIngVampireFang,
		Element: MagicElementDeath,
		BaseBonuses: []Bonus{
			MakeBonus("Lifesteal", 40),
			MakeBonus("HP regen decrease", 1),
		},
	},
	{
		Name:    "Lich Phylactery",
		Level:   4,
		Icon:    assets.ImageIngLichPhylactery,
		Element: MagicElementDeath,
		BaseBonuses: []Bonus{
			MakeBonus("Death dominance", 1),
		},
	},

	{
		Name:    "Candle",
		Level:   1,
		Icon:    assets.ImageIngCandle,
		Element: MagicElementLife,
		BaseBonuses: []Bonus{
			MakeBonus("HP increase", 3),
		},
	},
	{
		Name:    "Necklace of Faith",
		Level:   2,
		Icon:    assets.ImageIngNeclaceOfFaith,
		Element: MagicElementLife,
		BaseBonuses: []Bonus{
			MakeBonus("HP regen increase", 2),
		},
	},
	{
		Name:    "Holy Dagger",
		Level:   3,
		Icon:    assets.ImageIngHolyDagger,
		Element: MagicElementLife,
		BaseBonuses: []Bonus{
			MakeBonus("Holy damage", 2),
		},
	},

	{
		Name:    "Arcane Dust",
		Level:   4,
		Icon:    assets.ImageIngArcaneDust,
		Element: MagicElementArcane,
		BaseBonuses: []Bonus{
			MakeBonus("HP regen increase", 1),
			MakeBonus("Range decrease", 1),
		},
	},
	{
		Name:    "Soul Rune",
		Level:   5,
		Icon:    assets.ImageIngArcaneDust,
		Element: MagicElementArcane,
		BaseBonuses: []Bonus{
			MakeBonus("Wait recovery decrease", 1),
		},
	},
}
