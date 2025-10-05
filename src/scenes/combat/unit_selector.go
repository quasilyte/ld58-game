package combat

import (
	"math"

	graphics "github.com/quasilyte/ebitengine-graphics"
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/styles"
)

var (
	hoverColor  = graphics.RGB(0xc6c765)
	lockedColor = styles.SelectionColor
)

type unitSelector struct {
	locked   *unitNode
	hovered  *unitNode
	world    *world
	rotation gmath.Rad
	pos      gmath.Vec
	circle   *graphics.Circle
}

func (s *unitSelector) Init(scene *gscene.Scene) {
	r := 20.0
	numDashes := float64(6)
	dashLen := float64(6)
	s.circle = graphics.NewCircle(r)
	s.circle.SetOutlineDash(dashLen, (r/numDashes*math.Pi)+(r/numDashes*math.Pi-dashLen))
	s.circle.Pos.Base = &s.pos
	s.circle.Rotation = &s.rotation
	s.circle.SetVisibility(false)
	scene.AddGraphics(s.circle, 1)
}

func (s *unitSelector) HoverUnit(n *unitNode) {
	s.hovered = n
}

func (s *unitSelector) Update(delta float64) {
	circleTarget := s.hovered
	if circleTarget == nil {
		circleTarget = s.locked
	}

	if circleTarget != nil {
		s.pos = circleTarget.pos
	}

	s.circle.SetVisibility(circleTarget != nil)
	if circleTarget == nil {
		return
	}

	s.rotation = gmath.Rad(s.world.timeVec.X / 2)
	if circleTarget == s.locked {
		s.circle.SetOutlineColorScale(lockedColor)
	} else {
		if circleTarget.data.Alliance == 0 {
			s.circle.SetOutlineColorScale(hoverColor)
		} else {
			s.circle.SetOutlineColorScale(styles.RedTextColor)
		}
	}
}

func (s *unitSelector) IsDisposed() bool {
	return false
}
