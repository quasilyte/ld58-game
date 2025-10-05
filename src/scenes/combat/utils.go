package combat

import (
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/pathing"
)

func movePos(pos gmath.Vec, dir pathing.Direction) gmath.Vec {
	switch dir {
	case pathing.DirLeft:
		pos = pos.Sub(gmath.Vec{X: 30})
	case pathing.DirRight:
		pos = pos.Add(gmath.Vec{X: 30})
	case pathing.DirUp:
		pos = pos.Sub(gmath.Vec{Y: 30})
	case pathing.DirDown:
		pos = pos.Add(gmath.Vec{Y: 30})
	}
	return pos
}
