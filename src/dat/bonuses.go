package dat

import (
	"strings"

	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gslices"
)

type BonusTemplate struct {
	Name        string
	Description string
	ApplyOrder  int
	Apply       func(stats *UnitStatsContainer, v float64)
}

type Bonus struct {
	Template *BonusTemplate
	Value    float64
}

func MakeBonus(name string, v float64) Bonus {
	tmpl := gslices.FindFunc(BonusList, func(t *BonusTemplate) bool {
		return t.Name == name
	})
	return Bonus{
		Template: tmpl,
		Value:    v,
	}
}

var BonusList = []*BonusTemplate{
	{
		Name: "HP regen increase",
		Description: strings.Join([]string{
			"[b]HP regeneration[/b] is increased by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.RegenHP += int(v)
		},
	},

	{
		Name: "Death dominance",
		Description: strings.Join([]string{
			"Every Death ingredient increases damage by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 3,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.Attack += stats.NumDeath
		},
	},

	{
		Name: "Attack recovery decrease",
		Description: strings.Join([]string{
			"[b]Attack recovery ○[/b] is decreased by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.AttackRecovery -= int(v)
		},
	},

	{
		Name: "Wait recovery decrease",
		Description: strings.Join([]string{
			"[b]Wait recovery[/b] is decreased by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.WaitRecovery -= int(v)
		},
	},

	{
		Name: "Wait recovery increase",
		Description: strings.Join([]string{
			"[b]Wait recovery[/b] is [r]increased[/r] by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.WaitRecovery += int(v)
		},
	},

	{
		Name: "Fire resist",
		Description: strings.Join([]string{
			"Negates [b]%.0f[/b] damage from Fire-containing creatures",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.FireResist += int(v)
		},
	},

	{
		Name: "Water resist decrease",
		Description: strings.Join([]string{
			"[b]+%.0f[/b] damage [r]received[/r] from Water-containing creatures",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.WaterResist -= int(v)
		},
	},

	{
		Name: "Air resist",
		Description: strings.Join([]string{
			"Negates [b]%.0f[/b] damage from Air-containing creatures",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.AirResist += int(v)
		},
	},

	{
		Name: "Slow",
		Description: strings.Join([]string{
			"Slows down enemy by 2 for [b]%.0f[/b] turns",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.ApplySlow += int(v)
		},
	},

	{
		Name: "HP regen decrease",
		Description: strings.Join([]string{
			"[b]HP regeneration[/b] is [r]decreased[/r] by [r]%.0f[/r]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.RegenHP -= int(v)
		},
	},

	{
		Name: "Lifesteal",
		Description: strings.Join([]string{
			"Adds [b]%.0f%%[/b] lifesteal from attacks",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.Lifesteal += v / 100
		},
	},

	{
		Name: "Attack cost increase",
		Description: strings.Join([]string{
			"[b]Attack 🗡 cost[/b] is [r]increased[/r] by [r]%.0f[/r]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.AttackCost += int(v)
		},
	},

	{
		Name: "Attack cost decrease",
		Description: strings.Join([]string{
			"[b]Attack 🗡 cost[/b] is decreased by [r]%.0f[/r]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.AttackCost -= int(v)
		},
	},

	{
		Name: "Holy damage",
		Description: strings.Join([]string{
			"[b]Attack[/b] damage against Death-containing creatures is increased by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.HolyAttack += int(v)
		},
	},

	{
		Name: "Attack increase",
		Description: strings.Join([]string{
			"[b]Attack[/b] damage is increased by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.Attack += int(v)
		},
	},

	{
		Name: "Attack decrease",
		Description: strings.Join([]string{
			"[b]Attack[/b] damage is [r]decreased[/r] by [r]%.0f[/r]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.Attack -= int(v)
		},
	},

	{
		Name: "HP increase",
		Description: strings.Join([]string{
			"[b]HP[/b] amount is increased by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.MaxHP += int(v)
		},
	},

	{
		Name: "HP multiplier",
		Description: strings.Join([]string{
			"[b]HP[/b] amount is increased by [b]%.0f%%[/b]",
		}, "\n"),
		ApplyOrder: 2,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.MaxHP = gmath.Scale(stats.MaxHP, 1.0+v/100)
		},
	},

	{
		Name: "HP divisor",
		Description: strings.Join([]string{
			"[b]HP[/b] amount is [r]decreased[/r] by [r]%.0f%%[/r]",
		}, "\n"),
		ApplyOrder: 2,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.MaxHP = gmath.Scale(stats.MaxHP, 1.0-v/100)
		},
	},

	{
		Name: "Forest speed",
		Description: strings.Join([]string{
			"Penalty-free movement through the [b]forest[/b] tiles",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.Forester = true
		},
	},

	{
		Name: "Mountain speed",
		Description: strings.Join([]string{
			"Penalty-free movement through the [b]mountain[/b] tiles",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.Mountainer = true
		},
	},

	{
		Name: "Speed increase",
		Description: strings.Join([]string{
			"[b]Speed[/b] is increased by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.BaseSpeed += int(v)
		},
	},

	{
		Name: "Speed decrease",
		Description: strings.Join([]string{
			"[b]Speed[/b] is [r]decreased[/r] by [r]%.0f[/r]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.BaseSpeed -= int(v)
		},
	},

	{
		Name: "Range increase",
		Description: strings.Join([]string{
			"[b]Attack range[/b] is increased by [b]%.0f[/b]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.AttackRange += int(v)
		},
	},

	{
		Name: "Range decrease",
		Description: strings.Join([]string{
			"[b]Attack range[/b] is [r]decreased[/r] by [r]%.0f[/r]",
		}, "\n"),
		ApplyOrder: 0,
		Apply: func(stats *UnitStatsContainer, v float64) {
			stats.AttackRange -= int(v)
		},
	},
}
