package combat

import (
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gsignal"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/pathing"
)

type computerPlan int

func makeOffsets(dist int) []pathing.GridCoord {
	var offsets []pathing.GridCoord

	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	for x := -dist; x <= dist; x++ {
		for y := -dist; y <= dist; y++ {
			if x == 0 && y == 0 {
				continue
			}
			if abs(x)+abs(y) <= dist {
				offsets = append(offsets, pathing.GridCoord{X: x, Y: y})
			}
		}
	}

	return offsets
}

var (
	offsetsDist2 = makeOffsets(2)
	offsetsDist3 = makeOffsets(3)
	offsetsDist4 = makeOffsets(4)
	offsetsDist5 = makeOffsets(5)
)

var offsetsLeftRight = []pathing.GridCoord{
	{X: 1, Y: 0},
	{X: -1, Y: 0},
}

var offsets4 = []pathing.GridCoord{
	{X: 1, Y: 0},
	{X: 0, Y: 1},
	{X: -1, Y: 0},
	{X: 0, Y: -1},
}

var offsets8 = []pathing.GridCoord{
	{X: 1, Y: 0},
	{X: 0, Y: 1},
	{X: -1, Y: 0},
	{X: 0, Y: -1},

	{X: 1, Y: -1},
	{X: 1, Y: 1},
	{X: -1, Y: 1},
	{X: -1, Y: -1},
}

const (
	planNone computerPlan = iota
	planWait
	planMoveTo
	planMoveAndAttack
	planAttack
)

type computer struct {
	world *world

	actionDelay float64

	unit     *unitNode
	target   *unitNode
	planPath pathing.BuildPathResult
	planStep int
	plan     computerPlan

	EventUnitWait          gsignal.Event[*unitNode]
	EventMoveRequest       gsignal.Event[moveRequest]
	EventUnitAttackRequest gsignal.Event[attackRequest]
}

func newComputer(world *world) *computer {
	return &computer{world: world}
}

func (c *computer) Init() {
	c.world.EventNextTurn.Connect(nil, func(arg gsignal.Void) {
		c.onEndTurn()
	})
}

func (c *computer) onEndTurn() {
	c.actionDelay = 0.75

	c.unit = nil
	c.target = nil
	c.planPath = pathing.BuildPathResult{}
	c.planStep = 0
	c.plan = planNone
}

func (c *computer) selectPlan() {
	// A very bad decision.
	if game.G.Rand.Chance(0.02) {
		c.plan = planWait
		return
	}

	// Select a possible target unit.
	type targetCandidate struct {
		u          *unitNode
		canAttack  bool
		aggression float64
		weight     float64
	}
	targetPicker := gmath.NewRandPicker[targetCandidate](&game.G.Rand)
	for _, u := range c.world.units {
		if u.data.Alliance == 1 {
			continue
		}

		aggro := 0.0
		weight := 10.0
		canAttack := false
		if game.G.Rand.Chance(0.925) {
			weight += 0.25 * float64(u.data.Stats.BaseSpeed)
		}
		if game.G.Rand.Chance(0.925) {
			weight += 0.25 * float64(u.data.Stats.Attack)
		}
		weight += 0.5 * float64(u.data.Stats.RegenHP)
		if game.G.Rand.Chance(0.925) {
			weight += 0.8 * float64(u.data.Stats.AttackRange)
		}

		if u.data.Stats.AttackRange > 1 {
			aggro += 0.15
		}
		if u.data.HP <= 15 {
			aggro += 0.1
		}

		if game.G.Rand.Chance(0.85) {
			tile := c.world.pathgrid.GetCellTile(u.data.Pos)
			ownTile := c.world.getRealTile(c.unit.data.Pos)
			switch tile {
			case tileForest:
				if c.unit.data.Stats.AttackRange > 1 {
					weight *= 0.4
				}
			case tileHill:
				if c.unit.data.Stats.AttackRange == 1 {
					weight *= 0.7
				}
				if ownTile != tileHill {
					weight *= 0.7
				}
			}
		}
		if c.unit.data.PrevAttackTargetID == u.data.ID {
			weight *= 2.0
		}
		if c.unit.data.PrevAttackIntentTargetID == u.data.ID {
			weight *= 1.5
		}
		if game.G.Rand.Chance(0.95) {
			dist := u.data.Pos.Dist(c.unit.data.Pos)
			if dist <= c.unit.data.Stats.AttackRange {
				canAttack = true
			}
			if c.unit.data.Stats.AttackRange > 1 {
				if dist <= c.unit.data.Stats.AttackRange {
					weight *= 3.5
					aggro += 0.7
				}
			} else {
				switch {
				case dist == 1:
					weight *= 3.25
					aggro += 0.7
				case dist == 2:
					weight *= 2.3
					aggro += 0.6
				case dist == 3:
					weight *= 2.0
					aggro += 0.5
				case dist == 4:
					weight *= 1.5
					aggro += 0.35
				}
			}
		}
		if u.data.HP <= c.unit.data.Stats.Attack {
			weight *= 2.0
			aggro += 0.4
		}
		if u.data.HP <= 2*c.unit.data.Stats.Attack {
			weight *= 1.6
			aggro += 0.15
		}
		if u.data.HP < u.data.Stats.MaxHP {
			weight *= 1.2
			aggro += 0.05
		}

		weight *= game.G.Rand.FloatRange(0.8, 1.2)
		aggro *= game.G.Rand.FloatRange(0.8, 1.2)

		candidate := targetCandidate{
			u:          u,
			aggression: aggro,
			weight:     weight,
			canAttack:  canAttack,
		}
		targetPicker.AddOption(candidate, weight)
	}

	targ := targetPicker.Pick()
	c.target = targ.u

	if targ.u.data.Stats.AttackRange > 1 {
		targ.aggression += 0.45
	}

	movementLayer := getUnitLayer(c.unit)

	if game.G.Rand.Chance(targ.aggression + 0.15) {
		c.unit.data.PrevAttackIntentTargetID = targ.u.data.ID
		if targ.canAttack {
			c.plan = planAttack
			return
		}
		from := c.unit.data.Pos
		to := targ.u.data.Pos
		minCost := 999
		withCover := false
		var bestPath pathing.BuildPathResult
		var offsetList []pathing.GridCoord
		switch c.unit.data.Stats.AttackRange {
		case 0, 1:
			offsetList = offsets4
		case 2:
			offsetList = offsetsDist2
		case 3:
			offsetList = offsetsDist3
		case 4:
			offsetList = offsetsDist4
		default:
			offsetList = offsetsDist5
		}
		for _, offset := range offsetList {
			to2 := to.Add(offset)
			path := c.world.pathstar.BuildPath(c.world.pathgrid, from, to2, movementLayer)
			cost := path.Cost
			if path.Cost == 0 {
				continue
			}
			if path.Partial {
				cost *= 15
			}
			tile := c.world.pathgrid.GetCellTile(to2)
			if cost == minCost {
				if !withCover && tile != tilePlain {
					withCover = true
					bestPath = path
					continue
				}
			}
			if cost < minCost {
				withCover = tile != tilePlain
				minCost = cost
				bestPath = path
			}
		}
		if minCost != 999 {
			// Found a good way?
			totalCost := bestPath.Cost + c.unit.data.Stats.AttackCost
			c.planPath = bestPath
			if totalCost <= c.unit.data.Speed() && !bestPath.Partial {
				// Can attack and move.
				c.plan = planMoveAndAttack
				return
			}
			// Need to get closer first.
			c.plan = planMoveTo
			return
		}
	}

	dst := targ.u.data.Pos.Add(gmath.RandElem(&game.G.Rand, offsets8))
	c.planPath = c.world.pathstar.BuildPath(c.world.pathgrid, c.unit.data.Pos, dst, movementLayer)
	c.plan = planMoveTo
}

func (c *computer) selectUnit() {
	unitPicker := gmath.NewRandPicker[*unitNode](&game.G.Rand)
	for _, u := range c.world.units {
		if u.data.Alliance != 1 {
			continue
		}
		if u.data.Wait > 0 {
			continue
		}

		turnsAgo := c.world.turn - u.data.PrevTurn

		weight := 10.0
		// Make "long forgotten" units eventually catch up.
		weight += 0.5 * float64(turnsAgo)
		// Higher tier units have a priority.
		weight *= 1.0 + (0.2 * float64(u.data.Archetype.Grade))
		if u.data.HP < u.data.Stats.MaxHP {
			// Unit is under attack or engaged in combat?
			weight *= 1.5
		}
		// Check if has direct attack targets nearby.
		{
			hasTargets := false
			lowestHpTarget := 9999
			for _, u2 := range c.world.units {
				if u2.data.Alliance == 1 {
					continue
				}
				dist := u2.data.Pos.Dist(u.data.Pos)
				if dist > u.data.Stats.AttackRange {
					continue
				}
				hasTargets = true
				if u2.data.HP < lowestHpTarget {
					lowestHpTarget = u2.data.HP
				}
			}
			if hasTargets {
				switch {
				case lowestHpTarget < u.data.Stats.Attack:
					// Can last-hit a target!
					weight *= 3.00
				case lowestHpTarget < 10:
					// Can attack a squishy target!
					weight *= 1.75
				default:
					weight *= 1.25
				}
			}
		}

		weight *= game.G.Rand.FloatRange(0.6, 1.3)
		unitPicker.AddOption(u, weight)
	}

	c.unit = unitPicker.Pick()
}

func (c *computer) Update(delta float64) {
	if c.world.busy {
		return
	}
	c.actionDelay -= delta
	if c.actionDelay > 0 {
		return
	}

	if c.unit == nil {
		c.selectUnit()
	}
	if c.plan == planNone {
		c.selectPlan()
		if c.plan == planNone {
			c.plan = planWait
		}
	}

	switch c.plan {
	case planWait:
		c.EventUnitWait.Emit(c.unit)
	case planMoveTo:
		switch c.planStep {
		case 0:
			c.EventMoveRequest.Emit(moveRequest{
				Unit: c.unit,
				Path: c.planPath,
			})
			c.planStep++
		case 1:
			c.EventUnitWait.Emit(c.unit)
		}
	case planMoveAndAttack:
		switch c.planStep {
		case 0:
			c.EventMoveRequest.Emit(moveRequest{
				Unit: c.unit,
				Path: c.planPath,
			})
			c.planStep++
		case 1:
			c.EventUnitAttackRequest.Emit(attackRequest{
				Attacker: c.unit,
				Defender: c.target,
			})
		}
	case planAttack:
		c.EventUnitAttackRequest.Emit(attackRequest{
			Attacker: c.unit,
			Defender: c.target,
		})
	}
}
