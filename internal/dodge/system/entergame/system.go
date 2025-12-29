package entergame

import (
	"fmt"

	"github.com/wada1001/go_game/internal/dodge/object"
	"github.com/wada1001/go_game/internal/dodge/system"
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
	fmt.Print("enter game")

	gameUI := s.ctx.UIContainer.FindUIByKey(object.UIKeyGame)
	if gameUI != nil {
		gameUI.Visible = true
	}

	return nil
}
