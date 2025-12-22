package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wada1001/go_game/internal/ecs/app"
	"github.com/wada1001/go_game/internal/ecs/plugin"
)

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")

	app := app.NewApp().UsePlugins(
		plugin.Input,
		plugin.Render,
		plugin.Dodge,
	)

	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
