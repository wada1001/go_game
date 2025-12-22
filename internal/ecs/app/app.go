package app

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/wada1001/go_game/internal/ecs/renderer"
	"github.com/wada1001/go_game/internal/ecs/system/scheduler"
	"github.com/yohamta/donburi"
)

type (
	Plugin   func(app *App)
	System   func(w donburi.World) error
	Renderer func(w donburi.World, screen *ebiten.Image) error

	App struct {
		donburi.World
		scheduler.Scheduler
		Renderer
	}
)

func NewApp() *App {
	return &App{
		World:     donburi.NewWorld(),
		Scheduler: scheduler.Scheduler{},
		Renderer:  renderer.Render,
	}
}

func (a *App) UsePlugins(plugins ...Plugin) *App {
	for _, p := range plugins {
		p(a)
	}
	return a
}

func (a *App) UseRenderer(renderer Renderer) *App {
	a.Renderer = renderer
	return a
}

func (a *App) Update() error {
	return a.Scheduler.Update(a.World)
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Clear()

	ebitenutil.DebugPrint(screen, "something\nsomething")
	if err := a.Renderer(a.World, screen); err != nil {
		panic(err)
	}
}

func (a *App) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	innerWidth := outsideWidth / 10 * 7
	innerHeight := outsideHeight / 10 * 7
	return innerWidth, innerHeight
}
