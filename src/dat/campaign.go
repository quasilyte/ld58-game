package dat

import (
	"strings"
)

type Campaign struct {
	Difficulty    int
	Mission       int
	Units         []*UnitSlot
	Inventory     *Inventory
	RunesUnlocked int
}

type Mission struct {
	IntermissionTitle string
	IntermissionText  string
	SkipRoster        bool
	Combat            *CombatTemplate
	PostHook          func(c *Campaign)
	Reset             func(c *Campaign)
}

type CombatTemplate struct {
	Enemies   []string
	Spawnable map[int][]string
	Map       [][]rune

	RewardLevel int
}

func parseMap(rows []string) [][]rune {
	result := make([][]rune, len(rows))
	for i, rawRow := range rows {
		s := strings.ReplaceAll(rawRow, " ", "")
		row := make([]rune, len(s))
		for j, ch := range s {
			row[j] = ch
		}
		result[i] = row
	}
	return result
}

var MissionList = []*Mission{
	{
		IntermissionTitle: "Binding a Creature",
		IntermissionText: strings.Join([]string{
			"Summon your first minion.",
			"You can mix more than one ingredient.",
			"",
			"Hover a book on the right if confused.",
		}, "\n"),
		Combat: nil,
		PostHook: func(c *Campaign) {
			// The player designed one unit.
			// Turn it into multiple.
			// Make more units if player used only 1 ingredient.
			numUnits := 1
			if len(c.Units[0].Ingredients) == 1 {
				numUnits = 3
			}
			for i := 0; i < numUnits; i++ {
				cloned := c.Units[0].Clone()
				c.Units = append(c.Units, cloned)
			}
		},
	},

	{
		IntermissionTitle: "Commanding an Army",
		IntermissionText: strings.Join([]string{
			"You can change the selected unit by clicking.",
			"",
			"You can not change the unit after any actions are done.",
		}, "\n"),
		SkipRoster: true,
		Reset: func(c *Campaign) {
			// Have to undo the cloning and decrease the mission.
			c.Units = c.Units[:1]
			c.Mission--
		},
		PostHook: func(c *Campaign) {
			c.Inventory.Ingredients = c.Inventory.Ingredients[:0]
			c.Inventory.PushIngredient(GetIngredient("Candle"))
			c.Inventory.PushIngredient(GetIngredient("Skull"))
			c.Units = c.Units[:0]
			c.RunesUnlocked = 3
		},
		Combat: &CombatTemplate{
			RewardLevel: 2,
			Enemies: []string{
				"Goburin",
				"Wisp",
			},
			Map: parseMap([]string{
				". M M . F F .",
				". . F . . . .",
				". . M . . . .",
				". . M . . . .",
				". . . . . . F",
			}),
		},
	},

	{
		IntermissionTitle: "Reshaping the Army",
		IntermissionText: strings.Join([]string{
			"You have more ingredients now.",
			"Rebuild your army with stronger minions.",
			"",
			"You can now switch unit rune pages.",
		}, "\n"),
		PostHook: func(c *Campaign) {
		},
		Combat: &CombatTemplate{
			RewardLevel: 1,
			Enemies: []string{
				"Skeleton",
				"Skeleton",
				"Dark Slime",
				"Dark Slime",
			},
			Map: parseMap([]string{
				". . . M . . . . F",
				". . . . . . . . F",
				". . . M . . . . .",
				". . . . . . . . F",
				". M . . . . . . .",
				". . . . . . . . .",
			}),
		},
	},

	{
		IntermissionTitle: "Reshaping the Army",
		IntermissionText: strings.Join([]string{
			"Forests can provide cover from ranged attacks.",
			"Use landscape to your advantage.",
		}, "\n"),
		PostHook: func(c *Campaign) {
			c.RunesUnlocked = 4
		},
		Combat: &CombatTemplate{
			RewardLevel: 1,
			Enemies: []string{
				"Dark Elf Assassin",
				"Dark Elf Assassin",
				"Dark Elf Assassin",
			},
			Map: parseMap([]string{
				". . . F . F . F F",
				". . . . . F F F F",
				". . F F . . . F F",
				". . F . . . . F F",
				". M . . . F F . .",
				". . . . . F F . .",
			}),
		},
	},

	{
		IntermissionTitle: "Fire that Burns",
		IntermissionText: strings.Join([]string{
			"Do not cluster your units together.",
			"Unless you want them go ablaze.",
		}, "\n"),
		PostHook: func(c *Campaign) {
		},
		Combat: &CombatTemplate{
			RewardLevel: 1,
			Enemies: []string{
				"Fire Spirit",
				"Fire Spirit",
				"Fire Spirit",
				"Flamethrower",
				"Flamethrower",
			},
			Map: parseMap([]string{
				". . . M M . . M .",
				". . . . M . . . .",
				". . . . . . . . .",
				". . . . . . . M .",
				"F . . . . M . . .",
			}),
		},
	},

	{
		IntermissionTitle: "One after Another",
		IntermissionText: strings.Join([]string{
			"The enemies will come in waves!",
		}, "\n"),
		PostHook: func(c *Campaign) {
			c.Inventory.PushIngredient(GetIngredient("Arcane Dust"))
		},
		Combat: &CombatTemplate{
			RewardLevel: 3,
			Enemies: []string{
				"Elven Scout",
				"Elven Scout",
				"Elven Scout",
			},
			Spawnable: map[int][]string{
				9:  {"Paladin", "Paladin"},
				18: {"Elven Longearman", "Elven Longearman", "Elven Longearman"},
			},
			Map: parseMap([]string{
				". . . M M . . M . . . . .",
				". . . . M . . . . F . . .",
				". . . . . . . . . . F . .",
				". . . . . . . M . F F . .",
				"F . . . . M F F F F F . .",
			}),
		},
	},

	{
		IntermissionTitle: "Arcane",
		IntermissionText: strings.Join([]string{
			"I will gift you an Arcane ingredient.",
			"With those, you can repeat the ritual chains.",
			"",
			"Put an Arcane ingredient between the two recipes.",
		}, "\n"),
		PostHook: func(c *Campaign) {
		},
		Combat: &CombatTemplate{
			RewardLevel: 1,
			Enemies: []string{
				"Goburin",
				"Goburin",
				"Goburin",
				"Goburin",
			},
			Spawnable: map[int][]string{
				8:  {"Goburin"},
				12: {"Goburin"},
				14: {"Goburin"},
				20: {"Troll", "Troll", "Troll"},
			},
			Map: parseMap([]string{
				"M F F . M . . . . . M",
				"F . . . . . M . . . .",
				"F . M M M . M M M . .",
				"F F . . M . . . M . .",
				". F . . M . . . . . .",
				"F . M M M . M M . . .",
				"F . . . . . M . . M .",
			}),
		},
	},

	{
		IntermissionTitle: "Siege",
		IntermissionText: strings.Join([]string{
			"Can you flip the scenario?",
		}, "\n"),
		PostHook: func(c *Campaign) {
			c.RunesUnlocked = 5
		},
		Combat: &CombatTemplate{
			RewardLevel: 2,
			Enemies: []string{
				"Sorceress",
				"Sorceress",
				"Eldenwisp",
				"Eldenwisp",
			},
			Spawnable: map[int][]string{
				6:  {"Wisp"},
				8:  {"Wisp"},
				10: {"Wisp"},
				12: {"Wisp"},
				15: {
					"Sorceress",
					"Light Slime", "Light Slime", "Light Slime", "Light Slime",
					"Light Slime", "Light Slime",
				},
			},
			Map: parseMap([]string{
				". M M M M . F . . . . . F",
				". . F . . . . . . . M F F",
				"F . F . F . . . . M F F .",
				". . F F . F F . . M F . .",
				". . . F . . . . . . M . M",
			}),
		},
	},

	{
		IntermissionTitle: "Grim Valley",
		IntermissionText: strings.Join([]string{
			"This is a narrow passage.",
			"Hordes of undead infest it.",
		}, "\n"),
		PostHook: func(c *Campaign) {
		},
		Combat: &CombatTemplate{
			RewardLevel: 2,
			Enemies: []string{
				"Reaper",
				"Reaper",
				"Reaper",
				"Reaper",
			},
			Spawnable: map[int][]string{
				5:  {"Skeleton"},
				6:  {"Reaper"},
				7:  {"Skeleton"},
				8:  {"Reaper"},
				20: {"Lich", "Lich", "Skeleton", "Skeleton", "Skeleton"},
			},
			Map: parseMap([]string{
				". M M M M M M .",
				". . . . M M . .",
				". M M . M M . .",
				". . . . . . . .",
				". . . M . M M .",
				". M M M M M M .",
			}),
		},
	},

	{
		IntermissionTitle: "Victory!",
		IntermissionText: strings.Join([]string{
			"Thank you for playing my game.",
		}, "\n"),
		PostHook: func(c *Campaign) {
		},
		Combat: &CombatTemplate{
			Enemies: []string{
				"Water Elemental",
				"Water Elemental",
				"Ice Stalker",
				"Ice Stalker",
				"Bishop",
				"Bishop",
			},
			Spawnable: map[int][]string{
				5:  {"Ice Stalker", "Ice Stalker", "Ice Stalker"},
				15: {"Fire Spirit", "Fire Spirit", "Fire Spirit", "Fire Spirit", "Fire Spirit"},
				20: {"Flamethrower", "Flamethrower", "Flamethrower"},
				30: {"Wisp", "Wisp", "Eldenwisp", "Eldenwisp", "Eldenwisp", "Eldenwisp"},
				35: {"Sorceress", "Sorceress", "Sorceress", "Sorceress"},
				50: {"Dark Elf Fighter", "Dark Elf Fighter", "Dark Elf Fighter", "Dark Elf Fighter"},
				60: {"Dark Elf Assassin", "Dark Elf Assassin"},
				65: {"Dark Elf Assassin", "Dark Elf Assassin"},
			},
			Map: parseMap([]string{
				"F . M M . . M M",
				"F . F M . . . .",
				"F . . . . . F F",
				". M M . . . F F",
				". M M F . . . .",
				". M F F F . . .",
			}),
		},
	},

	{
		IntermissionTitle: "Victory!",
		IntermissionText: strings.Join([]string{
			"Thank you for playing my game.",
		}, "\n"),
		PostHook: func(c *Campaign) {
		},
		Combat: &CombatTemplate{
			Enemies: []string{
				"Water Elemental",
				"Water Elemental",
				"Ice Stalker",
				"Ice Stalker",
				"Bishop",
				"Bishop",
			},
			Spawnable: map[int][]string{
				5:  {"Ice Stalker", "Ice Stalker", "Ice Stalker"},
				15: {"Fire Spirit", "Fire Spirit", "Fire Spirit", "Fire Spirit", "Fire Spirit"},
				20: {"Flamethrower", "Flamethrower", "Flamethrower"},
				30: {"Wisp", "Wisp", "Eldenwisp", "Eldenwisp", "Eldenwisp", "Eldenwisp"},
				35: {"Sorceress", "Sorceress", "Sorceress", "Sorceress"},
				50: {"Dark Elf Fighter", "Dark Elf Fighter", "Dark Elf Fighter", "Dark Elf Fighter"},
				60: {"Dark Elf Assassin", "Dark Elf Assassin"},
				65: {"Dark Elf Assassin", "Dark Elf Assassin"},
			},
			Map: parseMap([]string{
				"F . M M . . M M M",
				"F . F M . . . . .",
				"F . . . . . F F F",
				". M M . . . F F .",
				". M M F . . . . .",
				". M F F F . . . .",
				". M F . F . . . M",
			}),
		},
	},
}
