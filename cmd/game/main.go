package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/scenes"
)

func main() {
	runner := &gameRunner{}
	runner.Init()

	game.G.SceneManager.ChangeScene(scenes.NewMainMenuController())

	if err := ebiten.RunGame(runner); err != nil {
		panic(err)
	}
}
