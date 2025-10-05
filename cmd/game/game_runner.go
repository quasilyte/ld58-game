package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/scenes"
)

// This file will contain game-specific code.

func (g *gameRunner) InitContextCustom() {
	game.G.WindowSize = gmath.Vec{
		X: 1920 / 2,
		Y: 1080 / 2,
	}

	ebiten.SetWindowTitle(dat.GameTitle)
	ebiten.SetFullscreen(true)

	game.G.MakeRosterController = func() gscene.Controller {
		return scenes.NewRosterController()
	}
}
