package combat

import "github.com/quasilyte/pathing"

const (
	tilePlain = iota
	tileForest
	tileHill
	tileOccupied
)

func getUnitLayer(u *unitNode) pathing.GridLayer {
	if u.data.Stats.Flying {
		return flyingLayer
	}
	if u.data.Stats.Mountainer && u.data.Stats.Forester {
		return traverserLayer
	}
	if u.data.Stats.Mountainer {
		return mountainerLayer
	}
	if u.data.Stats.Forester {
		return foresterLayer
	}
	return normalLayer
}

var normalLayer = pathing.MakeGridLayer([4]uint8{
	tilePlain:    1, // passable
	tileForest:   3, // slow-passable
	tileHill:     4, // slow-passable
	tileOccupied: 0, // not passable
})

var foresterLayer = pathing.MakeGridLayer([4]uint8{
	tilePlain:    1, // passable
	tileForest:   1, // passable
	tileHill:     4, // slow-passable
	tileOccupied: 0, // not passable
})

var mountainerLayer = pathing.MakeGridLayer([4]uint8{
	tilePlain:    1, // passable
	tileForest:   3, // slow-passable
	tileHill:     1, // passable
	tileOccupied: 0, // not passable
})

var traverserLayer = pathing.MakeGridLayer([4]uint8{
	tilePlain:    1, // passable
	tileForest:   1, // passable
	tileHill:     1, // passable
	tileOccupied: 0, // not passable
})

var flyingLayer = pathing.MakeGridLayer([4]uint8{
	tilePlain:    1, // passable
	tileForest:   1, // passable
	tileHill:     1, // passable
	tileOccupied: 1, // passable
})
