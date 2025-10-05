package game

import (
	input "github.com/quasilyte/ebitengine-input"
	resource "github.com/quasilyte/ebitengine-resource"
	sound "github.com/quasilyte/ebitengine-sound"
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/gui"
	"github.com/quasilyte/ld58-game/src/viewport"
)

var G *GlobalContext

type GlobalContext struct {
	SceneManager *gscene.Manager

	Audio       sound.System
	SoundVolume int
	MusicVolume int

	WindowSize gmath.Vec

	Session *Session

	Input *input.Handler

	Camera *viewport.Camera

	Loader *resource.Loader

	Rand gmath.Rand

	UI *gui.Builder

	MakeRosterController func() gscene.Controller
}

func ChangeScene(c gscene.Controller) {
	G.Camera = nil
	G.UI.Reset()

	G.SceneManager.ChangeScene(c)
}

func (ctx *GlobalContext) PlaySound(id resource.AudioID) {
	resourceID := id
	numSamples := assets.NumSamples(id)
	if numSamples > 0 {
		resourceID += resource.AudioID(ctx.Rand.IntRange(0, numSamples-1))
	}
	ctx.Audio.PlaySound(resourceID)
}
