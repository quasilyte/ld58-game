package combat

import (
	graphics "github.com/quasilyte/ebitengine-graphics"
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
)

type unitNode struct {
	sprite      *graphics.Sprite
	pos         gmath.Vec
	data        *dat.Unit
	world       *world
	disposed    bool
	waitCounter *graphics.Sprite
}

func newUnitNode(data *dat.Unit) *unitNode {
	return &unitNode{data: data}
}

func (u *unitNode) Init(scene *gscene.Scene) {
	spr := graphics.NewSprite()
	spr.SetImage(game.G.Loader.LoadImage(u.data.Archetype.Image).Data)
	spr.Pos.Base = &u.pos
	if u.data.Alliance == 0 {
		spr.SetHorizontalFlip(true)
	}
	u.sprite = spr
	scene.AddGraphics(spr, 2)

	u.waitCounter = graphics.NewSprite()
	u.waitCounter.SetFrameWidth(0)
	u.waitCounter.SetImage(game.G.Loader.LoadImage(assets.ImageWaitCounter).Data)
	u.waitCounter.Pos.Base = &u.pos
	u.waitCounter.SetCentered(false)
	u.waitCounter.Pos.Offset = gmath.Vec{X: -13, Y: -14}
	scene.AddGraphics(u.waitCounter, 2)
}

func (u *unitNode) Update(delta float64) {}

func (u *unitNode) IsDisposed() bool {
	return u.disposed
}

func (u *unitNode) Dispose() {
	u.sprite.Dispose()
	u.waitCounter.Dispose()
}

func (u *unitNode) updateWaitCounter() {
	width := u.data.Wait * 3
	u.waitCounter.SetFrameWidth(width)
}

func (u *unitNode) syncPos() {
	u.pos.X = float64(u.data.Pos.X*30) + 15 + u.world.mapOffset.X
	u.pos.Y = float64(u.data.Pos.Y*30) + 15 + u.world.mapOffset.Y
	u.pos = u.pos.Rounded()
}
