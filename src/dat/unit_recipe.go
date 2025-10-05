package dat

import (
	"fmt"
	"strings"

	graphics "github.com/quasilyte/ebitengine-graphics"
	resource "github.com/quasilyte/ebitengine-resource"
	"github.com/quasilyte/gslices"
	"github.com/quasilyte/ld58-game/src/assets"
)

type UnitRecipe struct {
	Elements []MagicElement
	Raw      string
	Mask     uint64
	HasDeath bool
	HasFire  bool
	HasAir   bool
	HasWater bool
}

func (r *UnitRecipe) Signature() string {
	chunks := make([]string, 0, 3)
	elems := r.Elements
	if len(r.Elements) > 3 {
		elems = r.Elements[:3]
	}
	elems = gslices.Clone(elems)
	gslices.Sort(elems)
	for _, e := range elems {
		clr := graphics.FormatRGB(e.Color().Color())
		chunks = append(chunks, fmt.Sprintf("[color=#%s]●[/color]", clr))
	}
	return strings.Join(chunks, "")
}

type UnitArchetype struct {
	Name     string
	AliasFor string
	Grade    int
	Recipe   *UnitRecipe

	Image           resource.ImageID
	ProjectileImage resource.ImageID
	AttackSound     resource.AudioID
	AckSound        resource.AudioID
	DieSound        resource.AudioID

	Stats UnitStatsContainer
}

func makeSimpleRecipe(s string) *UnitRecipe {
	r := &UnitRecipe{
		Raw: s,
	}
	mask := uint64(0)
	for _, ch := range s {
		var e MagicElement
		switch ch {
		case 'W':
			e = MagicElementWater
			r.HasWater = true
		case 'F':
			e = MagicElementFire
			r.HasFire = true
		case 'A':
			e = MagicElementAir
			r.HasAir = true
		case 'D':
			e = MagicElementDeath
			r.HasDeath = true
		case 'L':
			e = MagicElementLife
		case 'x':
			e = MagicElementArcane
		default:
			panic(fmt.Errorf("invalid recipe char: %c", ch))
		}
		mask |= uint64(1 << e)
		mask <<= 8
		r.Elements = append(r.Elements, e)
	}
	r.Mask = mask
	return r
}

func init() {
	var extraRecipes []*UnitArchetype
	for _, a := range UnitArchetypeList {
		// W => WxW => WxWxW
		// WW => WWxWW
		switch len(a.Recipe.Elements) {
		case 1:
			extraRecipes = append(extraRecipes, &UnitArchetype{
				AliasFor: a.Name,
				Recipe:   makeSimpleRecipe(a.Recipe.Raw + "x" + a.Recipe.Raw),
			})
			extraRecipes = append(extraRecipes, &UnitArchetype{
				AliasFor: a.Name,
				Recipe:   makeSimpleRecipe(a.Recipe.Raw + "x" + a.Recipe.Raw + "x" + a.Recipe.Raw),
			})
		case 2:
			extraRecipes = append(extraRecipes, &UnitArchetype{
				AliasFor: a.Name,
				Recipe:   makeSimpleRecipe(a.Recipe.Raw + "x" + a.Recipe.Raw),
			})
		}
	}
	UnitArchetypeList = append(UnitArchetypeList, extraRecipes...)

	gslices.SortFunc(UnitArchetypeList, func(x, y *UnitArchetype) bool {
		if len(x.Recipe.Elements) != len(y.Recipe.Elements) {
			return len(x.Recipe.Elements) < len(y.Recipe.Elements)
		}
		for i, xx := range x.Recipe.Elements {
			yy := y.Recipe.Elements[i]
			if xx != yy {
				return xx < yy
			}
		}
		return x.Grade < y.Grade
	})
}

var UnitArchetypeList = []*UnitArchetype{
	{
		Name:   "Fire Spirit",
		Grade:  1,
		Recipe: makeSimpleRecipe("F"),

		Image:           assets.ImageUnitFireSpirit,
		ProjectileImage: assets.ImageProjectileFireball,
		AttackSound:     assets.AudioMagicAttack,
		AckSound:        assets.AudioAckSpirit,
		DieSound:        assets.AudioDieAwawa,

		Stats: UnitStatsContainer{
			MaxHP:   8,
			RegenHP: 0,

			BaseSpeed:    4,
			WaitRecovery: 3,

			Attack:         5,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 6,
			AttackCost:     2,
			ApplySlow:      0,
			AttackArea:     AttackAreaAround,
		},
	},

	{AliasFor: "Flamethrower", Recipe: makeSimpleRecipe("AAF")},
	{
		Name:   "Flamethrower",
		Grade:  3,
		Recipe: makeSimpleRecipe("FFA"),

		Image:           assets.ImageUnitFlamethrower,
		ProjectileImage: assets.ImageProjectileFireball,
		AttackSound:     assets.AudioMagicAttack,
		AckSound:        assets.AudioAckEvil,
		DieSound:        assets.AudioDieAwawa,

		Stats: UnitStatsContainer{
			MaxHP:   11,
			RegenHP: 0,

			BaseSpeed:    6,
			WaitRecovery: 4,

			Attack:         6,
			AttackRange:    3,
			Archer:         true,
			AttackRecovery: 3,
			AttackCost:     5,
			ApplySlow:      0,
			AttackArea:     AttackAreaAround,
		},
	},

	{
		Name:   "Eldenwisp",
		Grade:  2,
		Recipe: makeSimpleRecipe("AA"),

		Image:           assets.ImageUnitEldenwisp,
		ProjectileImage: assets.ImageProjectileMagicball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckSpirit,
		DieSound:        assets.AudioDieAwawa,

		Stats: UnitStatsContainer{
			MaxHP:   17,
			RegenHP: 0,

			BaseSpeed:    4,
			WaitRecovery: 3,
			Flying:       true,

			Attack:         6,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 4,
			AttackCost:     3,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Wisp",
		Grade:  1,
		Recipe: makeSimpleRecipe("A"),

		Image:           assets.ImageUnitWisp,
		ProjectileImage: assets.ImageProjectileMagicball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckSpirit,
		DieSound:        assets.AudioDieAwawa,

		Stats: UnitStatsContainer{
			MaxHP:     10,
			AirResist: 1,
			RegenHP:   0,

			BaseSpeed:    4,
			WaitRecovery: 4,

			Attack:         7,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 4,
			AttackCost:     3,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Dark Slime",
		Grade:  1,
		Recipe: makeSimpleRecipe("D"),

		Image:           assets.ImageUnitDarkSlime,
		ProjectileImage: assets.ImageProjectileDarkball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckSpirit,
		DieSound:        assets.AudioDieGaah,

		Stats: UnitStatsContainer{
			MaxHP:   15,
			RegenHP: 0,

			BaseSpeed:    3,
			WaitRecovery: 3,

			Attack:         7,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 5,
			AttackCost:     3,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Dark Elf Fighter",
		Grade:  2,
		Recipe: makeSimpleRecipe("DL"),

		Image:           assets.ImageUnitDarkElfFighter,
		ProjectileImage: assets.ImageProjectileArrow,
		AttackSound:     assets.AudioSwordAttack,
		AckSound:        assets.AudioAckEvil,
		DieSound:        assets.AudioDieMonster,

		Stats: UnitStatsContainer{
			MaxHP:   14,
			RegenHP: 0,

			BaseSpeed:    5,
			WaitRecovery: 3,

			Attack:         9,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 5,
			AttackCost:     3,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Skeleton",
		Grade:  2,
		Recipe: makeSimpleRecipe("DD"),

		Image:           assets.ImageUnitSkeleton,
		ProjectileImage: assets.ImageProjectileDarkball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckEvil,
		DieSound:        assets.AudioDieMonster,

		Stats: UnitStatsContainer{
			MaxHP:     15,
			AirResist: 2,
			RegenHP:   0,

			BaseSpeed:    4,
			WaitRecovery: 3,

			Attack:         6,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 5,
			AttackCost:     2,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{AliasFor: "Dark Elf Assassin", Recipe: makeSimpleRecipe("AAD")},
	{
		Name:   "Dark Elf Assassin",
		Grade:  3,
		Recipe: makeSimpleRecipe("DLA"),

		Image:           assets.ImageUnitDarkElfAssassin,
		ProjectileImage: assets.ImageProjectileArrow,
		AttackSound:     assets.AudioBowAttack,
		AckSound:        assets.AudioAckEvil,
		DieSound:        assets.AudioDieMonster,

		Stats: UnitStatsContainer{
			MaxHP:   12,
			RegenHP: 0,

			BaseSpeed:    5,
			WaitRecovery: 3,

			Attack:         13,
			AttackRange:    4,
			Archer:         true,
			AttackRecovery: 5,
			AttackCost:     4,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Light Slime",
		Grade:  1,
		Recipe: makeSimpleRecipe("L"),

		Image:           assets.ImageUnitLightSlime,
		ProjectileImage: assets.ImageProjectileMagicball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckSpirit,
		DieSound:        assets.AudioDieGaah,

		Stats: UnitStatsContainer{
			MaxHP:   20,
			RegenHP: 0,

			BaseSpeed:    3,
			WaitRecovery: 3,

			Attack:         4,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 4,
			AttackCost:     3,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Water Elemental",
		Grade:  2,
		Recipe: makeSimpleRecipe("WW"),

		Image:           assets.ImageUnitWaterElemental,
		ProjectileImage: assets.ImageProjectileMagicball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckSpirit,
		DieSound:        assets.AudioDieMonster,

		Stats: UnitStatsContainer{
			MaxHP:   9,
			Armor:   3,
			RegenHP: 0,

			BaseSpeed:    6,
			WaitRecovery: 3,

			Attack:         3,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 4,
			AttackCost:     3,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Ice Stalker",
		Grade:  2,
		Recipe: makeSimpleRecipe("AW"),

		Image:           assets.ImageUnitIceStalker,
		ProjectileImage: assets.ImageProjectileMagicball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckSpirit,
		DieSound:        assets.AudioDieMonster,

		Stats: UnitStatsContainer{
			MaxHP:   9,
			RegenHP: 0,

			BaseSpeed:    7,
			WaitRecovery: 3,

			Attack:         6,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 6,
			AttackCost:     1,
			ApplySlow:      1,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Elven Scout",
		Grade:  2,
		Recipe: makeSimpleRecipe("LD"),

		Image:           assets.ImageUnitElfScout,
		ProjectileImage: assets.ImageProjectileArrow,
		AttackSound:     assets.AudioDaggerAttack,
		AckSound:        assets.AudioAckNormal,
		DieSound:        assets.AudioDieNormal,

		Stats: UnitStatsContainer{
			MaxHP:   10,
			RegenHP: 0,

			BaseSpeed:    6,
			WaitRecovery: 2,

			Attack:         3,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 2,
			AttackCost:     3,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{AliasFor: "Sorceress", Recipe: makeSimpleRecipe("AWF")},
	{
		Name:   "Sorceress",
		Grade:  3,
		Recipe: makeSimpleRecipe("FWA"),

		Image:           assets.ImageUnitSorceress,
		ProjectileImage: assets.ImageProjectileFireball,
		AttackSound:     assets.AudioMagicAttack,
		AckSound:        assets.AudioAckSpirit,
		DieSound:        assets.AudioDieAwawa,

		Stats: UnitStatsContainer{
			MaxHP:   4,
			RegenHP: 0,

			BaseSpeed:    4,
			WaitRecovery: 3,

			Attack:         5,
			AttackRange:    8,
			Archer:         true,
			AttackRecovery: 2,
			AttackCost:     4,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{AliasFor: "Elven Longearman", Recipe: makeSimpleRecipe("ALD")},
	{
		Name:   "Elven Longearman",
		Grade:  3,
		Recipe: makeSimpleRecipe("LDA"),

		Image:           assets.ImageUnitElfArcher,
		ProjectileImage: assets.ImageProjectileArrow,
		AttackSound:     assets.AudioBowAttack,
		AckSound:        assets.AudioAckNormal,
		DieSound:        assets.AudioDieGaah,

		Stats: UnitStatsContainer{
			MaxHP:      12,
			RegenHP:    0,
			FireResist: 1,

			BaseSpeed:    5,
			WaitRecovery: 3,

			Attack:         6,
			AttackRange:    6,
			Archer:         true,
			AttackRecovery: 4,
			AttackCost:     3,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{AliasFor: "Bishop", Recipe: makeSimpleRecipe("ALL")},
	{
		Name:   "Bishop",
		Grade:  3,
		Recipe: makeSimpleRecipe("LLA"),

		Image:           assets.ImageUnitBishop,
		ProjectileImage: assets.ImageProjectileMagicball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckNormal,
		DieSound:        assets.AudioDieNormal,

		Stats: UnitStatsContainer{
			MaxHP:   17,
			RegenHP: 0,

			BaseSpeed:    3,
			WaitRecovery: 3,

			HolyAttack:     3,
			Attack:         5,
			AttackRange:    3,
			Archer:         false,
			AttackRecovery: 3,
			AttackCost:     1,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Goburin",
		Grade:  2,
		Recipe: makeSimpleRecipe("DF"),

		Image:           assets.ImageUnitGoburin,
		ProjectileImage: assets.ImageProjectileArrow,
		AttackSound:     assets.AudioBowAttack,
		AckSound:        assets.AudioAckNormal,
		DieSound:        assets.AudioDieGaah,

		Stats: UnitStatsContainer{
			MaxHP:   7,
			RegenHP: 0,

			BaseSpeed:    5,
			WaitRecovery: 2,

			Attack:         3,
			AttackRange:    2,
			Archer:         false,
			AttackRecovery: 2,
			AttackCost:     1,
			ApplySlow:      0,
			AttackArea:     AttackAreaSingle,
		},
	},

	{AliasFor: "Paladin", Recipe: makeSimpleRecipe("FLD")},
	{
		Name:   "Paladin",
		Grade:  3,
		Recipe: makeSimpleRecipe("WLD"),

		Image:           assets.ImageUnitPaladin,
		ProjectileImage: assets.ImageProjectileMagicball,
		AttackSound:     assets.AudioSwordAttack,
		AckSound:        assets.AudioAckNormal,
		DieSound:        assets.AudioDieNormal,

		Stats: UnitStatsContainer{
			MaxHP:   20,
			Armor:   1,
			RegenHP: 1,

			BaseSpeed:    3,
			WaitRecovery: 3,

			Attack:         6,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 3,
			ApplySlow:      0,
			AttackCost:     2,
			AttackArea:     AttackAreaSingle,
		},
	},

	{AliasFor: "Reaper", Recipe: makeSimpleRecipe("DDW")},
	{
		Name:   "Reaper",
		Grade:  3,
		Recipe: makeSimpleRecipe("DWW"),

		Image:           assets.ImageUnitReaper,
		ProjectileImage: assets.ImageProjectileDarkball,
		AttackSound:     assets.AudioSwordAttack,
		AckSound:        assets.AudioAckEvil,
		DieSound:        assets.AudioDieMonster,

		Stats: UnitStatsContainer{
			MaxHP:     15,
			AirResist: 1,
			RegenHP:   -1,

			BaseSpeed:    5,
			WaitRecovery: 3,
			Lifesteal:    0.6,

			Attack:         5,
			AttackRange:    2,
			Archer:         false,
			AttackRecovery: 2,
			ApplySlow:      0,
			AttackCost:     4,
			AttackArea:     AttackAreaSingle,
		},
	},

	{
		Name:   "Lich",
		Grade:  3,
		Recipe: makeSimpleRecipe("DDD"),

		Image:           assets.ImageUnitLich,
		ProjectileImage: assets.ImageProjectileDarkball,
		AttackSound:     assets.AudioMagicAttack,
		AckSound:        assets.AudioAckEvil,
		DieSound:        assets.AudioDieMonster,

		Stats: UnitStatsContainer{
			MaxHP:   13,
			RegenHP: 0,
			Armor:   2,

			BaseSpeed:    5,
			WaitRecovery: 6,

			Attack:         7,
			AttackRange:    3,
			Archer:         true,
			AttackRecovery: 3,
			ApplySlow:      0,
			AttackCost:     3,
			AttackArea:     AttackAreaRow,
		},
	},

	{AliasFor: "Troll", Recipe: makeSimpleRecipe("WWF")},
	{
		Name:   "Troll",
		Grade:  3,
		Recipe: makeSimpleRecipe("FFW"),

		Image:           assets.ImageUnitTroll,
		ProjectileImage: assets.ImageProjectileFireball,
		AttackSound:     assets.AudioBluntAttack,
		AckSound:        assets.AudioAckEvil,
		DieSound:        assets.AudioDieMonster,

		Stats: UnitStatsContainer{
			MaxHP:   21,
			RegenHP: 5,

			BaseSpeed:    3,
			WaitRecovery: 4,

			Attack:         9,
			AttackRange:    1,
			Archer:         false,
			AttackRecovery: 6,
			ApplySlow:      0,
			AttackCost:     3,
			AttackArea:     AttackAreaSingle,
		},
	},
}
