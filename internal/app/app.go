package app

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type (
	System interface {
		Run() error
	}

	Systems []System

	Renderer interface {
		Render(screen *ebiten.Image)
	}

	App struct {
		screenWidth, screenHeight int
		system                    System
		renderer                  Renderer
	}
)

func New(
	system System,
	renderer Renderer,
	screenWidth, screenHeight int,
) *App {
	return &App{
		screenWidth:  screenWidth,
		screenHeight: screenHeight,
		system:       system,
		renderer:     renderer,
	}
}

func (g *App) Update() error {
	return g.system.Run()
}

func (g *App) Draw(screen *ebiten.Image) {
	screen.Clear()
	g.renderer.Render(screen)
}

func (g *App) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return g.screenWidth, g.screenHeight
}

func (s Systems) Run() error {
	for _, system := range s {
		if err := system.Run(); err != nil {
			return err
		}
	}

	return nil
}
