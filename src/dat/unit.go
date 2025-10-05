package dat

import (
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/pathing"
)

type UnitSlot struct {
	Ingredients []*Ingredient

	Archetype *UnitArchetype
}

func (slot *UnitSlot) Clone() *UnitSlot {
	cloned := &UnitSlot{
		Archetype:   slot.Archetype,
		Ingredients: make([]*Ingredient, len(slot.Ingredients)),
	}
	for i, ing := range slot.Ingredients {
		cloned.Ingredients[i] = ing
	}
	return cloned
}

func (slot *UnitSlot) CalcStats() *UnitStatsContainer {
	stats := &UnitStatsContainer{}
	if slot.Archetype == nil {
		return stats
	}

	// Start with the base archetype stats.
	*stats = slot.Archetype.Stats

	for _, ing := range slot.Ingredients {
		if ing.Element == MagicElementDeath {
			stats.NumDeath++
		}
	}
	for _, ing := range slot.Ingredients {
		for order := 0; order <= 3; order++ {
			for _, bonus := range ing.BaseBonuses {
				if bonus.Template.ApplyOrder != order {
					continue
				}
				bonus.Template.Apply(stats, bonus.Value)
			}
		}
	}

	stats.AttackRecovery = gmath.ClampMin(stats.AttackRecovery, 1)
	stats.AttackRange = gmath.ClampMin(stats.AttackRange, 1)
	stats.AttackCost = gmath.ClampMin(stats.AttackCost, 1)
	stats.BaseSpeed = gmath.ClampMin(stats.BaseSpeed, 0)
	stats.WaitRecovery = gmath.ClampMin(stats.WaitRecovery, 1)

	return stats
}

type Unit struct {
	Stats     *UnitStatsContainer
	Archetype *UnitArchetype

	ID int

	HP       int
	Alliance int

	Slow int

	MovesLeft int
	Wait      int
	Fresh     bool

	PrevTurn                 int
	PrevAttackTargetID       int
	PrevAttackIntentTargetID int

	Pos pathing.GridCoord

	SlowDuration int
}

func (u *Unit) Speed() int {
	s := u.Stats.BaseSpeed
	if u.Slow > 0 {
		s = gmath.ClampMin(s-2, 1)
	}
	return s
}

type UnitStatsContainer struct {
	MaxHP       int
	RegenHP     int
	FireResist  int
	AirResist   int
	WaterResist int
	Armor       int

	NumDeath int

	Lifesteal float64

	BaseSpeed    int
	WaitRecovery int
	Forester     bool
	Mountainer   bool
	Flying       bool
	Archer       bool

	HolyAttack     int
	Attack         int
	AttackRange    int
	AttackRecovery int
	AttackCost     int
	ApplySlow      int
	AttackArea     AttackArea
}

type AttackArea int

const (
	AttackAreaSingle AttackArea = iota
	AttackAreaPlus
	AttackAreaRow
	AttackAreaAround
)
