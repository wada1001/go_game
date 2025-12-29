package exittitle

import (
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
	titleUI := s.ctx.UIContainer.FindUIByKey(object.UIKeyTitle)
	if titleUI != nil {
		titleUI.Visible = false
	}

	return nil
}
