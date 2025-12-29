package gameinput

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
	state := s.ctx.Pointer.Read(object.PointerIDMouse)
	if !state.IsRelease {
		return nil
	}

	return nil
}
