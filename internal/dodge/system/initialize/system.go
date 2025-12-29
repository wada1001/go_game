package initialize

import (
	"github.com/solarlune/resolv"
	"github.com/wada1001/go_game/internal/dodge/object"
	"github.com/wada1001/go_game/internal/dodge/system"
	"github.com/wada1001/go_game/internal/dodge/system/command"
	"github.com/wada1001/go_game/internal/lib"
)

type (
	System struct {
		ctx *system.Context
	}
)

func New(
	ctx *system.Context,
) *System {
	return &System{
		ctx: ctx,
	}
}

func (s *System) Run() error {
	// title ui
	titleNodeID := s.ctx.UIContainer.Make(object.UINodeIDInvalid, object.UIState{
		Key:   object.UIKeyTitle,
		Rect:  lib.NewRectXYWH(0, 0, 900, 1600),
		Color: lib.Blue,
		Order: 0,
	})

	s.ctx.UIContainer.Make(titleNodeID, object.UIState{
		Key:      0,
		Text:     "避けゲー",
		TextSize: 100,
		Rect:     lib.NewRectXYWH(300, 300, 0, 0),
		Color:    lib.White,
		Fill:     true,
		Order:    4,
	})

	startButtonID := s.ctx.UIContainer.Make(titleNodeID, object.UIState{
		Key:   object.UIKeyTitleStartButton,
		Rect:  lib.NewRectXYWH(300, 1200, 300, 150),
		Color: lib.White,
		Order: 2,
	})

	s.ctx.UIContainer.Make(startButtonID, object.UIState{
		Key:      102,
		Text:     "ゲーム開始",
		TextSize: 40,
		Rect:     lib.NewRectXYWH(350, 1250, 0, 0),
		Color:    lib.White,
		Order:    4,
	})

	titleUI := s.ctx.UIContainer.FindUI(titleNodeID)
	if titleUI != nil {
		titleUI.Visible = false
	}

	// game ui
	gameNodeID := s.ctx.UIContainer.Make(object.UINodeIDInvalid, object.UIState{
		Key:   object.UIKeyGame,
		Rect:  lib.NewRectXYWH(0, 0, 900, 1600),
		Color: lib.Red,
		Order: 0,
	})

	s.ctx.UIContainer.Make(gameNodeID, object.UIState{
		Key:   object.UIKeyGame,
		Rect:  lib.NewRectXYWH(100, 200, 700, 1200),
		Color: lib.White,
		Order: 0,
	})

	s.ctx.UIContainer.Make(gameNodeID, object.UIState{
		Key:      object.UIKeyGameScore,
		Text:     "得点:0",
		TextSize: 30,
		Rect:     lib.NewRectXYWH(50, 50, 0, 0),
		Color:    lib.White,
		Order:    4,
	})

	gameUI := s.ctx.UIContainer.FindUI(gameNodeID)
	if gameUI != nil {
		gameUI.Visible = false
	}

	s.ctx.ChangeStateEvents = append(s.ctx.ChangeStateEvents, command.ChangeStateEvent{
		Next: object.GameStateTitle,
	})

	// collider
	statics := []resolv.IShape{
		resolv.NewRectangle(450, 1400, 900, 100),
		resolv.NewRectangle(100, 800, 100, 1200),
		resolv.NewRectangle(800, 800, 100, 1200),
	}

	for _, s := range statics {
		s.Tags().Set(object.StaticTag)
	}

	s.ctx.Space.Add(statics...)

	s.ctx.Player = &object.Player{
		Body: resolv.NewRectangle(200, 200, 80, 80),
	}

	s.ctx.Space.Add(s.ctx.Player.Body)

	return nil
}
