package dodge

import (
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wada1001/go_game/internal/app"
	"github.com/wada1001/go_game/internal/dodge/object"
	"github.com/wada1001/go_game/internal/dodge/system"
	"github.com/wada1001/go_game/internal/dodge/system/cleanup"
	"github.com/wada1001/go_game/internal/dodge/system/colliderrender"
	"github.com/wada1001/go_game/internal/dodge/system/entergame"
	"github.com/wada1001/go_game/internal/dodge/system/entertitle"
	"github.com/wada1001/go_game/internal/dodge/system/exitgame"
	"github.com/wada1001/go_game/internal/dodge/system/exittitle"
	"github.com/wada1001/go_game/internal/dodge/system/gameinput"
	"github.com/wada1001/go_game/internal/dodge/system/gamephysics"
	"github.com/wada1001/go_game/internal/dodge/system/gameui"
	"github.com/wada1001/go_game/internal/dodge/system/initialize"
	"github.com/wada1001/go_game/internal/dodge/system/input"
	"github.com/wada1001/go_game/internal/dodge/system/titleinput"
	"github.com/wada1001/go_game/internal/render"
)

type (
	Renderer struct {
		ctx *system.Context
	}

	Scheduler struct {
		ctx              *system.Context
		beforeSystems    app.System
		systemMap        map[object.GameState]app.System
		afterSystems     app.System
		enterListenerMap map[object.GameState]app.System
		exitListenerMap  map[object.GameState]app.System
	}
)

// system, render, soundを統合する
func NewApp() *app.App {
	render.Test()

	ctx := system.NewContext()

	scheduler := &Scheduler{
		ctx: ctx,
		beforeSystems: app.Systems{
			input.New(ctx),
		},
		systemMap: map[object.GameState]app.System{
			object.GameStateTitle: app.Systems{
				titleinput.New(ctx),
			},
			object.GameStateGame: app.Systems{
				gameinput.New(ctx),
				gamephysics.New(ctx),
			},
		},
		afterSystems: app.Systems{
			// commands

			// render
			colliderrender.New(ctx),
			gameui.New(ctx),
			cleanup.New(ctx),
		},
		enterListenerMap: map[object.GameState]app.System{
			object.GameStateTitle: entertitle.New(ctx),
			object.GameStateGame:  entergame.New(ctx),
		},
		exitListenerMap: map[object.GameState]app.System{
			object.GameStateTitle: exittitle.New(ctx),
			object.GameStateGame:  exitgame.New(ctx),
		},
	}

	if err := initialize.New(ctx).Run(); err != nil {
		return nil
	}

	return app.New(
		scheduler,
		&Renderer{ctx: ctx},
		900, 1600,
	)
}

func (r *Renderer) Render(screen *ebiten.Image) {
	sort.SliceStable(r.ctx.RenderCommandBuffer, func(i, j int) bool {
		return r.ctx.RenderCommandBuffer[i].Priority() < r.ctx.RenderCommandBuffer[j].Priority()
	})

	for _, command := range r.ctx.RenderCommandBuffer {
		render.Render(screen, command)
	}

	r.ctx.RenderCommandBuffer.Clear()
}

func (s *Scheduler) Run() error {
	if err := s.beforeSystems.Run(); err != nil {
		return nil
	}

	systems, ok := s.systemMap[s.ctx.State]
	if ok {
		if err := systems.Run(); err != nil {
			return nil
		}
	}

	if len(s.ctx.ChangeStateEvents) > 0 {
		if ev := s.ctx.ChangeStateEvents[0]; ev.Next != object.GameStateNone {
			if l, ok := s.exitListenerMap[s.ctx.State]; ok {
				if err := l.Run(); err != nil {
					return err
				}
			}

			if l, ok := s.enterListenerMap[ev.Next]; ok {
				if err := l.Run(); err != nil {
					return err
				}
			}

			s.ctx.State = ev.Next
		}
	}

	if err := s.afterSystems.Run(); err != nil {
		return nil
	}

	return nil
}
