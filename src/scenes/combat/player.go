package combat

import (
	graphics "github.com/quasilyte/ebitengine-graphics"
	resource "github.com/quasilyte/ebitengine-resource"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/gsignal"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/controls"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/pathing"
)

type player struct {
	unitSelector *unitSelector
	pathLine     *pathLine

	world *world

	attackIcon *graphics.Sprite
	attackOk   bool

	EventUnitSelected      gsignal.Event[*unitNode]
	EventMoveRequest       gsignal.Event[moveRequest]
	EventUnitAttackRequest gsignal.Event[attackRequest]
	EventUnitWait          gsignal.Event[*unitNode]
	EventUnitHover         gsignal.Event[*unitNode]
}

type attackRequest struct {
	Attacker *unitNode
	Defender *unitNode
}

type moveRequest struct {
	Unit *unitNode
	Path pathing.BuildPathResult
}

func newPlayer(world *world) *player {
	return &player{
		world: world,
	}
}

func (p *player) Init(scene *gscene.Scene) {
	p.pathLine = newPathLine(p.world)
	scene.AddObject(p.pathLine)

	p.attackIcon = graphics.NewSprite()
	p.attackIcon.SetVisibility(false)
	p.attackIcon.SetImage(game.G.Loader.LoadImage(assets.ImageIconMeleeAttack).Data)
	scene.AddGraphics(p.attackIcon, 3)

	p.unitSelector = &unitSelector{
		world: p.world,
	}
	scene.AddObject(p.unitSelector)

	p.world.EventNextTurn.Connect(nil, func(arg gsignal.Void) {
		p.onEndTurn()
	})
}

func (p *player) Update(delta float64) {
	if p.world.busy {
		return
	}
	if p.world.turnAlliance == 1 {
		return
	}

	if game.G.Input.ActionIsJustPressed(controls.ActionConfirm) {
		if p.unitSelector.locked != nil {
			p.EventUnitWait.Emit(p.unitSelector.locked)
		}
	}

	if game.G.Input.ActionIsJustPressed(controls.ActionClick) {
		if p.unitSelector.hovered != nil && p.unitSelector.hovered.data.Alliance == 0 {
			if p.unitSelector.locked == nil || p.unitSelector.locked.data.Fresh {
				p.SetUnit(p.unitSelector.hovered)
				return
			}
		}
	}

	if game.G.Input.ActionIsJustPressed(controls.ActionRightClick) && p.unitSelector.locked != nil {
		if p.unitSelector.hovered != nil && p.unitSelector.hovered.data.Alliance == 1 {
			if p.attackOk {
				p.EventUnitAttackRequest.Emit(attackRequest{
					Attacker: p.unitSelector.locked,
					Defender: p.unitSelector.hovered,
				})
				return
			}
		}
		if p.pathLine.pathOk {
			p.EventMoveRequest.Emit(moveRequest{
				Unit: p.unitSelector.locked,
				Path: p.pathLine.current,
			})
			return
		}
	}

	var coord pathing.GridCoord
	var tile uint8
	{
		coord = p.world.posToCoord(game.G.Input.CursorPos())
		tile = p.world.pathgrid.GetCellTile(coord)
	}
	if tile == tileOccupied {
		p.hoverUnit()
		p.pathLine.Hide()
		return
	}

	if p.unitSelector.hovered != nil {
		p.onUnitHovered(nil)
	}
	p.unitSelector.HoverUnit(nil)

	if p.unitSelector.locked != nil {
		if p.pathLine.hoveredCoord != coord {
			u := p.unitSelector.locked
			p.pathLine.hoveredCoord = coord
			pathFrom := p.world.posToCoord(u.pos)
			pathTo := coord
			path := p.world.pathstar.BuildPath(p.world.pathgrid, pathFrom, pathTo, getUnitLayer(u))
			p.pathLine.ShowPath(path, u)
		}
	}
}

func (p *player) SetUnit(u *unitNode) {
	p.pathLine.Hide()
	p.pathLine.hoveredCoord = pathing.GridCoord{X: -1, Y: -1}
	if u != p.unitSelector.locked {
		p.EventUnitSelected.Emit(u)
	}
	p.unitSelector.locked = u
	game.G.PlaySound(u.data.Archetype.AckSound)
}

func (p *player) onEndTurn() {
	p.pathLine.Hide()
	p.attackIcon.SetVisibility(false)
	p.unitSelector.locked = nil
	p.unitSelector.HoverUnit(nil)
}

func (p *player) onUnitHovered(u *unitNode) {
	p.pathLine.hoveredCoord = pathing.GridCoord{X: -1, Y: -1}
	p.EventUnitHover.Emit(u)
	p.attackIcon.SetVisibility(false)
	p.attackOk = false

	if u == nil || u.data.Alliance == 0 {
		return
	}

	locked := p.unitSelector.locked
	if locked == nil {
		return
	}

	dist := p.world.posToCoord(u.pos).Dist(p.world.posToCoord(p.unitSelector.locked.pos))
	if dist > locked.data.Stats.AttackRange {
		return
	}

	p.attackIcon.SetVisibility(true)
	p.attackIcon.Pos.Base = &u.pos
	var img resource.ImageID
	if locked.data.MovesLeft < locked.data.Stats.AttackCost {
		if locked.data.Stats.AttackRange > 1 && dist > 1 {
			img = assets.ImageIconRangedAttackDisabled
		} else {
			img = assets.ImageIconMeleeAttackDisabled
		}
	} else {
		if locked.data.Stats.AttackRange > 1 && dist > 1 {
			img = assets.ImageIconRangedAttack
		} else {
			img = assets.ImageIconMeleeAttack
		}
		p.attackOk = true
	}
	p.attackIcon.SetImage(game.G.Loader.LoadImage(img).Data)
}

func (p *player) hoverUnit() {
	cursorPos := game.G.Input.CursorPos()
	minDist := 9999.0
	var closest *unitNode
	for _, u := range p.world.units {
		if u.data.Wait > 0 && u.data.Alliance == 0 {
			continue
		}
		dist := u.pos.DistanceTo(cursorPos)
		if dist >= 16 {
			continue
		}
		if dist < minDist {
			minDist = dist
			closest = u
		}
	}
	if closest == p.unitSelector.hovered {
		return
	}
	p.onUnitHovered(closest)
	if closest != nil {
		if p.unitSelector.locked != nil && !p.unitSelector.locked.data.Fresh {
			if closest.data.Alliance == 0 {
				return
			}
		}
		p.unitSelector.HoverUnit(closest)
	} else {
		p.unitSelector.HoverUnit(nil)
	}
}

func (p *player) IsDisposed() bool {
	return false
}
