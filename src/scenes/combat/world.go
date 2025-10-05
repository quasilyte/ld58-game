package combat

import (
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/gsignal"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/pathing"
)

type world struct {
	busy bool

	player *player

	scene *gscene.Scene

	pathgrid *pathing.Grid
	pathstar *pathing.AStar

	units []*unitNode

	idseq int

	turn         int
	turnAlliance int

	width  int
	height int

	mapOffset gmath.Vec

	timeVec gmath.Vec32

	data [][]mapCell

	EventNextTurn gsignal.Event[gsignal.Void]
}

type mapCell struct {
	unit     *unitNode // or nil
	origTile uint8
}

func (w *world) nextTurn() {
	if w.turnAlliance == 0 {
		w.turnAlliance = 1
	} else {
		w.turnAlliance = 0
	}

	w.turn++
	for _, u := range w.units {
		if u.data.Alliance == u.world.turnAlliance {
			u.data.Wait = gmath.ClampMin(u.data.Wait-1, 0)
		}

		u.data.Fresh = true
		u.data.MovesLeft = u.data.Speed()

		u.updateWaitCounter()
	}

	w.EventNextTurn.Emit(gsignal.Void{})
}

func (w *world) posToCoord(pos gmath.Vec) pathing.GridCoord {
	return w.pathgrid.PosToCoord(pos.X-w.mapOffset.X, pos.Y-w.mapOffset.Y)
}

func (w *world) newUnitNode(data *dat.Unit) *unitNode {
	n := newUnitNode(data)
	n.world = w
	w.units = append(w.units, n)
	return n
}

func (w *world) unitFromSlot(slot *dat.UnitSlot) *dat.Unit {
	w.idseq++
	u := &dat.Unit{
		ID:        w.idseq,
		Archetype: slot.Archetype,
		Stats:     slot.CalcStats(),
	}
	u.HP = u.Stats.MaxHP
	return u
}

func (w *world) getRealTile(pos pathing.GridCoord) uint8 {
	cell := w.data[pos.Y][pos.X]
	return cell.origTile
}

func (w *world) clearUnitCell(n *unitNode) {
	oldCell := &w.data[n.data.Pos.Y][n.data.Pos.X]
	if oldCell.unit == n {
		oldCell.unit = nil
		w.pathgrid.SetCellTile(n.data.Pos, oldCell.origTile)
	}
}

func (w *world) moveUnit(n *unitNode, pos pathing.GridCoord) {
	w.clearUnitCell(n)

	n.data.Pos = pos

	newCell := &w.data[pos.Y][pos.X]
	newCell.unit = n

	w.pathgrid.SetCellTile(pos, tileOccupied)
}
