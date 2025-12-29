package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wada1001/go_game/internal/dodge"
)

func main() {
	ebiten.SetWindowSize(450, 800)
	ebiten.SetWindowTitle("Hello, World!")
	ebiten.SetVsyncEnabled(true)

	app := dodge.NewApp()
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
